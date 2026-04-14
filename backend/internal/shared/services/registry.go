// Package services provides shared service registry for multi-user platform
package services

import (
	"fmt"
	"sync"

	"gaas-platform/backend/internal/shared/marketdata"
)

// Registry manages shared platform services
type Registry struct {
	mu sync.RWMutex

	// Shared services
	marketDataService *marketdata.Service

	// Service providers by user
	userServices map[string]*UserServices
}

// UserServices contains services specific to a user
type UserServices struct {
	UserID           string
	MarketDataAPIKey string
	TradingAPIKey    string
	Config           map[string]interface{}
}

// NewRegistry creates a new service registry
func NewRegistry() *Registry {
	return &Registry{
		marketDataService: marketdata.NewService(marketdata.NewMockProvider()),
		userServices:      make(map[string]*UserServices),
	}
}

// GetMarketDataService returns the shared market data service
func (r *Registry) GetMarketDataService() *marketdata.Service {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.marketDataService
}

// SetMarketDataProvider sets the market data provider for all users
func (r *Registry) SetMarketDataProvider(provider marketdata.Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.marketDataService.SetProvider(provider)
}

// RegisterUserServices registers services for a user
func (r *Registry) RegisterUserServices(userID string, services *UserServices) {
	r.mu.Lock()
	defer r.mu.Unlock()
	services.UserID = userID
	r.userServices[userID] = services
}

// GetUserServices gets services for a user
func (r *Registry) GetUserServices(userID string) (*UserServices, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services, ok := r.userServices[userID]
	if !ok {
		return nil, fmt.Errorf("user services not found: %s", userID)
	}
	return services, nil
}

// RemoveUserServices removes services for a user
func (r *Registry) RemoveUserServices(userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.userServices, userID)
}

// Global registry instance
var globalRegistry *Registry
var globalOnce sync.Once

// GetGlobalRegistry returns the global service registry
func GetGlobalRegistry() *Registry {
	globalOnce.Do(func() {
		globalRegistry = NewRegistry()
	})
	return globalRegistry
}

// ResetGlobalRegistry resets the global registry (for testing)
func ResetGlobalRegistry() {
	globalRegistry = NewRegistry()
}
