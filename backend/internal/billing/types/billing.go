// Package types provides billing domain types
package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return json.Unmarshal([]byte(v.(string)), j)
	}
}

// ChargeStatus represents charge status
type ChargeStatus string

const (
	ChargeStatusPending   ChargeStatus = "pending"
	ChargeStatusSuccess   ChargeStatus = "success"
	ChargeStatusFailed    ChargeStatus = "failed"
	ChargeStatusCancelled ChargeStatus = "cancelled"
	ChargeStatusRefunded  ChargeStatus = "refunded"
)

// PaymentMethod represents payment method
type PaymentMethod string

const (
	PaymentMethodAIZC   PaymentMethod = "aizc"   // AIZC token
	PaymentMethodAIT    PaymentMethod = "ait"    // AIT token
	PaymentMethodStripe PaymentMethod = "stripe" // Stripe
	PaymentMethodCrypto PaymentMethod = "crypto" // Crypto
)

// ResourceType represents billable resource type
type ResourceType string

const (
	ResourceTypeAIRequest    ResourceType = "ai_request"    // AI model request
	ResourceTypeStorage      ResourceType = "storage"       // Storage
	ResourceTypeCompute      ResourceType = "compute"       // Compute
	ResourceTypeBandwidth    ResourceType = "bandwidth"     // Bandwidth
	ResourceTypeAPI          ResourceType = "api"           // API call
	ResourceTypeWorkflow     ResourceType = "workflow"      // Workflow execution
	ResourceTypeSkill        ResourceType = "skill"         // Skill execution
	ResourceTypeAdvertisement ResourceType = "advertisement" // Ad
)

// Charge represents a billing charge
type Charge struct {
	ID            string        `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string        `json:"user_id" gorm:"not null;index"`
	ResourceType  ResourceType  `json:"resource_type" gorm:"not null;index"`
	ResourceID    string        `json:"resource_id" gorm:"index"` // e.g., model ID
	Amount        float64       `json:"amount" gorm:"not null"`   // Amount in tokens
	Currency      string        `json:"currency" gorm:"default:'AIZC'"`
	Status        ChargeStatus  `json:"status" gorm:"default:'pending'"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	Description   string        `json:"description"`
	Metadata      JSONB         `json:"metadata" gorm:"type:jsonb"` // Additional charge details

	// Usage metrics
	UsageAmount   float64 `json:"usage_amount"`  // e.g., tokens used, seconds
	UsageUnit     string  `json:"usage_unit"`    // e.g., "tokens", "seconds", "bytes"

	// Timestamps
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	FailedAt      *time.Time `json:"failed_at,omitempty"`
	RefundAt      *time.Time `json:"refund_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// Wallet represents user's wallet
type Wallet struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string    `json:"user_id" gorm:"not null;uniqueIndex"`
	AIZCBalance   float64   `json:"aizc_balance" gorm:"default:0"`
	AITBalance    float64   `json:"ait_balance" gorm:"default:0"`
	LockedAIZC    float64   `json:"locked_aizc" gorm:"default:0"`
	LockedAIT     float64   `json:"locked_ait" gorm:"default:0"`
	TotalDeposited float64  `json:"total_deposited" gorm:"default:0"`
	TotalWithdrawn float64  `json:"total_withdrawn" gorm:"default:0"`
	TotalSpent    float64   `json:"total_spent" gorm:"default:0"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Transaction represents wallet transaction
type Transaction struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	WalletID    string    `json:"wallet_id" gorm:"not null;index"`
	UserID      string    `json:"user_id" gorm:"not null;index"`
	Type        TxType    `json:"type" gorm:"not null"`
	Amount      float64   `json:"amount" gorm:"not null"`
	Currency    string    `json:"currency" gorm:"not null"`
	Balance     float64   `json:"balance"` // Balance after transaction
	Description string    `json:"description"`
	ReferenceID string    `json:"reference_id" gorm:"index"` // e.g., charge_id
	Metadata    JSONB     `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}

// TxType represents transaction type
type TxType string

const (
	TxTypeDeposit    TxType = "deposit"
	TxTypeWithdraw   TxType = "withdraw"
	TxTypeCharge     TxType = "charge"
	TxTypeRefund     TxType = "refund"
	TxTypeReward     TxType = "reward"
	TxTypeTransfer   TxType = "transfer"
)

// PricingTier represents pricing tier
type PricingTier struct {
	ID           string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ResourceType ResourceType `json:"resource_type" gorm:"not null;index"`
	ResourceID   string       `json:"resource_id" gorm:"index"` // Specific resource, empty for default
	MinQuantity  float64      `json:"min_quantity" gorm:"default:0"`
	MaxQuantity  float64      `json:"max_quantity" gorm:"default:-1"` // -1 = unlimited
	UnitPrice    float64      `json:"unit_price" gorm:"not null"`      // Price per unit
	Unit         string       `json:"unit"`                             // e.g., "token", "second", "byte"
	Currency     string       `json:"currency" gorm:"default:'AIZC'"`
	IsDefault    bool         `json:"is_default" gorm:"default:false"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// UsageRecord represents resource usage record
type UsageRecord struct {
	ID           string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string       `json:"user_id" gorm:"not null;index"`
	ResourceType ResourceType `json:"resource_type" gorm:"not null;index"`
	ResourceID   string       `json:"resource_id" gorm:"index"`
	Amount       float64      `json:"amount"` // Usage amount
	Unit         string       `json:"unit"`   // Usage unit
	ChargeID     string       `json:"charge_id" gorm:"index"`
	Status       string       `json:"status" gorm:"default:'unbilled'"` // unbilled, billed, failed
	RecordedAt   time.Time    `json:"recorded_at"`
	CreatedAt    time.Time    `json:"created_at"`
}

// TableName for UsageRecord
func (UsageRecord) TableName() string {
	return "usage_records"
}
