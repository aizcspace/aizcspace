package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/federated/service"
	"gaas-platform/backend/internal/federated/tracker"
)

// Handler 联邦学习 HTTP 处理器
type Handler struct {
	contributionSvc *service.ContributionService
	rewardSvc       *service.RewardService
	coordinator     CoordinatorInterface
	clientManager   ClientManagerInterface
	aggregatorSvc   *service.AggregatorService
	distributorSvc  *service.DistributorService
	gradientMgr     *tracker.GradientManager
}

// CoordinatorInterface 协调器接口（避免循环导入）
type CoordinatorInterface interface {
	StartRound(ctx context.Context) (*TrainingRound, error)
	SubmitUpdate(update *ModelUpdate) error
	AggregateModels(ctx context.Context) (*service.GlobalModel, error)
	GetRoundStatus() (*TrainingRound, map[string]*ModelUpdate, error)
	GetTaskID() string
	GetModelStore() service.ModelStore
}

// ClientManagerInterface 客户端管理器接口
type ClientManagerInterface interface {
	RegisterClient(ctx context.Context, userID string, minerID string, address string, initialVersion string) (*ClientInfo, error)
	UnregisterClient(ctx context.Context, clientID string) error
	UpdateHeartbeat(ctx context.Context, clientID string) error
	GetClientsByUser(userID string) []*ClientInfo
	GetClientsByMiner(minerID string) []*ClientInfo
	GetAllClients() []*ClientInfo
	GetClientStats() ClientStats
}

// TrainingRound 训练轮次
type TrainingRound struct {
	ID                   string `json:"id"`
	TaskID               string `json:"task_id"`
	RoundNumber          int    `json:"round_number"`
	Status               string `json:"status"`
	GlobalModelID        string `json:"global_model_id"`
	MinClients           int    `json:"min_clients"`
	TargetClients        int    `json:"target_clients"`
	ParticipatingClients int    `json:"participated_clients"`
}

// ModelUpdate 模型更新
type ModelUpdate struct {
	ID           string    `json:"id"`
	ClientID     string    `json:"client_id"`
	TaskID       string    `json:"task_id"`
	RoundNumber  int       `json:"round_number"`
	ModelVersion string    `json:"model_version"`
	Parameters   []float64 `json:"parameters"`
	SamplesCount int       `json:"samples_count"`
	Loss         float64   `json:"loss"`
	Accuracy     float64   `json:"accuracy"`
	TrainingTime int64     `json:"training_time_ms"`
}

// ClientInfo 客户端信息
type ClientInfo struct {
	ID            string             `json:"id"`
	UserID        string             `json:"user_id"`
	MinerID       string             `json:"miner_id"`
	Address       string             `json:"address"`
	Status        string             `json:"status"`
	LastHeartbeat int64              `json:"last_heartbeat"`
	ModelVersion  string             `json:"model_version"`
	RoundNumber   int                `json:"round_number"`
	Capabilities  ClientCapabilities `json:"capabilities"`
	HardwareInfo  HardwareInfo       `json:"hardware_info"`
}

// ClientCapabilities 客户端能力
type ClientCapabilities struct {
	SupportsDP        bool  `json:"supports_dp"`
	SupportsSecureAgg bool  `json:"supports_secure_agg"`
	MaxModelSize      int64 `json:"max_model_size"`
	Bandwidth         int64 `json:"bandwidth"`
}

// HardwareInfo 硬件信息
type HardwareInfo struct {
	CPU      string `json:"cpu"`
	CPUCores int    `json:"cpu_cores"`
	MemoryGB int    `json:"memory_gb"`
	GPU      string `json:"gpu,omitempty"`
	GPUCount int    `json:"gpu_count,omitempty"`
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

// NewHandler 创建处理器
func NewHandler(
	contributionSvc *service.ContributionService,
	rewardSvc *service.RewardService,
	coordinator CoordinatorInterface,
	clientManager ClientManagerInterface,
	aggregatorSvc *service.AggregatorService,
	distributorSvc *service.DistributorService,
	gradientMgr *tracker.GradientManager,
) *Handler {
	return &Handler{
		contributionSvc: contributionSvc,
		rewardSvc:       rewardSvc,
		coordinator:     coordinator,
		clientManager:   clientManager,
		aggregatorSvc:   aggregatorSvc,
		distributorSvc:  distributorSvc,
		gradientMgr:     gradientMgr,
	}
}

// ========== 客户端管理接口 ==========

// Join 客户端加入联邦学习
// POST /api/v1/federated/join
func (h *Handler) Join(c *gin.Context) {
	if h.clientManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "client manager not initialized"})
		return
	}

	var req struct {
		UserID         string             `json:"user_id" binding:"required"`
		MinerID        string             `json:"miner_id"`
		Address        string             `json:"address"`
		CurrentVersion string             `json:"current_version"`
		Capabilities   ClientCapabilities `json:"capabilities"`
		HardwareInfo   HardwareInfo       `json:"hardware_info"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := h.clientManager.RegisterClient(c.Request.Context(), req.UserID, req.MinerID, req.Address, req.CurrentVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := struct {
		ClientID      string `json:"client_id"`
		AssignedTask  string `json:"assigned_task"`
		ServerVersion string `json:"server_version"`
		Config        struct {
			LearningRate    float64 `json:"learning_rate"`
			BatchSize       int     `json:"batch_size"`
			Epochs          int     `json:"epochs"`
			PrivacyEnabled  bool    `json:"privacy_enabled"`
			MaxGradientNorm float64 `json:"max_gradient_norm"`
		} `json:"config"`
	}{
		ClientID:      client.ID,
		AssignedTask:  "",
		ServerVersion: "v1.0.0",
		Config: struct {
			LearningRate    float64 `json:"learning_rate"`
			BatchSize       int     `json:"batch_size"`
			Epochs          int     `json:"epochs"`
			PrivacyEnabled  bool    `json:"privacy_enabled"`
			MaxGradientNorm float64 `json:"max_gradient_norm"`
		}{
			LearningRate:    0.01,
			BatchSize:       32,
			Epochs:          5,
			PrivacyEnabled:  true,
			MaxGradientNorm: 1.0,
		},
	}

	c.JSON(http.StatusOK, resp)
}

// Leave 客户端离开联邦学习
// POST /api/v1/federated/leave
func (h *Handler) Leave(c *gin.Context) {
	if h.clientManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "client manager not initialized"})
		return
	}

	var req struct {
		ClientID string `json:"client_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.clientManager.UnregisterClient(c.Request.Context(), req.ClientID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "client left successfully"})
}

