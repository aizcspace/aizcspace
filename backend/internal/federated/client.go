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

// ClientManager 客户端管理器
type ClientManager struct {
	clients      map[string]*FederatedClient
	byUserID     map[string][]*FederatedClient // userID -> clients
	byMinerID    map[string][]*FederatedClient // minerID -> clients
	mu           sync.RWMutex
	logger       *slog.Logger

	// 依赖
	privacyMgr   *tracker.PrivacyManager

	// 配置
	heartbeatTimeout time.Duration
	cleanupInterval  time.Duration
	stopCh           chan struct{}
}

// ClientManagerConfig 客户端管理器配置
type ClientManagerConfig struct {
	HeartbeatTimeout time.Duration
	CleanupInterval  time.Duration
	Logger           *slog.Logger
}

// DefaultClientManagerConfig 默认配置
func DefaultClientManagerConfig() *ClientManagerConfig {
	return &ClientManagerConfig{
		HeartbeatTimeout: 2 * time.Minute,
		CleanupInterval:  5 * time.Minute,
	}
}

// NewClientManager 创建客户端管理器
func NewClientManager(cfg *ClientManagerConfig, privacyMgr *tracker.PrivacyManager) *ClientManager {
	if cfg == nil {
		cfg = DefaultClientManagerConfig()
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return &ClientManager{
		clients:          make(map[string]*FederatedClient),
		byUserID:         make(map[string][]*FederatedClient),
		byMinerID:        make(map[string][]*FederatedClient),
		logger:           cfg.Logger,
		privacyMgr:       privacyMgr,
		heartbeatTimeout: cfg.HeartbeatTimeout,
		cleanupInterval:  cfg.CleanupInterval,
		stopCh:           make(chan struct{}),
	}
}

// RegisterClient 注册客户端
func (cm *ClientManager) RegisterClient(ctx context.Context, req *RegisterClientRequest) (*FederatedClient, error) {
	if req.UserID == "" {
		return nil, errors.New("user_id is required")
	}

	client := &FederatedClient{
		ID:            generateClientID(req.UserID),
		UserID:        req.UserID,
		MinerID:       req.MinerID,
		Address:       req.Address,
		Status:        ClientStatusIdle,
		LastHeartbeat: time.Now(),
		ModelVersion:  req.InitialVersion,
		Capabilities:  req.Capabilities,
		HardwareInfo:  req.HardwareInfo,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	// 检查是否已存在
	for _, c := range cm.clients {
		if c.UserID == req.UserID && c.Address == req.Address {
			// 更新现有客户端
			c.LastHeartbeat = time.Now()
			c.Status = ClientStatusIdle
			c.UpdatedAt = time.Now()
			cm.logger.Info("client re-registered", "client_id", c.ID)
			return c, nil
		}
	}

	// 添加新客户端
	cm.clients[client.ID] = client
	cm.byUserID[client.UserID] = append(cm.byUserID[client.UserID], client)
	if client.MinerID != "" {
		cm.byMinerID[client.MinerID] = append(cm.byMinerID[client.MinerID], client)
	}

	// 安全修复: 使用哈希后的敏感数据进行日志记录
	cm.logger.Info("client registered",
		"client_id", client.ID,
		"user_id_hash", hashSensitiveData(client.UserID),
		"miner_id_hash", hashSensitiveData(client.MinerID),
	)

	return client, nil
}

// UnregisterClient 注销客户端
func (cm *ClientManager) UnregisterClient(ctx context.Context, clientID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	// 从所有索引中移除
	delete(cm.clients, clientID)
	cm.removeFromUserIndex(client.UserID, clientID)
	if client.MinerID != "" {
		cm.removeFromMinerIndex(client.MinerID, clientID)
	}

	cm.logger.Info("client unregistered", "client_id", clientID)
	return nil
}

// GetClient 获取客户端
func (cm *ClientManager) GetClient(clientID string) (*FederatedClient, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return nil, errors.New("client not found")
	}

	return client, nil
}

// GetClientsByUser 获取用户的所有客户端
func (cm *ClientManager) GetClientsByUser(userID string) []*FederatedClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	return cm.byUserID[userID]
}

