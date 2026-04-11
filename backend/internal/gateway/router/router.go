// Package router provides dynamic routing management for the API Gateway
// Supports provider-based routing, A/B testing, and weighted load balancing
package router

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Router manages dynamic routing configuration for AI model providers
type Router struct {
	routes        map[string]*Route
	providers     map[string]*Provider
	abTests       map[string]*ABTest
	mu            sync.RWMutex
	defaultRoute  string
}

// Route represents a routing rule
type Route struct {
	ID          string            `json:"id"`
	Path        string            `json:"path"`
	Methods     []string          `json:"methods"`
	Target      string            `json:"target"`
	Weight      int               `json:"weight"`
	Priority    int               `json:"priority"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	Enabled     bool              `json:"enabled"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Provider represents an AI model provider configuration
type Provider struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        ProviderType           `json:"type"`
	Endpoint    string                 `json:"endpoint"`
	APIKey      string                 `json:"api_key"`
	Models      []string               `json:"models"`
	Weight      int                    `json:"weight"`
	Timeout     time.Duration          `json:"timeout"`
	RetryConfig *RetryConfig           `json:"retry_config,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Enabled     bool                   `json:"enabled"`
	HealthCheck *HealthCheckConfig     `json:"health_check,omitempty"`
	Status      ProviderStatus         `json:"status"`
	LastUsed    time.Time              `json:"last_used"`
}

// ProviderType defines the type of AI provider
type ProviderType string

const (
	ProviderOpenAI      ProviderType = "openai"
	ProviderAnthropic   ProviderType = "anthropic"
	ProviderGemini      ProviderType = "gemini"
	ProviderAzure       ProviderType = "azure"
	ProviderBedrock     ProviderType = "bedrock"
	ProviderCohere      ProviderType = "cohere"
	ProviderMistral     ProviderType = "mistral"
	ProviderGroq        ProviderType = "groq"
	ProviderOllama      ProviderType = "ollama"
	ProviderVertex      ProviderType = "vertex"
	ProviderCustom      ProviderType = "custom"
)

// ProviderStatus represents the health status of a provider
type ProviderStatus string

const (
	ProviderStatusHealthy   ProviderStatus = "healthy"
	ProviderStatusUnhealthy ProviderStatus = "unhealthy"
	ProviderStatusUnknown   ProviderStatus = "unknown"
)

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxRetries  int           `json:"max_retries"`
	BackoffType string        `json:"backoff_type"` // "linear", "exponential"
	InitialWait time.Duration `json:"initial_wait"`
	MaxWait     time.Duration `json:"max_wait"`
}

// HealthCheckConfig defines health check settings
type HealthCheckConfig struct {
	Enabled  bool          `json:"enabled"`
	Interval time.Duration `json:"interval"`
	Timeout  time.Duration `json:"timeout"`
	Path     string        `json:"path"`
}

// ABTest represents an A/B test configuration
type ABTest struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Route       string            `json:"route"`
	Variants    []Variant         `json:"variants"`
	TrafficSplit map[string]int   `json:"traffic_split"` // variant_id -> percentage
	Enabled     bool              `json:"enabled"`
	StartTime   time.Time         `json:"start_time"`
	EndTime     *time.Time        `json:"end_time,omitempty"`
}

// Variant represents an A/B test variant
type Variant struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Target      string            `json:"target"`
	Weight      int               `json:"weight"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
}

