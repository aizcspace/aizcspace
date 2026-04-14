// Package models defines the data models for the marketplace payment system.
package models

import (
	"time"

	"github.com/google/uuid"
)

// PaymentType represents the type of payment for a resource.
type PaymentType string

const (
	// PaymentTypeOneTime is a one-time purchase.
	PaymentTypeOneTime PaymentType = "one_time"
	// PaymentTypeMonthly is a monthly subscription.
	PaymentTypeMonthly PaymentType = "monthly"
	// PaymentTypeYearly is a yearly subscription.
	PaymentTypeYearly PaymentType = "yearly"
)

// TransactionStatus represents the status of a transaction.
type TransactionStatus string

const (
	// TransactionStatusPending means the transaction is pending.
	TransactionStatusPending TransactionStatus = "pending"
	// TransactionStatusCompleted means the transaction is completed.
	TransactionStatusCompleted TransactionStatus = "completed"
	// TransactionStatusFailed means the transaction failed.
	TransactionStatusFailed TransactionStatus = "failed"
	// TransactionStatusRefunded means the transaction was refunded.
	TransactionStatusRefunded TransactionStatus = "refunded"
	// TransactionStatusProcessing means the transaction is being processed.
	TransactionStatusProcessing TransactionStatus = "processing"
	// TransactionStatusCancelled means the transaction was cancelled.
	TransactionStatusCancelled TransactionStatus = "cancelled"
)

// TransactionType represents the type of transaction.
type TransactionType string

const (
	// TransactionTypePurchase is a purchase transaction.
	TransactionTypePurchase TransactionType = "purchase"
	// TransactionTypeSubscription is a subscription transaction.
	TransactionTypeSubscription TransactionType = "subscription"
	// TransactionTypeRefund is a refund transaction.
	TransactionTypeRefund TransactionType = "refund"
	// TransactionTypeUsage is a usage-based transaction.
	TransactionTypeUsage TransactionType = "usage"
	// TransactionTypePayout is a payout transaction.
	TransactionTypePayout TransactionType = "payout"
	// TransactionTypePlatformFee is a platform fee transaction.
	TransactionTypePlatformFee TransactionType = "platform_fee"
)

// Transaction represents a payment transaction in the marketplace.
type Transaction struct {
	ID           string            `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string            `json:"user_id" gorm:"index;not null"`
	ResourceID   string            `json:"resource_id" gorm:"index;not null"`
	OwnerID      string            `json:"owner_id" gorm:"index;not null"` // Resource owner
	Amount       int64             `json:"amount" gorm:"not null"`         // AIZC amount (in smallest unit)
	PlatformFee  int64             `json:"platform_fee" gorm:"not null"`   // Platform fee (20%)
	DeveloperFee int64             `json:"developer_fee" gorm:"not null"`  // Developer fee (80%)
	Type         PaymentType       `json:"type" gorm:"not null"`           // one_time, monthly, yearly
	Status       TransactionStatus `json:"status" gorm:"index;not null;default:'pending'"`
	TxHash       string            `json:"tx_hash" gorm:"index"`           // On-chain transaction hash
	RefundTxHash string            `json:"refund_tx_hash" gorm:"index"`    // Refund transaction hash
	RefundReason string            `json:"refund_reason"`
	ErrorMessage string            `json:"error_message"`                   // Error message for failed transactions
	CreatedAt    time.Time         `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time         `json:"updated_at" gorm:"autoUpdateTime"`
	CompletedAt  *time.Time        `json:"completed_at"`
	RefundedAt   *time.Time        `json:"refunded_at"`
	ExpiresAt    *time.Time        `json:"expires_at"` // For subscriptions
}

// TransactionResourceStats represents sales statistics for a resource.
type TransactionResourceStats struct {
	ResourceID       string  `json:"resource_id"`
	TotalSales       int64   `json:"total_sales"`
	TotalRevenue     int64   `json:"total_revenue"`
	PlatformRevenue  int64   `json:"platform_revenue"`
	DeveloperRevenue int64   `json:"developer_revenue"`
	RefundCount      int64   `json:"refund_count"`
	RefundAmount     int64   `json:"refund_amount"`
}

