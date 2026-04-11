// Package account provides miner account management
package account

import (
	"time"
)

// Account represents a miner API account
type Account struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	MinerID       string    `json:"miner_id" gorm:"index;not null"`
	Provider      string    `json:"provider" gorm:"index;not null"` // openai, anthropic, google, etc.
	AccountType   string    `json:"account_type" gorm:"not null"`   // official, shared
	APIKey        string    `json:"-" gorm:"column:encrypted_api_key"` // encrypted
	APIKeyHash    string    `json:"api_key_hash" gorm:"uniqueIndex"`
	APIEndpoint   string    `json:"api_endpoint" gorm:"column:api_endpoint"`
	
	// Concurrency and limits
	MaxConcurrency int       `json:"max_concurrency" gorm:"default:10"`
	
	// Quota management
	MonthlyQuota   float64   `json:"monthly_quota"`  // in USD
	UsedQuota      float64   `json:"used_quota"`
	QuotaResetAt   time.Time `json:"quota_reset_at"`
	
	// Rate limits
	RPM           int       `json:"rpm"`            // requests per minute
	RPD           int       `json:"rpd"`            // requests per day
	CurrentRPM    int       `json:"current_rpm"`    // rolling window
	CurrentRPD    int       `json:"current_rpd"`
	
	// Health status
	Status        string    `json:"status" gorm:"index"` // active, degraded, blocked, exhausted
	FailedTests   int       `json:"failed_tests"`    // consecutive failed tests
	IsVerified    bool      `json:"is_verified"`     // account verified
	LastCheckAt   time.Time `json:"last_check_at"`
	NextCheckAt   time.Time `json:"next_check_at"`
	ErrorCount    int       `json:"error_count"`
	LastError     string    `json:"last_error"`
	
	// Pricing
	BasePrice     float64   `json:"base_price"`    // multiplier for pricing
	
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AccountStatus represents account status
type AccountStatus string

const (
	StatusActive    AccountStatus = "active"
	StatusDegraded  AccountStatus = "degraded"
	StatusBlocked   AccountStatus = "blocked"
	StatusExhausted AccountStatus = "exhausted"
)

// Config holds account manager configuration
type Config struct {
	CheckInterval      time.Duration
	DegradedThreshold  int
	BlockedThreshold   int
	MaxAccountsPerMiner int
	EncryptionKey     []byte // AES-256 key
}
