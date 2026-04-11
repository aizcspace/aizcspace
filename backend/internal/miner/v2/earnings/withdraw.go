// Package earnings provides withdrawal functionality for miner v2
package earnings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// WithdrawalManager manages AIT withdrawals
type WithdrawalManager struct {
	db           *gorm.DB
	lockManager  *LockManager
	tokenService TokenService
	config       *WithdrawalConfig
}

// WithdrawalConfig holds withdrawal configuration
type WithdrawalConfig struct {
	MinWithdrawalAmount int64         // Minimum withdrawal amount
	MaxWithdrawalAmount int64         // Maximum withdrawal amount per transaction
	DailyLimit          int64         // Daily withdrawal limit
	ProcessingTime      time.Duration // Expected processing time
}

// DefaultWithdrawalConfig returns default withdrawal configuration
func DefaultWithdrawalConfig() *WithdrawalConfig {
	return &WithdrawalConfig{
		MinWithdrawalAmount: 1000,              // 1000 AIT
		MaxWithdrawalAmount: 1000000,           // 1M AIT
		DailyLimit:          5000000,           // 5M AIT per day
		ProcessingTime:      24 * time.Hour,    // 24 hours
	}
}

// TokenService interface for token operations
type TokenService interface {
	BalanceOf(minerID string) (int64, error)
	Transfer(from, to string, amount int64) error
	Burn(minerID string, amount int64) error
}

// WithdrawalRequest represents a withdrawal request
type WithdrawalRequest struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	MinerID       string    `json:"miner_id" gorm:"index;not null"`
	Amount        int64     `json:"amount" gorm:"not null"`
	WalletAddress string    `json:"wallet_address" gorm:"not null"`
	Status        string    `json:"status" gorm:"index;default:'pending'"` // pending, processing, completed, failed
	TxHash        string    `json:"tx_hash,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	RequestedAt   time.Time `json:"requested_at"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

// WithdrawalStatus represents withdrawal status
type WithdrawalStatus string

const (
	// WithdrawalStatusPending means the withdrawal is pending
	WithdrawalStatusPending WithdrawalStatus = "pending"
	// WithdrawalStatusProcessing means the withdrawal is being processed
	WithdrawalStatusProcessing WithdrawalStatus = "processing"
	// WithdrawalStatusCompleted means the withdrawal is completed
	WithdrawalStatusCompleted WithdrawalStatus = "completed"
	// WithdrawalStatusFailed means the withdrawal failed
	WithdrawalStatusFailed WithdrawalStatus = "failed"
)

// NewWithdrawalManager creates a new withdrawal manager
func NewWithdrawalManager(db *gorm.DB, lockManager *LockManager, tokenService TokenService, config *WithdrawalConfig) *WithdrawalManager {
	if config == nil {
		config = DefaultWithdrawalConfig()
	}
	return &WithdrawalManager{
		db:           db,
		lockManager:  lockManager,
		tokenService: tokenService,
		config:       config,
	}
}

// RequestWithdrawal creates a new withdrawal request
func (wm *WithdrawalManager) RequestWithdrawal(ctx context.Context, minerID string, amount int64, walletAddress string) (*WithdrawalRequest, error) {
	// Validate amount
	if amount < wm.config.MinWithdrawalAmount {
		return nil, fmt.Errorf("minimum withdrawal amount is %d", wm.config.MinWithdrawalAmount)
	}
	if amount > wm.config.MaxWithdrawalAmount {
		return nil, fmt.Errorf("maximum withdrawal amount is %d", wm.config.MaxWithdrawalAmount)
	}

	// Check daily limit
	dailyWithdrawn, err := wm.GetDailyWithdrawalAmount(minerID)
	if err != nil {
		return nil, err
	}
	if dailyWithdrawn+amount > wm.config.DailyLimit {
		return nil, errors.New("daily withdrawal limit exceeded")
	}

	// Check available balance
	balance, err := wm.tokenService.BalanceOf(minerID)
	if err != nil {
		return nil, err
	}

	if !wm.lockManager.CanWithdraw(minerID, amount, balance) {
		return nil, errors.New("insufficient available balance (consider locked AIT)")
	}

	// Create withdrawal request
	request := &WithdrawalRequest{
		ID:            generateWithdrawalID(),
		MinerID:       minerID,
		Amount:        amount,
		WalletAddress: walletAddress,
		Status:        string(WithdrawalStatusPending),
		RequestedAt:   time.Now(),
	}

	if err := wm.db.Create(request).Error; err != nil {
		return nil, fmt.Errorf("failed to create withdrawal request: %w", err)
	}

	return request, nil
}

