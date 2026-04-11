# Desktop Miner - 桌面应用矿工管理后端

> 为桌面应用提供矿工管理、模型部署、收益统计的后端 API 接口

## 项目概述

Desktop Miner 模块是 GAAS Platform 为桌面应用（Tauri）提供的后端 API 服务，支持矿工注册、模型部署、收益管理、系统监控等功能。桌面应用通过这些 API 与平台交互，实现本地矿工的完整管理。

### 核心价值

- 🔌 **完整 API** - 提供桌面应用所需的所有接口
- 🚀 **模型部署** - 支持一键部署 AI 模型到 K8s
- 💰 **收益管理** - 实时统计和查询矿工收益
- 📊 **系统监控** - 提供系统资源使用情况
- 🔒 **安全认证** - JWT + API Key 双重认证

### 参考项目

**Antigravity-Manager**: `/www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform/references/Antigravity-Manager/`

桌面应用的后端 API 需求参考：
- **核心文件**:
  - `src-tauri/src/modules/http_api.rs` - HTTP API 客户端
  - `src-tauri/src/modules/account.rs` - 账户管理
  - `src-tauri/src/modules/quota.rs` - 配额管理
  - `src-tauri/src/modules/oauth.rs` - OAuth 认证

## 技术栈

- **语言**: Go 1.23+
- **Web 框架**: Gin
- **认证**: JWT + API Key
- **数据库**: PostgreSQL
- **缓存**: Redis
- **K8s**: client-go

## 项目结构

```
desktop/
├── handler.go              # HTTP 处理器
├── miner.go                # 矿工管理
├── model.go                # 模型管理
├── earnings.go             # 收益管理
├── system.go               # 系统信息
├── auth.go                 # 认证管理
├── types.go                # 类型定义
└── CLAUDE.md               # 本文档
```

## 核心功能

### 1. 矿工管理 API ⭐⭐⭐

**实现** (`handler.go`):
```go
package desktop

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type DesktopHandler struct {
	minerService    *MinerService
	modelService    *ModelService
	earningsService *EarningsService
	systemService   *SystemService
}

func NewDesktopHandler(
	minerService *MinerService,
	modelService *ModelService,
	earningsService *EarningsService,
	systemService *SystemService,
) *DesktopHandler {
	return &DesktopHandler{
		minerService:    minerService,
		modelService:    modelService,
		earningsService: earningsService,
		systemService:   systemService,
	}
}

// RegisterRoutes 注册路由
func (h *DesktopHandler) RegisterRoutes(r *gin.RouterGroup) {
	// 矿工管理
	miners := r.Group("/miners")
	{
		miners.POST("", h.RegisterMiner)
		miners.GET("/:id", h.GetMiner)
		miners.PUT("/:id", h.UpdateMiner)
		miners.DELETE("/:id", h.DeleteMiner)
		miners.GET("/:id/status", h.GetMinerStatus)
	}

	// 模型管理
	models := r.Group("/models")
	{
		models.POST("", h.DeployModel)
		models.GET("", h.ListModels)
		models.GET("/:id", h.GetModel)
		models.PUT("/:id", h.UpdateModel)
		models.DELETE("/:id", h.DeleteModel)
		models.POST("/:id/start", h.StartModel)
		models.POST("/:id/stop", h.StopModel)
		models.GET("/:id/logs", h.GetModelLogs)
	}

	// 收益管理
	earnings := r.Group("/earnings")
	{
		earnings.GET("", h.GetEarnings)
		earnings.GET("/history", h.GetEarningsHistory)
		earnings.GET("/stats", h.GetEarningsStats)
		earnings.POST("/withdraw", h.WithdrawEarnings)
	}

	// 系统信息
	system := r.Group("/system")
	{
		system.GET("/info", h.GetSystemInfo)
		system.GET("/gpu", h.GetGPUInfo)
		system.GET("/metrics", h.GetSystemMetrics)
	}
}

// RegisterMiner 注册矿工
func (h *DesktopHandler) RegisterMiner(c *gin.Context) {
	var req RegisterMinerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	miner, err := h.minerService.Register(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": miner})
}

// DeployModel 部署模型
func (h *DesktopHandler) DeployModel(c *gin.Context) {
	var req DeployModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	model, err := h.modelService.Deploy(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": model})
}

// GetEarnings 获取收益
func (h *DesktopHandler) GetEarnings(c *gin.Context) {
	userID := c.GetString("user_id")
	
	earnings, err := h.earningsService.GetEarnings(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": earnings})
}

// GetSystemInfo 获取系统信息
func (h *DesktopHandler) GetSystemInfo(c *gin.Context) {
	info, err := h.systemService.GetSystemInfo(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": info})
}
```

### 2. 矿工服务 ⭐⭐⭐

