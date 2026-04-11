// Package repository provides data access for ecommerce module
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/ecommerce/models"
	"gorm.io/gorm"
)

// PromotionRepository defines the interface for promotion data access
type PromotionRepository interface {
	// Coupon operations
	CreateCoupon(ctx context.Context, coupon *models.Coupon) error
	GetCouponByID(ctx context.Context, id string) (*models.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error)
	UpdateCoupon(ctx context.Context, coupon *models.Coupon) error
	ListCoupons(ctx context.Context, merchantID string, page, pageSize int) ([]models.Coupon, int64, error)

	// Coupon usage
	CreateCouponUsage(ctx context.Context, usage *models.CouponUsage) error
	GetCouponUsageCount(ctx context.Context, couponID, userID string) (int64, error)

	// Flash sale operations
	CreateFlashSale(ctx context.Context, sale *models.FlashSale) error
	GetFlashSaleByID(ctx context.Context, id string) (*models.FlashSale, error)
	GetFlashSaleByProduct(ctx context.Context, productID string) (*models.FlashSale, error)
	UpdateFlashSale(ctx context.Context, sale *models.FlashSale) error
	ListFlashSales(ctx context.Context, status models.FlashSaleStatus, page, pageSize int) ([]models.FlashSale, int64, error)
	ListActiveFlashSales(ctx context.Context, page, pageSize int) ([]models.FlashSale, int64, error)

	// Discount activity operations
	CreateDiscountActivity(ctx context.Context, activity *models.DiscountActivity) error
	ListDiscountActivities(ctx context.Context, merchantID string) ([]models.DiscountActivity, error)
}

// promotionRepository implements PromotionRepository
type promotionRepository struct {
	db *gorm.DB
}

// NewPromotionRepository creates a new promotion repository
func NewPromotionRepository(db *gorm.DB) PromotionRepository {
	return &promotionRepository{db: db}
}

// CreateCoupon creates a new coupon
func (r *promotionRepository) CreateCoupon(ctx context.Context, coupon *models.Coupon) error {
	return r.db.WithContext(ctx).Create(coupon).Error
}

// GetCouponByID gets coupon by ID
func (r *promotionRepository) GetCouponByID(ctx context.Context, id string) (*models.Coupon, error) {
	var coupon models.Coupon
	err := r.db.WithContext(ctx).First(&coupon, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &coupon, nil
}

// GetCouponByCode gets coupon by code
func (r *promotionRepository) GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error) {
	var coupon models.Coupon
	err := r.db.WithContext(ctx).First(&coupon, "code = ?", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &coupon, nil
}

// UpdateCoupon updates a coupon
func (r *promotionRepository) UpdateCoupon(ctx context.Context, coupon *models.Coupon) error {
	return r.db.WithContext(ctx).Save(coupon).Error
}

// ListCoupons lists coupons
func (r *promotionRepository) ListCoupons(ctx context.Context, merchantID string, page, pageSize int) ([]models.Coupon, int64, error) {
	var coupons []models.Coupon
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Coupon{})
	if merchantID != "" {
		query = query.Where("merchant_id = ?", merchantID)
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
		Limit(pageSize).Offset(offset).Find(&coupons).Error
	if err != nil {
		return nil, 0, err
	}

	return coupons, total, nil
}

// CreateCouponUsage creates a coupon usage record
func (r *promotionRepository) CreateCouponUsage(ctx context.Context, usage *models.CouponUsage) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

// GetCouponUsageCount gets coupon usage count for a user
func (r *promotionRepository) GetCouponUsageCount(ctx context.Context, couponID, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.CouponUsage{}).
		Where("coupon_id = ? AND user_id = ?", couponID, userID).
		Count(&count).Error
	return count, err
}

// CreateFlashSale creates a new flash sale
func (r *promotionRepository) CreateFlashSale(ctx context.Context, sale *models.FlashSale) error {
	return r.db.WithContext(ctx).Create(sale).Error
}

// GetFlashSaleByID gets flash sale by ID
func (r *promotionRepository) GetFlashSaleByID(ctx context.Context, id string) (*models.FlashSale, error) {
	var sale models.FlashSale
	err := r.db.WithContext(ctx).First(&sale, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sale, nil
}

// GetFlashSaleByProduct gets flash sale by product ID
func (r *promotionRepository) GetFlashSaleByProduct(ctx context.Context, productID string) (*models.FlashSale, error) {
	var sale models.FlashSale
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND status IN (?, ?)", productID, models.FlashSaleStatusUpcoming, models.FlashSaleStatusActive).
		First(&sale).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sale, nil
}

// UpdateFlashSale updates a flash sale
func (r *promotionRepository) UpdateFlashSale(ctx context.Context, sale *models.FlashSale) error {
	return r.db.WithContext(ctx).Save(sale).Error
}

// ListFlashSales lists flash sales
func (r *promotionRepository) ListFlashSales(ctx context.Context, status models.FlashSaleStatus, page, pageSize int) ([]models.FlashSale, int64, error) {
	var sales []models.FlashSale
	var total int64

	query := r.db.WithContext(ctx).Model(&models.FlashSale{})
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

	err := query.Order("start_at ASC").
		Limit(pageSize).Offset(offset).Find(&sales).Error
	if err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

// ListActiveFlashSales lists active flash sales
func (r *promotionRepository) ListActiveFlashSales(ctx context.Context, page, pageSize int) ([]models.FlashSale, int64, error) {
	var sales []models.FlashSale
	var total int64

	now := time.Now()
	query := r.db.WithContext(ctx).Model(&models.FlashSale{}).
		Where("status = ?", models.FlashSaleStatusActive).
		Where("start_at <= ? AND end_at >= ?", now, now)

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

	err := query.Order("start_at ASC").
		Limit(pageSize).Offset(offset).Find(&sales).Error
	if err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

// CreateDiscountActivity creates a discount activity
func (r *promotionRepository) CreateDiscountActivity(ctx context.Context, activity *models.DiscountActivity) error {
	return r.db.WithContext(ctx).Create(activity).Error
}

// ListDiscountActivities lists discount activities
func (r *promotionRepository) ListDiscountActivities(ctx context.Context, merchantID string) ([]models.DiscountActivity, error) {
	var activities []models.DiscountActivity
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("merchant_id = ?", merchantID).
		Where("status = ?", "active").
		Where("start_at <= ? AND end_at >= ?", now, now).
		Find(&activities).Error
	return activities, err
}
