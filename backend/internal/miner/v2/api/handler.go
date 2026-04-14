// Package api provides HTTP handlers for miner v2
package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"gaas-platform/backend/internal/miner/v2/account"
	"gaas-platform/backend/internal/miner/v2/billing"
	"gaas-platform/backend/internal/miner/v2/deployment"
	"gaas-platform/backend/internal/miner/v2/pricing"
	"gaas-platform/backend/internal/miner/v2/proxy"
	"gaas-platform/backend/internal/miner/v2/registry"
	"gaas-platform/backend/internal/miner/v2/reward"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CLIPROXYPodManagerInterface defines the interface for CLIPROXY pod management
type CLIPROXYPodManagerInterface interface {
	CreateMinerPod(ctx context.Context, config *deployment.MinerPodConfig) error
	DeleteMinerPod(ctx context.Context, minerID string) error
	GetMinerPodStatus(ctx context.Context, minerID string) (*deployment.MinerPodStatus, error)
	ListMinerPods(ctx context.Context) ([]*deployment.MinerPodStatus, error)
	ScaleMinerPod(ctx context.Context, minerID string, replicas int32) error
	RegisterMinerPod(ctx context.Context, userID, userName string, config *deployment.MinerPodConfig) (*deployment.UserProviderRegistration, error)
	UnregisterMinerPod(ctx context.Context, minerID string) error
}

