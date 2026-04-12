// Package gateway provides comprehensive API Gateway functionality for GAAS Platform
// including Bifrost integration, routing, caching, rate limiting, MCP support, and key management
package gateway

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/gateway/anthropic"
	"gaas-platform/backend/internal/gateway/bifrost"
	"gaas-platform/backend/internal/gateway/cache"
	"gaas-platform/backend/internal/gateway/key"
	"gaas-platform/backend/internal/gateway/mcp"
	"gaas-platform/backend/internal/gateway/middleware"
	"gaas-platform/backend/internal/gateway/router"
)

// Module represents the gateway module with all its components
type Module struct {
	// Configuration
	config *ModuleConfig

	// Core components
	BifrostClient    *bifrost.Client
	Router           *router.Router
	ModelRouter      *router.ModelRouter
	SemanticCache    *cache.SemanticCache
	MCPGateway       *mcp.Gateway
	KeyManager       *key.Manager
	AnthropicHandler *anthropic.Handler

	// Middleware components
	RateLimiter      *middleware.RateLimiter
	CircuitBreakers  *middleware.CircuitBreakerManager
	DegradationMgr   *middleware.DegradationManager
	FallbackMgr      *middleware.FallbackManager

	// Storage
	db    *gorm.DB
	redis interface{} // Redis client
}

// ModuleConfig configures the gateway module
type ModuleConfig struct {
	// Bifrost configuration
	BifrostURL    string
	BifrostAPIKey string
	
	// Router configuration
	DefaultModel    string
	DefaultProvider string
	
	// Cache configuration
	CacheEnabled    bool
	CacheConfig     *cache.CacheConfig
	EmbeddingFunc   cache.EmbeddingFunc
	
	// Rate limiting
	RateLimitEnabled bool
	RateLimitRPS     float64
	RateLimitBurst   int
	
	// Circuit breaker
	CircuitBreakerEnabled bool
	CircuitBreakerConfig  middleware.CircuitBreakerConfig
	
	// MCP
	MCPEnabled      bool
	MCPConfig       *mcp.GatewayConfig
	
	// Key management
	KeyManagementEnabled bool
	KeyManagerConfig     *key.ManagerConfig
}

// DefaultModuleConfig returns default module configuration
func DefaultModuleConfig() *ModuleConfig {
	return &ModuleConfig{
		BifrostURL:            "http://localhost:7080",
		BifrostAPIKey:         "",
		DefaultModel:          "gpt-4o-mini",
		DefaultProvider:       "openai",
		CacheEnabled:          true,
		CacheConfig:           cache.DefaultCacheConfig(),
		RateLimitEnabled:      true,
		RateLimitRPS:          100,
		RateLimitBurst:        10,
		CircuitBreakerEnabled: true,
		CircuitBreakerConfig:  middleware.DefaultCircuitBreakerConfig(),
		MCPEnabled:            true,
		MCPConfig:             mcp.DefaultGatewayConfig(),
		KeyManagementEnabled:  true,
		KeyManagerConfig:      key.DefaultManagerConfig(),
	}
}

// NewModule creates a new gateway module with all components
func NewModule(db *gorm.DB, redisClient interface{}, config *ModuleConfig) *Module {
	if config == nil {
		config = DefaultModuleConfig()
	}
	
	m := &Module{
		config: config,
		db:     db,
		redis:  redisClient,
	}
	
	// Initialize Bifrost client
	m.initBifrost()
	
	// Initialize router
	m.initRouter()
	
	// Initialize cache
	m.initCache()
	
	// Initialize MCP gateway
	m.initMCP()
	
	// Initialize key management
	m.initKeyManager()
	
	// Initialize middleware
	m.initMiddleware()
	
	return m
}

// initBifrost initializes the Bifrost client
func (m *Module) initBifrost() {
	m.BifrostClient = bifrost.NewClient(bifrost.Config{
		BaseURL: m.config.BifrostURL,
		APIKey:  m.config.BifrostAPIKey,
		Timeout: 30 * time.Second,
	})

	// Initialize Anthropic handler
	m.AnthropicHandler = anthropic.NewHandler(m.BifrostClient)
}

