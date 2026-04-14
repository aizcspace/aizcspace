// Package reward provides AIT reward calculation and distribution for miner v2
package reward

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Service provides reward calculation and distribution
type Service struct {
	db           *gorm.DB
	tokenService TokenService
	oracle       OracleService
}

// TokenService interface for AIT token operations
type TokenService interface {
	MintTo(minerID string, amount int64) error
	Transfer(from, to string, amount int64) error
	BalanceOf(minerID string) (int64, error)
}

// OracleService interface for price oracle
type OracleService interface {
	GetPrice(model string) (float64, error)
}

// RewardOverview holds reward summary
type RewardOverview struct {
	TotalRewards      int64 `json:"total_rewards"`
	LockedRewards     int64 `json:"locked_rewards"`
	AvailableRewards  int64 `json:"available_rewards"`
	PendingRewards    int64 `json:"pending_rewards"`
}

// RewardRecord represents a reward transaction
type RewardRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index"`
	Amount       int64     `json:"amount"`
	Type         string    `json:"type"` // mining, referral, bonus
	Status       string    `json:"status"` // pending, locked, unlocked, withdrawn
	Model        string    `json:"model,omitempty"`
	TokensUsed   int64     `json:"tokens_used,omitempty"`
	PlatformFee  int64     `json:"platform_fee"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AITLock represents a 30-day AIT lock record
type AITLock struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	MinerID   string    `json:"miner_id" gorm:"index"`
	Amount    int64     `json:"amount"`
	LockedAt  time.Time `json:"locked_at" gorm:"default:now()"`
	UnlockAt  time.Time `json:"unlock_at"` // locked_at + 30 days
	Status    string    `json:"status" gorm:"default:locked"` // locked/unlocked
	CreatedAt time.Time `json:"created_at"`
}

// NewService creates a new reward service
func NewService(db *gorm.DB, token TokenService, oracle OracleService) *Service {
	return &Service{
		db:           db,
		tokenService: token,
		oracle:       oracle,
	}
}

// getMinerDiscount returns the miner's revenue share discount.
// It queries the pricing strategy from the database, defaulting to 0.80 (80% to miner).
func (s *Service) getMinerDiscount(minerID string) float64 {
	if s.db == nil {
		return 0.80
	}
	var strategy struct {
		BaseDiscount float64
	}
	if err := s.db.Table("pricing_strategies").Where("account_id = ?", minerID).Select("base_discount").Scan(&strategy).Error; err != nil {
		return 0.80
	}
	if strategy.BaseDiscount > 0 && strategy.BaseDiscount <= 1.0 {
		return strategy.BaseDiscount
	}
	return 0.80
}

// CalculateReward calculates the AIT reward for usage
func (s *Service) CalculateReward(ctx context.Context, minerID string, usage *ModelUsage) (reward, platformFee int64, err error) {
	// 1. Get official price from oracle
	officialPrice, err := s.oracle.GetPrice(usage.Model)
	if err != nil {
		return 0, 0, err
	}

	// 2. Get miner strategy discount
	minerDiscount := s.getMinerDiscount(minerID)

	// 3. Calculate cost in cents (officialPrice is USD per 1M tokens)
	cost := int64(officialPrice * float64(usage.Tokens) / 1_000_000 * 100)

	// 4. Platform fee is the remainder after miner discount
	// Calculate reward first to avoid floating-point drift, then derive fee.
	reward = int64(float64(cost) * minerDiscount)
	platformFee = cost - reward

	return reward, platformFee, nil
}

// IssueReward issues rewards with 30-day lock
func (s *Service) IssueReward(ctx context.Context, minerID string, amount int64) error {
	if s.db == nil {
		return errors.New("database not initialized")
	}

	// 1. Mint AIT tokens
	if err := s.tokenService.MintTo(minerID, amount); err != nil {
		return err
	}

	// 2. Create 30-day lock record
	lock := &AITLock{
		ID:       generateRewardID(),
		MinerID:  minerID,
		Amount:   amount,
		LockedAt: time.Now(),
		UnlockAt: time.Now().AddDate(0, 0, 30), // 30 days
		Status:   "locked",
	}

	return s.db.Create(lock).Error
}

// GetRewardOverview returns reward summary for a miner
func (s *Service) GetRewardOverview(minerID string) (*RewardOverview, error) {
	var records []RewardRecord
	if err := s.db.Where("miner_id = ?", minerID).Find(&records).Error; err != nil {
		return nil, err
	}

	var locks []AITLock
	if err := s.db.Where("miner_id = ? AND status = ?", minerID, "locked").Find(&locks).Error; err != nil {
		return nil, err
	}

	var totalRewards, lockedRewards, available int64
	for _, r := range records {
		totalRewards += r.Amount
	}

	for _, l := range locks {
		if time.Now().Before(l.UnlockAt) {
			lockedRewards += l.Amount
		} else {
			// Unlock if past date
			s.db.Model(&AITLock{}).Where("id = ?", l.ID).Update("status", "unlocked")
			available += l.Amount
		}
	}

	// Get actual balance
	balance, _ := s.tokenService.BalanceOf(minerID)

	overview := &RewardOverview{
		TotalRewards:     totalRewards,
		LockedRewards:    lockedRewards,
		AvailableRewards: balance - lockedRewards,
		PendingRewards:  0,
	}

	return overview, nil
}

// GetRewardHistory returns reward history
func (s *Service) GetRewardHistory(minerID string) ([]RewardRecord, error) {
	var records []RewardRecord
	err := s.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Limit(100).
		Find(&records).Error
	return records, err
}

// GetLockedRewards returns currently locked rewards
func (s *Service) GetLockedRewards(minerID string) ([]AITLock, error) {
	var locks []AITLock
	err := s.db.Where("miner_id = ? AND status = ?", minerID, "locked").
		Find(&locks).Error
	return locks, err
}

// GetAvailableRewards returns unlocked and available rewards
func (s *Service) GetAvailableRewards(minerID string) (int64, error) {
	// Get total balance
	balance, err := s.tokenService.BalanceOf(minerID)
	if err != nil {
		return 0, err
	}

	// Get locked amount
	var locked int64
	s.db.Model(&AITLock{}).
		Where("miner_id = ? AND status = ? AND unlock_at > ?", minerID, "locked", time.Now()).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&locked)

	return balance - locked, nil
}

// GetPrice delegates to the oracle to retrieve the official price for a model.
func (s *Service) GetPrice(model string) (float64, error) {
	return s.oracle.GetPrice(model)
}

// UnlockExpiredRewards unlocks rewards past their lock period
func (s *Service) UnlockExpiredRewards() error {
	now := time.Now()
	
	// Find expired locks
	var expired []AITLock
	if err := s.db.Where("status = ? AND unlock_at <= ?", "locked", now).Find(&expired).Error; err != nil {
		return err
	}

	// Update status
	for _, lock := range expired {
		s.db.Model(&AITLock{}).Where("id = ?", lock.ID).Update("status", "unlocked")
	}

	return nil
}

// ModelUsage represents API usage for reward calculation
type ModelUsage struct {
	Model       string
	Tokens      int64
	RequestTime time.Time
}

func generateRewardID() string {
	return time.Now().Format("20060102150405") + "-" + randomRewardString(8)
}

func randomRewardString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

// ErrInsufficientBalance is returned when miner has insufficient balance
var ErrInsufficientBalance = errors.New("insufficient balance")
