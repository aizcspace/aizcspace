package federated

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/federated/service"
	"gaas-platform/backend/internal/federated/tracker"
)

// ClientStatus 客户端状态
type ClientStatus string

const (
	ClientStatusIdle       ClientStatus = "idle"
	ClientStatusTraining   ClientStatus = "training"
	ClientStatusUploading  ClientStatus = "uploading"
	ClientStatusOffline    ClientStatus = "offline"
	ClientStatusBanned     ClientStatus = "banned"
)

// TrainingRoundStatus 训练轮次状态
type TrainingRoundStatus string

const (
	RoundStatusPending    TrainingRoundStatus = "pending"
	RoundStatusActive     TrainingRoundStatus = "active"
	RoundStatusAggregating TrainingRoundStatus = "aggregating"
	RoundStatusCompleted  TrainingRoundStatus = "completed"
	RoundStatusFailed     TrainingRoundStatus = "failed"
)

// FederatedClient 联邦学习客户端
type FederatedClient struct {
	ID            string       `json:"id" gorm:"primaryKey"`
	UserID        string       `json:"user_id" gorm:"index"`
	MinerID       string       `json:"miner_id" gorm:"index"` // 关联的矿工ID
	Address       string       `json:"address"`               // 客户端地址
	Status        ClientStatus `json:"status"`
	LastHeartbeat time.Time    `json:"last_heartbeat"`
	ModelVersion  string       `json:"model_version"`
	RoundNumber   int          `json:"round_number"`
	Capabilities  ClientCapabilities `json:"capabilities" gorm:"type:jsonb"`
	HardwareInfo  HardwareInfo       `json:"hardware_info" gorm:"type:jsonb"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// ClientCapabilities 客户端能力
type ClientCapabilities struct {
	SupportsDP       bool    `json:"supports_dp"`       // 支持差分隐私
	SupportsSecureAgg bool   `json:"supports_secure_agg"` // 支持安全聚合
	MaxModelSize     int64   `json:"max_model_size"`    // 最大模型大小
	Bandwidth        int64   `json:"bandwidth"`         // 带宽(Kbps)
}

// HardwareInfo 硬件信息
type HardwareInfo struct {
	CPU       string `json:"cpu"`
	CPUCores  int    `json:"cpu_cores"`
	MemoryGB  int    `json:"memory_gb"`
	GPU       string `json:"gpu,omitempty"`
	GPUCount  int    `json:"gpu_count,omitempty"`
}

// TrainingRound 训练轮次
type TrainingRound struct {
	ID              string              `json:"id" gorm:"primaryKey"`
	TaskID          string              `json:"task_id" gorm:"index"`
	RoundNumber     int                 `json:"round_number"`
	Status          TrainingRoundStatus `json:"status"`
	GlobalModelID   string              `json:"global_model_id"`
	MinClients      int                 `json:"min_clients"`
	TargetClients   int                 `json:"target_clients"`
	ParticipatedClients int             `json:"participated_clients"`
	AggregationStrategy service.AggregationStrategy `json:"aggregation_strategy"`
	StartedAt       *time.Time          `json:"started_at"`
	CompletedAt     *time.Time          `json:"completed_at"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

// ModelUpdate 模型更新
type ModelUpdate struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	ClientID     string    `json:"client_id" gorm:"index"`
	TaskID       string    `json:"task_id" gorm:"index"`
	RoundNumber  int       `json:"round_number"`
	ModelVersion string    `json:"model_version"`
	Parameters   []float64 `json:"parameters" gorm:"type:jsonb"`
	SamplesCount int       `json:"samples_count"`
	Loss         float64   `json:"loss"`
	Accuracy     float64   `json:"accuracy"`
	TrainingTime int64     `json:"training_time_ms"`
	Checksum     string    `json:"checksum"`
	Verified     bool      `json:"verified"`
	CreatedAt    time.Time `json:"created_at"`
}

// FederatedCoordinator 联邦学习协调器
type FederatedCoordinator struct {
	RoundID        int
	TaskID         string
	GlobalModel    *service.GlobalModel
	Clients        map[string]*FederatedClient
	MinClients     int
	TargetClients  int
	AggregationAlg service.AggregationStrategy

	// 依赖服务
	modelStore    service.ModelStore
	jobStore      service.JobStore
	aggregatorSvc *service.AggregatorService
	privacyMgr    *tracker.PrivacyManager
	logger        *slog.Logger

	// 当前轮次
	currentRound  *TrainingRound
	updates       map[string]*ModelUpdate // clientID -> update

	// 控制
	mu            sync.RWMutex
	stopCh        chan struct{}
	isRunning     bool
}

