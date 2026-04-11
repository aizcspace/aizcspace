package models

import (
	"time"

	"github.com/google/uuid"
)

// TransactionType represents the type of a balance transaction
type TransactionType string

const (
	// TransactionTypeDeposit - deposit funds
	TransactionTypeDeposit TransactionType = "deposit"
	// TransactionTypeWithdrawal - withdraw funds
	TransactionTypeWithdrawal TransactionType = "withdrawal"
	// TransactionTypeUsage - usage charge
	TransactionTypeUsage TransactionType = "usage"
	// TransactionTypeRefund - refund
	TransactionTypeRefund TransactionType = "refund"
	// TransactionTypeStaking - staking
	TransactionTypeStaking TransactionType = "staking"
	// TransactionTypeUnstaking - unstaking
	TransactionTypeUnstaking TransactionType = "unstaking"
	// TransactionTypeReward - staking reward
	TransactionTypeReward TransactionType = "reward"
	// TransactionTypeTransfer - transfer between projects
	TransactionTypeTransfer TransactionType = "transfer"
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	// TransactionStatusPending - transaction is pending
	TransactionStatusPending TransactionStatus = "pending"
	// TransactionStatusCompleted - transaction is completed
	TransactionStatusCompleted TransactionStatus = "completed"
	// TransactionStatusFailed - transaction failed
	TransactionStatusFailed TransactionStatus = "failed"
	// TransactionStatusCancelled - transaction was cancelled
	TransactionStatusCancelled TransactionStatus = "cancelled"
)

// ProjectBalanceTransaction represents a balance transaction for a project
type ProjectBalanceTransaction struct {
	ID          string            `json:"id" gorm:"primaryKey;type:uuid"`
	ProjectID   string            `json:"project_id" gorm:"index;not null"`
	Type        TransactionType   `json:"type" gorm:"index;not null"`
	Amount      int64             `json:"amount"` // Positive for credit, negative for debit
	Balance     int64             `json:"balance"` // Balance after transaction
	Status      TransactionStatus `json:"status" gorm:"default:pending;index"`

	// Transaction details
	Description string                 `json:"description"`
	ReferenceID string                 `json:"reference_id" gorm:"index"` // Related entity ID (workflow run, etc.)
	Metadata    map[string]interface{} `json:"metadata" gorm:"serializer:json"`

	// Blockchain info (for on-chain transactions)
	TxHash      string `json:"tx_hash" gorm:"index"`
	ChainID     string `json:"chain_id"`

	// User who initiated the transaction
	InitiatedBy string `json:"initiated_by"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	FailedAt    *time.Time `json:"failed_at,omitempty"`
}

// TableName returns the table name for the transaction
func (ProjectBalanceTransaction) TableName() string {
	return "project_balance_transactions"
}

// BeforeCreate hook to ensure ID is set
func (t *ProjectBalanceTransaction) BeforeCreate() error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	if t.Status == "" {
		t.Status = TransactionStatusPending
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now()
	}
	return nil
}

// Complete marks the transaction as completed
func (t *ProjectBalanceTransaction) Complete() {
	now := time.Now()
	t.Status = TransactionStatusCompleted
	t.CompletedAt = &now
}

// Fail marks the transaction as failed
func (t *ProjectBalanceTransaction) Fail() {
	now := time.Now()
	t.Status = TransactionStatusFailed
	t.FailedAt = &now
}

// IsCredit checks if this is a credit transaction
func (t *ProjectBalanceTransaction) IsCredit() bool {
	return t.Amount > 0
}

// IsDebit checks if this is a debit transaction
func (t *ProjectBalanceTransaction) IsDebit() bool {
	return t.Amount < 0
}

// ProjectBalance represents the current balance info for a project
type ProjectBalance struct {
	ProjectID         string    `json:"project_id"`
	AvailableBalance  int64     `json:"available_balance"`
	StakedAmount      int64     `json:"staked_amount"`
	PendingWithdrawal int64     `json:"pending_withdrawal"`
	TotalDeposited    int64     `json:"total_deposited"`
	TotalUsed         int64     `json:"total_used"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ProjectStakingInfo represents staking information for a project
type ProjectStakingInfo struct {
	ProjectID       string    `json:"project_id"`
	Status          string    `json:"status"` // none/pending/active/unstaking
	StakedAmount    int64     `json:"staked_amount"`
	PendingRewards  int64     `json:"pending_rewards"`
	ClaimedRewards  int64     `json:"claimed_rewards"`
	APY             float64   `json:"apy"`
	StakedAt        *time.Time `json:"staked_at,omitempty"`
	UnstakeAt       *time.Time `json:"unstake_at,omitempty"`
	LockPeriodDays  int       `json:"lock_period_days"`
	MinStakeAmount  int64     `json:"min_stake_amount"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CanUnstake checks if the staking can be unstaked
func (s *ProjectStakingInfo) CanUnstake() bool {
	if s.Status != "active" || s.StakedAt == nil {
		return false
	}
	minUnstakeTime := s.StakedAt.AddDate(0, 0, s.LockPeriodDays)
	return time.Now().After(minUnstakeTime)
}

// CalculateRewards calculates pending rewards
func (s *ProjectStakingInfo) CalculateRewards() int64 {
	if s.Status != "active" || s.StakedAt == nil {
		return 0
	}

	daysStaked := time.Since(*s.StakedAt).Hours() / 24
	dailyRate := s.APY / 365.0 / 100.0

	return int64(float64(s.StakedAmount) * dailyRate * daysStaked)
}
