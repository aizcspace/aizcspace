// Package repository provides data access for vphone module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/vphone/types"
	"gorm.io/gorm"
)

// InstanceRepository defines instance data access interface
type InstanceRepository interface {
	Create(ctx context.Context, instance *types.Instance) error
	GetByID(ctx context.Context, id string) (*types.Instance, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error)
	Update(ctx context.Context, instance *types.Instance) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id string, status types.InstanceStatus) error
}

// GormInstanceRepository implements InstanceRepository with GORM
type GormInstanceRepository struct {
	db *gorm.DB
}

// NewGormInstanceRepository creates a new instance repository
func NewGormInstanceRepository(db *gorm.DB) *GormInstanceRepository {
	return &GormInstanceRepository{db: db}
}

// Create creates a new instance
func (r *GormInstanceRepository) Create(ctx context.Context, instance *types.Instance) error {
	return r.db.WithContext(ctx).Create(instance).Error
}

// GetByID gets instance by ID
func (r *GormInstanceRepository) GetByID(ctx context.Context, id string) (*types.Instance, error) {
	var instance types.Instance
	if err := r.db.WithContext(ctx).First(&instance, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &instance, nil
}

// ListByUserID lists instances by user ID with pagination
func (r *GormInstanceRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error) {
	var instances []*types.Instance
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Instance{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&instances).Error; err != nil {
		return nil, 0, err
	}

	return instances, total, nil
}

// Update updates an instance
func (r *GormInstanceRepository) Update(ctx context.Context, instance *types.Instance) error {
	return r.db.WithContext(ctx).Save(instance).Error
}

// Delete deletes an instance
func (r *GormInstanceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Instance{}, "id = ?", id).Error
}

// UpdateStatus updates instance status
func (r *GormInstanceRepository) UpdateStatus(ctx context.Context, id string, status types.InstanceStatus) error {
	return r.db.WithContext(ctx).Model(&types.Instance{}).Where("id = ?", id).Update("status", status).Error
}
