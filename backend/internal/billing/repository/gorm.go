// Package repository provides GORM implementation for billing data access
package repository

import (
	"context"
	"errors"
	"fmt"

	"gaas-platform/backend/internal/billing/types"
	"gorm.io/gorm"
)

// GormBillingRepository implements BillingRepository with GORM
type GormBillingRepository struct {
	db *gorm.DB
}

// NewGormBillingRepository creates a new billing repository
func NewGormBillingRepository(db *gorm.DB) *GormBillingRepository {
	return &GormBillingRepository{db: db}
}

// CreateCharge creates a new charge
func (r *GormBillingRepository) CreateCharge(ctx context.Context, charge *types.Charge) error {
	return r.db.WithContext(ctx).Create(charge).Error
}

// GetCharge gets a charge by ID
func (r *GormBillingRepository) GetCharge(ctx context.Context, id string) (*types.Charge, error) {
	var charge types.Charge
	if err := r.db.WithContext(ctx).First(&charge, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &charge, nil
}

// UpdateCharge updates a charge
func (r *GormBillingRepository) UpdateCharge(ctx context.Context, charge *types.Charge) error {
	return r.db.WithContext(ctx).Save(charge).Error
}

// ListCharges lists charges for a user
func (r *GormBillingRepository) ListCharges(ctx context.Context, userID string, page, pageSize int) ([]*types.Charge, int64, error) {
	var charges []*types.Charge
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Charge{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&charges).Error; err != nil {
		return nil, 0, err
	}

	return charges, total, nil
}

// CreateWallet creates a new wallet
func (r *GormBillingRepository) CreateWallet(ctx context.Context, wallet *types.Wallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

// GetWallet gets wallet by user ID
func (r *GormBillingRepository) GetWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	var wallet types.Wallet
	if err := r.db.WithContext(ctx).First(&wallet, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wallet, nil
}

// UpdateWallet updates a wallet
func (r *GormBillingRepository) UpdateWallet(ctx context.Context, wallet *types.Wallet) error {
	return r.db.WithContext(ctx).Save(wallet).Error
}

// UpdateBalance updates wallet balance
func (r *GormBillingRepository) UpdateBalance(ctx context.Context, userID string, amount float64, currency string) error {
	wallet, err := r.GetWallet(ctx, userID)
	if err != nil {
		return err
	}
	if wallet == nil {
		return fmt.Errorf("wallet not found for user %s", userID)
	}

	switch currency {
	case "AIZC":
		wallet.AIZCBalance += amount
	case "AIT":
		wallet.AITBalance += amount
	default:
		return fmt.Errorf("unsupported currency: %s", currency)
	}

	return r.UpdateWallet(ctx, wallet)
}

// CreateTransaction creates a new transaction
func (r *GormBillingRepository) CreateTransaction(ctx context.Context, tx *types.Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// ListTransactions lists transactions for a user
func (r *GormBillingRepository) ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error) {
	var transactions []*types.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Transaction{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// GetPricingTier gets applicable pricing tier
func (r *GormBillingRepository) GetPricingTier(ctx context.Context, resourceType types.ResourceType, resourceID string, quantity float64) (*types.PricingTier, error) {
	var tier types.PricingTier
	query := r.db.WithContext(ctx).
		Where("resource_type = ?", resourceType).
		Where("min_quantity <= ?", quantity).
		Where("(max_quantity = -1 OR max_quantity >= ?)", quantity)

	if resourceID != "" {
		query = query.Where("resource_id = ? OR resource_id = ''", resourceID)
	} else {
		query = query.Where("is_default = ?", true)
	}

	if err := query.Order("unit_price ASC").First(&tier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tier, nil
}

// ListPricingTiers lists pricing tiers for a resource type
func (r *GormBillingRepository) ListPricingTiers(ctx context.Context, resourceType types.ResourceType) ([]*types.PricingTier, error) {
	var tiers []*types.PricingTier
	if err := r.db.WithContext(ctx).
		Where("resource_type = ?", resourceType).
		Order("min_quantity ASC").
		Find(&tiers).Error; err != nil {
		return nil, err
	}
	return tiers, nil
}

// CreateUsageRecord creates a usage record
func (r *GormBillingRepository) CreateUsageRecord(ctx context.Context, record *types.UsageRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetUnbilledUsage gets unbilled usage records
func (r *GormBillingRepository) GetUnbilledUsage(ctx context.Context, userID string, resourceType types.ResourceType) ([]*types.UsageRecord, error) {
	var records []*types.UsageRecord
	query := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("status = ?", "unbilled")

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// MarkUsageAsBilled marks usage records as billed
func (r *GormBillingRepository) MarkUsageAsBilled(ctx context.Context, recordIDs []string, chargeID string) error {
	return r.db.WithContext(ctx).
		Model(&types.UsageRecord{}).
		Where("id IN ?", recordIDs).
		Updates(map[string]interface{}{
			"status":    "billed",
			"charge_id": chargeID,
		}).Error
}
