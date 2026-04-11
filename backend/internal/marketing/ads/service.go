package ads

import (
	"context"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/marketing/types"

	"github.com/google/uuid"
)

// Repository 广告模块仓储接口
type Repository interface {
	CreateAdsCampaign(ctx context.Context, campaign *types.AdCampaign) error
	GetAdsCampaign(ctx context.Context, id uuid.UUID) (*types.AdCampaign, error)
	UpdateAdsCampaign(ctx context.Context, campaign *types.AdCampaign) error
	DeleteAdsCampaign(ctx context.Context, id uuid.UUID) error
	ListAdsCampaigns(ctx context.Context, projectID uuid.UUID, status types.CampaignStatus, limit, offset int) ([]types.AdCampaign, int64, error)
}

// AdPlatformClient 广告平台客户端接口
type AdPlatformClient interface {
	CreateCampaign(ctx context.Context, campaign *types.AdCampaign) (string, error)
	UpdateCampaign(ctx context.Context, externalID string, campaign *types.AdCampaign) error
	PauseCampaign(ctx context.Context, externalID string) error
	ResumeCampaign(ctx context.Context, externalID string) error
	GetMetrics(ctx context.Context, externalID string) (*types.CampaignMetrics, error)
}

// Service 广告服务
type Service struct {
	repo    Repository
	clients map[types.AdPlatform]AdPlatformClient
	logger  *slog.Logger
}

// NewService 创建新的广告服务
func NewService(repo Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:    repo,
		clients: make(map[types.AdPlatform]AdPlatformClient),
		logger:  logger,
	}
}

// RegisterClient 注册广告平台客户端
func (s *Service) RegisterClient(platform types.AdPlatform, client AdPlatformClient) {
	s.clients[platform] = client
}

// CreateCampaign 创建广告活动
func (s *Service) CreateCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	s.logger.Info("creating ad campaign", "name", campaign.Name, "platform", campaign.Platform)

	// 初始状态为草稿
	campaign.Status = types.CampaignStatusDraft
	campaign.Spent = 0

	// 保存到数据库
	if err := s.repo.CreateAdsCampaign(ctx, campaign); err != nil {
		return fmt.Errorf("failed to create campaign: %w", err)
	}

	return nil
}

// LaunchCampaign 启动广告活动
func (s *Service) LaunchCampaign(ctx context.Context, campaignID uuid.UUID) error {
	s.logger.Info("launching campaign", "campaign_id", campaignID)

	campaign, err := s.repo.GetAdsCampaign(ctx, campaignID)
	if err != nil {
		return err
	}

	// 检查状态
	if campaign.Status != types.CampaignStatusDraft {
		return fmt.Errorf("campaign must be in draft status to launch")
	}

	// 调用外部平台API创建广告
	client, ok := s.clients[campaign.Platform]
	if !ok {
		return fmt.Errorf("no client registered for platform: %s", campaign.Platform)
	}

	externalID, err := client.CreateCampaign(ctx, campaign)
	if err != nil {
		return fmt.Errorf("failed to create campaign on %s: %w", campaign.Platform, err)
	}

	campaign.ExternalID = externalID
	campaign.Status = types.CampaignStatusActive

	// 更新数据库
	if err := s.repo.UpdateAdsCampaign(ctx, campaign); err != nil {
		return err
	}

	return nil
}

// GetCampaign 获取广告活动
func (s *Service) GetCampaign(ctx context.Context, id uuid.UUID) (*types.AdCampaign, error) {
	campaign, err := s.repo.GetAdsCampaign(ctx, id)
	if err != nil {
		return nil, err
	}

	// 同步外部平台数据
	if campaign.ExternalID != "" {
		if client, ok := s.clients[campaign.Platform]; ok {
			metrics, err := client.GetMetrics(ctx, campaign.ExternalID)
			if err == nil {
				campaign.Metrics = *metrics
			}
		}
	}

	return campaign, nil
}

