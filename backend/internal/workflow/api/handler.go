// Package api provides HTTP API handlers for the workflow module
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// WorkflowService 工作流服务接口
type WorkflowService interface {
	// 工作流管理
	CreateWorkflow(ctx interface{}, userID string, req *CreateWorkflowRequest) (*WorkflowResponse, error)
	GetWorkflow(ctx interface{}, id string) (*WorkflowResponse, error)
	UpdateWorkflow(ctx interface{}, id string, req *UpdateWorkflowRequest) (*WorkflowResponse, error)
	DeleteWorkflow(ctx interface{}, id string) error
	ListWorkflows(ctx interface{}, filter *ListWorkflowsRequest) ([]*WorkflowResponse, int64, error)

	// 执行管理
	ExecuteWorkflow(ctx interface{}, id string, req *ExecuteWorkflowRequest, userID string) (*ExecuteWorkflowResponse, error)
	GetRun(ctx interface{}, runID string) (*WorkflowRunResponse, error)
	CancelRun(ctx interface{}, runID string, reason string) error
	ListRuns(ctx interface{}, workflowID string, filter *ListRunsRequest) ([]*WorkflowRunResponse, int64, error)
	GetRunLogs(ctx interface{}, runID string, nodeID string, level string, limit int) ([]*WorkflowLogResponse, error)

	// AI生成
	GenerateWorkflow(ctx interface{}, req *GenerateWorkflowRequest, userID string) (*GenerateWorkflowResponse, error)
	ValidateWorkflow(ctx interface{}, req *ValidateWorkflowRequest) (*ValidateWorkflowResponse, error)

	// 节点类型
	GetNodeTypes() []NodeTypeCategoryResponse
	GetNodeTypeSchema(nodeType string) (map[string]interface{}, error)

	// 定时任务管理
	ListSchedules(ctx interface{}, workflowID string, page, pageSize int) ([]*ScheduleResponse, int64, error)
	CreateSchedule(ctx interface{}, req *CreateScheduleRequest, userID string) (*ScheduleResponse, error)
	GetSchedule(ctx interface{}, id string) (*ScheduleResponse, error)
	UpdateSchedule(ctx interface{}, id string, req *UpdateScheduleRequest) (*ScheduleResponse, error)
	DeleteSchedule(ctx interface{}, id string) error

	// Webhook管理
	ListWebhooks(ctx interface{}, workflowID string) ([]*WebhookResponse, error)
	CreateWebhook(ctx interface{}, req *CreateWebhookRequest, userID string) (*WebhookResponse, error)
	GetWebhook(ctx interface{}, id string) (*WebhookResponse, error)
	UpdateWebhook(ctx interface{}, id string, req *UpdateWebhookRequest) (*WebhookResponse, error)
	DeleteWebhook(ctx interface{}, id string) error
	RegenerateWebhookSecret(ctx interface{}, id string) (string, error)

	// 模板管理
	ListTemplates(ctx interface{}, filter *ListTemplatesRequest) ([]*TemplateResponse, int64, error)
	GetTemplate(ctx interface{}, id string) (*TemplateResponse, error)

	// 版本管理
	ListWorkflowVersions(ctx interface{}, workflowID string) ([]*WorkflowVersionResponse, int64, error)
	CreateWorkflowVersion(ctx interface{}, workflowID string, createdBy string, changeLog string) (*WorkflowVersionResponse, error)
	RestoreWorkflowVersion(ctx interface{}, workflowID string, versionID string) error

	// 发布与克隆
	PublishWorkflow(ctx interface{}, id string) error
	CloneWorkflow(ctx interface{}, id string, newName string, ownerID string) (*WorkflowResponse, error)
	InstallTemplateAsWorkflow(ctx interface{}, templateID string, userID string) (*WorkflowResponse, error)
}

// WorkflowHandler 工作流HTTP处理器
type WorkflowHandler struct {
	service WorkflowService
}

// NewWorkflowHandler 创建工作流处理器
func NewWorkflowHandler(service WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{service: service}
}

