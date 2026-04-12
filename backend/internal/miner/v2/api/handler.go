// Package api provides HTTP handlers for miner v2
package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"gaas-platform/backend/internal/miner/v2/account"
	"gaas-platform/backend/internal/miner/v2/deployment"
	"gaas-platform/backend/internal/miner/v2/pricing"
	"gaas-platform/backend/internal/miner/v2/proxy"
	"gaas-platform/backend/internal/miner/v2/reward"

	"github.com/gin-gonic/gin"
)

// MinerPodManagerInterface defines the interface for miner pod management
type MinerPodManagerInterface interface {
	CreateMinerPod(ctx context.Context, config *deployment.MinerPodConfig) error
	DeleteMinerPod(ctx context.Context, minerID string) error
	GetMinerPodStatus(ctx context.Context, minerID string) (*deployment.MinerPodStatus, error)
}

// Handler provides HTTP handlers for miner v2
type Handler struct {
	accountManager *account.Manager
	pricingEngine  *pricing.Engine
	proxyPool      *proxy.Pool
	rewardService  *reward.Service
	minerPodMgr    MinerPodManagerInterface
}

// NewHandler creates a new handler
func NewHandler(am *account.Manager, pe *pricing.Engine, pp *proxy.Pool, rs *reward.Service, mpm MinerPodManagerInterface) *Handler {
	return &Handler{
		accountManager: am,
		pricingEngine:  pe,
		proxyPool:      pp,
		rewardService:  rs,
		minerPodMgr:    mpm,
	}
}

// RegisterRoutes registers routes for miner v2
func RegisterRoutes(router *gin.RouterGroup, h *Handler) {
	// Miner management (prefix: /api/v1/miner)
	miner := router.Group("/v1/miner")
	{
		// Registration
		miner.POST("/register", h.RegisterMiner)
		miner.GET("/profile", h.GetMinerProfile)
		miner.PUT("/settings", h.UpdateMinerSettings)

		// Account management
		miner.GET("/accounts", h.ListAccounts)
		miner.POST("/accounts", h.AddAccount)
		miner.GET("/accounts/:id", h.GetAccount)
		miner.PUT("/accounts/:id", h.UpdateAccount)
		miner.DELETE("/accounts/:id", h.RemoveAccount)
		miner.POST("/accounts/:id/test", h.TestAccount)
		miner.GET("/accounts/:id/health", h.GetAccountHealth)

		// Pricing
		miner.GET("/pricing", h.GetPricing)
		miner.PUT("/pricing", h.UpdatePricing)
		miner.POST("/pricing/timeslots", h.AddTimeslot)

		// Rewards
		miner.GET("/rewards", h.GetRewards)
		miner.GET("/rewards/history", h.GetRewardsHistory)
		miner.GET("/rewards/locked", h.GetLockedRewards)
		miner.GET("/rewards/available", h.GetAvailableRewards)

		// Proxy
		miner.GET("/proxies", h.ListProxies)
		miner.POST("/proxies", h.AddProxy)
		miner.DELETE("/proxies/:id", h.ReleaseProxy)

		// Subscription
		miner.GET("/subscription", h.GetSubscription)
		miner.POST("/subscription", h.CreateSubscription)

		// Miner Pod Management
		miner.POST("/pods", h.CreateMinerPod)
		miner.GET("/pods", h.ListMinerPods)
		miner.GET("/pods/:id", h.GetMinerPod)
		miner.DELETE("/pods/:id", h.DeleteMinerPod)
		miner.GET("/pods/:id/status", h.GetMinerPodStatus)
		miner.POST("/pods/:id/scale", h.ScaleMinerPod)
	}
}

// RegisterMiner handles miner registration
func (h *Handler) RegisterMiner(c *gin.Context) {
	var req MinerRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Implement miner registration logic
	c.JSON(http.StatusCreated, MinerResponse{
		ID:                  "miner-" + generateID(),
		UserID:              req.UserID,
		Mode:                req.Mode,
		Status:              "active",
		SubscriptionStatus:  "active",
		CreatedAt:           time.Now(),
	})
}