// UpdateCampaign 更新广告活动
func (s *Service) UpdateCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	// 如果活动已在外部平台创建，需要同步更新
	if campaign.ExternalID != "" {
		if client, ok := s.clients[campaign.Platform]; ok {
			if err := client.UpdateCampaign(ctx, campaign.ExternalID, campaign); err != nil {
				s.logger.Error("failed to update campaign on platform", "error", err)
				// 继续更新本地数据
			}
		}
	}

	return s.repo.UpdateAdsCampaign(ctx, campaign)
}

// DeleteCampaign 删除广告活动
func (s *Service) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	campaign, err := s.repo.GetAdsCampaign(ctx, id)
	if err != nil {
		return err
	}

	// 如果活动正在运行，先暂停
	if campaign.Status == types.CampaignStatusActive {
		if err := s.PauseCampaign(ctx, id); err != nil {
			s.logger.Error("failed to pause campaign before deletion", "error", err)
		}
	}

	return s.repo.DeleteAdsCampaign(ctx, id)
}

// ListCampaigns 列出广告活动
func (s *Service) ListCampaigns(ctx context.Context, projectID uuid.UUID, status types.CampaignStatus, limit, offset int) ([]types.AdCampaign, int64, error) {
	return s.repo.ListAdsCampaigns(ctx, projectID, status, limit, offset)
}

// PauseCampaign 暂停广告活动
func (s *Service) PauseCampaign(ctx context.Context, campaignID uuid.UUID) error {
	campaign, err := s.repo.GetAdsCampaign(ctx, campaignID)
	if err != nil {
		return err
	}

	if campaign.Status != types.CampaignStatusActive {
		return fmt.Errorf("campaign must be active to pause")
	}

	// 调用外部平台API暂停
	if campaign.ExternalID != "" {
		if client, ok := s.clients[campaign.Platform]; ok {
			if err := client.PauseCampaign(ctx, campaign.ExternalID); err != nil {
				s.logger.Error("failed to pause campaign on platform", "error", err)
				// 继续更新本地状态
			}
		}
	}

	campaign.Status = types.CampaignStatusPaused
	return s.repo.UpdateAdsCampaign(ctx, campaign)
}

// ResumeCampaign 恢复广告活动
func (s *Service) ResumeCampaign(ctx context.Context, campaignID uuid.UUID) error {
	campaign, err := s.repo.GetAdsCampaign(ctx, campaignID)
	if err != nil {
		return err
	}

	if campaign.Status != types.CampaignStatusPaused {
		return fmt.Errorf("campaign must be paused to resume")
	}

	// 调用外部平台API恢复
	if campaign.ExternalID != "" {
		if client, ok := s.clients[campaign.Platform]; ok {
			if err := client.ResumeCampaign(ctx, campaign.ExternalID); err != nil {
				s.logger.Error("failed to resume campaign on platform", "error", err)
				// 继续更新本地状态
			}
		}
	}

	campaign.Status = types.CampaignStatusActive
	return s.repo.UpdateAdsCampaign(ctx, campaign)
}

// GetCampaignMetrics 获取广告活动指标
func (s *Service) GetCampaignMetrics(ctx context.Context, campaignID uuid.UUID) (*types.CampaignMetrics, error) {
	campaign, err := s.repo.GetAdsCampaign(ctx, campaignID)
	if err != nil {
		return nil, err
	}

	if campaign.ExternalID == "" {
		return &campaign.Metrics, nil
	}

	client, ok := s.clients[campaign.Platform]
	if !ok {
		return &campaign.Metrics, nil
	}

	metrics, err := client.GetMetrics(ctx, campaign.ExternalID)
	if err != nil {
		s.logger.Error("failed to get campaign metrics", "error", err)
		return &campaign.Metrics, nil
	}

	// 更新本地数据
	campaign.Metrics = *metrics
	if err := s.repo.UpdateAdsCampaign(ctx, campaign); err != nil {
		s.logger.Error("failed to update campaign metrics", "error", err)
	}

	return metrics, nil
}

