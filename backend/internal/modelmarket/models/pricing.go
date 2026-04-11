// Package models provides pricing types for model market
package models

import (
	"time"
)

// PricingModel represents pricing model type
type PricingModel string

const (
	PricingPerToken     PricingModel = "per_token"     // Pay per token
	PricingPerCall      PricingModel = "per_call"      // Pay per API call
	PricingPerTokenBatched PricingModel = "per_token_batched" // Batched token pricing
	PricingSubscription PricingModel = "subscription" // Monthly subscription
)

// PriceTier represents a price tier for volume pricing
type PriceTier struct {
	ID             string      `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ModelID        string      `json:"model_id" gorm:"not null;index"`
	Name           string      `json:"name"` // e.g., "Standard", "Premium"
	PricingModel   PricingModel `json:"pricing_model" gorm:"not null"`

	// Token pricing (per 1M tokens)
	InputPricePerMillion  float64 `json:"input_price_per_million"`
	OutputPricePerMillion float64 `json:"output_price_per_million"`

	// Call pricing
	PricePerCall   float64 `json:"price_per_call"`
	PricePerUnit   float64 `json:"price_per_unit"` // For custom units

	// Volume discounts
	MinQuantity    int     `json:"min_quantity"` // Min quantity for this tier
	MaxQuantity    int     `json:"max_quantity"` // Max quantity, -1 = unlimited
	Discount       float64 `json:"discount"`     // Discount percentage (0-100)

	// Currency
	Currency      string   `json:"currency" gorm:"default:'AIT'"`

	// Usage limits
	DailyCallLimit int      `json:"daily_call_limit"` // Max calls per day
	MonthlyCap     float64  `json:"monthly_cap"`      // Max monthly spend

	IsActive      bool      `json:"is_active" gorm:"default:true"`
	IsDefault     bool      `json:"is_default" gorm:"default:false"`

	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName returns table name for PriceTier
func (PriceTier) TableName() string {
	return "price_tiers"
}

// CostEstimate represents estimated cost for a model call
type CostEstimate struct {
	ModelID       string  `json:"model_id"`
	ModelName     string  `json:"model_name"`
	Provider      string  `json:"provider"`

	// Input costs
	InputTokens   int     `json:"input_tokens"`
	InputCost     float64 `json:"input_cost"`

	// Output costs
	OutputTokens  int     `json:"output_tokens"`
	OutputCost    float64 `json:"output_cost"`

	// Total
	TotalTokens   int     `json:"total_tokens"`
	TotalCost     float64 `json:"total_cost"`
	Currency      string  `json:"currency"`

	// Pricing details
	PricingModel  string  `json:"pricing_model"`
	PricePerMillionInput  float64 `json:"price_per_million_input"`
	PricePerMillionOutput float64 `json:"price_per_million_output"`
}

// ShareRevenue represents revenue from model sharing
type ShareRevenue struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ModelID      string    `json:"model_id" gorm:"not null;index"`
	OwnerID      string    `json:"owner_id" gorm:"not null;index"`

	// Revenue breakdown
	GrossRevenue  float64   `json:"gross_revenue"`  // Total revenue before split
	PlatformFee   float64   `json:"platform_fee"`   // Platform's cut
	NetRevenue    float64   `json:"net_revenue"`    // Owner's cut

	// Call stats
	TotalCalls    int       `json:"total_calls"`
	TotalTokens   int64     `json:"total_tokens"`

	// Period
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`

	// Status
	Status        string    `json:"status" gorm:"default:'pending'"` // pending, settled, paid

	SettledAt     *time.Time `json:"settled_at,omitempty"`

	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName returns table name for ShareRevenue
func (ShareRevenue) TableName() string {
	return "share_revenues"
}

// DiscountRule represents discount rules
type DiscountRule struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`

	// Target
	ModelID      string    `json:"model_id" gorm:"index"` // Empty = all models
	UserID       string    `json:"user_id" gorm:"index"`  // Empty = all users
	Provider     string    `json:"provider"`

	// Discount
	DiscountType  string   `json:"discount_type"` // percentage, fixed, volume
	DiscountValue float64  `json:"discount_value"`

	// Conditions
	MinQuantity   int      `json:"min_quantity"`
	MaxQuantity   int      `json:"max_quantity"`

	// Validity
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`

	// Priority
	Priority      int      `json:"priority"` // Higher = applied first

	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName returns table name for DiscountRule
func (DiscountRule) TableName() string {
	return "discount_rules"
}

// BillingRequest represents request for billing a model call
type BillingRequest struct {
	CallerID     string    `json:"caller_id" binding:"required"`
	OwnerID      string    `json:"owner_id"`
	ModelID      string    `json:"model_id" binding:"required"`
	ModelName    string    `json:"model_name"`

	// Usage
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`

	// Cost
	InputCost    float64   `json:"input_cost"`
	OutputCost   float64   `json:"output_cost"`
	TotalCost    float64   `json:"total_cost"`

	// Context
	RequestID    string    `json:"request_id"`
	SessionID    string    `json:"session_id"`
	Metadata     JSONB     `json:"metadata"`
}

// SpendRequest represents request to spend AIT
type SpendRequest struct {
	UserID       string  `json:"user_id" binding:"required"`
	Amount       float64 `json:"amount" binding:"required"`
	ResourceType string  `json:"resource_type"` // e.g., "model_call"
	ResourceID   string  `json:"resource_id"`   // Model ID
	Description  string  `json:"description"`
}

// EarningRecord represents a model earning record
type EarningRecord struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string    `json:"user_id" gorm:"not null;index"`
	ModelID      string    `json:"model_id" gorm:"not null;index"`
	CallerID     string    `json:"caller_id" gorm:"index"`

	Amount       float64   `json:"amount"`       // AIT earned
	GrossAmount  float64   `json:"gross_amount"` // Before platform fee
	PlatformFee  float64   `json:"platform_fee"`
	NetAmount    float64   `json:"net_amount"`   // After platform fee

	CallCount    int       `json:"call_count"`
	TokensUsed   int64     `json:"tokens_used"`

	// Balance after
	BalanceAfter float64   `json:"balance_after"`

	Period       string    `json:"period"` // e.g., "2024-01" for monthly aggregation

	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns table name for EarningRecord
func (EarningRecord) TableName() string {
	return "earning_records"
}
