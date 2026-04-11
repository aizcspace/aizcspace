// Package repository provides data access for miner module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/miner/types"
	"gorm.io/gorm"
)

// MinerRepository defines miner data access interface
type MinerRepository interface {
	Create(ctx context.Context, miner *types.Miner) error
	GetByID(ctx context.Context, id string) (*types.Miner, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Miner, int64, error)
	ListOnlineMiners(ctx context.Context, page, pageSize int) ([]*types.Miner, int64, error)
	Update(ctx context.Context, miner *types.Miner) error
	UpdateStatus(ctx context.Context, id string, status types.MinerStatus) error
	Delete(ctx context.Context, id string) error
}

// GormMinerRepository implements MinerRepository with GORM
type GormMinerRepository struct {
	db *gorm.DB
}

// NewGormMinerRepository creates a new miner repository
func NewGormMinerRepository(db *gorm.DB) *GormMinerRepository {
	return &GormMinerRepository{db: db}
}

// Create creates a new miner
func (r *GormMinerRepository) Create(ctx context.Context, miner *types.Miner) error {
	return r.db.WithContext(ctx).Create(miner).Error
}

// GetByID gets miner by ID
func (r *GormMinerRepository) GetByID(ctx context.Context, id string) (*types.Miner, error) {
	var miner types.Miner
	if err := r.db.WithContext(ctx).First(&miner, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &miner, nil
}

// ListByUserID lists miners by user ID with pagination
func (r *GormMinerRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Miner, int64, error) {
	var miners []*types.Miner
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Miner{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&miners).Error; err != nil {
		return nil, 0, err
	}

	return miners, total, nil
}

// ListOnlineMiners lists online miners
func (r *GormMinerRepository) ListOnlineMiners(ctx context.Context, page, pageSize int) ([]*types.Miner, int64, error) {
	var miners []*types.Miner
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Miner{}).Where("status IN ?", []types.MinerStatus{types.StatusOnline, types.StatusMining})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&miners).Error; err != nil {
		return nil, 0, err
	}

	return miners, total, nil
}

// Update updates a miner
func (r *GormMinerRepository) Update(ctx context.Context, miner *types.Miner) error {
	return r.db.WithContext(ctx).Save(miner).Error
}

// UpdateStatus updates miner status
func (r *GormMinerRepository) UpdateStatus(ctx context.Context, id string, status types.MinerStatus) error {
	return r.db.WithContext(ctx).Model(&types.Miner{}).Where("id = ?", id).Update("status", status).Error
}

// Delete deletes a miner
func (r *GormMinerRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Miner{}, "id = ?", id).Error
}
