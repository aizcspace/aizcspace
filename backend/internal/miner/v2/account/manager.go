// Package account provides miner account management
package account

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Manager manages miner accounts
type Manager struct {
	db     *gorm.DB
	logger *slog.Logger
	config *Config

	mu      sync.RWMutex
	account map[string]*Account // provider:accountID -> account
	pool    map[string][]*Account // provider -> accounts by status

	stopCh chan struct{}
	
	// Sub-components
	healthChecker *HealthChecker
	encryption   *TokenEncryption
}

// Config holds account manager configuration - defined in types.go

// NewManager creates a new account manager
func NewManager(cfg *Config, db *gorm.DB, logger *slog.Logger) (*Manager, error) {
	if cfg.CheckInterval == 0 {
		cfg.CheckInterval = 5 * time.Minute
	}

	m := &Manager{
		db:           db,
		logger:       logger,
		config:       cfg,
		account:      make(map[string]*Account),
		pool:         make(map[string][]*Account),
		stopCh:       make(chan struct{}),
		healthChecker: NewHealthChecker(db, logger),
	}
	
	if cfg.EncryptionKey != nil {
		m.encryption = NewTokenEncryption(cfg.EncryptionKey)
	}

	// Load accounts from database
	if err := m.loadAccounts(); err != nil {
		return nil, err
	}

	return m, nil
}

// AddAccountInput represents input for adding an account
type AddAccountInput struct {
	MinerID        string
	Provider      string
	AccountType   string
	EncryptedKey  string
	APIEndpoint   string
	MaxConcurrency int
}

// AddAccount adds a new account
func (m *Manager) AddAccount(input *AddAccountInput) (*Account, error) {
	maxConc := input.MaxConcurrency
	if maxConc == 0 {
		maxConc = 10
	}

	acc := &Account{
		ID:             generateID(),
		MinerID:        input.MinerID,
		Provider:       input.Provider,
		AccountType:    input.AccountType,
		APIKey:         input.EncryptedKey, // stored encrypted
		APIEndpoint:    input.APIEndpoint,
		Status:         string(StatusActive),
		MaxConcurrency: maxConc,
		RPM:            60, // default
		QuotaResetAt:   time.Now().AddDate(0, 1, 0), // next month
	}

	// Save to database
	if err := m.db.Create(acc).Error; err != nil {
		return nil, err
	}

	// Add to in-memory pool
	m.mu.Lock()
	key := m.accountKey(acc.Provider, acc.ID)
	m.account[key] = acc
	m.pool[string(StatusActive)] = append(m.pool[string(StatusActive)], acc)
	m.mu.Unlock()

	m.logger.Info("account added", "id", acc.ID, "provider", acc.Provider)
	return acc, nil
}

// ListAccounts returns all accounts for a miner
func (m *Manager) ListAccounts(minerID string) ([]*Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var accounts []*Account
	for _, acc := range m.account {
		if acc.MinerID == minerID {
			accounts = append(accounts, acc)
		}
	}
	return accounts, nil
}

