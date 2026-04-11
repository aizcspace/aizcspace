// Package service provides business logic for ecommerce module
package service

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
)

// PromotionService defines the interface for promotion business logic
type PromotionService interface {
	// Coupon operations
	CreateCoupon(ctx context.Context, req CreateCouponRequest) (*models.Coupon, error)
	GetCoupon(ctx context.Context, id string) (*models.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error)
	UpdateCoupon(ctx context.Context, id string, req UpdateCouponRequest) (*models.Coupon, error)
	DeleteCoupon(ctx context.Context, id string) error
	ListCoupons(ctx context.Context, merchantID string, page, pageSize int) ([]models.Coupon, int64, error)
	ValidateCoupon(ctx context.Context, code string, userID string, orderAmount int64) (*models.Coupon, int64, error)
	UseCoupon(ctx context.Context, couponID, userID, orderID string, orderAmount int64) (int64, error)

	// Flash sale operations
	CreateFlashSale(ctx context.Context, req CreateFlashSaleRequest) (*models.FlashSale, error)
	GetFlashSale(ctx context.Context, id string) (*models.FlashSale, error)
	GetFlashSaleByProduct(ctx context.Context, productID string) (*models.FlashSale, error)
	UpdateFlashSale(ctx context.Context, id string, req UpdateFlashSaleRequest) (*models.FlashSale, error)
	DeleteFlashSale(ctx context.Context, id string) error
	ListFlashSales(ctx context.Context, status models.FlashSaleStatus, page, pageSize int) ([]models.FlashSale, int64, error)
	ListActiveFlashSales(ctx context.Context, page, pageSize int) ([]models.FlashSale, int64, error)
	ReserveFlashSaleStock(ctx context.Context, productID string, quantity int) error
}

// CreateCouponRequest represents create coupon request
type CreateCouponRequest struct {
	MerchantID     string    `json:"merchant_id"`
	Code           string    `json:"code" binding:"required"`
	Type           string    `json:"type" binding:"required,oneof=percentage fixed"`
	Value          int       `json:"value"`          // For percentage: 1-100, for fixed: amount
	DiscountAmount int64     `json:"discount_amount"` // For fixed type
	MinOrderAmount int64     `json:"min_order_amount"`
	MaxDiscount    int64     `json:"max_discount"`
	TotalQuantity  int       `json:"total_quantity" binding:"required,min=1"`
	PerUserLimit   int       `json:"per_user_limit" binding:"min=1"`
	StartAt        time.Time `json:"start_at" binding:"required"`
	EndAt          time.Time `json:"end_at" binding:"required"`
}

// UpdateCouponRequest represents update coupon request
type UpdateCouponRequest struct {
	MinOrderAmount int64     `json:"min_order_amount"`
	MaxDiscount    int64     `json:"max_discount"`
	TotalQuantity  int       `json:"total_quantity"`
	PerUserLimit   int       `json:"per_user_limit"`
	StartAt        time.Time `json:"start_at"`
	EndAt          time.Time `json:"end_at"`
	Status         string    `json:"status"`
}

// CreateFlashSaleRequest represents create flash sale request
type CreateFlashSaleRequest struct {
	ProductID     string    `json:"product_id" binding:"required"`
	MerchantID    string    `json:"merchant_id"`
	OriginalPrice int64     `json:"original_price" binding:"required,min=1"`
	SalePrice     int64     `json:"sale_price" binding:"required,min=1"`
	TotalStock    int       `json:"total_stock" binding:"required,min=1"`
	StartAt       time.Time `json:"start_at" binding:"required"`
	EndAt         time.Time `json:"end_at" binding:"required"`
}

// UpdateFlashSaleRequest represents update flash sale request
type UpdateFlashSaleRequest struct {
	SalePrice  int64     `json:"sale_price"`
	TotalStock int       `json:"total_stock"`
	StartAt    time.Time `json:"start_at"`
	EndAt      time.Time `json:"end_at"`
}

// promotionService implements PromotionService
type promotionService struct {
	repo repository.PromotionRepository
}

// NewPromotionService creates a new promotion service
func NewPromotionService(repo repository.PromotionRepository) PromotionService {
	return &promotionService{repo: repo}
}

