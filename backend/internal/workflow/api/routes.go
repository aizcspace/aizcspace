// Package api provides HTTP API routes for the workflow module
package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RouterConfig 路由配置
type RouterConfig struct {
	// 认证配置
	JWTSecret       string
	KeycloakClient  KeycloakClient

	// 限流配置
	RateLimitRate   rate.Limit
	RateLimitBurst  int

	// CORS配置
	AllowedOrigins  []string

	// 超时配置
	RequestTimeout  time.Duration
}

// DefaultRouterConfig 返回默认路由配置
func DefaultRouterConfig() *RouterConfig {
	return &RouterConfig{
		JWTSecret:      "your-secret-key",
		RateLimitRate:  rate.Limit(100), // 100 req/s
		RateLimitBurst: 200,
		AllowedOrigins: []string{"*"},
		RequestTimeout: 30 * time.Second,
	}
}

// SetupRouter 设置并配置路由
func SetupRouter(handler *WorkflowHandler, config *RouterConfig) *gin.Engine {
	if config == nil {
		config = DefaultRouterConfig()
	}

	// 创建Gin引擎
	router := gin.New()

	// 注册全局中间件
	router.Use(RecoveryMiddleware())
	router.Use(LoggerMiddleware())
	router.Use(RequestIDMiddleware())
	router.Use(CORSMiddleware(config.AllowedOrigins))
	router.Use(ValidationMiddleware())

	// 健康检查端点（无需认证）
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"service":   "workflow",
			"timestamp": time.Now().Unix(),
		})
	})

	// 版本信息
	router.GET("/version", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"version":   "v1.0.0",
			"service":   "workflow",
			"api_version": "v1",
		})
	})

	// API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// 认证中间件
		authMiddleware := NewAuthMiddleware(config.JWTSecret, config.KeycloakClient)

		// 限流中间件
		rateLimiter := NewRateLimiter(config.RateLimitRate, config.RateLimitBurst)

		// 公开路由（无需认证）
		_ = v1.Group("")
		{
			// 可以在这里添加公开API端点
		}

		// 需要认证的路由
		authenticated := v1.Group("")
		authenticated.Use(authMiddleware.Middleware())
		authenticated.Use(RateLimitMiddleware(rateLimiter))
		authenticated.Use(WorkspaceMiddleware())
		authenticated.Use(TimeoutMiddleware(config.RequestTimeout))
		{
			// 注册工作流路由
			handler.RegisterRoutes(authenticated)
		}

		// 管理员路由（需要admin角色）
		admin := v1.Group("/admin")
		admin.Use(authMiddleware.Middleware())
		admin.Use(RequireRole("admin", "super-admin"))
		{
			// 管理员专用端点
			admin.GET("/workflows", handler.ListAllWorkflows)
			admin.GET("/runs", handler.ListAllRuns)
			admin.GET("/stats", handler.GetSystemStats)
		}
	}

	return router
}

// SetupRouterWithService 使用服务创建路由（便捷函数）
func SetupRouterWithService(service WorkflowService, config *RouterConfig) *gin.Engine {
	handler := NewWorkflowHandler(service)
	return SetupRouter(handler, config)
}

// ListAllWorkflows 获取所有工作流（管理员接口）
func (h *WorkflowHandler) ListAllWorkflows(c *gin.Context) {
	var req ListWorkflowsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, NewErrorResponse(CodeBadRequest, "invalid query parameters: "+err.Error()))
		return
	}

	// 移除用户过滤，获取所有工作流
	workflows, total, err := h.service.ListWorkflows(c, &req)
	if err != nil {
		c.JSON(500, NewErrorResponse(CodeInternalError, "failed to list workflows: "+err.Error()))
		return
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	meta := PageMeta{
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}

	c.JSON(200, NewPagedResponse(workflows, meta))
}

// ListAllRuns 获取所有执行记录（管理员接口）
func (h *WorkflowHandler) ListAllRuns(c *gin.Context) {
	var req ListRunsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, NewErrorResponse(CodeBadRequest, "invalid query parameters: "+err.Error()))
		return
	}

	// 获取所有执行记录（不限制工作流ID）
	runs, total, err := h.service.ListRuns(c, "", &req)
	if err != nil {
		c.JSON(500, NewErrorResponse(CodeInternalError, "failed to list runs: "+err.Error()))
		return
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	meta := PageMeta{
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}

	c.JSON(200, NewPagedResponse(runs, meta))
}

