// Package api provides HTTP handlers and DTOs for projects
package api

import (
	"time"

	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
)

// CreateProjectRequest represents a request to create a project
type CreateProjectRequest struct {
	Name            string  `json:"name" binding:"required"`
	Description     *string `json:"description"`
	Category        *string `json:"category"`
	GitlabProjectID *int64  `json:"gitlab_project_id"`
	GitlabRepoURL   *string `json:"gitlab_repo_url"`
	DefaultBranch   string  `json:"default_branch"`
	
	// 电商工作台相关字段
	ProjectType    *string `json:"project_type"`   // 项目类型: ecommerce/ai/marketing/normal
	ShopRegion    *string `json:"shop_region"`   // 店铺区域
	ServiceRegion *string `json:"service_region"` // 服务区域
	ShopLocation  *string `json:"shop_location"` // 店铺位置
	TargetMarket  *string `json:"target_market"` // 目标市场
	ShopPlatforms *string `json:"shop_platforms"` // 目标平台
}

// UpdateProjectRequest represents a request to update a project
type UpdateProjectRequest struct {
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Category        *string `json:"category"`
	Status          string  `json:"status"`
	GitlabProjectID *int64  `json:"gitlab_project_id"`
	GitlabRepoURL   *string `json:"gitlab_repo_url"`
	DefaultBranch   string  `json:"default_branch"`
}

// AddMemberRequest represents a request to add a member to a project
type AddMemberRequest struct {
	KeycloakID string `json:"keycloak_id" binding:"required"`
	Role       string `json:"role"`
}

// ProjectResponse represents a project response
type ProjectResponse struct {
	ID              uuid.UUID        `json:"id"`
	Name            string           `json:"name"`
	Description     *string          `json:"description"`
	Category        *string          `json:"category"`
	Status          string           `json:"status"`
	OwnerID         string           `json:"owner_id"`
	GitlabProjectID *int64           `json:"gitlab_project_id"`
	GitlabRepoURL   *string          `json:"gitlab_repo_url"`
	DefaultBranch   string           `json:"default_branch"`
	
	// 电商工作台相关字段
	ProjectType    *string `json:"project_type,omitempty"`
	ShopRegion    *string `json:"shop_region,omitempty"`
	ServiceRegion *string `json:"service_region,omitempty"`
	ShopLocation  *string `json:"shop_location,omitempty"`
	TargetMarket  *string `json:"target_market,omitempty"`
	ShopPlatforms *string `json:"shop_platforms,omitempty"`
	
	CreatedAt       string           `json:"created_at"`
	UpdatedAt       string           `json:"updated_at"`
	Members         []MemberResponse `json:"members,omitempty"`
}

// MemberResponse represents a member response
type MemberResponse struct {
	ID         uuid.UUID `json:"id"`
	KeycloakID string    `json:"keycloak_id"`
	Role       string    `json:"role"`
	CreatedAt  string    `json:"created_at"`
}

// ListProjectsResponse represents a list of projects response
type ListProjectsResponse struct {
	Items []ProjectResponse `json:"items"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
	Total int64             `json:"total"`
}

// ToProjectResponse converts a domain project to a response
func ToProjectResponse(p *domain.Project) ProjectResponse {
	resp := ProjectResponse{
		ID:              p.ID,
		Name:            p.Name,
		Description:     p.Description,
		Category:        p.Category,
		Status:          p.Status,
		OwnerID:         p.OwnerID,
		GitlabProjectID: p.GitlabProjectID,
		GitlabRepoURL:   p.GitlabRepoURL,
		DefaultBranch:   p.DefaultBranch,
		
		// 电商工作台相关
		ProjectType:    p.ProjectType,
		ShopRegion:    p.ShopRegion,
		ServiceRegion: p.ServiceRegion,
		ShopLocation:  p.ShopLocation,
		TargetMarket:  p.TargetMarket,
		ShopPlatforms: p.ShopPlatforms,
		
		CreatedAt:       p.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       p.UpdatedAt.Format(time.RFC3339),
	}

	if len(p.Members) > 0 {
		resp.Members = make([]MemberResponse, len(p.Members))
		for i, m := range p.Members {
			resp.Members[i] = ToMemberResponse(&m)
		}
	}

	return resp
}

// ToMemberResponse converts a domain member to a response
func ToMemberResponse(m *domain.Member) MemberResponse {
	return MemberResponse{
		ID:         m.ID,
		KeycloakID: m.KeycloakID,
		Role:       m.Role,
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
	}
}

// ToProjectListResponse converts a list of domain projects to a response
func ToProjectListResponse(projects []domain.Project, page, limit int, total int64) ListProjectsResponse {
	items := make([]ProjectResponse, len(projects))
	for i, p := range projects {
		items[i] = ToProjectResponse(&p)
	}

	return ListProjectsResponse{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	}
}
