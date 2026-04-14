// Package service provides memory business logic
package service

import (
	"context"

	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/types"
)

// MemoryService provides memory business logic
type MemoryService struct {
	repo repository.IMemoryRepository
}

func NewMemoryService(repo repository.IMemoryRepository) *MemoryService {
	return &MemoryService{repo: repo}
}

func (s *MemoryService) Store(ctx context.Context, mem *types.Memory) error {
	return s.repo.Create(ctx, mem)
}

func (s *MemoryService) GetByID(ctx context.Context, userID, id string) (*types.Memory, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *MemoryService) Get(ctx context.Context, userID, key string) (*types.Memory, error) {
	return s.repo.GetByKey(ctx, userID, key)
}

func (s *MemoryService) List(ctx context.Context, userID string) ([]*types.Memory, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *MemoryService) ListByWorkbench(ctx context.Context, userID, workbenchID string) ([]*types.Memory, error) {
	return s.repo.ListByWorkbench(ctx, userID, workbenchID)
}

func (s *MemoryService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *MemoryService) AutoMigrate() error {
	return s.repo.AutoMigrate()
}
