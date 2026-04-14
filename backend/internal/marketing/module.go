package marketing

import (
	"context"
	"log/slog"

	"gaas-platform/backend/internal/marketing/ads"
	"gaas-platform/backend/internal/marketing/analytics"
	"gaas-platform/backend/internal/marketing/api"
	"gaas-platform/backend/internal/marketing/content"
	"gaas-platform/backend/internal/marketing/crm"
	"gaas-platform/backend/internal/marketing/repository"
	"gaas-platform/backend/internal/marketing/social"
	"gaas-platform/backend/internal/marketing/types"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Module 营销模块
type Module struct {
	db               *gorm.DB
	repo             repository.Repository
	contentService   *content.Service
	socialService    *social.Service
	adsService       *ads.Service
	analyticsService *analytics.Service
	crmService       *crm.Service
	handler          *api.Handler
	logger           *slog.Logger
}

// NewModule 创建新的营销模块
func NewModule(db *gorm.DB, logger *slog.Logger) *Module {
	if logger == nil {
		logger = slog.Default()
	}

	// 初始化仓储
	repo := repository.NewGormRepository(db)

	// 初始化内容生成器 (使用 LiteLLM 网关)
	llmClient := content.NewLiteLLMClient()
	imageGen := content.NewLiteLLMImageClient()
	generator := content.NewGenerator(llmClient, imageGen, logger)

	// 初始化服务
	contentService := content.NewService(repo, generator)
	// socialService需要cronService，这里简化处理
	socialService := social.NewService(repo, nil, logger)
	// adsService使用Repository适配器
	adsService := ads.NewService(&adsRepositoryAdapter{repo: repo}, logger)
	// analyticsService需要eventStore，这里简化处理
	analyticsService := analytics.NewService(repo, nil, logger)
	crmService := crm.NewService(repo, logger)

	// 初始化处理器
	handler := api.NewHandler(contentService, socialService, adsService, analyticsService, crmService)

	return &Module{
		db:               db,
		repo:             repo,
		contentService:   contentService,
		socialService:    socialService,
		adsService:       adsService,
		analyticsService: analyticsService,
		crmService:       crmService,
		handler:          handler,
		logger:           logger,
	}
}

// AutoMigrate 自动迁移数据库表
func (m *Module) AutoMigrate() error {
	return m.db.AutoMigrate(
		&types.MarketingContent{},
		&types.ContentTemplate{},
		&types.ScheduledPost{},
		&types.SocialAccount{},
		&types.AdCampaign{},
		&types.AudienceSegment{},
		&types.CRMContact{},
	)
}

// RegisterRoutes 注册路由
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// Start 启动模块
func (m *Module) Start(ctx context.Context) error {
	m.logger.Info("starting marketing module")
	return nil
}

// Stop 停止模块
func (m *Module) Stop() error {
	m.logger.Info("stopping marketing module")
	return nil
}

// GetContentService 获取内容服务
func (m *Module) GetContentService() *content.Service {
	return m.contentService
}

// GetSocialService 获取社交服务
func (m *Module) GetSocialService() *social.Service {
	return m.socialService
}

// GetAdsService 获取广告服务
func (m *Module) GetAdsService() *ads.Service {
	return m.adsService
}

// GetAnalyticsService 获取分析服务
func (m *Module) GetAnalyticsService() *analytics.Service {
	return m.analyticsService
}

// GetCRMService 获取CRM服务
func (m *Module) GetCRMService() *crm.Service {
	return m.crmService
}

// adsRepositoryAdapter 适配器将 marketing repository 适配为 ads.Repository
type adsRepositoryAdapter struct {
	repo repository.Repository
}

func (a *adsRepositoryAdapter) CreateAdsCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	return a.repo.CreateCampaign(ctx, campaign)
}

func (a *adsRepositoryAdapter) GetAdsCampaign(ctx context.Context, id uuid.UUID) (*types.AdCampaign, error) {
	return a.repo.GetCampaign(ctx, id)
}

func (a *adsRepositoryAdapter) UpdateAdsCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	return a.repo.UpdateCampaign(ctx, campaign)
}

func (a *adsRepositoryAdapter) DeleteAdsCampaign(ctx context.Context, id uuid.UUID) error {
	return a.repo.DeleteCampaign(ctx, id)
}

func (a *adsRepositoryAdapter) ListAdsCampaigns(ctx context.Context, projectID uuid.UUID, status types.CampaignStatus, limit, offset int) ([]types.AdCampaign, int64, error) {
	return a.repo.ListCampaigns(ctx, projectID, status, limit, offset)
}
