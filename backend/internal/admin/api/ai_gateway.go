// Package api provides AI Gateway HTTP handlers for admin module
package api

import (
	"net/http"
	"time"

	"gaas-platform/backend/internal/admin/service"
	"github.com/gin-gonic/gin"
)

// ListAPIKeys handles listing API keys
func (h *Handler) ListAPIKeys(c *gin.Context) {
	var req service.ListAPIKeysRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	// Parse pagination
	offset, limit := parsePagination(c)
	req.Offset = offset
	req.Limit = limit

	resp, err := h.aiGatewayService.ListAPIKeys(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: resp})
}

// GetAPIKey handles getting a single API key
func (h *Handler) GetAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "API key ID is required"})
		return
	}

	key, err := h.aiGatewayService.GetAPIKey(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: key})
}

// UpdateAPIKeyRequest contains API key update request
type UpdateAPIKeyRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	RateLimit   *int    `json:"rate_limit,omitempty"`
	Burst       *int    `json:"burst,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// UpdateAPIKey handles updating an API key
func (h *Handler) UpdateAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "API key ID is required"})
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	serviceReq := service.UpdateAPIKeyRequest{
		Name:        req.Name,
		Description: req.Description,
		RateLimit:   req.RateLimit,
		Burst:       req.Burst,
		Status:      req.Status,
	}

	key, err := h.aiGatewayService.UpdateAPIKey(c.Request.Context(), id, &serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: key})
}

// RevokeAPIKeyRequest contains revoke request
type RevokeAPIKeyRequest struct {
	Reason string `json:"reason,omitempty"`
}

// RevokeAPIKey handles revoking an API key
func (h *Handler) RevokeAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "API key ID is required"})
		return
	}

	var req RevokeAPIKeyRequest
	c.ShouldBindJSON(&req) // Reason is optional

	if err := h.aiGatewayService.RevokeAPIKey(c.Request.Context(), id, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "API key revoked successfully"})
}

// ActivateAPIKey handles activating a revoked/inactive API key
func (h *Handler) ActivateAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "API key ID is required"})
		return
	}

	if err := h.aiGatewayService.ActivateAPIKey(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "API key activated successfully"})
}

// GetAIGatewayStats handles getting AI Gateway statistics
func (h *Handler) GetAIGatewayStats(c *gin.Context) {
	period := c.DefaultQuery("period", "today")

	stats, err := h.aiGatewayService.GetAIGatewayStats(c.Request.Context(), period)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: stats})
}

// GetModelUsage handles getting model usage statistics
func (h *Handler) GetModelUsage(c *gin.Context) {
	var req service.GetModelUsageRequest

	// Parse time range from query params
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			req.StartTime = startTime
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			req.EndTime = endTime
		}
	}

	usage, err := h.aiGatewayService.GetModelUsage(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: usage})
}

// GetTopUsers handles getting top users by usage
func (h *Handler) GetTopUsers(c *gin.Context) {
	var req service.GetTopUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	users, err := h.aiGatewayService.GetTopUsers(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: users})
}

// ListAIGatewayLogs handles listing AI Gateway request logs
func (h *Handler) ListAIGatewayLogs(c *gin.Context) {
	var req service.ListAIGatewayLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	// Parse pagination
	offset, limit := parsePagination(c)
	req.Offset = offset
	req.Limit = limit

	// Parse time range
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			req.StartTime = &startTime
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			req.EndTime = &endTime
		}
	}

	resp, err := h.aiGatewayService.ListAIGatewayLogs(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: resp})
}

// GetAIGatewayLog handles getting a single log entry
func (h *Handler) GetAIGatewayLog(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "Log ID is required"})
		return
	}

	log, err := h.aiGatewayService.GetAIGatewayLog(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: log})
}

// ListAIProviders handles listing AI providers
func (h *Handler) ListAIProviders(c *gin.Context) {
	providers, err := h.aiGatewayService.ListProviders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: providers})
}

// GetAIProvider handles getting a single AI provider
func (h *Handler) GetAIProvider(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "Provider ID is required"})
		return
	}

	provider, err := h.aiGatewayService.GetProvider(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: provider})
}

// EnableAIProvider handles enabling an AI provider
func (h *Handler) EnableAIProvider(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "Provider ID is required"})
		return
	}

	if err := h.aiGatewayService.EnableProvider(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "Provider enabled successfully"})
}

// DisableAIProvider handles disabling an AI provider
func (h *Handler) DisableAIProvider(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "Provider ID is required"})
		return
	}

	if err := h.aiGatewayService.DisableProvider(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "Provider disabled successfully"})
}

// GetAIGatewayDashboard handles getting comprehensive dashboard data
func (h *Handler) GetAIGatewayDashboard(c *gin.Context) {
	stats, err := h.aiGatewayService.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: stats})
}
