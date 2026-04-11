// Package types provides type definitions for token module
package types

import (
	"time"
)

// TokenType represents token type
type TokenType string

const (
	TokenTypeAIZC TokenType = "AIZC" // Platform token
	TokenTypeAIT  TokenType = "AIT"  // AI Token
)

// Balance represents user token balance
type Balance struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"uniqueIndex:idx_user_token"`
	TokenType TokenType `json:"token_type" gorm:"uniqueIndex:idx_user_token"`
	Balance   float64   `json:"balance"`
	Frozen    float64   `json:"frozen"`
	TotalIn   float64   `json:"total_in"`
	TotalOut  float64   `json:"total_out"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}

// Transaction represents token transaction
type Transaction struct {
	ID            string          `json:"id" gorm:"primaryKey"`
	UserID        string          `json:"user_id" gorm:"index"`
	TokenType     TokenType       `json:"token_type"`
	Type          TransactionType `json:"type"`
	Amount        float64         `json:"amount"`
	BalanceBefore float64         `json:"balance_before"`
	BalanceAfter  float64         `json:"balance_after"`
	ReferenceID   string          `json:"reference_id"` // Related entity ID
	Description   string          `json:"description"`
	CreatedAt     time.Time       `json:"created_at"`
}

// TransactionType represents transaction type
type TransactionType string

const (
	TransactionTypeDeposit   TransactionType = "deposit"
	TransactionTypeWithdraw  TransactionType = "withdraw"
	TransactionTypePurchase  TransactionType = "purchase"
	TransactionTypeReward    TransactionType = "reward"
	TransactionTypeRefund    TransactionType = "refund"
	TransactionTypeTransfer  TransactionType = "transfer"
	TransactionTypeFee       TransactionType = "fee"
)

// Staking represents token staking
type Staking struct {
	ID          string        `json:"id" gorm:"primaryKey"`
	UserID      string        `json:"user_id" gorm:"index"`
	TokenType   TokenType     `json:"token_type"`
	Amount      float64       `json:"amount"`
	Period      int           `json:"period"` // days
	APY         float64       `json:"apy"`
	Reward      float64       `json:"reward"`
	Status      StakingStatus `json:"status"`
	StartedAt   time.Time     `json:"started_at"`
	MaturesAt   time.Time     `json:"matures_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// StakingStatus represents staking status
type StakingStatus string

const (
	StakingStatusActive    StakingStatus = "active"
	StakingStatusMatured   StakingStatus = "matured"
	StakingStatusWithdrawn StakingStatus = "withdrawn"
)
