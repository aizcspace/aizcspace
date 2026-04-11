// Package reward provides AIT reward distribution functionality
package reward

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Distributor handles reward distribution and withdrawal
type Distributor struct {
	db           *gorm.DB
	logger       *slog.Logger
	tokenService TokenService

	mu        sync.RWMutex
	pending   map[string]*WithdrawalRequest // requestID -> request
}

// WithdrawalRequest represents a withdrawal request
type WithdrawalRequest struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	MinerID       string    `json:"miner_id" gorm:"index"`
	Amount        int64     `json:"amount"`
	WalletAddress string    `json:"wallet_address"`
	Status        string    `json:"status" gorm:"index"` // pending, processing, completed, failed
	TxHash        string    `json:"tx_hash"`
	ErrorMessage  string    `json:"error_message"`
	CreatedAt     time.Time `json:"created_at"`
	ProcessedAt   *time.Time `json:"processed_at"`
}

// DistributionEvent represents a reward distribution event
type DistributionEvent struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	MinerID    string    `json:"miner_id" gorm:"index"`
	Type       string    `json:"type"` // mining_reward, referral_bonus, unlock
	Amount     int64     `json:"amount"`
	ReferenceID string   `json:"reference_id"` // related record ID
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewDistributor creates a new reward distributor
func NewDistributor(db *gorm.DB, logger *slog.Logger, token TokenService) *Distributor {
	return &Distributor{
		db:           db,
		logger:       logger,
		tokenService: token,
		pending:      make(map[string]*WithdrawalRequest),
	}
}

// RequestWithdrawal creates a new withdrawal request
func (d *Distributor) RequestWithdrawal(ctx context.Context, minerID string, amount int64, walletAddress string) (*WithdrawalRequest, error) {
	// Check available balance
	available, err := d.GetAvailableBalance(minerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get available balance: %w", err)
	}

	if available < amount {
		return nil, ErrInsufficientBalance
	}

	// Create withdrawal request
	req := &WithdrawalRequest{
		ID:            generateID(),
		MinerID:       minerID,
		Amount:        amount,
		WalletAddress: walletAddress,
		Status:        "pending",
		CreatedAt:     time.Now(),
	}

	if err := d.db.Create(req).Error; err != nil {
		return nil, fmt.Errorf("failed to create withdrawal request: %w", err)
	}

	d.mu.Lock()
	d.pending[req.ID] = req
	d.mu.Unlock()

	d.logger.Info("withdrawal requested", "miner_id", minerID, "amount", amount)
	return req, nil
}

// ProcessWithdrawal processes a pending withdrawal request
func (d *Distributor) ProcessWithdrawal(ctx context.Context, requestID string) error {
	var req WithdrawalRequest
	if err := d.db.Where("id = ?", requestID).First(&req).Error; err != nil {
		return fmt.Errorf("withdrawal request not found: %w", err)
	}

	if req.Status != "pending" {
		return errors.New("withdrawal request is not pending")
	}

	// Update status to processing
	req.Status = "processing"
	d.db.Save(&req)

	// Perform transfer
	if err := d.tokenService.Transfer("platform", req.WalletAddress, req.Amount); err != nil {
		req.Status = "failed"
		req.ErrorMessage = err.Error()
		d.db.Save(&req)
		return fmt.Errorf("transfer failed: %w", err)
	}

	// Success
	now := time.Now()
	req.Status = "completed"
	req.ProcessedAt = &now
	d.db.Save(&req)

	// Remove from pending
	d.mu.Lock()
	delete(d.pending, requestID)
	d.mu.Unlock()

	d.logger.Info("withdrawal processed", "request_id", requestID, "amount", req.Amount)
	return nil
}

// GetAvailableBalance returns the available (unlocked) balance for a miner
func (d *Distributor) GetAvailableBalance(minerID string) (int64, error) {
	// Get total balance
	totalBalance, err := d.tokenService.BalanceOf(minerID)
	if err != nil {
		return 0, err
	}

	// Get locked amount
	var locked int64
	d.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ? AND unlock_at > ?", minerID, "locked", time.Now()).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&locked)

	// Get pending withdrawals
	var pending int64
	d.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status IN (?)", minerID, []string{"pending", "processing"}).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&pending)

	available := totalBalance - locked - pending
	if available < 0 {
		available = 0
	}

	return available, nil
}

