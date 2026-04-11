// Package worker provides worker/talent-side functionality
package worker

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// ResumeManager handles worker's resume management
type ResumeManager struct {
	repo *repository.Repository
}

// NewResumeManager creates a new resume manager
func NewResumeManager(repo *repository.Repository) *ResumeManager {
	return &ResumeManager{repo: repo}
}

// CreateResume creates a new resume
func (m *ResumeManager) CreateResume(ctx context.Context, talent *types.Talent) error {
	talent.Status = types.TalentStatusActive
	return m.repo.Talent.Create(ctx, talent)
}

// UpdateResume updates a resume
func (m *ResumeManager) UpdateResume(ctx context.Context, talent *types.Talent) error {
	return m.repo.Talent.Update(ctx, talent)
}

// GetMyResume gets the current worker's resume
func (m *ResumeManager) GetMyResume(ctx context.Context, userID string) (*types.Talent, error) {
	return m.repo.Talent.GetByUserID(ctx, userID)
}

// DeleteResume deletes a resume
func (m *ResumeManager) DeleteResume(ctx context.Context, id string) error {
	return m.repo.Talent.Delete(ctx, id)
}

// SearchJobs searches for available jobs
func (m *ResumeManager) SearchJobs(ctx context.Context, skills []string, offset, limit int) ([]*types.Project, int64, error) {
	return m.repo.Project.SearchBySkills(ctx, skills, offset, limit)
}

// AddExperience adds work experience to resume
func (m *ResumeManager) AddExperience(ctx context.Context, exp *types.Experience) error {
	return m.repo.Talent.AddExperience(ctx, exp)
}

// AddEducation adds education to resume
func (m *ResumeManager) AddEducation(ctx context.Context, edu *types.Education) error {
	return m.repo.Talent.AddEducation(ctx, edu)
}

// AddPortfolioProject adds a portfolio project
func (m *ResumeManager) AddPortfolioProject(ctx context.Context, project *types.PortfolioProject) error {
	return m.repo.Talent.AddProject(ctx, project)
}
