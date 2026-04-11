// Package service provides project business logic
package service

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/projects/domain"
	"gaas-platform/backend/internal/projects/repository"
	"github.com/google/uuid"
)

// Service provides project business logic
type Service struct {
	repo repository.Repository
}

// NewService creates a new project service instance
func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// CreateProjectRequest represents a request to create a project
type CreateProjectRequest struct {
	Name            string
	Description     *string
	Category        *string
	OwnerID         string
	GitlabProjectID *int64
	GitlabRepoURL   *string
	DefaultBranch   string
	
	// 电商工作台相关字段
	ProjectType    *string
	ShopRegion    *string
	ServiceRegion *string
	ShopLocation  *string
	TargetMarket  *string
	ShopPlatforms *string
}

// CreateProject creates a new project
func (s *Service) CreateProject(ctx context.Context, req *CreateProjectRequest) (*domain.Project, error) {
	project := domain.NewProject(req.Name, req.OwnerID)

	if req.Description != nil {
		project.Description = req.Description
	}
	if req.Category != nil {
		project.Category = req.Category
	}
	if req.GitlabProjectID != nil {
		project.GitlabProjectID = req.GitlabProjectID
	}
	if req.GitlabRepoURL != nil {
		project.GitlabRepoURL = req.GitlabRepoURL
	}
	if req.DefaultBranch != "" {
		project.DefaultBranch = req.DefaultBranch
	}
	
	// 电商工作台字段
	if req.ProjectType != nil {
		project.ProjectType = req.ProjectType
	}
	if req.ShopRegion != nil {
		project.ShopRegion = req.ShopRegion
	}
	if req.ServiceRegion != nil {
		project.ServiceRegion = req.ServiceRegion
	}
	if req.ShopLocation != nil {
		project.ShopLocation = req.ShopLocation
	}
	if req.TargetMarket != nil {
		project.TargetMarket = req.TargetMarket
	}
	if req.ShopPlatforms != nil {
		project.ShopPlatforms = req.ShopPlatforms
	}

	if err := s.repo.Create(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// GetProject retrieves a project by its ID
func (s *Service) GetProject(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	return s.repo.GetByID(ctx, id)
}

// ListProjectsRequest represents a request to list projects
type ListProjectsRequest struct {
	OwnerID string
	Page    int
	Limit   int
}

// ListProjectsResponse represents the response of listing projects
type ListProjectsResponse struct {
	Projects []domain.Project
	Total    int64
	Page     int
	Limit    int
}

// ListProjects retrieves projects by owner ID with pagination
func (s *Service) ListProjects(ctx context.Context, req *ListProjectsRequest) (*ListProjectsResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	projects, total, err := s.repo.ListByOwner(ctx, req.OwnerID, page, limit)
	if err != nil {
		return nil, err
	}

	return &ListProjectsResponse{
		Projects: projects,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}, nil
}

// UpdateProjectRequest represents a request to update a project
type UpdateProjectRequest struct {
	Name            string
	Description     *string
	Category        *string
	Status          string
	GitlabProjectID *int64
	GitlabRepoURL   *string
	DefaultBranch   string
}

// UpdateProject updates a project
func (s *Service) UpdateProject(ctx context.Context, id uuid.UUID, req *UpdateProjectRequest) (*domain.Project, error) {
	project, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, errors.New("project not found")
	}

	project.Update(req.Name, req.Description, req.Category, req.Status)
	project.UpdateGitlabInfo(req.GitlabProjectID, req.GitlabRepoURL, req.DefaultBranch)

	if err := s.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// DeleteProject deletes a project
func (s *Service) DeleteProject(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// CountByOwner counts projects by owner ID
func (s *Service) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	return s.repo.CountByOwner(ctx, ownerID)
}

// AddMemberRequest represents a request to add a member to a project
type AddMemberRequest struct {
	ProjectID  uuid.UUID
	KeycloakID string
	Role       string
}

// AddMember adds a member to a project
func (s *Service) AddMember(ctx context.Context, req *AddMemberRequest) (*domain.Member, error) {
	// Check if project exists
	project, err := s.repo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, errors.New("project not found")
	}

	// Check if member already exists
	existingMember, err := s.repo.GetMember(ctx, req.ProjectID, req.KeycloakID)
	if err != nil {
		return nil, err
	}
	if existingMember != nil {
		return nil, errors.New("member already exists")
	}

	member := domain.NewMember(req.ProjectID, req.KeycloakID, req.Role)
	if err := s.repo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return member, nil
}

// RemoveMember removes a member from a project
func (s *Service) RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error {
	// Check if project exists
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project == nil {
		return errors.New("project not found")
	}

	// Cannot remove owner
	if project.OwnerID == keycloakID {
		return errors.New("cannot remove project owner")
	}

	return s.repo.RemoveMember(ctx, projectID, keycloakID)
}

// ListMembers retrieves all members of a project
func (s *Service) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error) {
	// Check if project exists
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, errors.New("project not found")
	}

	return s.repo.ListMembers(ctx, projectID)
}