// GetClientsByMiner 获取矿工的所有客户端
func (cm *ClientManager) GetClientsByMiner(minerID string) []*FederatedClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	return cm.byMinerID[minerID]
}

// GetAllClients 获取所有客户端
func (cm *ClientManager) GetAllClients() []*FederatedClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var clients []*FederatedClient
	for _, c := range cm.clients {
		clients = append(clients, c)
	}

	return clients
}

// GetActiveClients 获取活跃客户端
func (cm *ClientManager) GetActiveClients() []*FederatedClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	threshold := time.Now().Add(-cm.heartbeatTimeout)
	var active []*FederatedClient

	for _, client := range cm.clients {
		if client.LastHeartbeat.After(threshold) &&
			client.Status != ClientStatusOffline &&
			client.Status != ClientStatusBanned {
			active = append(active, client)
		}
	}

	return active
}

// UpdateHeartbeat 更新客户端心跳
func (cm *ClientManager) UpdateHeartbeat(ctx context.Context, clientID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	client.LastHeartbeat = time.Now()
	client.UpdatedAt = time.Now()

	// 如果之前离线，恢复为空闲状态
	if client.Status == ClientStatusOffline {
		client.Status = ClientStatusIdle
		cm.logger.Info("client back online", "client_id", clientID)
	}

	return nil
}

// UpdateClientStatus 更新客户端状态
func (cm *ClientManager) UpdateClientStatus(clientID string, status ClientStatus) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	client.Status = status
	client.UpdatedAt = time.Now()

	cm.logger.Debug("client status updated", "client_id", clientID, "status", status)
	return nil
}

// UpdateClientVersion 更新客户端模型版本
func (cm *ClientManager) UpdateClientVersion(clientID string, version string, round int) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	client.ModelVersion = version
	client.RoundNumber = round
	client.UpdatedAt = time.Now()

	return nil
}

// BanClient 封禁客户端
func (cm *ClientManager) BanClient(ctx context.Context, clientID string, reason string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return errors.New("client not found")
	}

	client.Status = ClientStatusBanned
	client.UpdatedAt = time.Now()

	cm.logger.Warn("client banned", "client_id", clientID, "reason", reason)
	return nil
}

// GetClientStats 获取客户端统计
func (cm *ClientManager) GetClientStats() ClientStats {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	stats := ClientStats{
		TotalClients:   len(cm.clients),
		ActiveClients:  0,
		TrainingClients: 0,
		IdleClients:    0,
		OfflineClients: 0,
		BannedClients:  0,
	}

	threshold := time.Now().Add(-cm.heartbeatTimeout)

	for _, client := range cm.clients {
		switch client.Status {
		case ClientStatusTraining:
			stats.TrainingClients++
		case ClientStatusIdle:
			if client.LastHeartbeat.After(threshold) {
				stats.ActiveClients++
				stats.IdleClients++
			} else {
				stats.OfflineClients++
			}
		case ClientStatusOffline:
			stats.OfflineClients++
		case ClientStatusBanned:
			stats.BannedClients++
		}
	}

	return stats
}

// StartCleanupJob 启动清理任务
func (cm *ClientManager) StartCleanupJob() {
	ticker := time.NewTicker(cm.cleanupInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				cm.cleanupOfflineClients()
			case <-cm.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	cm.logger.Info("client cleanup job started", "interval", cm.cleanupInterval)
}

// Stop 停止客户端管理器
func (cm *ClientManager) Stop() {
	close(cm.stopCh)
}

// cleanupOfflineClients 清理离线客户端
func (cm *ClientManager) cleanupOfflineClients() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	threshold := time.Now().Add(-cm.heartbeatTimeout * 3) // 3倍超时时间
	var toRemove []string

	for id, client := range cm.clients {
		if client.LastHeartbeat.Before(threshold) && client.Status != ClientStatusBanned {
			client.Status = ClientStatusOffline
			// 超过3倍超时时间，标记为待移除
			if client.LastHeartbeat.Before(threshold.Add(-cm.heartbeatTimeout * 2)) {
				toRemove = append(toRemove, id)
			}
		}
	}

	// 移除长期离线的客户端
	for _, id := range toRemove {
		client := cm.clients[id]
		delete(cm.clients, id)
		cm.removeFromUserIndex(client.UserID, id)
		if client.MinerID != "" {
			cm.removeFromMinerIndex(client.MinerID, id)
		}
		cm.logger.Info("removed offline client", "client_id", id)
	}
}

