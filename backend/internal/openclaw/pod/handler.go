// Package pod provides HTTP handlers for OpenClaw pod allocation
package pod

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/openclaw/pod/service"
	"gaas-platform/backend/internal/openclaw/pod/types"
	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for pod allocation
type Handler struct {
	podService *service.PodService
}

// NewHandler creates a new handler
func NewHandler(podService *service.PodService) *Handler {
	return &Handler{podService: podService}
}

// RegisterRoutes registers routes to the router group
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	// Pod allocation
	group.POST("/allocate", h.AllocatePod)
	group.GET("/status/:user_id", h.GetPodStatus)
	group.POST("/release/:user_id", h.ReleasePod)

	// Workspace task management
	group.POST("/:user_id/workspace/:type/task", h.CreateTask)
	group.GET("/:user_id/tasks", h.ListTasks)
	group.GET("/:user_id/tasks/:task_id", h.GetTask)
	group.PUT("/:user_id/tasks/:task_id/cancel", h.CancelTask)
}

// AllocatePod handles pod allocation request
func (h *Handler) AllocatePod(c *gin.Context) {
	var req types.AllocateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID := c.GetString("user_id")
	if userID != "" {
		req.UserID = userID
	}

	if req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	pod, err := h.podService.AllocatePod(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case service.ErrNoAvailableNode:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no available nodes"})
		case service.ErrInsufficientQuota:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient resource quota"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Build response with workspace endpoints
	c.JSON(http.StatusOK, types.AllocateResponse{
		PodID:       pod.ID,
		PodIP:       pod.PodIP,
		Status:      pod.Status,
		Workspaces:  nil, // Will be populated by service
		SandboxPath: pod.SandboxPath,
		ExpiresAt:   pod.ExpiresAt,
	})
}

// GetPodStatus handles pod status query
func (h *Handler) GetPodStatus(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Verify ownership (in production, check against authenticated user)
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	status, err := h.podService.GetPodStatus(c.Request.Context(), userID)
	if err != nil {
		switch err {
		case service.ErrPodNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "pod not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, status)
}

// ReleasePod handles pod release request
func (h *Handler) ReleasePod(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Verify ownership
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	var req types.ReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default values if no body provided
		req.PreserveSandbox = true
		req.ReleaseDelay = 0
	}

	if err := h.podService.ReleasePod(c.Request.Context(), userID, &req); err != nil {
		switch err {
		case service.ErrPodNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "pod not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "pod release scheduled",
		"user_id":      userID,
		"preserve_sandbox": req.PreserveSandbox,
		"release_delay":    req.ReleaseDelay,
	})
}

// CreateTask handles task creation
func (h *Handler) CreateTask(c *gin.Context) {
	userID := c.Param("user_id")
	workspaceType := c.Param("type")

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Verify ownership
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	if workspaceType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace type is required"})
		return
	}

	var req types.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.podService.ScheduleTask(c.Request.Context(), userID, workspaceType, &req)
	if err != nil {
		switch err {
		case service.ErrPodNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "pod not found"})
		case service.ErrPodNotHealthy:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "pod is not healthy"})
		case service.ErrWorkspaceNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		case service.ErrWorkspaceFull:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "workspace task queue is full"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, types.CreateTaskResponse{
		TaskID:        task.ID,
		Status:        task.Status,
		Workspace:     workspaceType,
		EstimatedTime: 120, // Default 2 minutes
	})
}

// ListTasks handles task list query
func (h *Handler) ListTasks(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Verify ownership
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	// Parse query parameters
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	tasks, total, err := h.podService.ListTasks(c.Request.Context(), userID, types.TaskStatus(status), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":   userID,
		"status":    status,
		"page":      page,
		"page_size": pageSize,
		"tasks":     tasks,
		"total":     total,
	})
}

// GetTask handles task detail query
func (h *Handler) GetTask(c *gin.Context) {
	userID := c.Param("user_id")
	taskID := c.Param("task_id")

	if userID == "" || taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and task_id are required"})
		return
	}

	// Verify ownership
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	task, err := h.podService.GetTask(c.Request.Context(), userID, taskID)
	if err != nil {
		switch err {
		case service.ErrTaskNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, task)
}

// CancelTask handles task cancellation
func (h *Handler) CancelTask(c *gin.Context) {
	userID := c.Param("user_id")
	taskID := c.Param("task_id")

	if userID == "" || taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and task_id are required"})
		return
	}

	// Verify ownership
	authUserID := c.GetString("user_id")
	if authUserID != "" && authUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.podService.CancelTask(c.Request.Context(), userID, taskID); err != nil {
		switch err {
		case service.ErrTaskNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "task cancelled successfully",
		"task_id": taskID,
	})
}

// Module represents the pod allocation module
type PodModule struct {
	handler *Handler
}

// NewPodModule creates a new module
func NewPodModule(podService *service.PodService) *PodModule {
	return &PodModule{
		handler: NewHandler(podService),
	}
}

// RegisterRoutes registers module routes
func (m *PodModule) RegisterRoutes(group *gin.RouterGroup) {
	m.handler.RegisterRoutes(group)
}