// UpdateAccount updates an account
func (m *Manager) UpdateAccount(id string, updates map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Update in database
	if err := m.db.Model(&Account{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return err
	}

	// Update in memory
	for _, acc := range m.account {
		if acc.ID == id {
			applyUpdates(acc, updates)
			break
		}
	}

	return nil
}

// RemoveAccount removes an account
func (m *Manager) RemoveAccount(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Delete from database
	if err := m.db.Delete(&Account{}, "id = ?", id).Error; err != nil {
		return err
	}

	// Remove from in-memory maps
	for key, acc := range m.account {
		if acc.ID == id {
			delete(m.account, key)
			// Remove from pools...
			break
		}
	}

	return nil
}

// TestAccount manually tests an account
func (m *Manager) TestAccount(id string) (string, error) {
	m.mu.RLock()
	var acc *Account
	for _, a := range m.account {
		if a.ID == id {
			acc = a
			break
		}
	}
	m.mu.RUnlock()

	if acc == nil {
		return "", errors.New("account not found")
	}

	// Decrypt API key for testing
	if m.encryption != nil && acc.APIKey != "" {
		decrypted, err := m.encryption.Decrypt(acc.APIKey)
		if err != nil {
			return "", err
		}
		acc.APIKey = decrypted
	}

	result := m.healthChecker.TestAccount(acc)
	
	// Update account based on result
	if result.Success {
		acc.FailedTests = 0
		acc.Status = string(StatusActive)
		acc.IsVerified = true
	} else {
		acc.FailedTests++
		acc.LastError = result.Message
		if acc.FailedTests >= HealthCheckMaxFailures {
			acc.Status = string(StatusBlocked)
		}
	}
	acc.LastCheckAt = time.Now()

	return result.Message, nil
}

// HealthStatus represents account health status
type HealthStatus struct {
	AccountID   string    `json:"account_id"`
	Status      string    `json:"status"`
	FailedTests int       `json:"failed_tests"`
	LastCheckAt time.Time `json:"last_check_at"`
	LastError   string    `json:"last_error,omitempty"`
	IsVerified  bool      `json:"is_verified"`
	NextCheckAt time.Time `json:"next_check_at"`
}

// GetAccountHealth returns health status for an account
func (m *Manager) GetAccountHealth(id string) (*HealthStatus, error) {
	m.mu.RLock()
	var acc *Account
	for _, a := range m.account {
		if a.ID == id {
			acc = a
			break
		}
	}
	m.mu.RUnlock()

	if acc == nil {
		return nil, errors.New("account not found")
	}

	return &HealthStatus{
		AccountID:   acc.ID,
		Status:      acc.Status,
		FailedTests: acc.FailedTests,
		LastCheckAt: acc.LastCheckAt,
		LastError:   acc.LastError,
		IsVerified:  acc.IsVerified,
		NextCheckAt: acc.LastCheckAt.Add(HealthCheckInterval),
	}, nil
}

// loadAccounts loads accounts from database
func (m *Manager) loadAccounts() error {
	var accounts []Account
	if err := m.db.Find(&accounts).Error; err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range accounts {
		key := m.accountKey(accounts[i].Provider, accounts[i].ID)
		m.account[key] = &accounts[i]

		// Add to pool by status
		status := accounts[i].Status
		m.pool[status] = append(m.pool[status], &accounts[i])
	}

	m.logger.Info("loaded accounts", "count", len(accounts))
	return nil
}

// accountKey generates the map key for an account
func (m *Manager) accountKey(provider, id string) string {
	return provider + ":" + id
}

// GetAvailableAccount returns an available account for the given provider
func (m *Manager) GetAvailableAccount(ctx context.Context, provider string) (*Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Priority: active > degraded (if no active available)
	for _, status := range []string{string(StatusActive), string(StatusDegraded)} {
		accounts := m.pool[status]
		for _, acc := range accounts {
			if acc.Provider == provider && acc.Status == status {
				// Check rate limits
				if acc.CurrentRPM < acc.RPM {
					return acc, nil
				}
			}
		}
	}

	return nil, errors.New("no available account")
}

// GetAccountByID returns an account by ID
func (m *Manager) GetAccountByID(ctx context.Context, id string) (*Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, acc := range m.account {
		if acc.ID == id {
			return acc, nil
		}
	}

	return nil, errors.New("account not found")
}

// UpdateAccountStatus updates the status of an account
func (m *Manager) UpdateAccountStatus(id string, status string, errMsg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var acc *Account
	var key string
	for k, a := range m.account {
		if a.ID == id {
			acc = a
			key = k
			break
		}
	}

	_ = key

	if acc == nil {
		return errors.New("account not found")
	}

	// Update status
	oldStatus := acc.Status
	acc.Status = status
	acc.LastCheckAt = time.Now()
	if errMsg != "" {
		acc.ErrorCount++
		acc.LastError = errMsg
	}

	// Move between pools
	if oldStatus != status {
		// Remove from old pool
		m.removeFromPoolLocked(oldStatus, acc)
		// Add to new pool
		m.pool[status] = append(m.pool[status], acc)
	}

	// Save to database
	return m.db.Model(&Account{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":        status,
		"last_check_at": acc.LastCheckAt,
		"error_count":  acc.ErrorCount,
		"last_error":   acc.LastError,
	}).Error
}

// removeFromPoolLocked removes an account from a pool (must hold lock)
func (m *Manager) removeFromPoolLocked(status string, acc *Account) {
	accounts := m.pool[status]
	for i, a := range accounts {
		if a.ID == acc.ID {
			m.pool[status] = append(accounts[:i], accounts[i+1:]...)
			return
		}
	}
}

// IncrementUsage increments the usage counter for an account
func (m *Manager) IncrementUsage(id string, cost float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var acc *Account
	for _, a := range m.account {
		if a.ID == id {
			acc = a
			break
		}
	}

	if acc == nil {
		return errors.New("account not found")
	}

	acc.UsedQuota += cost
	acc.CurrentRPM++

	return m.db.Model(&Account{}).Where("id = ?", id).Updates(map[string]interface{}{
		"used_quota":  acc.UsedQuota,
		"current_rpm": acc.CurrentRPM,
	}).Error
}

// StartHealthChecker starts the background health checker
func (m *Manager) StartHealthChecker() error {
	ticker := time.NewTicker(m.config.CheckInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				m.checkAccountsHealth()
			case <-m.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	m.logger.Info("account health checker started", "interval", m.config.CheckInterval)
	return nil
}

// StopHealthChecker stops the background health checker
func (m *Manager) StopHealthChecker() {
	close(m.stopCh)
}

// checkAccountsHealth checks the health of all accounts
func (m *Manager) checkAccountsHealth() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, acc := range m.account {
		// Reset RPM counter every minute (simplified)
		if acc.CurrentRPM > 0 {
			acc.CurrentRPM = 0
		}

		// Check if quota needs reset
		if time.Now().After(acc.QuotaResetAt) {
			acc.UsedQuota = 0
			acc.QuotaResetAt = time.Now().AddDate(0, 1, 0) // Next month
		}
		
		// Perform health check
		if m.healthChecker != nil {
			if err := m.healthChecker.CheckAndUpdate(acc); err != nil {
				m.logger.Warn("health check failed", "account", acc.ID, "error", err)
			}
		}
	}
}

// applyUpdates applies updates to an account
func applyUpdates(acc *Account, updates map[string]interface{}) {
	if v, ok := updates["status"]; ok {
		acc.Status = v.(string)
	}
	if v, ok := updates["max_concurrency"]; ok {
		acc.MaxConcurrency = v.(int)
	}
	if v, ok := updates["base_price"]; ok {
		acc.BasePrice = v.(float64)
	}
}

// generateID generates a unique ID
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomAccountString(8)
}

// randomAccountString generates a random string
func randomAccountString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
