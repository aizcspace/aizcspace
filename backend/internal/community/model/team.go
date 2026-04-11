// Package model provides community domain models
// Reference: Mattermost Server + GAAS Platform
package model

import (
	"time"

	"gorm.io/gorm"
)

// Team represents a team/workspace in the community
// Maps to GAAS Platform Project
type Team struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string `json:"name" gorm:"not null;uniqueIndex;size:64"`
	DisplayName string `json:"display_name" gorm:"not null;size:128"`
	Description string `json:"description" gorm:"type:text"`
	Type        string `json:"type" gorm:"default:'open';size:16"` // open/invite

	// GAAS Platform specific
	ProjectID      string `json:"project_id" gorm:"uniqueIndex;size:26"`
	OrganizationID string `json:"organization_id" gorm:"not null;size:26"`

	// Stats
	MemberCount  int `json:"member_count" gorm:"default:0"`
	ChannelCount int `json:"channel_count" gorm:"default:0"`

	// Relations
	Channels []Channel `json:"channels,omitempty" gorm:"foreignKey:TeamID"`
	Members  []TeamMember `json:"members,omitempty" gorm:"foreignKey:TeamID"`

	// Audit
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (Team) TableName() string {
	return "community_teams"
}

// TeamMember represents a user's membership in a team
type TeamMember struct {
	ID     uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	TeamID string `json:"team_id" gorm:"not null;index:idx_team_user,unique;size:26"`
	UserID string `json:"user_id" gorm:"not null;index:idx_team_user,unique;size:26"`

	// Role in the team
	Role string `json:"role" gorm:"default:'member';size:16"` // admin/moderator/member

	// Notification preferences
	NotifyProps NotifyProps `json:"notify_props" gorm:"type:jsonb"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (TeamMember) TableName() string {
	return "community_team_members"
}

// NotifyProps represents notification preferences
type NotifyProps struct {
	Channel   string `json:"channel,omitempty"`   // default/all/mention/none
	Comments  string `json:"comments,omitempty"`  // never/root/any
	Desktop   string `json:"desktop,omitempty"`   // default/all/mention/none
	Email     string `json:"email,omitempty"`     // true/false
	Push      string `json:"push,omitempty"`      // default/all/mention/none
	MentionKeys string `json:"mention_keys,omitempty"`
}

// TeamWithChannels includes channels in the response
type TeamWithChannels struct {
	Team
	Channels []Channel `json:"channels"`
}

// CreateTeamRequest represents a request to create a team
type CreateTeamRequest struct {
	Name           string `json:"name" binding:"required,min=2,max=64"`
	DisplayName    string `json:"display_name" binding:"required,min=2,max=128"`
	Description    string `json:"description" binding:"max=1024"`
	Type           string `json:"type" binding:"oneof=open invite"`
	ProjectID      string `json:"project_id,omitempty"`
	OrganizationID string `json:"organization_id" binding:"required"`
}

// UpdateTeamRequest represents a request to update a team
type UpdateTeamRequest struct {
	DisplayName string `json:"display_name,omitempty" binding:"omitempty,min=2,max=128"`
	Description string `json:"description,omitempty" binding:"omitempty,max=1024"`
	Type        string `json:"type,omitempty" binding:"omitempty,oneof=open invite"`
}

// TeamStats represents team statistics
type TeamStats struct {
	TeamID        string `json:"team_id"`
	MemberCount   int    `json:"member_count"`
	ChannelCount  int    `json:"channel_count"`
	TotalPosts    int64  `json:"total_posts"`
	ActiveUsers   int    `json:"active_users_today"`
	LastActivityAt int64 `json:"last_activity_at"`
}
