// Package tool provides HTTP handlers for tool marketplace
package tool

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for tool management
type Handler struct {
	service *Service
}

// NewHandler creates a new tool handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateToolRequest represents create tool request
// @description Tool creation request body
type CreateToolRequest struct {
	Name        string         `json:"name" binding:"required" example:"file-reader"`
	Description string         `json:"description" example:"Read file content"`
	Version     string         `json:"version" binding:"required" example:"1.0.0"`
	Category    ToolCategory   `json:"category" binding:"required" example:"file"`
	Visibility  ToolVisibility `json:"visibility" binding:"required" example:"global"`
	Workbench   string         `json:"workbench,omitempty" example:"dev"`
	WorkspaceID string         `json:"workspace_id,omitempty" example:"ws-123"`

	ConfigSchema JSONB       `json:"config_schema,omitempty"`
	InputSchema  JSONB       `json:"input_schema,omitempty"`
	OutputSchema JSONB       `json:"output_schema,omitempty"`

	MCPServerID string      `json:"mcp_server_id,omitempty" example:"mcp-server-1"`
	MCPToolName string      `json:"mcp_tool_name,omitempty" example:"read_file"`

	Timeout    int         `json:"timeout,omitempty" example:"60"`
	MaxRetries int         `json:"max_retries,omitempty" example:"3"`
	Tags       StringArray `json:"tags,omitempty"`
}

// CreateToolResponse represents create tool response
// @description Tool creation response
type CreateToolResponse struct {
	ID          string         `json:"id" example:"tool-123"`
	Name        string         `json:"name" example:"file-reader"`
	Description string         `json:"description" example:"Read file content"`
	Version     string         `json:"version" example:"1.0.0"`
	Category    ToolCategory   `json:"category" example:"file"`
	Visibility  ToolVisibility `json:"visibility" example:"global"`
	Workbench   string         `json:"workbench,omitempty"`
	WorkspaceID string         `json:"workspace_id,omitempty"`
	OwnerID     string         `json:"owner_id" example:"user-123"`
	IsActive    bool           `json:"is_active" example:"true"`
	CreatedAt   string         `json:"created_at" example:"2024-01-01T00:00:00Z"`
}

// ListToolsResponse represents list tools response
// @description Tool list response with pagination
type ListToolsResponse struct {
	Total int64  `json:"total" example:"100"`
	Page  int    `json:"page" example:"1"`
	Items []Tool `json:"items"`
}

// ExecuteToolRequest represents execute tool request
// @description Tool execution request body
type ExecuteToolRequest struct {
	Params      JSONB  `json:"params,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty" example:"ws-123"`
	Workbench   string `json:"workbench,omitempty" example:"dev"`
	Async       bool   `json:"async,omitempty" example:"false"`
	Timeout     int    `json:"timeout,omitempty" example:"60"`
}

// ExecuteToolResponse represents execute tool response
// @description Tool execution response
type ExecuteToolResponse struct {
	ExecutionID string          `json:"execution_id" example:"exec-123"`
	Status      ExecutionStatus `json:"status" example:"success"`
	Result      JSONB           `json:"result,omitempty"`
	Error       string          `json:"error,omitempty"`
	DurationMs  int             `json:"duration_ms,omitempty" example:"150"`
}

// GetExecutionStatusResponse represents get execution status response
// @description Execution status response
type GetExecutionStatusResponse struct {
	ID          string          `json:"id" example:"exec-123"`
	ToolID      string          `json:"tool_id" example:"tool-123"`
	UserID      string          `json:"user_id" example:"user-123"`
	WorkspaceID string          `json:"workspace_id,omitempty"`
	Workbench   string          `json:"workbench,omitempty"`
	InputParams JSONB           `json:"input_params"`
	OutputResult JSONB          `json:"output_result,omitempty"`
	ErrorMessage string         `json:"error_message,omitempty"`
	Status      ExecutionStatus `json:"status" example:"success"`
	StartedAt   string          `json:"started_at" example:"2024-01-01T00:00:00Z"`
	CompletedAt *string         `json:"completed_at,omitempty"`
	DurationMs  int             `json:"duration_ms" example:"150"`
}

// ErrorResponse represents error response
// @description Error response
type ErrorResponse struct {
	Error   string `json:"error" example:"tool not found"`
	Code    string `json:"code,omitempty" example:"NOT_FOUND"`
	Message string `json:"message,omitempty" example:"The requested tool was not found"`
}