// CreateCoupon creates a new coupon
func (s *promotionService) CreateCoupon(ctx context.Context, req CreateCouponRequest) (*models.Coupon, error) {
	var value int
	var discountAmount int64

	if req.Type == "percentage" {
		value = req.Value
	} else {
		discountAmount = req.DiscountAmount
	}

	coupon, err := models.NewCoupon(req.Code, req.Type, value, req.MinOrderAmount, req.TotalQuantity, req.StartAt, req.EndAt)
	if err != nil {
		return nil, err
	}

	coupon.MerchantID = req.MerchantID
	coupon.DiscountAmount = discountAmount
	coupon.MaxDiscount = req.MaxDiscount
	coupon.PerUserLimit = req.PerUserLimit

	if err := s.repo.CreateCoupon(ctx, coupon); err != nil {
		return nil, err
	}

	return coupon, nil
}

// GetCoupon gets coupon by ID
func (s *promotionService) GetCoupon(ctx context.Context, id string) (*models.Coupon, error) {
	return s.repo.GetCouponByID(ctx, id)
}

// GetCouponByCode gets coupon by code
func (s *promotionService) GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error) {
	return s.repo.GetCouponByCode(ctx, code)
}

// UpdateCoupon updates a coupon
func (s *promotionService) UpdateCoupon(ctx context.Context, id string, req UpdateCouponRequest) (*models.Coupon, error) {
	coupon, err := s.repo.GetCouponByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, errors.New("coupon not found")
	}

	if req.MinOrderAmount > 0 {
		coupon.MinOrderAmount = req.MinOrderAmount
	}
	if req.MaxDiscount > 0 {
		coupon.MaxDiscount = req.MaxDiscount
	}
	if req.TotalQuantity > 0 {
		coupon.TotalQuantity = req.TotalQuantity
	}
	if req.PerUserLimit > 0 {
		coupon.PerUserLimit = req.PerUserLimit
	}
	if !req.StartAt.IsZero() {
		coupon.StartAt = req.StartAt
	}
	if !req.EndAt.IsZero() {
		coupon.EndAt = req.EndAt
	}
	if req.Status != "" {
		coupon.Status = models.CouponStatus(req.Status)
	}

	if err := s.repo.UpdateCoupon(ctx, coupon); err != nil {
		return nil, err
	}

	return coupon, nil
}

// DeleteCoupon deletes a coupon
func (s *promotionService) DeleteCoupon(ctx context.Context, id string) error {
	// Soft delete by setting status to inactive
	coupon, err := s.repo.GetCouponByID(ctx, id)
	if err != nil {
		return err
	}
	if coupon == nil {
		return errors.New("coupon not found")
	}

	coupon.Status = models.CouponStatusInactive
	return s.repo.UpdateCoupon(ctx, coupon)
}

// ListCoupons lists coupons
func (s *promotionService) ListCoupons(ctx context.Context, merchantID string, page, pageSize int) ([]models.Coupon, int64, error) {
	return s.repo.ListCoupons(ctx, merchantID, page, pageSize)
}

// ValidateCoupon validates a coupon
func (s *promotionService) ValidateCoupon(ctx context.Context, code string, userID string, orderAmount int64) (*models.Coupon, int64, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, code)
	if err != nil {
		return nil, 0, err
	}
	if coupon == nil {
		return nil, 0, errors.New("coupon not found")
	}

	// Check if user has exceeded usage limit
	usageCount, err := s.repo.GetCouponUsageCount(ctx, coupon.ID, userID)
	if err != nil {
		return nil, 0, err
	}
	if usageCount >= int64(coupon.PerUserLimit) {
		return nil, 0, errors.New("coupon usage limit exceeded for this user")
	}

	// Validate coupon can be used
	if _, err := coupon.CanUse(orderAmount); err != nil {
		return nil, 0, err
	}

	discount := coupon.CalculateDiscount(orderAmount)
	return coupon, discount, nil
}

