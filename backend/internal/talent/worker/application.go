// Package worker provides worker/talent-side functionality
package worker

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// ApplicationManager handles worker's application management
type ApplicationManager struct {
	repo *repository.Repository
}

// NewApplicationManager creates a new application manager
func NewApplicationManager(repo *repository.Repository) *ApplicationManager {
	return &ApplicationManager{repo: repo}
}

// Apply applies to a project
func (m *ApplicationManager) Apply(ctx context.Context, projectID, talentID string, coverLetter string, proposedRate int64) error {
	application := &types.Application{
		ProjectID:    projectID,
		TalentID:     talentID,
		CoverLetter:  coverLetter,
		ProposedRate: proposedRate,
		Status:       types.ApplicationStatusPending,
	}
	return m.repo.Application.Create(ctx, application)
}

// WithdrawApplication withdraws an application
func (m *ApplicationManager) WithdrawApplication(ctx context.Context, applicationID string) error {
	app, err := m.repo.Application.GetByID(ctx, applicationID)
	if err != nil || app == nil {
		return err
	}
	app.Status = types.ApplicationStatusWithdrawn
	return m.repo.Application.Update(ctx, app)
}

// ListMyApplications lists all applications for a talent
func (m *ApplicationManager) ListMyApplications(ctx context.Context, talentID string, offset, limit int) ([]*types.Application, int64, error) {
	return m.repo.Application.ListByTalent(ctx, talentID, offset, limit)
}

// GetApplicationStatus gets the status of an application
func (m *ApplicationManager) GetApplicationStatus(ctx context.Context, applicationID string) (*types.Application, error) {
	return m.repo.Application.GetByID(ctx, applicationID)
}
