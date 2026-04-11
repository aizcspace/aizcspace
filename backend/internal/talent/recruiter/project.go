// Package recruiter provides recruiter-side functionality
package recruiter

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// ProjectManager handles recruiter's project management
type ProjectManager struct {
	repo *repository.Repository
}

// NewProjectManager creates a new project manager
func NewProjectManager(repo *repository.Repository) *ProjectManager {
	return &ProjectManager{repo: repo}
}

// CreateProject creates a new project
func (m *ProjectManager) CreateProject(ctx context.Context, project *types.Project) error {
	project.Status = types.ProjectStatusOpen
	return m.repo.Project.Create(ctx, project)
}

// UpdateProject updates a project
func (m *ProjectManager) UpdateProject(ctx context.Context, project *types.Project) error {
	return m.repo.Project.Update(ctx, project)
}

// CloseProject closes a project
func (m *ProjectManager) CloseProject(ctx context.Context, id string) error {
	project, err := m.repo.Project.GetByID(ctx, id)
	if err != nil {
		return err
	}
	project.Status = types.ProjectStatusCancelled
	return m.repo.Project.Update(ctx, project)
}

// ListMyProjects lists all projects for a recruiter
func (m *ProjectManager) ListMyProjects(ctx context.Context, employerID string, offset, limit int) ([]*types.Project, int64, error) {
	return m.repo.Project.ListByEmployer(ctx, employerID, offset, limit)
}

// GetProjectWithApplications gets a project with all applications
func (m *ProjectManager) GetProjectWithApplications(ctx context.Context, id string) (*types.Project, error) {
	return m.repo.Project.GetByID(ctx, id)
}
