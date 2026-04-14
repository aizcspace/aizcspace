// Package api provides HTTP handlers for hub
package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/hub/service"
	"gaas-platform/backend/internal/hub/types"

	"github.com/gin-gonic/gin"
)

// Handler provides hub API handlers
type Handler struct {
	SkillService    *service.SkillService
	MemoryService   *service.MemoryService
	MCPService      *service.MCPService
	WorkflowService *service.WorkflowService
}

// NewHandler creates a new handler
func NewHandler(skillSvc *service.SkillService, memorySvc *service.MemoryService, mcpSvc *service.MCPService, workflowSvc *service.WorkflowService) *Handler {
	return &Handler{
		SkillService:    skillSvc,
		MemoryService:   memorySvc,
		MCPService:      mcpSvc,
		WorkflowService: workflowSvc,
	}
}

// RegisterRoutes registers hub routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	hub := router.Group("/hub")
	{
		// Skills
		skills := hub.Group("/skills")
		{
			skills.GET("", h.ListSkills)
			skills.POST("", h.CreateSkill)
			skills.GET("/public", h.ListPublicSkills)
			skills.GET("/by-category/:category", h.ListSkillsByCategory)
			skills.GET("/:id", h.GetSkill)
			skills.PUT("/:id", h.UpdateSkill)
			skills.DELETE("/:id", h.DeleteSkill)
			skills.POST("/:id/publish", h.PublishSkill)
		}

		// Memories
		memories := hub.Group("/memories")
		{
			memories.GET("", h.ListMemories)
			memories.POST("", h.StoreMemory)
			memories.GET("/by-source/:source", h.ListMemoriesBySource)
			memories.GET("/by-workbench/:workbench_id", h.ListMemoriesByWorkbench)
			memories.GET("/:id", h.GetMemory)
			memories.DELETE("/:id", h.DeleteMemory)
			memories.POST("/sync", h.SyncMemory)
		}

		// MCPs
		mcps := hub.Group("/mcps")
		{
			mcps.GET("", h.ListMCPs)
			mcps.POST("", h.RegisterMCP)
			mcps.GET("/active", h.ListActiveMCPs)
			mcps.GET("/stats", h.GetMCPStats)
			mcps.GET("/:id", h.GetMCP)
			mcps.PUT("/:id", h.UpdateMCP)
			mcps.DELETE("/:id", h.DeleteMCP)
			mcps.POST("/:id/test", h.TestMCPConnection)
			mcps.POST("/:id/activate", h.ActivateMCP)
			mcps.POST("/:id/deactivate", h.DeactivateMCP)
			mcps.GET("/:id/health", h.GetMCPHealthHistory)
			mcps.PUT("/:id/capabilities", h.UpdateMCPCapabilities)
		}

		// Workflows
		workflows := hub.Group("/workflows")
		{
			workflows.GET("", h.ListWorkflows)
			workflows.POST("", h.CreateWorkflow)
			workflows.GET("/public", h.ListPublicWorkflows)
			workflows.GET("/stats", h.GetWorkflowStats)
			workflows.GET("/:id", h.GetWorkflow)
			workflows.PUT("/:id", h.UpdateWorkflow)
			workflows.DELETE("/:id", h.DeleteWorkflow)
			workflows.POST("/:id/publish", h.PublishWorkflow)
			workflows.POST("/:id/unpublish", h.UnpublishWorkflow)
			workflows.POST("/:id/clone", h.CloneWorkflow)
			workflows.POST("/:id/execute", h.ExecuteWorkflow)

			// Versions
			workflows.GET("/:id/versions", h.ListWorkflowVersions)
			workflows.POST("/:id/versions", h.CreateWorkflowVersion)
			workflows.GET("/:id/versions/:version", h.GetWorkflowVersion)
			workflows.POST("/:id/rollback/:version", h.RollbackWorkflow)

			// Executions
			workflows.GET("/:id/executions", h.ListWorkflowExecutions)
			workflows.GET("/executions/:execution_id", h.GetWorkflowExecution)
		}
	}
}

// ========== Skills ==========

func (h *Handler) ListSkills(c *gin.Context) {
	userID := getUserID(c)
	skills, err := h.SkillService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": skills})
}

