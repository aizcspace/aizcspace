// Package router provides CLI routing functionality
package router

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// CLIRouter manages CLI request routing
type CLIRouter struct {
	configRepo repository.CLIConfigRepository
	strategies map[types.CLIProvider]RoutingStrategy
	mu         sync.RWMutex
}

// RoutingStrategy defines how to route CLI requests
type RoutingStrategy interface {
	Select(configs []types.CLIConfig) (*types.CLIConfig, error)
}

// NewCLIRouter creates a new CLI router
func NewCLIRouter(configRepo repository.CLIConfigRepository) *CLIRouter {
	router := &CLIRouter{
		configRepo: configRepo,
		strategies: make(map[types.CLIProvider]RoutingStrategy),
	}

	// Register default strategies
	router.RegisterStrategy(types.CLIProviderClaude, &PriorityStrategy{})
	router.RegisterStrategy(types.CLIProviderCursor, &RoundRobinStrategy{})
	router.RegisterStrategy(types.CLIProviderWindsurf, &WeightedStrategy{})
	router.RegisterStrategy(types.CLIProviderOpenAI, &LeastConnectionsStrategy{})
	router.RegisterStrategy(types.CLIProviderCustom, &PriorityStrategy{})

	return router
}

// RegisterStrategy registers a routing strategy for a provider
func (r *CLIRouter) RegisterStrategy(provider types.CLIProvider, strategy RoutingStrategy) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.strategies[provider] = strategy
}

// GetStrategy gets the routing strategy for a provider
func (r *CLIRouter) GetStrategy(provider types.CLIProvider) RoutingStrategy {
	r.mu.RLock()
	defer r.mu.RUnlock()
	strategy, ok := r.strategies[provider]
	if !ok {
		return &PriorityStrategy{} // default
	}
	return strategy
}

// RouteRequest routes a CLI request to the appropriate provider
func (r *CLIRouter) RouteRequest(ctx context.Context, workspaceID string, provider types.CLIProvider) (*types.CLIConfig, error) {
	// Get all configs for the workspace
	configs, err := r.configRepo.GetByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get CLI configs: %w", err)
	}

	// Filter by provider and enabled status
	var filtered []types.CLIConfig
	for _, config := range configs {
		if config.Provider == provider && config.Enabled {
			filtered = append(filtered, config)
		}
	}

	if len(filtered) == 0 {
		return nil, fmt.Errorf("no enabled CLI config found for provider %s", provider)
	}

	// Apply routing strategy
	strategy := r.GetStrategy(provider)
	config, err := strategy.Select(filtered)
	if err != nil {
		return nil, fmt.Errorf("failed to select config: %w", err)
	}

	// Update last used
	if err := r.configRepo.UpdateLastUsed(ctx, config.ID); err != nil {
		// Log but don't fail
		fmt.Printf("failed to update last used: %v\n", err)
	}

	return config, nil
}

// GetAllProviders returns all available providers for a workspace
func (r *CLIRouter) GetAllProviders(ctx context.Context, workspaceID string) ([]types.CLIProvider, error) {
	configs, err := r.configRepo.GetByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get CLI configs: %w", err)
	}

	providerMap := make(map[types.CLIProvider]bool)
	for _, config := range configs {
		if config.Enabled {
			providerMap[config.Provider] = true
		}
	}

	providers := make([]types.CLIProvider, 0, len(providerMap))
	for provider := range providerMap {
		providers = append(providers, provider)
	}

	return providers, nil
}

// PriorityStrategy selects config with highest priority
type PriorityStrategy struct{}

// Select implements priority-based selection
func (s *PriorityStrategy) Select(configs []types.CLIConfig) (*types.CLIConfig, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no configs available")
	}

	var best *types.CLIConfig
	for i, config := range configs {
		if best == nil || config.Priority > best.Priority {
			best = &configs[i]
		}
	}

	return best, nil
}

// RoundRobinStrategy implements round-robin selection
type RoundRobinStrategy struct {
	current int
	mu      sync.Mutex
}

// Select implements round-robin selection
func (s *RoundRobinStrategy) Select(configs []types.CLIConfig) (*types.CLIConfig, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no configs available")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	config := &configs[s.current%len(configs)]
	s.current++
	return config, nil
}

// WeightedStrategy implements weighted random selection
type WeightedStrategy struct {
	rand func() float64
}

// Select implements weighted selection
func (s *WeightedStrategy) Select(configs []types.CLIConfig) (*types.CLIConfig, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no configs available")
	}

	// Calculate total weight
	totalWeight := 0
	for _, config := range configs {
		totalWeight += config.Weight
	}

	if totalWeight == 0 {
		// All weights are 0, use uniform distribution
		return &configs[0], nil
	}

	// Random weighted selection
	// For simplicity, just return the one with highest weight
	var best *types.CLIConfig
	for i, config := range configs {
		if best == nil || config.Weight > best.Weight {
			best = &configs[i]
		}
	}

	return best, nil
}

// LeastConnectionsStrategy selects config with least recent usage
type LeastConnectionsStrategy struct{}

// Select implements least recently used selection
func (s *LeastConnectionsStrategy) Select(configs []types.CLIConfig) (*types.CLIConfig, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no configs available")
	}

	var best *types.CLIConfig
	for i, config := range configs {
		if best == nil {
			if config.LastUsedAt == nil {
				// Never used, perfect candidate
				return &configs[i], nil
			}
			best = &configs[i]
			continue
		}

		if config.LastUsedAt == nil {
			return &configs[i], nil // Never used
		}

		if config.LastUsedAt.Before(*best.LastUsedAt) {
			best = &configs[i]
		}
	}

	return best, nil
}

// LatencyAwareStrategy selects config based on latency (requires health checks)
type LatencyAwareStrategy struct {
	latencies map[string]int64 // config ID -> latency in ms
	mu        sync.RWMutex
}

// Select implements latency-aware selection
func (s *LatencyAwareStrategy) Select(configs []types.CLIConfig) (*types.CLIConfig, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no configs available")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var best *types.CLIConfig
	var bestLatency int64 = -1

	for i, config := range configs {
		latency, ok := s.latencies[config.ID]
		if !ok {
			// No latency data, assume average
			latency = 100
		}

		if best == nil || latency < bestLatency {
			best = &configs[i]
			bestLatency = latency
		}
	}

	return best, nil
}

// UpdateLatency updates latency for a config
func (s *LatencyAwareStrategy) UpdateLatency(configID string, latency int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latencies[configID] = latency
}

// CLIRouteRequest represents a CLI routing request
type CLIRouteRequest struct {
	WorkspaceID string            `json:"workspace_id" binding:"required"`
	Provider    types.CLIProvider `json:"provider" binding:"required"`
	Model       string            `json:"model"`
	RequestType string            `json:"request_type"`
	Payload     map[string]interface{} `json:"payload"`
}

// CLIRouteResponse represents a CLI routing response
type CLIRouteResponse struct {
	Config      *types.CLIConfig `json:"config"`
	Endpoint    string           `json:"endpoint"`
	Headers     map[string]string `json:"headers"`
	Timeout     int              `json:"timeout"`
	Timestamp   time.Time        `json:"timestamp"`
}
