// Package router provides load balancing for miner v2
package router

import (
	"errors"
	"sync"
	"time"
)

// LoadBalancer provides load balancing functionality
type LoadBalancer struct {
	mu          sync.RWMutex
	nodes       map[string]*Node       // nodeID -> Node
	pools       map[string][]*Node     // modelName -> nodes
	weights     map[string]int         // nodeID -> weight
	connections map[string]int64       // nodeID -> active connections

	strategy  Strategy
	factory   *StrategyFactory
}

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(strategyName RoutingStrategy) (*LoadBalancer, error) {
	factory := NewStrategyFactory()
	strategy, err := factory.GetStrategy(strategyName)
	if err != nil {
		return nil, err
	}

	return &LoadBalancer{
		nodes:       make(map[string]*Node),
		pools:       make(map[string][]*Node),
		weights:     make(map[string]int),
		connections: make(map[string]int64),
		strategy:    strategy,
		factory:     factory,
	}, nil
}

// RegisterNode registers a node with the load balancer
func (lb *LoadBalancer) RegisterNode(node *Node) error {
	if node == nil || node.ID == "" {
		return errors.New("invalid node")
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Add to nodes map
	lb.nodes[node.ID] = node

	// Add to model pool
	lb.pools[node.ModelName] = append(lb.pools[node.ModelName], node)

	// Set default weight
	if lb.weights[node.ID] == 0 {
		lb.weights[node.ID] = 1
	}

	return nil
}

// UnregisterNode unregisters a node from the load balancer
func (lb *LoadBalancer) UnregisterNode(nodeID string) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	node, ok := lb.nodes[nodeID]
	if !ok {
		return errors.New("node not found")
	}

	// Remove from nodes map
	delete(lb.nodes, nodeID)

	// Remove from model pool
	pool := lb.pools[node.ModelName]
	for i, n := range pool {
		if n.ID == nodeID {
			lb.pools[node.ModelName] = append(pool[:i], pool[i+1:]...)
			break
		}
	}

	// Remove weight
	delete(lb.weights, nodeID)

	// Remove connections
	delete(lb.connections, nodeID)

	return nil
}

// SelectNode selects a node for the given model
func (lb *LoadBalancer) SelectNode(modelName string) (*Node, error) {
	lb.mu.RLock()
	pool := lb.pools[modelName]
	lb.mu.RUnlock()

	if len(pool) == 0 {
		return nil, errors.New("no nodes available for model")
	}

	// Create a copy of the pool for selection
	candidates := make([]*Node, len(pool))
	copy(candidates, pool)

	// Use strategy to select
	return lb.strategy.Select(candidates)
}

// SelectNodeWithStrategy selects a node using a specific strategy
func (lb *LoadBalancer) SelectNodeWithStrategy(modelName string, strategyName RoutingStrategy) (*Node, error) {
	strategy, err := lb.factory.GetStrategy(strategyName)
	if err != nil {
		return nil, err
	}

	lb.mu.RLock()
	pool := lb.pools[modelName]
	lb.mu.RUnlock()

	if len(pool) == 0 {
		return nil, errors.New("no nodes available for model")
	}

	candidates := make([]*Node, len(pool))
	copy(candidates, pool)

	return strategy.Select(candidates)
}

// AcquireConnection increments the active connection count for a node
func (lb *LoadBalancer) AcquireConnection(nodeID string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.connections[nodeID]++
}

// ReleaseConnection decrements the active connection count for a node
func (lb *LoadBalancer) ReleaseConnection(nodeID string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.connections[nodeID]--
}

// GetActiveConnections returns the active connection count for a node
func (lb *LoadBalancer) GetActiveConnections(nodeID string) int64 {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return lb.connections[nodeID]
}

// UpdateNodeWeight updates the weight of a node
func (lb *LoadBalancer) UpdateNodeWeight(nodeID string, weight int) error {
	if weight < 1 {
		return errors.New("weight must be at least 1")
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	if _, ok := lb.nodes[nodeID]; !ok {
		return errors.New("node not found")
	}

	lb.weights[nodeID] = weight
	return nil
}

// UpdateNodeStatus updates the status of a node
func (lb *LoadBalancer) UpdateNodeStatus(nodeID string, status string) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	node, ok := lb.nodes[nodeID]
	if !ok {
		return errors.New("node not found")
	}

	node.Status = status
	return nil
}

// UpdateNodeMetrics updates the metrics of a node
func (lb *LoadBalancer) UpdateNodeMetrics(nodeID string, latency int64, qps int, successRate float64) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	node, ok := lb.nodes[nodeID]
	if !ok {
		return errors.New("node not found")
	}

	node.Latency = latency
	node.QPS = qps
	node.SuccessRate = successRate
	node.LastHeartbeat = time.Now()

	return nil
}

// GetPool returns the node pool for a model
func (lb *LoadBalancer) GetPool(modelName string) []*Node {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	pool := make([]*Node, len(lb.pools[modelName]))
	copy(pool, lb.pools[modelName])
	return pool
}

// GetAllNodes returns all registered nodes
func (lb *LoadBalancer) GetAllNodes() []*Node {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	nodes := make([]*Node, 0, len(lb.nodes))
	for _, node := range lb.nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// SetStrategy changes the load balancing strategy
func (lb *LoadBalancer) SetStrategy(strategyName RoutingStrategy) error {
	strategy, err := lb.factory.GetStrategy(strategyName)
	if err != nil {
		return err
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.strategy = strategy
	return nil
}

// WeightedRoundRobin provides weighted round-robin load balancing
type WeightedRoundRobin struct {
	mu       sync.Mutex
	nodes    []*WeightedNode
	current  int
	cw       int
}

// WeightedNode represents a node with weight
type WeightedNode struct {
	*Node
	Weight         int
	CurrentWeight  int
}

// NewWeightedRoundRobin creates a new weighted round-robin balancer
func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{
		nodes: make([]*WeightedNode, 0),
	}
}

// AddNode adds a weighted node
func (wrr *WeightedRoundRobin) AddNode(node *Node, weight int) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	wrr.nodes = append(wrr.nodes, &WeightedNode{
		Node:   node,
		Weight: weight,
	})
}

