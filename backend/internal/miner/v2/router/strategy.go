// Package router provides routing strategies for miner v2
package router

import (
	"errors"
	"math"
	"math/rand"
	"sync"
	"time"
)

// RoutingStrategy represents the routing strategy type
type RoutingStrategy string

const (
	// StrategyLowestPrice routes to the lowest price node
	StrategyLowestPrice RoutingStrategy = "lowest_price"
	// StrategyLowestLatency routes to the lowest latency node
	StrategyLowestLatency RoutingStrategy = "lowest_latency"
	// StrategyHighestAvailability routes to the most available node
	StrategyHighestAvailability RoutingStrategy = "highest_availability"
	// StrategyBalanced uses a balanced scoring approach
	StrategyBalanced RoutingStrategy = "balanced"
	// StrategyRoundRobin uses round-robin selection
	StrategyRoundRobin RoutingStrategy = "round_robin"
	// StrategyRandom uses random selection
	StrategyRandom RoutingStrategy = "random"
)

// Strategy defines the interface for routing strategies
type Strategy interface {
	// Select selects the best node from candidates
	Select(candidates []*Node) (*Node, error)
	// Name returns the strategy name
	Name() string
}

// Node represents a miner node for routing
type Node struct {
	ID            string    `json:"id"`
	MinerID       string    `json:"miner_id"`
	Endpoint      string    `json:"endpoint"`
	ModelName     string    `json:"model_name"`
	Status        string    `json:"status"`
	Latency       int64     `json:"latency"`        // ms
	SuccessRate   float64   `json:"success_rate"`   // 0-1
	QPS           int       `json:"qps"`
	MaxQPS        int       `json:"max_qps"`
	Price         float64   `json:"price"`          // AIT per 1K tokens
	Reputation    float64   `json:"reputation"`     // 0-100
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

// IsHealthy checks if the node is healthy
func (n *Node) IsHealthy() bool {
	return n.Status == "online" &&
		n.QPS < n.MaxQPS &&
		time.Since(n.LastHeartbeat) < 30*time.Second
}

// LowestPriceStrategy selects the node with the lowest price
type LowestPriceStrategy struct{}

// Name returns the strategy name
func (s *LowestPriceStrategy) Name() string {
	return string(StrategyLowestPrice)
}

// Select selects the node with the lowest price
func (s *LowestPriceStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	var best *Node
	lowestPrice := math.MaxFloat64

	for _, node := range candidates {
		if !node.IsHealthy() {
			continue
		}
		if node.Price < lowestPrice {
			lowestPrice = node.Price
			best = node
		}
	}

	if best == nil {
		return nil, errors.New("no healthy candidates available")
	}

	return best, nil
}

// LowestLatencyStrategy selects the node with the lowest latency
type LowestLatencyStrategy struct{}

// Name returns the strategy name
func (s *LowestLatencyStrategy) Name() string {
	return string(StrategyLowestLatency)
}

// Select selects the node with the lowest latency
func (s *LowestLatencyStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	var best *Node
	lowestLatency := int64(math.MaxInt64)

	for _, node := range candidates {
		if !node.IsHealthy() {
			continue
		}
		if node.Latency < lowestLatency {
			lowestLatency = node.Latency
			best = node
		}
	}

	if best == nil {
		return nil, errors.New("no healthy candidates available")
	}

	return best, nil
}

// HighestAvailabilityStrategy selects the node with the highest availability
type HighestAvailabilityStrategy struct{}

// Name returns the strategy name
func (s *HighestAvailabilityStrategy) Name() string {
	return string(StrategyHighestAvailability)
}

// Select selects the node with the highest availability
func (s *HighestAvailabilityStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	var best *Node
	highestAvailability := -1.0

	for _, node := range candidates {
		if !node.IsHealthy() {
			continue
		}
		// Calculate availability as remaining capacity
		availability := float64(node.MaxQPS-node.QPS) / float64(node.MaxQPS)
		if availability > highestAvailability {
			highestAvailability = availability
			best = node
		}
	}

	if best == nil {
		return nil, errors.New("no healthy candidates available")
	}

	return best, nil
}

// BalancedStrategy uses a weighted scoring approach
type BalancedStrategy struct {
	// Weights for different factors (should sum to 1.0)
	PriceWeight       float64
	LatencyWeight     float64
	AvailabilityWeight float64
	SuccessRateWeight float64
	ReputationWeight  float64
}

// NewBalancedStrategy creates a new balanced strategy with default weights
func NewBalancedStrategy() *BalancedStrategy {
	return &BalancedStrategy{
		PriceWeight:        0.3,
		LatencyWeight:      0.2,
		AvailabilityWeight: 0.2,
		SuccessRateWeight:  0.2,
		ReputationWeight:   0.1,
	}
}

// Name returns the strategy name
func (s *BalancedStrategy) Name() string {
	return string(StrategyBalanced)
}

// Select selects the node with the highest balanced score
func (s *BalancedStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	// Filter healthy nodes
	healthy := make([]*Node, 0)
	for _, node := range candidates {
		if node.IsHealthy() {
			healthy = append(healthy, node)
		}
	}

	if len(healthy) == 0 {
		return nil, errors.New("no healthy candidates available")
	}

	// Calculate max values for normalization
	maxPrice := getMaxPrice(healthy)
	maxLatency := getMaxLatency(healthy)

	var best *Node
	bestScore := -1.0

	for _, node := range candidates {
		// Calculate normalized scores (higher is better)
		priceScore := 1.0 - (node.Price / maxPrice)
		latencyScore := 1.0 - (float64(node.Latency) / float64(maxLatency))
		availabilityScore := float64(node.MaxQPS-node.QPS) / float64(node.MaxQPS)
		successScore := node.SuccessRate
		reputationScore := node.Reputation / 100.0

		// Weighted sum
		score := priceScore*s.PriceWeight +
			latencyScore*s.LatencyWeight +
			availabilityScore*s.AvailabilityWeight +
			successScore*s.SuccessRateWeight +
			reputationScore*s.ReputationWeight

		if score > bestScore {
			bestScore = score
			best = node
		}
	}

	if best == nil {
		return nil, errors.New("no suitable candidate found")
	}

	return best, nil
}

// RoundRobinStrategy uses round-robin selection
type RoundRobinStrategy struct {
	mu     sync.Mutex
	next   int
}

// Name returns the strategy name
func (s *RoundRobinStrategy) Name() string {
	return string(StrategyRoundRobin)
}

// Select selects the next node in round-robin fashion
func (s *RoundRobinStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Filter healthy nodes
	healthy := make([]*Node, 0)
	for _, node := range candidates {
		if node.IsHealthy() {
			healthy = append(healthy, node)
		}
	}

	if len(healthy) == 0 {
		return nil, errors.New("no healthy candidates available")
	}

	// Select next node
	selected := healthy[s.next%len(healthy)]
	s.next++

	return selected, nil
}

// RandomStrategy uses random selection
type RandomStrategy struct {
	rng *rand.Rand
}

// NewRandomStrategy creates a new random strategy
func NewRandomStrategy() *RandomStrategy {
	return &RandomStrategy{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name returns the strategy name
func (s *RandomStrategy) Name() string {
	return string(StrategyRandom)
}

// Select selects a random healthy node
func (s *RandomStrategy) Select(candidates []*Node) (*Node, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no candidates available")
	}

	// Filter healthy nodes
	healthy := make([]*Node, 0)
	for _, node := range candidates {
		if node.IsHealthy() {
			healthy = append(healthy, node)
		}
	}

	if len(healthy) == 0 {
		return nil, errors.New("no healthy candidates available")
	}

	// Select random node
	idx := s.rng.Intn(len(healthy))
	return healthy[idx], nil
}

// StrategyFactory creates routing strategies
type StrategyFactory struct {
	strategies map[RoutingStrategy]Strategy
}

// NewStrategyFactory creates a new strategy factory
func NewStrategyFactory() *StrategyFactory {
	return &StrategyFactory{
		strategies: map[RoutingStrategy]Strategy{
			StrategyLowestPrice:         &LowestPriceStrategy{},
			StrategyLowestLatency:       &LowestLatencyStrategy{},
			StrategyHighestAvailability: &HighestAvailabilityStrategy{},
			StrategyBalanced:            NewBalancedStrategy(),
			StrategyRoundRobin:          &RoundRobinStrategy{},
			StrategyRandom:              NewRandomStrategy(),
		},
	}
}

// GetStrategy returns a strategy by name
func (f *StrategyFactory) GetStrategy(name RoutingStrategy) (Strategy, error) {
	strategy, ok := f.strategies[name]
	if !ok {
		return nil, errors.New("unknown strategy")
	}
	return strategy, nil
}

// RegisterStrategy registers a custom strategy
func (f *StrategyFactory) RegisterStrategy(name RoutingStrategy, strategy Strategy) {
	f.strategies[name] = strategy
}

// Helper functions

func getMaxPrice(nodes []*Node) float64 {
	max := 0.0
	for _, node := range nodes {
		if node.Price > max {
			max = node.Price
		}
	}
	if max == 0 {
		return 1.0
	}
	return max
}

func getMaxLatency(nodes []*Node) int64 {
	max := int64(0)
	for _, node := range nodes {
		if node.Latency > max {
			max = node.Latency
		}
	}
	if max == 0 {
		return 1
	}
	return max
}