// Heartbeat 客户端心跳
// POST /api/v1/federated/heartbeat
func (h *Handler) Heartbeat(c *gin.Context) {
	if h.clientManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "client manager not initialized"})
		return
	}

	var req struct {
		ClientID string `json:"client_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.clientManager.UpdateHeartbeat(c.Request.Context(), req.ClientID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "heartbeat received"})
}

// GetClients 获取客户端列表
// GET /api/v1/federated/clients
func (h *Handler) GetClients(c *gin.Context) {
	if h.clientManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "client manager not initialized"})
		return
	}

	userID := c.Query("user_id")
	minerID := c.Query("miner_id")

	var clients []*ClientInfo

	if userID != "" {
		clients = h.clientManager.GetClientsByUser(userID)
	} else if minerID != "" {
		clients = h.clientManager.GetClientsByMiner(minerID)
	} else {
		clients = h.clientManager.GetAllClients()
	}

	c.JSON(http.StatusOK, gin.H{"clients": clients})
}

// GetClientStats 获取客户端统计
// GET /api/v1/federated/clients/stats
func (h *Handler) GetClientStats(c *gin.Context) {
	if h.clientManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "client manager not initialized"})
		return
	}

	stats := h.clientManager.GetClientStats()
	c.JSON(http.StatusOK, stats)
}

// ========== 模型管理接口 ==========

// GetGlobalModel 获取全局模型
// GET /api/v1/federated/model
func (h *Handler) GetGlobalModel(c *gin.Context) {
	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	model, err := h.coordinator.GetModelStore().GetLatestModel(h.coordinator.GetTaskID())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "model not found"})
		return
	}

	c.JSON(http.StatusOK, model)
}

// GetModelByVersion 获取指定版本的模型
// GET /api/v1/federated/model/:version
func (h *Handler) GetModelByVersion(c *gin.Context) {
	version := c.Param("version")
	if version == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version is required"})
		return
	}

	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	model, err := h.coordinator.GetModelStore().GetModelByVersion(h.coordinator.GetTaskID(), version)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model)
}

// GetModelHistory 获取模型历史
// GET /api/v1/federated/models/history
func (h *Handler) GetModelHistory(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)

	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	models, err := h.coordinator.GetModelStore().GetModelHistory(h.coordinator.GetTaskID(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"models": models})
}

// ========== 训练管理接口 ==========

// StartRound 开始训练轮次
// POST /api/v1/federated/rounds/start
func (h *Handler) StartRound(c *gin.Context) {
	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	round, err := h.coordinator.StartRound(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, round)
}

// GetTrainingStatus 获取训练状态
// GET /api/v1/federated/status
func (h *Handler) GetTrainingStatus(c *gin.Context) {
	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	round, updates, err := h.coordinator.GetRoundStatus()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "idle",
			"message": "no active training round",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"round":   round,
		"updates": updates,
	})
}

// Aggregate 执行聚合
// POST /api/v1/federated/aggregate
func (h *Handler) Aggregate(c *gin.Context) {
	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	model, err := h.coordinator.AggregateModels(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model)
}

// ========== 模型更新接口 ==========

// 常量定义
const (
	// MaxParametersSize 最大参数数组长度 (防止内存耗尽)
	MaxParametersSize = 10_000_000 // 1000万个参数
	// MaxModelUpdateSize 最大模型更新数据大小 (约 80MB)
	MaxModelUpdateSize = 80 * 1024 * 1024
)

// validateModelUpdate 验证模型更新输入
func validateModelUpdate(update *ModelUpdate) error {
	// 验证 Parameters 数组大小
	if len(update.Parameters) > MaxParametersSize {
		return fmt.Errorf("parameters array too large: %d exceeds maximum %d",
			len(update.Parameters), MaxParametersSize)
	}

	// 验证必需字段
	if update.TaskID == "" {
		return fmt.Errorf("task_id is required")
	}

	if update.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}

	if update.RoundNumber < 0 {
		return fmt.Errorf("round_number cannot be negative")
	}

	// 验证 SamplesCount 合理范围
	if update.SamplesCount < 0 {
		return fmt.Errorf("samples_count cannot be negative")
	}

	if update.SamplesCount > 1_000_000_000 {
		return fmt.Errorf("samples_count exceeds reasonable maximum")
	}

	// 验证 Loss 和 Accuracy 在合理范围内
	if update.Loss < 0 || update.Loss > 1e10 {
		return fmt.Errorf("loss value out of reasonable range")
	}

	if update.Accuracy < 0 || update.Accuracy > 1 {
		return fmt.Errorf("accuracy must be between 0 and 1")
	}

	// 验证 TrainingTime 合理范围 (不超过1年)
	if update.TrainingTime < 0 || update.TrainingTime > 365*24*60*60*1000 {
		return fmt.Errorf("training_time_ms out of reasonable range")
	}

	return nil
}

// SubmitUpdate 提交模型更新
// POST /api/v1/federated/update
func (h *Handler) SubmitUpdate(c *gin.Context) {
	if h.coordinator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coordinator not initialized"})
		return
	}

	var update ModelUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 安全修复: 验证输入大小和有效性
	if err := validateModelUpdate(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.coordinator.SubmitUpdate(&update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "update submitted successfully"})
}

// UploadGradient 上传梯度
// POST /api/v1/federated/gradients/upload
func (h *Handler) UploadGradient(c *gin.Context) {
	var req tracker.GradientUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.gradientMgr.UploadGradient(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ========== 贡献度接口 ==========

// ReportContribution 上报贡献度
// POST /api/v1/federated/contributions
func (h *Handler) ReportContribution(c *gin.Context) {
	var req struct {
		UserID       string  `json:"user_id" binding:"required"`
		UserAIID     string  `json:"user_ai_id" binding:"required"`
		Type         string  `json:"type" binding:"required"`
		Amount       float64 `json:"amount" binding:"required"`
		QualityScore float64 `json:"quality_score"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.contributionSvc.Record(c.Request.Context(), req.UserID, req.UserAIID, req.Type, req.Amount, req.QualityScore)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "contribution recorded"})
}