// RoutingDecision represents the result of a routing decision
type RoutingDecision struct {
	Provider    string            `json:"provider"`
	Target      string            `json:"target"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	RouteID     string            `json:"route_id"`
	VariantID   string            `json:"variant_id,omitempty"`
}

// RoutingContext contains context for routing decisions
type RoutingContext struct {
	RequestID     string
	UserID        string
	Model         string
	Path          string
	Method        string
	Headers       map[string]string
	QueryParams   map[string]string
	ABTestGroup   string
}

// NewRouter creates a new router instance
func NewRouter() *Router {
	return &Router{
		routes:    make(map[string]*Route),
		providers: make(map[string]*Provider),
		abTests:   make(map[string]*ABTest),
	}
}

// RegisterRoute adds or updates a route
func (r *Router) RegisterRoute(route *Route) error {
	if route.ID == "" {
		return errors.New("route ID is required")
	}
	if route.Path == "" {
		return errors.New("route path is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	route.UpdatedAt = time.Now()
	if route.CreatedAt.IsZero() {
		route.CreatedAt = time.Now()
	}

	r.routes[route.ID] = route
	return nil
}

// GetRoute retrieves a route by ID
func (r *Router) GetRoute(id string) (*Route, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	route, exists := r.routes[id]
	if !exists {
		return nil, fmt.Errorf("route not found: %s", id)
	}
	return route, nil
}

// RemoveRoute removes a route
func (r *Router) RemoveRoute(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.routes[id]; !exists {
		return fmt.Errorf("route not found: %s", id)
	}

	delete(r.routes, id)
	return nil
}

// ListRoutes returns all routes
func (r *Router) ListRoutes() []*Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	routes := make([]*Route, 0, len(r.routes))
	for _, route := range r.routes {
		routes = append(routes, route)
	}
	return routes
}

// RegisterProvider adds or updates a provider
func (r *Router) RegisterProvider(provider *Provider) error {
	if provider.ID == "" {
		return errors.New("provider ID is required")
	}
	if provider.Endpoint == "" {
		return errors.New("provider endpoint is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Set defaults
	if provider.Weight == 0 {
		provider.Weight = 100
	}
	if provider.Timeout == 0 {
		provider.Timeout = 30 * time.Second
	}
	if provider.Status == "" {
		provider.Status = ProviderStatusUnknown
	}

	r.providers[provider.ID] = provider
	return nil
}

// GetProvider retrieves a provider by ID
func (r *Router) GetProvider(id string) (*Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	provider, exists := r.providers[id]
	if !exists {
		return nil, fmt.Errorf("provider not found: %s", id)
	}
	return provider, nil
}

// ListProviders returns all providers
func (r *Router) ListProviders() []*Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]*Provider, 0, len(r.providers))
	for _, provider := range r.providers {
		providers = append(providers, provider)
	}
	return providers
}

// ListHealthyProviders returns only healthy providers
func (r *Router) ListHealthyProviders() []*Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]*Provider, 0)
	for _, provider := range r.providers {
		if provider.Enabled && provider.Status == ProviderStatusHealthy {
			providers = append(providers, provider)
		}
	}
	return providers
}

// UpdateProviderStatus updates the health status of a provider
func (r *Router) UpdateProviderStatus(id string, status ProviderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	provider, exists := r.providers[id]
	if !exists {
		return fmt.Errorf("provider not found: %s", id)
	}

	provider.Status = status
	provider.LastUsed = time.Now()
	return nil
}

// Route selects a provider based on routing rules and context
func (r *Router) Route(ctx context.Context, rc *RoutingContext) (*RoutingDecision, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 1. Check for A/B test assignment
	if variant := r.selectABTestVariant(rc); variant != nil {
		return &RoutingDecision{
			Provider:    variant.Target,
			Target:      r.getProviderEndpoint(variant.Target),
			Headers:     variant.Headers,
			QueryParams: variant.QueryParams,
			RouteID:     rc.Path,
			VariantID:   variant.ID,
		}, nil
	}

	// 2. Find matching route
	route := r.findMatchingRoute(rc)
	if route == nil {
		return nil, fmt.Errorf("no matching route found for path: %s", rc.Path)
	}

	// 3. Select provider based on weights
	provider := r.selectWeightedProvider(rc.Model)
	if provider == nil {
		return nil, fmt.Errorf("no available provider for model: %s", rc.Model)
	}

	return &RoutingDecision{
		Provider:    provider.ID,
		Target:      provider.Endpoint,
		Headers:     mergeHeaders(route.Headers, provider.Metadata),
		QueryParams: route.QueryParams,
		RouteID:     route.ID,
	}, nil
}

// findMatchingRoute finds the best matching route for the request
func (r *Router) findMatchingRoute(rc *RoutingContext) *Route {
	var bestRoute *Route
	bestPriority := -1

	for _, route := range r.routes {
		if !route.Enabled {
			continue
		}
		if !r.matchesPath(route, rc.Path) {
			continue
		}
		if !r.matchesMethod(route, rc.Method) {
			continue
		}
		if route.Priority > bestPriority {
			bestRoute = route
			bestPriority = route.Priority
		}
	}

	return bestRoute
}

// matchesPath checks if a route matches the request path
func (r *Router) matchesPath(route *Route, path string) bool {
	// Simple prefix matching - can be extended to support patterns
	return len(path) >= len(route.Path) && path[:len(route.Path)] == route.Path
}

// matchesMethod checks if a route matches the request method
func (r *Router) matchesMethod(route *Route, method string) bool {
	if len(route.Methods) == 0 {
		return true
	}
	for _, m := range route.Methods {
		if m == method || m == "*" {
			return true
		}
	}
	return false
}

// selectWeightedProvider selects a provider based on weighted random selection
func (r *Router) selectWeightedProvider(model string) *Provider {
	var candidates []*Provider
	var totalWeight int

	for _, provider := range r.providers {
		if !provider.Enabled || provider.Status != ProviderStatusHealthy {
			continue
		}
		if model != "" && !r.providerSupportsModel(provider, model) {
			continue
		}
		candidates = append(candidates, provider)
		totalWeight += provider.Weight
	}

	if len(candidates) == 0 {
		return nil
	}

	// Weighted random selection
	target := rand.Intn(totalWeight)
	current := 0
	for _, provider := range candidates {
		current += provider.Weight
		if current > target {
			return provider
		}
	}

	return candidates[0]
}

// providerSupportsModel checks if a provider supports a specific model
func (r *Router) providerSupportsModel(provider *Provider, model string) bool {
	for _, m := range provider.Models {
		if m == model || m == "*" {
			return true
		}
	}
	return false
}

// selectABTestVariant selects a variant for A/B testing
func (r *Router) selectABTestVariant(rc *RoutingContext) *Variant {
	for _, abTest := range r.abTests {
		if !abTest.Enabled {
			continue
		}
		if abTest.StartTime.After(time.Now()) {
			continue
		}
		if abTest.EndTime != nil && abTest.EndTime.Before(time.Now()) {
			continue
		}

		// Check if user is already assigned to a variant
		if rc.ABTestGroup != "" {
			for _, variant := range abTest.Variants {
				if variant.ID == rc.ABTestGroup {
					return &variant
				}
			}
		}

		// Randomly assign to a variant based on traffic split
		target := rand.Intn(100)
		cumulative := 0
		for _, variant := range abTest.Variants {
			weight := abTest.TrafficSplit[variant.ID]
			cumulative += weight
			if target < cumulative {
				return &variant
			}
		}
	}
	return nil
}

// getProviderEndpoint retrieves the endpoint for a provider
func (r *Router) getProviderEndpoint(id string) string {
	provider, exists := r.providers[id]
	if !exists {
		return ""
	}
	return provider.Endpoint
}

// mergeHeaders merges route headers with provider metadata
func mergeHeaders(routeHeaders map[string]string, providerMetadata map[string]interface{}) map[string]string {
	result := make(map[string]string)
	for k, v := range routeHeaders {
		result[k] = v
	}
	// Add provider-specific headers from metadata
	if headers, ok := providerMetadata["headers"].(map[string]string); ok {
		for k, v := range headers {
			if result[k] == "" {
				result[k] = v
			}
		}
	}
	return result
}

// CreateABTest creates a new A/B test
func (r *Router) CreateABTest(test *ABTest) error {
	if test.ID == "" {
		return errors.New("A/B test ID is required")
	}
	if len(test.Variants) < 2 {
		return errors.New("at least 2 variants required for A/B test")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.abTests[test.ID] = test
	return nil
}

// GetABTest retrieves an A/B test by ID
func (r *Router) GetABTest(id string) (*ABTest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	test, exists := r.abTests[id]
	if !exists {
		return nil, fmt.Errorf("A/B test not found: %s", id)
	}
	return test, nil
}

// ListABTests returns all A/B tests
func (r *Router) ListABTests() []*ABTest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tests := make([]*ABTest, 0, len(r.abTests))
	for _, test := range r.abTests {
		tests = append(tests, test)
	}
	return tests
}

// ModelRouter handles model-specific routing
type ModelRouter struct {
	*Router
	modelMappings map[string]string // model_alias -> actual_model
}

// NewModelRouter creates a new model router
func NewModelRouter() *ModelRouter {
	return &ModelRouter{
		Router:        NewRouter(),
		modelMappings: make(map[string]string),
	}
}

// RegisterModelMapping registers a model alias mapping
func (mr *ModelRouter) RegisterModelMapping(alias, actualModel string) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	mr.modelMappings[alias] = actualModel
}

// ResolveModel resolves a model alias to the actual model
func (mr *ModelRouter) ResolveModel(alias string) string {
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	
	if actual, exists := mr.modelMappings[alias]; exists {
		return actual
	}
	return alias
}