// RegisterRoutes registers tool routes to the router
func (h *Handler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	tools := router.Group("/tools")
	tools.Use(authMiddleware)

	// Tool management
	tools.POST("", h.CreateTool)
	tools.GET("", h.ListTools)
	tools.GET("/categories", h.GetCategories)
	tools.GET("/popular", h.GetPopularTools)
	tools.GET("/search", h.SearchTools)
	tools.GET("/workbench/:workbench", h.GetWorkbenchTools)

	// Single tool operations
	tools.GET("/:id", h.GetTool)
	tools.PUT("/:id", h.UpdateTool)
	tools.DELETE("/:id", h.DeleteTool)
	tools.POST("/:id/publish", h.PublishTool)
	tools.POST("/:id/unpublish", h.UnpublishTool)
	tools.GET("/:id/stats", h.GetToolStats)

	// Tool execution
	tools.POST("/:id/execute", h.ExecuteTool)
	tools.POST("/:id/execute-async", h.ExecuteToolAsync)

	// Tool permissions
	tools.POST("/:id/permissions", h.GrantPermission)
	tools.DELETE("/:id/permissions/:user_id", h.RevokePermission)

	// Execution status
	tools.GET("/executions/:execution_id", h.GetExecutionStatus)
}

// CreateTool godoc
// @Summary Create a new tool
// @Description Create a new tool in the marketplace
// @Tags tools
// @Accept json
// @Produce json
// @Param tool body CreateToolRequest true "Tool creation request"
// @Success 201 {object} CreateToolResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse "Tool with same name already exists"
// @Router /tools [post]
func (h *Handler) CreateTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req ToolCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	tool, err := h.service.CreateTool(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusConflict, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tool)
}

// ListTools godoc
// @Summary List tools
// @Description List tools with filters and pagination
// @Tags tools
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param category query string false "Tool category"
// @Param visibility query string false "Tool visibility"
// @Param workbench query string false "Workbench name"
// @Param workspace_id query string false "Workspace ID"
// @Param search query string false "Search keyword"
// @Param tags query []string false "Filter by tags"
// @Success 200 {object} ListToolsResponse
// @Failure 401 {object} ErrorResponse
// @Router /tools [get]
func (h *Handler) ListTools(c *gin.Context) {
	userID := c.GetString("user_id")

	var req ToolListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	req.UserID = userID

	resp, err := h.service.ListTools(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetTool godoc
// @Summary Get tool by ID
// @Description Get a tool's details by its ID
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Success 200 {object} Tool
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse "Permission denied"
// @Failure 404 {object} ErrorResponse "Tool not found"
// @Router /tools/{id} [get]
func (h *Handler) GetTool(c *gin.Context) {
	userID := c.GetString("user_id")
	toolID := c.Param("id")

	tool, err := h.service.GetTool(c.Request.Context(), toolID, userID)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tool)
}

// UpdateTool godoc
// @Summary Update tool
// @Description Update a tool's information
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param tool body ToolUpdateRequest true "Tool update request"
// @Success 200 {object} Tool
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse "Only owner can update"
// @Failure 404 {object} ErrorResponse "Tool not found"
// @Router /tools/{id} [put]
func (h *Handler) UpdateTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	var req ToolUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	tool, err := h.service.UpdateTool(c.Request.Context(), toolID, &req, userID)
	if err != nil {
		if err.Error() == "only owner can update tool" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tool)
}

// DeleteTool godoc
// @Summary Delete tool
// @Description Delete a tool from the marketplace
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Success 204
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse "Only owner can delete"
// @Failure 404 {object} ErrorResponse "Tool not found"
// @Router /tools/{id} [delete]
func (h *Handler) DeleteTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	if err := h.service.DeleteTool(c.Request.Context(), toolID, userID); err != nil {
		if err.Error() == "only owner can delete tool" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// ExecuteTool godoc
// @Summary Execute tool
// @Description Execute a tool synchronously
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param request body ExecuteToolRequest true "Tool execution request"
// @Success 200 {object} ExecuteToolResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse "Permission denied or requires higher permission"
// @Failure 404 {object} ErrorResponse "Tool not found"
// @Router /tools/{id}/execute [post]
func (h *Handler) ExecuteTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	var req ToolExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	req.ToolID = toolID

	result, err := h.service.ExecuteTool(c.Request.Context(), &req, userID)
	if err != nil {
		switch err.Error() {
		case "permission denied", "tool requires higher permission level":
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
		default:
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}

// ExecuteToolAsync godoc
// @Summary Execute tool asynchronously
// @Description Execute a tool asynchronously and return execution ID
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param request body ExecuteToolRequest true "Tool execution request"
// @Success 202 {object} map[string]string
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/execute-async [post]
func (h *Handler) ExecuteToolAsync(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	var req ToolExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	req.ToolID = toolID

	executionID, err := h.service.ExecuteToolAsync(c.Request.Context(), &req, userID)
	if err != nil {
		switch err.Error() {
		case "permission denied":
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
		default:
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"execution_id": executionID,
		"status":       "pending",
	})
}

// GetExecutionStatus godoc
// @Summary Get execution status
// @Description Get the status of a tool execution
// @Tags tools
// @Accept json
// @Produce json
// @Param execution_id path string true "Execution ID"
// @Success 200 {object} GetExecutionStatusResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse "Permission denied"
// @Failure 404 {object} ErrorResponse "Execution not found"
// @Router /tools/executions/{execution_id} [get]
func (h *Handler) GetExecutionStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	executionID := c.Param("execution_id")

	execution, err := h.service.GetExecutionStatus(c.Request.Context(), executionID, userID)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, execution)
}

