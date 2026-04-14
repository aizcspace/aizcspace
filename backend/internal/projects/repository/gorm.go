// Package repository provides GORM implementation of project repository
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GormRepository implements Repository interface using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GORM repository instance
func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Create creates a new project
func (r *GormRepository) Create(ctx context.Context, project *domain.Project) error {
	return r.db.WithContext(ctx).Create(project).Error
}

// GetByID retrieves a project by its ID with members
func (r *GormRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var project domain.Project
	err := r.db.WithContext(ctx).
		Preload("Members").
		First(&project, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &project, nil
}

// ListByOwner retrieves projects by owner ID with pagination
func (r *GormRepository) ListByOwner(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error) {
	var projects []domain.Project
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	// Count total
	err := r.db.WithContext(ctx).
		Model(&domain.Project{}).
		Where("owner_id = ?", ownerID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get projects
	err = r.db.WithContext(ctx).
		Where("owner_id = ?", ownerID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&projects).Error

	return projects, total, err
}

// Update updates a project
func (r *GormRepository) Update(ctx context.Context, project *domain.Project) error {
	return r.db.WithContext(ctx).Save(project).Error
}

// Delete deletes a project by its ID
func (r *GormRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Delete(&domain.Project{}, "id = ?", id).Error
}

// CountByOwner counts projects by owner ID
func (r *GormRepository) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Project{}).
		Where("owner_id = ?", ownerID).
		Count(&count).Error
	return count, err
}

// CountByOwnerAndStatus counts projects by owner ID and status
func (r *GormRepository) CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error) {
	var count int64
	q := r.db.WithContext(ctx).
		Model(&domain.Project{}).
		Where("owner_id = ?", ownerID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Count(&count).Error
	return count, err
}

// AddMember adds a member to a project
func (r *GormRepository) AddMember(ctx context.Context, member *domain.Member) error {
	return r.db.WithContext(ctx).Create(member).Error
}

// RemoveMember removes a member from a project
func (r *GormRepository) RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error {
	return r.db.WithContext(ctx).
		Where("project_id = ? AND keycloak_id = ?", projectID, keycloakID).
		Delete(&domain.Member{}).Error
}

// ListMembers retrieves all members of a project
func (r *GormRepository) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error) {
	var members []domain.Member
	err := r.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Find(&members).Error
	return members, err
}

// GetMember retrieves a specific member by project ID and keycloak ID
func (r *GormRepository) GetMember(ctx context.Context, projectID uuid.UUID, keycloakID string) (*domain.Member, error) {
	var member domain.Member
	err := r.db.WithContext(ctx).
		Where("project_id = ? AND keycloak_id = ?", projectID, keycloakID).
		First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &member, nil
}
