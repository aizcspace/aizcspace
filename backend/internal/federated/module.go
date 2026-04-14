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

	// 初始化API Handler，使用适配器连接 coordinator 和 clientManager
	var coordAdapter api.CoordinatorInterface
	if coordinator != nil {
		coordAdapter = &coordinatorAdapter{coordinator: coordinator}
	}
	var clientAdapter api.ClientManagerInterface
	if clientMgr != nil {
		clientAdapter = &clientManagerAdapter{manager: clientMgr}
	}
	handler := api.NewHandler(contributionSvc, rewardSvc, coordAdapter, clientAdapter, aggregatorSvc, distributorSvc, gradientMgr)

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

// coordinatorAdapter adapts *FederatedCoordinator to api.CoordinatorInterface
type coordinatorAdapter struct {
	coordinator *FederatedCoordinator
}

func (a *coordinatorAdapter) StartRound(ctx context.Context) (*api.TrainingRound, error) {
	round, err := a.coordinator.StartRound(ctx)
	if err != nil {
		return nil, err
	}
	return &api.TrainingRound{
		ID:                   round.ID,
		TaskID:               round.TaskID,
		RoundNumber:          round.RoundNumber,
		Status:               string(round.Status),
		GlobalModelID:        round.GlobalModelID,
		MinClients:           round.MinClients,
		TargetClients:        round.TargetClients,
		ParticipatingClients: round.ParticipatedClients,
	}, nil
}

func (a *coordinatorAdapter) SubmitUpdate(update *api.ModelUpdate) error {
	fedUpdate := &ModelUpdate{
		ID:           update.ID,
		ClientID:     update.ClientID,
		TaskID:       update.TaskID,
		RoundNumber:  update.RoundNumber,
		ModelVersion: update.ModelVersion,
		Parameters:   update.Parameters,
		SamplesCount: update.SamplesCount,
		Loss:         update.Loss,
		Accuracy:     update.Accuracy,
		TrainingTime: update.TrainingTime,
	}
	return a.coordinator.SubmitUpdate(fedUpdate)
}

func (a *coordinatorAdapter) AggregateModels(ctx context.Context) (*service.GlobalModel, error) {
	return a.coordinator.AggregateModels(ctx)
}

func (a *coordinatorAdapter) GetRoundStatus() (*api.TrainingRound, map[string]*api.ModelUpdate, error) {
	round, updates, err := a.coordinator.GetRoundStatus()
	if err != nil {
		return nil, nil, err
	}
	apiRound := &api.TrainingRound{
		ID:                   round.ID,
		TaskID:               round.TaskID,
		RoundNumber:          round.RoundNumber,
		Status:               string(round.Status),
		GlobalModelID:        round.GlobalModelID,
		MinClients:           round.MinClients,
		TargetClients:        round.TargetClients,
		ParticipatingClients: round.ParticipatedClients,
	}
	apiUpdates := make(map[string]*api.ModelUpdate, len(updates))
	for k, v := range updates {
		apiUpdates[k] = &api.ModelUpdate{
			ID:           v.ID,
			ClientID:     v.ClientID,
			TaskID:       v.TaskID,
			RoundNumber:  v.RoundNumber,
			ModelVersion: v.ModelVersion,
			Parameters:   v.Parameters,
			SamplesCount: v.SamplesCount,
			Loss:         v.Loss,
			Accuracy:     v.Accuracy,
			TrainingTime: v.TrainingTime,
		}
	}
	return apiRound, apiUpdates, nil
}

func (a *coordinatorAdapter) GetTaskID() string {
	return a.coordinator.TaskID
}

func (a *coordinatorAdapter) GetModelStore() service.ModelStore {
	return a.coordinator.modelStore
}

// clientManagerAdapter adapts *ClientManager to api.ClientManagerInterface
type clientManagerAdapter struct {
	manager *ClientManager
}

func (a *clientManagerAdapter) RegisterClient(ctx context.Context, userID string, minerID string, address string, initialVersion string) (*api.ClientInfo, error) {
	client, err := a.manager.RegisterClient(ctx, &RegisterClientRequest{
		UserID:         userID,
		MinerID:        minerID,
		Address:        address,
		InitialVersion: initialVersion,
	})
	if err != nil {
		return nil, err
	}
	return federatedClientToAPI(client), nil
}

func (a *clientManagerAdapter) UnregisterClient(ctx context.Context, clientID string) error {
	return a.manager.UnregisterClient(ctx, clientID)
}

func (a *clientManagerAdapter) UpdateHeartbeat(ctx context.Context, clientID string) error {
	return a.manager.UpdateHeartbeat(ctx, clientID)
}

func (a *clientManagerAdapter) GetClientsByUser(userID string) []*api.ClientInfo {
	clients := a.manager.GetClientsByUser(userID)
	result := make([]*api.ClientInfo, len(clients))
	for i, c := range clients {
		result[i] = federatedClientToAPI(c)
	}
	return result
}

func (a *clientManagerAdapter) GetClientsByMiner(minerID string) []*api.ClientInfo {
	clients := a.manager.GetClientsByMiner(minerID)
	result := make([]*api.ClientInfo, len(clients))
	for i, c := range clients {
		result[i] = federatedClientToAPI(c)
	}
	return result
}

func (a *clientManagerAdapter) GetAllClients() []*api.ClientInfo {
	clients := a.manager.GetAllClients()
	result := make([]*api.ClientInfo, len(clients))
	for i, c := range clients {
		result[i] = federatedClientToAPI(c)
	}
	return result
}

func (a *clientManagerAdapter) GetClientStats() api.ClientStats {
	stats := a.manager.GetClientStats()
	return api.ClientStats{
		TotalClients:    stats.TotalClients,
		ActiveClients:   stats.ActiveClients,
		TrainingClients: stats.TrainingClients,
		IdleClients:     stats.IdleClients,
		OfflineClients:  stats.OfflineClients,
		BannedClients:   stats.BannedClients,
	}
}

func federatedClientToAPI(c *FederatedClient) *api.ClientInfo {
	return &api.ClientInfo{
		ID:            c.ID,
		UserID:        c.UserID,
		MinerID:       c.MinerID,
		Address:       c.Address,
		Status:        string(c.Status),
		LastHeartbeat: c.LastHeartbeat.Unix(),
		ModelVersion:  c.ModelVersion,
		RoundNumber:   c.RoundNumber,
		Capabilities: api.ClientCapabilities{
			SupportsDP:        c.Capabilities.SupportsDP,
			SupportsSecureAgg: c.Capabilities.SupportsSecureAgg,
			MaxModelSize:      c.Capabilities.MaxModelSize,
			Bandwidth:         c.Capabilities.Bandwidth,
		},
		HardwareInfo: api.HardwareInfo{
			CPU:      c.HardwareInfo.CPU,
			CPUCores: c.HardwareInfo.CPUCores,
			MemoryGB: c.HardwareInfo.MemoryGB,
			GPU:      c.HardwareInfo.GPU,
			GPUCount: c.HardwareInfo.GPUCount,
		},
	}
}
