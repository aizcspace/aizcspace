// Package api provides HTTP handlers for workspace module
package api

import (
	"net/http"
	"time"

	"gaas-platform/backend/internal/workspace/manager"
	"gaas-platform/backend/internal/workspace/mcp"
	"gaas-platform/backend/internal/workspace/rag"
	"gaas-platform/backend/internal/workspace/router"
	"gaas-platform/backend/internal/workspace/skill"
	"gaas-platform/backend/internal/workspace/types"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for workspace module
type Handler struct {
	workspaceService *manager.Service
	cliRouter        *router.CLIRouter
	ragManager       *rag.Manager
	mcpManager       *mcp.Manager
	skillManager     *skill.Manager
}

// NewHandler creates a new workspace handler
func NewHandler(
	workspaceService *manager.Service,
	cliRouter *router.CLIRouter,
	ragManager *rag.Manager,
	mcpManager *mcp.Manager,
	skillManager *skill.Manager,
) *Handler {
	return &Handler{
		workspaceService: workspaceService,
		cliRouter:        cliRouter,
		ragManager:       ragManager,
		mcpManager:       mcpManager,
		skillManager:     skillManager,
	}
}

// RegisterRoutes registers workspace routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	workspace := router.Group("/workspaces")
	{
		// Workspace management
		workspace.POST("", h.CreateWorkspace)
		workspace.GET("", h.ListWorkspaces)
		workspace.GET("/:id", h.GetWorkspace)
		workspace.PUT("/:id", h.UpdateWorkspace)
		workspace.DELETE("/:id", h.DeleteWorkspace)

		// Members
		workspace.GET("/:id/members", h.GetMembers)
		workspace.POST("/:id/members", h.AddMember)
		workspace.DELETE("/:id/members/:user_id", h.RemoveMember)
		workspace.PUT("/:id/members/:user_id/role", h.UpdateMemberRole)

		// CLI routing
		workspace.POST("/:id/cli/route", h.RouteCLI)
		workspace.GET("/:id/cli/providers", h.ListProviders)

		// RAG
		workspace.POST("/:id/rag/config", h.CreateRAGConfig)
		workspace.GET("/:id/rag/config", h.GetRAGConfig)
		workspace.PUT("/:id/rag/config", h.UpdateRAGConfig)
		workspace.DELETE("/:id/rag/config", h.DeleteRAGConfig)
		workspace.POST("/:id/rag/search", h.SearchRAG)

		// RAG Collections
		workspace.POST("/:id/rag/collections", h.CreateCollection)
		workspace.GET("/:id/rag/collections", h.GetCollections)

		// MCP
		workspace.POST("/:id/mcp/servers", h.CreateMCPServer)
		workspace.GET("/:id/mcp/servers", h.GetMCPServers)
		workspace.GET("/:id/mcp/servers/:server_id", h.GetMCPServer)
		workspace.PUT("/:id/mcp/servers/:server_id", h.UpdateMCPServer)
		workspace.DELETE("/:id/mcp/servers/:server_id", h.DeleteMCPServer)
		workspace.POST("/:id/mcp/servers/:server_id/test", h.TestMCPServer)

		// Skills
		workspace.POST("/:id/skills", h.CreateSkill)
		workspace.GET("/:id/skills", h.GetSkills)
		workspace.GET("/:id/skills/:skill_id", h.GetSkill)
		workspace.PUT("/:id/skills/:skill_id", h.UpdateSkill)
		workspace.DELETE("/:id/skills/:skill_id", h.DeleteSkill)
		workspace.POST("/:id/skills/:skill_id/execute", h.ExecuteSkill)
		workspace.POST("/:id/skills/install-builtin", h.InstallBuiltinSkill)
	}
}

// Response represents a standard API response
type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// CreateWorkspace handles workspace creation
func (h *Handler) CreateWorkspace(c *gin.Context) {
	var req manager.CreateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	// Get owner ID from context (set by auth middleware)
	req.OwnerID = c.GetString("user_id")
	if req.OwnerID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	workspace, err := h.workspaceService.CreateWorkspace(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: workspace})
}