// GetMinerProfile returns miner profile
func (h *Handler) GetMinerProfile(c *gin.Context) {
	// TODO: Implement profile retrieval
	c.JSON(http.StatusOK, MinerResponse{})
}

// UpdateMinerSettings updates miner settings
func (h *Handler) UpdateMinerSettings(c *gin.Context) {
	var req MinerSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "settings updated"})
}

// ListAccounts returns the list of miner accounts
func (h *Handler) ListAccounts(c *gin.Context) {
	minerID := c.GetString("miner_id")
	accounts, err := h.accountManager.ListAccounts(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"accounts": accounts})
}

// AddAccount adds a new miner account
func (h *Handler) AddAccount(c *gin.Context) {
	var req AddAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := h.accountManager.AddAccount(&account.AddAccountInput{
		MinerID:      c.GetString("miner_id"),
		Provider:     req.Provider,
		AccountType:  req.AccountType,
		EncryptedKey: req.EncryptedKey,
		APIEndpoint: req.APIEndpoint,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount returns account details
func (h *Handler) GetAccount(c *gin.Context) {
	accountID := c.Param("id")

	acc, err := h.accountManager.GetAccountByID(c.Request.Context(), accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	c.JSON(http.StatusOK, acc)
}

// UpdateAccount updates an account
func (h *Handler) UpdateAccount(c *gin.Context) {
	accountID := c.Param("id")

	var req UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.accountManager.UpdateAccount(accountID, req.toMap()); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "account updated"})
}

// RemoveAccount removes a miner account
func (h *Handler) RemoveAccount(c *gin.Context) {
	accountID := c.Param("id")

	if err := h.accountManager.RemoveAccount(accountID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "account removed"})
}

// TestAccount manually tests an account
func (h *Handler) TestAccount(c *gin.Context) {
	accountID := c.Param("id")

	result, err := h.accountManager.TestAccount(accountID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "result": result})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": result})
}

// GetAccountHealth returns account health status
func (h *Handler) GetAccountHealth(c *gin.Context) {
	accountID := c.Param("id")

	health, err := h.accountManager.GetAccountHealth(accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	c.JSON(http.StatusOK, health)
}

// GetPricing returns pricing strategy
func (h *Handler) GetPricing(c *gin.Context) {
	minerID := c.GetString("miner_id")

	strategy, err := h.pricingEngine.GetStrategy(minerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no pricing strategy found"})
		return
	}

	c.JSON(http.StatusOK, strategy)
}

// UpdatePricing updates pricing strategy
func (h *Handler) UpdatePricing(c *gin.Context) {
	minerID := c.GetString("miner_id")

	var req UpdatePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pricingEngine.UpdateStrategy(minerID, req.BaseDiscount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "pricing updated"})
}

// AddTimeslot adds a time slot price
func (h *Handler) AddTimeslot(c *gin.Context) {
	var req AddTimeslotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pricingEngine.AddTimeslot(&pricing.Timeslot{
		StrategyID: req.StrategyID,
		StartHour:  req.StartHour,
		EndHour:    req.EndHour,
		Discount:   req.Discount,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "timeslot added"})
}

// GetRewards returns reward overview
func (h *Handler) GetRewards(c *gin.Context) {
	minerID := c.GetString("miner_id")

	overview, err := h.rewardService.GetRewardOverview(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, overview)
}

// GetRewardsHistory returns reward history
func (h *Handler) GetRewardsHistory(c *gin.Context) {
	minerID := c.GetString("miner_id")

	history, err := h.rewardService.GetRewardHistory(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"history": history})
}

// GetLockedRewards returns locked rewards
func (h *Handler) GetLockedRewards(c *gin.Context) {
	minerID := c.GetString("miner_id")

	locked, err := h.rewardService.GetLockedRewards(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"locked": locked})
}

