// Package model provides community domain models
package model

import (
	"time"

	"gorm.io/gorm"
)

// Channel represents a channel in a team
type Channel struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	TeamID      string `json:"team_id" gorm:"not null;index;size:26"`
	Name        string `json:"name" gorm:"not null;size:64"`
	DisplayName string `json:"display_name" gorm:"not null;size:128"`
	Description string `json:"description" gorm:"type:text"`
	Type        string `json:"type" gorm:"default:'public';size:16"` // public/private/direct/group
	Purpose     string `json:"purpose" gorm:"default:'general';size:32"`

	// Category for sidebar organization
	CategoryID string `json:"category_id,omitempty" gorm:"size:26"`

	// Stats
	MemberCount   int   `json:"member_count" gorm:"default:0"`
	TotalMsgCount int64 `json:"total_msg_count" gorm:"default:0"`
	LastPostAt    int64 `json:"last_post_at"`

	// Relations
	Team    *Team          `json:"team,omitempty" gorm:"foreignKey:TeamID"`
	Members []ChannelMember `json:"members,omitempty" gorm:"foreignKey:ChannelID"`

	// Audit
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (Channel) TableName() string {
	return "community_channels"
}

// ChannelMember represents a user's membership in a channel
type ChannelMember struct {
	ID        uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	ChannelID string `json:"channel_id" gorm:"not null;index:idx_channel_user,unique;size:26"`
	UserID    string `json:"user_id" gorm:"not null;index:idx_channel_user,unique;size:26"`

	// Role
	Role string `json:"role" gorm:"default:'member';size:16"` // admin/moderator/member

	// Notification settings
	NotifyProps NotifyProps `json:"notify_props" gorm:"type:jsonb"`

	// Last viewed
	LastViewedAt int64 `json:"last_viewed_at"`
	MsgCount     int   `json:"msg_count" gorm:"default:0"` // Messages when last viewed

	// Unread tracking
	MentionCount int `json:"mention_count" gorm:"default:0"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (ChannelMember) TableName() string {
	return "community_channel_members"
}

// ChannelCategory represents a category for organizing channels
type ChannelCategory struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	TeamID      string `json:"team_id" gorm:"not null;index;size:26"`
	UserID      string `json:"user_id" gorm:"not null;index;size:26"` // User-specific categories
	Name        string `json:"name" gorm:"not null;size:64"`
	DisplayName string `json:"display_name" gorm:"not null;size:128"`
	Type        string `json:"type" gorm:"default:'custom';size:16"` // favorites/channels/direct_messages/custom

	// Ordering
	SortOrder int `json:"sort_order" gorm:"default:0"`

	// Channel IDs in this category (ordered)
	ChannelIDs []string `json:"channel_ids" gorm:"type:jsonb"`

	// UI State
	Collapsed bool `json:"collapsed" gorm:"default:false"`
	Muted     bool `json:"muted" gorm:"default:false"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (ChannelCategory) TableName() string {
	return "community_channel_categories"
}

// CreateChannelRequest represents a request to create a channel
type CreateChannelRequest struct {
	TeamID      string `json:"team_id" binding:"required"`
	Name        string `json:"name" binding:"required,min=2,max=64"`
	DisplayName string `json:"display_name" binding:"required,min=2,max=128"`
	Description string `json:"description" binding:"max=1024"`
	Type        string `json:"type" binding:"oneof=public private direct group"`
	Purpose     string `json:"purpose,omitempty"`
	CategoryID  string `json:"category_id,omitempty"`
}

// UpdateChannelRequest represents a request to update a channel
type UpdateChannelRequest struct {
	DisplayName string `json:"display_name,omitempty" binding:"omitempty,min=2,max=128"`
	Description string `json:"description,omitempty" binding:"omitempty,max=1024"`
	Purpose     string `json:"purpose,omitempty"`
}

// ChannelWithTeam includes team info
type ChannelWithTeam struct {
	Channel
	TeamName        string `json:"team_name"`
	TeamDisplayName string `json:"team_display_name"`
}

// ChannelStats represents channel statistics
type ChannelStats struct {
	ChannelID     string `json:"channel_id"`
	MemberCount   int    `json:"member_count"`
	TotalMessages int64  `json:"total_messages"`
	TodayMessages int    `json:"today_messages"`
	LastPostAt    int64  `json:"last_post_at"`
}
