package evolution

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// GeneRepository 接口（由 infrastructure 层实现）
// ---------------------------------------------------------------------------

// GeneRepository 定义基因存储的访问接口
// 遵循 Clean Architecture：repository 接口定义在领域层
type GeneRepository interface {
	// ListByUserID 返回用户私有基因 + 公共基因库
	ListByUserID(ctx context.Context, userID string) ([]Gene, error)
	// GetByID 按 ID 获取基因
	GetByID(ctx context.Context, id string) (*Gene, error)
	// Save 保存或更新基因
	Save(ctx context.Context, gene *Gene) error
	// IncrementUsage 原子地增加使用计数
	IncrementUsage(ctx context.Context, geneID string) error
	// UpdateSuccessRate 更新成功率
	UpdateSuccessRate(ctx context.Context, geneID string, rate float64) error
	// ListAppliedRecently 查询最近 N 秒内在某环境下应用过的基因 ID 列表
	ListAppliedRecently(ctx context.Context, agentID, envFingerprint string, withinSec int) ([]string, error)
}

// ---------------------------------------------------------------------------
// GeneMatchResult 基因匹配结果
// ---------------------------------------------------------------------------

// GeneMatchResult 代表一个候选基因及其匹配得分
type GeneMatchResult struct {
	Gene            Gene
	MatchScore      float64 // [0, 1] 匹配得分
	SignalCoverage  float64 // [0, 1] 信号覆盖率
	HistoricalScore float64 // 历史成功率加权分
}

// ---------------------------------------------------------------------------
// GeneSelector 基因选择器
// ---------------------------------------------------------------------------

// GeneSelector 根据当前信号从基因库中选取最合适的 Gene
type GeneSelector struct {
	repo   GeneRepository
	logger *slog.Logger
}

// NewGeneSelector 创建基因选择器
func NewGeneSelector(repo GeneRepository, logger *slog.Logger) *GeneSelector {
	if logger == nil {
		logger = slog.Default()
	}
	return &GeneSelector{repo: repo, logger: logger}
}

// Select 从基因库中选取最匹配当前信号的 Gene
//
// 选择逻辑：
//  1. 从仓储加载候选基因（用户私有 + 公共）
//  2. 对每个基因计算信号匹配分（词重叠 + 语义前缀）
//  3. 引入历史成功率加权
//  4. 过滤环境指纹冷却限制（防止在同一环境重复应用失败的 Gene）
//  5. 返回得分最高的 Gene（若无匹配则返回 nil）
func (s *GeneSelector) Select(
	ctx context.Context,
	signals []Signal,
	agentID, userID string,
	envFingerprint string,
	cfg EvolveConfig,
) (*GeneMatchResult, error) {
	genes, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("gene_selector: list genes: %w", err)
	}
	if len(genes) == 0 {
		s.logger.InfoContext(ctx, "gene_selector: no genes in library", "user_id", userID)
		return nil, nil
	}

	// 冷却过滤：查询最近 cooldown 期内在此环境已应用的 Gene ID
	// 使用最保守的 cooldown（取所有 Gene 的最大值）
	cooldownSec := 0
	for _, g := range genes {
		if g.Constraints.CooldownSeconds > cooldownSec {
			cooldownSec = g.Constraints.CooldownSeconds
		}
	}
	var recentlyApplied []string
	if cooldownSec > 0 && envFingerprint != "" {
		recentlyApplied, err = s.repo.ListAppliedRecently(ctx, agentID, envFingerprint, cooldownSec)
		if err != nil {
			s.logger.WarnContext(ctx, "gene_selector: failed to load recently applied",
				"error", err)
		}
	}
	cooledDown := make(map[string]struct{}, len(recentlyApplied))
	for _, id := range recentlyApplied {
		cooledDown[id] = struct{}{}
	}

	signalNames := SignalNames(signals)

	var results []GeneMatchResult
	for _, gene := range genes {
		// 跳过冷却中的 Gene
		if _, ok := cooledDown[gene.ID]; ok {
			continue
		}
		// 跳过环境指纹不匹配的 Gene（Gene 有指纹限制且与当前不同）
		if gene.Constraints.EnvFingerprint != "" &&
			gene.Constraints.EnvFingerprint != envFingerprint {
			continue
		}

		score := s.computeMatchScore(gene, signalNames, signals)
		if score.MatchScore <= 0 {
			continue
		}
		results = append(results, score)
	}

	if len(results) == 0 {
		s.logger.InfoContext(ctx, "gene_selector: no matching genes",
			"signals", signalNames,
			"agent_id", agentID,
		)
		return nil, nil
	}

	// 按综合得分排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].MatchScore > results[j].MatchScore
	})

	best := results[0]
	s.logger.InfoContext(ctx, "gene_selector: selected gene",
		"gene_id", best.Gene.ID,
		"gene_name", best.Gene.Name,
		"match_score", best.MatchScore,
		"signal_coverage", best.SignalCoverage,
	)
	return &best, nil
}

