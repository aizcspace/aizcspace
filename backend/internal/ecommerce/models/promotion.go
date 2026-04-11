// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CouponStatus represents coupon status
type CouponStatus string

const (
	CouponStatusActive   CouponStatus = "active"
	CouponStatusInactive CouponStatus = "inactive"
	CouponStatusExpired  CouponStatus = "expired"
	CouponStatusDepleted CouponStatus = "depleted"
)

// Coupon represents a coupon
type Coupon struct {
	ID         string       `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID string       `json:"merchant_id" gorm:"index"`
	Code       string       `json:"code" gorm:"uniqueIndex;not null"`

	// Coupon details
	Type           string `json:"type" gorm:"not null"` // percentage, fixed
	Value          int    `json:"value"`                // percentage value (1-100) or fixed amount
	DiscountAmount int64  `json:"discount_amount"`      // fixed amount

	// Limits
	MinOrderAmount int64 `json:"min_order_amount" gorm:"default:0"`
	MaxDiscount    int64 `json:"max_discount" gorm:"default:0"` // 0 = no limit

	// Quantity
	TotalQuantity int `json:"total_quantity" gorm:"not null"`
	UsedQuantity  int `json:"used_quantity" gorm:"default:0"`
	PerUserLimit  int `json:"per_user_limit" gorm:"default:1"`

	// Time
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`

	// Status
	Status CouponStatus `json:"status" gorm:"default:active;index"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (Coupon) TableName() string {
	return "ecommerce_coupons"
}

// NewCoupon creates a new coupon
func NewCoupon(code, couponType string, value int, minOrder int64, quantity int, startAt, endAt time.Time) (*Coupon, error) {
	if code == "" {
		return nil, errors.New("coupon code is required")
	}
	if couponType != "percentage" && couponType != "fixed" {
		return nil, errors.New("invalid coupon type")
	}
	if couponType == "percentage" && (value <= 0 || value > 100) {
		return nil, errors.New("percentage must be between 1 and 100")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}
	if endAt.Before(startAt) {
		return nil, errors.New("end time must be after start time")
	}

	now := time.Now()
	coupon := &Coupon{
		ID:             uuid.New().String(),
		Code:           code,
		Type:           couponType,
		Value:          value,
		MinOrderAmount: minOrder,
		TotalQuantity:  quantity,
		StartAt:        startAt,
		EndAt:          endAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Set initial status
	if now.Before(startAt) {
		coupon.Status = CouponStatusInactive
	} else {
		coupon.Status = CouponStatusActive
	}

	return coupon, nil
}

// CanUse checks if coupon can be used
func (c *Coupon) CanUse(orderAmount int64) (bool, error) {
	now := time.Now()

	if c.Status != CouponStatusActive {
		return false, errors.New("coupon is not active")
	}

	if now.Before(c.StartAt) {
		return false, errors.New("coupon not yet valid")
	}

	if now.After(c.EndAt) {
		return false, errors.New("coupon expired")
	}

	if c.UsedQuantity >= c.TotalQuantity {
		return false, errors.New("coupon depleted")
	}

	if orderAmount < c.MinOrderAmount {
		return false, errors.New("order amount below minimum")
	}

	return true, nil
}

// CalculateDiscount calculates discount amount
func (c *Coupon) CalculateDiscount(orderAmount int64) int64 {
	var discount int64

	switch c.Type {
	case "percentage":
		discount = orderAmount * int64(c.Value) / 100
		if c.MaxDiscount > 0 && discount > c.MaxDiscount {
			discount = c.MaxDiscount
		}
	case "fixed":
		discount = c.DiscountAmount
		if discount > orderAmount {
			discount = orderAmount
		}
	}

	return discount
}

// Use marks coupon as used
func (c *Coupon) Use() error {
	if c.UsedQuantity >= c.TotalQuantity {
		return errors.New("coupon depleted")
	}
	c.UsedQuantity++
	if c.UsedQuantity >= c.TotalQuantity {
		c.Status = CouponStatusDepleted
	}
	c.UpdatedAt = time.Now()
	return nil
}

// CouponUsage represents coupon usage record
type CouponUsage struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid"`
	CouponID  string    `json:"coupon_id" gorm:"index;not null"`
	UserID    string    `json:"user_id" gorm:"index;not null"`
	OrderID   string    `json:"order_id" gorm:"index;not null"`
	Discount  int64     `json:"discount"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (CouponUsage) TableName() string {
	return "ecommerce_coupon_usages"
}

// FlashSaleStatus represents flash sale status
type FlashSaleStatus string

const (
	FlashSaleStatusUpcoming FlashSaleStatus = "upcoming"
	FlashSaleStatusActive   FlashSaleStatus = "active"
	FlashSaleStatusEnded    FlashSaleStatus = "ended"
	FlashSaleStatusSoldOut  FlashSaleStatus = "sold_out"
)

// FlashSale represents a flash sale
type FlashSale struct {
	ID         string          `json:"id" gorm:"primaryKey;type:uuid"`
	ProductID  string          `json:"product_id" gorm:"index;not null"`
	MerchantID string          `json:"merchant_id" gorm:"index"`

	// Pricing
	OriginalPrice int64 `json:"original_price" gorm:"not null"`
	SalePrice     int64 `json:"sale_price" gorm:"not null"`

	// Stock
	TotalStock int `json:"total_stock" gorm:"not null"`
	SoldStock  int `json:"sold_stock" gorm:"default:0"`

	// Time
	StartAt time.Time `json:"start_at" gorm:"not null"`
	EndAt   time.Time `json:"end_at" gorm:"not null"`

	// Status
	Status FlashSaleStatus `json:"status" gorm:"default:upcoming;index"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (FlashSale) TableName() string {
	return "ecommerce_flash_sales"
}

// NewFlashSale creates a new flash sale
func NewFlashSale(productID string, salePrice int64, stock int, startAt, endAt time.Time) (*FlashSale, error) {
	if productID == "" {
		return nil, errors.New("product ID is required")
	}
	if salePrice <= 0 {
		return nil, errors.New("sale price must be positive")
	}
	if stock <= 0 {
		return nil, errors.New("stock must be positive")
	}
	if endAt.Before(startAt) {
		return nil, errors.New("end time must be after start time")
	}

	now := time.Now()
	sale := &FlashSale{
		ID:         uuid.New().String(),
		ProductID:  productID,
		SalePrice:  salePrice,
		TotalStock: stock,
		StartAt:    startAt,
		EndAt:      endAt,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Set initial status
	if now.Before(startAt) {
		sale.Status = FlashSaleStatusUpcoming
	} else if now.After(endAt) {
		sale.Status = FlashSaleStatusEnded
	} else {
		sale.Status = FlashSaleStatusActive
	}

	return sale, nil
}

// IsActive checks if flash sale is active
func (s *FlashSale) IsActive() bool {
	now := time.Now()
	return s.Status == FlashSaleStatusActive &&
		now.After(s.StartAt) &&
		now.Before(s.EndAt) &&
		s.SoldStock < s.TotalStock
}

// ReserveStock reserves stock for purchase
func (s *FlashSale) ReserveStock(quantity int) error {
	if !s.IsActive() {
		return errors.New("flash sale is not active")
	}
	if s.SoldStock+quantity > s.TotalStock {
		return errors.New("insufficient stock")
	}
	s.SoldStock += quantity
	if s.SoldStock >= s.TotalStock {
		s.Status = FlashSaleStatusSoldOut
	}
	s.UpdatedAt = time.Now()
	return nil
}

// DiscountActivity represents a discount activity (e.g., buy X get Y off)
type DiscountActivity struct {
	ID              string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID      string    `json:"merchant_id" gorm:"index"`
	Name            string    `json:"name" gorm:"not null"`

	// Rule
	Type            string    `json:"type" gorm:"not null"` // full_reduction (满减), full_gift (满赠)
	MinAmount       int64     `json:"min_amount"`           // Minimum order amount
	Discount        int64     `json:"discount"`             // Discount amount
	GiftProductID   string    `json:"gift_product_id"`      // For full_gift

	// Time
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`

	// Status
	Status          string    `json:"status" gorm:"default:'active'"`

	// Timestamps
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName returns the table name
func (DiscountActivity) TableName() string {
	return "ecommerce_discount_activities"
}
