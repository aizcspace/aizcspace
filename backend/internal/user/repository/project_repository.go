// Package repository provides data access implementations for user module
package repository

import (
	"context"

	"gaas-platform/backend/internal/projects/repository"
)

// ProjectRepository wraps the projects repository for user module use
type ProjectRepository struct {
	repo repository.Repository
}

// NewProjectRepository creates a new project repository adapter
func NewProjectRepository(repo repository.Repository) *ProjectRepository {
	return &ProjectRepository{repo: repo}
}

// CountByOwner returns the total count of projects owned by a user
func (r *ProjectRepository) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	return r.repo.CountByOwner(ctx, ownerID)
}

// CountByOwnerAndStatus returns the count of projects by owner and status
func (r *ProjectRepository) CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error) {
	return r.repo.CountByOwnerAndStatus(ctx, ownerID, status)
}