**实现** (`miner.go`):
```go
package desktop

import (
	"context"
	"fmt"
	"time"
)

type MinerService struct {
	repo      MinerRepository
	k8sClient *K8sClient
}

type RegisterMinerRequest struct {
	Name       string            `json:"name" binding:"required"`
	Kubeconfig string            `json:"kubeconfig" binding:"required"`
	Region     string            `json:"region"`
	Metadata   map[string]string `json:"metadata"`
}

type Miner struct {
	ID         string            `json:"id"`
	UserID     string            `json:"user_id"`
	Name       string            `json:"name"`
	Status     MinerStatus       `json:"status"`
	Region     string            `json:"region"`
	Kubeconfig string            `json:"-"` // 不返回给客户端
	Models     []*Model          `json:"models"`
	Reputation float64           `json:"reputation"`
	Metadata   map[string]string `json:"metadata"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

type MinerStatus string

const (
	MinerStatusOnline  MinerStatus = "online"
	MinerStatusOffline MinerStatus = "offline"
	MinerStatusBusy    MinerStatus = "busy"
)

func NewMinerService(repo MinerRepository, k8sClient *K8sClient) *MinerService {
	return &MinerService{
		repo:      repo,
		k8sClient: k8sClient,
	}
}

// Register 注册矿工
func (s *MinerService) Register(ctx context.Context, userID string, req *RegisterMinerRequest) (*Miner, error) {
	// 验证 Kubeconfig
	if err := s.k8sClient.ValidateKubeconfig(req.Kubeconfig); err != nil {
		return nil, fmt.Errorf("invalid kubeconfig: %w", err)
	}

	// 创建矿工
	miner := &Miner{
		ID:         generateID(),
		UserID:     userID,
		Name:       req.Name,
		Status:     MinerStatusOnline,
		Region:     req.Region,
		Kubeconfig: req.Kubeconfig,
		Reputation: 5.0, // 初始声誉
		Metadata:   req.Metadata,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, miner); err != nil {
		return nil, err
	}

	return miner, nil
}

// GetStatus 获取矿工状态
func (s *MinerService) GetStatus(ctx context.Context, minerID string) (*MinerStatus, error) {
	miner, err := s.repo.GetByID(ctx, minerID)
	if err != nil {
		return nil, err
	}

	// 检查 K8s 集群连接
	healthy, err := s.k8sClient.CheckHealth(miner.Kubeconfig)
	if err != nil || !healthy {
		miner.Status = MinerStatusOffline
	} else {
		miner.Status = MinerStatusOnline
	}

	// 更新状态
	if err := s.repo.Update(ctx, miner); err != nil {
		return nil, err
	}

	return &miner.Status, nil
}

// UpdateReputation 更新声誉
func (s *MinerService) UpdateReputation(ctx context.Context, minerID string, score float64) error {
	miner, err := s.repo.GetByID(ctx, minerID)
	if err != nil {
		return err
	}

	// 计算新声誉（加权平均）
	miner.Reputation = (miner.Reputation*0.9 + score*0.1)

	return s.repo.Update(ctx, miner)
}
```

### 3. 模型服务 ⭐⭐⭐

**实现** (`model.go`):
```go
package desktop

import (
	"context"
	"fmt"
)

type ModelService struct {
	repo      ModelRepository
	k8sClient *K8sClient
	minerRepo MinerRepository
}

type DeployModelRequest struct {
	MinerID       string            `json:"miner_id" binding:"required"`
	Name          string            `json:"name" binding:"required"`
	Type          string            `json:"type" binding:"required"` // chat, embedding, etc.
	Image         string            `json:"image" binding:"required"`
	Price         float64           `json:"price" binding:"required"`
	Resources     ResourceRequirements `json:"resources"`
	Environment   map[string]string `json:"environment"`
	HealthCheck   *HealthCheck      `json:"health_check"`
}

