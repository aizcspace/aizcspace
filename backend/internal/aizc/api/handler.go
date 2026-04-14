// Package api provides HTTP handlers for AIZC module
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gaas-platform/backend/internal/aizc/daemon"
	"gaas-platform/backend/internal/aizc/learning"
	"gaas-platform/backend/internal/aizc/pod"
	"gaas-platform/backend/internal/aizc/session"
	"gaas-platform/backend/internal/aizc/stream"
	"gaas-platform/backend/internal/aizc/task"
	"gaas-platform/backend/internal/aizc/types"

	"github.com/gin-gonic/gin"
)

// ModuleInterface defines the interface for AIZC module
type ModuleInterface interface {
	ExecuteTask(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (*types.TaskResponse, error)
	ExecuteTaskStream(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (<-chan types.StreamEvent, error)
	GetHealthChecker() HealthCheckerInterface
	GetTaskQueue() task.Queue
	GetDaemonRegistry() daemon.Registry
}

// HealthCheckerInterface defines the interface for health checker
type HealthCheckerInterface interface {
	CheckPodHealth(ctx context.Context, podName string) (*types.HealthStatus, error)
}

// Handler handles HTTP requests for AIZC module
type Handler struct {
	module          ModuleInterface
	podManager      *pod.Manager
	stateManager    *pod.StateManager
	strategyEngine  *learning.StrategyEngine
	taskQueue       task.Queue
	daemonRegistry  daemon.Registry
	sessionManager  session.Manager
	streamReporter  stream.Reporter
}

// NewHandler creates a new Handler
func NewHandler(module ModuleInterface, podManager *pod.Manager, sessMgr session.Manager, reporter stream.Reporter, stateManager *pod.StateManager, strategyEngine *learning.StrategyEngine) *Handler {
	return &Handler{
		module:         module,
		podManager:     podManager,
		stateManager:   stateManager,
		strategyEngine: strategyEngine,
		taskQueue:      module.GetTaskQueue(),
		daemonRegistry: module.GetDaemonRegistry(),
		sessionManager: sessMgr,
		streamReporter: reporter,
	}
}

// RegisterRoutes registers all routes for AIZC module
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	aizc := r.Group("/aizc")
	{
		// Pod management routes
		pods := aizc.Group("/pods")
		{
			pods.GET("", h.listPods)
			pods.GET("/:userID", h.getUserPod)
			pods.POST("/:userID", h.createUserPod)
			pods.DELETE("/:userID", h.deleteUserPod)
			pods.POST("/:userID/restart", h.restartUserPod)
			pods.POST("/:userID/hibernate", h.hibernateUserPod)
			pods.POST("/:userID/wake", h.wakeUserPod)
		}

		// Task execution routes
		tasks := aizc.Group("/tasks")
		{
			tasks.POST("", h.executeTask)
			tasks.POST("/stream", h.executeTaskStream)
			tasks.POST("/claim", h.claimTask)
			tasks.POST("/:id/complete", h.completeTask)
			tasks.POST("/:id/fail", h.failTask)
		}

		// Daemon routes
		daemons := aizc.Group("/daemons")
		{
			daemons.POST("/register", h.registerDaemon)
			daemons.POST("/:id/heartbeat", h.daemonHeartbeat)
			daemons.POST("/heartbeat", h.daemonHeartbeatBody) // Python daemon compat
		}

		// Stream reporting
		aizc.POST("/stream/batch", h.reportStreamBatch)
		aizc.POST("/tasks/report", h.reportTaskProgress) // Python daemon compat

		// Strategy routes
		strategies := aizc.Group("/strategies")
		{
			strategies.POST("/:id/rollback", h.rollbackStrategy)
		}

		// Session resume
		aizc.POST("/sessions/:id/resume", h.resumeSession)

		// Health routes
		aizc.GET("/health", h.healthCheck)
		aizc.GET("/health/:userID", h.checkUserPodHealth)
	}
}

// listPods handles GET /api/v1/aizc/pods
func (h *Handler) listPods(c *gin.Context) {
	pods, err := h.podManager.ListPods(c.Request.Context(), map[string]string{"app": "aizc"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"pods": pods.Items})
}

// getUserPod handles GET /api/v1/aizc/pods/:userID
func (h *Handler) getUserPod(c *gin.Context) {
	userID := c.Param("userID")
	status, err := h.podManager.GetUserPodStatus(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pod not found"})
		return
	}

	c.JSON(http.StatusOK, status)
}

// createUserPod handles POST /api/v1/aizc/pods/:userID
func (h *Handler) createUserPod(c *gin.Context) {
	userID := c.Param("userID")
	var req struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.podManager.CreateUserPod(c.Request.Context(), userID, req.WorkspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// deleteUserPod handles DELETE /api/v1/aizc/pods/:userID
func (h *Handler) deleteUserPod(c *gin.Context) {
	userID := c.Param("userID")
	if err := h.podManager.DeleteUserPod(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "pod deleted"})
}

// restartUserPod handles POST /api/v1/aizc/pods/:userID/restart
func (h *Handler) restartUserPod(c *gin.Context) {
	userID := c.Param("userID")
	var req struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.podManager.RestartPod(c.Request.Context(), userID, req.WorkspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

// executeTask handles POST /api/v1/aizc/tasks
func (h *Handler) executeTask(c *gin.Context) {
	var req struct {
		Type        string                 `json:"type"`
		Description string                 `json:"description"`
		Context     map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	workspaceID := c.GetString("workspaceID")

	// Use module's ExecuteTask method
	resp, err := h.module.ExecuteTask(c.Request.Context(), userID, workspaceID, &types.TaskRequest{
		Type:        types.TaskType(req.Type),
		Description: req.Description,
		Context:     req.Context,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// executeTaskStream handles POST /api/v1/aizc/tasks/stream
func (h *Handler) executeTaskStream(c *gin.Context) {
	var req struct {
		Type        string                 `json:"type"`
		Description string                 `json:"description"`
		Context     map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	workspaceID := c.GetString("workspaceID")

	events, err := h.module.ExecuteTaskStream(c.Request.Context(), userID, workspaceID, &types.TaskRequest{
		Type:        types.TaskType(req.Type),
		Description: req.Description,
		Context:     req.Context,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Stream events
	c.Stream(func(w io.Writer) bool {
		event, ok := <-events
		if !ok {
			return false
		}

		data, _ := json.Marshal(event)
		c.SSEvent("message", string(data))
		return true
	})
}

// healthCheck handles GET /api/v1/aizc/health
func (h *Handler) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// checkUserPodHealth handles GET /api/v1/aizc/health/:userID
func (h *Handler) checkUserPodHealth(c *gin.Context) {
	userID := c.Param("userID")
	podName := fmt.Sprintf("aizc-%s", userID)

	status, err := h.module.GetHealthChecker().CheckPodHealth(c.Request.Context(), podName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// registerDaemon handles POST /api/v1/aizc/daemons/register
func (h *Handler) registerDaemon(c *gin.Context) {
	var req struct {
		ID           string   `json:"id"`
		Hostname     string   `json:"hostname"`
		OS           string   `json:"os"`
		Version      string   `json:"version"`
		Capabilities []string `json:"capabilities"`
		Workdir      string   `json:"workdir"`
		Status       string   `json:"status"`
		IP           string   `json:"ip"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	if userID == "" {
		userID = c.GetHeader("X-User-ID")
	}
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	info := &daemon.Info{
		ID:           req.ID,
		UserID:       userID,
		Hostname:     req.Hostname,
		OS:           req.OS,
		Version:      req.Version,
		Capabilities: req.Capabilities,
		Workdir:      req.Workdir,
		Status:       req.Status,
		IP:           req.IP,
	}
	if info.Status == "" {
		info.Status = "online"
	}

	if err := h.daemonRegistry.Register(c.Request.Context(), info); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"daemon_id": info.ID, "status": "registered"})
}

// daemonHeartbeat handles POST /api/v1/aizc/daemons/:id/heartbeat
func (h *Handler) daemonHeartbeat(c *gin.Context) {
	daemonID := c.Param("id")
	if err := h.daemonRegistry.Heartbeat(c.Request.Context(), daemonID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// daemonHeartbeatBody handles POST /api/v1/aizc/daemons/heartbeat (Python daemon compat)
func (h *Handler) daemonHeartbeatBody(c *gin.Context) {
	var req struct {
		DaemonID string `json:"daemon_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.DaemonID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "daemon_id is required"})
		return
	}
	if err := h.daemonRegistry.Heartbeat(c.Request.Context(), req.DaemonID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// claimTask handles POST /api/v1/aizc/tasks/claim
func (h *Handler) claimTask(c *gin.Context) {
	var req struct {
		DaemonID string `json:"daemon_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t, err := h.taskQueue.ClaimTask(c.Request.Context(), req.DaemonID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if t == nil {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, t)
}

// completeTask handles POST /api/v1/aizc/tasks/:id/complete
func (h *Handler) completeTask(c *gin.Context) {
	taskID := c.Param("id")
	var result task.TaskResult
	if err := c.ShouldBindJSON(&result); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.taskQueue.CompleteTask(c.Request.Context(), taskID, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}

// failTask handles POST /api/v1/aizc/tasks/:id/fail
func (h *Handler) failTask(c *gin.Context) {
	taskID := c.Param("id")
	var req struct {
		ErrorMsg string `json:"error_msg"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.taskQueue.FailTask(c.Request.Context(), taskID, req.ErrorMsg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "failed"})
}

// reportStreamBatch handles POST /api/v1/aizc/stream/batch
func (h *Handler) reportStreamBatch(c *gin.Context) {
	var batch stream.Batch
	if err := c.ShouldBindJSON(&batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.streamReporter.ReportBatch(&batch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "received"})
}

// reportTaskProgress handles POST /api/v1/aizc/tasks/report (Python daemon compat)
func (h *Handler) reportTaskProgress(c *gin.Context) {
	var req struct {
		TaskID   string            `json:"task_id"`
		Messages []stream.Message  `json:"messages"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	batch := stream.Batch{
		TaskID:   req.TaskID,
		Messages: req.Messages,
	}
	if err := h.streamReporter.ReportBatch(&batch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "received"})
}

// resumeSession handles POST /api/v1/aizc/sessions/:id/resume
func (h *Handler) resumeSession(c *gin.Context) {
	sessionID := c.Param("id")
	var req struct {
		DaemonID string `json:"daemon_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	state, err := h.sessionManager.ResumeSession(c.Request.Context(), sessionID, req.DaemonID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, state)
}

// hibernateUserPod handles POST /api/v1/aizc/pods/:userID/hibernate
func (h *Handler) hibernateUserPod(c *gin.Context) {
	userID := c.Param("userID")
	podName := fmt.Sprintf("aizc-%s", userID)

	if h.stateManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "state manager not available"})
		return
	}

	if err := h.stateManager.HibernatePod(c.Request.Context(), podName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"status":  "hibernating",
		"message": "Pod is being hibernated",
	})
}

// wakeUserPod handles POST /api/v1/aizc/pods/:userID/wake
func (h *Handler) wakeUserPod(c *gin.Context) {
	userID := c.Param("userID")
	podName := fmt.Sprintf("aizc-%s", userID)

	if h.stateManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "state manager not available"})
		return
	}

	if err := h.stateManager.WakePod(c.Request.Context(), podName, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"status":  "waking",
		"message": "Pod is being woken up",
	})
}

// rollbackStrategy handles POST /api/v1/aizc/strategies/:id/rollback
func (h *Handler) rollbackStrategy(c *gin.Context) {
	strategyID := c.Param("id")

	if h.strategyEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "strategy engine not available"})
		return
	}

	rolledBack, err := h.strategyEngine.RollbackStrategy(c.Request.Context(), strategyID)
	if err != nil {
		if err == types.ErrStrategyNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":       true,
		"strategy": rolledBack,
		"message":  "Strategy rolled back successfully",
	})
}
