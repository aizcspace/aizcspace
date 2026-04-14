// Package repository provides project repository interfaces
package repository

import (
	"context"

	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
)

// Repository defines the interface for project data access
type Repository interface {
	// Project operations
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	ListByOwner(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error)
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByOwner(ctx context.Context, ownerID string) (int64, error)
	CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error)

	// Member operations
	AddMember(ctx context.Context, member *domain.Member) error
	RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error
	ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error)
	GetMember(ctx context.Context, projectID uuid.UUID, keycloakID string) (*domain.Member, error)
}