func (h *Handler) CreateSkill(c *gin.Context) {
	userID := getUserID(c)
	var req struct {
		Name        string                 `json:"name" binding:"required"`
		Category    string                 `json:"category"`
		Type        string                 `json:"type"`
		Config      map[string]interface{} `json:"config"`
		WorkbenchID string                 `json:"workbench_id"`
		IsPublic    bool                   `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	skill := &types.Skill{
		UserID:      userID,
		Name:        req.Name,
		Category:    req.Category,
		Type:        req.Type,
		WorkbenchID: req.WorkbenchID,
		Config:      req.Config,
		IsPublic:    req.IsPublic,
	}
	if err := h.SkillService.Create(c.Request.Context(), skill); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, skill)
}

func (h *Handler) GetSkill(c *gin.Context) {
	id := c.Param("id")
	skill, err := h.SkillService.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "skill not found"})
		return
	}
	c.JSON(http.StatusOK, skill)
}

func (h *Handler) UpdateSkill(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req struct {
		Name     string                 `json:"name"`
		Category string                 `json:"category"`
		Config   map[string]interface{} `json:"config"`
		IsPublic *bool                  `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	skill, err := h.SkillService.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "skill not found"})
		return
	}

	// Check ownership
	if skill.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}

	if req.Name != "" {
		skill.Name = req.Name
	}
	if req.Category != "" {
		skill.Category = req.Category
	}
	if req.Config != nil {
		skill.Config = req.Config
	}
	if req.IsPublic != nil {
		skill.IsPublic = *req.IsPublic
	}

	if err := h.SkillService.Update(c.Request.Context(), skill); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, skill)
}

func (h *Handler) DeleteSkill(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	skill, err := h.SkillService.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "skill not found"})
		return
	}

	// Check ownership
	if skill.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}

	if err := h.SkillService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) ListPublicSkills(c *gin.Context) {
	skills, err := h.SkillService.ListPublic(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": skills})
}

func (h *Handler) ListSkillsByCategory(c *gin.Context) {
	category := c.Param("category")
	userID := getUserID(c)

	// Get all skills and filter by category
	skills, err := h.SkillService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var filtered []*types.Skill
	for _, skill := range skills {
		if skill.Category == category {
			filtered = append(filtered, skill)
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": filtered})
}

func (h *Handler) PublishSkill(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	skill, err := h.SkillService.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "skill not found"})
		return
	}

	// Check ownership
	if skill.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}

	skill.IsPublic = true
	if err := h.SkillService.Update(c.Request.Context(), skill); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, skill)
}

// ========== Memories ==========

func (h *Handler) ListMemories(c *gin.Context) {
	userID := getUserID(c)
	memories, err := h.MemoryService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": memories})
}

