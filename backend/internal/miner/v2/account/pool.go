// Package account provides account pooling for miner v2
package account

import (
	"context"
	"log/slog"
	"sync"
)

// Pool provides account pooling and selection
type Pool struct {
	logger *slog.Logger
	
	mu       sync.RWMutex
	accounts map[string]*Account // accountID -> account
	
	// Sorted pools by status
	active    []*Account
	degraded  []*Account
	blocked   []*Account
	exhausted []*Account
}

// NewPool creates a new account pool
func NewPool(logger *slog.Logger) *Pool {
	return &Pool{
		logger:   logger,
		accounts: make(map[string]*Account),
	}
}

// Add adds an account to the pool
func (p *Pool) Add(acc *Account) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	key := acc.Provider + ":" + acc.ID
	p.accounts[key] = acc
	
	// Add to appropriate status pool
	switch acc.Status {
	case string(StatusActive):
		p.active = append(p.active, acc)
	case string(StatusDegraded):
		p.degraded = append(p.degraded, acc)
	case string(StatusBlocked):
		p.blocked = append(p.blocked, acc)
	case string(StatusExhausted):
		p.exhausted = append(p.exhausted, acc)
	}
}

// Remove removes an account from the pool
func (p *Pool) Remove(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	delete(p.accounts, id)
	// Also remove from status pools...
}

// GetAvailable returns an available account for the provider
func (p *Pool) GetAvailable(ctx context.Context, provider string) (*Account, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Priority: active > degraded
	for _, acc := range p.active {
		if acc.Provider == provider && acc.canServe() {
			return acc, nil
		}
	}

	for _, acc := range p.degraded {
		if acc.Provider == provider && acc.canServe() {
			return acc, nil
		}
	}

	return nil, ErrNoAccountAvailable
}

// GetAvailableByMiner returns an available account for a specific miner and provider
func (p *Pool) GetAvailableByMiner(ctx context.Context, minerID, provider string) (*Account, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Priority: active > degraded, filtered by miner_id
	for _, acc := range p.active {
		if acc.MinerID == minerID && acc.Provider == provider && acc.canServe() {
			return acc, nil
		}
	}

	for _, acc := range p.degraded {
		if acc.MinerID == minerID && acc.Provider == provider && acc.canServe() {
			return acc, nil
		}
	}

	return nil, ErrNoAccountAvailable
}

// GetAccountsByMiner returns all accounts for a specific miner
func (p *Pool) GetAccountsByMiner(minerID string) []*Account {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*Account
	for _, acc := range p.accounts {
		if acc.MinerID == minerID {
			result = append(result, acc)
		}
	}
	return result
}

// GetMinersByProvider returns all miners that have accounts for a specific provider
func (p *Pool) GetMinersByProvider(provider string) []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	minerSet := make(map[string]bool)
	for _, acc := range p.accounts {
		if acc.Provider == provider && acc.Status == string(StatusActive) {
			minerSet[acc.MinerID] = true
		}
	}

	result := make([]string, 0, len(minerSet))
	for minerID := range minerSet {
		result = append(result, minerID)
	}
	return result
}

// canServe checks if account can serve requests
func (a *Account) canServe() bool {
	if a.CurrentRPM >= a.RPM {
		return false
	}
	return true
}

// ErrNoAccountAvailable is returned when no account is available
var ErrNoAccountAvailable = &PoolError{Message: "no available account in pool"}

// PoolError represents a pool error
type PoolError struct {
	Message string
}

func (e *PoolError) Error() string {
	return e.Message
}