// RegisterRoutes 注册路由
func (h *WorkflowHandler) RegisterRoutes(router *gin.RouterGroup) {
	// 工作流管理
	workflows := router.Group("/workflows")
	{
		workflows.POST("", h.CreateWorkflow)
		workflows.GET("", h.ListWorkflows)
		workflows.POST("/generate", h.GenerateWorkflow)
		workflows.POST("/validate", h.ValidateWorkflow)

		// 特定工作流操作
		workflow := workflows.Group("/:id")
		{
			workflow.GET("", h.GetWorkflow)
			workflow.PUT("", h.UpdateWorkflow)
			workflow.DELETE("", h.DeleteWorkflow)
			workflow.POST("/execute", h.ExecuteWorkflow)
			workflow.GET("/runs", h.ListRuns)
		}
	}

	// 执行管理
	runs := router.Group("/runs")
	{
		runs.GET("/:id", h.GetRun)
		runs.POST("/:id/cancel", h.CancelRun)
		runs.GET("/:id/logs", h.GetRunLogs)
		runs.GET("/:id/stream", h.StreamRun)
	}

	// 节点类型
	nodes := router.Group("/nodes")
	{
		nodes.GET("/types", h.GetNodeTypes)
		nodes.GET("/:type/schema", h.GetNodeTypeSchema)
	}
}

// CreateWorkflow 创建工作流
// @Summary 创建工作流
// @Description 创建一个新的工作流定义
// @Tags workflows
// @Accept json
// @Produce json
// @Param request body CreateWorkflowRequest true "工作流创建请求"
// @Success 201 {object} Response{data=WorkflowResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/workflows [post]
func (h *WorkflowHandler) CreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid request: "+err.Error()))
		return
	}

	userID := c.GetString(string(ContextKeyUserID))
	if userID == "" {
		// Fallback to X-User-ID header for testing
		userID = c.GetHeader("X-User-ID")
	}
	if userID == "" {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(CodeUnauthorized, "user not authenticated"))
		return
	}

	workflow, err := h.service.CreateWorkflow(c, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to create workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, NewSuccessResponse(workflow))
}

// GetWorkflow 获取工作流详情
// @Summary 获取工作流详情
// @Description 根据ID获取工作流详细信息
// @Tags workflows
// @Produce json
// @Param id path string true "工作流ID"
// @Success 200 {object} Response{data=WorkflowResponse}
// @Failure 404 {object} Response
// @Router /api/v1/workflows/{id} [get]
func (h *WorkflowHandler) GetWorkflow(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow id is required"))
		return
	}

	workflow, err := h.service.GetWorkflow(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "workflow not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to get workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(workflow))
}

// UpdateWorkflow 更新工作流
// @Summary 更新工作流
// @Description 更新工作流定义
// @Tags workflows
// @Accept json
// @Produce json
// @Param id path string true "工作流ID"
// @Param request body UpdateWorkflowRequest true "工作流更新请求"
// @Success 200 {object} Response{data=WorkflowResponse}
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/workflows/{id} [put]
func (h *WorkflowHandler) UpdateWorkflow(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow id is required"))
		return
	}

	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid request: "+err.Error()))
		return
	}

	workflow, err := h.service.UpdateWorkflow(c, id, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "workflow not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to update workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(workflow))
}

// DeleteWorkflow 删除工作流
// @Summary 删除工作流
// @Description 删除工作流定义
// @Tags workflows
// @Param id path string true "工作流ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/workflows/{id} [delete]
func (h *WorkflowHandler) DeleteWorkflow(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow id is required"))
		return
	}

	err := h.service.DeleteWorkflow(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "workflow not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to delete workflow: "+err.Error()))
		return
	}

	c.Status(http.StatusNoContent)
}