// CoordinatorConfig 协调器配置
type CoordinatorConfig struct {
	TaskID            string
	MinClients        int
	TargetClients     int
	AggregationAlg    service.AggregationStrategy
	PrivacyConfig     *tracker.PrivacyConfig
	Logger            *slog.Logger
}

// DefaultCoordinatorConfig 默认协调器配置
func DefaultCoordinatorConfig(taskID string) *CoordinatorConfig {
	return &CoordinatorConfig{
		TaskID:         taskID,
		MinClients:     3,
		TargetClients:  10,
		AggregationAlg: service.FedAvg,
		PrivacyConfig:  tracker.DefaultPrivacyConfig(),
	}
}

// NewFederatedCoordinator 创建联邦学习协调器
func NewFederatedCoordinator(
	cfg *CoordinatorConfig,
	modelStore service.ModelStore,
	jobStore service.JobStore,
	gradientStore tracker.GradientStore,
) *FederatedCoordinator {
	if cfg == nil {
		cfg = DefaultCoordinatorConfig("default-task")
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	aggregatorCfg := service.DefaultAggregatorConfig()
	aggregatorCfg.DefaultStrategy = cfg.AggregationAlg

	return &FederatedCoordinator{
		TaskID:         cfg.TaskID,
		MinClients:     cfg.MinClients,
		TargetClients:  cfg.TargetClients,
		AggregationAlg: cfg.AggregationAlg,
		modelStore:     modelStore,
		jobStore:       jobStore,
		aggregatorSvc:  service.NewAggregatorService(modelStore, jobStore, gradientStore, aggregatorCfg),
		privacyMgr:     tracker.NewPrivacyManager(cfg.PrivacyConfig),
		logger:         cfg.Logger,
		Clients:        make(map[string]*FederatedClient),
		updates:        make(map[string]*ModelUpdate),
		stopCh:         make(chan struct{}),
	}
}

// RegisterClient 注册客户端
func (fc *FederatedCoordinator) RegisterClient(client *FederatedClient) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if client.ID == "" {
		return errors.New("client ID is required")
	}

	client.Status = ClientStatusIdle
	client.LastHeartbeat = time.Now()
	client.CreatedAt = time.Now()
	client.UpdatedAt = time.Now()

	fc.Clients[client.ID] = client
	fc.logger.Info("client registered", "client_id", client.ID, "miner_id", client.MinerID)

	return nil
}

// UnregisterClient 注销客户端
func (fc *FederatedCoordinator) UnregisterClient(clientID string) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if _, ok := fc.Clients[clientID]; !ok {
		return errors.New("client not found")
	}

	delete(fc.Clients, clientID)
	fc.logger.Info("client unregistered", "client_id", clientID)

	return nil
}

// UpdateClientHeartbeat 更新客户端心跳
func (fc *FederatedCoordinator) UpdateClientHeartbeat(clientID string) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	client, ok := fc.Clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	client.LastHeartbeat = time.Now()
	client.Status = ClientStatusIdle

	return nil
}

// GetActiveClients 获取活跃客户端
func (fc *FederatedCoordinator) GetActiveClients() []*FederatedClient {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	var active []*FederatedClient
	threshold := time.Now().Add(-2 * time.Minute) // 2分钟心跳超时

	for _, client := range fc.Clients {
		if client.LastHeartbeat.After(threshold) && client.Status != ClientStatusBanned {
			active = append(active, client)
		}
	}

	return active
}

// StartRound 开始一轮训练
func (fc *FederatedCoordinator) StartRound(ctx context.Context) (*TrainingRound, error) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if fc.isRunning {
		return nil, errors.New("a round is already running")
	}

	// 检查活跃客户端数量（直接读取，避免在写锁内调用GetActiveClients导致死锁）
	var activeClients []*FederatedClient
	threshold := time.Now().Add(-2 * time.Minute)
	for _, client := range fc.Clients {
		if client.LastHeartbeat.After(threshold) && client.Status != ClientStatusBanned {
			activeClients = append(activeClients, client)
		}
	}
	if len(activeClients) < fc.MinClients {
		return nil, fmt.Errorf("insufficient active clients: %d < %d", len(activeClients), fc.MinClients)
	}

	// 获取最新全局模型
	globalModel, err := fc.modelStore.GetLatestModel(fc.TaskID)
	if err != nil {
		// 如果是第一轮，创建初始模型
		globalModel = &service.GlobalModel{
			ID:         generateModelID(fc.TaskID, 0),
			TaskID:     fc.TaskID,
			Version:    "v0.0.0",
			Round:      0,
			Parameters: make([]float64, 100), // 默认维度
			Status:     "active",
			CreatedAt:  time.Now(),
		}
		if err := fc.modelStore.SaveModel(globalModel); err != nil {
			return nil, fmt.Errorf("failed to create initial model: %w", err)
		}
	}

	fc.GlobalModel = globalModel
	fc.RoundID = globalModel.Round + 1

	// 创建训练轮次
	now := time.Now()
	round := &TrainingRound{
		ID:                  generateRoundID(fc.TaskID, fc.RoundID),
		TaskID:              fc.TaskID,
		RoundNumber:         fc.RoundID,
		Status:              RoundStatusActive,
		GlobalModelID:       globalModel.ID,
		MinClients:          fc.MinClients,
		TargetClients:       fc.TargetClients,
		AggregationStrategy: fc.AggregationAlg,
		StartedAt:           &now,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	fc.currentRound = round
	fc.updates = make(map[string]*ModelUpdate)
	fc.isRunning = true

	// 通知所有活跃客户端开始训练
	for _, client := range activeClients {
		client.Status = ClientStatusTraining
		client.RoundNumber = fc.RoundID
	}

	fc.logger.Info("training round started",
		"round", fc.RoundID,
		"task_id", fc.TaskID,
		"active_clients", len(activeClients),
	)

	return round, nil
}