// UserPurchase represents a user's purchase record for access control.
type UserPurchase struct {
	ID         string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID     string     `json:"user_id" gorm:"index;not null"`
	ResourceID string     `json:"resource_id" gorm:"index;not null"`
	TxID       string     `json:"tx_id" gorm:"index;not null"`
	Type       PaymentType `json:"type" gorm:"not null"`
	ValidUntil *time.Time `json:"valid_until"` // For subscriptions
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// RefundRequest represents a refund request.
type RefundRequest struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	TxID        string    `json:"tx_id" gorm:"index;not null"`
	UserID      string    `json:"user_id" gorm:"index;not null"`
	Reason      string    `json:"reason" gorm:"not null"`
	Status      string    `json:"status" gorm:"default:'pending'"` // pending, approved, rejected
	ProcessedBy string    `json:"processed_by"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// NewTransaction creates a new transaction with calculated fees.
func NewTransaction(userID, resourceID, ownerID string, amount int64, paymentType PaymentType) *Transaction {
	platformFee := int64(float64(amount) * 0.2)  // 20% platform fee
	developerFee := amount - platformFee          // 80% developer fee

	return &Transaction{
		ID:           uuid.New().String(),
		UserID:       userID,
		ResourceID:   resourceID,
		OwnerID:      ownerID,
		Amount:       amount,
		PlatformFee:  platformFee,
		DeveloperFee: developerFee,
		Type:         paymentType,
		Status:       TransactionStatusPending,
	}
}

// IsValid checks if the transaction is valid.
func (t *Transaction) IsValid() bool {
	return t.Amount > 0 && t.UserID != "" && t.ResourceID != "" && t.OwnerID != ""
}

// CanRefund checks if the transaction can be refunded.
func (t *Transaction) CanRefund() bool {
	return t.Status == TransactionStatusCompleted && t.RefundTxHash == ""
}

// IsSubscription checks if this is a subscription payment.
func (t *Transaction) IsSubscription() bool {
	return t.Type == PaymentTypeMonthly || t.Type == PaymentTypeYearly
}

// CalculateExpiryDate calculates the expiry date for a subscription.
func (t *Transaction) CalculateExpiryDate() *time.Time {
	if !t.IsSubscription() {
		return nil
	}

	var expiry time.Time
	switch t.Type {
	case PaymentTypeMonthly:
		expiry = t.CreatedAt.AddDate(0, 1, 0)
	case PaymentTypeYearly:
		expiry = t.CreatedAt.AddDate(1, 0, 0)
	}
	return &expiry
}

// IsCompleted checks if the transaction is completed.
func (t *Transaction) IsCompleted() bool {
	return t.Status == TransactionStatusCompleted
}

// IsPending checks if the transaction is pending or processing.
func (t *Transaction) IsPending() bool {
	return t.Status == TransactionStatusPending || t.Status == TransactionStatusProcessing
}

// TableName returns the table name for the transaction.
func (Transaction) TableName() string {
	return "marketplace_transactions"
}

// TableName returns the table name for the user purchase.
func (UserPurchase) TableName() string {
	return "marketplace_user_purchases"
}

// TableName returns the table name for the refund request.
func (RefundRequest) TableName() string {
	return "marketplace_refund_requests"
}

// PayoutStatus represents the status of a payout.
type PayoutStatus string

const (
	// PayoutStatusPending means the payout is pending.
	PayoutStatusPending PayoutStatus = "pending"
	// PayoutStatusProcessing means the payout is being processed.
	PayoutStatusProcessing PayoutStatus = "processing"
	// PayoutStatusCompleted means the payout is completed.
	PayoutStatusCompleted PayoutStatus = "completed"
	// PayoutStatusFailed means the payout failed.
	PayoutStatusFailed PayoutStatus = "failed"
)

// Payout represents a payout to a seller.
type Payout struct {
	ID           string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	SellerID     string       `json:"seller_id" gorm:"index;not null"`
	Amount       int64        `json:"amount" gorm:"not null"`          // AIZC amount (in smallest unit)
	Status       PayoutStatus `json:"status" gorm:"index;not null;default:'pending'"`
	TxHash       string       `json:"tx_hash" gorm:"index"`            // On-chain transaction hash
	Description  string       `json:"description"`
	PeriodStart  time.Time    `json:"period_start"`                     // Settlement period start
	PeriodEnd    time.Time    `json:"period_end"`                       // Settlement period end
	CompletedAt  *time.Time   `json:"completed_at"`
	CreatedAt    time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for the payout.
func (Payout) TableName() string {
	return "marketplace_payouts"
}