// GetWithdrawalHistory returns withdrawal history for a miner
func (d *Distributor) GetWithdrawalHistory(minerID string, limit int) ([]WithdrawalRequest, error) {
	var requests []WithdrawalRequest
	err := d.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Limit(limit).
		Find(&requests).Error
	return requests, err
}

// ProcessUnlocks processes expired locks and makes them available
func (d *Distributor) ProcessUnlocks() error {
	now := time.Now()

	// Find expired locks
	var expired []AITLock
	if err := d.db.Where("status = ? AND unlock_at <= ?", "locked", now).Find(&expired).Error; err != nil {
		return err
	}

	for _, lock := range expired {
		// Update lock status
		lock.Status = "unlocked"
		if err := d.db.Save(&lock).Error; err != nil {
			d.logger.Error("failed to update lock status", "lock_id", lock.ID, "error", err)
			continue
		}

		// Create distribution event
		event := &DistributionEvent{
			ID:          generateID(),
			MinerID:     lock.MinerID,
			Type:        "unlock",
			Amount:      lock.Amount,
			ReferenceID: lock.ID,
			Status:      "completed",
			CreatedAt:   now,
		}
		d.db.Create(event)

		d.logger.Info("reward unlocked", "miner_id", lock.MinerID, "amount", lock.Amount)
	}

	return nil
}

// GetDistributionEvents returns distribution events for a miner
func (d *Distributor) GetDistributionEvents(minerID string, limit int) ([]DistributionEvent, error) {
	var events []DistributionEvent
	err := d.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

// StartUnlockJob starts a background job to process unlocks
func (d *Distributor) StartUnlockJob(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			if err := d.ProcessUnlocks(); err != nil {
				d.logger.Error("failed to process unlocks", "error", err)
			}
		}
	}()
}

// StartWithdrawalProcessor starts a background job to process pending withdrawals
func (d *Distributor) StartWithdrawalProcessor(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			d.processPendingWithdrawals()
		}
	}()
}

// processPendingWithdrawals processes all pending withdrawals
func (d *Distributor) processPendingWithdrawals() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	var pending []WithdrawalRequest
	if err := d.db.Where("status = ?", "pending").Find(&pending).Error; err != nil {
		d.logger.Error("failed to fetch pending withdrawals", "error", err)
		return
	}

	for _, req := range pending {
		if err := d.ProcessWithdrawal(ctx, req.ID); err != nil {
			d.logger.Error("failed to process withdrawal", "request_id", req.ID, "error", err)
		}
	}
}

// CalculatePendingRewards calculates pending rewards for a miner
func (d *Distributor) CalculatePendingRewards(minerID string) (int64, error) {
	var pending int64
	err := d.db.Model(&RewardRecord{}).
		Where("miner_id = ? AND status = ?", minerID, "pending").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&pending).Error
	return pending, err
}

// GetRewardSummary returns a comprehensive reward summary for a miner
func (d *Distributor) GetRewardSummary(minerID string) (*RewardSummary, error) {
	// Total earned
	var totalEarned int64
	d.db.Model(&RewardRecord{}).
		Where("miner_id = ?", minerID).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalEarned)

	// Locked amount
	var locked int64
	d.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ?", minerID, "locked").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&locked)

	// Available balance
	available, _ := d.GetAvailableBalance(minerID)

	// Pending rewards
	pending, _ := d.CalculatePendingRewards(minerID)

	// Total withdrawn
	var withdrawn int64
	d.db.Model(&WithdrawalRequest{}).
		Where("miner_id = ? AND status = ?", minerID, "completed").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&withdrawn)

	return &RewardSummary{
		TotalEarned:   totalEarned,
		Locked:        locked,
		Available:     available,
		Pending:       pending,
		TotalWithdrawn: withdrawn,
	}, nil
}

// RewardSummary provides a summary of rewards
type RewardSummary struct {
	TotalEarned    int64 `json:"total_earned"`
	Locked         int64 `json:"locked"`
	Available      int64 `json:"available"`
	Pending        int64 `json:"pending"`
	TotalWithdrawn int64 `json:"total_withdrawn"`
}

func generateID() string {
	return fmt.Sprintf("dist-%d-%s", time.Now().UnixNano(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