// initRouter initializes routing components
func (m *Module) initRouter() {
	m.Router = router.NewRouter()
	m.ModelRouter = router.NewModelRouter()
	
	// Register default model mapping
	m.ModelRouter.RegisterModelMapping("default", m.config.DefaultModel)
	m.ModelRouter.RegisterModelMapping("fast", "gpt-4o-mini")
	m.ModelRouter.RegisterModelMapping("smart", "gpt-4o")
}

// initCache initializes semantic cache
func (m *Module) initCache() {
	if !m.config.CacheEnabled {
		return
	}
	
	// Use in-memory store by default
	store := cache.NewInMemoryVectorStore()
	
	// Set default embedding function if not provided
	embeddingFunc := m.config.EmbeddingFunc
	if embeddingFunc == nil {
		embeddingFunc = func(ctx context.Context, text string) ([]float32, error) {
			// Default implementation - should be replaced with actual embedding service
			return make([]float32, m.config.CacheConfig.EmbeddingDimension), nil
		}
	}
	
	semanticCache, err := cache.NewSemanticCache(store, m.config.CacheConfig, embeddingFunc)
	if err != nil {
		// Log error but continue without cache
		return
	}
	
	m.SemanticCache = semanticCache
}

// initMCP initializes MCP gateway
func (m *Module) initMCP() {
	if !m.config.MCPEnabled {
		return
	}
	
	m.MCPGateway = mcp.NewGateway(m.config.MCPConfig)
}

// initKeyManager initializes key management
func (m *Module) initKeyManager() {
	if !m.config.KeyManagementEnabled {
		return
	}
	
	// Use in-memory store by default, should be replaced with Redis in production
	store := key.NewInMemoryKeyStore()
	
	m.KeyManager = key.NewManager(store, m.config.KeyManagerConfig)
}

// initMiddleware initializes middleware components
func (m *Module) initMiddleware() {
	// Initialize rate limiter
	if m.config.RateLimitEnabled {
		m.RateLimiter = middleware.NewRateLimiter(middleware.RateLimiterConfig{
			RPS:     m.config.RateLimitRPS,
			Burst:   m.config.RateLimitBurst,
			KeyFunc: middleware.KeyByUser,
		})
	}
	
	// Initialize circuit breakers
	if m.config.CircuitBreakerEnabled {
		m.CircuitBreakers = middleware.NewCircuitBreakerManager(m.config.CircuitBreakerConfig)
	}
	
	// Initialize degradation manager
	m.DegradationMgr = middleware.NewDegradationManager(middleware.DegradationConfig{
		DisableFeatures:     []string{"image_generation", "audio_generation"},
		ReduceQuality:       true,
		MaxConcurrentLimits: 5,
		CacheTTL:            10 * time.Minute,
	})
	
	// Initialize fallback manager
	m.FallbackMgr = middleware.NewFallbackManager()
}