// CalculateROI 计算广告ROI
func (s *Service) CalculateROI(ctx context.Context, campaignID uuid.UUID) (float64, error) {
	metrics, err := s.GetCampaignMetrics(ctx, campaignID)
	if err != nil {
		return 0, err
	}

	campaign, err := s.repo.GetAdsCampaign(ctx, campaignID)
	if err != nil {
		return 0, err
	}

	if campaign.Spent == 0 {
		return 0, nil
	}

	// 假设每个转化的价值为平均订单价值 (AOV)
	// 实际应用中应该从订单系统获取
	aov := 50.0 // 假设AOV为50
	revenue := float64(metrics.Conversions) * aov

	roi := (revenue - campaign.Spent) / campaign.Spent
	return roi, nil
}

// GetAggregatedMetrics 获取聚合指标
func (s *Service) GetAggregatedMetrics(ctx context.Context, projectID uuid.UUID, campaignIDs []uuid.UUID) (*types.CampaignMetrics, error) {
	var aggregated types.CampaignMetrics

	for _, campaignID := range campaignIDs {
		metrics, err := s.GetCampaignMetrics(ctx, campaignID)
		if err != nil {
			s.logger.Error("failed to get metrics for campaign", "campaign_id", campaignID, "error", err)
			continue
		}

		aggregated.Impressions += metrics.Impressions
		aggregated.Clicks += metrics.Clicks
		aggregated.Conversions += metrics.Conversions
	}

	// 计算聚合CTR和CVR
	if aggregated.Impressions > 0 {
		aggregated.CTR = float64(aggregated.Clicks) / float64(aggregated.Impressions) * 100
	}
	if aggregated.Clicks > 0 {
		aggregated.CVR = float64(aggregated.Conversions) / float64(aggregated.Clicks) * 100
	}

	return &aggregated, nil
}

// BudgetAllocation 预算分配建议
type BudgetAllocation struct {
	Platform   types.AdPlatform `json:"platform"`
	Percentage float64          `json:"percentage"`
	Reason     string           `json:"reason"`
}

// RecommendBudgetAllocation 推荐预算分配
func (s *Service) RecommendBudgetAllocation(ctx context.Context, projectID uuid.UUID, totalBudget float64) ([]BudgetAllocation, error) {
	// 获取历史活动数据
	campaigns, _, err := s.repo.ListAdsCampaigns(ctx, projectID, "", 100, 0)
	if err != nil {
		return nil, err
	}

	// 按平台统计历史表现
	platformStats := make(map[types.AdPlatform]struct {
		campaigns  int
		avgCTR     float64
		avgCVR     float64
		totalSpent float64
	})

	for _, campaign := range campaigns {
		stats := platformStats[campaign.Platform]
		stats.campaigns++
		stats.avgCTR += campaign.Metrics.CTR
		stats.avgCVR += campaign.Metrics.CVR
		stats.totalSpent += campaign.Spent
		platformStats[campaign.Platform] = stats
	}

	// 计算推荐分配
	var allocations []BudgetAllocation
	for platform, stats := range platformStats {
		if stats.campaigns == 0 {
			continue
		}

		avgCTR := stats.avgCTR / float64(stats.campaigns)
		avgCVR := stats.avgCVR / float64(stats.campaigns)

		// 基于历史表现计算权重
		score := avgCTR*0.3 + avgCVR*0.7

		allocations = append(allocations, BudgetAllocation{
			Platform:   platform,
			Percentage: score,
			Reason:     fmt.Sprintf("Historical CTR: %.2f%%, CVR: %.2f%%", avgCTR, avgCVR),
		})
	}

	// 归一化百分比
	var totalScore float64
	for _, alloc := range allocations {
		totalScore += alloc.Percentage
	}

	if totalScore > 0 {
		for i := range allocations {
			allocations[i].Percentage = allocations[i].Percentage / totalScore * 100
		}
	}

	return allocations, nil
}
