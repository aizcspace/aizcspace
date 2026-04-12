// Package api provides HTTP handlers for miner entry validation
package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// EntryHandler handles miner entry validation APIs
type EntryHandler struct {
	db         *gorm.DB
	middleware *SubscriptionCheckMiddleware
}

// NewEntryHandler creates a new entry handler
func NewEntryHandler(db *gorm.DB, middleware *SubscriptionCheckMiddleware) *EntryHandler {
	return &EntryHandler{
		db:         db,
		middleware: middleware,
	}
}

// CheckEntryRequest represents request to check entry
type CheckEntryRequest struct {
	FeatureName string `json:"feature_name" binding:"required"` // e.g., "miner_center", "miner_settings"
}

// CheckEntryResponse represents response for entry check
type CheckEntryResponse struct {
	Allowed            bool    `json:"allowed"`
	HasSubscription    bool    `json:"has_subscription"`
	HasActivePod       bool    `json:"has_active_pod"`
	HasTrafficQuota    bool    `json:"has_traffic_quota"`
	RedirectURL        string  `json:"redirect_url,omitempty"`
	Message            string  `json:"message,omitempty"`
	SubscriptionID     string  `json:"subscription_id,omitempty"`
	TrafficPlanID      string  `json:"traffic_plan_id,omitempty"`
	PlanName           string  `json:"plan_name,omitempty"`
	TotalTrafficGB     int64   `json:"total_traffic_gb,omitempty"`
	UsedTrafficGB      float64 `json:"used_traffic_gb,omitempty"`
	RemainingTrafficGB float64 `json:"remaining_traffic_gb,omitempty"`
	PodID              string  `json:"pod_id,omitempty"`
	PodStatus          string  `json:"pod_status,omitempty"`
}

// CheckEntry checks if user can enter the miner center
func (h *EntryHandler) CheckEntry(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	var req CheckEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Default to miner_center if not specified
		req.FeatureName = "miner_center"
	}

	// Get miner ID for user
	var miner struct {
		ID string `json:"id"`
	}
	if err := h.db.Table("miners").
		Where("user_id = ?", userID).
		First(&miner).Error; err != nil {
		// No miner registered
		c.JSON(http.StatusOK, CheckEntryResponse{
			Allowed:     false,
			RedirectURL: "/console/miner/onboarding",
			Message:     "请先注册成为矿工",
		})
		return
	}
	minerID := miner.ID

	// Check access
	result, err := h.middleware.CheckAccess(userID.(string), minerID, req.FeatureName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查失败"})
		return
	}

	// Build response
	response := CheckEntryResponse{
		Allowed:          result.Allowed,
		HasSubscription:  result.HasSubscription,
		HasActivePod:     result.HasActivePod,
		HasTrafficQuota:  result.HasTrafficQuota,
		RedirectURL:      result.RedirectURL,
		Message:          result.Message,
		SubscriptionID:   result.SubscriptionID,
		TrafficPlanID:    result.TrafficPlanID,
		RemainingTrafficGB: result.RemainingTrafficGB,
	}

	// Get detailed subscription info if available
	if result.HasSubscription {
		var subCheck MinerSubscriptionCheck
		if err := h.db.Where("miner_id = ?", minerID).First(&subCheck).Error; err == nil {
			response.PlanName = subCheck.PlanName
			response.TotalTrafficGB = subCheck.TotalTrafficGB
			response.UsedTrafficGB = subCheck.UsedTrafficGB
		}
	}

	// Get POD info if exists
	var pod struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := h.db.Table("miner_pods").
		Where("miner_id = ?", minerID).
		First(&pod).Error; err == nil {
		response.PodID = pod.ID
		response.PodStatus = pod.Status
	}

	c.JSON(http.StatusOK, response)
}

