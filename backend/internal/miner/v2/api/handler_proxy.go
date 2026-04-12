package api

import (
	"errors"
	"net/http"

	"gaas-platform/backend/internal/miner/v2/deployment"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetProxyConfig returns proxy configuration for a miner
func (h *Handler) GetProxyConfig(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Type assert db to *gorm.DB
	db, ok := h.db.(*gorm.DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database not initialized"})
		return
	}

	// Get proxy configuration
	var config deployment.MinerProxyConfig
	if err := db.Where("miner_id = ?", minerID).First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "not_configured",
				"message": "No proxy configuration found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"miner_id":           config.MinerID,
		"gateway_host":       config.GatewayHost,
		"gateway_port":       config.GatewayPort,
		"bandwidth_limit_gb": config.BandwidthLimitGB,
		"current_usage_gb":   config.CurrentUsageGB,
		"status":             config.Status,
		"last_used_at":       config.LastUsedAt,
		"expires_at":         config.ExpiresAt,
		"created_at":         config.CreatedAt,
	})
}

// CreateProxyConfig creates proxy configuration for a miner
func (h *Handler) CreateProxyConfig(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Type assert db to *gorm.DB
	db, ok := h.db.(*gorm.DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database not initialized"})
		return
	}

	var req struct {
		BandwidthLimitGB int64 `json:"bandwidth_limit_gb" binding:"required,min=10"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get gateway URL from config
	gatewayURL := h.config.ProxyGatewayURL
	if gatewayURL == "" {
		gatewayURL = "proxy-gateway.gaas-platform.svc.cluster.local"
	}

	// Create proxy configuration
	proxyManager := deployment.NewProxyConfigManager(db, gatewayURL)
	config, apiKey, err := proxyManager.CreateProxyConfig(c.Request.Context(), minerID, req.BandwidthLimitGB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":                 config.ID,
		"miner_id":           config.MinerID,
		"gateway_host":       config.GatewayHost,
		"gateway_port":       config.GatewayPort,
		"api_key":            apiKey, // Show only once
		"bandwidth_limit_gb": config.BandwidthLimitGB,
		"status":             config.Status,
		"message":            "Proxy configuration created. Please save the API key, it will not be shown again.",
	})
}

// RotateProxyAPIKey rotates the API key for a miner
func (h *Handler) RotateProxyAPIKey(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Type assert db to *gorm.DB
	db, ok := h.db.(*gorm.DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database not initialized"})
		return
	}

	// Get gateway URL from config
	gatewayURL := h.config.ProxyGatewayURL
	if gatewayURL == "" {
		gatewayURL = "proxy-gateway.gaas-platform.svc.cluster.local:8080"
	}

	// Rotate API key via proxy gateway
	proxyManager := deployment.NewProxyConfigManager(db, gatewayURL)
	config, newAPIKey, err := proxyManager.RotateAPIKey(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":            "API key rotated successfully",
		"api_key":            newAPIKey,
		"miner_id":           config.MinerID,
		"bandwidth_limit_gb": config.BandwidthLimitGB,
	})
}

// GetProxyStats returns proxy usage statistics for a miner
func (h *Handler) GetProxyStats(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Get time range from query
	timeRange := c.DefaultQuery("range", "24h")

	// Query usage stats from database
	type Stats struct {
		TotalRequests  int64    `json:"total_requests"`
		TotalBandwidth int64    `json:"total_bandwidth_gb"`
		UniqueIPs      int      `json:"unique_ips"`
		TopCountries   []string `json:"top_countries"`
	}

	var stats Stats

	// TODO: Implement actual stats query from usage records table
	// For now, return placeholder data
	stats = Stats{
		TotalRequests:  0,
		TotalBandwidth: 0,
		UniqueIPs:      0,
		TopCountries:   []string{},
	}

	c.JSON(http.StatusOK, gin.H{
		"miner_id":  minerID,
		"time_range": timeRange,
		"stats":     stats,
	})
}
