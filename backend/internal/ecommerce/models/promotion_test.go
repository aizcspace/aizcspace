package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewCoupon(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(24 * time.Hour)

	coupon, err := NewCoupon("SAVE10", "percentage", 10, 1000, 100, startAt, endAt)
	assert.NoError(t, err)
	assert.NotEmpty(t, coupon.ID)
	assert.Equal(t, "SAVE10", coupon.Code)
	assert.Equal(t, "percentage", coupon.Type)
	assert.Equal(t, 10, coupon.Value)
	assert.Equal(t, int64(1000), coupon.MinOrderAmount)
	assert.Equal(t, 100, coupon.TotalQuantity)
	assert.Equal(t, CouponStatusActive, coupon.Status)
}

func TestCouponValidation(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(24 * time.Hour)

	// Missing code
	_, err := NewCoupon("", "percentage", 10, 1000, 100, startAt, endAt)
	assert.Error(t, err)

	// Invalid percentage
	_, err = NewCoupon("SAVE10", "percentage", 101, 1000, 100, startAt, endAt)
	assert.Error(t, err)

	// Invalid type
	_, err = NewCoupon("SAVE10", "invalid", 10, 1000, 100, startAt, endAt)
	assert.Error(t, err)

	// Invalid quantity
	_, err = NewCoupon("SAVE10", "percentage", 10, 1000, 0, startAt, endAt)
	assert.Error(t, err)

	// Invalid time range
	_, err = NewCoupon("SAVE10", "percentage", 10, 1000, 100, endAt, startAt)
	assert.Error(t, err)
}

func TestCouponCanUse(t *testing.T) {
	startAt := time.Now().Add(-1 * time.Hour)
	endAt := startAt.Add(24 * time.Hour)

	coupon, _ := NewCoupon("SAVE10", "percentage", 10, 1000, 100, startAt, endAt)

	// Valid usage
	canUse, err := coupon.CanUse(2000)
	assert.NoError(t, err)
	assert.True(t, canUse)

	// Below minimum order
	canUse, err = coupon.CanUse(500)
	assert.Error(t, err)
	assert.False(t, canUse)
}

func TestCalculateDiscount(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(24 * time.Hour)

	// Percentage discount
	coupon, _ := NewCoupon("SAVE10", "percentage", 10, 0, 100, startAt, endAt)
	discount := coupon.CalculateDiscount(1000)
	assert.Equal(t, int64(100), discount)

	// Fixed amount discount
	coupon, _ = NewCoupon("SAVE50", "fixed", 0, 0, 100, startAt, endAt)
	coupon.DiscountAmount = 500
	discount = coupon.CalculateDiscount(1000)
	assert.Equal(t, int64(500), discount)

	// Fixed discount cannot exceed order amount
	discount = coupon.CalculateDiscount(300)
	assert.Equal(t, int64(300), discount)
}

func TestCouponUse(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(24 * time.Hour)

	coupon, _ := NewCoupon("SAVE10", "percentage", 10, 0, 2, startAt, endAt)

	err := coupon.Use()
	assert.NoError(t, err)
	assert.Equal(t, 1, coupon.UsedQuantity)

	err = coupon.Use()
	assert.NoError(t, err)
	assert.Equal(t, 2, coupon.UsedQuantity)
	assert.Equal(t, CouponStatusDepleted, coupon.Status)

	// Cannot use depleted coupon
	err = coupon.Use()
	assert.Error(t, err)
}

func TestNewFlashSale(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(1 * time.Hour)

	sale, err := NewFlashSale("product-123", 500, 1000, startAt, endAt)
	assert.NoError(t, err)
	assert.NotEmpty(t, sale.ID)
	assert.Equal(t, "product-123", sale.ProductID)
	assert.Equal(t, int64(500), sale.SalePrice)
	assert.Equal(t, 1000, sale.TotalStock)
	assert.Equal(t, FlashSaleStatusActive, sale.Status)
}

func TestFlashSaleIsActive(t *testing.T) {
	startAt := time.Now().Add(-1 * time.Hour)
	endAt := startAt.Add(2 * time.Hour)

	sale, _ := NewFlashSale("product-123", 500, 1000, startAt, endAt)
	assert.True(t, sale.IsActive())

	// Sold out
	sale.SoldStock = 1000
	assert.False(t, sale.IsActive())
}

func TestFlashSaleReserveStock(t *testing.T) {
	startAt := time.Now().Add(-1 * time.Hour)
	endAt := startAt.Add(2 * time.Hour)

	sale, _ := NewFlashSale("product-123", 500, 100, startAt, endAt)

	err := sale.ReserveStock(10)
	assert.NoError(t, err)
	assert.Equal(t, 10, sale.SoldStock)

	// Reserve more than available
	err = sale.ReserveStock(100)
	assert.Error(t, err)

	// Reserve all remaining
	err = sale.ReserveStock(90)
	assert.NoError(t, err)
	assert.Equal(t, FlashSaleStatusSoldOut, sale.Status)
}

func TestNewFlashSaleValidation(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(1 * time.Hour)

	// Empty product ID
	_, err := NewFlashSale("", 500, 100, startAt, endAt)
	assert.Error(t, err)

	// Invalid price
	_, err = NewFlashSale("product-123", 0, 100, startAt, endAt)
	assert.Error(t, err)

	// Invalid stock
	_, err = NewFlashSale("product-123", 500, 0, startAt, endAt)
	assert.Error(t, err)

	// Invalid time range
	_, err = NewFlashSale("product-123", 500, 100, endAt, startAt)
	assert.Error(t, err)
}

func TestNewCouponInactive(t *testing.T) {
	startAt := time.Now().Add(1 * time.Hour)
	endAt := startAt.Add(24 * time.Hour)

	coupon, _ := NewCoupon("SAVE10", "percentage", 10, 0, 100, startAt, endAt)
	assert.Equal(t, CouponStatusInactive, coupon.Status)
}

func TestNewFlashSaleUpcoming(t *testing.T) {
	startAt := time.Now().Add(1 * time.Hour)
	endAt := startAt.Add(1 * time.Hour)

	sale, _ := NewFlashSale("product-123", 500, 100, startAt, endAt)
	assert.Equal(t, FlashSaleStatusUpcoming, sale.Status)
}

func TestNewFlashSaleEnded(t *testing.T) {
	startAt := time.Now().Add(-2 * time.Hour)
	endAt := startAt.Add(1 * time.Hour)

	sale, _ := NewFlashSale("product-123", 500, 100, startAt, endAt)
	assert.Equal(t, FlashSaleStatusEnded, sale.Status)
}

func TestCouponMaxDiscount(t *testing.T) {
	startAt := time.Now()
	endAt := startAt.Add(24 * time.Hour)

	coupon, _ := NewCoupon("SAVE50", "percentage", 50, 0, 100, startAt, endAt)
	coupon.MaxDiscount = 300

	discount := coupon.CalculateDiscount(1000)
	assert.Equal(t, int64(300), discount) // Capped at max discount
}
