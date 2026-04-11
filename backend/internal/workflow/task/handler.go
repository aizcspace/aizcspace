// Package task provides HTTP handlers for task queue operations
package task

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// QueueHandler handles task queue operations over HTTP
type QueueHandler struct {
	manager TaskManager
}

// NewQueueHandler creates a new queue handler
func NewQueueHandler(manager TaskManager) *QueueHandler {
	return &QueueHandler{manager: manager}
}

// RegisterRoutes registers task queue routes
func (h *QueueHandler) RegisterRoutes(router *gin.RouterGroup) {
	// Task queue endpoints for ingestion-worker
	ingestion := router.Group("/workflows/ingestion")
	{
		ingestion.POST("/tasks", h.SubmitIngestionTask)
		ingestion.GET("/tasks/pending", h.GetPendingIngestionTasks)
		ingestion.POST("/tasks/:id/complete", h.CompleteIngestionTask)
		ingestion.POST("/tasks/:id/fail", h.FailIngestionTask)
	}

	// Generic task queue endpoints
	tasks := router.Group("/tasks")
	{
		tasks.POST("", h.SubmitTask)
		tasks.GET("/pending", h.GetPendingTasks)
		tasks.GET("/:id", h.GetTask)
		tasks.POST("/:id/complete", h.CompleteTask)
		tasks.POST("/:id/fail", h.FailTask)
	}
}

// SubmitTaskRequest represents a task submission request
type SubmitTaskRequest struct {
	Type     string                 `json:"type" binding:"required"`
	Payload  map[string]interface{} `json:"payload"`
	Priority string                 `json:"priority"`
}

// SubmitTask submits a new task
func (h *QueueHandler) SubmitTask(c *gin.Context) {
	var req SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	priority := 0
	if req.Priority == "high" {
		priority = 10
	} else if req.Priority == "low" {
		priority = -10
	}

	spec := TaskSpec{
		Type:     req.Type,
		Payload:  req.Payload,
		Priority: priority,
	}

	task, err := h.manager.Create(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetPendingTasks retrieves pending tasks
func (h *QueueHandler) GetPendingTasks(c *gin.Context) {
	taskType := c.Query("type")
	filters := TaskFilters{
		State: TaskStatePending,
	}
	if taskType != "" {
		filters.Type = taskType
	}

	tasks, err := h.manager.List(c.Request.Context(), filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTask gets a task by ID
func (h *QueueHandler) GetTask(c *gin.Context) {
	taskID := c.Param("id")

	task, err := h.manager.Get(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CompleteTask marks a task as completed
func (h *QueueHandler) CompleteTask(c *gin.Context) {
	taskID := c.Param("id")

	var result map[string]interface{}
	c.ShouldBindJSON(&result)

	if err := h.manager.Complete(c.Request.Context(), taskID, result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}

// FailTask marks a task as failed
func (h *QueueHandler) FailTask(c *gin.Context) {
	taskID := c.Param("id")

	var req struct {
		Error string `json:"error"`
	}
	c.ShouldBindJSON(&req)

	err := &TaskError{
		Message: req.Error,
	}

	if err2 := h.manager.Fail(c.Request.Context(), taskID, err); err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "failed"})
}

// IngestionTaskRequest represents a document ingestion task request
type IngestionTaskRequest struct {
	DocumentID      string `json:"document_id" binding:"required"`
	KnowledgeBaseID string `json:"knowledge_base_id" binding:"required"`
	StorageKey      string `json:"storage_key" binding:"required"`
	Filename        string `json:"filename" binding:"required"`
	ContentType     string `json:"content_type"`
	UserID          string `json:"user_id"`
	Priority        string `json:"priority"`
}

// SubmitIngestionTask submits a document ingestion task
func (h *QueueHandler) SubmitIngestionTask(c *gin.Context) {
	var req IngestionTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	priority := 0
	if req.Priority == "high" {
		priority = 10
	} else if req.Priority == "low" {
		priority = -10
	}

	spec := TaskSpec{
		Type: "document-ingestion",
		Payload: map[string]interface{}{
			"document_id":       req.DocumentID,
			"knowledge_base_id": req.KnowledgeBaseID,
			"storage_key":       req.StorageKey,
			"filename":          req.Filename,
			"content_type":      req.ContentType,
			"user_id":           req.UserID,
		},
		Priority: priority,
	}

	task, err := h.manager.Create(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetPendingIngestionTasks retrieves pending ingestion tasks
func (h *QueueHandler) GetPendingIngestionTasks(c *gin.Context) {
	// First get pending tasks
	pendingFilters := TaskFilters{
		State: TaskStatePending,
		Type:  "document-ingestion",
	}

	pendingTasks, err := h.manager.List(c.Request.Context(), pendingFilters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Then get scheduled tasks
	scheduledFilters := TaskFilters{
		State: TaskStateScheduled,
		Type:  "document-ingestion",
	}

	scheduledTasks, err := h.manager.List(c.Request.Context(), scheduledFilters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Combine results
	allTasks := append(pendingTasks, scheduledTasks...)

	c.JSON(http.StatusOK, allTasks)
}

// CompleteIngestionTask marks an ingestion task as completed
func (h *QueueHandler) CompleteIngestionTask(c *gin.Context) {
	taskID := c.Param("id")

	var result map[string]interface{}
	c.ShouldBindJSON(&result)

	if err := h.manager.Complete(c.Request.Context(), taskID, result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}

// FailIngestionTask marks an ingestion task as failed
func (h *QueueHandler) FailIngestionTask(c *gin.Context) {
	taskID := c.Param("id")

	var req struct {
		Error string `json:"error"`
	}
	c.ShouldBindJSON(&req)

	err := &TaskError{
		Message: req.Error,
	}

	if err2 := h.manager.Fail(c.Request.Context(), taskID, err); err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "failed"})
}
