// Package service provides hub business logic
package service

import (
	"context"

	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/types"
)

// SkillService provides skill business logic
type SkillService struct {
	repo repository.ISkillRepository
}

func NewSkillService(repo repository.ISkillRepository) *SkillService {
	return &SkillService{repo: repo}
}

func (s *SkillService) Create(ctx context.Context, skill *types.Skill) error {
	return s.repo.Create(ctx, skill)
}

func (s *SkillService) Get(ctx context.Context, id string) (*types.Skill, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SkillService) List(ctx context.Context, userID string) ([]*types.Skill, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *SkillService) ListPublic(ctx context.Context) ([]*types.Skill, error) {
	return s.repo.ListPublic(ctx)
}

func (s *SkillService) Update(ctx context.Context, skill *types.Skill) error {
	return s.repo.Update(ctx, skill)
}

func (s *SkillService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