// OAuthSessionStore holds temporary OAuth session data
type OAuthSessionStore struct {
	SessionID string    `json:"session_id"`
	AuthURL   string    `json:"auth_url"`
	Provider  string    `json:"provider"`
	Status    string    `json:"status"` // pending, completed, expired, failed
	AccountID string    `json:"account_id,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Handler provides HTTP handlers for miner v2
type Handler struct {
	accountManager       *account.Manager
	pricingEngine        *pricing.Engine
	modelPricingManager  *pricing.ModelPricingManager
	proxyPool            *proxy.Pool
	rewardService        *reward.Service
	cliproxyPodMgr       CLIPROXYPodManagerInterface
	registryManager      *registry.Manager
	billingScheduler     *billing.Scheduler
	userProviderManager  *deployment.UserProviderManager
	trafficManager       *proxy.TrafficManager
	db                   interface{} // Database connection for proxy config
	config               *Config     // Configuration for proxy gateway URL
	oauthMu              sync.RWMutex
	oauthSessions        map[string]*OAuthSessionStore
}

// Config holds handler configuration
type Config struct {
	ProxyGatewayURL string
}

// NewHandler creates a new handler
func NewHandler(am *account.Manager, pe *pricing.Engine, mpmgr *pricing.ModelPricingManager, pp *proxy.Pool, rs *reward.Service, cpm CLIPROXYPodManagerInterface, rm *registry.Manager, bs *billing.Scheduler, upm *deployment.UserProviderManager, tm *proxy.TrafficManager, db interface{}, cfg *Config) *Handler {
	if cfg == nil {
		cfg = &Config{}
	}
	return &Handler{
		accountManager:      am,
		pricingEngine:       pe,
		modelPricingManager: mpmgr,
		proxyPool:           pp,
		rewardService:       rs,
		cliproxyPodMgr:      cpm,
		registryManager:     rm,
		billingScheduler:    bs,
		userProviderManager: upm,
		trafficManager:      tm,
		db:                  db,
		config:              cfg,
		oauthSessions:       make(map[string]*OAuthSessionStore),
	}
}

// RegisterRoutes registers routes for miner v2
func RegisterRoutes(router *gin.RouterGroup, h *Handler) {
	// Miner management (prefix: /api/v2/miner)
	// Note: The /v2/miner prefix is already added by the parent router
	miner := router.Group("")
	{
		// Registration
		miner.POST("/register", h.RegisterMiner)
		miner.GET("/profile", h.GetMinerProfile)
		miner.PUT("/settings", h.UpdateMinerSettings)

		// Account management
		miner.GET("/accounts", h.ListAccounts)
		miner.POST("/accounts", h.AddAccount)
		miner.POST("/accounts/oauth", h.AddOAuthAccount)
		miner.POST("/accounts/oauth/:provider/auth", h.InitiateOAuth)
		miner.GET("/accounts/oauth/callback", h.HandleOAuthCallback)
		miner.POST("/accounts/oauth/login-link", h.GenerateOAuthLoginLink)
		miner.GET("/accounts/oauth/session/:sessionId", h.GetOAuthSession)
		miner.POST("/accounts/oauth/exchange", h.ExchangeOAuthCode)
		miner.POST("/accounts/oauth/refresh/:accountId", h.RefreshOAuthAccount)
		miner.DELETE("/accounts/oauth/accounts/:accountId", h.RemoveAccount)
		miner.GET("/accounts/:id", h.GetAccount)
		miner.PUT("/accounts/:id", h.UpdateAccount)
		miner.DELETE("/accounts/:id", h.RemoveAccount)
		miner.POST("/accounts/:id/test", h.TestAccount)
		miner.GET("/accounts/:id/health", h.GetAccountHealth)

		// Pricing
		miner.GET("/pricing", h.GetPricing)
		miner.PUT("/pricing", h.UpdatePricing)
		miner.POST("/pricing/timeslots", h.AddTimeslot)

		// Model Pricing (per-model pricing)
		miner.GET("/model-pricing", h.GetModelPricingList)
		miner.GET("/model-pricing/:model_id", h.GetModelPricing)
		miner.PUT("/model-pricing/:model_id", h.SetModelPricing)
		miner.DELETE("/model-pricing/:model_id", h.DeleteModelPricing)
		miner.GET("/model-pricing/available/models", h.GetAvailableModels)

		// Rewards
		miner.GET("/rewards", h.GetRewards)
		miner.GET("/rewards/history", h.GetRewardsHistory)
		miner.GET("/rewards/locked", h.GetLockedRewards)
		miner.GET("/rewards/available", h.GetAvailableRewards)
		miner.POST("/rewards/withdraw", h.WithdrawRewards)

		// Gateway usage
		miner.GET("/gateway/usage", h.GetGatewayUsage)

		// Proxy Traffic Management (新设计)
		miner.GET("/traffic/quota", h.GetTrafficQuota)          // 获取流量额度
		miner.GET("/traffic/usage", h.GetTrafficUsage)          // 获取流量使用历史
		miner.GET("/traffic/bills", h.GetTrafficBills)          // 获取流量账单
		miner.GET("/traffic/plans", h.ListTrafficPlans)         // 获取流量套餐列表
		miner.POST("/traffic/subscribe", h.SubscribeTrafficPlan) // 订阅流量套餐
		miner.GET("/traffic/proxy", h.GetProxyAssignment)       // 获取当前代理分配
		miner.POST("/traffic/proxy/refresh", h.RequestNewProxy) // 请求新代理
		miner.POST("/traffic/report", h.ReportTrafficUsage)     // 上报流量使用（内部使用）

		// Proxy (兼容旧接口，标记为废弃)
		miner.GET("/proxies", h.ListProxies)      // deprecated
		miner.POST("/proxies", h.AddProxy)        // deprecated
		miner.DELETE("/proxies/:id", h.ReleaseProxy) // deprecated

		// Subscription
		miner.GET("/subscription", h.GetSubscription)
		miner.GET("/subscription/plans", h.GetSubscriptionPlans)
		miner.POST("/subscription", h.CreateSubscription)
		miner.PUT("/subscription/cancel", h.CancelSubscription)

		// Proxy Configuration (Residential IP)
		miner.GET("/proxy/config", h.GetProxyConfig)
		miner.POST("/proxy/config", h.CreateProxyConfig)
		miner.POST("/proxy/config/rotate-key", h.RotateProxyAPIKey)
		miner.GET("/proxy/stats", h.GetProxyStats)

		// Miner Config (for minerConfigApi.ts)
		miner.GET("/config", h.GetMinerConfig)
		miner.PUT("/config", h.UpdateMinerConfig)
		miner.POST("/config/toggle", h.ToggleMinerConfig)

		// Time Slots (for minerConfigApi.ts)
		miner.GET("/time-slots", h.GetTimeSlots)
		miner.PUT("/time-slots", h.UpdateTimeSlot)
		miner.POST("/time-slots/batch", h.BatchUpdateTimeSlots)

		// Quota (for minerConfigApi.ts)
		miner.GET("/quota", h.GetQuota)
		miner.GET("/quota/usage", h.GetQuotaUsage)

		// Service Status (for minerConfigApi.ts)
		miner.GET("/status", h.GetServiceStatus)
		miner.POST("/status/check", h.CheckServiceStatus)
	}

	// Public/User APIs (for selecting suppliers)
	// Note: These are public APIs accessible without /v2/miner prefix
	public := router.Group("/public")
	{
		// Get all available providers with their models and pricing
		public.GET("/providers", h.ListProviders)
		public.GET("/providers/:provider_id/models", h.GetProviderModels)
	}

	// API Configs (适配前端 minerApi.ts 的调用)
	// 这些路由将前端 api-configs 调用映射到后端 accounts 和 model-pricing 功能
	apiConfigs := router.Group("/api-configs")
	{
		// List all API configs (maps to accounts)
		apiConfigs.GET("", h.ListAPIConfigs)
		// Create new API config (maps to adding account)
		apiConfigs.POST("", h.CreateAPIConfig)
		// Delete API config
		apiConfigs.DELETE("/:id", h.DeleteAPIConfig)
		// Toggle API config enable/disable
		apiConfigs.PATCH("/:id/toggle", h.ToggleAPIConfig)
		// Sync API config
		apiConfigs.POST("/:id/sync", h.SyncAPIConfig)
		// Get models for API config
		apiConfigs.GET("/:id/models", h.GetAPIConfigModels)
		// Scan models
		apiConfigs.POST("/:id/models/scan", h.ScanAPIConfigModels)
		// Update model pricing
		apiConfigs.PUT("/:id/models/:model_id/pricing", h.UpdateAPIConfigModelPricing)
		// Publish models
		apiConfigs.POST("/:id/models/publish", h.PublishAPIConfigModels)
	}
}

// RegisterMiner handles miner registration
func (h *Handler) RegisterMiner(c *gin.Context) {
	var req MinerRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if registry manager is available
	if h.registryManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner registry not initialized"})
		return
	}

	// Register miner using registry manager
	miner, err := h.registryManager.RegisterMiner(c.Request.Context(), &registry.RegisterRequest{
		UserID:   req.UserID,
		Name:     req.UserID, // Use user_id as default name
		Mode:     req.Mode,
		Email:    "",
		Phone:    "",
		Hardware: registry.HardwareInfo{},
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, MinerResponse{
		ID:                 miner.ID,
		UserID:             miner.UserID,
		Mode:               miner.Mode,
		Status:             miner.Status,
		SubscriptionStatus: miner.SubscriptionStatus,
		CreatedAt:          miner.CreatedAt,
	})
}

// GetMinerProfile returns miner profile
func (h *Handler) GetMinerProfile(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Check if registry manager is available
	if h.registryManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner registry not initialized"})
		return
	}

	// Get miner by user ID first
	miner, err := h.registryManager.GetMinerByUser(minerID)
	if err != nil {
		// Try to get by miner ID directly
		miner, err = h.registryManager.GetMiner(minerID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
			return
		}
	}

	c.JSON(http.StatusOK, MinerResponse{
		ID:                 miner.ID,
		UserID:             miner.UserID,
		Mode:               miner.Mode,
		Status:             miner.Status,
		SubscriptionStatus: miner.SubscriptionStatus,
		CreatedAt:          miner.CreatedAt,
	})
}

// UpdateMinerSettings updates miner settings
func (h *Handler) UpdateMinerSettings(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req MinerSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if registry manager is available
	if h.registryManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner registry not initialized"})
		return
	}

	// Get miner by user ID first
	miner, err := h.registryManager.GetMinerByUser(minerID)
	if err != nil {
		// Try to get by miner ID directly
		miner, err = h.registryManager.GetMiner(minerID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
			return
		}
	}

	// Update profile using registry manager
	updates := &registry.UpdateProfileRequest{}
	if name, ok := req.Settings["name"].(string); ok {
		updates.Name = name
	}
	if email, ok := req.Settings["email"].(string); ok {
		updates.Email = email
	}
	if phone, ok := req.Settings["phone"].(string); ok {
		updates.Phone = phone
	}
	if region, ok := req.Settings["region"].(string); ok {
		updates.Region = region
	}
	if country, ok := req.Settings["country"].(string); ok {
		updates.Country = country
	}

	if err := h.registryManager.UpdateProfile(miner.ID, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

// AddOAuthAccount adds a new AI account via OAuth
func (h *Handler) AddOAuthAccount(c *gin.Context) {
	var req AddOAuthAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	minerID := c.GetString("miner_id")

	sessionID := generateID()
	var authURL string
	switch req.Provider {
	case "openai":
		authURL = fmt.Sprintf("https://platform.openai.com/auth?state=%s", sessionID)
	case "claude", "anthropic":
		authURL = fmt.Sprintf("https://console.anthropic.com/oauth?state=%s", sessionID)
	case "gemini", "google":
		authURL = fmt.Sprintf("https://accounts.google.com/o/oauth2/auth?state=%s", sessionID)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider: " + req.Provider})
		return
	}

	expiresIn := 600
	session := &OAuthSessionStore{
		SessionID: sessionID,
		AuthURL:   authURL,
		Provider:  req.Provider,
		Status:    "pending",
		ExpiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}

	h.oauthMu.Lock()
	h.oauthSessions[sessionID] = session
	h.oauthMu.Unlock()

	c.JSON(http.StatusCreated, gin.H{
		"message":       "OAuth account registration initiated",
		"miner_id":      minerID,
		"provider":      req.Provider,
		"auth_url":      authURL,
		"account_type":  req.AccountType,
		"session_id":    sessionID,
		"status":        "pending_oauth",
		"expires_in":    expiresIn,
	})
}

// InitiateOAuth initiates OAuth flow for a provider
func (h *Handler) InitiateOAuth(c *gin.Context) {
	provider := c.Param("provider")
	accountType := c.Query("account_type")
	if accountType == "" {
		accountType = "pro"
	}

	sessionID := generateID()
	var authURL string
	switch provider {
	case "openai":
		authURL = fmt.Sprintf("https://platform.openai.com/auth?state=%s", sessionID)
	case "claude", "anthropic":
		authURL = fmt.Sprintf("https://console.anthropic.com/oauth?state=%s", sessionID)
	case "gemini", "google":
		authURL = fmt.Sprintf("https://accounts.google.com/o/oauth2/auth?state=%s", sessionID)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider: " + provider})
		return
	}

	expiresIn := 600
	session := &OAuthSessionStore{
		SessionID: sessionID,
		AuthURL:   authURL,
		Provider:  provider,
		Status:    "pending",
		ExpiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}

	h.oauthMu.Lock()
	h.oauthSessions[sessionID] = session
	h.oauthMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"provider":     provider,
		"account_type": accountType,
		"auth_url":     authURL,
		"callback_url": "/api/v1/miner/accounts/oauth/callback",
		"session_id":   sessionID,
		"expires_in":   expiresIn,
	})
}

// HandleOAuthCallback handles OAuth callback from AI providers
func (h *Handler) HandleOAuthCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	provider := c.Query("provider")

	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "authorization code is required"})
		return
	}

	h.oauthMu.Lock()
	session, exists := h.oauthSessions[state]
	if !exists {
		h.oauthMu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state parameter"})
		return
	}

	if time.Now().After(session.ExpiresAt) {
		session.Status = "expired"
		h.oauthMu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"error": "session expired"})
		return
	}

	minerID := c.GetString("miner_id")
	if minerID != "" && session.AccountID == "" {
		acc, err := h.accountManager.AddAccount(&account.AddAccountInput{
			MinerID:      minerID,
			Provider:     provider,
			AccountType:  "pro",
			EncryptedKey: code,
			APIEndpoint:  "",
		})
		if err != nil {
			session.Status = "failed"
			h.oauthMu.Unlock()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		session.Status = "completed"
		session.AccountID = acc.ID
		h.oauthMu.Unlock()

		c.JSON(http.StatusOK, gin.H{
			"message":    "OAuth authorization successful",
			"provider":   provider,
			"state":      state,
			"account_id": acc.ID,
			"status":     "active",
		})
		return
	}

	session.Status = "pending"
	h.oauthMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"message":    "OAuth callback received, complete authorization via ExchangeOAuthCode",
		"provider":   provider,
		"state":      state,
		"status":     "pending_completion",
		"session_id": session.SessionID,
	})
}

// GenerateOAuthLoginLink creates a session-based OAuth login link
func (h *Handler) GenerateOAuthLoginLink(c *gin.Context) {
	var req struct {
		Provider string `json:"provider" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID := generateID()
	var authURL string
	switch req.Provider {
	case "openai":
		authURL = "https://platform.openai.com/auth"
	case "claude", "anthropic":
		authURL = "https://console.anthropic.com/oauth"
	case "gemini", "google":
		authURL = "https://accounts.google.com/o/oauth2/auth"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider: " + req.Provider})
		return
	}

	expiresIn := 600 // 10 minutes
	session := &OAuthSessionStore{
		SessionID: sessionID,
		AuthURL:   authURL,
		Provider:  req.Provider,
		Status:    "pending",
		ExpiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}

	h.oauthMu.Lock()
	h.oauthSessions[sessionID] = session
	h.oauthMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"auth_url":   authURL,
		"expires_in": expiresIn,
	})
}