// GetAvailableRewards returns available (unlocked) rewards
func (h *Handler) GetAvailableRewards(c *gin.Context) {
	minerID := c.GetString("miner_id")

	available, err := h.rewardService.GetAvailableRewards(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"available": available})
}

// ListProxies returns list of proxies
func (h *Handler) ListProxies(c *gin.Context) {
	minerID := c.GetString("miner_id")

	proxies, err := h.proxyPool.ListProxies(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"proxies": proxies})
}

// AddProxy adds a new proxy
func (h *Handler) AddProxy(c *gin.Context) {
	var req AddProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.proxyPool.AddProxy(&proxy.Proxy{
		MinerID:    c.GetString("miner_id"),
		ProxyType:  req.ProxyType,
		Host:       req.IPAddress,
		Domain:     req.Domain,
		Country:    req.Country,
		MonthlyFee: req.MonthlyFee,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// ReleaseProxy releases a proxy
func (h *Handler) ReleaseProxy(c *gin.Context) {
	proxyID := c.Param("id")

	if err := h.proxyPool.ReleaseProxy(proxyID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "proxy released"})
}

// GetSubscription returns subscription status
func (h *Handler) GetSubscription(c *gin.Context) {
	// TODO: Implement subscription status
	c.JSON(http.StatusOK, gin.H{
		"status": "active",
	})
}

// CreateSubscription creates a new subscription
func (h *Handler) CreateSubscription(c *gin.Context) {
	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Implement subscription creation
	c.JSON(http.StatusCreated, gin.H{"message": "subscription created"})
}

// CreateMinerPod creates a new miner pod
func (h *Handler) CreateMinerPod(c *gin.Context) {
	var req CreateMinerPodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.minerPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = req.MinerID
	}

	// Build provider configs
	var providers []deployment.ProviderConfig
	for _, p := range req.Providers {
		providers = append(providers, deployment.ProviderConfig{
			Name:      p.Name,
			Enabled:   p.Enabled,
			Models:    p.Models,
			APIKey:    p.APIKey,
			BaseURL:   p.BaseURL,
			RateLimit: p.RateLimit,
		})
	}

	config := &deployment.MinerPodConfig{
		MinerID:     minerID,
		UserID:      c.GetString("user_id"),
		Mode:        req.Mode,
		Providers:   providers,
		AutoScale:   req.AutoScale,
		MinReplicas: req.MinReplicas,
		MaxReplicas: req.MaxReplicas,
		Resources: deployment.PodResources{
			CPURequest:    req.Resources.CPURequest,
			CPULimit:      req.Resources.CPULimit,
			MemoryRequest: req.Resources.MemoryRequest,
			MemoryLimit:   req.Resources.MemoryLimit,
		},
	}

	if err := h.minerPodMgr.CreateMinerPod(c.Request.Context(), config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "miner pod created successfully",
		"miner_id":  minerID,
		"namespace": "gaas-miners",
	})
}

// ListMinerPods lists all miner pods for the current miner
func (h *Handler) ListMinerPods(c *gin.Context) {
	// TODO: Implement listing miner pods
	c.JSON(http.StatusOK, gin.H{"pods": []interface{}{}})
}

// GetMinerPod gets details of a specific miner pod
func (h *Handler) GetMinerPod(c *gin.Context) {
	podID := c.Param("id")
	// TODO: Implement getting miner pod details
	c.JSON(http.StatusOK, gin.H{"pod_id": podID})
}

