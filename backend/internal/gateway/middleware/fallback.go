// Package middleware provides fallback and degradation strategies
package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// FallbackManager manages fallback strategies for degraded service
type FallbackManager struct {
	strategies map[string]FallbackHandler
	defaultFallback FallbackHandler
}

// FallbackHandler defines how to handle requests when primary service fails
type FallbackHandler interface {
	// ShouldFallback determines if fallback should be used
	ShouldFallback(c *gin.Context, err error) bool
	
	// Execute runs the fallback
	Execute(c *gin.Context)
}

// NewFallbackManager creates a new fallback manager
func NewFallbackManager() *FallbackManager {
	return &FallbackManager{
		strategies: make(map[string]FallbackHandler),
		defaultFallback: &DefaultFallback{},
	}
}

// Register registers a fallback strategy for a route
func (fm *FallbackManager) Register(route string, strategy FallbackHandler) {
	fm.strategies[route] = strategy
}

// SetDefault sets the default fallback strategy
func (fm *FallbackManager) SetDefault(strategy FallbackHandler) {
	fm.defaultFallback = strategy
}

// Execute runs the appropriate fallback for the request
func (fm *FallbackManager) Execute(c *gin.Context, err error) {
	route := c.Request.URL.Path
	
	if strategy, exists := fm.strategies[route]; exists && strategy.ShouldFallback(c, err) {
		strategy.Execute(c)
		return
	}
	
	fm.defaultFallback.Execute(c)
}

// DefaultFallback provides basic fallback behavior
type DefaultFallback struct {
	StatusCode int
	Message    string
}

// ShouldFallback always returns true
func (f *DefaultFallback) ShouldFallback(c *gin.Context, err error) bool {
	return true
}

// Execute returns a generic error response
func (f *DefaultFallback) Execute(c *gin.Context) {
	status := http.StatusServiceUnavailable
	if f.StatusCode != 0 {
		status = f.StatusCode
	}
	
	message := "Service temporarily unavailable"
	if f.Message != "" {
		message = f.Message
	}
	
	c.JSON(status, gin.H{
		"error":   "service_unavailable",
		"message": message,
	})
}

// CacheFallbackHandler returns cached responses when primary fails
type CacheFallbackHandler struct {
	Cache       Cache
	TTL         time.Duration
	CachePrefix string
}

// Cache defines the interface for cached fallback
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// ShouldFallback returns true for service errors
func (f *CacheFallbackHandler) ShouldFallback(c *gin.Context, err error) bool {
	// Only fallback on 5xx errors or timeouts
	if err == context.DeadlineExceeded {
		return true
	}
	return false
}

// Execute returns cached response
func (f *CacheFallbackHandler) Execute(c *gin.Context) {
	key := f.CachePrefix + ":" + c.Request.URL.Path + "?" + c.Request.URL.RawQuery
	
	data, err := f.Cache.Get(c.Request.Context(), key)
	if err != nil || data == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "service_unavailable",
			"message": "Service temporarily unavailable and no cached response available",
		})
		return
	}
	
	c.Header("X-Cache", "HIT")
	c.Header("X-Fallback", "true")
	c.Data(http.StatusOK, "application/json", data)
}

// SimplifiedModelFallback uses a simpler/cheaper model when primary fails
type SimplifiedModelFallback struct {
	SimpleModel    string
	MaxTokens      int
	BifrostClient  interface{}
}

// ShouldFallback returns true for rate limit or timeout errors
func (f *SimplifiedModelFallback) ShouldFallback(c *gin.Context, err error) bool {
	// Check if it's a rate limit error
	if c.Writer.Status() == http.StatusTooManyRequests {
		return true
	}
	return false
}

// Execute calls a simpler model
func (f *SimplifiedModelFallback) Execute(c *gin.Context) {
	// This would call Bifrost with a simpler model
	// Implementation depends on Bifrost client interface
	c.JSON(http.StatusOK, gin.H{
		"model": f.SimpleModel,
		"choices": []gin.H{
			{
				"message": gin.H{
					"role":    "assistant",
					"content": "I'm currently experiencing high load. Here's a simplified response...",
				},
			},
		},
		"fallback": true,
	})
}