// GetMyContributions 获取我的贡献
// GET /api/v1/federated/contributions
func (h *Handler) GetMyContributions(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
		return
	}

	contributions, err := h.contributionSvc.GetByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"contributions": contributions})
}

// GetRanking 获取贡献排行
// GET /api/v1/federated/ranking
func (h *Handler) GetRanking(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "100")
	limit, _ := strconv.Atoi(limitStr)

	ranking, err := h.contributionSvc.GetRanking(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ranking": ranking})
}

// ========== 奖励接口 ==========

// GetMyRewards 获取我的奖励
// GET /api/v1/federated/rewards
func (h *Handler) GetMyRewards(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
		return
	}

	rewards, err := h.rewardSvc.GetByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rewards": rewards})
}

// ClaimReward 领取奖励
// POST /api/v1/federated/rewards/claim
func (h *Handler) ClaimReward(c *gin.Context) {
	var req struct {
		UserID   string `json:"user_id" binding:"required"`
		RewardID int64  `json:"reward_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.rewardSvc.Claim(c.Request.Context(), req.UserID, req.RewardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "reward claimed"})
}

// ========== 隐私接口 ==========

// GetPrivacyReport 获取隐私报告
// GET /api/v1/federated/privacy/report
func (h *Handler) GetPrivacyReport(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
		return
	}

	// 这里简化实现，实际应该从PrivacyManager获取
	report := &tracker.PrivacyReport{
		UserID:           userID,
		TotalEpsilon:     1.0,
		UsedEpsilon:      0.0,
		RemainingEpsilon: 1.0,
		TotalDelta:       1e-5,
		UsedDelta:        0.0,
		TotalQueries:     0,
		RiskLevel:        "low",
	}
	c.JSON(http.StatusOK, report)
}

// ========== 分发接口 ==========

// DistributeModel 分发模型
// POST /api/v1/federated/models/distribute
func (h *Handler) DistributeModel(c *gin.Context) {
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		TaskID string `json:"task_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dist, err := h.distributorSvc.DistributeModel(c.Request.Context(), req.UserID, req.TaskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dist)
}

// SyncModel 同步模型
// POST /api/v1/federated/models/sync
func (h *Handler) SyncModel(c *gin.Context) {
	var req struct {
		ClientID       string `json:"client_id" binding:"required"`
		CurrentVersion string `json:"current_version"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这里简化实现
	c.JSON(http.StatusOK, gin.H{
		"message":   "sync initiated",
		"client_id": req.ClientID,
	})
}