// RegisterRoutes registers all gateway routes
func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	// Health check
	r.GET("/health", m.HealthHandler())
	
	// API v1 routes
	v1 := r.Group("/v1")
	{
		// Models
		v1.GET("/models", m.ListModelsHandler())
		
		// Chat completions (with all middleware)
		chat := v1.Group("/chat/completions")
		{
			// Apply middleware chain
			chat.Use(m.APIKeyMiddleware())
			chat.Use(m.RateLimitMiddleware())
			chat.Use(m.CircuitBreakerMiddleware())
			chat.Use(m.DegradationMiddleware())
			chat.Use(m.CacheMiddleware())
			
			chat.POST("", m.ChatCompletionsHandler())
		}
		
		// Embeddings
		v1.POST("/embeddings", m.APIKeyMiddleware(), m.RateLimitMiddleware(), m.EmbeddingsHandler())
		
		// MCP endpoints
		if m.config.MCPEnabled {
			mcp := v1.Group("/mcp")
			{
				mcp.GET("/tools", m.ListToolsHandler())
				mcp.POST("/invoke", m.InvokeToolHandler())
				mcp.POST("/sessions", m.CreateSessionHandler())
			}
		}
	}
	
	// Key management routes
	if m.config.KeyManagementEnabled {
		keys := r.Group("/keys")
		keys.Use(m.AuthMiddleware())
		{
			keys.POST("", m.CreateKeyHandler())
			keys.GET("", m.ListKeysHandler())
			keys.GET("/:id", m.GetKeyHandler())
			keys.PUT("/:id", m.UpdateKeyHandler())
			keys.DELETE("/:id", m.RevokeKeyHandler())
			keys.POST("/:id/rotate", m.RotateKeyHandler())
		}
	}
	
	// Admin routes
	admin := r.Group("/admin")
	admin.Use(m.AdminMiddleware())
	{
		admin.GET("/stats", m.StatsHandler())
		admin.GET("/routes", m.ListRoutesHandler())
		admin.POST("/routes", m.RegisterRouteHandler())
		admin.GET("/providers", m.ListProvidersHandler())
		admin.POST("/providers", m.RegisterProviderHandler())
	}
}

// Handler implementations

// HealthHandler returns health status
func (m *Module) HealthHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		status := gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"components": gin.H{},
		}
		
		// Check Bifrost
		if m.BifrostClient != nil {
			if _, err := m.BifrostClient.Health(c.Request.Context()); err == nil {
				status["components"].(gin.H)["bifrost"] = "healthy"
			} else {
				status["components"].(gin.H)["bifrost"] = "unhealthy"
			}
		}
		
		c.JSON(http.StatusOK, status)
	}
}

// ListModelsHandler returns available models
func (m *Module) ListModelsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		models, err := m.BifrostClient.ListModels(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, models)
	}
}

// ChatCompletionsHandler proxies to Bifrost
func (m *Module) ChatCompletionsHandler() gin.HandlerFunc {
	return bifrost.ProxyHandler(m.BifrostClient)
}

// EmbeddingsHandler handles embedding requests
func (m *Module) EmbeddingsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement embeddings handler
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// Middleware implementations

// APIKeyMiddleware validates API keys
func (m *Module) APIKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if m.KeyManager == nil {
			c.Next()
			return
		}
		
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// Try Authorization header
			auth := c.GetHeader("Authorization")
			if len(auth) > 7 && auth[:7] == "Bearer " {
				apiKey = auth[7:]
			}
		}
		
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			c.Abort()
			return
		}
		
		key, err := m.KeyManager.ValidateKey(c.Request.Context(), apiKey)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
			c.Abort()
			return
		}
		
		// Store key info in context
		c.Set("api_key", key)
		c.Set("user_id", key.UserID)
		c.Set("organization_id", key.OrganizationID)
		
		c.Next()
	}
}

// AuthMiddleware validates user authentication
func (m *Module) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			c.Abort()
			return
		}
		c.Set("user_id", userID)
		c.Next()
	}
}

// AdminMiddleware checks admin privileges
func (m *Module) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimitMiddleware applies rate limiting
func (m *Module) RateLimitMiddleware() gin.HandlerFunc {
	if m.RateLimiter == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return m.RateLimiter.Middleware()
}

// CircuitBreakerMiddleware applies circuit breaker
func (m *Module) CircuitBreakerMiddleware() gin.HandlerFunc {
	if m.CircuitBreakers == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return m.CircuitBreakers.Middleware("default")
}

// DegradationMiddleware handles service degradation
func (m *Module) DegradationMiddleware() gin.HandlerFunc {
	if m.DegradationMgr == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return m.DegradationMgr.Middleware()
}

// CacheMiddleware handles semantic caching
func (m *Module) CacheMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if m.SemanticCache == nil {
			c.Next()
			return
		}
		
		// TODO: Implement cache middleware
		c.Next()
	}
}

// MCP Handlers

// ListToolsHandler returns available MCP tools
func (m *Module) ListToolsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Query("session_id")
		tools, err := m.MCPGateway.GetToolsForModel(sessionID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"tools": tools})
	}
}

