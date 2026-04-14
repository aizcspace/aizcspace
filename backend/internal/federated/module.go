package federated

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/federated/api"
	"gaas-platform/backend/internal/federated/service"
	"gaas-platform/backend/internal/federated/store"
	"gaas-platform/backend/internal/federated/tracker"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module 联邦学习模块
type Module struct {
	// 核心组件
	Coordinator      *FederatedCoordinator
	ClientManager    *ClientManager
	MinerIntegration *MinerIntegration

	// 服务层
	AggregatorSvc    *service.AggregatorService
	ContributionSvc  *service.ContributionService
	DistributorSvc   *service.DistributorService
	RewardSvc        *service.RewardService

	// 追踪器
	PrivacyMgr       *tracker.PrivacyManager
	GradientMgr      *tracker.GradientManager

	// 存储层
	ContributionRepo *store.ContributionRepository
	RewardRepo       *store.RewardRepository

	// API
	APIHandler       *api.Handler

	// 配置
	Config           *ModuleConfig
	Logger           *slog.Logger
}

// ModuleConfig 模块配置
type ModuleConfig struct {
	DB              *gorm.DB
	Logger          *slog.Logger
	EncryptionKey   []byte

	// 联邦学习配置
	CoordinatorConfig *CoordinatorConfig
	PrivacyConfig     *tracker.PrivacyConfig
	ClientConfig      *ClientManagerConfig
}

// NewModule 创建联邦学习模块
func NewModule(cfg *ModuleConfig) (*Module, error) {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	// 初始化存储层
	contributionRepo := store.NewContributionRepository(cfg.DB)
	rewardRepo := store.NewRewardRepository(cfg.DB)

	// 自动迁移数据库表
	if err := contributionRepo.AutoMigrate(); err != nil {
		return nil, err
	}
	if err := rewardRepo.AutoMigrate(); err != nil {
		return nil, err
	}

	// 初始化服务层
	calc := service.NewCalculator(service.DefaultContributionRatio)
	contributionSvc := service.NewContributionService(contributionRepo)
	rewardSvc := service.NewRewardService(contributionRepo, rewardRepo, calc)

	// 初始化追踪器
	privacyMgr := tracker.NewPrivacyManager(cfg.PrivacyConfig)

	// 初始化客户端管理器
	clientMgr := NewClientManager(cfg.ClientConfig, privacyMgr)

	// 初始化模型存储（使用内存存储，生产环境应使用数据库存储）
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()

	// 初始化梯度存储
	gradientStore := tracker.NewMemoryGradientStore()

	// 初始化梯度管理器
	gradientMgr := tracker.NewGradientManager(gradientStore, string(cfg.EncryptionKey))

	// 初始化聚合服务
	aggregatorCfg := service.DefaultAggregatorConfig()
	if cfg.CoordinatorConfig != nil {
		aggregatorCfg.DefaultStrategy = cfg.CoordinatorConfig.AggregationAlg
	}
	aggregatorSvc := service.NewAggregatorService(modelStore, jobStore, gradientStore, aggregatorCfg)

	// 初始化协调器
	var coordinator *FederatedCoordinator
	if cfg.CoordinatorConfig != nil {
		coordinator = NewFederatedCoordinator(
			cfg.CoordinatorConfig,
			modelStore,
			jobStore,
			gradientStore,
		)
	}

	// 初始化分发服务
	distStore := service.NewMemoryDistributionStore()
	distributorSvc := service.NewDistributorService(modelStore, distStore, nil)

	// 初始化矿工集成（可选）
	var minerIntegration *MinerIntegration
	// minerIntegration 将在外部设置 MinerService 后初始化

	// 初始化API Handler (简化版本，暂时不传入coordinator和clientManager)
	// TODO: 实现适配器来连接接口
	handler := api.NewHandler(contributionSvc, rewardSvc, nil, nil, aggregatorSvc, distributorSvc, gradientMgr)

	module := &Module{
		Coordinator:      coordinator,
		ClientManager:    clientMgr,
		MinerIntegration: minerIntegration,
		AggregatorSvc:    aggregatorSvc,
		ContributionSvc:  contributionSvc,
		DistributorSvc:   distributorSvc,
		RewardSvc:        rewardSvc,
		PrivacyMgr:       privacyMgr,
		GradientMgr:      gradientMgr,
		ContributionRepo: contributionRepo,
		RewardRepo:       rewardRepo,
		APIHandler:       handler,
		Config:           cfg,
		Logger:           cfg.Logger,
	}

	return module, nil
}