// SubmitUpdate 客户端提交模型更新
func (fc *FederatedCoordinator) SubmitUpdate(update *ModelUpdate) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if !fc.isRunning || fc.currentRound == nil {
		return errors.New("no active training round")
	}

	if update.RoundNumber != fc.RoundID {
		return fmt.Errorf("round number mismatch: expected %d, got %d", fc.RoundID, update.RoundNumber)
	}

	// 验证客户端
	client, ok := fc.Clients[update.ClientID]
	if !ok {
		return errors.New("client not registered")
	}

	// 验证校验和
	expectedChecksum := calculateUpdateChecksum(update.Parameters)
	if update.Checksum != "" && update.Checksum != expectedChecksum {
		return errors.New("checksum verification failed")
	}

	// 应用差分隐私（如果启用）
	if fc.privacyMgr != nil {
		noisyParams, err := fc.privacyMgr.ApplyPrivacyToGradients(update.ClientID, update.Parameters, "gradient")
		if err != nil {
			fc.logger.Warn("failed to apply privacy", "client_id", update.ClientID, "error", err)
			// 继续但不应用噪声
		} else {
			update.Parameters = noisyParams
		}
	}

	// 存储更新
	fc.updates[update.ClientID] = update
	client.Status = ClientStatusIdle
	client.ModelVersion = update.ModelVersion
	fc.currentRound.ParticipatedClients = len(fc.updates)

	fc.logger.Info("model update received",
		"client_id", update.ClientID,
		"round", fc.RoundID,
		"updates_count", len(fc.updates),
	)

	return nil
}

// AggregateModels 聚合模型更新
func (fc *FederatedCoordinator) AggregateModels(ctx context.Context) (*service.GlobalModel, error) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if !fc.isRunning || fc.currentRound == nil {
		return nil, errors.New("no active training round")
	}

	if len(fc.updates) < fc.MinClients {
		return nil, fmt.Errorf("insufficient updates: %d < %d", len(fc.updates), fc.MinClients)
	}

	fc.currentRound.Status = RoundStatusAggregating

	// 准备聚合数据
	var gradientIDs []string
	for _, update := range fc.updates {
		// 创建梯度记录（简化实现）
		gradientID := fmt.Sprintf("grad_%s_%d", update.ClientID, update.RoundNumber)
		gradientIDs = append(gradientIDs, gradientID)
	}

	// 创建聚合任务
	job, err := fc.aggregatorSvc.CreateAggregationJob(ctx, fc.TaskID, fc.RoundID, fc.AggregationAlg, gradientIDs)
	if err != nil {
		fc.currentRound.Status = RoundStatusFailed
		return nil, fmt.Errorf("failed to create aggregation job: %w", err)
	}

	// 执行聚合（简化实现，实际应该使用gradient manager）
	// 这里我们直接使用聚合服务的方法
	var gradients [][]float64
	var metadataList []tracker.GradientMetadata

	for _, update := range fc.updates {
		gradients = append(gradients, update.Parameters)
		metadataList = append(metadataList, tracker.GradientMetadata{
			Samples:  update.SamplesCount,
			Loss:     update.Loss,
			Accuracy: update.Accuracy,
		})
	}

	// 执行聚合
	aggregatedParams := fc.performAggregation(gradients, metadataList)

	// 创建新模型
	modelID := generateModelID(fc.TaskID, fc.RoundID+1)
	version := fmt.Sprintf("v%d.0.0", fc.RoundID+1)
	now := time.Now()

	newModel := &service.GlobalModel{
		ID:            modelID,
		TaskID:        fc.TaskID,
		Version:       version,
		Round:         fc.RoundID + 1,
		Parameters:    aggregatedParams,
		Status:        "active",
		CreatedAt:     now,
		UpdatedAt:     now,
		Checksum:      calculateModelChecksum(aggregatedParams),
		ParentVersion: fc.GlobalModel.Version,
		Metadata: service.ModelMetadata{
			TotalSamples:         len(fc.updates),
			ParticipatingClients: len(fc.updates),
			AggregationTime:      0,
			Loss:                 calculateAverageLoss(fc.updates),
			Accuracy:             calculateAverageAccuracy(fc.updates),
			Strategy:             fc.AggregationAlg,
		},
	}

	if err := fc.modelStore.SaveModel(newModel); err != nil {
		fc.currentRound.Status = RoundStatusFailed
		return nil, fmt.Errorf("failed to save model: %w", err)
	}

	// 更新轮次状态
	fc.currentRound.Status = RoundStatusCompleted
	fc.currentRound.CompletedAt = &now
	fc.GlobalModel = newModel
	fc.isRunning = false

	// 更新任务状态
	job.Status = service.AggregationStatusCompleted
	job.ResultModelID = newModel.ID
	job.CompletedAt = &now
	fc.jobStore.UpdateJob(job)

	fc.logger.Info("aggregation completed",
		"round", fc.RoundID,
		"model_id", newModel.ID,
		"participated_clients", len(fc.updates),
	)

	return newModel, nil
}

