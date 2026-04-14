// Package api provides HTTP API handlers for workflow management
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler handles workflow HTTP API requests
type Handler struct {
	engine    WorkflowEngine
	scheduler Scheduler
}

// WorkflowEngine interface for workflow operations
type WorkflowEngine interface {
	RegisterDefinition(ctx context.Context, def interface{}) error
	GetDefinition(ctx context.Context, id string) (interface{}, error)
	ListDefinitions(ctx context.Context) ([]interface{}, error)
	StartWorkflow(ctx context.Context, definitionID string, variables map[string]interface{}, triggeredBy string) (interface{}, error)
	GetInstance(ctx context.Context, id string) (interface{}, error)
	ListInstances(ctx context.Context, filter interface{}) ([]interface{}, error)
	CancelInstance(ctx context.Context, id string) error
	PauseInstance(ctx context.Context, id string) error
	ResumeInstance(ctx context.Context, id string) error
}

// Scheduler interface for task scheduling
type Scheduler interface {
	GetQueueStats() map[string]interface{}
}

// NewHandler creates a new workflow API handler
func NewHandler(engine WorkflowEngine, scheduler Scheduler) *Handler {
	return &Handler{
		engine:    engine,
		scheduler: scheduler,
	}
}

// RegisterRoutes registers workflow API routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	workflows := router.Group("/workflows")
	{
		// Workflow definitions
		workflows.POST("", h.CreateWorkflow)
		workflows.GET("", h.ListWorkflows)
		workflows.GET("/:id", h.GetWorkflow)
		workflows.PUT("/:id", h.UpdateWorkflow)
		workflows.DELETE("/:id", h.DeleteWorkflow)
		workflows.POST("/:id/validate", h.ValidateWorkflow)

		// Workflow execution
		workflows.POST("/:id/trigger", h.TriggerWorkflow)
		workflows.GET("/:id/runs", h.ListWorkflowRuns)
		workflows.GET("/:id/runs/:runId", h.GetWorkflowRun)
		workflows.POST("/:id/runs/:runId/cancel", h.CancelWorkflowRun)
		workflows.POST("/:id/runs/:runId/pause", h.PauseWorkflowRun)
		workflows.POST("/:id/runs/:runId/resume", h.ResumeWorkflowRun)

		// Workflow metrics
		workflows.GET("/:id/metrics", h.GetWorkflowMetrics)
		workflows.GET("/:id/stats", h.GetWorkflowStats)
	}

	// Runtime API
	runtime := router.Group("/runtime")
	{
		runtime.GET("/stats", h.GetRuntimeStats)
		runtime.GET("/workers", h.ListWorkers)
		runtime.GET("/workers/:id", h.GetWorker)
		runtime.GET("/queue", h.GetQueueStats)
	}
}

// CreateWorkflowRequest represents a create workflow request
type CreateWorkflowRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Definition  map[string]interface{} `json:"definition" binding:"required"`
}

// CreateWorkflow creates a new workflow definition
func (h *Handler) CreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build workflow definition from request
	def := map[string]interface{} {
		"name":        req.Name,
		"description": req.Description,
		"version":     "1.0.0",
		"tasks":       req.Definition["tasks"],
		"variables":   req.Definition["variables"],
	}

	// Register definition
	if err := h.engine.RegisterDefinition(c.Request.Context(), def); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Workflow created successfully",
		"data":    def,
	})
}

// ListWorkflows lists all workflow definitions
func (h *Handler) ListWorkflows(c *gin.Context) {
	workflows, err := h.engine.ListDefinitions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": workflows,
		"meta": gin.H{
			"total": len(workflows),
		},
	})
}

// GetWorkflow gets a workflow definition
func (h *Handler) GetWorkflow(c *gin.Context) {
	id := c.Param("id")

	workflow, err := h.engine.GetDefinition(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": workflow,
	})
}

// UpdateWorkflow updates a workflow definition
func (h *Handler) UpdateWorkflow(c *gin.Context) {
	id := c.Param("id")

	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get existing workflow
	_, err := h.engine.GetDefinition(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	// Update definition
	def := map[string]interface{} {
		"id":          id,
		"name":        req.Name,
		"description": req.Description,
		"tasks":       req.Definition["tasks"],
		"variables":   req.Definition["variables"],
	}

	if err := h.engine.RegisterDefinition(c.Request.Context(), def); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow updated successfully",
		"data":    def,
	})
}

// DeleteWorkflow deletes a workflow definition
func (h *Handler) DeleteWorkflow(c *gin.Context) {
	id := c.Param("id")

	// Get workflow to verify existence
	_, err := h.engine.GetDefinition(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	// TODO: Implement deletion

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow deleted successfully",
	})
}

