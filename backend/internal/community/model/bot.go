// Package model provides community domain models
package model

import (
	"time"
)

// Bot types
const (
	BotTypeInternal     = "internal"
	BotTypeWebhook      = "webhook"
	BotTypeSlashCommand = "slash_command"
	BotTypeAIAgent      = "ai_agent"
)

// Bot represents a bot account
type Bot struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OwnerID     string `json:"owner_id" gorm:"not null;index;size:26"`

	// Basic info
	Username    string `json:"username" gorm:"not null;uniqueIndex;size:64"`
	DisplayName string `json:"display_name" gorm:"size:128"`
	Description string `json:"description" gorm:"type:text"`
	IconURL     string `json:"icon_url,omitempty" gorm:"size:512"`

	// Team
	TeamID           string `json:"team_id,omitempty" gorm:"index;size:26"`
	DefaultChannelID string `json:"default_channel_id,omitempty" gorm:"size:26"`

	// Type
	Type string `json:"type" gorm:"default:'webhook';size:32"` // internal/webhook/slash_command/ai_agent

	// AI Agent specific
	AIAgentID string   `json:"ai_agent_id,omitempty" gorm:"size:26"`
	Skills    []string `json:"skills,omitempty" gorm:"type:jsonb"`

	// Token
	AccessToken string `json:"access_token,omitempty" gorm:"size:256"`

	// Webhook
	WebhookURL string `json:"webhook_url,omitempty" gorm:"size:512"`

	// Permissions
	Permissions []string `json:"permissions,omitempty" gorm:"type:jsonb"`

	// Stats
	PostCount  int64 `json:"post_count" gorm:"default:0"`
	LastPostAt int64 `json:"last_post_at"`

	// Status
	IsActive bool `json:"is_active" gorm:"default:true"`

	// Audit
	CreateAt time.Time `json:"create_at"`
	UpdateAt time.Time `json:"update_at"`
}

// TableName returns the table name
func (Bot) TableName() string {
	return "community_bots"
}

// BotStats represents bot statistics
type BotStats struct {
	BotID        string `json:"bot_id"`
	PostCount    int64  `json:"post_count"`
	LastPostAt   int64  `json:"last_post_at"`
	MentionCount int64  `json:"mention_count"`
}

// BotPostStats represents bot posting statistics (deprecated, use BotStats)
type BotPostStats struct {
	BotID      string `json:"bot_id"`
	PostCount  int64  `json:"post_count"`
	TodayCount int    `json:"today_count"`
	LastPostAt int64  `json:"last_post_at"`
}

// CreateBotRequest represents a request to create a bot
type CreateBotRequest struct {
	TeamID           string   `json:"team_id,omitempty"` // Optional: if specified, bot is added to this team
	Username         string   `json:"username" binding:"required,min=2,max=64"`
	DisplayName      string   `json:"display_name" binding:"max=128"`
	Description      string   `json:"description" binding:"max=1024"`
	Type             string   `json:"type" binding:"oneof=internal webhook slash_command ai_agent"`
	AIAgentID        string   `json:"ai_agent_id,omitempty"` // For ai_agent type
	Skills           []string `json:"skills,omitempty"`      // For ai_agent type
	Permissions      []string `json:"permissions,omitempty"`
	IconURL          string   `json:"icon_url,omitempty"`
	DefaultChannelID string   `json:"default_channel_id,omitempty"`
	WebhookURL       string   `json:"webhook_url,omitempty"` // For webhook bots
}

// UpdateBotRequest represents a request to update a bot
type UpdateBotRequest struct {
	DisplayName      string   `json:"display_name,omitempty" binding:"omitempty,max=128"`
	Description      string   `json:"description,omitempty" binding:"omitempty,max=1024"`
	Skills           []string `json:"skills,omitempty"`
	Permissions      []string `json:"permissions,omitempty"`
	IconURL          string   `json:"icon_url,omitempty"`
	DefaultChannelID string   `json:"default_channel_id,omitempty"`
	WebhookURL       string   `json:"webhook_url,omitempty"`
	IsActive         *bool    `json:"is_active,omitempty"`
}