// performAggregation 执行聚合
func (fc *FederatedCoordinator) performAggregation(gradients [][]float64, metadata []tracker.GradientMetadata) []float64 {
	if len(gradients) == 0 {
		return nil
	}

	dim := len(gradients[0])
	totalSamples := 0
	for _, m := range metadata {
		totalSamples += m.Samples
	}

	aggregated := make([]float64, dim)

	switch fc.AggregationAlg {
	case service.FedProx:
		// FedProx 算法
		mu := 0.01
		for i := 0; i < dim; i++ {
			weightedSum := 0.0
			for j, grad := range gradients {
				weight := float64(metadata[j].Samples) / float64(totalSamples)
				proximal := mu * grad[i]
				weightedSum += (grad[i] + proximal) * weight
			}
			aggregated[i] = weightedSum
		}
	case service.SCAFFOLD:
		// SCAFFOLD 算法（简化实现）
		for i := 0; i < dim; i++ {
			weightedSum := 0.0
			for j, grad := range gradients {
				weight := float64(metadata[j].Samples) / float64(totalSamples)
				weightedSum += grad[i] * weight
			}
			aggregated[i] = weightedSum
		}
	default:
		// FedAvg 算法
		for i := 0; i < dim; i++ {
			weightedSum := 0.0
			for j, grad := range gradients {
				weight := float64(metadata[j].Samples) / float64(totalSamples)
				weightedSum += grad[i] * weight
			}
			aggregated[i] = weightedSum
		}
	}

	return aggregated
}

// GetRoundStatus 获取当前轮次状态
func (fc *FederatedCoordinator) GetRoundStatus() (*TrainingRound, map[string]*ModelUpdate, error) {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	if fc.currentRound == nil {
		return nil, nil, errors.New("no active training round")
	}

	// 复制更新数据
	updatesCopy := make(map[string]*ModelUpdate)
	for k, v := range fc.updates {
		updatesCopy[k] = v
	}

	return fc.currentRound, updatesCopy, nil
}

// Stop 停止协调器
func (fc *FederatedCoordinator) Stop() {
	close(fc.stopCh)
	fc.isRunning = false
	fc.aggregatorSvc.Stop()
}

// Helper functions

func generateRoundID(taskID string, round int) string {
	data := fmt.Sprintf("%s:%d:%d", taskID, round, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "round_" + hex.EncodeToString(hash[:8])
}

func generateModelID(taskID string, round int) string {
	data := fmt.Sprintf("%s:%d", taskID, round)
	hash := sha256.Sum256([]byte(data))
	return "model_" + hex.EncodeToString(hash[:16])
}

func calculateUpdateChecksum(params []float64) string {
	data, _ := json.Marshal(params)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:16])
}

func calculateModelChecksum(params []float64) string {
	data, _ := json.Marshal(params)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:16])
}

func calculateAverageLoss(updates map[string]*ModelUpdate) float64 {
	if len(updates) == 0 {
		return 0
	}
	total := 0.0
	for _, u := range updates {
		total += u.Loss
	}
	return total / float64(len(updates))
}

func calculateAverageAccuracy(updates map[string]*ModelUpdate) float64 {
	if len(updates) == 0 {
		return 0
	}
	total := 0.0
	for _, u := range updates {
		total += u.Accuracy
	}
	return total / float64(len(updates))
}
