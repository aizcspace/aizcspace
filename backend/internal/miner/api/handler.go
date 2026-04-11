// Package api provides HTTP API handlers for miner module
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/miner/service"
	"gaas-platform/backend/internal/miner/types"

	"github.com/gin-gonic/gin"
)

// Handler handles miner API requests
type Handler struct {
	service service.MinerService
}

// NewHandler creates a new miner handler
func NewHandler(service service.MinerService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers miner routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	miners := router.Group("/miners")
	{
		miners.POST("", h.RegisterMiner)
		miners.GET("", h.ListMiners)
		miners.GET("/online", h.ListOnlineMiners)
		miners.GET("/stats", h.GetStats)
		miners.GET("/:id", h.GetMiner)
		miners.POST("/:id/heartbeat", h.Heartbeat)
		miners.POST("/:id/status", h.UpdateStatus)
		miners.DELETE("/:id", h.DeleteMiner)
	}
}

// RegisterMinerRequest represents register miner request
type RegisterMinerRequest struct {
	Name     string `json:"name" binding:"required"`
	Endpoint string `json:"endpoint"`
	PublicIP string `json:"public_ip"`
	Region   string `json:"region"`
}

// RegisterMiner registers a new miner
func (h *Handler) RegisterMiner(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req RegisterMinerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.RegisterMinerRequest{
		UserID:   userID,
		Name:     req.Name,
		Endpoint: req.Endpoint,
		PublicIP: req.PublicIP,
		Region:   req.Region,
	}

	miner, err := h.service.RegisterMiner(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": miner})
}

// GetMiner gets miner by ID
func (h *Handler) GetMiner(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "miner ID is required"})
		return
	}

	miner, err := h.service.GetMiner(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "miner not found" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "miner not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": miner})
}

// ListMiners lists miners
func (h *Handler) ListMiners(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	miners, total, err := h.service.ListMiners(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": miners,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// ListOnlineMiners lists online miners
func (h *Handler) ListOnlineMiners(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	miners, total, err := h.service.ListOnlineMiners(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": miners,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// HeartbeatRequest represents heartbeat request
type HeartbeatRequest struct {
	CPUUsage     float64 `json:"cpu_usage"`
	MemoryUsage  float64 `json:"memory_usage"`
	GPUUsage     float64 `json:"gpu_usage"`
	ActiveTasks  int     `json:"active_tasks"`
	QueuedTasks  int     `json:"queued_tasks"`
	UptimeHours  float64 `json:"uptime_hours"`
}

// Heartbeat handles miner heartbeat
func (h *Handler) Heartbeat(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "miner ID is required"})
		return
	}

	var req HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	stats := &types.MinerStats{
		CPUUsage:    req.CPUUsage,
		MemoryUsage: req.MemoryUsage,
		GPUUsage:    req.GPUUsage,
		ActiveTasks: req.ActiveTasks,
		QueuedTasks: req.QueuedTasks,
		UptimeHours: req.UptimeHours,
	}

	if err := h.service.Heartbeat(c.Request.Context(), id, stats); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "heartbeat received"})
}

// UpdateStatusRequest represents update status request
type UpdateStatusRequest struct {
	Status types.MinerStatus `json:"status" binding:"required"`
}

// UpdateStatus updates miner status
func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "miner ID is required"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.UpdateMinerStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "status updated"})
}

// DeleteMiner deletes a miner
func (h *Handler) DeleteMiner(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "miner ID is required"})
		return
	}

	if err := h.service.DeleteMiner(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "miner deleted"})
}

// GetStats gets miner statistics
func (h *Handler) GetStats(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	stats, err := h.service.GetStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

// Helper functions

func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}
