// Package router provides failover functionality for miner v2
package router

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// FailoverManager manages failover for nodes
type FailoverManager struct {
	mu           sync.RWMutex
	nodes        map[string]*FailoverNode
	circuitBreakers map[string]*CircuitBreaker
	retriers     map[string]*Retrier

	logger       *slog.Logger
	config       *FailoverConfig
}

// FailoverConfig holds failover configuration
type FailoverConfig struct {
	// Circuit breaker settings
	FailureThreshold   int
	SuccessThreshold   int
	TimeoutDuration    time.Duration
	HalfOpenMaxCalls   int

	// Retry settings
	MaxRetries         int
	InitialBackoff     time.Duration
	MaxBackoff         time.Duration
	BackoffMultiplier  float64
}

// DefaultFailoverConfig returns default failover configuration
func DefaultFailoverConfig() *FailoverConfig {
	return &FailoverConfig{
		FailureThreshold:  5,
		SuccessThreshold:  3,
		TimeoutDuration:   30 * time.Second,
		HalfOpenMaxCalls:  3,
		MaxRetries:        3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        5 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

// FailoverNode represents a node with failover information
type FailoverNode struct {
	*Node
	FailedAttempts    int
	LastFailureTime   time.Time
	ConsecutiveSuccesses int
	State             CircuitState
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	// CircuitClosed means the circuit is closed and requests can flow
	CircuitClosed CircuitState = iota
	// CircuitOpen means the circuit is open and requests are blocked
	CircuitOpen
	// CircuitHalfOpen means the circuit is testing if the service has recovered
	CircuitHalfOpen
)

// String returns the string representation of the circuit state
func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitOpen:
		return "open"
	case CircuitHalfOpen:
		return "half_open"
	default:
		return "unknown"
	}
}

// NewFailoverManager creates a new failover manager
func NewFailoverManager(logger *slog.Logger, config *FailoverConfig) *FailoverManager {
	if config == nil {
		config = DefaultFailoverConfig()
	}

	return &FailoverManager{
		nodes:           make(map[string]*FailoverNode),
		circuitBreakers: make(map[string]*CircuitBreaker),
		retriers:        make(map[string]*Retrier),
		logger:          logger,
		config:          config,
	}
}

// RegisterNode registers a node for failover management
func (fm *FailoverManager) RegisterNode(node *Node) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	fm.nodes[node.ID] = &FailoverNode{
		Node:  node,
		State: CircuitClosed,
	}

	fm.circuitBreakers[node.ID] = NewCircuitBreaker(fm.config)
	fm.retriers[node.ID] = NewRetrier(fm.config)
}

// UnregisterNode unregisters a node
func (fm *FailoverManager) UnregisterNode(nodeID string) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	delete(fm.nodes, nodeID)
	delete(fm.circuitBreakers, nodeID)
	delete(fm.retriers, nodeID)
}

// CanRoute checks if a request can be routed to the node
func (fm *FailoverManager) CanRoute(nodeID string) bool {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	cb, ok := fm.circuitBreakers[nodeID]
	if !ok {
		return false
	}

	return cb.Allow()
}

// RecordSuccess records a successful request
func (fm *FailoverManager) RecordSuccess(nodeID string) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	if cb, ok := fm.circuitBreakers[nodeID]; ok {
		cb.RecordSuccess()
	}

	if node, ok := fm.nodes[nodeID]; ok {
		node.ConsecutiveSuccesses++
		node.FailedAttempts = 0
	}
}

// RecordFailure records a failed request
func (fm *FailoverManager) RecordFailure(nodeID string, err error) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	if cb, ok := fm.circuitBreakers[nodeID]; ok {
		cb.RecordFailure()
	}

	if node, ok := fm.nodes[nodeID]; ok {
		node.FailedAttempts++
		node.LastFailureTime = time.Now()
		node.ConsecutiveSuccesses = 0
	}

	fm.logger.Warn("node failure recorded",
		"node_id", nodeID,
		"error", err,
	)
}

// GetCircuitState returns the circuit state for a node
func (fm *FailoverManager) GetCircuitState(nodeID string) (CircuitState, error) {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	cb, ok := fm.circuitBreakers[nodeID]
	if !ok {
		return CircuitClosed, errors.New("node not found")
	}

	return cb.State(), nil
}

// GetFailoverNode returns the failover node info
func (fm *FailoverManager) GetFailoverNode(nodeID string) (*FailoverNode, error) {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	node, ok := fm.nodes[nodeID]
	if !ok {
		return nil, errors.New("node not found")
	}

	return node, nil
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	mu                sync.Mutex
	state             CircuitState
	failures          int
	successes         int
	lastFailureTime   time.Time
	config            *FailoverConfig
	halfOpenCalls     int
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config *FailoverConfig) *CircuitBreaker {
	return &CircuitBreaker{
		state:  CircuitClosed,
		config: config,
	}
}

