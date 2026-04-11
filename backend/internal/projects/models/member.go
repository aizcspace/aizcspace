package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProjectRole represents the role of a project member
type ProjectRole string

const (
	// ProjectRoleOwner - project owner
	ProjectRoleOwner ProjectRole = "owner"
	// ProjectRoleAdmin - project admin
	ProjectRoleAdmin ProjectRole = "admin"
	// ProjectRoleMember - regular member
	ProjectRoleMember ProjectRole = "member"
	// ProjectRoleViewer - viewer (read-only)
	ProjectRoleViewer ProjectRole = "viewer"
)

// ProjectMember represents a project member
type ProjectMember struct {
	ID        string      `json:"id" gorm:"primaryKey;type:uuid"`
	ProjectID string      `json:"project_id" gorm:"index;not null"`
	UserID    string      `json:"user_id" gorm:"index;not null"`
	Role      ProjectRole `json:"role" gorm:"default:member;index"`

	// User info (denormalized for quick access)
	UserName   string `json:"user_name"`
	UserAvatar string `json:"user_avatar"`
	UserEmail  string `json:"user_email"`

	// Join info
	JoinedAt   time.Time  `json:"joined_at"`
	JoinedBy   string     `json:"joined_by"` // Who invited this member

	// Status
	Status     string     `json:"status" gorm:"default:active"` // active/inactive/blocked

	// Permissions override
	Permissions map[string]bool `json:"permissions" gorm:"serializer:json"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName returns the table name for the project member
func (ProjectMember) TableName() string {
	return "project_members"
}

// BeforeCreate hook to ensure ID is set
func (pm *ProjectMember) BeforeCreate(tx *gorm.DB) error {
	if pm.ID == "" {
		pm.ID = uuid.New().String()
	}
	if pm.Role == "" {
		pm.Role = ProjectRoleMember
	}
	if pm.Status == "" {
		pm.Status = "active"
	}
	if pm.JoinedAt.IsZero() {
		pm.JoinedAt = time.Now()
	}
	return nil
}

// CanModify checks if the member can modify project settings
func (pm *ProjectMember) CanModify() bool {
	return pm.Role == ProjectRoleOwner || pm.Role == ProjectRoleAdmin
}

// CanDelete checks if the member can delete the project
func (pm *ProjectMember) CanDelete() bool {
	return pm.Role == ProjectRoleOwner
}

// CanManageMembers checks if the member can manage other members
func (pm *ProjectMember) CanManageMembers() bool {
	return pm.Role == ProjectRoleOwner || pm.Role == ProjectRoleAdmin
}

// HasPermission checks if the member has a specific permission
func (pm *ProjectMember) HasPermission(permission string) bool {
	// Check override first
	if pm.Permissions != nil {
		if allowed, exists := pm.Permissions[permission]; exists {
			return allowed
		}
	}

	// Check role-based permissions
	switch pm.Role {
	case ProjectRoleOwner:
		return true
	case ProjectRoleAdmin:
		return permission != "delete_project" && permission != "transfer_ownership"
	case ProjectRoleMember:
		return permission == "view" || permission == "create" || permission == "edit"
	case ProjectRoleViewer:
		return permission == "view"
	default:
		return false
	}
}

// ValidateRole validates if a role transition is allowed
func (pm *ProjectMember) ValidateRole(newRole ProjectRole, changedBy *ProjectMember) error {
	// Only owner can assign owner role
	if newRole == ProjectRoleOwner && changedBy.Role != ProjectRoleOwner {
		return errors.New("only owner can assign owner role")
	}

	// Admin can assign admin or lower
	if newRole == ProjectRoleAdmin && changedBy.Role != ProjectRoleOwner && changedBy.Role != ProjectRoleAdmin {
		return errors.New("insufficient permissions to assign admin role")
	}

	// Cannot change owner's role except by owner
	if pm.Role == ProjectRoleOwner && changedBy.Role != ProjectRoleOwner {
		return errors.New("only owner can change owner's role")
	}

	return nil
}

// ProjectMemberFilter represents filter for listing project members
type ProjectMemberFilter struct {
	ProjectID string
	UserID    string
	Role      ProjectRole
	Status    string
	Page      int
	PageSize  int
}

// DefaultProjectMemberFilter returns default filter
func DefaultProjectMemberFilter() *ProjectMemberFilter {
	return &ProjectMemberFilter{
		Page:     1,
		PageSize: 20,
	}
}

// Validate validates the filter
func (f *ProjectMemberFilter) Validate() error {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	return nil
}

// Offset returns the offset for pagination
func (f *ProjectMemberFilter) Offset() int {
	return (f.Page - 1) * f.PageSize
}

// Limit returns the limit for pagination
func (f *ProjectMemberFilter) Limit() int {
	return f.PageSize
}
