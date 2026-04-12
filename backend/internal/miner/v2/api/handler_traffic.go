package api

import (
	"net/http"
	"time"

	"gaas-platform/backend/internal/miner/v2/proxy"

	"github.com/gin-gonic/gin"
)

// ==================== 流量管理接口 (新设计) ====================

// GetTrafficQuota gets current traffic quota for miner
func (h *Handler) GetTrafficQuota(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// TODO: Initialize trafficManager in Handler struct
	// For now, return mock data
	c.JSON(http.StatusOK, gin.H{
		"miner_id":           minerID,
		"total_quota_gb":     100,
		"used_quota_gb":      45.5,
		"remaining_quota_gb": 54.5,
		"overage_allowed":    true,
		"overage_price_per_gb": 50, // 分/GB
		"period_start":       time.Now().AddDate(0, -1, 0),
		"period_end":         time.Now().AddDate(0, 1, 0),
		"status":             "active",
	})
}

// GetTrafficUsage gets traffic usage history
func (h *Handler) GetTrafficUsage(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	period := c.DefaultQuery("period", "24h")

	// TODO: Get from trafficManager
	c.JSON(http.StatusOK, gin.H{
		"miner_id":       minerID,
		"period":         period,
		"total_requests": 1234,
		"total_gb":       45.5,
		"avg_latency_ms": 150,
		"start_time":     time.Now().Add(-24 * time.Hour),
		"end_time":       time.Now(),
	})
}

// GetTrafficBills gets traffic billing history
func (h *Handler) GetTrafficBills(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// TODO: Get from trafficManager
	c.JSON(http.StatusOK, gin.H{
		"bills": []gin.H{
			{
				"billing_period":     "2026-04",
				"included_traffic_gb": 100,
				"used_traffic_gb":    45.5,
				"overage_traffic_gb": 0,
				"base_fee":           1000,
				"overage_fee":        0,
				"total_fee":          1000,
				"status":             "paid",
			},
		},
	})
}

// ListTrafficPlans gets available traffic plans for subscription
func (h *Handler) ListTrafficPlans(c *gin.Context) {
	// TODO: Get from trafficManager or admin service
	plans := []gin.H{
		{
			"id":                  "plan-basic",
			"name":                "基础版",
			"description":         "适合个人用户和小规模使用",
			"monthly_fee":         1000, // 10元
			"included_traffic_gb": 10,
			"overage_price_per_gb": 100, // 1元/GB
			"max_concurrent_ips":  1,
			"max_bandwidth_mbps":  50,
		},
		{
			"id":                  "plan-pro",
			"name":                "专业版",
			"description":         "适合中小规模商业使用",
			"monthly_fee":         5000, // 50元
			"included_traffic_gb": 100,
			"overage_price_per_gb": 50, // 0.5元/GB
			"max_concurrent_ips":  3,
			"max_bandwidth_mbps":  100,
		},
		{
			"id":                  "plan-enterprise",
			"name":                "企业版",
			"description":         "适合大规模商业使用",
			"monthly_fee":         20000, // 200元
			"included_traffic_gb": 500,
			"overage_price_per_gb": 40, // 0.4元/GB
			"max_concurrent_ips":  10,
			"max_bandwidth_mbps":  500,
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"plans": plans,
	})
}

// SubscribeTrafficPlan subscribes to a traffic plan
func (h *Handler) SubscribeTrafficPlan(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req struct {
		PlanID string `json:"plan_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Create quota and subscription
	c.JSON(http.StatusCreated, gin.H{
		"message":       "Traffic plan subscribed successfully",
		"miner_id":      minerID,
		"plan_id":       req.PlanID,
		"quota_gb":      100,
		"period_start":  time.Now(),
		"period_end":    time.Now().AddDate(0, 1, 0),
	})
}

// GetProxyAssignment gets current proxy assignment
func (h *Handler) GetProxyAssignment(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// TODO: Get from trafficManager
	c.JSON(http.StatusOK, gin.H{
		"miner_id":        minerID,
		"session_id":      "sess-123456",
		"proxy_host":      "brd.superproxy.io",
		"proxy_port":      22225,
		"proxy_username":  "brd-customer-xxx",
		"country":         "US",
		"assigned_at":     time.Now().Add(-1 * time.Hour),
		"expires_at":      time.Now().Add(9 * time.Hour),
		"request_count":   1234,
		"status":          "active",
	})
}

// RequestNewProxy requests a new proxy assignment
func (h *Handler) RequestNewProxy(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// TODO: Assign new proxy via trafficManager
	c.JSON(http.StatusCreated, gin.H{
		"message":         "New proxy assigned successfully",
		"miner_id":        minerID,
		"session_id":      "sess-new-789",
		"proxy_host":      "brd.superproxy.io",
		"proxy_port":      22225,
		"proxy_username":  "brd-customer-new",
		"country":         "US",
		"assigned_at":     time.Now(),
		"expires_at":      time.Now().Add(10 * time.Minute),
		"status":          "active",
	})
}

// ==================== 兼容旧接口 (标记为废弃) ====================

// ListProxies returns list of proxies (deprecated, use GetTrafficQuota)
func (h *Handler) ListProxies(c *gin.Context) {
	// Redirect to new traffic quota API
	h.GetTrafficQuota(c)
}

// AddProxy adds a new proxy (deprecated, use SubscribeTrafficPlan)
func (h *Handler) AddProxy(c *gin.Context) {
	// Redirect to subscribe plan
	h.SubscribeTrafficPlan(c)
}

// ReleaseProxy releases a proxy (deprecated, now automatic)
func (h *Handler) ReleaseProxy(c *gin.Context) {
	proxyID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "Proxy released",
		"proxy_id": proxyID,
		"note": "This endpoint is deprecated. Proxy assignment is now automatic.",
	})
}

// ==================== 流量使用上报接口 ====================

// ReportTrafficUsage reports traffic usage from proxy gateway
func (h *Handler) ReportTrafficUsage(c *gin.Context) {
	var req proxy.ProxyTrafficUsage
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Record usage via trafficManager
	c.JSON(http.StatusCreated, gin.H{
		"message":      "Traffic usage recorded",
		"usage_id":     req.ID,
		"miner_id":     req.MinerID,
		"total_gb":     req.TotalGB,
		"recorded_at":  time.Now(),
	})
}