// GetMinerPodStatus gets the status of a miner pod
func (h *Handler) GetMinerPodStatus(c *gin.Context) {
	podID := c.Param("id")

	if h.minerPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	status, err := h.minerPodMgr.GetMinerPodStatus(c.Request.Context(), podID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// DeleteMinerPod deletes a miner pod
func (h *Handler) DeleteMinerPod(c *gin.Context) {
	podID := c.Param("id")

	if h.minerPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	if err := h.minerPodMgr.DeleteMinerPod(c.Request.Context(), podID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "miner pod deleted successfully"})
}

// ScaleMinerPod scales a miner pod
func (h *Handler) ScaleMinerPod(c *gin.Context) {
	podID := c.Param("id")

	var req ScaleMinerPodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Implement scaling miner pod
	c.JSON(http.StatusOK, gin.H{
		"message":   "miner pod scaled",
		"pod_id":    podID,
		"replicas":  req.Replicas,
	})
}

// Request/Response types

type MinerRegisterRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Mode   string `json:"mode" binding:"required"` // arm/k8s
}

type MinerSettingsRequest struct {
	Settings map[string]interface{} `json:"settings"`
}

type MinerResponse struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Mode               string    `json:"mode"`
	Status             string    `json:"status"`
	SubscriptionStatus string    `json:"subscription_status"`
	SubscriptionEnd    time.Time `json:"subscription_end,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type AddAccountRequest struct {
	Provider     string `json:"provider" binding:"required"`      // claude/openai/gemini
	AccountType  string `json:"account_type" binding:"required"`  // pro/plus/team
	EncryptedKey string `json:"encrypted_key" binding:"required"`
	APIEndpoint  string `json:"api_endpoint"`
}

type UpdateAccountRequest struct {
	Status         string  `json:"status,omitempty"`
	MaxConcurrency int     `json:"max_concurrency,omitempty"`
	BasePrice      float64 `json:"base_price,omitempty"`
}

func (r *UpdateAccountRequest) toMap() map[string]interface{} {
	m := make(map[string]interface{})
	if r.Status != "" {
		m["status"] = r.Status
	}
	if r.MaxConcurrency > 0 {
		m["max_concurrency"] = r.MaxConcurrency
	}
	if r.BasePrice > 0 {
		m["base_price"] = r.BasePrice
	}
	return m
}

type UpdatePricingRequest struct {
	BaseDiscount float64 `json:"base_discount" binding:"required"` // 0.01-0.99
}

type AddTimeslotRequest struct {
	StrategyID string  `json:"strategy_id" binding:"required"`
	StartHour  int     `json:"start_hour" binding:"required"`  // 0-23
	EndHour    int     `json:"end_hour" binding:"required"`     // 1-24
	Discount   float64 `json:"discount" binding:"required"`    // 0.01-0.99
}

type AddProxyRequest struct {
	ProxyType string `json:"proxy_type" binding:"required"` // residential/platform
	IPAddress string `json:"ip_address"`
	Domain    string `json:"domain"`
	Country   string `json:"country"`
	MonthlyFee int64  `json:"monthly_fee" binding:"required"`
}

type CreateSubscriptionRequest struct {
	PlanID string `json:"plan_id" binding:"required"`
}

type CreateMinerPodRequest struct {
	MinerID     string                   `json:"miner_id"`
	Mode        string                   `json:"mode" binding:"required"` // cliproxy
	Providers   []ProviderConfigRequest  `json:"providers" binding:"required"`
	AutoScale   bool                     `json:"auto_scale"`
	MinReplicas int32                    `json:"min_replicas"`
	MaxReplicas int32                    `json:"max_replicas"`
	Resources   PodResourcesRequest      `json:"resources"`
}

type ProviderConfigRequest struct {
	Name      string   `json:"name" binding:"required"`
	Enabled   bool     `json:"enabled"`
	Models    []string `json:"models"`
	APIKey    string   `json:"api_key"`
	BaseURL   string   `json:"base_url"`
	RateLimit int      `json:"rate_limit"`
}

type PodResourcesRequest struct {
	CPURequest    string `json:"cpu_request"`
	CPULimit      string `json:"cpu_limit"`
	MemoryRequest string `json:"memory_request"`
	MemoryLimit   string `json:"memory_limit"`
}

type ScaleMinerPodRequest struct {
	Replicas int32 `json:"replicas" binding:"required"`
}

// Helper functions
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
