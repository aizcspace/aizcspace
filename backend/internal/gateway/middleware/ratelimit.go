// Package middleware provides rate limiting, circuit breaker, and fallback mechanisms
package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiterConfig configures the rate limiter
type RateLimiterConfig struct {
	// Requests per second
	RPS float64
	
	// Burst size (maximum concurrent requests)
	Burst int
	
	// Key function to identify clients (returns empty string for global limit)
	KeyFunc func(*gin.Context) string
	
	// Handler called when rate limit is exceeded
	LimitExceededHandler func(*gin.Context)
	
	// Storage backend (nil for in-memory)
	Storage RateLimitStorage
}

// RateLimitStorage defines the storage interface for distributed rate limiting
type RateLimitStorage interface {
	// Increment increments the counter for a key and returns the new value
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
	
	// Get retrieves the current counter value
	Get(ctx context.Context, key string) (int64, error)
	
	// Reset resets the counter for a key
	Reset(ctx context.Context, key string) error
}

// TokenBucket implements token bucket rate limiting algorithm
type TokenBucket struct {
	tokens     float64
	capacity   float64
	fillRate   float64
	lastFill   time.Time
	mu         sync.Mutex
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity float64, fillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:   capacity,
		capacity: capacity,
		fillRate: fillRate,
		lastFill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	
	// Add tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(tb.lastFill).Seconds()
	tb.tokens = min(tb.capacity, tb.tokens+elapsed*tb.fillRate)
	tb.lastFill = now
	
	// Check if we have enough tokens
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

// RateLimiter manages rate limiting for multiple clients
type RateLimiter struct {
	config   RateLimiterConfig
	buckets  map[string]*TokenBucket
	mu       sync.RWMutex
	storage  RateLimitStorage
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	if config.Burst == 0 {
		config.Burst = int(config.RPS)
	}
	
	return &RateLimiter{
		config:  config,
		buckets: make(map[string]*TokenBucket),
		storage: config.Storage,
	}
}

// Allow checks if a request from the given key is allowed
func (rl *RateLimiter) Allow(key string) bool {
	// Use distributed storage if available
	if rl.storage != nil {
		return rl.allowDistributed(key)
	}
	
	// Use local token bucket
	rl.mu.RLock()
	bucket, exists := rl.buckets[key]
	rl.mu.RUnlock()
	
	if !exists {
		rl.mu.Lock()
		bucket = NewTokenBucket(float64(rl.config.Burst), rl.config.RPS)
		rl.buckets[key] = bucket
		rl.mu.Unlock()
	}
	
	return bucket.Allow()
}

// allowDistributed checks rate limit using distributed storage
func (rl *RateLimiter) allowDistributed(key string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	
	window := time.Second
	count, err := rl.storage.Increment(ctx, key, window)
	if err != nil {
		// Allow on error (fail open)
		return true
	}
	
	return count <= int64(rl.config.RPS)
}

// Middleware returns a Gin middleware for rate limiting
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "global"
		if rl.config.KeyFunc != nil {
			key = rl.config.KeyFunc(c)
			if key == "" {
				key = "global"
			}
		}
		
		if !rl.Allow(key) {
			if rl.config.LimitExceededHandler != nil {
				rl.config.LimitExceededHandler(c)
			} else {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "rate_limit_exceeded",
					"message": "Too many requests, please try again later",
				})
			}
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// SlidingWindowRateLimiter implements sliding window rate limiting
type SlidingWindowRateLimiter struct {
	config  RateLimiterConfig
	windows map[string]*slidingWindow
	mu      sync.RWMutex
}

type slidingWindow struct {
	currentCount int64
	prevCount    int64
	windowStart  time.Time
	windowSize   time.Duration
	mu           sync.Mutex
}

// NewSlidingWindowRateLimiter creates a new sliding window rate limiter
func NewSlidingWindowRateLimiter(config RateLimiterConfig) *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		config:  config,
		windows: make(map[string]*slidingWindow),
	}
}

// Allow checks if a request is allowed
func (sw *SlidingWindowRateLimiter) Allow(key string) bool {
	sw.mu.RLock()
	window, exists := sw.windows[key]
	sw.mu.RUnlock()
	
	if !exists {
		sw.mu.Lock()
		window = &slidingWindow{
			windowSize:  time.Second,
			windowStart: time.Now(),
		}
		sw.windows[key] = window
		sw.mu.Unlock()
	}
	
	window.mu.Lock()
	defer window.mu.Unlock()
	
	now := time.Now()
	elapsed := now.Sub(window.windowStart)
	
	// Move to next window if needed
	if elapsed >= window.windowSize {
		window.prevCount = window.currentCount
		window.currentCount = 0
		window.windowStart = now
		elapsed = 0
	}
	
	// Calculate weighted count
	weight := float64(elapsed) / float64(window.windowSize)
	weightedCount := float64(window.prevCount)*(1-weight) + float64(window.currentCount)
	
	if weightedCount >= float64(sw.config.Burst) {
		return false
	}
	
	window.currentCount++
	return true
}

// Middleware returns a Gin middleware for sliding window rate limiting
func (sw *SlidingWindowRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "global"
		if sw.config.KeyFunc != nil {
			key = sw.config.KeyFunc(c)
			if key == "" {
				key = "global"
			}
		}
		
		if !sw.Allow(key) {
			if sw.config.LimitExceededHandler != nil {
				sw.config.LimitExceededHandler(c)
			} else {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "rate_limit_exceeded",
					"message": "Too many requests, please try again later",
				})
			}
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// Common key functions for rate limiting

// KeyByIP returns the client IP as the rate limit key
func KeyByIP(c *gin.Context) string {
	return c.ClientIP()
}

// KeyByUser returns the user ID as the rate limit key
func KeyByUser(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		return fmt.Sprintf("user:%v", userID)
	}
	return ""
}

// KeyByAPIKey returns the API key as the rate limit key
func KeyByAPIKey(c *gin.Context) string {
	apiKey := c.GetHeader("X-API-Key")
	if apiKey == "" {
		apiKey = c.GetHeader("Authorization")
	}
	if apiKey != "" {
		return fmt.Sprintf("apikey:%s", apiKey)
	}
	return ""
}

// CompositeKey combines multiple key functions
func CompositeKey(funcs ...func(*gin.Context) string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		for _, f := range funcs {
			if key := f(c); key != "" {
				return key
			}
		}
		return ""
	}
}