// SearchTools godoc
// @Summary Search tools
// @Description Search tools by keyword
// @Tags tools
// @Accept json
// @Produce json
// @Param q query string true "Search keyword"
// @Param limit query int false "Limit results" default(20)
// @Success 200 {array} Tool
// @Failure 401 {object} ErrorResponse
// @Router /tools/search [get]
func (h *Handler) SearchTools(c *gin.Context) {
	userID := c.GetString("user_id")
	keyword := c.Query("q")
	limit := 20

	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	tools, err := h.service.SearchTools(c.Request.Context(), keyword, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tools)
}

// GetWorkbenchTools godoc
// @Summary Get workbench tools
// @Description Get tools available for a specific workbench
// @Tags tools
// @Accept json
// @Produce json
// @Param workbench path string true "Workbench name"
// @Success 200 {array} Tool
// @Failure 401 {object} ErrorResponse
// @Router /tools/workbench/{workbench} [get]
func (h *Handler) GetWorkbenchTools(c *gin.Context) {
	userID := c.GetString("user_id")
	workbench := c.Param("workbench")
	workspaceID := c.Query("workspace_id")

	tools, err := h.service.GetWorkbenchTools(c.Request.Context(), workbench, userID, workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tools)
}

// GetPopularTools godoc
// @Summary Get popular tools
// @Description Get most popular tools
// @Tags tools
// @Accept json
// @Produce json
// @Param workbench query string false "Filter by workbench"
// @Param limit query int false "Limit results" default(10)
// @Success 200 {array} Tool
// @Router /tools/popular [get]
func (h *Handler) GetPopularTools(c *gin.Context) {
	workbench := c.Query("workbench")
	limit := 10

	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	tools, err := h.service.GetPopularTools(c.Request.Context(), workbench, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tools)
}

// GetCategories godoc
// @Summary Get tool categories
// @Description Get all tool categories with counts
// @Tags tools
// @Accept json
// @Produce json
// @Success 200 {array} ToolCategoryInfo
// @Router /tools/categories [get]
func (h *Handler) GetCategories(c *gin.Context) {
	categories, err := h.service.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// PublishTool godoc
// @Summary Publish tool to marketplace
// @Description Publish a tool to make it globally available
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Success 200 {object} Tool
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/publish [post]
func (h *Handler) PublishTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	if err := h.service.PublishTool(c.Request.Context(), toolID, userID); err != nil {
		if err.Error() == "only owner can publish tool" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tool published successfully"})
}

// UnpublishTool godoc
// @Summary Unpublish tool from marketplace
// @Description Unpublish a tool to make it private
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Success 200 {object} Tool
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/unpublish [post]
func (h *Handler) UnpublishTool(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	if err := h.service.UnpublishTool(c.Request.Context(), toolID, userID); err != nil {
		if err.Error() == "only owner can unpublish tool" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tool unpublished successfully"})
}

// GetToolStats godoc
// @Summary Get tool statistics
// @Description Get usage statistics for a tool
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param days query int false "Statistics period in days" default(30)
// @Success 200 {object} ToolStats
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/stats [get]
func (h *Handler) GetToolStats(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")
	days := 30

	if d := c.Query("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}

	stats, err := h.service.GetToolStats(c.Request.Context(), toolID, userID, days)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GrantPermission godoc
// @Summary Grant permission to user
// @Description Grant permission to a user for a tool
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param permission body ToolPermissionRequest true "Permission request"
// @Success 200
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/permissions [post]
func (h *Handler) GrantPermission(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")

	var req ToolPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.service.GrantPermission(c.Request.Context(), toolID, req.UserID, req.Permission, userID); err != nil {
		if err.Error() == "only owner can grant permission" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "permission granted successfully"})
}

// RevokePermission godoc
// @Summary Revoke permission from user
// @Description Revoke permission from a user for a tool
// @Tags tools
// @Accept json
// @Produce json
// @Param id path string true "Tool ID"
// @Param user_id path string true "User ID to revoke permission from"
// @Success 200
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /tools/{id}/permissions/{user_id} [delete]
func (h *Handler) RevokePermission(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	toolID := c.Param("id")
	targetUserID := c.Param("user_id")

	if err := h.service.RevokePermission(c.Request.Context(), toolID, targetUserID, userID); err != nil {
		if err.Error() == "only owner can revoke permission" {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "permission revoked successfully"})
}
