// Package models provides AIT dual-account types for model market billing
package models

import (
	"time"
)

// TransactionType represents AIT transaction type
type TransactionType string

const (
	// Spending account transactions
	TxTypeRecharge TransactionType = "recharge"
	TxTypeSpend    TransactionType = "spend"
	TxTypeRefund   TransactionType = "refund"

	// Earnings account transactions
	TxTypeModelEarning TransactionType = "model_earning"
	TxTypeDividend     TransactionType = "dividend"
	TxTypeInvestment   TransactionType = "investment"
	TxTypeWithdraw     TransactionType = "withdraw"
)

// AITAccount represents a user's dual-account AIT balance
type AITAccount struct {
	ID              string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID          string    `json:"user_id" gorm:"not null;index"`

	// Spending account
	SpendingBalance float64   `json:"spending_balance" gorm:"default:0"`
	TotalRecharged  float64   `json:"total_recharged" gorm:"default:0"`
	TotalSpent      float64   `json:"total_spent" gorm:"default:0"`

	// Earnings account
	EarningsBalance float64   `json:"earnings_balance" gorm:"default:0"`
	TotalEarned     float64   `json:"total_earned" gorm:"default:0"`
	TotalDividend   float64   `json:"total_dividend" gorm:"default:0"`
	TotalInvested   float64   `json:"total_invested" gorm:"default:0"`

	// Totals
	TotalBalance    float64   `json:"total_balance" gorm:"default:0"`
	Frozen          float64   `json:"frozen" gorm:"default:0"`

	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName returns table name for AITAccount
func (AITAccount) TableName() string {
	return "ait_accounts"
}

// CalculateTotalBalance recalculates total balance
func (a *AITAccount) CalculateTotalBalance() float64 {
	return a.SpendingBalance + a.EarningsBalance - a.Frozen
}

// GetSpendableBalance returns available spending amount
func (a *AITAccount) GetSpendableBalance() float64 {
	return a.SpendingBalance + a.EarningsBalance - a.Frozen
}

// GetInvestableBalance returns available investment amount (earnings only)
func (a *AITAccount) GetInvestableBalance() float64 {
	return a.EarningsBalance
}

// AITTransaction represents a single AIT movement
type AITTransaction struct {
	ID            string          `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string          `json:"user_id" gorm:"not null;index"`
	Type          TransactionType `json:"type" gorm:"not null;index"`
	Amount        float64         `json:"amount"`         // Positive = credit, negative = debit
	AccountType   string          `json:"account_type"`   // "spending" or "earnings"
	BalanceAfter  float64         `json:"balance_after"`
	Reason        string          `json:"reason"`
	RelatedID     string          `json:"related_id" gorm:"index"`     // Model or project ID
	RelatedUserID string          `json:"related_user_id" gorm:"index"` // Counterparty
	CreatedAt     time.Time       `json:"created_at"`
}

// TableName returns table name for AITTransaction
func (AITTransaction) TableName() string {
	return "ait_transactions"
}
