// Package repository provides data access for ecommerce module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gorm.io/gorm"
)

// MerchantRepository defines the interface for merchant data access
type MerchantRepository interface {
	// Merchant CRUD
	Create(ctx context.Context, merchant *models.Merchant) error
	GetByID(ctx context.Context, id string) (*models.Merchant, error)
	GetByUserID(ctx context.Context, userID string) (*models.Merchant, error)
	GetBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	Update(ctx context.Context, merchant *models.Merchant) error

	// Merchant listing
	List(ctx context.Context, status models.MerchantStatus, page, pageSize int) ([]models.Merchant, int64, error)

	// Status management
	UpdateStatus(ctx context.Context, merchantID string, status models.MerchantStatus, note string) error

	// Statistics
	UpdateStatistics(ctx context.Context, merchantID string, orderCount, revenue int64) error

	// Settlement
	CreateSettlement(ctx context.Context, settlement *models.Settlement) error
	GetSettlementByID(ctx context.Context, id string) (*models.Settlement, error)
	ListSettlements(ctx context.Context, merchantID string, page, pageSize int) ([]models.Settlement, int64, error)
	UpdateSettlementStatus(ctx context.Context, settlementID string, status models.SettlementStatus) error

	// Documents
	CreateDocument(ctx context.Context, doc *models.MerchantDocument) error
	ListDocuments(ctx context.Context, merchantID string) ([]models.MerchantDocument, error)
}

// merchantRepository implements MerchantRepository
type merchantRepository struct {
	db *gorm.DB
}

// NewMerchantRepository creates a new merchant repository
func NewMerchantRepository(db *gorm.DB) MerchantRepository {
	return &merchantRepository{db: db}
}

// Create creates a new merchant
func (r *merchantRepository) Create(ctx context.Context, merchant *models.Merchant) error {
	return r.db.WithContext(ctx).Create(merchant).Error
}

// GetByID gets merchant by ID
func (r *merchantRepository) GetByID(ctx context.Context, id string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).First(&merchant, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &merchant, nil
}

// GetByUserID gets merchant by user ID
func (r *merchantRepository) GetByUserID(ctx context.Context, userID string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).First(&merchant, "user_id = ?", userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &merchant, nil
}

// GetBySlug gets merchant by slug
func (r *merchantRepository) GetBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).First(&merchant, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &merchant, nil
}

// Update updates a merchant
func (r *merchantRepository) Update(ctx context.Context, merchant *models.Merchant) error {
	return r.db.WithContext(ctx).Save(merchant).Error
}

// List lists merchants
func (r *merchantRepository) List(ctx context.Context, status models.MerchantStatus, page, pageSize int) ([]models.Merchant, int64, error) {
	var merchants []models.Merchant
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Merchant{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&merchants).Error
	if err != nil {
		return nil, 0, err
	}

	return merchants, total, nil
}

// UpdateStatus updates merchant status
func (r *merchantRepository) UpdateStatus(ctx context.Context, merchantID string, status models.MerchantStatus, note string) error {
	updates := map[string]interface{}{
		"status":      status,
		"status_note": note,
	}
	if status == models.MerchantStatusApproved {
		updates["approved_at"] = gorm.Expr("NOW()")
	}
	return r.db.WithContext(ctx).
		Model(&models.Merchant{}).
		Where("id = ?", merchantID).
		Updates(updates).Error
}

// UpdateStatistics updates merchant statistics
func (r *merchantRepository) UpdateStatistics(ctx context.Context, merchantID string, orderCount, revenue int64) error {
	return r.db.WithContext(ctx).
		Model(&models.Merchant{}).
		Where("id = ?", merchantID).
		Updates(map[string]interface{}{
			"order_count":   gorm.Expr("order_count + ?", orderCount),
			"total_revenue": gorm.Expr("total_revenue + ?", revenue),
		}).Error
}

// CreateSettlement creates a settlement
func (r *merchantRepository) CreateSettlement(ctx context.Context, settlement *models.Settlement) error {
	return r.db.WithContext(ctx).Create(settlement).Error
}

// GetSettlementByID gets settlement by ID
func (r *merchantRepository) GetSettlementByID(ctx context.Context, id string) (*models.Settlement, error) {
	var settlement models.Settlement
	err := r.db.WithContext(ctx).First(&settlement, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &settlement, nil
}

// ListSettlements lists settlements
func (r *merchantRepository) ListSettlements(ctx context.Context, merchantID string, page, pageSize int) ([]models.Settlement, int64, error) {
	var settlements []models.Settlement
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Settlement{}).Where("merchant_id = ?", merchantID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&settlements).Error
	if err != nil {
		return nil, 0, err
	}

	return settlements, total, nil
}

// UpdateSettlementStatus updates settlement status
func (r *merchantRepository) UpdateSettlementStatus(ctx context.Context, settlementID string, status models.SettlementStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.Settlement{}).
		Where("id = ?", settlementID).
		Update("status", status).Error
}

// CreateDocument creates a merchant document
func (r *merchantRepository) CreateDocument(ctx context.Context, doc *models.MerchantDocument) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

// ListDocuments lists merchant documents
func (r *merchantRepository) ListDocuments(ctx context.Context, merchantID string) ([]models.MerchantDocument, error) {
	var docs []models.MerchantDocument
	err := r.db.WithContext(ctx).
		Where("merchant_id = ?", merchantID).
		Find(&docs).Error
	return docs, err
}
