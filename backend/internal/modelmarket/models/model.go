// Package models provides domain types for model market
package models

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

// ModelProvider represents AI model provider
type ModelProvider string

const (
	ProviderOpenAI     ModelProvider = "openai"
	ProviderAnthropic  ModelProvider = "anthropic"
	ProviderGoogle     ModelProvider = "google"
	ProviderMistral    ModelProvider = "mistral"
	ProviderHuggingFace ModelProvider = "huggingface"
	ProviderOllama     ModelProvider = "ollama"
	ProviderLMStudio   ModelProvider = "lmstudio"
	ProviderLocal      ModelProvider = "local" // User's own deployed model
	ProviderPlatform   ModelProvider = "platform" // GAAS platform shared model
)

// ModelOwnership represents model ownership type
type ModelOwnership string

const (
	OwnershipUser      ModelOwnership = "user"      // User's own model
	OwnershipShared    ModelOwnership = "shared"   // User shared model
	OwnershipPlatform  ModelOwnership = "platform" // Platform owned
)

// ModelStatus represents model deployment status
type ModelStatus string

const (
	StatusPending    ModelStatus = "pending"
	StatusDeploying  ModelStatus = "deploying"
	StatusOnline     ModelStatus = "online"
	StatusOffline    ModelStatus = "offline"
	StatusError      ModelStatus = "error"
)

// Visibility represents model visibility
type Visibility string

const (
	VisibilityPrivate Visibility = "private"
	VisibilityPublic  Visibility = "public"
	VisibilityShared  Visibility = "shared"
)

// AIModel represents an AI model in the marketplace
type AIModel struct {
	ID            string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name          string         `json:"name" gorm:"not null;index"` // e.g., "gpt-4o", "claude-3-opus"
	Provider      ModelProvider  `json:"provider" gorm:"not null;index"`
	Ownership     ModelOwnership `json:"ownership" gorm:"not null;index"`
	OwnerID       string         `json:"owner_id" gorm:"index"` // User ID for user-owned models

	// Model metadata
	DisplayName   string         `json:"display_name"`
	Description   string         `json:"description"`
	Version       string         `json:"version"`
	ContextWindow int            `json:"context_window"` // Max tokens

	// Capabilities
	Capabilities  JSONB          `json:"capabilities" gorm:"type:jsonb"` // e.g., {"vision": true, "function_calling": true}
	InputModalities []string     `json:"input_modalities"` // e.g., ["text", "image"]
	OutputModalities []string    `json:"output_modalities"` // e.g., ["text", "json"]

	// Pricing
	PricePerToken  float64       `json:"price_per_token"`  // Price per token (AIT)
	PricePerCall   float64       `json:"price_per_call"`   // Price per API call (AIT)
	MaxPricePerCall float64      `json:"max_price_per_call"` // Price cap per call (AIT)

	// Sharing configuration
	Visibility     Visibility    `json:"visibility" gorm:"default:'private'"`
	SharedConfig   JSONB         `json:"shared_config" gorm:"type:jsonb"` // ShareConfig embedded

	// API configuration (for user's own API keys)
	APIKeyID       string         `json:"api_key_id" gorm:"index"` // Reference to stored API key
	Endpoint       string         `json:"endpoint"` // Custom endpoint URL

	// Status and health
	Status         ModelStatus   `json:"status" gorm:"default:'pending';index"`
	HealthScore    float64       `json:"health_score" gorm:"default:100"` // 0-100
	LastHealthCheck *time.Time   `json:"last_health_check,omitempty"`

	// Usage stats
	TotalCalls     int64         `json:"total_calls" gorm:"default:0"`
	TotalTokens    int64         `json:"total_tokens" gorm:"default:0"`
	SuccessRate    float64       `json:"success_rate" gorm:"default:100"` // 0-100

	// Quotas
	DailyQuota     int           `json:"daily_quota"` // Max calls per day, 0 = unlimited
	TotalQuota     int           `json:"total_quota"` // Max total calls, 0 = unlimited
	QuotaUsed      int           `json:"quota_used" gorm:"default:0"`

	// Timestamps
	DeployedAt     *time.Time    `json:"deployed_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns table name for AIModel
func (AIModel) TableName() string {
	return "ai_models"
}

// ShareConfig represents model sharing configuration
type ShareConfig struct {
	Enabled        bool     `json:"enabled"`
	PricePerToken  float64  `json:"price_per_token"` // Override default pricing
	PricePerCall   float64  `json:"price_per_call"`  // Override default pricing
	DailyQuota     int      `json:"daily_quota"`     // Max calls per day for callers
	TotalQuota     int      `json:"total_quota"`     // Max total calls for callers
	AllowedUsers   []string `json:"allowed_users"`   // User IDs allowed to access
	BlockedUsers   []string `json:"blocked_users"`   // User IDs blocked from access
	MinAITBalance  float64  `json:"min_ait_balance"` // Minimum AIT balance required

	// Revenue share
	OwnerShare     float64  `json:"owner_share" gorm:"default:0.9"`   // 90% to owner
	PlatformShare  float64  `json:"platform_share" gorm:"default:0.1"` // 10% to platform
}

// ModelUsageRecord represents usage record for a model call
type ModelUsageRecord struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ModelID       string    `json:"model_id" gorm:"not null;index"`
	CallerID      string    `json:"caller_id" gorm:"not null;index"`
	OwnerID       string    `json:"owner_id" gorm:"index"`

	// Request/Response info
	InputTokens   int       `json:"input_tokens"`
	OutputTokens  int       `json:"output_tokens"`
	TotalTokens   int       `json:"total_tokens"`

	// Cost (AIT)
	InputCost     float64   `json:"input_cost"`
	OutputCost    float64   `json:"output_cost"`
	TotalCost     float64   `json:"total_cost"`

	// Latency
	LatencyMs     int       `json:"latency_ms"`

	// Status
	Status        string    `json:"status" gorm:"default:'success'"` // success, failed, cached
	ErrorMessage  string    `json:"error_message,omitempty"`

	// Request metadata
	RequestID     string    `json:"request_id" gorm:"index"`
	SessionID     string    `json:"session_id" gorm:"index"`

	CreatedAt     time.Time `json:"created_at"`
}

// TableName returns table name for ModelUsageRecord
func (ModelUsageRecord) TableName() string {
	return "model_usage_records"
}

// UserAPIKey represents user's stored API key for model access
type UserAPIKey struct {
	ID           string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string     `json:"user_id" gorm:"not null;index"`
	Provider     ModelProvider `json:"provider" gorm:"not null"`
	Name         string     `json:"name"` // e.g., "My OpenAI Key"
	APIKeyHash   string     `json:"-" gorm:"not null"` // Hashed, never expose
	IsActive     bool       `json:"is_active" gorm:"default:true"`
	DefaultModel string     `json:"default_model"` // Default model for this key

	// Usage stats
	TotalCalls    int64     `json:"total_calls" gorm:"default:0"`
	TotalSpent    float64   `json:"total_spent" gorm:"default:0"` // In user's own currency

	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty"`
}

