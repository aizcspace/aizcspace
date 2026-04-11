package evolution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// CapsuleRepository 接口
// ---------------------------------------------------------------------------

// CapsuleRepository Capsule 的持久化接口
type CapsuleRepository interface {
	Save(ctx context.Context, capsule *Capsule) error
	GetByID(ctx context.Context, id string) (*Capsule, error)
	ListByUserID(ctx context.Context, userID string) ([]Capsule, error)
	UpdateHubAssetID(ctx context.Context, id, hubAssetID string) error
	IncrementApply(ctx context.Context, id string, success bool) error
}

// ---------------------------------------------------------------------------
// HubPublisher Hub 发布接口
// ---------------------------------------------------------------------------

// HubPublisher 将 Capsule 发布到 Hub 技能库的接口
// 由 infrastructure 层实现（HTTP 调用 Hub API）
type HubPublisher interface {
	// Publish 将 Capsule 作为公共技能发布到 Hub，返回 Hub 资产 ID
	Publish(ctx context.Context, capsule *Capsule) (assetID string, err error)
}

// ---------------------------------------------------------------------------
// Solidifier 固化模块
// ---------------------------------------------------------------------------

// Solidifier 将成功的进化经验封装为 Capsule，并可选地发布到 Hub 技能库
//
// 触发条件（二选一）：
//  1. 单次进化：accepted=true 且 scoreDelta 超过固化阈值
//  2. 聚合进化：某 Gene 在多次应用后成功率超过 SolidifyThreshold
//     且应用次数超过 SolidifyMinApplyCount
//
// 固化后的 Capsule 包含：
//   - 完整的 Gene 快照（当时版本）
//   - 验证证据（指标快照）
//   - 可选：发布到 Hub，供其他用户/Agent 复用
type Solidifier struct {
	capsuleRepo CapsuleRepository
	geneRepo    GeneRepository
	hubClient   *HubHTTPClient
	logger      *slog.Logger

	solidifyThreshold    float64
	solidifyMinApplyCount int
}

// NewSolidifier 创建固化模块
func NewSolidifier(
	capsuleRepo CapsuleRepository,
	geneRepo GeneRepository,
	hubURL string,
	cfg EvolveConfig,
	logger *slog.Logger,
) *Solidifier {
	if logger == nil {
		logger = slog.Default()
	}
	return &Solidifier{
		capsuleRepo:           capsuleRepo,
		geneRepo:              geneRepo,
		hubClient:             newHubHTTPClient(hubURL),
		logger:                logger,
		solidifyThreshold:     cfg.SolidifyThreshold,
		solidifyMinApplyCount: cfg.SolidifyMinApplyCount,
	}
}

// ---------------------------------------------------------------------------
// 核心方法
// ---------------------------------------------------------------------------