type Model struct {
	ID          string               `json:"id"`
	MinerID     string               `json:"miner_id"`
	Name        string               `json:"name"`
	Type        string               `json:"type"`
	Status      ModelStatus          `json:"status"`
	Image       string               `json:"image"`
	Price       float64              `json:"price"`
	Resources   ResourceRequirements `json:"resources"`
	Endpoint    string               `json:"endpoint"`
	Metrics     *ModelMetrics        `json:"metrics"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type ModelStatus string

const (
	ModelStatusPending  ModelStatus = "pending"
	ModelStatusRunning  ModelStatus = "running"
	ModelStatusStopped  ModelStatus = "stopped"
	ModelStatusFailed   ModelStatus = "failed"
)

type ResourceRequirements struct {
	CPU    string `json:"cpu"`     // e.g., "2000m"
	Memory string `json:"memory"`  // e.g., "4Gi"
	GPU    int    `json:"gpu"`     // GPU 数量
}

type HealthCheck struct {
	Path     string `json:"path"`
	Port     int    `json:"port"`
	Interval int    `json:"interval"` // 秒
}

type ModelMetrics struct {
	RequestCount  int64   `json:"request_count"`
	SuccessRate   float64 `json:"success_rate"`
	AvgLatency    int64   `json:"avg_latency"` // 毫秒
	TokensServed  int64   `json:"tokens_served"`
	Uptime        int64   `json:"uptime"` // 秒
}

func NewModelService(repo ModelRepository, k8sClient *K8sClient, minerRepo MinerRepository) *ModelService {
	return &ModelService{
		repo:      repo,
		k8sClient: k8sClient,
		minerRepo: minerRepo,
	}
}

// Deploy 部署模型
func (s *ModelService) Deploy(ctx context.Context, userID string, req *DeployModelRequest) (*Model, error) {
	// 验证矿工所有权
	miner, err := s.minerRepo.GetByID(ctx, req.MinerID)
	if err != nil {
		return nil, err
	}
	if miner.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// 创建模型记录
	model := &Model{
		ID:        generateID(),
		MinerID:   req.MinerID,
		Name:      req.Name,
		Type:      req.Type,
		Status:    ModelStatusPending,
		Image:     req.Image,
		Price:     req.Price,
		Resources: req.Resources,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	// 部署到 K8s
	go func() {
		if err := s.deployToK8s(context.Background(), miner, model, req); err != nil {
			model.Status = ModelStatusFailed
			s.repo.Update(context.Background(), model)
		}
	}()

	return model, nil
}

// deployToK8s 部署到 K8s 集群
func (s *ModelService) deployToK8s(ctx context.Context, miner *Miner, model *Model, req *DeployModelRequest) error {
	// 创建 Deployment
	deployment := s.buildDeployment(model, req)
	if err := s.k8sClient.CreateDeployment(ctx, miner.Kubeconfig, deployment); err != nil {
		return err
	}

	// 创建 Service
	service := s.buildService(model)
	if err := s.k8sClient.CreateService(ctx, miner.Kubeconfig, service); err != nil {
		return err
	}

	// 创建 Ingress
	ingress := s.buildIngress(model)
	if err := s.k8sClient.CreateIngress(ctx, miner.Kubeconfig, ingress); err != nil {
		return err
	}

	// 等待 Pod 就绪
	if err := s.k8sClient.WaitForPodReady(ctx, miner.Kubeconfig, model.ID); err != nil {
		return err
	}

	// 更新模型状态
	model.Status = ModelStatusRunning
	model.Endpoint = fmt.Sprintf("https://%s.models.gaas.ai", model.ID)
	return s.repo.Update(ctx, model)
}

// GetLogs 获取模型日志
func (s *ModelService) GetLogs(ctx context.Context, modelID string, lines int) (string, error) {
	model, err := s.repo.GetByID(ctx, modelID)
	if err != nil {
		return "", err
	}

	miner, err := s.minerRepo.GetByID(ctx, model.MinerID)
	if err != nil {
		return "", err
	}

	return s.k8sClient.GetPodLogs(ctx, miner.Kubeconfig, model.ID, lines)
}
```

### 4. 收益服务 ⭐⭐

**实现** (`earnings.go`):
```go
package desktop

import (
	"context"
	"time"
)

type EarningsService struct {
	repo EarningsRepository
}

type Earnings struct {
	TotalEarned   float64 `json:"total_earned"`   // 总收益
	LockedAmount  float64 `json:"locked_amount"`  // 锁定金额
	AvailableAmount float64 `json:"available_amount"` // 可提现金额
	PendingAmount float64 `json:"pending_amount"` // 待结算金额
}

type EarningsRecord struct {
	ID          string    `json:"id"`
	MinerID     string    `json:"miner_id"`
	ModelID     string    `json:"model_id"`
	Amount      float64   `json:"amount"`
	TokensUsed  int64     `json:"tokens_used"`
	LockedUntil time.Time `json:"locked_until"`
	Status      string    `json:"status"` // locked, available, withdrawn
	CreatedAt   time.Time `json:"created_at"`
}

type EarningsStats struct {
	Today      float64            `json:"today"`
	Yesterday  float64            `json:"yesterday"`
	ThisWeek   float64            `json:"this_week"`
	ThisMonth  float64            `json:"this_month"`
	ByModel    map[string]float64 `json:"by_model"`
	Trend      []DailyEarnings    `json:"trend"`
}

type DailyEarnings struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
}

func NewEarningsService(repo EarningsRepository) *EarningsService {
	return &EarningsService{
		repo: repo,
	}
}

// GetEarnings 获取收益概览
func (s *EarningsService) GetEarnings(ctx context.Context, userID string) (*Earnings, error) {
	records, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	earnings := &Earnings{}
	now := time.Now()

	for _, record := range records {
		earnings.TotalEarned += record.Amount

		switch record.Status {
		case "locked":
			if record.LockedUntil.After(now) {
				earnings.LockedAmount += record.Amount
			} else {
				earnings.AvailableAmount += record.Amount
			}
		case "available":
			earnings.AvailableAmount += record.Amount
		case "pending":
			earnings.PendingAmount += record.Amount
		}
	}

	return earnings, nil
}

// GetHistory 获取收益历史
func (s *EarningsService) GetHistory(ctx context.Context, userID string, limit, offset int) ([]*EarningsRecord, error) {
	return s.repo.GetHistory(ctx, userID, limit, offset)
}

// GetStats 获取收益统计
func (s *EarningsService) GetStats(ctx context.Context, userID string) (*EarningsStats, error) {
	records, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	stats := &EarningsStats{
		ByModel: make(map[string]float64),
	}

	now := time.Now()
	today := now.Truncate(24 * time.Hour)
	yesterday := today.Add(-24 * time.Hour)
	weekStart := today.Add(-7 * 24 * time.Hour)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	for _, record := range records {
		// 按时间统计
		if record.CreatedAt.After(today) {
			stats.Today += record.Amount
		}
		if record.CreatedAt.After(yesterday) && record.CreatedAt.Before(today) {
			stats.Yesterday += record.Amount
		}
		if record.CreatedAt.After(weekStart) {
			stats.ThisWeek += record.Amount
		}
		if record.CreatedAt.After(monthStart) {
			stats.ThisMonth += record.Amount
		}

		// 按模型统计
		stats.ByModel[record.ModelID] += record.Amount
	}

	// 生成趋势数据（最近 30 天）
	stats.Trend = s.generateTrend(records, 30)

	return stats, nil
}

// Withdraw 提现
func (s *EarningsService) Withdraw(ctx context.Context, userID string, amount float64) error {
	// 检查可用余额
	earnings, err := s.GetEarnings(ctx, userID)
	if err != nil {
		return err
	}

	if earnings.AvailableAmount < amount {
		return fmt.Errorf("insufficient balance")
	}

	// 创建提现记录
	return s.repo.CreateWithdrawal(ctx, userID, amount)
}
```

## API 接口定义

### 矿工管理

```
POST   /api/v1/desktop/miners              # 注册矿工
GET    /api/v1/desktop/miners/:id           # 获取矿工信息
PUT    /api/v1/desktop/miners/:id           # 更新矿工信息
DELETE /api/v1/desktop/miners/:id           # 删除矿工
GET    /api/v1/desktop/miners/:id/status    # 获取矿工状态
```

### 模型管理

```
POST   /api/v1/desktop/models               # 部署模型
GET    /api/v1/desktop/models                # 列出模型
GET    /api/v1/desktop/models/:id            # 获取模型详情
PUT    /api/v1/desktop/models/:id            # 更新模型
DELETE /api/v1/desktop/models/:id            # 删除模型
POST   /api/v1/desktop/models/:id/start      # 启动模型
POST   /api/v1/desktop/models/:id/stop       # 停止模型
GET    /api/v1/desktop/models/:id/logs       # 获取日志
```

### 收益管理

```
GET    /api/v1/desktop/earnings              # 获取收益概览
GET    /api/v1/desktop/earnings/history      # 获取收益历史
GET    /api/v1/desktop/earnings/stats        # 获取收益统计
POST   /api/v1/desktop/earnings/withdraw     # 提现
```

### 系统信息

```
GET    /api/v1/desktop/system/info           # 获取系统信息
GET    /api/v1/desktop/system/gpu            # 获取 GPU 信息
GET    /api/v1/desktop/system/metrics        # 获取系统指标
```

## 开发要点

### 1. 认证中间件

```go
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(401, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		userID, err := validateToken(token)
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}
```

### 2. 错误处理

```go
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func handleError(c *gin.Context, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		c.JSON(400, gin.H{"error": apiErr})
		return
	}

	c.JSON(500, gin.H{"error": "internal server error"})
}
```

### 3. 请求验证

```go
type DeployModelRequest struct {
	MinerID string `json:"miner_id" binding:"required"`
	Name    string `json:"name" binding:"required,min=3,max=50"`
	Price   float64 `json:"price" binding:"required,gt=0"`
}
```

## 常用命令

```bash
# 启动服务
go run cmd/server/main.go

# 运行测试
go test ./internal/miner/desktop/...

# 生成 API 文档
swag init -g internal/miner/desktop/handler.go
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**参考项目**: Antigravity-Manager
