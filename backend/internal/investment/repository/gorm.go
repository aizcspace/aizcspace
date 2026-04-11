// Package repository provides GORM implementation for investment repositories
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/investment/types"

	"gorm.io/gorm"
)

// GormProjectRepository implements ProjectRepository using GORM
type GormProjectRepository struct {
	db *gorm.DB
}

// NewGormProjectRepository creates a new GORM project repository
func NewGormProjectRepository(db *gorm.DB) *GormProjectRepository {
	return &GormProjectRepository{db: db}
}

// Create creates a new project
func (r *GormProjectRepository) Create(ctx context.Context, project *types.Project) error {
	return r.db.WithContext(ctx).Create(project).Error
}

// GetByID retrieves a project by ID
func (r *GormProjectRepository) GetByID(ctx context.Context, id string) (*types.Project, error) {
	var project types.Project
	err := r.db.WithContext(ctx).First(&project, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &project, nil
}

// GetByOwner retrieves projects by owner
func (r *GormProjectRepository) GetByOwner(ctx context.Context, ownerID string, offset, limit int) ([]types.Project, int64, error) {
	var projects []types.Project
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Project{}).Where("owner_id = ?", ownerID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// Update updates a project
func (r *GormProjectRepository) Update(ctx context.Context, project *types.Project) error {
	return r.db.WithContext(ctx).Save(project).Error
}

// Delete soft deletes a project
func (r *GormProjectRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Project{}, "id = ?", id).Error
}

// List retrieves projects with status filter
func (r *GormProjectRepository) List(ctx context.Context, status types.ProjectStatus, offset, limit int) ([]types.Project, int64, error) {
	var projects []types.Project
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Project{})
	if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// ListByCategory retrieves projects by category
func (r *GormProjectRepository) ListByCategory(ctx context.Context, category types.ProjectCategory, offset, limit int) ([]types.Project, int64, error) {
	var projects []types.Project
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Project{}).Where("category = ?", category)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// UpdateStatus updates project status
func (r *GormProjectRepository) UpdateStatus(ctx context.Context, id string, status types.ProjectStatus) error {
	return r.db.WithContext(ctx).Model(&types.Project{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateRaisedAmount updates raised amount
func (r *GormProjectRepository) UpdateRaisedAmount(ctx context.Context, id string, amount int64) error {
	return r.db.WithContext(ctx).Model(&types.Project{}).Where("id = ?", id).Update("raised_amount", gorm.Expr("raised_amount + ?", amount)).Error
}

// GormInvestmentRepository implements InvestmentRepository using GORM
type GormInvestmentRepository struct {
	db *gorm.DB
}

// NewGormInvestmentRepository creates a new GORM investment repository
func NewGormInvestmentRepository(db *gorm.DB) *GormInvestmentRepository {
	return &GormInvestmentRepository{db: db}
}

// Create creates a new investment
func (r *GormInvestmentRepository) Create(ctx context.Context, investment *types.Investment) error {
	return r.db.WithContext(ctx).Create(investment).Error
}

// GetByID retrieves an investment by ID
func (r *GormInvestmentRepository) GetByID(ctx context.Context, id string) (*types.Investment, error) {
	var investment types.Investment
	err := r.db.WithContext(ctx).First(&investment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &investment, nil
}

// GetByProjectAndInvestor retrieves investment by project and investor
func (r *GormInvestmentRepository) GetByProjectAndInvestor(ctx context.Context, projectID, investorID string) (*types.Investment, error) {
	var investment types.Investment
	err := r.db.WithContext(ctx).Where("project_id = ? AND investor_id = ?", projectID, investorID).First(&investment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &investment, nil
}

// GetByInvestor retrieves investments by investor
func (r *GormInvestmentRepository) GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.Investment, int64, error) {
	var investments []types.Investment
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Investment{}).Where("investor_id = ?", investorID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&investments).Error; err != nil {
		return nil, 0, err
	}

	return investments, total, nil
}

// GetByProject retrieves investments by project
func (r *GormInvestmentRepository) GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Investment, int64, error) {
	var investments []types.Investment
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Investment{}).Where("project_id = ?", projectID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&investments).Error; err != nil {
		return nil, 0, err
	}

	return investments, total, nil
}

// Update updates an investment
func (r *GormInvestmentRepository) Update(ctx context.Context, investment *types.Investment) error {
	return r.db.WithContext(ctx).Save(investment).Error
}

// UpdateStatus updates investment status
func (r *GormInvestmentRepository) UpdateStatus(ctx context.Context, id string, status types.InvestmentStatus) error {
	return r.db.WithContext(ctx).Model(&types.Investment{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}).Error
}

// Delete deletes an investment
func (r *GormInvestmentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Investment{}, "id = ?", id).Error
}

// GetTotalInvestmentByProject gets total investment amount for a project
func (r *GormInvestmentRepository) GetTotalInvestmentByProject(ctx context.Context, projectID string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&types.Investment{}).Where("project_id = ? AND status = ?", projectID, types.InvestmentStatusActive).Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

// GetTotalInvestmentByInvestor gets total investment amount for an investor
func (r *GormInvestmentRepository) GetTotalInvestmentByInvestor(ctx context.Context, investorID string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&types.Investment{}).Where("investor_id = ? AND status = ?", investorID, types.InvestmentStatusActive).Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}
