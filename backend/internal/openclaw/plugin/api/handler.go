// Package api provides HTTP API handlers for OpenClaw plugin
package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/openclaw/plugin"

	"github.com/gin-gonic/gin"
)

// Handler handles OpenClaw plugin API requests
type Handler struct {
	service plugin.PluginService
}

// NewHandler creates a new plugin handler
func NewHandler(service plugin.PluginService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers plugin routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Plugin management
	plugins := router.Group("/plugins")
	{
		plugins.POST("/register", h.RegisterPlugin)
		plugins.POST("/:id/connect", h.ConnectPlugin)
		plugins.POST("/:id/disconnect", h.DisconnectPlugin)
		plugins.POST("/:id/heartbeat", h.Heartbeat)
		plugins.DELETE("/:id", h.UnregisterPlugin)
		plugins.GET("/:id", h.GetPlugin)
		plugins.GET("", h.ListPlugins)
	}

	// Task management
	tasks := router.Group("/tasks")
	{
		tasks.POST("", h.SubmitTask)
		tasks.GET("/:id", h.GetTask)
		tasks.POST("/:id/cancel", h.CancelTask)
		tasks.POST("/:id/result", h.SubmitTaskResult)
		tasks.GET("", h.ListTasks)
	}

	// Discovery
	router.GET("/discovery/plugins", h.DiscoverPlugins)

	// Memory management (unified workbench memory)
	memory := router.Group("/memory")
	{
		memory.POST("", h.StoreMemory)
		memory.GET("", h.ListMemory)
		memory.GET("/:key", h.GetMemory)
		memory.DELETE("/:key", h.DeleteMemory)
		memory.POST("/sync", h.SyncToOpenClaw)
	}

	// Session management
	session := router.Group("/session")
	{
		session.POST("/start", h.StartSession)
		session.POST("/end", h.EndSession)
		session.GET("/:id/context", h.GetSessionContext)
	}
}

// RegisterRequest represents plugin registration request
type RegisterRequest struct {
	Name         string                     `json:"name" binding:"required"`
	Role         plugin.PluginRole          `json:"role"`
	Version      string                     `json:"version"`
	Endpoint     string                     `json:"endpoint" binding:"required,url"`
	Capabilities plugin.PluginCapabilities  `json:"capabilities"`
	Resources    plugin.PluginResources     `json:"resources"`
	Config       plugin.PluginConfig        `json:"config"`
}

// RegisterPlugin registers a new OpenClaw plugin
func (h *Handler) RegisterPlugin(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "unauthorized",
		})
		return
	}

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	// Set defaults
	if req.Role == "" {
		req.Role = plugin.RoleWorker
	}

	svcReq := &plugin.RegisterRequest{
		Name:         req.Name,
		UserID:       userID,
		Role:         req.Role,
		Version:      req.Version,
		Endpoint:     req.Endpoint,
		Capabilities: req.Capabilities,
		Resources:    req.Resources,
		Config:       req.Config,
	}

	p, err := h.service.Register(c.Request.Context(), svcReq)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"data": p,
	})
}

// ConnectPlugin connects a plugin
func (h *Handler) ConnectPlugin(c *gin.Context) {
	pluginID := c.Param("id")
	if pluginID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "plugin ID is required",
		})
		return
	}

	if err := h.service.Connect(c.Request.Context(), pluginID); err != nil {
		if err == plugin.ErrPluginNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "plugin not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "plugin connected successfully",
	})
}

// DisconnectPlugin disconnects a plugin
func (h *Handler) DisconnectPlugin(c *gin.Context) {
	pluginID := c.Param("id")
	if pluginID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "plugin ID is required",
		})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req) // Optional

	if err := h.service.Disconnect(c.Request.Context(), pluginID, req.Reason); err != nil {
		if err == plugin.ErrPluginNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "plugin not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "plugin disconnected successfully",
	})
}

// UnregisterPlugin unregisters a plugin
func (h *Handler) UnregisterPlugin(c *gin.Context) {
	pluginID := c.Param("id")
	if pluginID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "plugin ID is required",
		})
		return
	}

	if err := h.service.Unregister(c.Request.Context(), pluginID); err != nil {
		if err == plugin.ErrPluginNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "plugin not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "plugin unregistered successfully",
	})
}