// InvokeToolHandler invokes an MCP tool
func (m *Module) InvokeToolHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement tool invocation
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// CreateSessionHandler creates an MCP session
func (m *Module) CreateSessionHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		
		var req struct {
			Tools []string `json:"tools"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		session, err := m.MCPGateway.CreateSession(userID.(string), req.Tools)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, session)
	}
}

// Key Management Handlers

// CreateKeyHandler creates a new API key
func (m *Module) CreateKeyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		
		var req key.CreateKeyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		key, fullKey, err := m.KeyManager.CreateKey(c.Request.Context(), userID.(string), &req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, gin.H{
			"key":     key,
			"api_key": fullKey,
		})
	}
}

// ListKeysHandler lists API keys
func (m *Module) ListKeysHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		
		keys, err := m.KeyManager.ListKeys(c.Request.Context(), userID.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"keys": keys})
	}
}

// GetKeyHandler gets a specific key
func (m *Module) GetKeyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement get key
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// UpdateKeyHandler updates a key
func (m *Module) UpdateKeyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement update key
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// RevokeKeyHandler revokes a key
func (m *Module) RevokeKeyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement revoke key
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// RotateKeyHandler rotates a key
func (m *Module) RotateKeyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement rotate key
		c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
	}
}

// Admin Handlers

// StatsHandler returns gateway statistics
func (m *Module) StatsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		stats := gin.H{
			"cache":      m.SemanticCache.Stats(),
			"providers":  len(m.Router.ListProviders()),
			"routes":     len(m.Router.ListRoutes()),
		}
		c.JSON(http.StatusOK, stats)
	}
}

// ListRoutesHandler lists all routes
func (m *Module) ListRoutesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		routes := m.Router.ListRoutes()
		c.JSON(http.StatusOK, gin.H{"routes": routes})
	}
}

// RegisterRouteHandler registers a new route
func (m *Module) RegisterRouteHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var route router.Route
		if err := c.ShouldBindJSON(&route); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		if err := m.Router.RegisterRoute(&route); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, route)
	}
}

// ListProvidersHandler lists all providers
func (m *Module) ListProvidersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		providers := m.Router.ListProviders()
		c.JSON(http.StatusOK, gin.H{"providers": providers})
	}
}

// RegisterProviderHandler registers a new provider
func (m *Module) RegisterProviderHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var provider router.Provider
		if err := c.ShouldBindJSON(&provider); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		if err := m.Router.RegisterProvider(&provider); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, provider)
	}
}

// GetBifrostClient returns the Bifrost client
func (m *Module) GetBifrostClient() *bifrost.Client {
	return m.BifrostClient
}

// GetRouter returns the router
func (m *Module) GetRouter() *router.Router {
	return m.Router
}

// GetCache returns the semantic cache
func (m *Module) GetCache() *cache.SemanticCache {
	return m.SemanticCache
}

// GetMCPGateway returns the MCP gateway
func (m *Module) GetMCPGateway() *mcp.Gateway {
	return m.MCPGateway
}

// GetKeyManager returns the key manager
func (m *Module) GetKeyManager() *key.Manager {
	return m.KeyManager
}

// AnthropicMessagesHandler returns Anthropic Messages API handler
func (m *Module) AnthropicMessagesHandler() gin.HandlerFunc {
	if m.AnthropicHandler == nil {
		return func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "anthropic handler not available"})
		}
	}
	return m.AnthropicHandler.MessagesHandler()
}

// AnthropicCompleteHandler returns Anthropic Complete API handler (legacy)
func (m *Module) AnthropicCompleteHandler() gin.HandlerFunc {
	if m.AnthropicHandler == nil {
		return func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "anthropic handler not available"})
		}
	}
	return m.AnthropicHandler.CompleteHandler()
}

// AnthropicModelsHandler returns Anthropic models list handler
func (m *Module) AnthropicModelsHandler() gin.HandlerFunc {
	if m.AnthropicHandler == nil {
		return func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "anthropic handler not available"})
		}
	}
	return m.AnthropicHandler.ModelsHandler()
}
