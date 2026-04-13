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

// RegisterPODRoutes registers miner v2 POD/entry/traffic routes under /api/v2/miner
func RegisterPODRoutes(router *gin.RouterGroup, config *RouteConfig) {
	// Initialize middleware
	subscriptionMiddleware := NewSubscriptionCheckMiddleware(config.DB)

	// Initialize handlers
	entryHandler := NewEntryHandler(config.DB, subscriptionMiddleware)
	podHandler := NewPodHandler(config.PodManager)
	trafficHandler := NewTrafficHandler(config.TrafficMgr)

	// ==================== Entry/Onboarding Routes ====================
	// These routes don't require subscription check - they're for initial setup
	minerEntry := router.Group("")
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
	pods := router.Group("/:miner_id/pods")
	pods.Use(subscriptionMiddleware.RequireSubscription("miner_pods"))
	{
		pods.POST("", podHandler.CreatePod)
		pods.GET("", podHandler.ListPods)
	}

	// Individual POD routes (pod_id level)
	pod := router.Group("/pods/:pod_id")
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
	router.GET("/:miner_id/pod", subscriptionMiddleware.RequireSubscription("miner_center"), podHandler.GetPodByMiner)

	// ==================== Traffic Management Routes ====================
	traffic := router.Group("/:miner_id/traffic")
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

	// ==================== Legacy VM Routes (Deprecated) ====================
	// Redirect old VM endpoints to new POD endpoints
	router.GET("/:miner_id/vms", func(c *gin.Context) {
		c.JSON(410, gin.H{
			"error":           "VM management has been replaced by POD management. Use /api/v2/miner/:miner_id/pods instead.",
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

	usage, err := h.trafficMgr.GetUsageSummary(c.Request.Context(), minerID, period)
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

	bills, err := h.trafficMgr.ListBills(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, bills)
}

// GetPlans gets available traffic plans
func (h *TrafficHandler) GetPlans(c *gin.Context) {
	plans := []gin.H{
		{"id": "basic", "name": "基础版", "monthly_fee": 10, "included_traffic_gb": 10, "overage_price_per_gb": 1.0, "max_concurrent_ips": 1, "max_bandwidth_mbps": 10},
		{"id": "pro", "name": "专业版", "monthly_fee": 50, "included_traffic_gb": 100, "overage_price_per_gb": 0.5, "max_concurrent_ips": 3, "max_bandwidth_mbps": 50},
		{"id": "enterprise", "name": "企业版", "monthly_fee": 200, "included_traffic_gb": 500, "overage_price_per_gb": 0.4, "max_concurrent_ips": 10, "max_bandwidth_mbps": 100},
		{"id": "unlimited", "name": "无限版", "monthly_fee": 500, "included_traffic_gb": 2000, "overage_price_per_gb": 0.3, "max_concurrent_ips": 50, "max_bandwidth_mbps": 500},
	}
	c.JSON(200, gin.H{"plans": plans})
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

	_, err := h.trafficMgr.CreateQuota(c.Request.Context(), minerID, req.PlanID)
	if err != nil {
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

	assignment, err := h.trafficMgr.GetAssignment(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, assignment)
}

// RefreshProxy requests a new proxy
func (h *TrafficHandler) RefreshProxy(c *gin.Context) {
	minerID := c.Param("miner_id")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	if err := h.trafficMgr.ReleaseProxy(c.Request.Context(), minerID); err != nil {
		// Ignore error, might not have an existing assignment
	}
	assignment, err := h.trafficMgr.AssignProxy(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, assignment)
}

// RegisterAdminPODRoutes registers admin-only POD routes under the provided router group
func RegisterAdminPODRoutes(router *gin.RouterGroup, config *RouteConfig) {
	podHandler := NewPodHandler(config.PodManager)
	trafficHandler := NewTrafficHandler(config.TrafficMgr)

	admin := router.Group("")
	{
		admin.GET("/pods", podHandler.AdminListPods)
		admin.GET("/traffic/stats", trafficHandler.GetTrafficStats)
	}
}

// GetTrafficStats gets traffic statistics (admin only)
func (h *TrafficHandler) GetTrafficStats(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if h.trafficMgr == nil {
		c.JSON(503, gin.H{"error": "traffic manager not available"})
		return
	}

	_ = startDate
	_ = endDate
	c.JSON(200, gin.H{
		"message": "Traffic stats endpoint - use /usage for detailed history",
	})
}