// GetSystemStats 获取系统统计（管理员接口）
func (h *WorkflowHandler) GetSystemStats(c *gin.Context) {
	// 这里可以返回系统统计信息
	// 实际实现需要与存储层交互
	stats := gin.H{
		"workflows": gin.H{
			"total": 0, // 从服务获取
			"active": 0,
			"draft": 0,
		},
		"runs": gin.H{
			"total":    0,
			"running":  0,
			"completed": 0,
			"failed":   0,
		},
		"nodes": gin.H{
			"executed_today": 0,
			"avg_duration":   0,
		},
		"timestamp": time.Now().Unix(),
	}

	c.JSON(200, NewSuccessResponse(stats))
}

// MonitoringService 监控服务接口
type MonitoringService interface {
	GetRealTimeStats() *RealTimeStats
	GetExecutionMetrics(executionID string) (*ExecutionMetricsResponse, error)
	GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*WorkflowMetricsResponse, error)
	GetWorkerStats() map[string]*WorkerStatsResponse
	ListExecutions(filter ExecutionFilter) ([]*ExecutionSummaryResponse, error)
}

// RealTimeStats 实时统计
type RealTimeStats struct {
	ActiveExecutions   int           `json:"active_executions"`
	QueuedExecutions   int           `json:"queued_executions"`
	TotalExecutions    int64         `json:"total_executions"`
	ExecutionsLastHour int64         `json:"executions_last_hour"`
	AvgExecutionTime   time.Duration `json:"avg_execution_time"`
	SuccessRate        float64       `json:"success_rate"`
	WorkerCount        int           `json:"worker_count"`
	ActiveWorkers      int           `json:"active_workers"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

// ExecutionMetricsResponse 执行指标响应
type ExecutionMetricsResponse struct {
	ExecutionID    string                 `json:"execution_id"`
	WorkflowID     string                 `json:"workflow_id"`
	Status         string                 `json:"status"`
	StartedAt      time.Time              `json:"started_at"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	Duration       time.Duration          `json:"duration"`
	NodeCount      int                    `json:"node_count"`
	NodesCompleted int                    `json:"nodes_completed"`
	NodesFailed    int                    `json:"nodes_failed"`
}

// WorkflowMetricsResponse 工作流指标响应
type WorkflowMetricsResponse struct {
	WorkflowID           string                `json:"workflow_id"`
	TotalExecutions      int64                 `json:"total_executions"`
	SuccessfulExecutions int64                 `json:"successful_executions"`
	FailedExecutions     int64                 `json:"failed_executions"`
	SuccessRate          float64               `json:"success_rate"`
	AvgExecutionTime     time.Duration         `json:"avg_execution_time"`
	P95ExecutionTime     time.Duration         `json:"p95_execution_time"`
	P99ExecutionTime     time.Duration         `json:"p99_execution_time"`
	NodeTypeStats        map[string]NodeTypeStatsResponse `json:"node_type_stats"`
}

// NodeTypeStatsResponse 节点类型统计响应
type NodeTypeStatsResponse struct {
	NodeType        string        `json:"node_type"`
	TotalExecutions int64         `json:"total_executions"`
	SuccessCount    int64         `json:"success_count"`
	FailureCount    int64         `json:"failure_count"`
	AvgDuration     time.Duration `json:"avg_duration"`
}

// WorkerStatsResponse Worker统计响应
type WorkerStatsResponse struct {
	WorkerID       string        `json:"worker_id"`
	TasksAssigned  int64         `json:"tasks_assigned"`
	TasksCompleted int64         `json:"tasks_completed"`
	TasksFailed    int64         `json:"tasks_failed"`
	AvgExecTime    time.Duration `json:"avg_exec_time"`
	LastActive     time.Time     `json:"last_active"`
}

// ExecutionSummaryResponse 执行摘要响应
type ExecutionSummaryResponse struct {
	ExecutionID  string        `json:"execution_id"`
	WorkflowID   string        `json:"workflow_id"`
	WorkflowName string        `json:"workflow_name"`
	Status       string        `json:"status"`
	TriggeredBy  string        `json:"triggered_by"`
	StartedAt    time.Time     `json:"started_at"`
	CompletedAt  *time.Time    `json:"completed_at,omitempty"`
	Duration     time.Duration `json:"duration"`
	NodeCount    int           `json:"node_count"`
}

// ExecutionFilter 执行过滤器
type ExecutionFilter struct {
	WorkflowID string
	Status     string
	TriggeredBy string
	StartTime  *time.Time
	EndTime    *time.Time
	Page       int
	PageSize   int
}
