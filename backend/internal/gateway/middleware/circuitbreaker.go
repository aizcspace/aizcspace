// Package middleware provides circuit breaker pattern implementation
package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState int32

const (
	// StateClosed allows requests through
	StateClosed CircuitBreakerState = iota
	// StateOpen rejects all requests
	StateOpen
	// StateHalfOpen allows limited requests to test recovery
	StateHalfOpen
)

func (s CircuitBreakerState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// CircuitBreakerConfig configures the circuit breaker
type CircuitBreakerConfig struct {
	// Name identifies this circuit breaker
	Name string
	
	// Failure threshold to open circuit
	FailureThreshold int
	
	// Success threshold to close circuit from half-open
	SuccessThreshold int
	
	// Timeout to transition from open to half-open
	Timeout time.Duration
	
	// HalfOpenMaxRequests limits requests in half-open state
	HalfOpenMaxRequests int
	
	// IsFailure determines if an error counts as failure
	IsFailure func(error) bool
	
	// OnStateChange is called when state changes
	OnStateChange func(name string, from, to CircuitBreakerState)
	
	// Fallback handler when circuit is open
	FallbackHandler func(*gin.Context, error)
}

// DefaultCircuitBreakerConfig returns default configuration
func DefaultCircuitBreakerConfig() CircuitBreakerConfig {
	return CircuitBreakerConfig{
		Name:                "default",
		FailureThreshold:    5,
		SuccessThreshold:    3,
		Timeout:             30 * time.Second,
		HalfOpenMaxRequests: 3,
		IsFailure: func(err error) bool {
			return err != nil
		},
	}
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config CircuitBreakerConfig
	
	state        int32
	failures     int32
	successes    int32
	lastFailure  time.Time
	
	// Track requests in half-open state
	halfOpenRequests int32
	
	mu sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	if config.Name == "" {
		config.Name = "default"
	}
	if config.FailureThreshold == 0 {
		config.FailureThreshold = 5
	}
	if config.SuccessThreshold == 0 {
		config.SuccessThreshold = 3
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.HalfOpenMaxRequests == 0 {
		config.HalfOpenMaxRequests = 3
	}
	if config.IsFailure == nil {
		config.IsFailure = func(err error) bool { return err != nil }
	}
	
	return &CircuitBreaker{
		config: config,
		state:  int32(StateClosed),
	}
}

// State returns the current state
func (cb *CircuitBreaker) State() CircuitBreakerState {
	return CircuitBreakerState(atomic.LoadInt32(&cb.state))
}

// Allow checks if a request is allowed
func (cb *CircuitBreaker) Allow() bool {
	state := cb.State()
	
	switch state {
	case StateClosed:
		return true
	case StateOpen:
		// Check if timeout has passed
		cb.mu.RLock()
		lastFailure := cb.lastFailure
		cb.mu.RUnlock()
		
		if time.Since(lastFailure) > cb.config.Timeout {
			// Try to transition to half-open
			if atomic.CompareAndSwapInt32(&cb.state, int32(StateOpen), int32(StateHalfOpen)) {
				atomic.StoreInt32(&cb.halfOpenRequests, 0)
				cb.notifyStateChange(StateOpen, StateHalfOpen)
			}
			return true
		}
		return false
	case StateHalfOpen:
		// Allow limited requests
		if atomic.AddInt32(&cb.halfOpenRequests, 1) <= int32(cb.config.HalfOpenMaxRequests) {
			return true
		}
		atomic.AddInt32(&cb.halfOpenRequests, -1)
		return false
	}
	
	return false
}

// RecordSuccess records a successful request
func (cb *CircuitBreaker) RecordSuccess() {
	state := cb.State()
	
	switch state {
	case StateClosed:
		// Reset failures on success
		atomic.StoreInt32(&cb.failures, 0)
	case StateHalfOpen:
		// Increment success count
		if atomic.AddInt32(&cb.successes, 1) >= int32(cb.config.SuccessThreshold) {
			// Transition to closed
			if atomic.CompareAndSwapInt32(&cb.state, int32(StateHalfOpen), int32(StateClosed)) {
				atomic.StoreInt32(&cb.failures, 0)
				atomic.StoreInt32(&cb.successes, 0)
				atomic.StoreInt32(&cb.halfOpenRequests, 0)
				cb.notifyStateChange(StateHalfOpen, StateClosed)
			}
		}
	}
}

// RecordFailure records a failed request
func (cb *CircuitBreaker) RecordFailure(err error) {
	if !cb.config.IsFailure(err) {
		return
	}
	
	state := cb.State()
	
	switch state {
	case StateClosed:
		// Increment failure count
		if atomic.AddInt32(&cb.failures, 1) >= int32(cb.config.FailureThreshold) {
			// Transition to open
			if atomic.CompareAndSwapInt32(&cb.state, int32(StateClosed), int32(StateOpen)) {
				cb.mu.Lock()
				cb.lastFailure = time.Now()
				cb.mu.Unlock()
				cb.notifyStateChange(StateClosed, StateOpen)
			}
		}
	case StateHalfOpen:
		// Immediately transition to open
		if atomic.CompareAndSwapInt32(&cb.state, int32(StateHalfOpen), int32(StateOpen)) {
			cb.mu.Lock()
			cb.lastFailure = time.Now()
			cb.mu.Unlock()
			atomic.StoreInt32(&cb.halfOpenRequests, 0)
			cb.notifyStateChange(StateHalfOpen, StateOpen)
		}
	}
}

// notifyStateChange calls the state change callback
func (cb *CircuitBreaker) notifyStateChange(from, to CircuitBreakerState) {
	if cb.config.OnStateChange != nil {
		cb.config.OnStateChange(cb.config.Name, from, to)
	}
}

// Execute runs a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	if !cb.Allow() {
		return ErrCircuitOpen
	}
	
	err := fn()
	
	if err != nil {
		cb.RecordFailure(err)
	} else {
		cb.RecordSuccess()
	}
	
	return err
}

