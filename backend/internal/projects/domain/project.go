// Package domain provides project domain models
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a user project with GitLab integration
type Project struct {
	ID              uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name            string    `json:"name" gorm:"not null"`
	Description     *string   `json:"description"`
	Category        *string   `json:"category"`
	Status          string    `json:"status" gorm:"default:'pending'"`
	OwnerID         string    `json:"owner_id" gorm:"not null;index:idx_projects_owner"`
	GitlabProjectID *int64    `json:"gitlab_project_id"`
	GitlabRepoURL   *string   `json:"gitlab_repo_url"`
	DefaultBranch   string    `json:"default_branch" gorm:"default:'main'"`
	
	// 电商工作台相关字段
	ProjectType     *string   `json:"project_type"`     // 项目类型: ecommerce/ai/marketing/normal
	ShopRegion      *string   `json:"shop_region"`     // 店铺区域 (中国/美国/欧盟等)
	ServiceRegion   *string   `json:"service_region"` // 服务区域
	ShopLocation    *string   `json:"shop_location"`   // 店铺地理位置 (省份/城市)
	TargetMarket    *string   `json:"target_market"`  // 目标市场 (B2B/B2C/C2C)
	ShopPlatforms    *string   `json:"shop_platforms"` // 目标平台 (shopify/amazon/独立站等)
	
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Members         []Member  `json:"members,omitempty" gorm:"foreignKey:ProjectID;references:ID"`
}

// TableName returns the database table name for Project
func (Project) TableName() string {
	return "projects"
}

// ProjectStatus represents the status of a project
type ProjectStatus string

const (
	ProjectStatusPending  ProjectStatus = "pending"
	ProjectStatusActive   ProjectStatus = "active"
	ProjectStatusArchived ProjectStatus = "archived"
)

// NewProject creates a new project with default values
func NewProject(name, ownerID string) *Project {
	now := time.Now()
	return &Project{
		ID:            uuid.New(),
		Name:          name,
		OwnerID:       ownerID,
		Status:        string(ProjectStatusPending),
		DefaultBranch: "main",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// Update updates the project with new values
func (p *Project) Update(name string, description, category *string, status string) {
	if name != "" {
		p.Name = name
	}
	if description != nil {
		p.Description = description
	}
	if category != nil {
		p.Category = category
	}
	if status != "" {
		p.Status = status
	}
	p.UpdatedAt = time.Now()
}

// UpdateGitlabInfo updates the GitLab related information
func (p *Project) UpdateGitlabInfo(gitlabProjectID *int64, gitlabRepoURL *string, defaultBranch string) {
	if gitlabProjectID != nil {
		p.GitlabProjectID = gitlabProjectID
	}
	if gitlabRepoURL != nil {
		p.GitlabRepoURL = gitlabRepoURL
	}
	if defaultBranch != "" {
		p.DefaultBranch = defaultBranch
	}
	p.UpdatedAt = time.Now()
}

// AddMember adds a member to the project
func (p *Project) AddMember(keycloakID, role string) *Member {
	if role == "" {
		role = "member"
	}
	member := &Member{
		ID:         uuid.New(),
		ProjectID:  p.ID,
		KeycloakID: keycloakID,
		Role:       role,
		CreatedAt:  time.Now(),
	}
	p.Members = append(p.Members, *member)
	return member
}

// RemoveMember removes a member from the project
func (p *Project) RemoveMember(keycloakID string) bool {
	for i, m := range p.Members {
		if m.KeycloakID == keycloakID {
			p.Members = append(p.Members[:i], p.Members[i+1:]...)
			return true
		}
	}
	return false
}

// HasMember checks if a user is a member of the project
func (p *Project) HasMember(keycloakID string) bool {
	for _, m := range p.Members {
		if m.KeycloakID == keycloakID {
			return true
		}
	}
	return false
}

// IsOwner checks if the user is the owner of the project
func (p *Project) IsOwner(keycloakID string) bool {
	return p.OwnerID == keycloakID
}
