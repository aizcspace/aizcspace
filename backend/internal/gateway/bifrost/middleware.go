// Package bifrost provides Bifrost AI Gateway integration middleware
package bifrost

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// MiddlewareConfig configures the Bifrost middleware
type MiddlewareConfig struct {
	Client         *Client
	RequireAuth    bool
	RateLimitKey   string
	DefaultModel   string
	AllowedModels  []string
}

// Middleware creates a Gin middleware for Bifrost AI Gateway integration
func Middleware(config MiddlewareConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only process chat completion requests
		if !strings.HasPrefix(c.Request.URL.Path, "/v1/chat/completions") {
			c.Next()
			return
		}

		// Get user ID from context (set by JWT middleware)
		userID, exists := c.Get("user_id")
		if config.RequireAuth && !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			c.Abort()
			return
		}

		// Read and parse request body
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "failed to read request body",
			})
			c.Abort()
			return
		}
		c.Request.Body.Close()

		var chatReq ChatCompletionRequest
		if err := json.Unmarshal(bodyBytes, &chatReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid request body",
			})
			c.Abort()
			return
		}

		// Set default model if not specified
		if chatReq.Model == "" && config.DefaultModel != "" {
			chatReq.Model = config.DefaultModel
		}

		// Validate model if allowed list is configured
		if len(config.AllowedModels) > 0 {
			allowed := false
			for _, model := range config.AllowedModels {
				if model == chatReq.Model {
					allowed = true
					break
				}
			}
			if !allowed {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":   "model not allowed",
					"message": "The requested model is not available",
				})
				c.Abort()
				return
			}
		}

		// Store original request in context for potential billing
		c.Set("chat_request", &chatReq)
		if userID != nil {
			c.Set("bifrost_user_id", userID)
		}

		// Restore body for next handler
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		c.Next()
	}
}

// ProxyHandler creates a handler that proxies requests to Bifrost
func ProxyHandler(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read request body
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "failed to read request body",
			})
			return
		}
		c.Request.Body.Close()

		var chatReq ChatCompletionRequest
		if err := json.Unmarshal(bodyBytes, &chatReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid request body",
			})
			return
		}

		// Call Bifrost
		ctx := c.Request.Context()
		resp, err := client.CreateChatCompletion(ctx, &chatReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "bifrost request failed",
				"message": err.Error(),
			})
			return
		}

		// Store response in context for billing middleware
		c.Set("chat_response", resp)

		c.JSON(http.StatusOK, resp)
	}
}

// BillingMiddleware creates middleware for tracking AI usage and billing
func BillingMiddleware(usageService UsageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Process the request first
		c.Next()

		// Only bill successful chat completion requests
		if c.Writer.Status() != http.StatusOK {
			return
		}

		// Get user ID
		userID, exists := c.Get("bifrost_user_id")
		if !exists {
			userID, exists = c.Get("user_id")
			if !exists {
				return
			}
		}

		// Get response
		resp, exists := c.Get("chat_response")
		if !exists {
			return
		}

		chatResp, ok := resp.(*ChatCompletionResponse)
		if !ok {
			return
		}

		// Record usage asynchronously
		go func() {
			usage := UsageRecord{
				UserID:           userID.(string),
				Model:            chatResp.Model,
				PromptTokens:     chatResp.Usage.PromptTokens,
				CompletionTokens: chatResp.Usage.CompletionTokens,
				TotalTokens:      chatResp.Usage.TotalTokens,
				Timestamp:        time.Now(),
			}
			usageService.RecordUsage(usage)
		}()
	}
}

// UsageService interface for recording usage
type UsageService interface {
	RecordUsage(usage UsageRecord) error
}

// UsageRecord represents a usage record for billing
type UsageRecord struct {
	UserID           string
	Model            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	Timestamp        time.Time
}

// SimpleUsageService is a simple in-memory usage service for development
type SimpleUsageService struct {
	records []UsageRecord
}

// NewSimpleUsageService creates a new simple usage service
func NewSimpleUsageService() *SimpleUsageService {
	return &SimpleUsageService{
		records: make([]UsageRecord, 0),
	}
}

// RecordUsage records a usage entry
func (s *SimpleUsageService) RecordUsage(usage UsageRecord) error {
	s.records = append(s.records, usage)
	return nil
}

// GetRecords returns all recorded usage
func (s *SimpleUsageService) GetRecords() []UsageRecord {
	return s.records
}

// ModelRouter handles model routing and selection
type ModelRouter struct {
	defaultModel  string
	modelMappings map[string]string
}

// NewModelRouter creates a new model router
func NewModelRouter(defaultModel string) *ModelRouter {
	return &ModelRouter{
		defaultModel:  defaultModel,
		modelMappings: make(map[string]string),
	}
}

// RegisterMapping registers a model alias mapping
func (r *ModelRouter) RegisterMapping(alias, targetModel string) {
	r.modelMappings[alias] = targetModel
}

// ResolveModel resolves a model name to the actual model ID
func (r *ModelRouter) ResolveModel(model string) string {
	if model == "" {
		return r.defaultModel
	}
	if target, exists := r.modelMappings[model]; exists {
		return target
	}
	return model
}

// GetAvailableModels returns available models from Bifrost
func GetAvailableModels(client *Client, ctx *gin.Context) (*ListModelsResponse, error) {
	return client.ListModels(ctx.Request.Context())
}