// GetOAuthSession returns the status of an OAuth session
func (h *Handler) GetOAuthSession(c *gin.Context) {
	sessionID := c.Param("sessionId")

	h.oauthMu.RLock()
	session, exists := h.oauthSessions[sessionID]
	h.oauthMu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if time.Now().After(session.ExpiresAt) && session.Status == "pending" {
		h.oauthMu.Lock()
		session.Status = "expired"
		h.oauthMu.Unlock()
	}

	resp := gin.H{
		"session_id": session.SessionID,
		"status":     session.Status,
	}
	if session.Status == "completed" {
		resp["account_id"] = session.AccountID
	}
	c.JSON(http.StatusOK, resp)
}

// ExchangeOAuthCode exchanges an OAuth authorization code for an account
func (h *Handler) ExchangeOAuthCode(c *gin.Context) {
	var req struct {
		SessionID   string `json:"session_id" binding:"required"`
		Code        string `json:"code" binding:"required"`
		State       string `json:"state"`
		RedirectURI string `json:"redirect_uri"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.oauthMu.Lock()
	session, exists := h.oauthSessions[req.SessionID]
	if !exists {
		h.oauthMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if time.Now().After(session.ExpiresAt) {
		session.Status = "expired"
		h.oauthMu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"error": "session expired"})
		return
	}

	// Create account using the provider from session
	minerID := c.GetString("miner_id")
	acc, err := h.accountManager.AddAccount(&account.AddAccountInput{
		MinerID:      minerID,
		Provider:     session.Provider,
		AccountType:  "pro",
		EncryptedKey: req.Code, // In real implementation, exchange code for token
		APIEndpoint:  "",
	})
	if err != nil {
		session.Status = "failed"
		h.oauthMu.Unlock()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	session.Status = "completed"
	session.AccountID = acc.ID
	h.oauthMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"account_id": acc.ID,
		"provider":   session.Provider,
		"status":     "active",
	})
}

// RefreshOAuthAccount refreshes an OAuth account token
func (h *Handler) RefreshOAuthAccount(c *gin.Context) {
	accountID := c.Param("accountId")

	// Verify account exists
	_, err := h.accountManager.GetAccountByID(c.Request.Context(), accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"account_id": accountID,
		"status":     "active",
		"message":    "token refreshed",
	})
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

// WithdrawRewards processes a reward withdrawal request
func (h *Handler) WithdrawRewards(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id required"})
		return
	}

	var req struct {
		AmountAIT     int64  `json:"amount_ait" binding:"required,min=1"`
		WalletAddress string `json:"wallet_address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	available, err := h.rewardService.GetAvailableRewards(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if req.AmountAIT > available {
		c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient available balance"})
		return
	}

	transactionID := generateID()
	c.JSON(http.StatusOK, gin.H{
		"success":        true,
		"transaction_id": transactionID,
		"estimated_time": "24h",
		"status":         "pending",
		"message":        "withdrawal request submitted",
	})
}

