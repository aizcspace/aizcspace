// Package repository provides hub data access
package repository

import (
	"context"

	"gaas-platform/backend/internal/hub/types"

	"gorm.io/gorm"
)

// ISkillRepository defines skill repository interface
type ISkillRepository interface {
	Create(ctx context.Context, skill *types.Skill) error
	GetByID(ctx context.Context, id string) (*types.Skill, error)
	ListByUser(ctx context.Context, userID string) ([]*types.Skill, error)
	ListPublic(ctx context.Context) ([]*types.Skill, error)
	Update(ctx context.Context, skill *types.Skill) error
	Delete(ctx context.Context, id string) error
}

// SkillRepository provides skill data access
type SkillRepository struct {
	db *gorm.DB
}

func NewSkillRepository(db *gorm.DB) ISkillRepository {
	return &SkillRepository{db: db}
}

func (r *SkillRepository) Create(ctx context.Context, skill *types.Skill) error {
	return r.db.WithContext(ctx).Create(skill).Error
}

func (r *SkillRepository) GetByID(ctx context.Context, id string) (*types.Skill, error) {
	var skill types.Skill
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&skill).Error
	return &skill, err
}

func (r *SkillRepository) ListByUser(ctx context.Context, userID string) ([]*types.Skill, error) {
	var skills []*types.Skill
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&skills).Error
	return skills, err
}

func (r *SkillRepository) ListPublic(ctx context.Context) ([]*types.Skill, error) {
	var skills []*types.Skill
	err := r.db.Where("is_public = ?", true).Find(&skills).Error
	return skills, err
}

func (r *SkillRepository) Update(ctx context.Context, skill *types.Skill) error {
	return r.db.Save(skill).Error
}

func (r *SkillRepository) Delete(ctx context.Context, id string) error {
	return r.db.Delete(&types.Skill{}, "id = ?", id).Error
}
