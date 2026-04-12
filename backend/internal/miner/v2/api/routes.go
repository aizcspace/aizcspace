// Package api provides route registration for miner v2 module
package api

import (
	"gaas-platform/backend/internal/miner/v2/deployment"
	"gaas-platform/backend/internal/miner/v2/proxy"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteConfig holds all dependencies for route registration
type RouteConfig struct {
	DB           *gorm.DB
	PodManager   *deployment.MinerPodManager
	TrafficMgr   *proxy.TrafficManager
}

// RegisterRoutes registers all miner v2 routes
func RegisterRoutes(router *gin.Engine, config *RouteConfig) {
	// Initialize middleware
	subscriptionMiddleware := NewSubscriptionCheckMiddleware(config.DB)

	// Initialize handlers
	entryHandler := NewEntryHandler(config.DB, subscriptionMiddleware)
	podHandler := NewPodHandler(config.PodManager)
	trafficHandler := NewTrafficHandler(config.TrafficMgr)

	// API v2 group
	v2 := router.Group("/api/v2")

	// ==================== Entry/Onboarding Routes ====================
	// These routes don't require subscription check - they're for initial setup
	minerEntry := v2.Group("/miner")
	{
		// Check entry status (returns what the user needs to do)
		minerEntry.GET("/entry-status", entryHandler.GetEntryStatus)
		minerEntry.POST("/check-entry", entryHandler.CheckEntry)

		// Onboarding
		minerEntry.POST("/onboarding", entryHandler.CreateOnboarding)

		// Subscription
		minerEntry.POST("/subscribe", entryHandler.RequireSubscription)
	}

	// ==================== POD Management Routes ====================
	// All routes below require subscription check
	pods := v2.Group("/miner/:miner_id/pods")
	pods.Use(subscriptionMiddleware.RequireSubscription("miner_pods"))
	{
		pods.POST("", podHandler.CreatePod)
		pods.GET("", podHandler.ListPods)
	}

	// Individual POD routes (pod_id level)
	pod := v2.Group("/miner/pods/:pod_id")
	pod.Use(subscriptionMiddleware.RequireActivePod())
	{
		pod.GET("", podHandler.GetPod)
		pod.GET("/status", podHandler.GetPodStatus)
		pod.GET("/cost", podHandler.GetPodCost)
		pod.POST("/start", podHandler.StartPod)
		pod.POST("/stop", podHandler.StopPod)
		pod.DELETE("", podHandler.DeletePod)
		pod.PUT("/resources", podHandler.UpdatePodResources)
		pod.POST("/scale", podHandler.ScalePod)

		// Logs
		pod.GET("/logs", podHandler.GetPodLogs)
		pod.GET("/logs/stream", podHandler.StreamPodLogs)
	}

	// Get POD by miner (convenience endpoint)
	v2.GET("/miner/:miner_id/pod", subscriptionMiddleware.RequireSubscription("miner_center"), podHandler.GetPodByMiner)

	// ==================== Traffic Management Routes ====================
	traffic := v2.Group("/miner/:miner_id/traffic")
	traffic.Use(subscriptionMiddleware.RequireSubscription("miner_traffic"))
	{
		traffic.GET("/quota", trafficHandler.GetQuota)
		traffic.GET("/usage", trafficHandler.GetUsage)
		traffic.GET("/bills", trafficHandler.GetBills)
		traffic.GET("/plans", trafficHandler.GetPlans)
		traffic.POST("/subscribe", trafficHandler.SubscribePlan)
		traffic.GET("/proxy", trafficHandler.GetCurrentProxy)
		traffic.POST("/proxy/refresh", trafficHandler.RefreshProxy)
	}

	// ==================== Admin Routes ====================
	admin := v2.Group("/admin/miner")
	// TODO: Add admin authentication middleware
	{
		// POD admin
		admin.GET("/pods", podHandler.AdminListPods)

		// Traffic admin
		admin.GET("/traffic-stats", trafficHandler.GetTrafficStats)
	}

	// ==================== Legacy VM Routes (Deprecated) ====================
	// Redirect old VM endpoints to new POD endpoints
	v2.GET("/miner/:miner_id/vms", func(c *gin.Context) {
		c.JSON(410, gin.H{
			"error": "VM management has been replaced by POD management. Use /api/v2/miner/:miner_id/pods instead.",
			"migration_guide": "/docs/migration/vm-to-pod",
		})
	})
}

// NewTrafficHandler creates a new traffic handler
func NewTrafficHandler(trafficMgr *proxy.TrafficManager) *TrafficHandler {
	return &TrafficHandler{trafficMgr: trafficMgr}
}

// TrafficHandler handles traffic management APIs
type TrafficHandler struct {
	trafficMgr *proxy.TrafficManager
}

// GetQuota gets traffic quota for miner
func (h *TrafficHandler) GetQuota(c *gin.Context) {
	minerID := c.Param("miner_id")
	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	quota, err := h.trafficMgr.GetQuota(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, quota)
}

// GetUsage gets traffic usage history
func (h *TrafficHandler) GetUsage(c *gin.Context) {
	minerID := c.Param("miner_id")
	period := c.DefaultQuery("period", "24h")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	usage, err := h.trafficMgr.GetUsageHistory(c.Request.Context(), minerID, period)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, usage)
}

// GetBills gets traffic bills
func (h *TrafficHandler) GetBills(c *gin.Context) {
	minerID := c.Param("miner_id")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	bills, err := h.trafficMgr.GetBills(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, bills)
}

// GetPlans gets available traffic plans
func (h *TrafficHandler) GetPlans(c *gin.Context) {
	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	plans, err := h.trafficMgr.GetAvailablePlans(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, plans)
}

// SubscribePlan subscribes to a traffic plan
func (h *TrafficHandler) SubscribePlan(c *gin.Context) {
	minerID := c.Param("miner_id")

	var req struct {
		PlanID string `json:"plan_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	if err := h.trafficMgr.SubscribePlan(c.Request.Context(), minerID, req.PlanID); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Plan subscribed successfully"})
}

// GetCurrentProxy gets current proxy assignment
func (h *TrafficHandler) GetCurrentProxy(c *gin.Context) {
	minerID := c.Param("miner_id")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	proxy, err := h.trafficMgr.GetCurrentProxy(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, proxy)
}

// RefreshProxy requests a new proxy
func (h *TrafficHandler) RefreshProxy(c *gin.Context) {
	minerID := c.Param("miner_id")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	proxy, err := h.trafficMgr.RefreshProxy(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, proxy)
}

// GetTrafficStats gets traffic statistics (admin only)
func (h *TrafficHandler) GetTrafficStats(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	stats, err := h.trafficMgr.GetStats(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, stats)
}
