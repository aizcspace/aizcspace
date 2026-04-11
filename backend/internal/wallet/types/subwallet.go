// Package types provides types for wallet management
package types

import (
	"time"
)

// SubWalletType represents the type of sub-wallet
type SubWalletType string

const (
	SubWalletTypeAPI       SubWalletType = "api"
	SubWalletTypeMCP       SubWalletType = "mcp"
	SubWalletTypeSkill     SubWalletType = "skill"
	SubWalletTypeAgent     SubWalletType = "agent"
	SubWalletTypeWorkflow  SubWalletType = "workflow"
)

// SubWalletStatus represents the status of a sub-wallet
type SubWalletStatus string

const (
	SubWalletStatusActive   SubWalletStatus = "active"
	SubWalletStatusFrozen   SubWalletStatus = "frozen"
	SubWalletStatusClosed   SubWalletStatus = "closed"
)

// SubWallet represents a resource-specific sub-wallet
type SubWallet struct {
	ID          string          `json:"id" db:"id" gorm:"primaryKey"`
	UserID      string          `json:"user_id" db:"user_id" gorm:"index"`
	MasterID    string          `json:"master_id" db:"master_id" gorm:"index"`
	Type        SubWalletType   `json:"type" db:"type"`
	Name        string          `json:"name" db:"name"`
	Address     string          `json:"address" db:"address" gorm:"uniqueIndex"`
	Balance     float64         `json:"balance" db:"balance"`
	TotalIn     float64         `json:"total_in" db:"total_in"`
	TotalOut    float64         `json:"total_out" db:"total_out"`
	Status      SubWalletStatus `json:"status" db:"status"`
	ResourceID  *string         `json:"resource_id,omitempty" db:"resource_id"`
	Description string          `json:"description" db:"description"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// TableName returns the table name for SubWallet
func (SubWallet) TableName() string {
	return "sub_wallets"
}

// MasterWallet represents the main wallet for a user
type MasterWallet struct {
	ID           string    `json:"id" db:"id" gorm:"primaryKey"`
	UserID       string    `json:"user_id" db:"user_id" gorm:"uniqueIndex"`
	Address      string    `json:"address" db:"address" gorm:"uniqueIndex"`
	Balance      float64   `json:"balance" db:"balance"`
	StakedAmount float64   `json:"staked_amount" db:"staked_amount"`
	TotalIn      float64   `json:"total_in" db:"total_in"`
	TotalOut     float64   `json:"total_out" db:"total_out"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// TableName returns the table name for MasterWallet
func (MasterWallet) TableName() string {
	return "master_wallets"
}

// WalletBalance represents balance summary for all wallets
type WalletBalance struct {
	Master   *MasterWallet  `json:"master"`
	SubWallets []*SubWallet `json:"sub_wallets"`
	Total    float64        `json:"total"`
}

// CreateSubWalletRequest represents a request to create a sub-wallet
type CreateSubWalletRequest struct {
	Type        SubWalletType `json:"type" binding:"required"`
	Name        string        `json:"name" binding:"required"`
	ResourceID  *string       `json:"resource_id,omitempty"`
	Description string        `json:"description"`
}

// CollectToMasterRequest represents a request to collect funds to master wallet
type CollectToMasterRequest struct {
	SubWalletID string  `json:"sub_wallet_id" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
}

// WithdrawFromSubRequest represents a request to withdraw from sub-wallet
type WithdrawFromSubRequest struct {
	SubWalletID string  `json:"sub_wallet_id" binding:"required"`
	ToAddress   string  `json:"to_address" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
}

// WalletTransaction represents a wallet transaction
type WalletTransaction struct {
	ID            string    `json:"id" db:"id" gorm:"primaryKey"`
	FromWalletID  string    `json:"from_wallet_id" db:"from_wallet_id"`
	ToWalletID    string    `json:"to_wallet_id" db:"to_wallet_id"`
	FromAddress   string    `json:"from_address" db:"from_address"`
	ToAddress     string    `json:"to_address" db:"to_address"`
	Amount        float64   `json:"amount" db:"amount"`
	Type          string    `json:"type" db:"type"`
	Status        string    `json:"status" db:"status"`
	TxHash        *string   `json:"tx_hash,omitempty" db:"tx_hash"`
	Description   string    `json:"description" db:"description"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// TableName returns the table name for WalletTransaction
func (WalletTransaction) TableName() string {
	return "wallet_transactions"
}

// Transaction types
const (
	TxTypeDeposit    = "deposit"
	TxTypeWithdraw   = "withdraw"
	TxTypeTransfer   = "transfer"
	TxTypeCollect    = "collect"
	TxTypePayment    = "payment"
	TxTypeReward     = "reward"
)

// Transaction statuses
const (
	TxStatusPending   = "pending"
	TxStatusCompleted = "completed"
	TxStatusFailed    = "failed"
)
