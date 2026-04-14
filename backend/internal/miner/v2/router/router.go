// Package router provides intelligent request routing for miner v2
package router

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/miner/v2/account"
	"gaas-platform/backend/internal/miner/v2/pricing"
	"gaas-platform/backend/internal/miner/v2/proxy"
)

// Router provides intelligent request routing
type Router struct {
	logger         *slog.Logger
	config        *Config
	accountManager *account.Manager
	proxyPool     *proxy.Pool
	pricingEngine *pricing.Engine

	// Request tracking
	mu         sync.RWMutex
	inFlight   map[string]int // accountID -> count
}

// Config holds router configuration
type Config struct {
	MaxRetries      int
	RetryDelay      time.Duration
	FallbackEnabled bool
}

// NewRouter creates a new router
func NewRouter(cfg *Config, am *account.Manager, pp *proxy.Pool, pe *pricing.Engine, logger *slog.Logger) (*Router, error) {
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RetryDelay == 0 {
		cfg.RetryDelay = 100 * time.Millisecond
	}

	return &Router{
		logger:         logger,
		config:        cfg,
		accountManager: am,
		proxyPool:     pp,
		pricingEngine: pe,
		inFlight:      make(map[string]int),
	}, nil
}

// RouteRequest routes a request to the best available account
func (r *Router) RouteRequest(ctx context.Context, provider string) (*account.Account, *proxy.Proxy, error) {
	// Get available account
	acc, err := r.accountManager.GetAvailableAccount(ctx, provider)
	if err != nil {
		return nil, nil, err
	}
	
	// Track in-flight request
	r.mu.Lock()
	r.inFlight[acc.ID]++
	r.mu.Unlock()
	
	// Get proxy for this request
	p, err := r.proxyPool.GetProxy("", provider)
	if err != nil {
		// Release account on proxy failure
		r.mu.Lock()
		r.inFlight[acc.ID]--
		r.mu.Unlock()
		return nil, nil, err
	}
	
	return acc, p, nil
}

// ReleaseAccount releases an account back to the pool
func (r *Router) ReleaseAccount(accountID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.inFlight[accountID]--
}

// OnRequestComplete handles request completion (success or failure)
func (r *Router) OnRequestComplete(accountID, proxyID string, success bool, latency int) {
	// Update proxy stats
	if proxyID != "" {
		r.proxyPool.UpdateProxyStats(proxyID, success, latency)
	}
	
	// Update account status on failure
	if !success {
		r.accountManager.UpdateAccountStatus(accountID, "blocked", "request failed")
	}
	
	// Release account
	r.ReleaseAccount(accountID)
}

// PricingInfo holds pricing information
type PricingInfo struct {
	AccountID   string
	ProxyID     string
	Model       string
	BaseCost    float64
	ProxyMarkup float64
	TotalCost   float64
}

// CalculatePricing calculates the cost for a request
func (r *Router) CalculatePricing(acc *account.Account, p *proxy.Proxy, model string) *PricingInfo {
	// Base cost per token from pricing engine (USD)
	baseCost := 0.001
	if r.pricingEngine != nil {
		if price, err := r.pricingEngine.GetPrice(model); err == nil && price > 0 {
			baseCost = price / 1_000_000 // convert per-1M price to per-token
		}
	}

	// Proxy markup (percentage)
	proxyMarkup := 1.0
	if p != nil {
		proxyMarkup = 1.0 + (100.0 - p.Quality) / 100.0 * 0.5 // Up to 50% markup for low quality
	}

	totalCost := baseCost * acc.BasePrice * proxyMarkup

	return &PricingInfo{
		AccountID:   acc.ID,
		ProxyID:     p.ID,
		Model:       model,
		BaseCost:    baseCost,
		ProxyMarkup: proxyMarkup,
		TotalCost:   totalCost,
	}
}
