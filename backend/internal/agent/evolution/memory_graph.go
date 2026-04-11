package evolution

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// MemoryGraphRepository 接口
// ---------------------------------------------------------------------------

// MemoryGraphRepository 记忆图的持久化接口
type MemoryGraphRepository interface {
	// Save 保存一个记忆节点
	Save(ctx context.Context, node *MemoryNode) error
	// ListByAgent 返回某 Agent 的所有记忆节点（按时间倒序）
	ListByAgent(ctx context.Context, agentID, userID string) ([]MemoryNode, error)
	// DeleteByID 删除单个节点
	DeleteByID(ctx context.Context, id string) error
	// UpdateWeight 更新节点权重（衰减时使用）
	UpdateWeight(ctx context.Context, id string, weight float64) error
}

// ---------------------------------------------------------------------------
// MemoryGraph 记忆图
// ---------------------------------------------------------------------------

// MemoryGraph 存储 Agent 的历史进化经验，支持相似性检索和衰减遗忘
//
// 核心能力：
//  1. AddNode：记录一次进化经历（信号 + Gene + 结果）
//  2. FindSimilar：用余弦相似度检索与当前信号最相似的历史经验
//  3. Decay：周期性降低旧节点的影响权重
//  4. Prune：当节点数超过上限时，删除权重最低的旧节点
type MemoryGraph struct {
	repo    MemoryGraphRepository
	logger  *slog.Logger
	maxNodes int
	decayRate float64 // 每轮衰减系数，如 0.95 表示每轮保留 95%
}

// NewMemoryGraph 创建记忆图
func NewMemoryGraph(
	repo MemoryGraphRepository,
	maxNodes int,
	decayRate float64,
	logger *slog.Logger,
) *MemoryGraph {
	if logger == nil {
		logger = slog.Default()
	}
	if maxNodes <= 0 {
		maxNodes = 500
	}
	if decayRate <= 0 || decayRate >= 1 {
		decayRate = 0.95
	}
	return &MemoryGraph{
		repo:      repo,
		logger:    logger,
		maxNodes:  maxNodes,
		decayRate: decayRate,
	}
}

// ---------------------------------------------------------------------------
// 核心操作
// ---------------------------------------------------------------------------

// AddNode 将一次进化经历记录为记忆节点
func (m *MemoryGraph) AddNode(
	ctx context.Context,
	agentID, userID string,
	signals []Signal,
	gene Gene,
	outcome string, // "success" / "failure" / "partial"
	scoreDelta float64,
	envFingerprint string,
) (*MemoryNode, error) {
	signalSummary := m.summarizeSignals(signals)
	embedding := m.buildEmbedding(signals, gene)

	embJSON, err := json.Marshal(embedding)
	if err != nil {
		embJSON = []byte("[]")
	}

	detailObj := map[string]interface{}{
		"gene_name":    gene.Name,
		"gene_id":      gene.ID,
		"signal_names": SignalNames(signals),
		"score_delta":  scoreDelta,
	}
	detailJSON, _ := json.Marshal(detailObj)

	node := &MemoryNode{
		ID:             uuid.New().String(),
		AgentID:        agentID,
		UserID:         userID,
		SignalSummary:  signalSummary,
		GeneID:         gene.ID,
		Category:       gene.Category,
		Outcome:        outcome,
		ScoreDelta:     scoreDelta,
		DetailsJSON:    string(detailJSON),
		EnvFingerprint: envFingerprint,
		EmbeddingJSON:  string(embJSON),
		Weight:         1.0,
		CreatedAt:      time.Now(),
	}

	if err := m.repo.Save(ctx, node); err != nil {
		return nil, fmt.Errorf("memory_graph: save node: %w", err)
	}

	m.logger.InfoContext(ctx, "memory_graph: node added",
		"node_id", node.ID,
		"outcome", outcome,
		"score_delta", scoreDelta,
	)

	// 异步维护（裁剪超量节点）
	go func() {
		pruneCtx := context.Background()
		if err := m.Prune(pruneCtx, agentID, userID); err != nil {
			m.logger.WarnContext(pruneCtx, "memory_graph: prune failed", "error", err)
		}
	}()

	return node, nil
}

// FindSimilar 检索与当前信号最相似的 K 个历史节点
func (m *MemoryGraph) FindSimilar(
	ctx context.Context,
	agentID, userID string,
	signals []Signal,
	gene Gene,
	topK int,
) ([]MemoryNode, error) {
	nodes, err := m.repo.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return nil, fmt.Errorf("memory_graph: list nodes: %w", err)
	}
	if len(nodes) == 0 {
		return nil, nil
	}

	queryEmbedding := m.buildEmbedding(signals, gene)

	type scored struct {
		node  MemoryNode
		score float64
	}

	var candidates []scored
	for _, node := range nodes {
		var nodeEmb []float64
		if err := json.Unmarshal([]byte(node.EmbeddingJSON), &nodeEmb); err != nil {
			continue
		}
		sim := cosineSimilarity(queryEmbedding, nodeEmb)
		// 权重加权：旧节点（weight 衰减后）影响力降低
		weighted := sim * node.Weight
		candidates = append(candidates, scored{node: node, score: weighted})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	if topK > len(candidates) {
		topK = len(candidates)
	}

	result := make([]MemoryNode, topK)
	for i := 0; i < topK; i++ {
		result[i] = candidates[i].node
	}
	return result, nil
}

