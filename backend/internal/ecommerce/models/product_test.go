package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewProduct(t *testing.T) {
	product, err := NewProduct("Test Product", "Test Description", "merchant-123", 1000)
	assert.NoError(t, err)
	assert.NotEmpty(t, product.ID)
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "merchant-123", product.MerchantID)
	assert.Equal(t, int64(1000), product.BasePrice)
	assert.Equal(t, ProductStatusDraft, product.Status)
}

func TestProductValidate(t *testing.T) {
	product, _ := NewProduct("Test", "Desc", "merchant-123", 1000)
	assert.NoError(t, product.Validate())

	product.Name = ""
	assert.Error(t, product.Validate())

	product.Name = "Test"
	product.MerchantID = ""
	assert.Error(t, product.Validate())

	product.MerchantID = "merchant-123"
	product.BasePrice = -1
	assert.Error(t, product.Validate())
}

func TestProductSKU(t *testing.T) {
	sku, err := NewProductSKU("product-123", "SKU-001", "Red-Large", 1000, 50)
	assert.NoError(t, err)
	assert.NotEmpty(t, sku.ID)
	assert.Equal(t, "product-123", sku.ProductID)
	assert.Equal(t, "SKU-001", sku.SKUCode)
	assert.Equal(t, int64(1000), sku.Price)
	assert.Equal(t, 50, sku.Stock)
}

func TestProductCategory(t *testing.T) {
	cat, err := NewCategory("Electronics", "electronics", "")
	assert.NoError(t, err)
	assert.NotEmpty(t, cat.ID)
	assert.Equal(t, "Electronics", cat.Name)
	assert.Equal(t, "electronics", cat.Slug)
}

func TestProductUpdateStock(t *testing.T) {
	sku, _ := NewProductSKU("product-123", "SKU-001", "Red-Large", 1000, 50)

	err := sku.ReserveStock(10)
	assert.NoError(t, err)
	assert.Equal(t, 40, sku.AvailableStock)
	assert.Equal(t, 10, sku.ReservedStock)

	err = sku.ReserveStock(50)
	assert.Error(t, err)
}

func TestProductReleaseStock(t *testing.T) {
	sku, _ := NewProductSKU("product-123", "SKU-001", "Red-Large", 1000, 50)
	sku.ReserveStock(10)

	err := sku.ReleaseStock(5)
	assert.NoError(t, err)
	assert.Equal(t, 45, sku.AvailableStock)
	assert.Equal(t, 5, sku.ReservedStock)

	// Try to release more than reserved
	err = sku.ReleaseStock(10)
	assert.Error(t, err)
}

func TestProductConfirmStock(t *testing.T) {
	sku, _ := NewProductSKU("product-123", "SKU-001", "Red-Large", 1000, 50)
	sku.ReserveStock(10)

	err := sku.ConfirmStock(10)
	assert.NoError(t, err)
	assert.Equal(t, 0, sku.ReservedStock)
	assert.Equal(t, 40, sku.Stock)
}

func TestProductIsActive(t *testing.T) {
	product, _ := NewProduct("Test", "Desc", "merchant-123", 1000)
	assert.False(t, product.IsActive())

	product.Status = ProductStatusActive
	assert.True(t, product.IsActive())
}

func TestProductCanBeSold(t *testing.T) {
	product, _ := NewProduct("Test", "Desc", "merchant-123", 1000)
	product.Status = ProductStatusActive
	assert.True(t, product.CanBeSold())

	product.Status = ProductStatusDraft
	assert.False(t, product.CanBeSold())

	product.Status = ProductStatusActive
	product.HasSKU = true
	product.TotalStock = 0
	assert.False(t, product.CanBeSold())
}

func TestProductUpdateRating(t *testing.T) {
	product, _ := NewProduct("Test", "Desc", "merchant-123", 1000)

	product.UpdateRating(5)
	assert.Equal(t, 1, product.ReviewCount)
	assert.Equal(t, 5.0, product.Rating)

	product.UpdateRating(3)
	assert.Equal(t, 2, product.ReviewCount)
	assert.Equal(t, 4.0, product.Rating)
}

func TestGenerateSlug(t *testing.T) {
	slug := generateSlug("Test Product Name")
	assert.Contains(t, slug, "test-product-name")
	assert.True(t, len(slug) > len("test-product-name"))
}

func TestNewProductWithEmptyName(t *testing.T) {
	_, err := NewProduct("", "Description", "merchant-123", 1000)
	assert.Error(t, err)
}

func TestNewProductWithEmptyMerchantID(t *testing.T) {
	_, err := NewProduct("Test", "Description", "", 1000)
	assert.Error(t, err)
}

func TestNewProductSKUWithEmptyProductID(t *testing.T) {
	_, err := NewProductSKU("", "SKU-001", "Red", 1000, 50)
	assert.Error(t, err)
}

func TestNewCategoryWithEmptyName(t *testing.T) {
	_, err := NewCategory("", "slug", "")
	assert.Error(t, err)
}

func TestReserveStockWithInvalidQuantity(t *testing.T) {
	sku, _ := NewProductSKU("product-123", "SKU-001", "Red", 1000, 50)

	err := sku.ReserveStock(0)
	assert.Error(t, err)

	err = sku.ReserveStock(-1)
	assert.Error(t, err)
}

func TestProductBeforeCreate(t *testing.T) {
	product := &Product{
		Name:       "Test",
		MerchantID: "merchant-123",
		BasePrice:  1000,
	}

	err := product.BeforeCreate(nil)
	assert.NoError(t, err)
	assert.NotEmpty(t, product.ID)
	assert.NotEmpty(t, product.Slug)

	// Verify ID is valid UUID
	_, err = uuid.Parse(product.ID)
	assert.NoError(t, err)
}