// ProcessWithdrawal processes a pending withdrawal
func (wm *WithdrawalManager) ProcessWithdrawal(requestID string) error {
	var request WithdrawalRequest
	if err := wm.db.Where("id = ?", requestID).First(&request).Error; err != nil {
		return err
	}

	if request.Status != string(WithdrawalStatusPending) {
		return errors.New("withdrawal is not in pending status")
	}

	// Update status to processing
	now := time.Now()
	request.Status = string(WithdrawalStatusProcessing)
	request.ProcessedAt = &now

	if err := wm.db.Model(&request).Updates(map[string]interface{}{
		"status":       string(WithdrawalStatusProcessing),
		"processed_at": now,
	}).Error; err != nil {
		return err
	}

	// Execute transfer (in real implementation, this would interact with blockchain)
	// For now, simulate success
	txHash := generateTxHash()

	// Update to completed
	request.Status = string(WithdrawalStatusCompleted)
	request.TxHash = txHash
	completedAt := time.Now()
	request.CompletedAt = &completedAt

	return wm.db.Model(&request).Updates(map[string]interface{}{
		"status":       string(WithdrawalStatusCompleted),
		"tx_hash":      txHash,
		"completed_at": completedAt,
	}).Error
}

// FailWithdrawal marks a withdrawal as failed
func (wm *WithdrawalManager) FailWithdrawal(requestID string, errorMessage string) error {
	return wm.db.Model(&WithdrawalRequest{}).Where("id = ?", requestID).Updates(map[string]interface{}{
		"status":        string(WithdrawalStatusFailed),
		"error_message": errorMessage,
	}).Error
}

// GetWithdrawal returns a withdrawal request by ID
func (wm *WithdrawalManager) GetWithdrawal(requestID string) (*WithdrawalRequest, error) {
	var request WithdrawalRequest
	if err := wm.db.Where("id = ?", requestID).First(&request).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("withdrawal request not found")
		}
		return nil, err
	}
	return &request, nil
}

// GetWithdrawalsByMiner returns withdrawal requests for a miner
func (wm *WithdrawalManager) GetWithdrawalsByMiner(minerID string, status string, limit int) ([]WithdrawalRequest, error) {
	var requests []WithdrawalRequest
	query := wm.db.Where("miner_id = ?", minerID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("requested_at DESC").Limit(limit).Find(&requests).Error; err != nil {
		return nil, err
	}

	return requests, nil
}

// GetDailyWithdrawalAmount returns the total withdrawal amount for today
func (wm *WithdrawalManager) GetDailyWithdrawalAmount(minerID string) (int64, error) {
	var total int64
	today := time.Now().Truncate(24 * time.Hour)

	err := wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status IN (?, ?) AND requested_at >= ?",
			minerID, string(WithdrawalStatusPending), string(WithdrawalStatusProcessing), today).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error

	return total, err
}

// GetTotalWithdrawn returns total withdrawn amount for a miner
func (wm *WithdrawalManager) GetTotalWithdrawn(minerID string) (int64, error) {
	var total int64
	err := wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, string(WithdrawalStatusCompleted)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// WithdrawalStats represents withdrawal statistics
type WithdrawalStats struct {
	TotalRequests   int64 `json:"total_requests"`
	PendingRequests int64 `json:"pending_requests"`
	CompletedCount  int64 `json:"completed_count"`
	FailedCount     int64 `json:"failed_count"`
	TotalWithdrawn  int64 `json:"total_withdrawn"`
	PendingAmount   int64 `json:"pending_amount"`
}

// GetWithdrawalStats returns withdrawal statistics for a miner
func (wm *WithdrawalManager) GetWithdrawalStats(minerID string) (*WithdrawalStats, error) {
	stats := &WithdrawalStats{}

	// Total requests
	wm.db.Model(&WithdrawalRequest{}).Where("miner_id = ?", minerID).Count(&stats.TotalRequests)

	// Pending requests
	wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, string(WithdrawalStatusPending)).
		Count(&stats.PendingRequests)

	// Completed count
	wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, string(WithdrawalStatusCompleted)).
		Count(&stats.CompletedCount)

	// Failed count
	wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, string(WithdrawalStatusFailed)).
		Count(&stats.FailedCount)

	// Total withdrawn
	wm.GetTotalWithdrawn(minerID)

	// Pending amount
	wm.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, string(WithdrawalStatusPending)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&stats.PendingAmount)

	return stats, nil
}

// CancelWithdrawal cancels a pending withdrawal
func (wm *WithdrawalManager) CancelWithdrawal(requestID string) error {
	var request WithdrawalRequest
	if err := wm.db.Where("id = ?", requestID).First(&request).Error; err != nil {
		return err
	}

	if request.Status != string(WithdrawalStatusPending) {
		return errors.New("only pending withdrawals can be cancelled")
	}

	return wm.db.Delete(&request).Error
}

// generateWithdrawalID generates a unique withdrawal ID
func generateWithdrawalID() string {
	return fmt.Sprintf("wd-%d-%s", time.Now().Unix(), randomHex(8))
}

// generateTxHash generates a mock transaction hash
func generateTxHash() string {
	return "0x" + randomHex(32)
}