// UseCoupon marks a coupon as used
func (s *promotionService) UseCoupon(ctx context.Context, couponID, userID, orderID string, orderAmount int64) (int64, error) {
	coupon, err := s.repo.GetCouponByID(ctx, couponID)
	if err != nil {
		return 0, err
	}
	if coupon == nil {
		return 0, errors.New("coupon not found")
	}

	// Validate
	if _, err := coupon.CanUse(orderAmount); err != nil {
		return 0, err
	}

	// Calculate discount
	discount := coupon.CalculateDiscount(orderAmount)

	// Mark coupon as used
	if err := coupon.Use(); err != nil {
		return 0, err
	}

	if err := s.repo.UpdateCoupon(ctx, coupon); err != nil {
		return 0, err
	}

	// Create usage record
	usage := &models.CouponUsage{
		CouponID: couponID,
		UserID:   userID,
		OrderID:  orderID,
		Discount: discount,
	}
	if err := s.repo.CreateCouponUsage(ctx, usage); err != nil {
		return 0, err
	}

	return discount, nil
}

// CreateFlashSale creates a new flash sale
func (s *promotionService) CreateFlashSale(ctx context.Context, req CreateFlashSaleRequest) (*models.FlashSale, error) {
	sale, err := models.NewFlashSale(req.ProductID, req.SalePrice, req.TotalStock, req.StartAt, req.EndAt)
	if err != nil {
		return nil, err
	}

	sale.MerchantID = req.MerchantID
	sale.OriginalPrice = req.OriginalPrice

	if err := s.repo.CreateFlashSale(ctx, sale); err != nil {
		return nil, err
	}

	return sale, nil
}

// GetFlashSale gets flash sale by ID
func (s *promotionService) GetFlashSale(ctx context.Context, id string) (*models.FlashSale, error) {
	return s.repo.GetFlashSaleByID(ctx, id)
}

// GetFlashSaleByProduct gets flash sale by product ID
func (s *promotionService) GetFlashSaleByProduct(ctx context.Context, productID string) (*models.FlashSale, error) {
	return s.repo.GetFlashSaleByProduct(ctx, productID)
}

// UpdateFlashSale updates a flash sale
func (s *promotionService) UpdateFlashSale(ctx context.Context, id string, req UpdateFlashSaleRequest) (*models.FlashSale, error) {
	sale, err := s.repo.GetFlashSaleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if sale == nil {
		return nil, errors.New("flash sale not found")
	}

	if req.SalePrice > 0 {
		sale.SalePrice = req.SalePrice
	}
	if req.TotalStock > 0 {
		sale.TotalStock = req.TotalStock
	}
	if !req.StartAt.IsZero() {
		sale.StartAt = req.StartAt
	}
	if !req.EndAt.IsZero() {
		sale.EndAt = req.EndAt
	}

	if err := s.repo.UpdateFlashSale(ctx, sale); err != nil {
		return nil, err
	}

	return sale, nil
}

// DeleteFlashSale deletes a flash sale
func (s *promotionService) DeleteFlashSale(ctx context.Context, id string) error {
	sale, err := s.repo.GetFlashSaleByID(ctx, id)
	if err != nil {
		return err
	}
	if sale == nil {
		return errors.New("flash sale not found")
	}

	sale.Status = models.FlashSaleStatusEnded
	return s.repo.UpdateFlashSale(ctx, sale)
}

// ListFlashSales lists flash sales
func (s *promotionService) ListFlashSales(ctx context.Context, status models.FlashSaleStatus, page, pageSize int) ([]models.FlashSale, int64, error) {
	return s.repo.ListFlashSales(ctx, status, page, pageSize)
}

// ListActiveFlashSales lists active flash sales
func (s *promotionService) ListActiveFlashSales(ctx context.Context, page, pageSize int) ([]models.FlashSale, int64, error) {
	return s.repo.ListActiveFlashSales(ctx, page, pageSize)
}

// ReserveFlashSaleStock reserves stock for a flash sale
func (s *promotionService) ReserveFlashSaleStock(ctx context.Context, productID string, quantity int) error {
	sale, err := s.repo.GetFlashSaleByProduct(ctx, productID)
	if err != nil {
		return err
	}
	if sale == nil {
		return errors.New("flash sale not found for this product")
	}

	if err := sale.ReserveStock(quantity); err != nil {
		return err
	}

	return s.repo.UpdateFlashSale(ctx, sale)
}
