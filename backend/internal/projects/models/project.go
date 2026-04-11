// Package models provides project data models
package models

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProjectStatus represents the status of a project
type ProjectStatus string

const (
	// ProjectStatusActive - project is active
	ProjectStatusActive ProjectStatus = "active"
	// ProjectStatusInactive - project is inactive
	ProjectStatusInactive ProjectStatus = "inactive"
	// ProjectStatusArchived - project is archived
	ProjectStatusArchived ProjectStatus = "archived"
	// ProjectStatusSuspended - project is suspended
	ProjectStatusSuspended ProjectStatus = "suspended"
)

// ProjectType represents the type of a project
type ProjectType string

const (
	// ProjectTypePersonal - personal project
	ProjectTypePersonal ProjectType = "personal"
	// ProjectTypeTeam - team project
	ProjectTypeTeam ProjectType = "team"
	// ProjectTypeEnterprise - enterprise project
	ProjectTypeEnterprise ProjectType = "enterprise"
)

// Project represents a project entity
type Project struct {
	ID          string          `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string          `json:"name" gorm:"not null;index"`
	Description string          `json:"description" gorm:"type:text"`
	Status      ProjectStatus   `json:"status" gorm:"default:active;index"`
	Type        ProjectType     `json:"type" gorm:"default:personal;index"`
	OwnerID     string          `json:"owner_id" gorm:"index;not null"`
	OwnerName   string          `json:"owner_name"`
	OwnerAvatar string          `json:"owner_avatar"`

	// Settings - project configuration
	Settings ProjectSettings `json:"settings" gorm:"serializer:json"`

	// Financial
	Balance        int64  `json:"balance" gorm:"default:0"`         // Balance in AIZC (smallest unit)
	StakingAmount  int64  `json:"staking_amount" gorm:"default:0"`  // Staked amount
	StakingStatus  string `json:"staking_status" gorm:"default:none"` // none/pending/active/unstaking

	// Statistics
	WorkflowCount  int   `json:"workflow_count" gorm:"default:0"`
	KnowledgeCount int   `json:"knowledge_count" gorm:"default:0"`
	MemberCount    int   `json:"member_count" gorm:"default:1"`
	TaskCount      int   `json:"task_count" gorm:"default:0"`

	// Metadata
	Tags        []string               `json:"tags" gorm:"serializer:json"`
	Metadata    map[string]interface{} `json:"metadata" gorm:"serializer:json"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" gorm:"index"`

	// Relations
	Members []ProjectMember `json:"members,omitempty" gorm:"foreignKey:ProjectID"`
}

// ProjectSettings represents project configuration
type ProjectSettings struct {
	Visibility      string            `json:"visibility"`       // public/private
	AllowJoin       bool              `json:"allow_join"`       // Allow others to join
	RequireApproval bool              `json:"require_approval"` // Require approval for join requests
	MaxMembers      int               `json:"max_members"`      // Maximum members (0 = unlimited)
	DefaultWorkflow string            `json:"default_workflow"` // Default workflow template
	Integrations    map[string]string `json:"integrations"`     // Integration settings
	Notifications   NotificationSettings `json:"notifications"`
}

// NotificationSettings represents notification preferences
type NotificationSettings struct {
	EmailEnabled    bool `json:"email_enabled"`
	WebhookEnabled  bool `json:"webhook_enabled"`
	OnTaskComplete  bool `json:"on_task_complete"`
	OnTaskFail      bool `json:"on_task_fail"`
	OnMemberJoin    bool `json:"on_member_join"`
}

// DefaultProjectSettings returns default project settings
func DefaultProjectSettings() ProjectSettings {
	return ProjectSettings{
		Visibility:      "private",
		AllowJoin:       false,
		RequireApproval: true,
		MaxMembers:      10,
		Integrations:    make(map[string]string),
		Notifications: NotificationSettings{
			EmailEnabled:   true,
			WebhookEnabled: false,
			OnTaskComplete: true,
			OnTaskFail:     true,
			OnMemberJoin:   true,
		},
	}
}

// NewProject creates a new project with generated ID
func NewProject(name, description, ownerID string) *Project {
	now := time.Now()
	return &Project{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Status:      ProjectStatusActive,
		Type:        ProjectTypePersonal,
		OwnerID:     ownerID,
		Settings:    DefaultProjectSettings(),
		Balance:     0,
		Tags:        make([]string, 0),
		Metadata:    make(map[string]interface{}),
		MemberCount: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// TableName returns the table name for the project
func (Project) TableName() string {
	return "projects"
}

// BeforeCreate hook to ensure ID is set
func (p *Project) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	if p.Status == "" {
		p.Status = ProjectStatusActive
	}
	if p.Type == "" {
		p.Type = ProjectTypePersonal
	}
	if p.Settings.Visibility == "" {
		p.Settings = DefaultProjectSettings()
	}
	return nil
}

// IsActive checks if the project is active
func (p *Project) IsActive() bool {
	return p.Status == ProjectStatusActive
}

// CanModify checks if a user can modify the project
func (p *Project) CanModify(userID string) bool {
	return p.OwnerID == userID
}

// UpdateBalance updates the project balance
func (p *Project) UpdateBalance(amount int64) error {
	newBalance := p.Balance + amount
	if newBalance < 0 {
		return errors.New("insufficient balance")
	}
	p.Balance = newBalance
	p.UpdatedAt = time.Now()
	return nil
}

// AddTag adds a tag to the project
func (p *Project) AddTag(tag string) {
	for _, t := range p.Tags {
		if t == tag {
			return
		}
	}
	p.Tags = append(p.Tags, tag)
	p.UpdatedAt = time.Now()
}

// RemoveTag removes a tag from the project
func (p *Project) RemoveTag(tag string) {
	for i, t := range p.Tags {
		if t == tag {
			p.Tags = append(p.Tags[:i], p.Tags[i+1:]...)
			p.UpdatedAt = time.Now()
			return
		}
	}
}

// ToJSON returns JSON representation
func (p *Project) ToJSON() ([]byte, error) {
	return json.Marshal(p)
}

// ProjectFilter represents filter criteria for listing projects
type ProjectFilter struct {
	OwnerID   string
	MemberID  string
	Status    ProjectStatus
	Type      ProjectType
	Search    string
	Tags      []string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

// DefaultProjectFilter returns default filter
func DefaultProjectFilter() *ProjectFilter {
	return &ProjectFilter{
		Page:      1,
		PageSize:  20,
		SortBy:    "created_at",
		SortOrder: "desc",
	}
}

// Validate validates the filter
func (f *ProjectFilter) Validate() error {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	return nil
}

// Offset returns the offset for pagination
func (f *ProjectFilter) Offset() int {
	return (f.Page - 1) * f.PageSize
}

// Limit returns the limit for pagination
func (f *ProjectFilter) Limit() int {
	return f.PageSize
}