// removeFromUserIndex 从用户索引中移除
func (cm *ClientManager) removeFromUserIndex(userID, clientID string) {
	clients := cm.byUserID[userID]
	for i, c := range clients {
		if c.ID == clientID {
			cm.byUserID[userID] = append(clients[:i], clients[i+1:]...)
			break
		}
	}
}

// removeFromMinerIndex 从矿工索引中移除
func (cm *ClientManager) removeFromMinerIndex(minerID, clientID string) {
	clients := cm.byMinerID[minerID]
	for i, c := range clients {
		if c.ID == clientID {
			cm.byMinerID[minerID] = append(clients[:i], clients[i+1:]...)
			break
		}
	}
}

// RegisterClientRequest 注册客户端请求
type RegisterClientRequest struct {
	UserID         string             `json:"user_id" binding:"required"`
	MinerID        string             `json:"miner_id"`
	Address        string             `json:"address"`
	InitialVersion string             `json:"initial_version"`
	Capabilities   ClientCapabilities `json:"capabilities"`
	HardwareInfo   HardwareInfo       `json:"hardware_info"`
}

// ClientStats 客户端统计
type ClientStats struct {
	TotalClients    int `json:"total_clients"`
	ActiveClients   int `json:"active_clients"`
	TrainingClients int `json:"training_clients"`
	IdleClients     int `json:"idle_clients"`
	OfflineClients  int `json:"offline_clients"`
	BannedClients   int `json:"banned_clients"`
}

// ClientService 客户端服务
type ClientService struct {
	manager *ClientManager
}

// NewClientService 创建客户端服务
func NewClientService(manager *ClientManager) *ClientService {
	return &ClientService{manager: manager}
}

// Join 客户端加入联邦学习
func (s *ClientService) Join(ctx context.Context, req *JoinRequest) (*JoinResponse, error) {
	client, err := s.manager.RegisterClient(ctx, &RegisterClientRequest{
		UserID:         req.UserID,
		MinerID:        req.MinerID,
		Address:        req.Address,
		InitialVersion: req.CurrentVersion,
		Capabilities:   req.Capabilities,
		HardwareInfo:   req.HardwareInfo,
	})
	if err != nil {
		return nil, err
	}

	return &JoinResponse{
		ClientID:      client.ID,
		AssignedTask:  "", // 由协调器分配
		ServerVersion: "v1.0.0",
		Config: ClientConfig{
			LearningRate:    0.01,
			BatchSize:       32,
			Epochs:          5,
			PrivacyEnabled:  true,
			MaxGradientNorm: 1.0,
		},
	}, nil
}

// UpdateModel 客户端上传本地模型更新
func (s *ClientService) UpdateModel(ctx context.Context, clientID string, update *ModelUpdateRequest) error {
	// 验证客户端
	client, err := s.manager.GetClient(clientID)
	if err != nil {
		return err
	}

	if client.Status == ClientStatusBanned {
		return errors.New("client is banned")
	}

	// 更新客户端状态
	if err := s.manager.UpdateClientStatus(clientID, ClientStatusUploading); err != nil {
		return err
	}

	// 验证模型更新
	if err := validateModelUpdate(update); err != nil {
		s.manager.UpdateClientStatus(clientID, ClientStatusIdle)
		return err
	}

	// 更新客户端版本信息
	s.manager.UpdateClientVersion(clientID, update.ModelVersion, update.RoundNumber)
	s.manager.UpdateClientStatus(clientID, ClientStatusIdle)

	return nil
}

