// Package api provides HTTP handlers for AIZC module
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gaas-platform/backend/internal/aizc/daemon"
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
	module     ModuleInterface
	podManager *pod.Manager
}

// NewHandler creates a new Handler
func NewHandler(module ModuleInterface, podManager *pod.Manager) *Handler {
	return &Handler{
		module:     module,
		podManager: podManager,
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
		}

		// Task execution routes
		tasks := aizc.Group("/tasks")
		{
			tasks.POST("", h.executeTask)
			tasks.POST("/stream", h.executeTaskStream)
		}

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
