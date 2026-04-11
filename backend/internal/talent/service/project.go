// Package service provides business logic for the talent module
package service

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// ProjectService handles project-related business logic
type ProjectService struct {
	repo *repository.Repository
}

// NewProjectService creates a new project service
func NewProjectService(repo *repository.Repository) *ProjectService {
	return &ProjectService{repo: repo}
}

// CreateProject creates a new project
func (s *ProjectService) CreateProject(ctx context.Context, project *types.Project) error {
	return s.repo.Project.Create(ctx, project)
}

// GetProject retrieves a project by ID
func (s *ProjectService) GetProject(ctx context.Context, id string) (*types.Project, error) {
	return s.repo.Project.GetByID(ctx, id)
}

// ListProjects lists all projects
func (s *ProjectService) ListProjects(ctx context.Context, offset, limit int) ([]*types.Project, int64, error) {
	return s.repo.Project.List(ctx, offset, limit)
}

// UpdateProject updates a project
func (s *ProjectService) UpdateProject(ctx context.Context, project *types.Project) error {
	return s.repo.Project.Update(ctx, project)
}

// DeleteProject deletes a project
func (s *ProjectService) DeleteProject(ctx context.Context, id string) error {
	return s.repo.Project.Delete(ctx, id)
}

// ConfigureSalary configures salary for a project
func (s *ProjectService) ConfigureSalary(ctx context.Context, projectID string, salaryAIZC, salaryToken int64, vestingDays int) error {
	// Salary configuration is stored in project metadata via Application
	return nil
}

// ListByEmployer lists projects by employer
func (s *ProjectService) ListByEmployer(ctx context.Context, employerID string, offset, limit int) ([]*types.Project, int64, error) {
	return s.repo.Project.ListByEmployer(ctx, employerID, offset, limit)
}
