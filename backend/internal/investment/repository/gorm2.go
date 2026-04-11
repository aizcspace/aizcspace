// Package repository provides GORM implementation for investment repositories (continued)
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/investment/types"

	"gorm.io/gorm"
)

// GormDividendRepository implements DividendRepository using GORM
type GormDividendRepository struct {
	db *gorm.DB
}

// NewGormDividendRepository creates a new GORM dividend repository
func NewGormDividendRepository(db *gorm.DB) *GormDividendRepository {
	return &GormDividendRepository{db: db}
}

// Create creates a new dividend
func (r *GormDividendRepository) Create(ctx context.Context, dividend *types.Dividend) error {
	return r.db.WithContext(ctx).Create(dividend).Error
}

// GetByID retrieves a dividend by ID
func (r *GormDividendRepository) GetByID(ctx context.Context, id string) (*types.Dividend, error) {
	var dividend types.Dividend
	err := r.db.WithContext(ctx).First(&dividend, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dividend, nil
}

// GetByProjectAndPeriod retrieves dividend by project and period
func (r *GormDividendRepository) GetByProjectAndPeriod(ctx context.Context, projectID, period string) (*types.Dividend, error) {
	var dividend types.Dividend
	err := r.db.WithContext(ctx).Where("project_id = ? AND period = ?", projectID, period).First(&dividend).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dividend, nil
}

// GetByProject retrieves dividends by project
func (r *GormDividendRepository) GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Dividend, int64, error) {
	var dividends []types.Dividend
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Dividend{}).Where("project_id = ?", projectID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("period DESC").Find(&dividends).Error; err != nil {
		return nil, 0, err
	}

	return dividends, total, nil
}

// Update updates a dividend
func (r *GormDividendRepository) Update(ctx context.Context, dividend *types.Dividend) error {
	return r.db.WithContext(ctx).Save(dividend).Error
}

// UpdateStatus updates dividend status
func (r *GormDividendRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).Model(&types.Dividend{}).Where("id = ?", id).Update("status", status).Error
}

// ListPending retrieves pending dividends
func (r *GormDividendRepository) ListPending(ctx context.Context, offset, limit int) ([]types.Dividend, int64, error) {
	var dividends []types.Dividend
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Dividend{}).Where("status = ?", "pending")
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at ASC").Find(&dividends).Error; err != nil {
		return nil, 0, err
	}

	return dividends, total, nil
}

// GormDividendDistributionRepository implements DividendDistributionRepository using GORM
type GormDividendDistributionRepository struct {
	db *gorm.DB
}

// NewGormDividendDistributionRepository creates a new GORM dividend distribution repository
func NewGormDividendDistributionRepository(db *gorm.DB) *GormDividendDistributionRepository {
	return &GormDividendDistributionRepository{db: db}
}

// Create creates a new dividend distribution
func (r *GormDividendDistributionRepository) Create(ctx context.Context, distribution *types.DividendDistribution) error {
	return r.db.WithContext(ctx).Create(distribution).Error
}

// GetByID retrieves a distribution by ID
func (r *GormDividendDistributionRepository) GetByID(ctx context.Context, id string) (*types.DividendDistribution, error) {
	var distribution types.DividendDistribution
	err := r.db.WithContext(ctx).First(&distribution, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &distribution, nil
}

// GetByDividend retrieves distributions by dividend
func (r *GormDividendDistributionRepository) GetByDividend(ctx context.Context, dividendID string) ([]types.DividendDistribution, error) {
	var distributions []types.DividendDistribution
	err := r.db.WithContext(ctx).Where("dividend_id = ?", dividendID).Find(&distributions).Error
	return distributions, err
}

// GetByInvestor retrieves distributions by investor
func (r *GormDividendDistributionRepository) GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.DividendDistribution, int64, error) {
	var distributions []types.DividendDistribution
	var total int64

	db := r.db.WithContext(ctx).Model(&types.DividendDistribution{}).Where("investor_id = ?", investorID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&distributions).Error; err != nil {
		return nil, 0, err
	}

	return distributions, total, nil
}

// Update updates a distribution
func (r *GormDividendDistributionRepository) Update(ctx context.Context, distribution *types.DividendDistribution) error {
	return r.db.WithContext(ctx).Save(distribution).Error
}