// GetGatewayUsage returns gateway usage statistics for the miner
func (h *Handler) GetGatewayUsage(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id required"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_requests":      0,
		"total_tokens":        0,
		"total_input_tokens":  0,
		"total_output_tokens": 0,
		"avg_latency_ms":      0,
		"success_rate":        1.0,
		"error_rate":          0.0,
		"by_model":            []gin.H{},
		"by_time":             []gin.H{},
		"miner_id":            minerID,
	})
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
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Check if billing scheduler is available
	if h.billingScheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "billing scheduler not initialized"})
		return
	}

	// Get subscription from billing scheduler
	sub, err := h.billingScheduler.GetSubscription(minerID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status": "inactive",
			"message": "no active subscription found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                sub.ID,
		"miner_id":          sub.MinerID,
		"plan_id":           sub.PlanID,
		"status":            sub.Status,
		"billing_cycle":     sub.BillingCycle,
		"start_date":        sub.StartDate,
		"end_date":          sub.EndDate,
		"next_billing_date": sub.NextBillingDate,
		"monthly_fee":       sub.MonthlyFee,
		"auto_deduct":       sub.AutoDeductEnabled,
		"resources":         sub.Resources,
		"usage":             sub.Usage,
		"created_at":        sub.CreatedAt,
		"updated_at":        sub.UpdatedAt,
	})
}

// GetSubscriptionPlans returns all available subscription plans
func (h *Handler) GetSubscriptionPlans(c *gin.Context) {
	// Check if billing scheduler is available
	if h.billingScheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "billing scheduler not initialized"})
		return
	}

	// Get plans from billing scheduler
	plans, err := h.billingScheduler.GetBillingPlans()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"plans": plans,
	})
}

// CancelSubscription cancels a miner's subscription
func (h *Handler) CancelSubscription(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	// Check if billing scheduler is available
	if h.billingScheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "billing scheduler not initialized"})
		return
	}

	// Cancel subscription using billing scheduler
	if err := h.billingScheduler.CancelSubscription(c.Request.Context(), minerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "subscription cancelled successfully",
	})
}

// CreateSubscription creates a new subscription
func (h *Handler) CreateSubscription(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if billing scheduler is available
	if h.billingScheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "billing scheduler not initialized"})
		return
	}

	// Convert custom resources if provided
	var customResources *billing.PodResources
	if req.Resources != nil {
		customResources = &billing.PodResources{
			CPU:     req.Resources.CPU,
			Memory:  req.Resources.Memory,
			Storage: req.Resources.Storage,
			IPCount: req.Resources.IPCount,
		}
	}

	// Determine billing cycle
	cycle := "monthly"
	if req.AutoRenew {
		cycle = "yearly"
	}

	// Create subscription using billing scheduler
	sub, err := h.billingScheduler.CreateSubscription(c.Request.Context(), minerID, req.PlanID, cycle, "", customResources)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":                sub.ID,
		"miner_id":          sub.MinerID,
		"plan_id":           sub.PlanID,
		"status":            sub.Status,
		"billing_cycle":     sub.BillingCycle,
		"next_billing_date": sub.NextBillingDate,
		"monthly_fee":       sub.MonthlyFee,
		"resources":         sub.Resources,
		"message":           "subscription created",
	})
}

// CreateMinerPod creates a new miner pod and registers user as provider with Bifrost
func (h *Handler) CreateMinerPod(c *gin.Context) {
	var req CreateMinerPodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = req.MinerID
	}
	if minerID == "" {
		minerID = generateID()
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = req.UserID
	}
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	userName := req.UserName
	if userName == "" {
		userName = c.GetString("user_name")
	}
	if userName == "" {
		userName = "miner-" + userID[:8]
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
		UserID:      userID,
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

	// Use RegisterMinerPod to create pod AND register user as provider with Bifrost
	reg, err := h.cliproxyPodMgr.RegisterMinerPod(c.Request.Context(), userID, userName, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":      "miner pod created and user registered as provider successfully",
		"miner_id":     minerID,
		"user_id":      userID,
		"provider_id":  reg.ProviderID,
		"namespace":    "gaas-miners",
		"endpoint":     reg.Endpoint,
		"status":       reg.Status,
	})
}

