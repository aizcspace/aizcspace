// Package repository provides memory data access
package repository

import (
	"context"

	"gaas-platform/backend/internal/hub/types"

	"gorm.io/gorm"
)

// IMemoryRepository defines memory repository interface
type IMemoryRepository interface {
	Create(ctx context.Context, m *types.Memory) error
	GetByID(ctx context.Context, userID, id string) (*types.Memory, error)
	GetByKey(ctx context.Context, userID, key string) (*types.Memory, error)
	ListByUser(ctx context.Context, userID string) ([]*types.Memory, error)
	ListByWorkbench(ctx context.Context, userID, workbenchID string) ([]*types.Memory, error)
	Delete(ctx context.Context, id string) error
	AutoMigrate() error
	// QueryByTypes queries memories by types
	QueryByTypes(ctx context.Context, userID string, memoryTypes []string) ([]*types.Memory, error)
	// QueryByTimeRangeAndTypes queries memories by time range and types
	QueryByTimeRangeAndTypes(ctx context.Context, userID string, start, end int64, memoryTypes []string) ([]*types.Memory, error)
}

// MemoryRepository provides memory data access
type MemoryRepository struct {
	db *gorm.DB
}

func NewMemoryRepository(db *gorm.DB) IMemoryRepository {
	return &MemoryRepository{db: db}
}

func (r *MemoryRepository) Create(ctx context.Context, m *types.Memory) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *MemoryRepository) GetByID(ctx context.Context, userID, id string) (*types.Memory, error) {
	var mem types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&mem).Error
	return &mem, err
}

func (r *MemoryRepository) GetByKey(ctx context.Context, userID, key string) (*types.Memory, error) {
	var mem types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND key = ?", userID, key).
		First(&mem).Error
	return &mem, err
}

func (r *MemoryRepository) ListByUser(ctx context.Context, userID string) ([]*types.Memory, error) {
	var memories []*types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("source, created_at DESC").
		Find(&memories).Error
	return memories, err
}

func (r *MemoryRepository) ListByWorkbench(ctx context.Context, userID, workbenchID string) ([]*types.Memory, error) {
	var memories []*types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND workbench_id = ?", userID, workbenchID).
		Find(&memories).Error
	return memories, err
}

func (r *MemoryRepository) Delete(ctx context.Context, id string) error {
	return r.db.Delete(&types.Memory{}, "id = ?", id).Error
}

func (r *MemoryRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&types.Memory{})
}

// QueryByTypes queries memories by types
func (r *MemoryRepository) QueryByTypes(ctx context.Context, userID string, memoryTypes []string) ([]*types.Memory, error) {
	var memories []*types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND type IN ?", userID, memoryTypes).
		Order("created_at DESC").
		Find(&memories).Error
	return memories, err
}

// QueryByTimeRangeAndTypes queries memories by time range and types
func (r *MemoryRepository) QueryByTimeRangeAndTypes(ctx context.Context, userID string, start, end int64, memoryTypes []string) ([]*types.Memory, error) {
	var memories []*types.Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND created_at >= ? AND created_at <= ? AND type IN ?", userID, start, end, memoryTypes).
		Order("created_at DESC").
		Find(&memories).Error
	return memories, err
}
