// Package domain provides project member domain models
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Member represents a project member
type Member struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ProjectID  uuid.UUID `json:"project_id" gorm:"not null;index:idx_project_members_project"`
	KeycloakID string    `json:"keycloak_id" gorm:"not null"`
	Role       string    `json:"role" gorm:"default:'member'"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the database table name for Member
func (Member) TableName() string {
	return "project_members"
}

// MemberRole represents the role of a project member
type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleAdmin  MemberRole = "admin"
	MemberRoleMember MemberRole = "member"
)

// NewMember creates a new project member
func NewMember(projectID uuid.UUID, keycloakID, role string) *Member {
	if role == "" {
		role = string(MemberRoleMember)
	}
	return &Member{
		ID:         uuid.New(),
		ProjectID:  projectID,
		KeycloakID: keycloakID,
		Role:       role,
		CreatedAt:  time.Now(),
	}
}

// UpdateRole updates the member's role
func (m *Member) UpdateRole(role string) {
	if role != "" {
		m.Role = role
	}
}