func (h *Handler) StoreMemory(c *gin.Context) {
	userID := getUserID(c)
	var req struct {
		WorkbenchID string                 `json:"workbench_id"`
		Source      string                 `json:"source"`
		Type        string                 `json:"type"`
		Key         string                 `json:"key" binding:"required"`
		Value       string                 `json:"value" binding:"required"`
		Metadata    map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	mem := &types.Memory{
		UserID:      userID,
		WorkbenchID: req.WorkbenchID,
		Source:      req.Source,
		Type:        req.Type,
		Key:         req.Key,
		Value:       req.Value,
		Metadata:    req.Metadata,
	}
	if err := h.MemoryService.Store(c.Request.Context(), mem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, mem)
}

func (h *Handler) GetMemory(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	// Get memory by ID from list
	memories, err := h.MemoryService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, mem := range memories {
		if mem.ID == id {
			c.JSON(http.StatusOK, mem)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "memory not found"})
}

func (h *Handler) DeleteMemory(c *gin.Context) {
	id := c.Param("id")
	if err := h.MemoryService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) ListMemoriesByWorkbench(c *gin.Context) {
	userID := getUserID(c)
	workbenchID := c.Param("workbench_id")
	memories, err := h.MemoryService.ListByWorkbench(c.Request.Context(), userID, workbenchID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": memories})
}

func (h *Handler) ListMemoriesBySource(c *gin.Context) {
	userID := getUserID(c)
	source := c.Param("source")

	// Get all memories and filter by source
	memories, err := h.MemoryService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var filtered []*types.Memory
	for _, mem := range memories {
		if mem.Source == source {
			filtered = append(filtered, mem)
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": filtered})
}

func (h *Handler) SyncMemory(c *gin.Context) {
	userID := getUserID(c)
	var req struct {
		WorkbenchID string   `json:"workbench_id" binding:"required"`
		MemoryIDs   []string `json:"memory_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var syncedCount int
	var failedIDs []string

	for _, memID := range req.MemoryIDs {
		mem, err := h.MemoryService.GetByID(c.Request.Context(), userID, memID)
		if err != nil {
			failedIDs = append(failedIDs, memID)
			continue
		}

		// Update workbench_id to sync to target workbench
		mem.WorkbenchID = req.WorkbenchID
		mem.UpdatedAt = time.Now()

		if err := h.MemoryService.Store(c.Request.Context(), mem); err != nil {
			failedIDs = append(failedIDs, memID)
			continue
		}
		syncedCount++
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "sync completed",
		"workbench_id": req.WorkbenchID,
		"synced_count": syncedCount,
		"failed_count": len(failedIDs),
		"failed_ids":   failedIDs,
	})
}

// ========== MCPs ==========

func (h *Handler) ListMCPs(c *gin.Context) {
	userID := getUserID(c)
	workbenchID := c.Query("workbench_id")

	mcps, err := h.MCPService.List(c.Request.Context(), userID, workbenchID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": mcps})
}

func (h *Handler) RegisterMCP(c *gin.Context) {
	userID := getUserID(c)
	var req types.MCPRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mcp, err := h.MCPService.Register(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, mcp)
}

func (h *Handler) GetMCP(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	mcp, err := h.MCPService.Get(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mcp)
}

func (h *Handler) UpdateMCP(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req types.MCPUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mcp, err := h.MCPService.Update(c.Request.Context(), id, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mcp)
}

func (h *Handler) DeleteMCP(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.MCPService.Delete(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) TestMCPConnection(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	result, err := h.MCPService.TestConnection(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ActivateMCP(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.MCPService.Activate(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "activated"})
}

func (h *Handler) DeactivateMCP(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.MCPService.Deactivate(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deactivated"})
}

func (h *Handler) ListActiveMCPs(c *gin.Context) {
	mcps, err := h.MCPService.ListActive(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": mcps})
}

func (h *Handler) GetMCPHealthHistory(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	history, err := h.MCPService.GetHealthHistory(c.Request.Context(), id, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": history})
}

func (h *Handler) UpdateMCPCapabilities(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req struct {
		Capabilities []string `json:"capabilities" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.MCPService.UpdateCapabilities(c.Request.Context(), id, req.Capabilities, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "capabilities updated"})
}

func (h *Handler) GetMCPStats(c *gin.Context) {
	userID := getUserID(c)
	stats, err := h.MCPService.GetStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

// ========== Workflows ==========

func (h *Handler) ListWorkflows(c *gin.Context) {
	userID := getUserID(c)
	category := c.Query("category")
	status := c.Query("status")

	workflows, err := h.WorkflowService.List(c.Request.Context(), userID, category, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": workflows})
}

func (h *Handler) CreateWorkflow(c *gin.Context) {
	userID := getUserID(c)
	var req types.WorkflowCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.WorkflowService.Create(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, workflow)
}

func (h *Handler) GetWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	workflow, err := h.WorkflowService.Get(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) UpdateWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req types.WorkflowUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.WorkflowService.Update(c.Request.Context(), id, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) DeleteWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.WorkflowService.Delete(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) ListPublicWorkflows(c *gin.Context) {
	category := c.Query("category")

	workflows, err := h.WorkflowService.ListPublic(c.Request.Context(), category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": workflows})
}

func (h *Handler) PublishWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	workflow, err := h.WorkflowService.Publish(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) UnpublishWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	workflow, err := h.WorkflowService.Unpublish(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) CloneWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req types.WorkflowCloneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.WorkflowService.Clone(c.Request.Context(), id, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, workflow)
}

func (h *Handler) ListWorkflowVersions(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	versions, err := h.WorkflowService.ListVersions(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": versions})
}

func (h *Handler) CreateWorkflowVersion(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req types.WorkflowVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	version, err := h.WorkflowService.CreateVersion(c.Request.Context(), id, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, version)
}

func (h *Handler) GetWorkflowVersion(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	version, _ := strconv.Atoi(c.Param("version"))

	v, err := h.WorkflowService.GetVersion(c.Request.Context(), id, version, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) RollbackWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	version, _ := strconv.Atoi(c.Param("version"))

	workflow, err := h.WorkflowService.Rollback(c.Request.Context(), id, version, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) ExecuteWorkflow(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req types.WorkflowExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	execution, err := h.WorkflowService.Execute(c.Request.Context(), id, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, execution)
}

func (h *Handler) ListWorkflowExecutions(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	executions, err := h.WorkflowService.ListExecutions(c.Request.Context(), id, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": executions})
}

func (h *Handler) GetWorkflowExecution(c *gin.Context) {
	userID := getUserID(c)
	executionID := c.Param("execution_id")

	execution, err := h.WorkflowService.GetExecution(c.Request.Context(), executionID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, execution)
}

func (h *Handler) GetWorkflowStats(c *gin.Context) {
	userID := getUserID(c)
	stats, err := h.WorkflowService.GetStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if val, exists := c.Get("userID"); exists {
		if uid, ok := val.(string); ok {
			return uid
		}
	}
	return "default"
}