// ListWorkspaces handles workspace listing
func (h *Handler) ListWorkspaces(c *gin.Context) {
	ownerID := c.GetString("user_id")
	if ownerID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	// Parse pagination
	offset := 0
	limit := 20

	workspaces, total, err := h.workspaceService.ListWorkspaces(c.Request.Context(), ownerID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": workspaces,
			"total": total,
		},
	})
}

// GetWorkspace handles workspace retrieval
func (h *Handler) GetWorkspace(c *gin.Context) {
	id := c.Param("id")

	workspace, err := h.workspaceService.GetWorkspace(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: workspace})
}

// UpdateWorkspace handles workspace updates
func (h *Handler) UpdateWorkspace(c *gin.Context) {
	id := c.Param("id")

	var req manager.UpdateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	workspace, err := h.workspaceService.UpdateWorkspace(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: workspace})
}

// DeleteWorkspace handles workspace deletion
func (h *Handler) DeleteWorkspace(c *gin.Context) {
	id := c.Param("id")

	if err := h.workspaceService.DeleteWorkspace(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "workspace deleted"})
}

// GetMembers handles member listing
func (h *Handler) GetMembers(c *gin.Context) {
	workspaceID := c.Param("id")

	members, err := h.workspaceService.GetMembers(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: members})
}

// AddMember handles member addition
func (h *Handler) AddMember(c *gin.Context) {
	workspaceID := c.Param("id")

	var req manager.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	member, err := h.workspaceService.AddMember(c.Request.Context(), workspaceID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: member})
}

// RemoveMember handles member removal
func (h *Handler) RemoveMember(c *gin.Context) {
	workspaceID := c.Param("id")
	userID := c.Param("user_id")

	if err := h.workspaceService.RemoveMember(c.Request.Context(), workspaceID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "member removed"})
}