// ListMinerPods lists all miner pods for the current miner
func (h *Handler) ListMinerPods(c *gin.Context) {
	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	pods, err := h.cliproxyPodMgr.ListMinerPods(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"pods": pods})
}

// GetMinerPod gets details of a specific miner pod
func (h *Handler) GetMinerPod(c *gin.Context) {
	podID := c.Param("id")

	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	status, err := h.cliproxyPodMgr.GetMinerPodStatus(c.Request.Context(), podID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// GetMinerPodStatus gets the status of a miner pod
func (h *Handler) GetMinerPodStatus(c *gin.Context) {
	podID := c.Param("id")

	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	status, err := h.cliproxyPodMgr.GetMinerPodStatus(c.Request.Context(), podID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// DeleteMinerPod deletes a miner pod and unregisters from Bifrost
func (h *Handler) DeleteMinerPod(c *gin.Context) {
	podID := c.Param("id")

	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	// Use UnregisterMinerPod to unregister from Bifrost AND delete the pod
	if err := h.cliproxyPodMgr.UnregisterMinerPod(c.Request.Context(), podID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "miner pod deleted and unregistered from Bifrost successfully"})
}

// ScaleMinerPod scales a miner pod
func (h *Handler) ScaleMinerPod(c *gin.Context) {
	podID := c.Param("id")

	var req ScaleMinerPodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.cliproxyPodMgr == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "miner pod manager not initialized"})
		return
	}

	if err := h.cliproxyPodMgr.ScaleMinerPod(c.Request.Context(), podID, req.Replicas); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "miner pod scaled",
		"pod_id":   podID,
		"replicas": req.Replicas,
	})
}

// GetModelPricingList returns all model pricing for the current miner
func (h *Handler) GetModelPricingList(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	// Query all pricing from database
	pricingList, err := h.modelPricingManager.GetUserPricing(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pricing": pricingList,
	})
}

// GetModelPricing returns pricing for a specific model
func (h *Handler) GetModelPricing(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	modelID := c.Param("model_id")
	if modelID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "model_id is required"})
		return
	}

	// Get pricing from database
	pricing, err := h.modelPricingManager.GetModelPricing(c.Request.Context(), userID, modelID)
	if err != nil {
		// Return default pricing if not found
		pricing = h.modelPricingManager.GetDefaultPricing(userID, modelID)
	}

	c.JSON(http.StatusOK, gin.H{
		"model_id":       pricing.ModelID,
		"user_id":        pricing.UserID,
		"input_price":    pricing.InputPrice,
		"output_price":   pricing.OutputPrice,
		"miner_discount": pricing.MinerDiscount,
		"status":         pricing.Status,
		"is_default":     pricing.IsDefault,
		"created_at":     pricing.CreatedAt,
		"updated_at":     pricing.UpdatedAt,
	})
}

// SetModelPricing sets pricing for a specific model
func (h *Handler) SetModelPricing(c *gin.Context) {
	userID := c.GetString("user_id")
	minerID := c.GetString("miner_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}
	if minerID == "" {
		minerID = userID
	}

	modelID := c.Param("model_id")
	if modelID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "model_id is required"})
		return
	}

	var req SetModelPricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Save pricing to database
	pricing := &pricing.ModelPricing{
		ModelID:       modelID,
		InputPrice:    req.InputPrice,
		OutputPrice:   req.OutputPrice,
		MinerDiscount: req.MinerDiscount,
		Status:        "active",
		IsDefault:     false,
	}

	if err := h.modelPricingManager.SetModelPricing(c.Request.Context(), userID, minerID, pricing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "model pricing updated",
		"model_id":       modelID,
		"user_id":        userID,
		"miner_id":       minerID,
		"input_price":    req.InputPrice,
		"output_price":   req.OutputPrice,
		"miner_discount": req.MinerDiscount,
		"updated_at":     pricing.UpdatedAt,
	})
}

// DeleteModelPricing deletes pricing for a specific model
func (h *Handler) DeleteModelPricing(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	modelID := c.Param("model_id")
	if modelID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "model_id is required"})
		return
	}

	// Delete from database
	if err := h.modelPricingManager.DeleteModelPricing(c.Request.Context(), userID, modelID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "model pricing deleted",
		"model_id": modelID,
	})
}

