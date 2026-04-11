// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// PaymentMethod represents payment method
type PaymentMethod string

const (
	PaymentMethodAIZC PaymentMethod = "AIZC"
	PaymentMethodAIT  PaymentMethod = "AIT"
)

// PaymentStatus represents payment status
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

// Payment represents a payment transaction
type Payment struct {
	ID         string        `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID    string        `json:"order_id" gorm:"uniqueIndex;not null"`
	UserID     string        `json:"user_id" gorm:"index;not null"`
	MerchantID string        `json:"merchant_id" gorm:"index;not null"`

	// Payment details
	Amount   int64         `json:"amount" gorm:"not null"`
	Currency string        `json:"currency" gorm:"default:'AIZC'"`
	Method   PaymentMethod `json:"method" gorm:"not null"`
	Status   PaymentStatus `json:"status" gorm:"default:pending;index"`

	// Token payment details
	TokenType     string `json:"token_type"`      // AIZC or AIT
	TxHash        string `json:"tx_hash" gorm:"index"`
	BlockHeight   int64  `json:"block_height"`
	Confirmations int    `json:"confirmations"`

	// Fee breakdown
	PlatformFee int64 `json:"platform_fee" gorm:"default:0"` // 20%
	MerchantFee int64 `json:"merchant_fee" gorm:"default:0"` // 80%

	// Callback
	CallbackURL  string     `json:"callback_url"`
	CallbackSent bool       `json:"callback_sent" gorm:"default:false"`
	CallbackAt   *time.Time `json:"callback_at"`

	// Error handling
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// TableName returns the table name
func (Payment) TableName() string {
	return "ecommerce_payments"
}

// NewPayment creates a new payment
func NewPayment(orderID, userID, merchantID string, amount int64, method PaymentMethod) (*Payment, error) {
	if orderID == "" {
		return nil, errors.New("order ID is required")
	}
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Calculate fees (20% platform, 80% merchant)
	platformFee := int64(float64(amount) * 0.2)
	merchantFee := amount - platformFee

	now := time.Now()
	return &Payment{
		ID:          uuid.New().String(),
		OrderID:     orderID,
		UserID:      userID,
		MerchantID:  merchantID,
		Amount:      amount,
		Currency:    "AIZC",
		Method:      method,
		Status:      PaymentStatusPending,
		PlatformFee: platformFee,
		MerchantFee: merchantFee,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// CanTransitionTo checks if status can transition to target
func (p *Payment) CanTransitionTo(target PaymentStatus) bool {
	validTransitions := map[PaymentStatus][]PaymentStatus{
		PaymentStatusPending:    {PaymentStatusProcessing, PaymentStatusFailed},
		PaymentStatusProcessing: {PaymentStatusCompleted, PaymentStatusFailed},
		PaymentStatusCompleted:  {PaymentStatusRefunded},
		PaymentStatusFailed:     {PaymentStatusPending},
	}

	if p.Status == target {
		return true
	}

	validTargets, exists := validTransitions[p.Status]
	if !exists {
		return false
	}

	for _, valid := range validTargets {
		if valid == target {
			return true
		}
	}
	return false
}

// MarkAsProcessing marks payment as processing
func (p *Payment) MarkAsProcessing(txHash string) error {
	if !p.CanTransitionTo(PaymentStatusProcessing) {
		return errors.New("cannot transition to processing")
	}
	p.Status = PaymentStatusProcessing
	p.TxHash = txHash
	p.UpdatedAt = time.Now()
	return nil
}

// MarkAsCompleted marks payment as completed
func (p *Payment) MarkAsCompleted(confirmations int) error {
	if !p.CanTransitionTo(PaymentStatusCompleted) {
		return errors.New("cannot transition to completed")
	}
	p.Status = PaymentStatusCompleted
	p.Confirmations = confirmations
	now := time.Now()
	p.CompletedAt = &now
	p.UpdatedAt = now
	return nil
}

// MarkAsFailed marks payment as failed
func (p *Payment) MarkAsFailed(code, message string) error {
	if !p.CanTransitionTo(PaymentStatusFailed) {
		return errors.New("cannot transition to failed")
	}
	p.Status = PaymentStatusFailed
	p.ErrorCode = code
	p.ErrorMessage = message
	p.UpdatedAt = time.Now()
	return nil
}

// MarkAsRefunded marks payment as refunded
func (p *Payment) MarkAsRefunded() error {
	if !p.CanTransitionTo(PaymentStatusRefunded) {
		return errors.New("cannot transition to refunded")
	}
	p.Status = PaymentStatusRefunded
	p.UpdatedAt = time.Now()
	return nil
}

// IsCompleted returns true if payment is completed
func (p *Payment) IsCompleted() bool {
	return p.Status == PaymentStatusCompleted
}

// IsFinal returns true if payment is in final state
func (p *Payment) IsFinal() bool {
	return p.Status == PaymentStatusCompleted ||
		p.Status == PaymentStatusFailed ||
		p.Status == PaymentStatusRefunded
}

// PaymentRecord represents a payment record for audit
type PaymentRecord struct {
	ID        string        `json:"id" gorm:"primaryKey;type:uuid"`
	PaymentID string        `json:"payment_id" gorm:"index;not null"`
	TxHash    string        `json:"tx_hash" gorm:"index"`
	Method    PaymentMethod `json:"method"`
	Amount    int64         `json:"amount"`
	Status    string        `json:"status"`
	Details   string        `json:"details" gorm:"type:text"`
	CreatedAt time.Time     `json:"created_at"`
}

// TableName returns the table name
func (PaymentRecord) TableName() string {
	return "ecommerce_payment_records"
}

// NewPaymentRecord creates a new payment record
func NewPaymentRecord(paymentID, txHash string, method PaymentMethod, amount int64, status string) *PaymentRecord {
	return &PaymentRecord{
		ID:        uuid.New().String(),
		PaymentID: paymentID,
		TxHash:    txHash,
		Method:    method,
		Amount:    amount,
		Status:    status,
		CreatedAt: time.Now(),
	}
}

// PaymentCallback represents a payment callback
type PaymentCallback struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	PaymentID    string    `json:"payment_id" gorm:"index;not null"`
	OrderID      string    `json:"order_id" gorm:"index;not null"`
	Status       string    `json:"status"`
	TxHash       string    `json:"tx_hash"`
	Amount       int64     `json:"amount"`
	CallbackURL  string    `json:"callback_url"`
	ResponseCode int       `json:"response_code"`
	ResponseBody string    `json:"response_body" gorm:"type:text"`
	RetryCount   int       `json:"retry_count" gorm:"default:0"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name
func (PaymentCallback) TableName() string {
	return "ecommerce_payment_callbacks"
}
