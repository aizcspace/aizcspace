// Package types provides type definitions for miner AI API
package types

import (
	"time"
)

// JSONB is a custom type for JSON data
type JSONB map[string]interface{}

// APIKeyStatus represents API key status
type APIKeyStatus string

const (
	APIKeyStatusActive   APIKeyStatus = "active"
	APIKeyStatusInactive APIKeyStatus = "inactive"
	APIKeyStatusExpired  APIKeyStatus = "expired"
	APIKeyStatusRevoked  APIKeyStatus = "revoked"
)

// APIKey represents an API key for accessing AI services
type APIKey struct {
	ID            string       `json:"id" gorm:"primaryKey"`
	UserID        string       `json:"user_id" gorm:"index"`
	Key           string       `json:"key" gorm:"uniqueIndex"`
	Name          string       `json:"name"`
	Permissions   JSONB        `json:"permissions" gorm:"type:jsonb"`
	RateLimit     int          `json:"rate_limit"`      // requests per minute
	MonthlyBudget float64      `json:"monthly_budget"`  // AIZC
	CurrentSpend  float64      `json:"current_spend"`   // AIZC spent this month
	Status        APIKeyStatus `json:"status"`
	LastUsedAt    *time.Time   `json:"last_used_at"`
	ExpiresAt     *time.Time   `json:"expires_at"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// TableName returns the table name
func (APIKey) TableName() string {
	return "miner_ai_api_keys"
}

// UsageRecord represents API usage record
type UsageRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	APIKeyID     string    `json:"api_key_id" gorm:"index"`
	UserID       string    `json:"user_id" gorm:"index"`
	Model        string    `json:"model"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	Cost         float64   `json:"cost"`      // AIZC
	MinerID      string    `json:"miner_id"`  // which miner served the request
	Latency      int64     `json:"latency"`   // ms
	Status       string    `json:"status"`    // success, error
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name
func (UsageRecord) TableName() string {
	return "miner_ai_usage_records"
}

// ChatRequest represents OpenAI-compatible chat request
type ChatRequest struct {
	Model       string    `json:"model" binding:"required"`
	Messages    []Message `json:"messages" binding:"required"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	TopP        float64   `json:"top_p"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"`
}

// ChatResponse represents OpenAI-compatible chat response
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a response choice
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

// StreamResponse represents streaming response
type StreamResponse struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []StreamChoice `json:"choices"`
}

// StreamChoice represents streaming choice
type StreamChoice struct {
	Index        int    `json:"index"`
	Delta        Delta  `json:"delta"`
	FinishReason string `json:"finish_reason"`
}

// Delta represents delta in streaming
type Delta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

// Model represents an AI model
type Model struct {
	ID         string   `json:"id"`
	Object     string   `json:"object"`
	Created    int64    `json:"created"`
	OwnedBy    string   `json:"owned_by"`
	Permission []Permission `json:"permission"`
}

// Permission represents model permission
type Permission struct {
	ID                 string `json:"id"`
	Object             string `json:"object"`
	Created            int64  `json:"created"`
	AllowCreateEngine  bool   `json:"allow_create_engine"`
	AllowSampling      bool   `json:"allow_sampling"`
	AllowLogprobs      bool   `json:"allow_logprobs"`
	AllowSearchIndices bool   `json:"allow_search_indices"`
	AllowView          bool   `json:"allow_view"`
	AllowFineTuning    bool   `json:"allow_fine_tuning"`
	Organization       string `json:"organization"`
	Group              string `json:"group"`
	IsBlocking         bool   `json:"is_blocking"`
}

// CreateAPIKeyRequest represents create API key request
type CreateAPIKeyRequest struct {
	Name          string   `json:"name" binding:"required"`
	Permissions   []string `json:"permissions"`
	RateLimit     int      `json:"rate_limit"`
	MonthlyBudget float64  `json:"monthly_budget"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

// APIKeyResponse represents API key response
type APIKeyResponse struct {
	ID            string       `json:"id"`
	Key           string       `json:"key"`
	Name          string       `json:"name"`
	Permissions   []string     `json:"permissions"`
	RateLimit     int          `json:"rate_limit"`
	MonthlyBudget float64      `json:"monthly_budget"`
	CurrentSpend  float64      `json:"current_spend"`
	Status        APIKeyStatus `json:"status"`
	LastUsedAt    *time.Time   `json:"last_used_at"`
	ExpiresAt     *time.Time   `json:"expires_at"`
	CreatedAt     time.Time    `json:"created_at"`
}

// UsageStats represents usage statistics
type UsageStats struct {
	Period         string  `json:"period"`          // 2024-01
	TotalRequests  int64   `json:"total_requests"`
	TotalTokens    int64   `json:"total_tokens"`
	InputTokens    int64   `json:"input_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	Cost           float64 `json:"cost"`            // AIZC
	AverageLatency int64   `json:"average_latency"` // ms
}

// ModelPricing represents model pricing
type ModelPricing struct {
	Model        string  `json:"model"`
	InputPrice   float64 `json:"input_price"`   // AIZC per 1K tokens
	OutputPrice  float64 `json:"output_price"`  // AIZC per 1K tokens
	ContextSize  int     `json:"context_size"`
}

// MinerNode represents a miner node
type MinerNode struct {
	ID          string  `json:"id"`
	Endpoint    string  `json:"endpoint"`
	Models      []string `json:"models"`
	Status      string  `json:"status"`
	Latency     int64   `json:"latency"`
	Load        float64 `json:"load"`
	Reputation  float64 `json:"reputation"`
}