// Decay 对所有节点施加衰减（降低旧经验的影响力）
// 应在每次进化循环后或周期性调用
func (m *MemoryGraph) Decay(ctx context.Context, agentID, userID string) error {
	nodes, err := m.repo.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return fmt.Errorf("memory_graph: list for decay: %w", err)
	}

	for _, node := range nodes {
		newWeight := node.Weight * m.decayRate
		if newWeight < 0.01 {
			// 权重极低，直接删除
			_ = m.repo.DeleteByID(ctx, node.ID)
			continue
		}
		if err := m.repo.UpdateWeight(ctx, node.ID, newWeight); err != nil {
			m.logger.WarnContext(ctx, "memory_graph: update weight failed",
				"node_id", node.ID, "error", err)
		}
	}

	m.logger.InfoContext(ctx, "memory_graph: decay applied",
		"agent_id", agentID,
		"nodes_processed", len(nodes),
		"decay_rate", m.decayRate,
	)
	return nil
}

// Prune 裁剪超量节点（保留权重最高的 maxNodes 个）
func (m *MemoryGraph) Prune(ctx context.Context, agentID, userID string) error {
	nodes, err := m.repo.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return fmt.Errorf("memory_graph: list for prune: %w", err)
	}

	if len(nodes) <= m.maxNodes {
		return nil
	}

	// 按权重排序，删除权重最低的旧节点
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Weight < nodes[j].Weight
	})

	toDelete := nodes[:len(nodes)-m.maxNodes]
	for _, n := range toDelete {
		if err := m.repo.DeleteByID(ctx, n.ID); err != nil {
			m.logger.WarnContext(ctx, "memory_graph: delete node failed",
				"node_id", n.ID, "error", err)
		}
	}

	m.logger.InfoContext(ctx, "memory_graph: pruned",
		"deleted", len(toDelete),
		"remaining", m.maxNodes,
	)
	return nil
}

// SummaryForAgent 返回记忆图摘要（用于 reflection 报告）
type MemoryGraphSummary struct {
	TotalNodes      int
	SuccessNodes    int
	FailureNodes    int
	AvgScoreDelta   float64
	TopGeneIDs      []string
	OldestEntryAge  time.Duration
}

// Summary 计算记忆图摘要统计
func (m *MemoryGraph) Summary(ctx context.Context, agentID, userID string) (*MemoryGraphSummary, error) {
	nodes, err := m.repo.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return nil, fmt.Errorf("memory_graph: list for summary: %w", err)
	}

	sum := &MemoryGraphSummary{TotalNodes: len(nodes)}
	if len(nodes) == 0 {
		return sum, nil
	}

	geneFreq := make(map[string]int)
	var totalDelta float64
	oldest := time.Now()

	for _, n := range nodes {
		if n.Outcome == "success" {
			sum.SuccessNodes++
		} else {
			sum.FailureNodes++
		}
		totalDelta += n.ScoreDelta
		geneFreq[n.GeneID]++
		if n.CreatedAt.Before(oldest) {
			oldest = n.CreatedAt
		}
	}

	sum.AvgScoreDelta = totalDelta / float64(len(nodes))
	sum.OldestEntryAge = time.Since(oldest)

	// Top-3 Gene
	type gf struct {
		id    string
		count int
	}
	var gfList []gf
	for id, cnt := range geneFreq {
		gfList = append(gfList, gf{id: id, count: cnt})
	}
	sort.Slice(gfList, func(i, j int) bool { return gfList[i].count > gfList[j].count })
	for i, g := range gfList {
		if i >= 3 {
			break
		}
		sum.TopGeneIDs = append(sum.TopGeneIDs, g.id)
	}

	return sum, nil
}

// ---------------------------------------------------------------------------
// 向量嵌入（轻量级词袋嵌入，避免外部依赖）
// ---------------------------------------------------------------------------

// signalVocab 定义信号名称到向量维度的映射
// 生产中应替换为真正的语义嵌入（via Bifrost embedding API）
var signalVocab = []string{
	SignalRecurringError, SignalCriticalCrash, SignalPanic,
	SignalUserFeatureRequest, SignalCapabilityGap,
	SignalPerfBottleneck, SignalStableSuccessPlateau, SignalHighLatency, SignalResourceExhaustion,
	string(MutationRepair), string(MutationOptimize), string(MutationInnovate),
}

// buildEmbedding 构建信号 + Gene 的轻量词袋向量
func (m *MemoryGraph) buildEmbedding(signals []Signal, gene Gene) []float64 {
	vec := make([]float64, len(signalVocab))

	signalSet := make(map[string]int)
	for _, s := range signals {
		signalSet[s.Name]++
	}
	signalSet[string(gene.Category)]++

	for i, vocab := range signalVocab {
		if cnt, ok := signalSet[vocab]; ok {
			vec[i] = float64(cnt)
		}
	}

	return normalize(vec)
}

// summarizeSignals 将信号列表转换为自然语言摘要
func (m *MemoryGraph) summarizeSignals(signals []Signal) string {
	names := SignalNames(signals)
	if len(names) == 0 {
		return "no signals"
	}
	result := ""
	for i, n := range names {
		if i > 0 {
			result += ", "
		}
		result += n
		if i >= 4 {
			result += fmt.Sprintf(" (+%d more)", len(names)-5)
			break
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// 向量数学工具
// ---------------------------------------------------------------------------

// cosineSimilarity 计算两个向量的余弦相似度 [0, 1]
func cosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}

	var dot, normA, normB float64
	for i := 0; i < minLen; i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return dot / denom
}

// normalize 将向量归一化为单位向量
func normalize(vec []float64) []float64 {
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return vec
	}
	result := make([]float64, len(vec))
	for i, v := range vec {
		result[i] = v / norm
	}
	return result
}