// GetPlugin gets a plugin by ID
func (h *Handler) GetPlugin(c *gin.Context) {
	pluginID := c.Param("id")
	if pluginID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "plugin ID is required",
		})
		return
	}

	p, err := h.service.GetPlugin(c.Request.Context(), pluginID)
	if err != nil {
		if err == plugin.ErrPluginNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "plugin not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": p,
	})
}

// ListPlugins lists plugins
func (h *Handler) ListPlugins(c *gin.Context) {
	userID := getUserID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := plugin.PluginStatus(c.Query("status"))
	role := plugin.PluginRole(c.Query("role"))

	filter := &plugin.PluginFilter{
		UserID:   userID,
		Status:   status,
		Role:     role,
		Page:     page,
		PageSize: pageSize,
	}

	plugins, err := h.service.ListPlugins(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": plugins,
		"meta": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      len(plugins),
			"total_pages": (len(plugins) + pageSize - 1) / pageSize,
		},
	})
}

// HeartbeatRequest represents heartbeat request
type HeartbeatRequest struct {
	Status        plugin.PluginStatus       `json:"status"`
	ActiveTasks   int                       `json:"active_tasks"`
	QueuedTasks   int                       `json:"queued_tasks"`
	ResourceUsage plugin.ResourceUsage      `json:"resource_usage"`
	Stats         plugin.PluginStats        `json:"stats"`
}

// Heartbeat handles plugin heartbeat
func (h *Handler) Heartbeat(c *gin.Context) {
	pluginID := c.Param("id")
	if pluginID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "plugin ID is required",
		})
		return
	}

	var req HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	status := &plugin.PluginStatusReport{
		Status:        req.Status,
		ActiveTasks:   req.ActiveTasks,
		QueuedTasks:   req.QueuedTasks,
		ResourceUsage: req.ResourceUsage,
		Stats:         req.Stats,
	}

	if err := h.service.Heartbeat(c.Request.Context(), pluginID, status); err != nil {
		if err == plugin.ErrPluginNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "plugin not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	// Return any tasks assigned to this plugin
	// This would typically be fetched from a message queue
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"timestamp": time.Now().Unix(),
		},
	})
}

// SubmitTaskRequest represents task submission request
type SubmitTaskRequest struct {
	Type         plugin.TaskType           `json:"type" binding:"required"`
	Priority     int                       `json:"priority"`
	Payload      map[string]interface{}    `json:"payload" binding:"required"`
	Timeout      int                       `json:"timeout_seconds"`
	Requirements *plugin.TaskRequirements  `json:"requirements,omitempty"`
}

// SubmitTask submits a new task
func (h *Handler) SubmitTask(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "unauthorized",
		})
		return
	}

	var req SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	svcReq := &plugin.SubmitTaskRequest{
		UserID:       userID,
		Type:         req.Type,
		Priority:     req.Priority,
		Payload:      req.Payload,
		Timeout:      req.Timeout,
		Requirements: req.Requirements,
	}

	task, err := h.service.SubmitTask(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"data": task,
	})
}

// GetTask gets a task by ID
func (h *Handler) GetTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "task ID is required",
		})
		return
	}

	task, err := h.service.GetTask(c.Request.Context(), taskID)
	if err != nil {
		if err == plugin.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "task not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": task,
	})
}

// CancelTask cancels a task
func (h *Handler) CancelTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "task ID is required",
		})
		return
	}

	if err := h.service.CancelTask(c.Request.Context(), taskID); err != nil {
		if err == plugin.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "task not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "task cancelled successfully",
	})
}