// ListWorkflows 获取工作流列表
// @Summary 获取工作流列表
// @Description 获取工作流列表，支持分页、过滤和排序
// @Tags workflows
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param name query string false "名称过滤"
// @Param status query string false "状态过滤"
// @Param tags query []string false "标签过滤"
// @Param sort_by query string false "排序字段" default(updated_at)
// @Param sort_order query string false "排序方向" default(desc)
// @Success 200 {object} PagedResponse{data=[]WorkflowResponse}
// @Router /api/v1/workflows [get]
func (h *WorkflowHandler) ListWorkflows(c *gin.Context) {
	var req ListWorkflowsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid query parameters: "+err.Error()))
		return
	}

	workflows, total, err := h.service.ListWorkflows(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to list workflows: "+err.Error()))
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

	c.JSON(http.StatusOK, NewPagedResponse(workflows, meta))
}

// ExecuteWorkflow 执行工作流
// @Summary 执行工作流
// @Description 执行指定的工作流
// @Tags workflows
// @Accept json
// @Produce json
// @Param id path string true "工作流ID"
// @Param request body ExecuteWorkflowRequest true "执行请求"
// @Success 202 {object} Response{data=ExecuteWorkflowResponse}
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/workflows/{id}/execute [post]
func (h *WorkflowHandler) ExecuteWorkflow(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow id is required"))
		return
	}

	var req ExecuteWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid request: "+err.Error()))
		return
	}

	// 设置默认值
	if req.Mode == "" {
		req.Mode = "async"
	}

	userID := c.GetString(string(ContextKeyUserID))
	if userID == "" {
		// Fallback to X-User-ID header for testing
		userID = c.GetHeader("X-User-ID")
	}

	result, err := h.service.ExecuteWorkflow(c, id, &req, userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "workflow not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to execute workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusAccepted, NewSuccessResponse(result))
}

// GetRun 获取执行详情
// @Summary 获取执行详情
// @Description 获取工作流执行的详细信息
// @Tags runs
// @Produce json
// @Param id path string true "执行ID"
// @Success 200 {object} Response{data=WorkflowRunResponse}
// @Failure 404 {object} Response
// @Router /api/v1/runs/{id} [get]
func (h *WorkflowHandler) GetRun(c *gin.Context) {
	runID := c.Param("id")
	if runID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "run id is required"))
		return
	}

	run, err := h.service.GetRun(c, runID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "run not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to get run: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(run))
}

// CancelRun 取消执行
// @Summary 取消执行
// @Description 取消正在执行的工作流
// @Tags runs
// @Accept json
// @Produce json
// @Param id path string true "执行ID"
// @Param request body CancelRunRequest false "取消原因"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/runs/{id}/cancel [post]
func (h *WorkflowHandler) CancelRun(c *gin.Context) {
	runID := c.Param("id")
	if runID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "run id is required"))
		return
	}

	var req CancelRunRequest
	c.ShouldBindJSON(&req) // 可选参数

	err := h.service.CancelRun(c, runID, req.Reason)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "run not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to cancel run: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(gin.H{"message": "run cancelled successfully"}))
}

// ListRuns 获取执行历史
// @Summary 获取执行历史
// @Description 获取工作流的执行历史记录
// @Tags workflows
// @Produce json
// @Param id path string true "工作流ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param status query string false "状态过滤"
// @Param sort_by query string false "排序字段" default(started_at)
// @Param sort_order query string false "排序方向" default(desc)
// @Success 200 {object} PagedResponse{data=[]WorkflowRunResponse}
// @Router /api/v1/workflows/{id}/runs [get]
func (h *WorkflowHandler) ListRuns(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow id is required"))
		return
	}

	var req ListRunsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid query parameters: "+err.Error()))
		return
	}

	runs, total, err := h.service.ListRuns(c, workflowID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to list runs: "+err.Error()))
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

	c.JSON(http.StatusOK, NewPagedResponse(runs, meta))
}

