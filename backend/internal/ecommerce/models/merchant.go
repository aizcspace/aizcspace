// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// MerchantStatus represents merchant status
type MerchantStatus string

const (
	MerchantStatusPending    MerchantStatus = "pending"    // 待审核
	MerchantStatusApproved   MerchantStatus = "approved"   // 已通过
	MerchantStatusRejected   MerchantStatus = "rejected"   // 已拒绝
	MerchantStatusSuspended  MerchantStatus = "suspended"  // 已暂停
)

// Merchant represents a merchant
type Merchant struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string         `json:"user_id" gorm:"uniqueIndex;not null"`

	// Store info
	Name        string         `json:"name" gorm:"not null"`
	Slug        string         `json:"slug" gorm:"uniqueIndex;not null"`
	Description string         `json:"description" gorm:"type:text"`
	Logo        string         `json:"logo"`
	Banner      string         `json:"banner"`

	// Contact
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`

	// Business info
	BusinessType    string    `json:"business_type"`
	BusinessLicense string    `json:"business_license"`
	TaxID           string    `json:"tax_id"`

	// Address
	Country  string `json:"country"`
	Province string `json:"province"`
	City     string `json:"city"`
	Address  string `json:"address"`

	// Status
	Status     MerchantStatus `json:"status" gorm:"default:pending;index"`
	StatusNote string         `json:"status_note"`

	// Statistics
	ProductCount int64   `json:"product_count" gorm:"default:0"`
	OrderCount   int64   `json:"order_count" gorm:"default:0"`
	TotalRevenue int64   `json:"total_revenue" gorm:"default:0"`
	Rating       float64 `json:"rating" gorm:"default:0"`

	// Settlement
	SettlementAccount string `json:"settlement_account"`
	SettlementMethod  string `json:"settlement_method"`

	// Timestamps
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ApprovedAt *time.Time `json:"approved_at"`
}

// TableName returns the table name
func (Merchant) TableName() string {
	return "ecommerce_merchants"
}

// NewMerchant creates a new merchant
func NewMerchant(userID, name, slug string) (*Merchant, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if name == "" {
		return nil, errors.New("merchant name is required")
	}
	if slug == "" {
		slug = generateSlug(name)
	}

	now := time.Now()
	return &Merchant{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      name,
		Slug:      slug,
		Status:    MerchantStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Approve approves the merchant
func (m *Merchant) Approve(note string) {
	m.Status = MerchantStatusApproved
	m.StatusNote = note
	now := time.Now()
	m.ApprovedAt = &now
	m.UpdatedAt = now
}

// Reject rejects the merchant
func (m *Merchant) Reject(reason string) {
	m.Status = MerchantStatusRejected
	m.StatusNote = reason
	m.UpdatedAt = time.Now()
}

// Suspend suspends the merchant
func (m *Merchant) Suspend(reason string) {
	m.Status = MerchantStatusSuspended
	m.StatusNote = reason
	m.UpdatedAt = time.Now()
}

// CanSell checks if merchant can sell
func (m *Merchant) CanSell() bool {
	return m.Status == MerchantStatusApproved
}

// SettlementStatus represents settlement status
type SettlementStatus string

const (
	SettlementStatusPending    SettlementStatus = "pending"
	SettlementStatusProcessing SettlementStatus = "processing"
	SettlementStatusCompleted  SettlementStatus = "completed"
	SettlementStatusFailed     SettlementStatus = "failed"
)

// Settlement represents a merchant settlement
type Settlement struct {
	ID             string           `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID     string           `json:"merchant_id" gorm:"index;not null"`

	// Amounts
	TotalAmount    int64            `json:"total_amount" gorm:"not null"`
	MerchantAmount int64            `json:"merchant_amount" gorm:"not null"`
	PlatformFee    int64            `json:"platform_fee" gorm:"not null"`

	// Period
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`

	// Status
	Status SettlementStatus `json:"status" gorm:"default:pending;index"`
	TxHash string           `json:"tx_hash" gorm:"index"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// TableName returns the table name
func (Settlement) TableName() string {
	return "ecommerce_settlements"
}

// NewSettlement creates a new settlement
func NewSettlement(merchantID string, total, merchantAmount, platformFee int64) (*Settlement, error) {
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}
	if total <= 0 {
		return nil, errors.New("total amount must be positive")
	}

	now := time.Now()
	return &Settlement{
		ID:             uuid.New().String(),
		MerchantID:     merchantID,
		TotalAmount:    total,
		MerchantAmount: merchantAmount,
		PlatformFee:    platformFee,
		Status:         SettlementStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// MarkAsProcessing marks settlement as processing
func (s *Settlement) MarkAsProcessing() {
	s.Status = SettlementStatusProcessing
	s.UpdatedAt = time.Now()
}

// MarkAsCompleted marks settlement as completed
func (s *Settlement) MarkAsCompleted(txHash string) {
	s.Status = SettlementStatusCompleted
	s.TxHash = txHash
	now := time.Now()
	s.CompletedAt = &now
	s.UpdatedAt = now
}

// MarkAsFailed marks settlement as failed
func (s *Settlement) MarkAsFailed() {
	s.Status = SettlementStatusFailed
	s.UpdatedAt = time.Now()
}

// MerchantDocument represents merchant verification documents
type MerchantDocument struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID string    `json:"merchant_id" gorm:"index;not null"`
	Type       string    `json:"type" gorm:"not null"` // business_license, id_card, etc.
	FileURL    string    `json:"file_url" gorm:"not null"`
	Status     string    `json:"status" gorm:"default:'pending'"`
	VerifiedAt *time.Time `json:"verified_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the table name
func (MerchantDocument) TableName() string {
	return "ecommerce_merchant_documents"
}