// SubmitTaskResultRequest represents task result submission
type SubmitTaskResultRequest struct {
	Success      bool                   `json:"success"`
	Data         map[string]interface{} `json:"data,omitempty"`
	Output       string                 `json:"output,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Metrics      plugin.TaskMetrics     `json:"metrics"`
}

// SubmitTaskResult submits task execution result
func (h *Handler) SubmitTaskResult(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "task ID is required",
		})
		return
	}

	var req SubmitTaskResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	result := &plugin.TaskResultSubmission{
		Success:      req.Success,
		Data:         req.Data,
		Output:       req.Output,
		ErrorMessage: req.ErrorMessage,
		Metrics:      req.Metrics,
	}
	if err := h.service.SubmitTaskResult(c.Request.Context(), taskID, result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "result submitted successfully",
	})
}

// ListTasks lists tasks
func (h *Handler) ListTasks(c *gin.Context) {
	userID := getUserID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := plugin.TaskStatus(c.Query("status"))
	taskType := plugin.TaskType(c.Query("type"))

	filter := &plugin.TaskFilter{
		UserID:   userID,
		Status:   status,
		Type:     taskType,
		Page:     page,
		PageSize: pageSize,
	}

	tasks, err := h.service.ListTasks(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": tasks,
		"meta": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      len(tasks),
			"total_pages": (len(tasks) + pageSize - 1) / pageSize,
		},
	})
}

// DiscoverPlugins discovers available plugins
func (h *Handler) DiscoverPlugins(c *gin.Context) {
	// Get available workers for task distribution
	taskType := plugin.TaskType(c.Query("task_type"))

	filter := &plugin.PluginFilter{
		Status:   plugin.StatusConnected,
		Role:     plugin.RoleWorker,
		Page:     1,
		PageSize: 100,
	}

	plugins, err := h.service.ListPlugins(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	// Filter by capabilities if task type specified
	var available []*plugin.OpenClawPlugin
	for _, p := range plugins {
		if p.Status == plugin.StatusConnected {
			available = append(available, p)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"plugins":       available,
			"total_workers": len(available),
			"task_type":     taskType,
		},
	})
}

// Helper functions

func getUserID(c *gin.Context) string {
	// Try header first
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	// Try context
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

// MemoryRequest represents a request to store memory
type MemoryRequest struct {
	Source   string `json:"source" binding:"required"`   // "aizc", "financial", etc.
	SourceID string `json:"source_id"`                  // Workbench instance ID
	Type     string `json:"type" binding:"required"`     // session, context, preference, skill
	Key      string `json:"key" binding:"required"`      // Memory key
	Value    string `json:"value" binding:"required"`    // Memory value
	TTL      int    `json:"ttl"`                       // Time to live in seconds
}

// StoreMemory stores a memory entry
func (h *Handler) StoreMemory(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}

	var req MemoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Store via plugin service (delegates to memory service)
	if err := h.service.StoreMemory(c.Request.Context(), userID, req.Source, req.SourceID, req.Type, req.Key, req.Value); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "memory stored",
	})
}

// ListMemory lists all memories for user
func (h *Handler) ListMemory(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}

	memories, err := h.service.ListMemory(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": memories,
	})
}

// GetMemory retrieves a specific memory
func (h *Handler) GetMemory(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}
	key := c.Param("key")

	memory, err := h.service.GetMemory(c.Request.Context(), userID, key)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "memory not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": memory,
	})
}

// DeleteMemory deletes a memory entry
func (h *Handler) DeleteMemory(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}
	key := c.Param("key")

	if err := h.service.DeleteMemory(c.Request.Context(), userID, key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "memory deleted",
	})
}

// SyncToOpenClaw syncs all memories to OpenClaw format
func (h *Handler) SyncToOpenClaw(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}

	syncData, err := h.service.SyncMemoryToOpenClaw(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": syncData,
	})
}

// SessionRequest represents a session management request
type SessionRequest struct {
	Source   string `json:"source"`
	SourceID string `json:"source_id"`
}

// StartSession starts a new session
func (h *Handler) StartSession(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}

	var req SessionRequest
	c.ShouldBindJSON(&req)

	sessionID, err := h.service.StartSession(c.Request.Context(), userID, req.Source, req.SourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      0,
		"session_id": sessionID,
	})
}

// EndSession ends a session
func (h *Handler) EndSession(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		userID = "default"
	}
	sessionID := c.Param("id")

	if err := h.service.EndSession(c.Request.Context(), sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "session ended",
	})
}

// GetSessionContext retrieves session context for OpenClaw
func (h *Handler) GetSessionContext(c *gin.Context) {
	sessionID := c.Param("id")

	ctx, err := h.service.GetSessionContext(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": ctx,
	})
}