// SetMinerService 设置矿工服务（用于集成）
func (m *Module) SetMinerService(minerService MinerService) {
	m.MinerIntegration = NewMinerIntegration(m.ClientManager, minerService, m.Logger)
}

// RegisterRoutes 注册路由
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	api.RegisterRoutes(router, m.APIHandler)
}

// Start 启动模块
func (m *Module) Start(ctx context.Context) error {
	m.Logger.Info("starting federated learning module")

	// 启动客户端管理器清理任务
	m.ClientManager.StartCleanupJob()

	// 启动矿工集成同步（如果配置了矿工服务）
	if m.MinerIntegration != nil {
		go m.minerSyncLoop(ctx)
	}

	m.Logger.Info("federated learning module started")
	return nil
}

// Stop 停止模块
func (m *Module) Stop() error {
	m.Logger.Info("stopping federated learning module")

	// 停止客户端管理器
	m.ClientManager.Stop()

	// 停止协调器
	if m.Coordinator != nil {
		m.Coordinator.Stop()
	}

	m.Logger.Info("federated learning module stopped")
	return nil
}

// StartTrainingRound 开始训练轮次
func (m *Module) StartTrainingRound(ctx context.Context) (*TrainingRound, error) {
	if m.Coordinator == nil {
		return nil, ErrCoordinatorNotInitialized
	}
	return m.Coordinator.StartRound(ctx)
}

// AggregateModels 聚合模型
func (m *Module) AggregateModels(ctx context.Context) (*service.GlobalModel, error) {
	if m.Coordinator == nil {
		return nil, ErrCoordinatorNotInitialized
	}
	return m.Coordinator.AggregateModels(ctx)
}

// GetTrainingStatus 获取训练状态
func (m *Module) GetTrainingStatus() (*TrainingRound, map[string]*ModelUpdate, error) {
	if m.Coordinator == nil {
		return nil, nil, ErrCoordinatorNotInitialized
	}
	return m.Coordinator.GetRoundStatus()
}

// RegisterClient 注册客户端
func (m *Module) RegisterClient(ctx context.Context, req *RegisterClientRequest) (*FederatedClient, error) {
	return m.ClientManager.RegisterClient(ctx, req)
}

// UnregisterClient 注销客户端
func (m *Module) UnregisterClient(ctx context.Context, clientID string) error {
	return m.ClientManager.UnregisterClient(ctx, clientID)
}

// SubmitModelUpdate 提交模型更新
func (m *Module) SubmitModelUpdate(update *ModelUpdate) error {
	if m.Coordinator == nil {
		return ErrCoordinatorNotInitialized
	}
	return m.Coordinator.SubmitUpdate(update)
}

// GetGlobalModel 获取全局模型
func (m *Module) GetGlobalModel(ctx context.Context) (*service.GlobalModel, error) {
	if m.Coordinator == nil {
		return nil, ErrCoordinatorNotInitialized
	}
	return m.Coordinator.modelStore.GetLatestModel(m.Coordinator.TaskID)
}

// GetClientStats 获取客户端统计
func (m *Module) GetClientStats() ClientStats {
	return m.ClientManager.GetClientStats()
}

// DistributeModel 分发模型给客户端
func (m *Module) DistributeModel(ctx context.Context, userID string, taskID string) (*service.ModelDistribution, error) {
	return m.DistributorSvc.DistributeModel(ctx, userID, taskID)
}

// GetPrivacyReport 获取隐私报告
func (m *Module) GetPrivacyReport(userID string) *tracker.PrivacyReport {
	return m.PrivacyMgr.GetUserPrivacyReport(userID)
}

// minerSyncLoop 矿工同步循环
func (m *Module) minerSyncLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := m.MinerIntegration.SyncMinerStatus(ctx); err != nil {
				m.Logger.Warn("failed to sync miner status", "error", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

// Errors
var (
	ErrCoordinatorNotInitialized = errors.New("coordinator not initialized")
)
