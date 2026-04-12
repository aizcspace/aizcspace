// Package types provides type definitions for admin module
package types

import (
	"time"
)

// APIKey represents an API key for AI Gateway access
type APIKey struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	KeyHash        string    `json:"key_hash" gorm:"index"`
	Prefix         string    `json:"prefix"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	UserID         string    `json:"user_id" gorm:"index"`
	OrganizationID string    `json:"organization_id"`
	Status         string    `json:"status"` // active, inactive, revoked
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastUsedAt     time.Time `json:"last_used_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	RevokedBy      string     `json:"revoked_by,omitempty"`
	RevokeReason   string     `json:"revoke_reason,omitempty"`
	RateLimit      int        `json:"rate_limit"`
	Burst          int        `json:"burst"`
	AllowedModels  string     `json:"allowed_models" gorm:"type:text"` // JSON array
	Permissions    string     `json:"permissions" gorm:"type:text"`    // JSON object
}

// TableName returns the table name for APIKey
func (APIKey) TableName() string {
	return "api_keys"
}

// AIGatewayStats represents AI Gateway usage statistics
type AIGatewayStats struct {
	TotalRequests      int64   `json:"total_requests"`
	TotalTokens        int64   `json:"total_tokens"`
	PromptTokens       int64   `json:"prompt_tokens"`
	CompletionTokens   int64   `json:"completion_tokens"`
	ActiveUsers        int     `json:"active_users"`
	ActiveKeys         int     `json:"active_keys"`
	AvgResponseTime    float64 `json:"avg_response_time_ms"`
	ErrorRate          float64 `json:"error_rate"`
	Period             string  `json:"period"` // day, week, month
}

// ModelUsage represents usage statistics for a specific model
type ModelUsage struct {
	ModelID          string  `json:"model_id"`
	ModelName        string  `json:"model_name"`
	Provider         string  `json:"provider"`
	TotalRequests    int64   `json:"total_requests"`
	TotalTokens      int64   `json:"total_tokens"`
	AvgTokensPerReq  float64 `json:"avg_tokens_per_request"`
	CostEstimate     float64 `json:"cost_estimate"` // in AIZC
}

// UserAIGatewayUsage represents AI Gateway usage for a specific user
type UserAIGatewayUsage struct {
	UserID           string    `json:"user_id"`
	UserEmail        string    `json:"user_email"`
	TotalRequests    int64     `json:"total_requests"`
	TotalTokens      int64     `json:"total_tokens"`
	APIKeyCount      int       `json:"api_key_count"`
	LastActiveAt     time.Time `json:"last_active_at"`
}

// AIGatewayLog represents a single AI Gateway request log
type AIGatewayLog struct {
	ID               string    `json:"id" gorm:"primaryKey"`
	APIKeyID         string    `json:"api_key_id" gorm:"index"`
	UserID           string    `json:"user_id" gorm:"index"`
	Model            string    `json:"model"`
	Provider         string    `json:"provider"`
	RequestType      string    `json:"request_type"` // chat, embedding
	Status           string    `json:"status"`       // success, error
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	TotalTokens      int       `json:"total_tokens"`
	LatencyMs        int       `json:"latency_ms"`
	ErrorMessage     string    `json:"error_message,omitempty"`
	IPAddress        string    `json:"ip_address"`
	CreatedAt        time.Time `json:"created_at" gorm:"index"`
}

// TableName returns the table name for AIGatewayLog
func (AIGatewayLog) TableName() string {
	return "ai_gateway_logs"
}

// AIProvider represents an AI model provider configuration
type AIProvider struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // openai, anthropic, google, etc.
	Endpoint    string    `json:"endpoint"`
	Status      string    `json:"status"` // active, inactive
	Models      string    `json:"models" gorm:"type:text"` // JSON array of supported models
	Config      string    `json:"config" gorm:"type:text"` // JSON configuration
	Priority    int       `json:"priority"` // routing priority
	Weight      int       `json:"weight"`   // load balancing weight
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for AIProvider
func (AIProvider) TableName() string {
	return "ai_providers"
}

// ListAPIKeysRequest represents a request to list API keys
type ListAPIKeysRequest struct {
	UserID     string `json:"user_id,omitempty" form:"user_id"`
	Status     string `json:"status,omitempty" form:"status"`
	Search     string `json:"search,omitempty" form:"search"`
	Page       int    `json:"page,omitempty" form:"page"`
	PageSize   int    `json:"page_size,omitempty" form:"page_size"`
}

// ListAPIKeysResponse represents a response for listing API keys
type ListAPIKeysResponse struct {
	Data     []APIKey `json:"data"`
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// RevokeAPIKeyRequest represents a request to revoke an API key
type RevokeAPIKeyRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// AIGatewayDashboardStats represents dashboard statistics
type AIGatewayDashboardStats struct {
	TodayStats        AIGatewayStats   `json:"today_stats"`
	WeekStats         AIGatewayStats   `json:"week_stats"`
	MonthStats        AIGatewayStats   `json:"month_stats"`
	TopModels         []ModelUsage     `json:"top_models"`
	TopUsers          []UserAIGatewayUsage `json:"top_users"`
	RecentErrors      []AIGatewayLog   `json:"recent_errors"`
}
