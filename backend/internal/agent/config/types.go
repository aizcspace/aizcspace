// Package config provides agent configuration management
package config

import (
	"time"

	"github.com/google/uuid"
)

// AgentConfig represents an agent configuration
type AgentConfig struct {
	ID          string       `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string       `json:"user_id" gorm:"index;not null"`
	Name        string       `json:"name" gorm:"not null"`
	Description string       `json:"description"`
	Status      AgentStatus  `json:"status" gorm:"default:active"`

	// Model configuration
	Model ModelConfig `json:"model" gorm:"serializer:json"`

	// Memory binding
	Memory MemoryBinding `json:"memory" gorm:"serializer:json"`

	// Workflow binding
	Workflow WorkflowBinding `json:"workflow" gorm:"serializer:json"`

	// Skill bindings
	Skills []SkillBinding `json:"skills" gorm:"serializer:json"`

	// MCP server bindings
	MCPServers []string `json:"mcp_servers" gorm:"serializer:json"`

	// System prompt template
	SystemPrompt string `json:"system_prompt" gorm:"type:text"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata" gorm:"serializer:json"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AgentStatus represents agent status
type AgentStatus string

const (
	AgentStatusActive   AgentStatus = "active"
	AgentStatusInactive AgentStatus = "inactive"
	AgentStatusError    AgentStatus = "error"
)

// ModelConfig represents model configuration
type ModelConfig struct {
	Provider    string                 `json:"provider"`     // openai, anthropic, google, deepseek
	Name        string                 `json:"name"`         // gpt-4, claude-3, etc.
	Temperature float64                `json:"temperature"`
	MaxTokens   int                    `json:"max_tokens"`
	TopP        float64                `json:"top_p"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// MemoryBinding represents memory binding configuration
type MemoryBinding struct {
	Source     string       `json:"source"`      // workbench type: financial, video, dev, etc.
	SourceID   string       `json:"source_id"`   // workbench instance ID
	SyncMode   SyncMode     `json:"sync_mode"`   // bidirectional, oneway, none
	Types      []string     `json:"types"`       // session, context, preference, skill, history
	AutoExtract bool        `json:"auto_extract"`
	ExtractPrompt string   `json:"extract_prompt"`
}

// SyncMode represents memory sync mode
type SyncMode string

const (
	SyncModeBidirectional SyncMode = "bidirectional"
	SyncModeOneway        SyncMode = "oneway"
	SyncModeNone          SyncMode = "none"
)

// WorkflowBinding represents workflow binding configuration
type WorkflowBinding struct {
	Default      string            `json:"default"`       // default workflow ID
	AutoTrigger  AutoTriggerConfig `json:"auto_trigger"`  // auto trigger configuration
	Variables    map[string]string `json:"variables"`     // variable mappings
}

// AutoTriggerConfig represents auto trigger configuration
type AutoTriggerConfig struct {
	Enabled bool     `json:"enabled"`
	Events  []string `json:"events"`   // event types to trigger
	Schedule string  `json:"schedule"` // cron expression
}

// SkillBinding represents skill binding
type SkillBinding struct {
	SkillID   string                 `json:"skill_id"`
	Name      string                 `json:"name"`
	Enabled   bool                   `json:"enabled"`
	Config    map[string]interface{} `json:"config"`
	Priority  int                    `json:"priority"`
}

// AgentWorkflowBinding represents agent-workflow binding
type AgentWorkflowBinding struct {
	ID         string            `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID    string            `json:"agent_id" gorm:"index;not null"`
	WorkflowID string            `json:"workflow_id" gorm:"not null"`
	IsDefault  bool              `json:"is_default"`
	TriggerConfig TriggerConfig  `json:"trigger_config" gorm:"serializer:json"`
	CreatedAt  time.Time         `json:"created_at"`
}

// TriggerConfig represents trigger configuration
type TriggerConfig struct {
	Enabled  bool     `json:"enabled"`
	Type     string   `json:"type"`     // manual, event, schedule, webhook
	Events   []string `json:"events"`   // event types
	Schedule string   `json:"schedule"` // cron expression
	Webhook  string   `json:"webhook"`  // webhook URL
}

// NewAgentConfig creates a new agent configuration
func NewAgentConfig(userID, name string) *AgentConfig {
	return &AgentConfig{
		ID:     uuid.New().String(),
		UserID: userID,
		Name:   name,
		Status: AgentStatusActive,
		Model: ModelConfig{
			Provider:    "openai",
			Name:        "gpt-4",
			Temperature: 0.7,
			MaxTokens:   4096,
		},
		Memory: MemoryBinding{
			SyncMode:   SyncModeBidirectional,
			Types:      []string{"context", "preference", "skill"},
			AutoExtract: true,
		},
		Workflow: WorkflowBinding{
			AutoTrigger: AutoTriggerConfig{
				Enabled: false,
			},
			Variables: make(map[string]string),
		},
		Skills:     make([]SkillBinding, 0),
		MCPServers: make([]string, 0),
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

// TableName returns the database table name
func (AgentConfig) TableName() string {
	return "agent_configs"
}

// TableName returns the database table name
func (AgentWorkflowBinding) TableName() string {
	return "agent_workflow_bindings"
}
