// Package memory provides unified memory service for OpenClaw
package memory

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service provides unified memory management
type Service struct {
	db *gorm.DB
}

// NewService creates a new memory service
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// AutoMigrate runs database migration
func (s *Service) AutoMigrate() error {
	return s.db.AutoMigrate(&Memory{})
}

// Store stores a memory entry
func (s *Service) Store(ctx context.Context, userID, source, sourceID string, memType MemoryType, key, value string) (*Memory, error) {
	memory := &Memory{
		ID:       uuid.New().String(),
		UserID:   userID,
		Source:   source,
		SourceID: sourceID,
		Type:     memType,
		Key:      key,
		Value:    value,
	}

	if err := s.db.WithContext(ctx).Create(memory).Error; err != nil {
		return nil, err
	}
	return memory, nil
}

// Get retrieves a memory entry
func (s *Service) Get(ctx context.Context, userID, source, key string) (*Memory, error) {
	var memory Memory
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND key = ?", userID, source, key).
		First(&memory).Error
	if err != nil {
		return nil, err
	}
	return &memory, nil
}

// ListBySource lists all memories for a user from a source
func (s *Service) ListBySource(ctx context.Context, userID, source string) ([]*Memory, error) {
	var memories []*Memory
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND source = ?", userID, source).
		Order("created_at DESC").
		Find(&memories).Error
	return memories, err
}

// ListByType lists all memories for a user by type
func (s *Service) ListByType(ctx context.Context, userID string, memType MemoryType) ([]*Memory, error) {
	var memories []*Memory
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND type = ?", userID, memType).
		Order("created_at DESC").
		Find(&memories).Error
	return memories, err
}

// ListAll lists all memories for a user
func (s *Service) ListAll(ctx context.Context, userID string) ([]*Memory, error) {
	var memories []*Memory
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("source, created_at DESC").
		Find(&memories).Error
	return memories, err
}

// SyncToOpenClaw syncs memories to OpenClaw format for user
func (s *Service) SyncToOpenClaw(ctx context.Context, userID string) (map[string]interface{}, error) {
	memories, err := s.ListAll(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"user_id": userID,
		"sync_at": time.Now(),
		"memories": memories,
	}

	return result, nil
}

// Delete deletes a memory entry
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&Memory{}, "id = ?", id).Error
}

// DeleteExpired deletes expired memories
func (s *Service) DeleteExpired(ctx context.Context) error {
	return s.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).
		Delete(&Memory{}).Error
}