// RankAll 返回所有匹配的 Gene 及其得分（用于调试/可视化）
func (s *GeneSelector) RankAll(
	ctx context.Context,
	signals []Signal,
	userID string,
) ([]GeneMatchResult, error) {
	genes, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("gene_selector: list genes: %w", err)
	}

	signalNames := SignalNames(signals)
	var results []GeneMatchResult
	for _, gene := range genes {
		r := s.computeMatchScore(gene, signalNames, signals)
		results = append(results, r)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].MatchScore > results[j].MatchScore
	})
	return results, nil
}

// ---------------------------------------------------------------------------
// 匹配算法
// ---------------------------------------------------------------------------

// computeMatchScore 计算 Gene 与当前信号的综合得分
//
// 算法分三步：
//  1. signalCoverage：信号名称词重叠（Jaccard-like）+ 前缀匹配
//  2. historicalBonus：成功率加权（高成功率基因优先）
//  3. finalScore = 0.7 * signalCoverage + 0.3 * historicalBonus
func (s *GeneSelector) computeMatchScore(
	gene Gene,
	signalNames []string,
	signals []Signal,
) GeneMatchResult {
	// 1. 计算信号覆盖率
	coverage := s.signalCoverage(gene.SignalsMatch, signalNames, signals)

	// 2. 历史成功率加权（使用 sigmoid 平滑，避免样本太少时过度自信）
	historicalScore := s.historicalBonus(gene)

	// 3. 综合得分
	finalScore := 0.70*coverage + 0.30*historicalScore

	return GeneMatchResult{
		Gene:            gene,
		MatchScore:      finalScore,
		SignalCoverage:  coverage,
		HistoricalScore: historicalScore,
	}
}

// signalCoverage 计算信号覆盖率
// gene.SignalsMatch 中至少有一项与当前信号匹配才返回正值
func (s *GeneSelector) signalCoverage(
	geneSignals []string,
	currentSignalNames []string,
	signals []Signal,
) float64 {
	if len(geneSignals) == 0 || len(currentSignalNames) == 0 {
		return 0
	}

	// 构建当前信号的词集
	currentSet := make(map[string]struct{}, len(currentSignalNames)*2)
	for _, name := range currentSignalNames {
		currentSet[name] = struct{}{}
		// 也加入不带标签的基础名称（如 "recurring_error"）
		if idx := strings.Index(name, "["); idx != -1 {
			currentSet[name[:idx]] = struct{}{}
		}
	}
	// 加入原始 RawTag（如 "errsig:connection_timeout"）
	for _, sig := range signals {
		if sig.RawTag != "" {
			currentSet[sig.RawTag] = struct{}{}
		}
	}

	matched := 0
	for _, gSig := range geneSignals {
		if _, ok := currentSet[gSig]; ok {
			matched++
			continue
		}
		// 前缀匹配：gene 信号为 "errsig:" 通配符
		if gSig == SignalPrefixError {
			for k := range currentSet {
				if strings.HasPrefix(k, SignalPrefixError) {
					matched++
					break
				}
			}
		}
	}

	// Jaccard-like: matched / |gene_signals ∪ current_signals|
	union := len(geneSignals) + len(currentSet) - matched
	if union <= 0 {
		return 0
	}
	return float64(matched) / float64(union)
}

// historicalBonus 根据历史成功率和使用次数计算奖励分
// 使用 Wilson score interval 的简化版：避免样本不足时过度置信
func (s *GeneSelector) historicalBonus(gene Gene) float64 {
	if gene.UsageCount == 0 {
		// 新基因给予中等初始信任度
		return 0.5
	}
	// 简化 Wilson 下界：p - z*sqrt(p(1-p)/n) where z=1.0 (68% CI)
	p := gene.SuccessRate
	n := float64(gene.UsageCount)
	z := 1.0
	lower := p - z*math.Sqrt(p*(1-p)/n)
	if lower < 0 {
		lower = 0
	}
	return lower
}