// Allow checks if a request is allowed
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		// Check if we should transition to half-open
		if time.Since(cb.lastFailureTime) > cb.config.TimeoutDuration {
			cb.state = CircuitHalfOpen
			cb.halfOpenCalls = 0
			return true
		}
		return false
	case CircuitHalfOpen:
		if cb.halfOpenCalls < cb.config.HalfOpenMaxCalls {
			cb.halfOpenCalls++
			return true
		}
		return false
	}

	return false
}

// RecordSuccess records a successful call
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		cb.failures = 0
	case CircuitHalfOpen:
		cb.successes++
		if cb.successes >= cb.config.SuccessThreshold {
			cb.state = CircuitClosed
			cb.failures = 0
			cb.successes = 0
		}
	}
}

// RecordFailure records a failed call
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.lastFailureTime = time.Now()

	switch cb.state {
	case CircuitClosed:
		cb.failures++
		if cb.failures >= cb.config.FailureThreshold {
			cb.state = CircuitOpen
		}
	case CircuitHalfOpen:
		cb.state = CircuitOpen
		cb.failures = 0
		cb.successes = 0
	}
}

// State returns the current state
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// Retrier handles retry logic
type Retrier struct {
	config *FailoverConfig
}

// NewRetrier creates a new retrier
func NewRetrier(config *FailoverConfig) *Retrier {
	return &Retrier{config: config}
}

// Execute executes a function with retry
func (r *Retrier) Execute(ctx context.Context, fn func() error) error {
	var err error
	backoff := r.config.InitialBackoff

	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}

			// Increase backoff
			backoff = time.Duration(float64(backoff) * r.config.BackoffMultiplier)
			if backoff > r.config.MaxBackoff {
				backoff = r.config.MaxBackoff
			}
		}

		err = fn()
		if err == nil {
			return nil
		}

		// Don't retry if context is cancelled
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}

	return err
}

// FailoverRouter routes requests with failover support
type FailoverRouter struct {
	lb       *LoadBalancer
	fm       *FailoverManager
	strategy RoutingStrategy
}

// NewFailoverRouter creates a new failover router
func NewFailoverRouter(lb *LoadBalancer, fm *FailoverManager, strategy RoutingStrategy) *FailoverRouter {
	return &FailoverRouter{
		lb:       lb,
		fm:       fm,
		strategy: strategy,
	}
}

// Route routes a request to an available node with failover
func (fr *FailoverRouter) Route(ctx context.Context, modelName string) (*Node, error) {
	// Get candidates from load balancer
	candidates := fr.lb.GetPool(modelName)
	if len(candidates) == 0 {
		return nil, errors.New("no nodes available for model")
	}

	// Filter healthy and available nodes
	available := make([]*Node, 0)
	for _, node := range candidates {
		if node.IsHealthy() && fr.fm.CanRoute(node.ID) {
			available = append(available, node)
		}
	}

	if len(available) == 0 {
		return nil, errors.New("no healthy nodes available")
	}

	// Select using strategy
	factory := NewStrategyFactory()
	strategy, _ := factory.GetStrategy(fr.strategy)
	selected, err := strategy.Select(available)
	if err != nil {
		return nil, err
	}

	return selected, nil
}

// RouteWithRetry routes a request with retry logic
func (fr *FailoverRouter) RouteWithRetry(ctx context.Context, modelName string, fn func(*Node) error) error {
	var lastErr error

	for attempt := 0; attempt < 3; attempt++ {
		node, err := fr.Route(ctx, modelName)
		if err != nil {
			return err
		}

		// Acquire connection
		fr.lb.AcquireConnection(node.ID)
		defer fr.lb.ReleaseConnection(node.ID)

		// Execute
		lastErr = fn(node)
		if lastErr == nil {
			// Success
			fr.fm.RecordSuccess(node.ID)
			return nil
		}

		// Failure
		fr.fm.RecordFailure(node.ID, lastErr)

		// Short delay before retry
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}

	return lastErr
}

// GetFailoverStats returns failover statistics
func (fr *FailoverRouter) GetFailoverStats() map[string]interface{} {
	nodes := fr.lb.GetAllNodes()
	stats := make(map[string]interface{})

	nodeStats := make([]map[string]interface{}, 0, len(nodes))
	for _, node := range nodes {
		state, _ := fr.fm.GetCircuitState(node.ID)
		failoverNode, _ := fr.fm.GetFailoverNode(node.ID)

		nodeStat := map[string]interface{}{
			"node_id":               node.ID,
			"circuit_state":         state.String(),
			"failed_attempts":       failoverNode.FailedAttempts,
			"consecutive_successes": failoverNode.ConsecutiveSuccesses,
			"last_failure_time":     failoverNode.LastFailureTime,
		}
		nodeStats = append(nodeStats, nodeStat)
	}

	stats["nodes"] = nodeStats
	return stats
}