// UpdateMemberRole handles role updates
func (h *Handler) UpdateMemberRole(c *gin.Context) {
	workspaceID := c.Param("id")
	userID := c.Param("user_id")

	var req struct {
		Role types.WorkspaceRole `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	if err := h.workspaceService.UpdateMemberRole(c.Request.Context(), workspaceID, userID, req.Role); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "role updated"})
}

// RouteCLI handles CLI routing
func (h *Handler) RouteCLI(c *gin.Context) {
	workspaceID := c.Param("id")

	var req router.CLIRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.WorkspaceID = workspaceID

	config, err := h.cliRouter.RouteRequest(c.Request.Context(), req.WorkspaceID, req.Provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	response := &router.CLIRouteResponse{
		Config:    config,
		Endpoint:  config.Endpoint,
		Headers:   make(map[string]string),
		Timeout:   30,
		Timestamp: time.Now(),
	}

	c.JSON(http.StatusOK, Response{Data: response})
}

// ListProviders handles provider listing
func (h *Handler) ListProviders(c *gin.Context) {
	workspaceID := c.Param("id")

	providers, err := h.cliRouter.GetAllProviders(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: providers})
}

// CreateRAGConfig handles RAG config creation
func (h *Handler) CreateRAGConfig(c *gin.Context) {
	var req rag.CreateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.WorkspaceID = c.Param("id")

	config, err := h.ragManager.CreateConfig(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: config})
}

// GetRAGConfig handles RAG config retrieval
func (h *Handler) GetRAGConfig(c *gin.Context) {
	workspaceID := c.Param("id")

	config, err := h.ragManager.GetConfig(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: config})
}

// UpdateRAGConfig handles RAG config updates
func (h *Handler) UpdateRAGConfig(c *gin.Context) {
	id := c.Param("id")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	config, err := h.ragManager.UpdateConfig(c.Request.Context(), id, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: config})
}

// DeleteRAGConfig handles RAG config deletion
func (h *Handler) DeleteRAGConfig(c *gin.Context) {
	id := c.Param("id")

	if err := h.ragManager.DeleteConfig(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "RAG config deleted"})
}

// SearchRAG handles RAG search
func (h *Handler) SearchRAG(c *gin.Context) {
	var req rag.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.WorkspaceID = c.Param("id")

	results, err := h.ragManager.Search(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: results})
}

// CreateCollection handles collection creation
func (h *Handler) CreateCollection(c *gin.Context) {
	var req rag.CreateCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	collection, err := h.ragManager.CreateCollection(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: collection})
}

// GetCollections handles collection listing
func (h *Handler) GetCollections(c *gin.Context) {
	// Implementation would get RAG config ID from workspace
	c.JSON(http.StatusOK, Response{Data: []types.Collection{}})
}

// CreateMCPServer handles MCP server creation
func (h *Handler) CreateMCPServer(c *gin.Context) {
	workspaceID := c.Param("id")

	var req mcp.CreateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.WorkspaceID = workspaceID

	server, err := h.mcpManager.CreateServer(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: server})
}

// GetMCPServers handles MCP server listing
func (h *Handler) GetMCPServers(c *gin.Context) {
	workspaceID := c.Param("id")

	servers, err := h.mcpManager.GetServers(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: servers})
}

// GetMCPServer handles MCP server retrieval
func (h *Handler) GetMCPServer(c *gin.Context) {
	serverID := c.Param("server_id")

	server, err := h.mcpManager.GetServer(c.Request.Context(), serverID)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: server})
}

// UpdateMCPServer handles MCP server updates
func (h *Handler) UpdateMCPServer(c *gin.Context) {
	serverID := c.Param("server_id")

	var req mcp.UpdateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	server, err := h.mcpManager.UpdateServer(c.Request.Context(), serverID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: server})
}

// DeleteMCPServer handles MCP server deletion
func (h *Handler) DeleteMCPServer(c *gin.Context) {
	serverID := c.Param("server_id")

	if err := h.mcpManager.DeleteServer(c.Request.Context(), serverID); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "MCP server deleted"})
}

// TestMCPServer handles MCP server connection testing
func (h *Handler) TestMCPServer(c *gin.Context) {
	serverID := c.Param("server_id")

	if err := h.mcpManager.TestConnection(c.Request.Context(), serverID); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "connection successful"})
}

// CreateSkill handles skill creation
func (h *Handler) CreateSkill(c *gin.Context) {
	workspaceID := c.Param("id")

	var req skill.CreateSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.WorkspaceID = workspaceID

	skill, err := h.skillManager.CreateSkill(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: skill})
}

// GetSkills handles skill listing
func (h *Handler) GetSkills(c *gin.Context) {
	workspaceID := c.Param("id")

	skills, err := h.skillManager.GetSkills(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: skills})
}

// GetSkill handles skill retrieval
func (h *Handler) GetSkill(c *gin.Context) {
	skillID := c.Param("skill_id")

	s, err := h.skillManager.GetSkill(c.Request.Context(), skillID)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: s})
}

// UpdateSkill handles skill updates
func (h *Handler) UpdateSkill(c *gin.Context) {
	skillID := c.Param("skill_id")

	var req skill.UpdateSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	s, err := h.skillManager.UpdateSkill(c.Request.Context(), skillID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: s})
}

// DeleteSkill handles skill deletion
func (h *Handler) DeleteSkill(c *gin.Context) {
	skillID := c.Param("skill_id")

	if err := h.skillManager.DeleteSkill(c.Request.Context(), skillID); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "skill deleted"})
}

// ExecuteSkill handles skill execution
func (h *Handler) ExecuteSkill(c *gin.Context) {
	skillID := c.Param("skill_id")

	var req skill.ExecuteSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.SkillID = skillID

	result, err := h.skillManager.ExecuteSkill(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: result})
}

// InstallBuiltinSkill handles builtin skill installation
func (h *Handler) InstallBuiltinSkill(c *gin.Context) {
	workspaceID := c.Param("id")

	var req struct {
		TemplateName string `json:"template_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	s, err := h.skillManager.InstallBuiltinSkill(c.Request.Context(), workspaceID, req.TemplateName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: s})
}