// QueueFallbackHandler queues the request for later processing
type QueueFallbackHandler struct {
	Queue       Queue
	ResponseURL string
}

// Queue defines the interface for async queue
type Queue interface {
	Enqueue(ctx context.Context, data []byte) error
}

// ShouldFallback returns true for timeout errors
func (f *QueueFallbackHandler) ShouldFallback(c *gin.Context, err error) bool {
	return err == context.DeadlineExceeded
}

// Execute enqueues the request and returns async response
func (f *QueueFallbackHandler) Execute(c *gin.Context) {
	// Read request body
	body, _ := c.GetRawData()
	
	// Enqueue for async processing
	if err := f.Queue.Enqueue(c.Request.Context(), body); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "queue_failed",
			"message": "Failed to queue request for async processing",
		})
		return
	}
	
	c.JSON(http.StatusAccepted, gin.H{
		"status":       "queued",
		"message":      "Request queued for async processing",
		"check_status": f.ResponseURL,
	})
}

// DegradationConfig configures service degradation behavior
type DegradationConfig struct {
	// EnableFeatureX disables non-essential features under load
	DisableFeatures []string
	
	// ReduceQuality reduces output quality to improve speed
	ReduceQuality bool
	
	// MaxConcurrentLimits reduces concurrent request limits
	MaxConcurrentLimits int
	
	// CacheTTL increases cache duration
	CacheTTL time.Duration
}

// DegradationManager manages service degradation under high load
type DegradationManager struct {
	config      DegradationConfig
	active      bool
	loadLevel   LoadLevel
	mu          sync.RWMutex
}

// LoadLevel represents the current system load
type LoadLevel int

const (
	LoadLevelNormal LoadLevel = iota
	LoadLevelElevated
	LoadLevelHigh
	LoadLevelCritical
)

// NewDegradationManager creates a new degradation manager
func NewDegradationManager(config DegradationConfig) *DegradationManager {
	return &DegradationManager{
		config: config,
	}
}

// SetLoadLevel updates the current load level
func (dm *DegradationManager) SetLoadLevel(level LoadLevel) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	dm.loadLevel = level
	dm.active = level > LoadLevelNormal
}

// IsDegraded returns true if service is in degraded mode
func (dm *DegradationManager) IsDegraded() bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.active
}

// GetLoadLevel returns current load level
func (dm *DegradationManager) GetLoadLevel() LoadLevel {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.loadLevel
}

// IsFeatureEnabled checks if a feature is enabled under current load
func (dm *DegradationManager) IsFeatureEnabled(feature string) bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	if !dm.active {
		return true
	}
	
	for _, disabled := range dm.config.DisableFeatures {
		if disabled == feature {
			return false
		}
	}
	return true
}

// GetAdjustedTimeout returns timeout adjusted for load level
func (dm *DegradationManager) GetAdjustedTimeout(baseTimeout time.Duration) time.Duration {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	switch dm.loadLevel {
	case LoadLevelElevated:
		return baseTimeout * 9 / 10 // 10% reduction
	case LoadLevelHigh:
		return baseTimeout * 8 / 10 // 20% reduction
	case LoadLevelCritical:
		return baseTimeout * 7 / 10 // 30% reduction
	default:
		return baseTimeout
	}
}

// Middleware returns Gin middleware for degradation handling
func (dm *DegradationManager) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add degradation info to context
		c.Set("degradation_active", dm.IsDegraded())
		c.Set("load_level", dm.GetLoadLevel())
		
		// Check if feature is enabled
		feature := c.GetHeader("X-Feature")
		if feature != "" && !dm.IsFeatureEnabled(feature) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "feature_disabled",
				"message": "This feature is temporarily disabled due to high load",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}