// RemoveNode removes a node
func (wrr *WeightedRoundRobin) RemoveNode(nodeID string) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	for i, node := range wrr.nodes {
		if node.ID == nodeID {
			wrr.nodes = append(wrr.nodes[:i], wrr.nodes[i+1:]...)
			break
		}
	}
}

// Next returns the next node using weighted round-robin algorithm
func (wrr *WeightedRoundRobin) Next() *Node {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	if len(wrr.nodes) == 0 {
		return nil
	}

	// Smooth weighted round-robin algorithm
	for {
		wrr.current = (wrr.current + 1) % len(wrr.nodes)
		if wrr.current == 0 {
			wrr.cw = wrr.cw - 1
			if wrr.cw <= 0 {
				wrr.cw = wrr.getMaxWeight()
				if wrr.cw == 0 {
					return nil
				}
			}
		}

		node := wrr.nodes[wrr.current]
		if node.Weight >= wrr.cw {
			return node.Node
		}
	}
}

func (wrr *WeightedRoundRobin) getMaxWeight() int {
	max := 0
	for _, node := range wrr.nodes {
		if node.Weight > max {
			max = node.Weight
		}
	}
	return max
}

// LeastConnections provides least connections load balancing
type LeastConnections struct {
	mu          sync.RWMutex
	nodes       map[string]*Node
	connections map[string]int64
}

// NewLeastConnections creates a new least connections balancer
func NewLeastConnections() *LeastConnections {
	return &LeastConnections{
		nodes:       make(map[string]*Node),
		connections: make(map[string]int64),
	}
}

// AddNode adds a node
func (lc *LeastConnections) AddNode(node *Node) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	lc.nodes[node.ID] = node
	lc.connections[node.ID] = 0
}

// RemoveNode removes a node
func (lc *LeastConnections) RemoveNode(nodeID string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	delete(lc.nodes, nodeID)
	delete(lc.connections, nodeID)
}

// Select selects the node with the least connections
func (lc *LeastConnections) Select() *Node {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var selected *Node
	minConnections := int64(^uint64(0) >> 1) // MaxInt64

	for id, node := range lc.nodes {
		if !node.IsHealthy() {
			continue
		}
		if lc.connections[id] < minConnections {
			minConnections = lc.connections[id]
			selected = node
		}
	}

	return selected
}

// Acquire increments connection count
func (lc *LeastConnections) Acquire(nodeID string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	lc.connections[nodeID]++
}

// Release decrements connection count
func (lc *LeastConnections) Release(nodeID string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	if lc.connections[nodeID] > 0 {
		lc.connections[nodeID]--
	}
}

// LoadBalancerStats represents load balancer statistics
type LoadBalancerStats struct {
	TotalNodes      int            `json:"total_nodes"`
	HealthyNodes    int            `json:"healthy_nodes"`
	TotalRequests   int64          `json:"total_requests"`
	ActiveConnections int64        `json:"active_connections"`
	NodeStats       []NodeStats    `json:"node_stats"`
}

// NodeStats represents statistics for a node
type NodeStats struct {
	NodeID            string  `json:"node_id"`
	Weight            int     `json:"weight"`
	ActiveConnections int64   `json:"active_connections"`
	QPS               int     `json:"qps"`
	Latency           int64   `json:"latency"`
	SuccessRate       float64 `json:"success_rate"`
}

// GetStats returns load balancer statistics
func (lb *LoadBalancer) GetStats() *LoadBalancerStats {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	stats := &LoadBalancerStats{
		TotalNodes:    len(lb.nodes),
		NodeStats:     make([]NodeStats, 0, len(lb.nodes)),
	}

	for id, node := range lb.nodes {
		if node.IsHealthy() {
			stats.HealthyNodes++
		}

		nodeStats := NodeStats{
			NodeID:            id,
			Weight:            lb.weights[id],
			ActiveConnections: lb.GetActiveConnections(id),
			QPS:               node.QPS,
			Latency:           node.Latency,
			SuccessRate:       node.SuccessRate,
		}
		stats.NodeStats = append(stats.NodeStats, nodeStats)
		stats.ActiveConnections += lb.GetActiveConnections(id)
	}

	return stats
}

// HealthChecker performs health checks on nodes
type HealthChecker struct {
	lb        *LoadBalancer
	interval  time.Duration
	stopCh    chan struct{}
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(lb *LoadBalancer, interval time.Duration) *HealthChecker {
	return &HealthChecker{
		lb:       lb,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Start starts the health checker
func (hc *HealthChecker) Start() {
	ticker := time.NewTicker(hc.interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				hc.checkAll()
			case <-hc.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
}

// Stop stops the health checker
func (hc *HealthChecker) Stop() {
	close(hc.stopCh)
}

func (hc *HealthChecker) checkAll() {
	nodes := hc.lb.GetAllNodes()
	for _, node := range nodes {
		go hc.checkNode(node)
	}
}

func (hc *HealthChecker) checkNode(node *Node) {
	// In a real implementation, this would ping the node
	// For now, just update the heartbeat
	node.LastHeartbeat = time.Now()
}