// ValidateWorkflow validates a workflow definition
func (h *Handler) ValidateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build and validate definition
	def := map[string]interface{} {
		"name":        req.Name,
		"description": req.Description,
		"tasks":       req.Definition["tasks"],
	}

	// Try to register (will fail if invalid)
	if err := h.engine.RegisterDefinition(c.Request.Context(), def); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": "Workflow definition is valid",
	})
}

// TriggerWorkflowRequest represents a trigger workflow request
type TriggerWorkflowRequest struct {
	Inputs   map[string]interface{} `json:"inputs"`
	Metadata map[string]interface{} `json:"metadata"`
}

// TriggerWorkflow triggers a workflow execution
func (h *Handler) TriggerWorkflow(c *gin.Context) {
	id := c.Param("id")

	var req TriggerWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	// Start workflow
	instance, err := h.engine.StartWorkflow(c.Request.Context(), id, req.Inputs, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Workflow triggered successfully",
		"instance": instance,
	})
}

// ListWorkflowRuns lists workflow execution runs
func (h *Handler) ListWorkflowRuns(c *gin.Context) {
	id := c.Param("id")

	// Parse query parameters
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Build filter
	filter := map[string]interface{} {
		"definition_id": id,
		"status":        status,
		"limit":         pageSize,
		"offset":        (page - 1) * pageSize,
	}

	runs, err := h.engine.ListInstances(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": runs,
		"meta": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     len(runs),
		},
	})
}

// GetWorkflowRun gets a workflow execution run
func (h *Handler) GetWorkflowRun(c *gin.Context) {
	runID := c.Param("runId")

	run, err := h.engine.GetInstance(c.Request.Context(), runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow run not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": run,
	})
}

// CancelWorkflowRun cancels a workflow execution
func (h *Handler) CancelWorkflowRun(c *gin.Context) {
	runID := c.Param("runId")

	if err := h.engine.CancelInstance(c.Request.Context(), runID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow run cancelled successfully",
	})
}

// PauseWorkflowRun pauses a workflow execution
func (h *Handler) PauseWorkflowRun(c *gin.Context) {
	runID := c.Param("runId")

	if err := h.engine.PauseInstance(c.Request.Context(), runID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow run paused successfully",
	})
}

// ResumeWorkflowRun resumes a paused workflow execution
func (h *Handler) ResumeWorkflowRun(c *gin.Context) {
	runID := c.Param("runId")

	if err := h.engine.ResumeInstance(c.Request.Context(), runID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow run resumed successfully",
	})
}

// GetWorkflowMetrics gets workflow execution metrics
func (h *Handler) GetWorkflowMetrics(c *gin.Context) {
	id := c.Param("id")
	_ = id // TODO: Get metrics for specific workflow

	// Mock metrics
	metrics := map[string]interface{} {
		"total_runs":        150,
		"successful_runs":   145,
		"failed_runs":       5,
		"avg_duration_ms":   2340,
		"last_run_at":       time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
	}

	c.JSON(http.StatusOK, gin.H{
		"data": metrics,
	})
}

// GetWorkflowStats gets workflow statistics
func (h *Handler) GetWorkflowStats(c *gin.Context) {
	id := c.Param("id")
	_ = id // TODO: Get stats for specific workflow

	// Mock stats
	stats := map[string]interface{} {
		"runs_today":     24,
		"runs_this_week": 150,
		"runs_this_month": 620,
		"success_rate":   96.7,
		"avg_runtime":    "2.3s",
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}

// GetRuntimeStats gets runtime statistics
func (h *Handler) GetRuntimeStats(c *gin.Context) {
	stats := h.scheduler.GetQueueStats()

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}

// ListWorkers lists all registered workers
func (h *Handler) ListWorkers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": []interface{}{},
		"meta": gin.H{
			"total": 0,
		},
	})
}

// GetWorker gets a worker by ID
func (h *Handler) GetWorker(c *gin.Context) {
	id := c.Param("id")
	_ = id // TODO: Implement GetWorker

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{} {
			"id":         id,
			"name":       "worker-1",
			"status":     "active",
			"capabilities": []string{"function", "script"},
		},
	})
}

// GetQueueStats gets task queue statistics
func (h *Handler) GetQueueStats(c *gin.Context) {
	stats := h.scheduler.GetQueueStats()

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}

// Response helpers

// JSONResponse represents a JSON API response
type JSONResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// WriteJSON writes a JSON response
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