// ErrCircuitOpen is returned when the circuit is open
var ErrCircuitOpen = errors.New("circuit breaker is open")

// CircuitBreakerManager manages multiple circuit breakers
type CircuitBreakerManager struct {
	breakers map[string]*CircuitBreaker
	config   CircuitBreakerConfig
	mu       sync.RWMutex
}

// NewCircuitBreakerManager creates a new manager
func NewCircuitBreakerManager(config CircuitBreakerConfig) *CircuitBreakerManager {
	return &CircuitBreakerManager{
		breakers: make(map[string]*CircuitBreaker),
		config:   config,
	}
}

// Get retrieves or creates a circuit breaker
func (m *CircuitBreakerManager) Get(name string) *CircuitBreaker {
	m.mu.RLock()
	cb, exists := m.breakers[name]
	m.mu.RUnlock()
	
	if exists {
		return cb
	}
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Double-check
	if cb, exists := m.breakers[name]; exists {
		return cb
	}
	
	config := m.config
	config.Name = name
	cb = NewCircuitBreaker(config)
	m.breakers[name] = cb
	return cb
}

// Middleware returns a Gin middleware for circuit breaking
func (m *CircuitBreakerManager) Middleware(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cb := m.Get(name)
		
		if !cb.Allow() {
			if m.config.FallbackHandler != nil {
				m.config.FallbackHandler(c, ErrCircuitOpen)
			} else {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"error":   "service_unavailable",
					"message": "Service temporarily unavailable, please try again later",
				})
			}
			c.Abort()
			return
		}
		
		// Wrap the response writer to capture status
		wrapped := &responseWriter{ResponseWriter: c.Writer}
		c.Writer = wrapped
		
		c.Next()
		
		// Record success or failure based on status code
		if wrapped.statusCode >= 500 {
			cb.RecordFailure(fmt.Errorf("HTTP %d", wrapped.statusCode))
		} else {
			cb.RecordSuccess()
		}
	}
}

// responseWriter wraps gin.ResponseWriter to capture status code
type responseWriter struct {
	gin.ResponseWriter
	statusCode int
	written    bool
}

func (w *responseWriter) WriteHeader(code int) {
	if !w.written {
		w.statusCode = code
		w.written = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(data []byte) (int, error) {
	if !w.written {
		w.statusCode = http.StatusOK
		w.written = true
	}
	return w.ResponseWriter.Write(data)
}

// FallbackStrategy defines fallback behavior when circuit is open
type FallbackStrategy interface {
	Execute(c *gin.Context, err error)
}

// StaticFallback returns a static response
type StaticFallback struct {
	StatusCode int
	Body       interface{}
}

// Execute implements FallbackStrategy
func (f *StaticFallback) Execute(c *gin.Context, err error) {
	c.JSON(f.StatusCode, f.Body)
}

// CacheFallback returns cached response
type CacheFallback struct {
	Cache CacheProvider
}

// CacheProvider defines the cache interface
type CacheProvider interface {
	Get(ctx context.Context, key string) (interface{}, bool)
}

// Execute implements FallbackStrategy
func (f *CacheFallback) Execute(c *gin.Context, err error) {
	key := c.Request.URL.Path + "?" + c.Request.URL.RawQuery
	if data, found := f.Cache.Get(c.Request.Context(), key); found {
		c.JSON(http.StatusOK, data)
		return
	}
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"error":   "service_unavailable",
		"message": "Service temporarily unavailable",
	})
}

// RetryFallback retries with another provider
type RetryFallback struct {
	Providers []string
	Current   int
}

// Execute implements FallbackStrategy
func (f *RetryFallback) Execute(c *gin.Context, err error) {
	// Implementation would retry with next provider
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"error":   "all_providers_unavailable",
		"message": "All AI providers are temporarily unavailable",
	})
}