// UpdateStatus updates distribution status
func (r *GormDividendDistributionRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == "sent" {
		updates["sent_at"] = time.Now()
	}
	return r.db.WithContext(ctx).Model(&types.DividendDistribution{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateTxHash updates distribution transaction hash
func (r *GormDividendDistributionRepository) UpdateTxHash(ctx context.Context, id string, txHash string) error {
	return r.db.WithContext(ctx).Model(&types.DividendDistribution{}).Where("id = ?", id).Update("tx_hash", txHash).Error
}

// GormRiskRatingRepository implements RiskRatingRepository using GORM
type GormRiskRatingRepository struct {
	db *gorm.DB
}

// NewGormRiskRatingRepository creates a new GORM risk rating repository
func NewGormRiskRatingRepository(db *gorm.DB) *GormRiskRatingRepository {
	return &GormRiskRatingRepository{db: db}
}

// Create creates a new risk rating
func (r *GormRiskRatingRepository) Create(ctx context.Context, rating *types.RiskRating) error {
	return r.db.WithContext(ctx).Create(rating).Error
}

// GetByID retrieves a risk rating by ID
func (r *GormRiskRatingRepository) GetByID(ctx context.Context, id string) (*types.RiskRating, error) {
	var rating types.RiskRating
	err := r.db.WithContext(ctx).First(&rating, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rating, nil
}

// GetByProject retrieves risk rating by project
func (r *GormRiskRatingRepository) GetByProject(ctx context.Context, projectID string) (*types.RiskRating, error) {
	var rating types.RiskRating
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).First(&rating).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rating, nil
}

// Update updates a risk rating
func (r *GormRiskRatingRepository) Update(ctx context.Context, rating *types.RiskRating) error {
	return r.db.WithContext(ctx).Save(rating).Error
}

// Delete deletes a risk rating
func (r *GormRiskRatingRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.RiskRating{}, "id = ?", id).Error
}

// GetByRiskLevel retrieves risk ratings by level
func (r *GormRiskRatingRepository) GetByRiskLevel(ctx context.Context, level types.RiskLevel, offset, limit int) ([]types.RiskRating, int64, error) {
	var ratings []types.RiskRating
	var total int64

	db := r.db.WithContext(ctx).Model(&types.RiskRating{}).Where("risk_level = ?", level)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("score DESC").Find(&ratings).Error; err != nil {
		return nil, 0, err
	}

	return ratings, total, nil
}

// GormContractRepository implements ContractRepository using GORM
type GormContractRepository struct {
	db *gorm.DB
}

// NewGormContractRepository creates a new GORM contract repository
func NewGormContractRepository(db *gorm.DB) *GormContractRepository {
	return &GormContractRepository{db: db}
}

// Create creates a new contract
func (r *GormContractRepository) Create(ctx context.Context, contract *types.Contract) error {
	return r.db.WithContext(ctx).Create(contract).Error
}

// GetByID retrieves a contract by ID
func (r *GormContractRepository) GetByID(ctx context.Context, id string) (*types.Contract, error) {
	var contract types.Contract
	err := r.db.WithContext(ctx).First(&contract, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

// GetByInvestment retrieves contract by investment
func (r *GormContractRepository) GetByInvestment(ctx context.Context, investmentID string) (*types.Contract, error) {
	var contract types.Contract
	err := r.db.WithContext(ctx).Where("investment_id = ?", investmentID).First(&contract).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

// GetByInvestor retrieves contracts by investor
func (r *GormContractRepository) GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.Contract, int64, error) {
	var contracts []types.Contract
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Contract{}).Where("investor_id = ?", investorID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// GetByProject retrieves contracts by project
func (r *GormContractRepository) GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Contract, int64, error) {
	var contracts []types.Contract
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Contract{}).Where("project_id = ?", projectID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// Update updates a contract
func (r *GormContractRepository) Update(ctx context.Context, contract *types.Contract) error {
	return r.db.WithContext(ctx).Save(contract).Error
}

// UpdateStatus updates contract status
func (r *GormContractRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).Model(&types.Contract{}).Where("id = ?", id).Update("status", status).Error
}

// Delete deletes a contract
func (r *GormContractRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Contract{}, "id = ?", id).Error
}