// GetEntryStatus gets the entry status for current user
func (h *EntryHandler) GetEntryStatus(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	// Get miner ID for user
	var miner struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	err := h.db.Table("miners").
		Where("user_id = ?", userID).
		First(&miner).Error

	if err != nil {
		// No miner registered
		c.JSON(http.StatusOK, gin.H{
			"has_miner":        false,
			"onboarding_url":   "/console/miner/onboarding",
			"message":          "请先注册成为矿工",
		})
		return
	}

	minerID := miner.ID

	// Get subscription check
	var subCheck MinerSubscriptionCheck
	subErr := h.db.Where("miner_id = ?", minerID).First(&subCheck).Error

	// Get POD info
	var pod struct {
		ID                string  `json:"id"`
		Status            string  `json:"status"`
		CPURequest        string  `json:"cpu_request"`
		CPULimit          string  `json:"cpu_limit"`
		MemoryRequest     string  `json:"memory_request"`
		MemoryLimit       string  `json:"memory_limit"`
		ProxyEnabled      bool    `json:"proxy_enabled"`
		TotalCostPerHour  int64   `json:"total_cost_per_hour"`
	}
	podErr := h.db.Table("miner_pods").
		Where("miner_id = ?", minerID).
		First(&pod).Error

	// Build status response
	status := gin.H{
		"has_miner":         true,
		"miner_id":          minerID,
		"miner_status":      miner.Status,
		"has_subscription":  subErr == nil && subCheck.HasSubscription,
		"has_active_pod":    podErr == nil && pod.Status == "running",
		"has_pending_pod":   podErr == nil && pod.Status == "pending",
	}

	if subErr == nil {
		status["subscription"] = gin.H{
			"id":                  subCheck.SubscriptionID,
			"plan_id":             subCheck.TrafficPlanID,
			"plan_name":           subCheck.PlanName,
			"total_traffic_gb":    subCheck.TotalTrafficGB,
			"used_traffic_gb":     subCheck.UsedTrafficGB,
			"remaining_traffic_gb": subCheck.RemainingTrafficGB,
			"expires_at":          subCheck.ExpiresAt,
		}
	}

	if podErr == nil {
		status["pod"] = gin.H{
			"id":                pod.ID,
			"status":            pod.Status,
			"cpu_request":       pod.CPURequest,
			"cpu_limit":         pod.CPULimit,
			"memory_request":    pod.MemoryRequest,
			"memory_limit":      pod.MemoryLimit,
			"proxy_enabled":     pod.ProxyEnabled,
			"total_cost_per_hour": pod.TotalCostPerHour,
		}
	}

	// Determine entry URLs based on status
	if subErr != nil || !subCheck.HasSubscription {
		status["required_action"] = "subscribe"
		status["action_url"] = "/console/miner/subscription-required"
	} else if podErr != nil {
		status["required_action"] = "create_pod"
		status["action_url"] = "/console/miner/create-pod"
	} else if pod.Status != "running" {
		status["required_action"] = "start_pod"
		status["action_url"] = "/console/miner/pods"
	} else {
		status["required_action"] = "none"
		status["miner_center_url"] = "/console/miner"
	}

	c.JSON(http.StatusOK, status)
}

// CreateOnboarding handles miner registration
func (h *EntryHandler) CreateOnboarding(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	var req struct {
		Mode string `json:"mode" binding:"required,oneof=arm k8s"` // arm or k8s
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if miner already exists
	var existing struct {
		ID string `json:"id"`
	}
	if err := h.db.Table("miners").
		Where("user_id = ?", userID).
		First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error":    "矿工已存在",
			"miner_id": existing.ID,
		})
		return
	}

	// Create miner record
	minerID := generateMinerID()
	now := time.Now().Unix()

	miner := map[string]interface{}{
		"id":                   minerID,
		"user_id":              userID.(string),
		"mode":                 req.Mode,
		"status":               "active",
		"subscription_status":  "inactive",
		"created_at":           now,
		"updated_at":           now,
	}

	if err := h.db.Table("miners").Create(&miner).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建矿工失败"})
		return
	}

	// Create initial subscription check record
	subCheck := MinerSubscriptionCheck{
		ID:              generateCheckID(),
		MinerID:         minerID,
		UserID:          userID.(string),
		HasSubscription: false,
		LastCheckedAt:   now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	h.db.Create(&subCheck)

	c.JSON(http.StatusCreated, gin.H{
		"message":  "矿工注册成功",
		"miner_id": minerID,
		"mode":     req.Mode,
		"next_step": "/console/miner/subscription-required",
	})
}

