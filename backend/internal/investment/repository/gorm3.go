// Package repository provides GORM implementation for investment repositories (continued)
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/investment/types"

	"gorm.io/gorm"
)

// GormContractTemplateRepository implements ContractTemplateRepository using GORM
type GormContractTemplateRepository struct {
	db *gorm.DB
}

// NewGormContractTemplateRepository creates a new GORM contract template repository
func NewGormContractTemplateRepository(db *gorm.DB) *GormContractTemplateRepository {
	return &GormContractTemplateRepository{db: db}
}

// Create creates a new contract template
func (r *GormContractTemplateRepository) Create(ctx context.Context, template *types.ContractTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

// GetByID retrieves a contract template by ID
func (r *GormContractTemplateRepository) GetByID(ctx context.Context, id string) (*types.ContractTemplate, error) {
	var template types.ContractTemplate
	err := r.db.WithContext(ctx).First(&template, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

// GetByCategory retrieves active contract template by category
func (r *GormContractTemplateRepository) GetByCategory(ctx context.Context, category string) (*types.ContractTemplate, error) {
	var template types.ContractTemplate
	err := r.db.WithContext(ctx).Where("category = ? AND is_active = ?", category, true).First(&template).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

// List retrieves contract templates
func (r *GormContractTemplateRepository) List(ctx context.Context, offset, limit int) ([]types.ContractTemplate, int64, error) {
	var templates []types.ContractTemplate
	var total int64

	db := r.db.WithContext(ctx).Model(&types.ContractTemplate{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

// Update updates a contract template
func (r *GormContractTemplateRepository) Update(ctx context.Context, template *types.ContractTemplate) error {
	return r.db.WithContext(ctx).Save(template).Error
}

// Delete deletes a contract template
func (r *GormContractTemplateRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.ContractTemplate{}, "id = ?", id).Error
}

// GormPortfolioRepository implements PortfolioRepository using GORM
type GormPortfolioRepository struct {
	db *gorm.DB
}

// NewGormPortfolioRepository creates a new GORM portfolio repository
func NewGormPortfolioRepository(db *gorm.DB) *GormPortfolioRepository {
	return &GormPortfolioRepository{db: db}
}

// Create creates a new portfolio
func (r *GormPortfolioRepository) Create(ctx context.Context, portfolio *types.Portfolio) error {
	return r.db.WithContext(ctx).Create(portfolio).Error
}

// GetByInvestor retrieves portfolio by investor
func (r *GormPortfolioRepository) GetByInvestor(ctx context.Context, investorID string) (*types.Portfolio, error) {
	var portfolio types.Portfolio
	err := r.db.WithContext(ctx).First(&portfolio, "investor_id = ?", investorID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &portfolio, nil
}

// Update updates a portfolio
func (r *GormPortfolioRepository) Update(ctx context.Context, portfolio *types.Portfolio) error {
	return r.db.WithContext(ctx).Save(portfolio).Error
}

// Delete deletes a portfolio
func (r *GormPortfolioRepository) Delete(ctx context.Context, investorID string) error {
	return r.db.WithContext(ctx).Delete(&types.Portfolio{}, "investor_id = ?", investorID).Error
}

// GormProjectReviewRepository implements ProjectReviewRepository using GORM
type GormProjectReviewRepository struct {
	db *gorm.DB
}

// NewGormProjectReviewRepository creates a new GORM project review repository
func NewGormProjectReviewRepository(db *gorm.DB) *GormProjectReviewRepository {
	return &GormProjectReviewRepository{db: db}
}

// Create creates a new project review
func (r *GormProjectReviewRepository) Create(ctx context.Context, review *types.ProjectReview) error {
	return r.db.WithContext(ctx).Create(review).Error
}

// GetByID retrieves a project review by ID
func (r *GormProjectReviewRepository) GetByID(ctx context.Context, id string) (*types.ProjectReview, error) {
	var review types.ProjectReview
	err := r.db.WithContext(ctx).First(&review, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &review, nil
}

// GetByProject retrieves reviews by project
func (r *GormProjectReviewRepository) GetByProject(ctx context.Context, projectID string) ([]types.ProjectReview, error) {
	var reviews []types.ProjectReview
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Order("created_at DESC").Find(&reviews).Error
	return reviews, err
}

// List retrieves project reviews
func (r *GormProjectReviewRepository) List(ctx context.Context, status string, offset, limit int) ([]types.ProjectReview, int64, error) {
	var reviews []types.ProjectReview
	var total int64

	db := r.db.WithContext(ctx).Model(&types.ProjectReview{})
	if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&reviews).Error; err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// Delete deletes a project review
func (r *GormProjectReviewRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.ProjectReview{}, "id = ?", id).Error
}

// GormProjectStatsRepository implements ProjectStatsRepository using GORM
type GormProjectStatsRepository struct {
	db *gorm.DB
}

// NewGormProjectStatsRepository creates a new GORM project stats repository
func NewGormProjectStatsRepository(db *gorm.DB) *GormProjectStatsRepository {
	return &GormProjectStatsRepository{db: db}
}

// Create creates new project stats
func (r *GormProjectStatsRepository) Create(ctx context.Context, stats *types.ProjectStats) error {
	return r.db.WithContext(ctx).Create(stats).Error
}

// GetByProject retrieves stats by project
func (r *GormProjectStatsRepository) GetByProject(ctx context.Context, projectID string) (*types.ProjectStats, error) {
	var stats types.ProjectStats
	err := r.db.WithContext(ctx).First(&stats, "project_id = ?", projectID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &stats, nil
}

// Update updates project stats
func (r *GormProjectStatsRepository) Update(ctx context.Context, stats *types.ProjectStats) error {
	return r.db.WithContext(ctx).Save(stats).Error
}

// IncrementInvestorCount increments investor count
func (r *GormProjectStatsRepository) IncrementInvestorCount(ctx context.Context, projectID string) error {
	return r.db.WithContext(ctx).Model(&types.ProjectStats{}).Where("project_id = ?", projectID).Updates(map[string]interface{}{
		"investor_count": gorm.Expr("investor_count + 1"),
		"updated_at":     gorm.Expr("NOW()"),
	}).Error
}

// AddInvestment adds investment amount
func (r *GormProjectStatsRepository) AddInvestment(ctx context.Context, projectID string, amount int64) error {
	return r.db.WithContext(ctx).Model(&types.ProjectStats{}).Where("project_id = ?", projectID).Updates(map[string]interface{}{
		"total_investment": gorm.Expr("total_investment + ?", amount),
		"updated_at":       gorm.Expr("NOW()"),
	}).Error
}

// AddDividend adds dividend amount
func (r *GormProjectStatsRepository) AddDividend(ctx context.Context, projectID string, amount int64) error {
	return r.db.WithContext(ctx).Model(&types.ProjectStats{}).Where("project_id = ?", projectID).Updates(map[string]interface{}{
		"total_dividends": gorm.Expr("total_dividends + ?", amount),
		"updated_at":      gorm.Expr("NOW()"),
	}).Error
}