// TrySolidify 评估是否满足固化条件，若满足则创建 Capsule
//
// 调用时机：每次进化循环成功记录 OutcomeRecord 后
func (s *Solidifier) TrySolidify(
	ctx context.Context,
	gene Gene,
	outcome OutcomeRecord,
	validationEvidence map[string]interface{},
) (*Capsule, error) {
	// 单次固化条件：被接受且分数提升显著
	singleShouldSolidify := outcome.Accepted &&
		outcome.ScoreDelta >= s.solidifyThreshold

	// 聚合固化条件：Gene 历史成功率超阈值
	aggShouldSolidify := gene.SuccessRate >= s.solidifyThreshold &&
		gene.UsageCount >= s.solidifyMinApplyCount

	if !singleShouldSolidify && !aggShouldSolidify {
		return nil, nil
	}

	capsule := &Capsule{
		ID:             uuid.New().String(),
		SourceGeneID:   gene.ID,
		SourceEventID:  outcome.MutationID,
		UserID:         outcome.UserID,
		AgentID:        outcome.AgentID,
		Name:           fmt.Sprintf("Capsule: %s", gene.Name),
		Description:    s.buildDescription(gene, outcome),
		Category:       gene.Category,
		GeneSnapshot:   gene,
		ValidationEvidence: validationEvidence,
		IsPublic:       false, // 默认私有，用户可手动发布
		SuccessRate:    gene.SuccessRate,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.capsuleRepo.Save(ctx, capsule); err != nil {
		return nil, fmt.Errorf("solidifier: save capsule: %w", err)
	}

	s.logger.InfoContext(ctx, "solidifier: capsule created",
		"capsule_id", capsule.ID,
		"gene_id", gene.ID,
		"gene_name", gene.Name,
		"trigger", map[bool]string{true: "aggregate", false: "single"}[aggShouldSolidify],
	)

	return capsule, nil
}

// PublishToHub 将 Capsule 发布到 Hub 技能库（需用户授权）
func (s *Solidifier) PublishToHub(ctx context.Context, capsuleID, userID string) (*Capsule, error) {
	capsule, err := s.capsuleRepo.GetByID(ctx, capsuleID)
	if err != nil {
		return nil, fmt.Errorf("solidifier: get capsule: %w", err)
	}
	if capsule.UserID != userID {
		return nil, fmt.Errorf("solidifier: unauthorized: capsule belongs to different user")
	}
	if capsule.HubAssetID != "" {
		return capsule, nil // 已发布
	}

	assetID, err := s.hubClient.PublishSkill(ctx, capsule)
	if err != nil {
		return nil, fmt.Errorf("solidifier: publish to hub: %w", err)
	}

	if err := s.capsuleRepo.UpdateHubAssetID(ctx, capsuleID, assetID); err != nil {
		s.logger.WarnContext(ctx, "solidifier: failed to update hub asset id",
			"capsule_id", capsuleID,
			"asset_id", assetID,
			"error", err,
		)
	}

	capsule.HubAssetID = assetID
	capsule.IsPublic = true

	s.logger.InfoContext(ctx, "solidifier: capsule published to hub",
		"capsule_id", capsuleID,
		"asset_id", assetID,
	)
	return capsule, nil
}

// ApplyCapsule 从 Hub 将他人的 Capsule 应用到本地 Gene 库
// 这是 Gene 共享机制的核心：从 Hub 下载成功经验
func (s *Solidifier) ApplyCapsule(
	ctx context.Context,
	capsule *Capsule,
	userID string,
) (*Gene, error) {
	// 从 Capsule 的 GeneSnapshot 创建一个用户私有 Gene
	gene := capsule.GeneSnapshot
	gene.ID = uuid.New().String()
	gene.UserID = userID
	gene.AssetID = capsule.HubAssetID
	gene.SuccessRate = capsule.SuccessRate
	gene.UsageCount = 0 // 重置，在新用户环境下从零开始统计
	gene.CreatedAt = time.Now()
	gene.UpdatedAt = time.Now()

	if err := s.geneRepo.Save(ctx, &gene); err != nil {
		return nil, fmt.Errorf("solidifier: save gene from capsule: %w", err)
	}

	// 记录 Capsule 被应用
	if err := s.capsuleRepo.IncrementApply(ctx, capsule.ID, false); err != nil {
		s.logger.WarnContext(ctx, "solidifier: increment apply failed", "error", err)
	}

	s.logger.InfoContext(ctx, "solidifier: capsule applied",
		"capsule_id", capsule.ID,
		"new_gene_id", gene.ID,
		"user_id", userID,
	)
	return &gene, nil
}

// ---------------------------------------------------------------------------
// 辅助方法
// ---------------------------------------------------------------------------

func (s *Solidifier) buildDescription(gene Gene, outcome OutcomeRecord) string {
	return fmt.Sprintf(
		"固化自 Gene「%s」的成功进化经验。"+
			"触发信号: %v。"+
			"历史成功率: %.1f%%，已应用 %d 次。",
		gene.Name,
		SignalNames(outcome.Signals),
		gene.SuccessRate*100,
		gene.UsageCount,
	)
}

// ---------------------------------------------------------------------------
// HubHTTPClient Hub API HTTP 客户端
// ---------------------------------------------------------------------------

// hubPublishRequest Hub Skill 发布请求体
type hubPublishRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"`
	Tags        []string               `json:"tags"`
	Content     map[string]interface{} `json:"content"`
	IsPublic    bool                   `json:"is_public"`
}

// hubPublishResponse Hub Skill 发布响应
type hubPublishResponse struct {
	AssetID string `json:"asset_id"`
	URL     string `json:"url"`
}

// HubHTTPClient 通过 HTTP 调用 Hub API
type HubHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func newHubHTTPClient(baseURL string) *HubHTTPClient {
	return &HubHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// PublishSkill 将 Capsule 作为技能发布到 Hub
func (c *HubHTTPClient) PublishSkill(ctx context.Context, capsule *Capsule) (string, error) {
	tags := []string{
		string(capsule.Category),
		"evolution-capsule",
		"auto-generated",
	}
	tags = append(tags, capsule.GeneSnapshot.EpigeneticMarks...)

	content := map[string]interface{}{
		"gene_snapshot":       capsule.GeneSnapshot,
		"validation_evidence": capsule.ValidationEvidence,
		"success_rate":        capsule.SuccessRate,
	}

	reqBody := hubPublishRequest{
		Name:        capsule.Name,
		Description: capsule.Description,
		Category:    string(capsule.Category),
		Tags:        tags,
		Content:     content,
		IsPublic:    true,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("hub_client: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost,
		c.baseURL+"/api/v1/hub/skills", bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("hub_client: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("hub_client: do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("hub_client: status %d: %s", resp.StatusCode, string(data))
	}

	var result hubPublishResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("hub_client: decode response: %w", err)
	}
	return result.AssetID, nil
}
