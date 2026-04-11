// Package memory provides unified memory repository for OpenClaw
package memory

import (
	"context"

	"gorm.io/gorm"
)

// Repository provides memory data access
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new memory repository
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// AutoMigrate runs database migration
func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&Memory{})
}

// Create creates a new memory
func (r *Repository) Create(ctx context.Context, memory *Memory) error {
	return r.db.WithContext(ctx).Create(memory).Error
}

// GetByID retrieves a memory by ID
func (r *Repository) GetByID(ctx context.Context, id string) (*Memory, error) {
	var memory Memory
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&memory).Error
	return &memory, err
}

// GetByUserSourceKey retrieves a memory by user, source, and key
func (r *Repository) GetByUserSourceKey(ctx context.Context, userID, source, key string) (*Memory, error) {
	var memory Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND key = ?", userID, source, key).
		First(&memory).Error
	return &memory, err
}

// ListByUserSource lists all memories for a user from a source
func (r *Repository) ListByUserSource(ctx context.Context, userID, source string) ([]*Memory, error) {
	var memories []*Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND source = ?", userID, source).
		Order("created_at DESC").
		Find(&memories).Error
	return memories, err
}

// ListByUser lists all memories for a user
func (r *Repository) ListByUser(ctx context.Context, userID string) ([]*Memory, error) {
	var memories []*Memory
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("source, created_at DESC").
		Find(&memories).Error
	return memories, err
}

// Update updates a memory
func (r *Repository) Update(ctx context.Context, memory *Memory) error {
	return r.db.WithContext(ctx).Save(memory).Error
}

// Delete deletes a memory
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Memory{}, "id = ?", id).Error
}

// DeleteExpired deletes all expired memories
func (r *Repository) DeleteExpired(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", gorm.Expr("NOW()")).
		Delete(&Memory{}).Error
}
