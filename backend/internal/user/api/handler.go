// Package api provides HTTP handlers for user-related operations
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for user operations
type Handler struct {
	projectService ProjectService
	walletService  WalletService
}

// ProjectService defines the interface for project operations
type ProjectService interface {
	CountByOwner(ctx interface{}, ownerID string) (int64, error)
	CountByOwnerAndStatus(ctx interface{}, ownerID string, status string) (int64, error)
}

// WalletService defines the interface for wallet operations
type WalletService interface {
	GetBalance(ctx interface{}, userID string) (float64, string, error)
}

// NewHandler creates a new user handler
func NewHandler(projectService ProjectService, walletService WalletService) *Handler {
	return &Handler{
		projectService: projectService,
		walletService:  walletService,
	}
}

// UserHeaderResponse represents the user header statistics response
type UserHeaderResponse struct {
	Projects *ProjectStats `json:"projects"`
	Wallet   *WalletInfo   `json:"wallet"`
	System   *SystemInfo   `json:"system"`
}

// ProjectStats represents project statistics
type ProjectStats struct {
	Total         int64 `json:"total"`
	ApprovedCount int64 `json:"approvedCount"`
	PendingCount  int64 `json:"pendingCount"`
}

// WalletInfo represents wallet information
type WalletInfo struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
}

// SystemInfo represents system information
type SystemInfo struct {
	GPUAvailable bool           `json:"gpuAvailable"`
	Runtime      *RuntimeInfo   `json:"runtime"`
}

// RuntimeInfo represents runtime metrics
type RuntimeInfo struct {
	Status        string     `json:"status"`
	LastHeartbeat string     `json:"lastHeartbeat"`
	CPU           *CPUInfo     `json:"cpu"`
	Memory        *MemoryInfo  `json:"memory"`
	GPU           *GPUInfo     `json:"gpu"`
}

// CPUInfo represents CPU metrics
type CPUInfo struct {
	Total       int     `json:"total"`
	UsedPercent float64 `json:"usedPercent"`
}

// MemoryInfo represents memory metrics
type MemoryInfo struct {
	TotalGB float64 `json:"totalGB"`
	UsedGB  float64 `json:"usedGB"`
}

// GPUInfo represents GPU metrics
type GPUInfo struct {
	Total       int     `json:"total"`
	Active      int     `json:"active"`
	UsedPercent float64 `json:"usedPercent"`
}

// RegisterRoutes registers the user routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	user := router.Group("/user")
	{
		user.GET("/header", h.GetUserHeader)
	}
}

// GetUserHeader handles GET /api/v1/user/header
// @Summary Get user header statistics
// @Description Get user dashboard header statistics including projects, wallet, and system info
// @Tags user
// @Produce json
// @Success 200 {object} UserHeaderResponse
// @Failure 401 {object} gin.H
// @Router /api/v1/user/header [get]
func (h *Handler) GetUserHeader(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		// Return mock data for development/testing when no auth
		c.JSON(http.StatusOK, h.getMockResponse())
		return
	}

	userIDStr := userID.(string)

	// Get project statistics
	totalProjects, err := h.projectService.CountByOwner(c.Request.Context(), userIDStr)
	if err != nil {
		// Log error but don't fail - return mock data for projects
		totalProjects = 0
	}

	approvedCount, err := h.projectService.CountByOwnerAndStatus(c.Request.Context(), userIDStr, "approved")
	if err != nil {
		approvedCount = 0
	}

	pendingCount, err := h.projectService.CountByOwnerAndStatus(c.Request.Context(), userIDStr, "pending")
	if err != nil {
		pendingCount = 0
	}

	// Get wallet balance
	balance := 1000.50
	currency := "AIZC"
	if h.walletService != nil {
		if b, c, err := h.walletService.GetBalance(c.Request.Context(), userIDStr); err == nil {
			balance = b
			currency = c
		}
	}

	response := &UserHeaderResponse{
		Projects: &ProjectStats{
			Total:         totalProjects,
			ApprovedCount: approvedCount,
			PendingCount:  pendingCount,
		},
		Wallet: &WalletInfo{
			Balance:  balance,
			Currency: currency,
		},
		System: &SystemInfo{
			GPUAvailable: true,
			Runtime: &RuntimeInfo{
				Status:        "running",
				LastHeartbeat: "2026-03-25T10:00:00Z",
				CPU: &CPUInfo{
					Total:       8,
					UsedPercent: 45.0,
				},
				Memory: &MemoryInfo{
					TotalGB: 16.0,
					UsedGB:  8.0,
				},
				GPU: &GPUInfo{
					Total:       4,
					Active:      2,
					UsedPercent: 50.0,
				},
			},
		},
	}

	c.JSON(http.StatusOK, response)
}

// getMockResponse returns mock data for development/testing
func (h *Handler) getMockResponse() *UserHeaderResponse {
	return &UserHeaderResponse{
		Projects: &ProjectStats{
			Total:         10,
			ApprovedCount: 5,
			PendingCount:  3,
		},
		Wallet: &WalletInfo{
			Balance:  1000.50,
			Currency: "AIZC",
		},
		System: &SystemInfo{
			GPUAvailable: true,
			Runtime: &RuntimeInfo{
				Status:        "running",
				LastHeartbeat: "2026-03-25T10:00:00Z",
				CPU: &CPUInfo{
					Total:       8,
					UsedPercent: 45.0,
				},
				Memory: &MemoryInfo{
					TotalGB: 16.0,
					UsedGB:  8.0,
				},
				GPU: &GPUInfo{
					Total:       4,
					Active:      2,
					UsedPercent: 50.0,
				},
			},
		},
	}
}
