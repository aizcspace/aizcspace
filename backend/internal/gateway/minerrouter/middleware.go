package minerrouter

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// MiddlewareConfig configures the miner router middleware
type MiddlewareConfig struct {
	Router          *Router
	PreferenceStore *UserPreferenceStore
	HeaderName      string // Header to check for preferred miner
	ParamName       string // Query param to check for preferred miner
}

// DefaultMiddlewareConfig returns default config
func DefaultMiddlewareConfig(router *Router, store *UserPreferenceStore) *MiddlewareConfig {
	return &MiddlewareConfig{
		Router:          router,
		PreferenceStore: store,
		HeaderName:      "X-Preferred-Miner",
		ParamName:       "miner_id",
	}
}

// Middleware creates a gin middleware for miner routing
func (cfg *MiddlewareConfig) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if this is an AI model API request
		if !isAIModelRequest(c) {
			c.Next()
			return
		}

		// Get user ID from context (set by auth middleware)
		userID, exists := c.Get("userID")
		if !exists {
			c.Next()
			return
		}

		// Get provider from request
		provider := extractProvider(c)
		if provider == "" {
			c.Next()
			return
		}

		// Try to get preferred miner from different sources
		var minerID string

		// 1. Check header
		minerID = c.GetHeader(cfg.HeaderName)

		// 2. Check query param
		if minerID == "" {
			minerID = c.Query(cfg.ParamName)
		}

		// 3. Check user preference
		if minerID == "" {
			pref, err := cfg.PreferenceStore.GetPreference(c.Request.Context(), userID.(string), provider)
			if err == nil && pref != nil {
				minerID = pref.MinerID
			}
		}

		// If no miner selected, use default routing
		if minerID == "" {
			c.Next()
			return
		}

		// Store miner ID in context for downstream handlers
		c.Set("selectedMinerID", minerID)
		c.Set("selectedProvider", provider)

		c.Next()
	}
}

// RouteMiddleware creates a middleware that routes requests to specific miners
func (r *Router) RouteMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if miner is selected
		minerID, exists := c.Get("selectedMinerID")
		if !exists {
			c.Next()
			return
		}

		// Get miner pod
		pod, err := r.GetMinerPod(minerID.(string))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "selected miner not available",
				"miner_id": minerID,
			})
			c.Abort()
			return
		}

		// Check miner health
		if pod.Status != "online" {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "selected miner is not online",
				"miner_id": minerID,
				"status":  pod.Status,
			})
			c.Abort()
			return
		}

		// Store miner endpoint in context
		c.Set("minerEndpoint", pod.Endpoint)
		c.Set("minerPod", pod)

		c.Next()
	}
}

// isAIModelRequest checks if the request is for AI model API
func isAIModelRequest(c *gin.Context) bool {
	path := c.Request.URL.Path
	// Check for common AI API paths
	aiPaths := []string{
		"/v1/chat/completions",
		"/v1/completions",
		"/v1/embeddings",
		"/v1/models",
		"/api/v1/ai/",
	}

	for _, prefix := range aiPaths {
		if strings.Contains(path, prefix) {
			return true
		}
	}

	return false
}

// extractProvider extracts the AI provider from the request
func extractProvider(c *gin.Context) string {
	// Check model parameter in request body or query
	model := c.Query("model")
	if model == "" {
		// Try to get from header
		model = c.GetHeader("X-Model")
	}

	// Map model to provider
	providerMap := map[string]string{
		"gpt-":      "openai",
		"claude-":   "anthropic",
		"gemini-":   "google",
		"deepseek-": "deepseek",
	}

	for prefix, provider := range providerMap {
		if strings.HasPrefix(strings.ToLower(model), prefix) {
			return provider
		}
	}

	// Check provider header
	provider := c.GetHeader("X-Provider")
	if provider != "" {
		return strings.ToLower(provider)
	}

	return ""
}