// RequireSubscription creates a subscription for a miner
func (h *EntryHandler) RequireSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	// Get miner ID
	var miner struct {
		ID string `json:"id"`
	}
	if err := h.db.Table("miners").
		Where("user_id = ?", userID).
		First(&miner).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "矿工不存在"})
		return
	}
	minerID := miner.ID

	var req struct {
		PlanID        string `json:"plan_id" binding:"required"`
		BillingCycle  string `json:"billing_cycle" binding:"required,oneof=monthly yearly"`
		WalletAddress string `json:"wallet_address" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get plan details
	var plan struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		MonthlyFee          int64  `json:"monthly_fee"`
		IncludedTrafficGB   int64  `json:"included_traffic_gb"`
		OveragePricePerGB   int64  `json:"overage_price_per_gb"`
		MaxConcurrentIPs    int    `json:"max_concurrent_ips"`
	}
	if err := h.db.Table("proxy_traffic_plans").
		Where("id = ?", req.PlanID).
		First(&plan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "套餐不存在"})
		return
	}

	now := time.Now()
	nowUnix := now.Unix()

	// Calculate billing dates
	nextBillingDate := now.AddDate(0, 1, 0)
	if req.BillingCycle == "yearly" {
		nextBillingDate = now.AddDate(1, 0, 0)
	}

	// Create subscription
	subscriptionID := generateSubscriptionID()
	monthlyFee := plan.MonthlyFee
	if req.BillingCycle == "yearly" {
		monthlyFee = plan.MonthlyFee * 12 * 90 / 100 // 10% discount for yearly
	}

	subscription := map[string]interface{}{
		"id":                   subscriptionID,
		"miner_id":             minerID,
		"plan_id":              req.PlanID,
		"status":               "active",
		"billing_cycle":        req.BillingCycle,
		"start_date":           nowUnix,
		"next_billing_date":    nextBillingDate.Unix(),
		"monthly_fee":          monthlyFee,
		"included_traffic_gb":  plan.IncludedTrafficGB,
		"used_traffic_gb":      0,
		"wallet_address":       req.WalletAddress,
		"auto_deduct_enabled":  true,
		"created_at":           nowUnix,
		"updated_at":           nowUnix,
	}

	if err := h.db.Table("subscriptions").Create(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建订阅失败"})
		return
	}

	// Update subscription check
	periodEnd := now.AddDate(0, 1, 0)
	if req.BillingCycle == "yearly" {
		periodEnd = now.AddDate(1, 0, 0)
	}
	periodEndUnix := periodEnd.Unix()

	h.db.Table("miner_subscription_checks").
		Where("miner_id = ?", minerID).
		Updates(map[string]interface{}{
			"has_subscription":     true,
			"subscription_id":      subscriptionID,
			"traffic_plan_id":      req.PlanID,
			"plan_name":            plan.Name,
			"total_traffic_gb":     plan.IncludedTrafficGB,
			"used_traffic_gb":      0,
			"remaining_traffic_gb": plan.IncludedTrafficGB,
			"last_checked_at":      nowUnix,
			"expires_at":           periodEndUnix,
			"updated_at":           nowUnix,
		})

	// Update miner status
	h.db.Table("miners").
		Where("id = ?", minerID).
		Updates(map[string]interface{}{
			"subscription_status": "active",
			"updated_at":          nowUnix,
		})

	c.JSON(http.StatusCreated, gin.H{
		"message":         "订阅成功",
		"subscription_id": subscriptionID,
		"plan":            plan,
		"billing_cycle":   req.BillingCycle,
		"next_billing_date": nextBillingDate.Unix(),
		"next_step":       "/console/miner/create-pod",
	})
}

func generateMinerID() string {
	return "miner-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func generateCheckID() string {
	return "chk-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func generateSubscriptionID() string {
	return "sub-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