// GetGlobalModel 获取全局模型
func (s *ClientService) GetGlobalModel(ctx context.Context, clientID string, modelStore service.ModelStore) (*service.GlobalModel, error) {
	// 验证客户端
	_, err := s.manager.GetClient(clientID)
	if err != nil {
		return nil, err
	}

	// 返回最新全局模型
	return modelStore.GetLatestModel("")
}

// GetTrainingStatus 获取训练状态
func (s *ClientService) GetTrainingStatus(ctx context.Context, clientID string) (*TrainingStatusResponse, error) {
	client, err := s.manager.GetClient(clientID)
	if err != nil {
		return nil, err
	}

	return &TrainingStatusResponse{
		ClientID:      client.ID,
		Status:        string(client.Status),
		CurrentRound:  client.RoundNumber,
		ModelVersion:  client.ModelVersion,
		LastHeartbeat: client.LastHeartbeat,
	}, nil
}

// Request types

type JoinRequest struct {
	UserID         string             `json:"user_id"`
	MinerID        string             `json:"miner_id"`
	Address        string             `json:"address"`
	CurrentVersion string             `json:"current_version"`
	Capabilities   ClientCapabilities `json:"capabilities"`
	HardwareInfo   HardwareInfo       `json:"hardware_info"`
}

type JoinResponse struct {
	ClientID      string       `json:"client_id"`
	AssignedTask  string       `json:"assigned_task"`
	ServerVersion string       `json:"server_version"`
	Config        ClientConfig `json:"config"`
}

type ClientConfig struct {
	LearningRate    float64 `json:"learning_rate"`
	BatchSize       int     `json:"batch_size"`
	Epochs          int     `json:"epochs"`
	PrivacyEnabled  bool    `json:"privacy_enabled"`
	MaxGradientNorm float64 `json:"max_gradient_norm"`
}

type ModelUpdateRequest struct {
	TaskID       string    `json:"task_id"`
	RoundNumber  int       `json:"round_number"`
	ModelVersion string    `json:"model_version"`
	Parameters   []float64 `json:"parameters"`
	SamplesCount int       `json:"samples_count"`
	Loss         float64   `json:"loss"`
	Accuracy     float64   `json:"accuracy"`
	TrainingTime int64     `json:"training_time_ms"`
}

type TrainingStatusResponse struct {
	ClientID      string    `json:"client_id"`
	Status        string    `json:"status"`
	CurrentRound  int       `json:"current_round"`
	ModelVersion  string    `json:"model_version"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

// Helper functions

func generateClientID(userID string) string {
	return fmt.Sprintf("client_%s_%d", userID, time.Now().UnixNano())
}

func validateModelUpdate(update *ModelUpdateRequest) error {
	if update.TaskID == "" {
		return errors.New("task_id is required")
	}
	if update.RoundNumber < 0 {
		return errors.New("invalid round number")
	}
	if len(update.Parameters) == 0 {
		return errors.New("parameters are required")
	}
	if update.SamplesCount <= 0 {
		return errors.New("samples_count must be positive")
	}
	return nil
}

// hashSensitiveData 对敏感数据进行哈希处理，用于日志记录
func hashSensitiveData(data string) string {
	if data == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:8]) // 只取前8字节作为短哈希
}

// ToJSON 序列化为JSON
func (c *FederatedClient) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

// FromJSON 从JSON反序列化
func (c *FederatedClient) FromJSON(data []byte) error {
	if err := json.Unmarshal(data, c); err != nil {
		return err
	}

	// 安全修复: 验证 Status 字段有效性，防止反序列化攻击
	validStatuses := map[ClientStatus]bool{
		ClientStatusIdle:      true,
		ClientStatusTraining:  true,
		ClientStatusUploading: true,
		ClientStatusOffline:   true,
		ClientStatusBanned:    true,
	}
	if !validStatuses[c.Status] {
		return fmt.Errorf("invalid client status: %s", c.Status)
	}

	return nil
}