// ---------------------------------------------------------------------------
// 环境指纹
// ---------------------------------------------------------------------------

// ComputeEnvFingerprint 计算环境指纹
// 将 agentID + 技能列表等上下文信息哈希为短字符串
// 用于防止在同一环境（相同配置）中重复应用失败的 Gene
func ComputeEnvFingerprint(agentID string, skillIDs []string, modelName string) string {
	parts := append([]string{agentID, modelName}, skillIDs...)
	h := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return fmt.Sprintf("%x", h[:8]) // 8 字节 = 16 hex chars
}

// ---------------------------------------------------------------------------
// 内置公共基因（引导期使用，待管理员从 Hub 补充）
// ---------------------------------------------------------------------------

// BuiltinGenes 返回系统内置的公共基因列表
// 生产环境中这些基因应存储在数据库，此处仅作为默认种子数据
func BuiltinGenes() []Gene {
	now := time.Now()
	return []Gene{
		{
			ID:           "builtin-repair-recurring-error",
			Type:         "Gene",
			Category:     MutationRepair,
			UserID:       "", // 公共
			Name:         "修复反复出现的错误",
			Description:  "当日志中检测到反复出现的相同错误时，生成修复提示词",
			SignalsMatch: []string{SignalRecurringError, SignalPrefixError},
			Strategy: []string{
				"分析错误的根本原因",
				"生成添加重试逻辑或错误处理的代码建议",
				"建议添加监控告警",
			},
			Constraints: GeneConstraints{
				MaxTokensPerMutation: 4000,
				RequireTests:         true,
				CooldownSeconds:      1800, // 30 分钟冷却
			},
			Validation:  []string{"错误率下降 50% 以上", "单元测试通过"},
			SuccessRate: 0.78,
			UsageCount:  25,
			Version:     1,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:           "builtin-optimize-stable-plateau",
			Type:         "Gene",
			Category:     MutationOptimize,
			UserID:       "",
			Name:         "稳定期性能优化",
			Description:  "在系统稳定运行时引入性能优化，如缓存、并发、索引优化",
			SignalsMatch: []string{SignalStableSuccessPlateau},
			Strategy: []string{
				"分析当前性能瓶颈",
				"建议缓存热点数据",
				"建议优化数据库查询",
				"评估并发处理改进空间",
			},
			Constraints: GeneConstraints{
				MaxTokensPerMutation: 6000,
				RequireTests:         true,
				CooldownSeconds:      7200, // 2 小时冷却
			},
			Validation:  []string{"P95 延迟降低 20%", "无新增错误"},
			EpigeneticMarks: []string{"production-safe", "requires-review"},
			SuccessRate: 0.72,
			UsageCount:  18,
			Version:     1,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:           "builtin-innovate-capability-gap",
			Type:         "Gene",
			Category:     MutationInnovate,
			UserID:       "",
			Name:         "能力空缺功能扩展",
			Description:  "当用户反馈存在能力空缺或功能需求时，生成新功能实现建议",
			SignalsMatch: []string{SignalCapabilityGap, SignalUserFeatureRequest},
			Strategy: []string{
				"分析用户需求的核心意图",
				"设计最小可行的新功能方案",
				"生成功能实现代码建议",
				"评估对现有功能的影响",
			},
			Constraints: GeneConstraints{
				MaxTokensPerMutation: 8000,
				RequireTests:         true,
				CooldownSeconds:      3600,
			},
			Validation:  []string{"新功能通过验收测试", "不破坏现有功能"},
			EpigeneticMarks: []string{"requires-review", "high-impact"},
			SuccessRate: 0.65,
			UsageCount:  12,
			Version:     1,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:           "builtin-repair-high-latency",
			Type:         "Gene",
			Category:     MutationRepair,
			UserID:       "",
			Name:         "高延迟修复",
			Description:  "检测到 P99 延迟超标时，分析并修复性能问题",
			SignalsMatch: []string{SignalHighLatency, SignalPerfBottleneck},
			Strategy: []string{
				"分析慢请求链路",
				"识别 N+1 查询问题",
				"建议添加数据库索引",
				"建议引入异步处理",
			},
			Constraints: GeneConstraints{
				MaxTokensPerMutation: 5000,
				RequireTests:         false,
				CooldownSeconds:      900, // 15 分钟
			},
			Validation:  []string{"P99 < 500ms"},
			SuccessRate: 0.81,
			UsageCount:  31,
			Version:     1,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
}
