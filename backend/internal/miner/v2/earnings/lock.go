// Package earnings provides AIT locking functionality for miner v2
package earnings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// LockManager manages AIT locking
type LockManager struct {
	db     *gorm.DB
	config *LockConfig
}

// LockConfig holds lock configuration
type LockConfig struct {
	LockDuration   time.Duration // Duration to lock AIT (default 30 days)
	MinLockAmount  int64         // Minimum amount that can be locked
}

// DefaultLockConfig returns default lock configuration
func DefaultLockConfig() *LockConfig {
	return &LockConfig{
		LockDuration:  30 * 24 * time.Hour, // 30 days
		MinLockAmount: 1,
	}
}

// AITLock represents a locked AIT amount
type AITLock struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	MinerID    string    `json:"miner_id" gorm:"index;not null"`
	Amount     int64     `json:"amount" gorm:"not null"`
	LockedAt   time.Time `json:"locked_at" gorm:"not null"`
	UnlockAt   time.Time `json:"unlock_at" gorm:"not null"`
	Status     string    `json:"status" gorm:"index;default:'locked'"` // locked, unlocked
	CreatedAt  time.Time `json:"created_at"`
	UnlockedAt *time.Time `json:"unlocked_at,omitempty"`
}

// LockStatus represents lock status
type LockStatus string

const (
	// LockStatusLocked means the AIT is locked
	LockStatusLocked LockStatus = "locked"
	// LockStatusUnlocked means the AIT has been unlocked
	LockStatusUnlocked LockStatus = "unlocked"
)

// NewLockManager creates a new lock manager
func NewLockManager(db *gorm.DB, config *LockConfig) *LockManager {
	if config == nil {
		config = DefaultLockConfig()
	}
	return &LockManager{db: db, config: config}
}

// CreateLock creates a new AIT lock
func (lm *LockManager) CreateLock(ctx context.Context, minerID string, amount int64) (*AITLock, error) {
	if amount < lm.config.MinLockAmount {
		return nil, fmt.Errorf("amount must be at least %d", lm.config.MinLockAmount)
	}

	now := time.Now()
	lock := &AITLock{
		ID:        generateLockID(),
		MinerID:   minerID,
		Amount:    amount,
		LockedAt:  now,
		UnlockAt:  now.Add(lm.config.LockDuration),
		Status:    string(LockStatusLocked),
		CreatedAt: now,
	}

	if err := lm.db.Create(lock).Error; err != nil {
		return nil, fmt.Errorf("failed to create lock: %w", err)
	}

	return lock, nil
}

// GetLock returns a lock by ID
func (lm *LockManager) GetLock(lockID string) (*AITLock, error) {
	var lock AITLock
	if err := lm.db.Where("id = ?", lockID).First(&lock).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("lock not found")
		}
		return nil, err
	}
	return &lock, nil
}

// GetLocksByMiner returns all locks for a miner
func (lm *LockManager) GetLocksByMiner(minerID string, status string) ([]AITLock, error) {
	var locks []AITLock
	query := lm.db.Where("miner_id = ?", minerID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("locked_at DESC").Find(&locks).Error; err != nil {
		return nil, err
	}

	return locks, nil
}

// GetLockedAmount returns the total locked amount for a miner
func (lm *LockManager) GetLockedAmount(minerID string) (int64, error) {
	var total int64
	err := lm.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ?", minerID, string(LockStatusLocked)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// GetLockedAmountUntil returns the locked amount that will be locked until a specific time
func (lm *LockManager) GetLockedAmountUntil(minerID string, until time.Time) (int64, error) {
	var total int64
	err := lm.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ? AND unlock_at > ?", minerID, string(LockStatusLocked), until).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// Unlock unlocks a specific lock
func (lm *LockManager) Unlock(lockID string) error {
	lock, err := lm.GetLock(lockID)
	if err != nil {
		return err
	}

	if lock.Status != string(LockStatusLocked) {
		return errors.New("lock is not in locked status")
	}

	now := time.Now()
	if now.Before(lock.UnlockAt) {
		return errors.New("lock has not matured yet")
	}

	updates := map[string]interface{}{
		"status":      string(LockStatusUnlocked),
		"unlocked_at": now,
	}

	return lm.db.Model(&AITLock{}).Where("id = ?", lockID).Updates(updates).Error
}

// UnlockExpired unlocks all expired locks
func (lm *LockManager) UnlockExpired() (int64, error) {
	now := time.Now()

	result := lm.db.Model(&AITLock{}).
		Where("status = ? AND unlock_at <= ?", string(LockStatusLocked), now).
		Updates(map[string]interface{}{
			"status":      string(LockStatusUnlocked),
			"unlocked_at": now,
		})

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

// CanWithdraw checks if a miner can withdraw the specified amount
func (lm *LockManager) CanWithdraw(minerID string, amount int64, totalBalance int64) bool {
	locked, err := lm.GetLockedAmount(minerID)
	if err != nil {
		return false
	}

	available := totalBalance - locked
	return available >= amount
}

// GetAvailableBalance returns the available balance for a miner
func (lm *LockManager) GetAvailableBalance(minerID string, totalBalance int64) (int64, error) {
	locked, err := lm.GetLockedAmount(minerID)
	if err != nil {
		return 0, err
	}

	return totalBalance - locked, nil
}

// LockInfo represents lock information summary
type LockInfo struct {
	TotalLocked     int64     `json:"total_locked"`
	TotalUnlocked   int64     `json:"total_unlocked"`
	PendingUnlock   int64     `json:"pending_unlock"`
	NextUnlockDate  *time.Time `json:"next_unlock_date,omitempty"`
}

// GetLockInfo returns lock information for a miner
func (lm *LockManager) GetLockInfo(minerID string) (*LockInfo, error) {
	info := &LockInfo{}

	// Get total locked
	err := lm.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ?", minerID, string(LockStatusLocked)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&info.TotalLocked).Error
	if err != nil {
		return nil, err
	}

	// Get total unlocked
	err = lm.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ?", minerID, string(LockStatusUnlocked)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&info.TotalUnlocked).Error
	if err != nil {
		return nil, err
	}

	// Get pending unlock (locked but not yet matured)
	now := time.Now()
	var pendingUnlock struct {
		Amount int64
		Date   *time.Time
	}
	err = lm.db.Raw(`
		SELECT
			COALESCE(SUM(amount), 0) as amount,
			MIN(unlock_at) as date
		FROM ait_locks
		WHERE miner_id = ? AND status = ? AND unlock_at > ?
	`, minerID, string(LockStatusLocked), now).Scan(&pendingUnlock).Error
	if err != nil {
		return nil, err
	}

	info.PendingUnlock = pendingUnlock.Amount
	info.NextUnlockDate = pendingUnlock.Date

	return info, nil
}

// generateLockID generates a unique lock ID
func generateLockID() string {
	return fmt.Sprintf("lock-%d-%s", time.Now().Unix(), randomHex(8))
}