// SlashCommand represents a slash command
type SlashCommand struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`

	// Scope
	TeamID    string `json:"team_id" gorm:"not null;index:idx_team_trigger,unique;size:26"`
	ChannelID string `json:"channel_id,omitempty" gorm:"size:26"` // Optional: specific channel only

	// Command config
	Trigger     string `json:"trigger" gorm:"not null;index:idx_team_trigger,unique;size:64"` // /command
	Description string `json:"description" gorm:"size:512"`
	Hint        string `json:"hint,omitempty" gorm:"size:256"` // Usage hint

	// Callback
	CallbackURL string `json:"callback_url" gorm:"not null"`

	// Permissions
	CreatorID   string   `json:"creator_id" gorm:"not null;size:26"`
	Permissions []string `json:"permissions,omitempty" gorm:"type:jsonb"`

	// Settings
	AutoComplete   bool `json:"auto_complete" gorm:"default:true"`
	AutoCompleteHint string `json:"auto_complete_hint,omitempty"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (SlashCommand) TableName() string {
	return "community_commands"
}

// SlashCommandRequest represents an incoming slash command request
type SlashCommandRequest struct {
	ChannelID   string `json:"channel_id"`
	TeamID      string `json:"team_id"`
	UserID      string `json:"user_id"`
	Command     string `json:"command"`      // /command
	Text        string `json:"text"`         // Arguments
	ResponseURL string `json:"response_url"` // URL to send delayed response
	TriggerID   string `json:"trigger_id"`   // Unique trigger ID
}

// SlashCommandResponse represents a response to slash command
type SlashCommandResponse struct {
	ResponseType string            `json:"response_type"` // ephemeral/in_channel/delayed
	Text         string            `json:"text"`
	Attachments  []interface{}     `json:"attachments,omitempty"`
	Props        map[string]interface{} `json:"props,omitempty"`
}

// IncomingWebhook represents an incoming webhook
type IncomingWebhook struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`

	// Scope
	TeamID    string `json:"team_id" gorm:"not null;index;size:26"`
	ChannelID string `json:"channel_id" gorm:"not null;size:26"`

	// Token
	Token string `json:"token" gorm:"not null;uniqueIndex;size:256"`

	// Config
	DisplayName string `json:"display_name" gorm:"size:128"`
	Description string `json:"description" gorm:"type:text"`

	// Permissions
	CreatorID string `json:"creator_id" gorm:"not null;size:26"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (IncomingWebhook) TableName() string {
	return "community_webhooks"
}

// IncomingWebhookPayload represents the payload for incoming webhook
type IncomingWebhookPayload struct {
	Text        string                 `json:"text" binding:"required"`
	Username    string                 `json:"username,omitempty"`
	IconURL     string                 `json:"icon_url,omitempty"`
	Props       map[string]interface{} `json:"props,omitempty"`
	Attachments []interface{}          `json:"attachments,omitempty"`
}

// OutgoingWebhook represents an outgoing webhook
type OutgoingWebhook struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`

	// Scope
	TeamID    string `json:"team_id" gorm:"not null;index;size:26"`
	ChannelID string `json:"channel_id" gorm:"not null;size:26"`

	// Trigger conditions
	TriggerWords []string `json:"trigger_words" gorm:"type:jsonb"`

	// Callback
	CallbackURL string `json:"callback_url" gorm:"not null"`

	// Config
	DisplayName string `json:"display_name" gorm:"size:128"`

	// Permissions
	CreatorID string `json:"creator_id" gorm:"not null;size:26"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (OutgoingWebhook) TableName() string {
	return "community_outgoing_webhooks"
}

// OutgoingWebhookPayload represents the payload sent to outgoing webhook
type OutgoingWebhookPayload struct {
	Token       string            `json:"token"`
	TeamID      string            `json:"team_id"`
	TeamDomain  string            `json:"team_domain"`
	ChannelID   string            `json:"channel_id"`
	ChannelName string            `json:"channel_name"`
	Timestamp   int64             `json:"timestamp"`
	UserID      string            `json:"user_id"`
	UserName    string            `json:"user_name"`
	PostID      string            `json:"post_id"`
	Text        string            `json:"text"`
	TriggerWord string            `json:"trigger_word"`
	FileURLs    []string          `json:"file_urls,omitempty"`
}

// BotMentionEvent represents a bot mention event
type BotMentionEvent struct {
	BotID     string `json:"bot_id"`
	PostID    string `json:"post_id"`
	ChannelID string `json:"channel_id"`
	UserID    string `json:"user_id"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// BotAPIRequest represents a bot API request
type BotAPIRequest struct {
	BotID       string `json:"bot_id"`       // From token
	ChannelID   string `json:"channel_id"`
	Message     string `json:"message"`
	RootID      string `json:"root_id,omitempty"`
	Props       map[string]interface{} `json:"props,omitempty"`
	Attachments []interface{}          `json:"attachments,omitempty"`
}

// BotAPIResponse represents a bot API response
type BotAPIResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}