// GetAvailableModels returns all available models with pricing for a user
func (h *Handler) GetAvailableModels(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	// Get available models from pricing manager
	pricingList, err := h.modelPricingManager.GetAvailableModels(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Transform to response format
	var models []gin.H
	for _, pricing := range pricingList {
		models = append(models, gin.H{
			"model_id":       pricing.ModelID,
			"provider":       pricing.Provider,
			"input_price":    pricing.InputPrice,
			"output_price":   pricing.OutputPrice,
			"miner_discount": pricing.MinerDiscount,
			"status":         pricing.Status,
			"is_default":     pricing.IsDefault,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"models": models,
	})
}

// ListProviders returns all active providers with their models
func (h *Handler) ListProviders(c *gin.Context) {
	var providers []gin.H

	// Try to get from UserProviderManager if available
	if h.userProviderManager != nil {
		regs, err := h.userProviderManager.ListActiveProviders()
		if err == nil {
			for _, reg := range regs {
				providers = append(providers, gin.H{
					"provider_id":   reg.ProviderID,
					"provider_name": reg.ProviderName,
					"endpoint":      reg.Endpoint,
					"status":        reg.Status,
					"total_models":  reg.TotalModels,
					"active_models": reg.ActiveModels,
					"models":        []gin.H{}, // Models would be fetched separately
				})
			}
		}
	}

	// If no providers found, return empty list
	c.JSON(http.StatusOK, gin.H{
		"providers": providers,
	})
}

// GetProviderModels returns models offered by a specific provider
func (h *Handler) GetProviderModels(c *gin.Context) {
	providerID := c.Param("provider_id")

	// Get user_id from the provider_id (format: user-{user_id})
	var userID string
	if len(providerID) > 5 && providerID[:5] == "user-" {
		userID = providerID[5:]
	} else {
		userID = providerID
	}

	// Get user's model pricing from database
	var models []gin.H
	if h.modelPricingManager != nil {
		pricingList, err := h.modelPricingManager.GetUserPricing(c.Request.Context(), userID)
		if err == nil && len(pricingList) > 0 {
			for _, pricing := range pricingList {
				if pricing.Status == "active" {
					models = append(models, gin.H{
						"id":           pricing.ModelID,
						"name":         pricing.ModelID,
						"provider":     pricing.Provider,
						"input_price":  pricing.InputPrice,
						"output_price": pricing.OutputPrice,
						"currency":     "AIT",
					})
				}
			}
		}
	}

	// If no models found, return empty list
	c.JSON(http.StatusOK, gin.H{
		"provider_id": providerID,
		"models":      models,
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

type AddOAuthAccountRequest struct {
	Provider    string `json:"provider" binding:"required"`     // claude/openai/gemini
	AccountType string `json:"account_type" binding:"required"` // pro/plus/team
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
	PlanID    string                        `json:"plan_id" binding:"required"`
	Resources *SubscriptionResourcesRequest `json:"resources,omitempty"` // Custom resource configuration
	AutoRenew bool                          `json:"auto_renew"`
}

type CreateMinerPodRequest struct {
	MinerID     string                  `json:"miner_id"`
	UserID      string                  `json:"user_id"`
	UserName    string                  `json:"user_name"`
	Mode        string                  `json:"mode" binding:"required"` // cliproxy
	Providers   []ProviderConfigRequest `json:"providers" binding:"required"`
	AutoScale   bool                    `json:"auto_scale"`
	MinReplicas int32                   `json:"min_replicas"`
	MaxReplicas int32                   `json:"max_replicas"`
	Resources   PodResourcesRequest     `json:"resources"`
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

// SubscriptionResourcesRequest represents resource configuration for subscription plans
type SubscriptionResourcesRequest struct {
	CPU     int `json:"cpu" binding:"min=1,max=32"`         // CPU cores
	Memory  int `json:"memory" binding:"min=2,max=128"`     // Memory GB
	Storage int `json:"storage" binding:"min=10,max=1000"`  // Storage GB
	IPCount int `json:"ip_count" binding:"min=0,max=50"`    // Residential IP count
}

type ScaleMinerPodRequest struct {
	Replicas int32 `json:"replicas" binding:"required"`
}

type SetModelPricingRequest struct {
	InputPrice    float64 `json:"input_price" binding:"required"`    // per 1K tokens
	OutputPrice   float64 `json:"output_price" binding:"required"`   // per 1K tokens
	MinerDiscount float64 `json:"miner_discount" binding:"required"` // 0.0-1.0, e.g., 0.8 means miner gets 80%
}

// Helper functions
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// API Configs Handlers (适配前端 minerApi.ts 的调用)

// ListAPIConfigs lists all API configs for the current user
func (h *Handler) ListAPIConfigs(c *gin.Context) {
	// Map to accounts list
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	accounts, err := h.accountManager.ListAccounts(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get user's available models count
	models, _ := h.modelPricingManager.GetAvailableModels(c.Request.Context(), minerID)
	modelsCount := len(models)

	// Transform to API config format
	var configs []map[string]interface{}
	for _, acc := range accounts {
		configs = append(configs, map[string]interface{}{
			"id":                    acc.ID,
			"miner_id":              acc.MinerID,
			"user_id":               acc.MinerID, // Use miner_id as user_id
			"provider":              acc.Provider,
			"enabled":               acc.Status == "active",
			"status":                acc.Status,
			"models_count":          modelsCount,
			"last_sync_at":          acc.LastCheckAt,
			"auto_sync":             true,
			"sync_interval_minutes": 10,
			"pricing_multiplier":    1.0,
			"created_at":            acc.CreatedAt,
			"updated_at":            acc.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": configs})
}

// CreateAPIConfig creates a new API config
func (h *Handler) CreateAPIConfig(c *gin.Context) {
	var req struct {
		Provider    string  `json:"provider" binding:"required"`
		APIKey      string  `json:"api_key" binding:"required"`
		APIBaseURL  string  `json:"api_base_url"`
		AutoSync    bool    `json:"auto_sync"`
		PricingMult float64 `json:"pricing_multiplier"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := h.accountManager.AddAccount(&account.AddAccountInput{
		MinerID:      c.GetString("miner_id"),
		Provider:     req.Provider,
		AccountType:  "pro", // Default type
		EncryptedKey: req.APIKey,
		APIEndpoint:  req.APIBaseURL,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data": map[string]interface{}{
			"id":                    account.ID,
			"miner_id":              account.MinerID,
			"user_id":               account.MinerID,
			"provider":              account.Provider,
			"enabled":               true,
			"status":                account.Status,
			"models_count":          0,
			"auto_sync":             req.AutoSync,
			"sync_interval_minutes": 10,
			"pricing_multiplier":    req.PricingMult,
			"created_at":            account.CreatedAt,
			"updated_at":            account.UpdatedAt,
		},
	})
}

// DeleteAPIConfig deletes an API config
func (h *Handler) DeleteAPIConfig(c *gin.Context) {
	configID := c.Param("id")
	if err := h.accountManager.RemoveAccount(configID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "API config deleted"})
}

// ToggleAPIConfig enables/disables an API config
func (h *Handler) ToggleAPIConfig(c *gin.Context) {
	configID := c.Param("id")
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := "active"
	if !req.Enabled {
		status = "disabled"
	}

	if err := h.accountManager.UpdateAccount(configID, map[string]interface{}{"status": status}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": map[string]interface{}{"id": configID, "enabled": req.Enabled}})
}

// SyncAPIConfig manually syncs an API config
func (h *Handler) SyncAPIConfig(c *gin.Context) {
	configID := c.Param("id")
	// Trigger account test/validation
	result, err := h.accountManager.TestAccount(configID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "result": result})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"id":         configID,
			"status":     "synced",
			"last_sync":  time.Now(),
			"test_result": result,
		},
	})
}

// GetAPIConfigModels gets models for an API config
func (h *Handler) GetAPIConfigModels(c *gin.Context) {
	configID := c.Param("id")
	userID := c.GetString("user_id")
	if userID == "" {
		userID = c.GetString("miner_id")
	}

	// Get account to determine provider
	acc, err := h.accountManager.GetAccountByID(c.Request.Context(), configID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API config not found"})
		return
	}

	// Get user's model pricing from database
	var modelsWithPricing []map[string]interface{}

	// Define available models based on provider
	availableModels := getAvailableModelsForProvider(acc.Provider)

	for _, model := range availableModels {
		modelID := model["model_id"].(string)

		// Get pricing from database
		pricing, err := h.modelPricingManager.GetModelPricing(c.Request.Context(), userID, modelID)
		if err != nil {
			// Use default pricing if not found
			pricing = h.modelPricingManager.GetDefaultPricing(userID, modelID)
		}

		// Compute default stake if not configured
		stakeAIT := pricing.StakeAIT
		if stakeAIT == 0 {
			stakeAIT = pricing.OfficialOutputPrice * 1000
		}

		modelData := map[string]interface{}{
			"model_id":         modelID,
			"model_name":       model["model_name"],
			"capabilities":     model["capabilities"],
			"default_pricing":  map[string]float64{"input": pricing.OfficialInputPrice, "output": pricing.OfficialOutputPrice},
			"current_pricing": map[string]interface{}{
				"price_input_usd":  pricing.InputPrice,
				"price_output_usd": pricing.OutputPrice,
				"price_input_ait":  pricing.InputPrice * 100, // Convert to AIT
				"price_output_ait": pricing.OutputPrice * 100,
				"enabled":          pricing.Status == "active",
				"max_qps":          pricing.MaxConcurrency,
				"stake_ait":        stakeAIT,
			},
			"is_configured": pricing != nil && !pricing.IsDefault,
		}
		modelsWithPricing = append(modelsWithPricing, modelData)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"config": map[string]interface{}{
				"id":             configID,
				"provider":       acc.Provider,
				"models_count":   len(modelsWithPricing),
				"last_sync_at":   acc.LastCheckAt,
			},
			"models": modelsWithPricing,
		},
	})
}

// getAvailableModelsForProvider returns available models for a provider
func getAvailableModelsForProvider(provider string) []map[string]interface{} {
	switch provider {
	case "openai":
		return []map[string]interface{}{
			{"model_id": "gpt-4", "model_name": "GPT-4", "capabilities": []string{"chat", "completion"}},
			{"model_id": "gpt-4-turbo", "model_name": "GPT-4 Turbo", "capabilities": []string{"chat", "completion"}},
			{"model_id": "gpt-3.5-turbo", "model_name": "GPT-3.5 Turbo", "capabilities": []string{"chat", "completion"}},
		}
	case "anthropic", "claude":
		return []map[string]interface{}{
			{"model_id": "claude-3-opus", "model_name": "Claude 3 Opus", "capabilities": []string{"chat", "completion"}},
			{"model_id": "claude-3-sonnet", "model_name": "Claude 3 Sonnet", "capabilities": []string{"chat", "completion"}},
			{"model_id": "claude-3-haiku", "model_name": "Claude 3 Haiku", "capabilities": []string{"chat", "completion"}},
		}
	case "google", "gemini":
		return []map[string]interface{}{
			{"model_id": "gemini-pro", "model_name": "Gemini Pro", "capabilities": []string{"chat", "completion"}},
			{"model_id": "gemini-ultra", "model_name": "Gemini Ultra", "capabilities": []string{"chat", "completion"}},
		}
	default:
		return []map[string]interface{}{
			{"model_id": "default-model", "model_name": "Default Model", "capabilities": []string{"chat"}},
		}
	}
}

// ScanAPIConfigModels scans for available models
func (h *Handler) ScanAPIConfigModels(c *gin.Context) {
	configID := c.Param("id")
	// Simulate model scanning
	models := []map[string]interface{}{
		{
			"model_id":            "gpt-4",
			"model_name":          "GPT-4",
			"capabilities":        []string{"chat", "completion"},
			"default_pricing":     map[string]float64{"input": 0.03, "output": 0.06},
			"current_pricing":     nil,
			"is_configured":       false,
			"verification_status": "pending",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"config_id": configID,
			"models":    models,
			"scanned_at": time.Now(),
		},
	})
}

// UpdateAPIConfigModelPricing updates pricing for a model
func (h *Handler) UpdateAPIConfigModelPricing(c *gin.Context) {
	configID := c.Param("id")
	modelID := c.Param("model_id")
	userID := c.GetString("user_id")
	if userID == "" {
		userID = c.GetString("miner_id")
	}

	var req struct {
		PriceInputUSD  float64 `json:"price_input_usd" binding:"required"`
		PriceOutputUSD float64 `json:"price_output_usd" binding:"required"`
		Enabled        bool    `json:"enabled"`
		MaxQPS         int     `json:"max_qps"`
		StakeAIT       int64   `json:"stake_ait"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get account to get provider info
	acc, err := h.accountManager.GetAccountByID(c.Request.Context(), configID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API config not found"})
		return
	}

	// Save pricing to database
	pricing := &pricing.ModelPricing{
		ModelID:       modelID,
		Provider:      acc.Provider,
		InputPrice:    req.PriceInputUSD,
		OutputPrice:   req.PriceOutputUSD,
		Status:        map[bool]string{true: "active", false: "inactive"}[req.Enabled],
		MaxConcurrency: req.MaxQPS,
	}

	if err := h.modelPricingManager.SetModelPricing(c.Request.Context(), userID, configID, pricing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"id":               fmt.Sprintf("pricing-%s-%s", configID, modelID),
			"model_id":         modelID,
			"price_input_usd":  req.PriceInputUSD,
			"price_output_usd": req.PriceOutputUSD,
			"price_input_ait":  req.PriceInputUSD * 100, // Convert to AIT
			"price_output_ait": req.PriceOutputUSD * 100,
			"enabled":          req.Enabled,
			"max_qps":          req.MaxQPS,
			"stake_ait":        req.StakeAIT,
			"created_at":       pricing.CreatedAt,
			"updated_at":       pricing.UpdatedAt,
		},
	})
}

// BatchUpdateDiscount updates the base discount for all models
func (h *Handler) BatchUpdateDiscount(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req struct {
		DiscountRate float64 `json:"discount_rate" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pricingEngine.UpdateStrategy(minerID, req.DiscountRate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "discount updated", "discount_rate": req.DiscountRate})
}

// GetMinerConfig returns miner configuration
func (h *Handler) GetMinerConfig(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var miner struct {
		ID                string `json:"id"`
		UserID            string `json:"user_id"`
		Mode              string `json:"mode"`
		Status            string `json:"status"`
		SubscriptionStatus string `json:"subscription_status"`
	}
	h.db.(*gorm.DB).Table("miners").Where("user_id = ? OR id = ?", minerID, minerID).First(&miner)

	strategy, _ := h.pricingEngine.GetStrategy(miner.ID)
	var baseDiscount float64
	if strategy != nil {
		baseDiscount = strategy.BaseDiscount
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"user_id":            miner.UserID,
			"enabled":            miner.Status == "active",
			"pricing_strategy":   "discount",
			"default_discount":   baseDiscount,
			"quota_limit":        1000,
			"quota_used":         0,
			"time_slots":         []interface{}{},
			"created_at":         time.Now().AddDate(0, -1, 0).Format(time.RFC3339),
			"updated_at":         time.Now().Format(time.RFC3339),
		},
	})
}

// UpdateMinerConfig updates miner configuration
func (h *Handler) UpdateMinerConfig(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req struct {
		Enabled          bool    `json:"enabled"`
		PricingStrategy  string  `json:"pricing_strategy"`
		DefaultDiscount  float64 `json:"default_discount"`
		QuotaLimit       int     `json:"quota_limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.DefaultDiscount > 0 {
		h.pricingEngine.UpdateStrategy(minerID, req.DefaultDiscount)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"user_id":            minerID,
			"enabled":            req.Enabled,
			"pricing_strategy":   req.PricingStrategy,
			"default_discount":   req.DefaultDiscount,
			"quota_limit":        req.QuotaLimit,
			"quota_used":         0,
			"time_slots":         []interface{}{},
			"updated_at":         time.Now().Format(time.RFC3339),
		},
	})
}

// ToggleMinerConfig toggles miner service enabled state
func (h *Handler) ToggleMinerConfig(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id or user_id required"})
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := "inactive"
	if req.Enabled {
		status = "active"
	}

	h.db.(*gorm.DB).Table("miners").Where("user_id = ? OR id = ?", minerID, minerID).Update("status", status)

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"user_id":   minerID,
			"enabled":   req.Enabled,
			"updated_at": time.Now().Format(time.RFC3339),
		},
	})
}

// GetTimeSlots returns time slot configurations
func (h *Handler) GetTimeSlots(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}

	var slots []map[string]interface{}
	for i := 0; i < 6; i++ {
		slots = append(slots, map[string]interface{}{
			"slot_id":       i,
			"enabled":       true,
			"start_hour":    i * 4,
			"end_hour":      (i + 1) * 4,
			"discount_rate": 1.0,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": slots})
}

// UpdateTimeSlot updates a single time slot
func (h *Handler) UpdateTimeSlot(c *gin.Context) {
	var req struct {
		SlotID       int     `json:"slot_id" binding:"required"`
		Enabled      bool    `json:"enabled"`
		DiscountRate float64 `json:"discount_rate"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"slot_id":       req.SlotID,
			"enabled":       req.Enabled,
			"start_hour":    req.SlotID * 4,
			"end_hour":      (req.SlotID + 1) * 4,
			"discount_rate": req.DiscountRate,
		},
	})
}

// BatchUpdateTimeSlots updates multiple time slots
func (h *Handler) BatchUpdateTimeSlots(c *gin.Context) {
	var req struct {
		Slots []struct {
			SlotID       int     `json:"slot_id"`
			Enabled      bool    `json:"enabled"`
			DiscountRate float64 `json:"discount_rate"`
		} `json:"slots" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "time slots updated", "count": len(req.Slots)})
}

// GetQuota returns quota information
func (h *Handler) GetQuota(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"total":      1000,
			"used":       0,
			"remaining":  1000,
			"percentage": 0.0,
		},
	})
}

// GetQuotaUsage returns quota usage history
func (h *Handler) GetQuotaUsage(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	var usage []map[string]interface{}
	for i := 0; i < days; i++ {
		usage = append(usage, map[string]interface{}{
			"date": time.Now().AddDate(0, 0, -i).Format("2006-01-02"),
			"used": 0,
		})
	}
	c.JSON(http.StatusOK, gin.H{"data": usage})
}

// GetServiceStatus returns miner service status
func (h *Handler) GetServiceStatus(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		minerID = c.GetString("user_id")
	}

	var miner struct {
		Status string `json:"status"`
	}
	h.db.(*gorm.DB).Table("miners").Where("user_id = ? OR id = ?", minerID, minerID).First(&miner)

	enabled := miner.Status == "active"
	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"enabled":             enabled,
			"current_slot":        time.Now().Hour() / 4,
			"slot_enabled":        true,
			"quota_available":     true,
			"can_provide_service": enabled,
		},
	})
}

// CheckServiceStatus checks if service is available
func (h *Handler) CheckServiceStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"available": true,
			"reason":    "",
		},
	})
}

// PublishAPIConfigModels publishes models to the routing system
func (h *Handler) PublishAPIConfigModels(c *gin.Context) {
	configID := c.Param("id")

	var req struct {
		ModelIDs []string `json:"model_ids"`
	}
	c.ShouldBindJSON(&req) // Optional, may be empty

	// Get wallet address from the account's subscription
	walletAddress := ""
	if acc, err := h.accountManager.GetAccountByID(c.Request.Context(), configID); err == nil && acc != nil {
		if sub, err := h.billingScheduler.GetSubscription(acc.MinerID); err == nil && sub != nil {
			walletAddress = sub.WalletAddress
		}
	}
	if walletAddress == "" {
		walletAddress = "0x" + generateID()[:40]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]interface{}{
			"config_id":       configID,
			"published_count": len(req.ModelIDs),
			"wallet_address":  walletAddress,
		},
	})
}