// GetRunLogs 获取执行日志
// @Summary 获取执行日志
// @Description 获取工作流执行的日志
// @Tags runs
// @Produce json
// @Param id path string true "执行ID"
// @Param node_id query string false "节点ID过滤"
// @Param level query string false "日志级别过滤"
// @Param limit query int false "日志数量限制" default(100)
// @Success 200 {object} Response{data=[]WorkflowLogResponse}
// @Router /api/v1/runs/{id}/logs [get]
func (h *WorkflowHandler) GetRunLogs(c *gin.Context) {
	runID := c.Param("id")
	if runID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "run id is required"))
		return
	}

	nodeID := c.Query("node_id")
	level := c.Query("level")
	limitStr := c.DefaultQuery("limit", "100")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	logs, err := h.service.GetRunLogs(c, runID, nodeID, level, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to get logs: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(logs))
}

// StreamRun 流式获取执行结果
// @Summary 流式获取执行结果
// @Description 使用SSE流式获取工作流执行结果
// @Tags runs
// @Produce text/event-stream
// @Param id path string true "执行ID"
// @Router /api/v1/runs/{id}/stream [get]
func (h *WorkflowHandler) StreamRun(c *gin.Context) {
	runID := c.Param("id")
	if runID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "run id is required"))
		return
	}

	// 设置SSE头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// 创建心跳定时器
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	// 模拟流式数据（实际实现应该连接到执行引擎的事件流）
	clientGone := c.Request.Context().Done()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-clientGone:
			return false
		case <-heartbeat.C:
			// 发送心跳
			event := StreamEvent{
				Type:      "heartbeat",
				RunID:     runID,
				Timestamp: time.Now(),
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			return true
		case <-time.After(1 * time.Second):
			// 检查执行状态并发送更新
			return true
		}
	})
}

// GenerateWorkflow AI生成工作流
// @Summary AI生成工作流
// @Description 使用AI根据自然语言描述生成工作流
// @Tags workflows
// @Accept json
// @Produce json
// @Param request body GenerateWorkflowRequest true "生成请求"
// @Success 201 {object} Response{data=GenerateWorkflowResponse}
// @Failure 400 {object} Response
// @Router /api/v1/workflows/generate [post]
func (h *WorkflowHandler) GenerateWorkflow(c *gin.Context) {
	var req GenerateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid request: "+err.Error()))
		return
	}

	userID := c.GetString(string(ContextKeyUserID))

	result, err := h.service.GenerateWorkflow(c, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to generate workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, NewSuccessResponse(result))
}

// ValidateWorkflow 验证工作流
// @Summary 验证工作流
// @Description 验证工作流定义的合法性
// @Tags workflows
// @Accept json
// @Produce json
// @Param request body ValidateWorkflowRequest true "验证请求"
// @Success 200 {object} Response{data=ValidateWorkflowResponse}
// @Failure 400 {object} Response
// @Router /api/v1/workflows/validate [post]
func (h *WorkflowHandler) ValidateWorkflow(c *gin.Context) {
	var req ValidateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid request: "+err.Error()))
		return
	}

	result, err := h.service.ValidateWorkflow(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to validate workflow: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(result))
}

// GetNodeTypes 获取支持的节点类型
// @Summary 获取节点类型
// @Description 获取所有支持的工作流节点类型
// @Tags nodes
// @Produce json
// @Success 200 {object} Response{data=[]NodeTypeCategoryResponse}
// @Router /api/v1/nodes/types [get]
func (h *WorkflowHandler) GetNodeTypes(c *gin.Context) {
	categories := h.service.GetNodeTypes()
	c.JSON(http.StatusOK, NewSuccessResponse(categories))
}

// GetNodeTypeSchema 获取节点配置Schema
// @Summary 获取节点Schema
// @Description 获取指定节点类型的配置Schema
// @Tags nodes
// @Produce json
// @Param type path string true "节点类型"
// @Success 200 {object} Response{data=map[string]interface{}}
// @Failure 404 {object} Response
// @Router /api/v1/nodes/{type}/schema [get]
func (h *WorkflowHandler) GetNodeTypeSchema(c *gin.Context) {
	nodeType := c.Param("type")
	if nodeType == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "node type is required"))
		return
	}

	schema, err := h.service.GetNodeTypeSchema(nodeType)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "node type not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, "failed to get schema: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(schema))
}
