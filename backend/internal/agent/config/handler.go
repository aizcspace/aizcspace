// Package config provides HTTP handlers for agent configuration
package config

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for agent configuration
type Handler struct {
	service *Service
}

// NewHandler creates a new handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers routes to the router
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	agents := router.Group("/agents")
	{
		agents.POST("", h.CreateAgent)
		agents.GET("", h.ListAgents)
		agents.GET("/:id", h.GetAgent)
		agents.PUT("/:id", h.UpdateAgent)
		agents.DELETE("/:id", h.DeleteAgent)

		// Memory binding
		agents.PUT("/:id/memory", h.UpdateMemoryBinding)

		// Workflow binding
		agents.PUT("/:id/workflow", h.UpdateWorkflowBinding)
		agents.POST("/:id/workflows", h.BindWorkflow)
		agents.GET("/:id/workflows", h.ListWorkflowBindings)
		agents.DELETE("/:id/workflows/:binding_id", h.UnbindWorkflow)

		// Skill binding
		agents.PUT("/:id/skills", h.UpdateSkills)

		// MCP servers
		agents.PUT("/:id/mcp-servers", h.UpdateMCPServers)

		// Status
		agents.PUT("/:id/status", h.UpdateStatus)
	}
}

// CreateAgentRequest represents create agent request
type CreateAgentRequest struct {
	Name         string       `json:"name" binding:"required"`
	Description  string       `json:"description"`
	Model        ModelConfig  `json:"model"`
	Memory       MemoryBinding `json:"memory"`
	Workflow     WorkflowBinding `json:"workflow"`
	Skills       []SkillBinding `json:"skills"`
	MCPServers   []string       `json:"mcp_servers"`
	SystemPrompt string         `json:"system_prompt"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// CreateAgent creates a new agent configuration
func (h *Handler) CreateAgent(c *gin.Context) {
	var req CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	config := NewAgentConfig(userID, req.Name)
	config.Description = req.Description
	if req.Model.Provider != "" {
		config.Model = req.Model
	}
	if req.Memory.Source != "" {
		config.Memory = req.Memory
	}
	if req.Workflow.Default != "" {
		config.Workflow = req.Workflow
	}
	if len(req.Skills) > 0 {
		config.Skills = req.Skills
	}
	if len(req.MCPServers) > 0 {
		config.MCPServers = req.MCPServers
	}
	config.SystemPrompt = req.SystemPrompt
	if req.Metadata != nil {
		config.Metadata = req.Metadata
	}

	created, err := h.service.Create(c.Request.Context(), config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// ListAgents lists all agents for the current user
func (h *Handler) ListAgents(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	configs, err := h.service.GetByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agents": configs,
		"total":  len(configs),
	})
}

// GetAgent gets an agent configuration by ID
func (h *Handler) GetAgent(c *gin.Context) {
	id := c.Param("id")

	config, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, config)
}

// UpdateAgent updates an agent configuration
func (h *Handler) UpdateAgent(c *gin.Context) {
	id := c.Param("id")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DeleteAgent deletes an agent configuration
func (h *Handler) DeleteAgent(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "agent deleted"})
}

// UpdateMemoryBinding updates memory binding for an agent
func (h *Handler) UpdateMemoryBinding(c *gin.Context) {
	id := c.Param("id")

	var binding MemoryBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateMemoryBinding(c.Request.Context(), id, binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// UpdateWorkflowBinding updates workflow binding for an agent
func (h *Handler) UpdateWorkflowBinding(c *gin.Context) {
	id := c.Param("id")

	var binding WorkflowBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateWorkflowBinding(c.Request.Context(), id, binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// BindWorkflowRequest represents bind workflow request
type BindWorkflowRequest struct {
	WorkflowID    string        `json:"workflow_id" binding:"required"`
	IsDefault     bool          `json:"is_default"`
	TriggerConfig TriggerConfig `json:"trigger_config"`
}

// BindWorkflow binds a workflow to an agent
func (h *Handler) BindWorkflow(c *gin.Context) {
	agentID := c.Param("id")

	var req BindWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	binding, err := h.service.BindWorkflow(c.Request.Context(), agentID, req.WorkflowID, req.IsDefault, req.TriggerConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, binding)
}

// ListWorkflowBindings lists all workflow bindings for an agent
func (h *Handler) ListWorkflowBindings(c *gin.Context) {
	agentID := c.Param("id")

	bindings, err := h.service.GetWorkflowBindings(c.Request.Context(), agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bindings": bindings,
		"total":    len(bindings),
	})
}

// UnbindWorkflow unbinds a workflow from an agent
func (h *Handler) UnbindWorkflow(c *gin.Context) {
	bindingID := c.Param("binding_id")

	if err := h.service.UnbindWorkflow(c.Request.Context(), bindingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow unbound"})
}

// UpdateSkills updates skill bindings for an agent
func (h *Handler) UpdateSkills(c *gin.Context) {
	id := c.Param("id")

	var skills []SkillBinding
	if err := c.ShouldBindJSON(&skills); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateSkills(c.Request.Context(), id, skills)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// UpdateMCPServers updates MCP server bindings for an agent
func (h *Handler) UpdateMCPServers(c *gin.Context) {
	id := c.Param("id")

	var servers []string
	if err := c.ShouldBindJSON(&servers); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateMCPServers(c.Request.Context(), id, servers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// UpdateStatusRequest represents update status request
type UpdateStatusRequest struct {
	Status AgentStatus `json:"status" binding:"required"`
}

// UpdateStatus updates agent status
func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}
