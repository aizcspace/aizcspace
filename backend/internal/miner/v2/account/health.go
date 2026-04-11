// Package account provides health checking for miner accounts
package account

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"
)

const (
	// HealthCheckConfig health check constants
	HealthCheckTimeout      = 3 * time.Second  // 3 second timeout
	HealthCheckInterval     = 10 * time.Minute // 10 minute check interval
	HealthCheckMaxFailures  = 3                // 3 failures to deactivate
)

// HealthChecker performs health checks on accounts
type HealthChecker struct {
	db         *gorm.DB
	logger     *slog.Logger
	httpClient *http.Client

	mu       sync.RWMutex
	results  map[string]*HealthResult // accountID -> last result

	// Alert handlers
	alertHandlers []AlertHandler

	stopCh chan struct{}
}

// AlertHandler handles health check alerts
type AlertHandler interface {
	OnAccountDegraded(accountID string, failedTests int, lastError string)
	OnAccountBlocked(accountID string, reason string)
	OnAccountRecovered(accountID string)
}

// Alert represents a health alert
type Alert struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	AccountID   string    `json:"account_id" gorm:"index"`
	MinerID     string    `json:"miner_id" gorm:"index"`
	Type        string    `json:"type"` // degraded, blocked, recovered
	Message     string    `json:"message"`
	FailedTests int       `json:"failed_tests"`
	CreatedAt   time.Time `json:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *gorm.DB, logger *slog.Logger) *HealthChecker {
	return &HealthChecker{
		db:         db,
		logger:     logger,
		httpClient: &http.Client{
			Timeout: HealthCheckTimeout,
		},
		results:       make(map[string]*HealthResult),
		alertHandlers: make([]AlertHandler, 0),
		stopCh:        make(chan struct{}),
	}
}

// AddAlertHandler adds an alert handler
func (h *HealthChecker) AddAlertHandler(handler AlertHandler) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.alertHandlers = append(h.alertHandlers, handler)
}

// Start starts the health check background job
func (h *HealthChecker) Start() error {
	ticker := time.NewTicker(HealthCheckInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				h.performHealthChecks()
			case <-h.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	h.logger.Info("health checker started", "interval", HealthCheckInterval)
	return nil
}

// Stop stops the health check background job
func (h *HealthChecker) Stop() {
	close(h.stopCh)
}

// performHealthChecks performs health checks on all active accounts
func (h *HealthChecker) performHealthChecks() {
	var accounts []Account
	if err := h.db.Where("status IN (?)", []string{string(StatusActive), string(StatusDegraded)}).Find(&accounts).Error; err != nil {
		h.logger.Error("failed to fetch accounts for health check", "error", err)
		return
	}

	h.logger.Info("performing health checks", "count", len(accounts))

	for _, account := range accounts {
		if err := h.CheckAndUpdate(&account); err != nil {
			h.logger.Warn("health check failed", "account_id", account.ID, "error", err)
		}
		// Small delay to avoid overwhelming the API
		time.Sleep(100 * time.Millisecond)
	}
}

// GetHealthHistory returns health check history for an account
func (h *HealthChecker) GetHealthHistory(accountID string, limit int) ([]Alert, error) {
	var alerts []Alert
	err := h.db.Where("account_id = ?", accountID).
		Order("created_at DESC").
		Limit(limit).
		Find(&alerts).Error
	return alerts, err
}

// GetFailedAccounts returns accounts that have failed health checks
func (h *HealthChecker) GetFailedAccounts() ([]Account, error) {
	var accounts []Account
	err := h.db.Where("failed_tests > 0").Find(&accounts).Error
	return accounts, err
}

// CreateAlert creates a health alert
func (h *HealthChecker) CreateAlert(account *Account, alertType, message string) error {
	alert := &Alert{
		ID:          generateAlertID(),
		AccountID:   account.ID,
		MinerID:     account.MinerID,
		Type:        alertType,
		Message:     message,
		FailedTests: account.FailedTests,
		CreatedAt:   time.Now(),
	}

	if err := h.db.Create(alert).Error; err != nil {
		return err
	}

	// Notify handlers
	h.mu.RLock()
	handlers := h.alertHandlers
	h.mu.RUnlock()

	for _, handler := range handlers {
		switch alertType {
		case "degraded":
			handler.OnAccountDegraded(account.ID, account.FailedTests, message)
		case "blocked":
			handler.OnAccountBlocked(account.ID, message)
		case "recovered":
			handler.OnAccountRecovered(account.ID)
		}
	}

	return nil
}

// ResolveAlert resolves a health alert
func (h *HealthChecker) ResolveAlert(alertID string) error {
	now := time.Now()
	return h.db.Model(&Alert{}).Where("id = ?", alertID).Update("resolved_at", now).Error
}

// HealthResult holds the result of a health check
type HealthResult struct {
	Success    bool
	StatusCode int
	Latency    time.Duration
	Error      error
	Message    string
}

// TestAccount tests an account by making a request to its endpoint
func (h *HealthChecker) TestAccount(account *Account) *HealthResult {
	result := &HealthResult{}
	
	req, err := http.NewRequest("POST", account.APIEndpoint, nil)
	if err != nil {
		result.Error = err
		result.Message = "failed to create request"
		return result
	}
	
	// Set authorization header
	// Note: APIKey is encrypted, need to decrypt first
	req.Header.Set("Authorization", "Bearer " + account.APIKey)
	req.Header.Set("Content-Type", "application/json")
	
	start := time.Now()
	resp, err := h.httpClient.Do(req)
	result.Latency = time.Since(start)
	
	if err != nil {
		result.Error = err
		result.Message = "request failed"
		return result
	}
	defer resp.Body.Close()
	
	result.StatusCode = resp.StatusCode
	
	if resp.StatusCode == 200 {
		result.Success = true
		result.Message = "ok"
	} else {
		result.Message = "non-200 status: " + string(rune(resp.StatusCode))
	}
	
	return result
}

// CheckAndUpdate checks account health and updates status
func (h *HealthChecker) CheckAndUpdate(account *Account) error {
	result := h.TestAccount(account)

	// Store result
	h.mu.Lock()
	h.results[account.ID] = result
	h.mu.Unlock()

	if result.Success {
		// Account recovered
		if account.Status == string(StatusDegraded) || account.FailedTests > 0 {
			h.CreateAlert(account, "recovered", "Account health check passed")
		}

		account.FailedTests = 0
		account.Status = string(StatusActive)
		account.IsVerified = true
		account.LastCheckAt = time.Now()
		account.LastError = ""

		// Update in database
		h.db.Model(account).Updates(map[string]interface{}{
			"failed_tests":  0,
			"status":        string(StatusActive),
			"is_verified":   true,
			"last_check_at": account.LastCheckAt,
			"last_error":    "",
		})

		return nil
	}

	// Health check failed
	account.FailedTests++
	account.LastError = result.Message
	account.LastCheckAt = time.Now()

	// Update in database
	updates := map[string]interface{}{
		"failed_tests":  account.FailedTests,
		"last_check_at": account.LastCheckAt,
		"last_error":    account.LastError,
	}

	if account.FailedTests >= HealthCheckMaxFailures {
		account.Status = string(StatusBlocked)
		updates["status"] = string(StatusBlocked)
		h.db.Model(account).Updates(updates)

		// Create alert
		h.CreateAlert(account, "blocked", fmt.Sprintf("Account blocked after %d failed health checks: %s", account.FailedTests, result.Message))

		return errors.New("account failed health check and was blocked")
	}

	if account.FailedTests > 0 {
		account.Status = string(StatusDegraded)
		updates["status"] = string(StatusDegraded)
		h.db.Model(account).Updates(updates)

		// Create alert for first failure
		if account.FailedTests == 1 {
			h.CreateAlert(account, "degraded", fmt.Sprintf("Account health check failed: %s", result.Message))
		}
	}

	return nil
}

func generateAlertID() string {
	return fmt.Sprintf("alert_%d", time.Now().UnixNano())

}