// TableName returns table name for UserAPIKey
func (UserAPIKey) TableName() string {
	return "user_api_keys"
}

// ModelCallRequest represents a request to call a model
type ModelCallRequest struct {
	Model       string                 `json:"model" binding:"required"` // e.g., "gpt-4o" or "claude-3-opus"
	Provider    ModelProvider          `json:"provider,omitempty"` // Optional, for routing
	Messages    []Message              `json:"messages" binding:"required"`
	System      string                 `json:"system,omitempty"`
	Temperature float64                `json:"temperature,omitempty"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	TopP        float64                `json:"top_p,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	Tools       []Tool                 `json:"tools,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"` // system, user, assistant, tool
	Content string `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string   `json:"tool_call_id,omitempty"`
}

// Tool represents a function tool
type Tool struct {
	Type     string          `json:"type"` // "function"
	Function ToolFunction    `json:"function"`
}

// ToolFunction represents function definition
type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  interface{} `json:"parameters"` // JSON Schema
}

// ToolCall represents a tool call from model
type ToolCall struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall represents function call data
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// ModelCallResponse represents response from model call
type ModelCallResponse struct {
	ID           string       `json:"id"`
	Model       string       `json:"model"`
	Provider    ModelProvider `json:"provider"`
	CreatedAt   int64        `json:"created_at"`

	Choices      []Choice     `json:"choices"`
	Usage        Usage        `json:"usage"`
	LatencyMs    int          `json:"latency_ms"`

	// Routing info
	RoutingSource string       `json:"routing_source"` // "user_owned", "user_api_key", "shared", "platform"
	ActualModel   string       `json:"actual_model"` // Actual model used
}

// Choice represents a completion choice
type Choice struct {
	Index        int       `json:"index"`
	Message      Message   `json:"message"`
	FinishReason string    `json:"finish_reason"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ModelInfo represents model information
type ModelInfo struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Provider      ModelProvider  `json:"provider"`
	DisplayName   string         `json:"display_name"`
	Description   string         `json:"description"`
	ContextWindow int            `json:"context_window"`
	Capabilities  JSONB          `json:"capabilities"`
	PricePerToken float64        `json:"price_per_token"`
	PricePerCall  float64        `json:"price_per_call"`
	Status        ModelStatus    `json:"status"`
	Ownership     ModelOwnership `json:"ownership"`
	OwnerID       string         `json:"owner_id,omitempty"`
	Visibility    Visibility     `json:"visibility"`
}

// MinerModelSubmission represents a miner-submitted model for approval
type MinerModelSubmission struct {
	ID             string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	MinerID        string    `json:"miner_id" gorm:"not null;index"`
	MinerName      string    `json:"miner_name"`
	ModelName      string    `json:"model_name" gorm:"not null"`
	Provider       string    `json:"provider" gorm:"not null"`
	DisplayName    string    `json:"display_name"`
	Description    string    `json:"description"`
	Category       string    `json:"category"`
	Capabilities   []string  `json:"capabilities" gorm:"type:text[]"`
	ContextWindow  int       `json:"context_window"`
	PricePerToken  float64   `json:"price_per_token"`
	APIEndpoint    string    `json:"api_endpoint"`
	Latency        int       `json:"latency"`
	Throughput     int       `json:"throughput"`
	MaxConcurrency int       `json:"max_concurrency"`
	Status         string    `json:"status" gorm:"default:'pending';index"` // pending, approved, rejected
	ModelID        string    `json:"model_id" gorm:"index"`
	SubmittedAt    time.Time `json:"submitted_at"`
	ApprovedBy     string    `json:"approved_by"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	RejectedBy     string    `json:"rejected_by"`
	RejectedAt     *time.Time `json:"rejected_at,omitempty"`
	RejectReason   string    `json:"reject_reason"`
}

// TableName returns table name for MinerModelSubmission
func (MinerModelSubmission) TableName() string {
	return "miner_model_submissions"
}
