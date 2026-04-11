// Package repository provides data access for ecommerce module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gorm.io/gorm"
)

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	// Product CRUD
	Create(ctx context.Context, product *models.Product) error
	GetByID(ctx context.Context, id string) (*models.Product, error)
	GetBySlug(ctx context.Context, slug string) (*models.Product, error)
	Update(ctx context.Context, product *models.Product) error
	Delete(ctx context.Context, id string) error

	// Product listing
	List(ctx context.Context, filter ProductFilter) ([]models.Product, int64, error)
	ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Product, int64, error)

	// SKU operations
	CreateSKU(ctx context.Context, sku *models.ProductSKU) error
	GetSKUByID(ctx context.Context, id string) (*models.ProductSKU, error)
	GetSKUByCode(ctx context.Context, skuCode string) (*models.ProductSKU, error)
	UpdateSKU(ctx context.Context, sku *models.ProductSKU) error
	DeleteSKU(ctx context.Context, id string) error
	ListSKUsByProduct(ctx context.Context, productID string) ([]models.ProductSKU, error)

	// Category operations
	CreateCategory(ctx context.Context, category *models.Category) error
	GetCategoryByID(ctx context.Context, id string) (*models.Category, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error)
	UpdateCategory(ctx context.Context, category *models.Category) error
	DeleteCategory(ctx context.Context, id string) error
	ListCategories(ctx context.Context, parentID string) ([]models.Category, error)

	// Stock operations
	UpdateStock(ctx context.Context, skuID string, delta int) error
	ReserveStock(ctx context.Context, skuID string, quantity int) error
	ReleaseStock(ctx context.Context, skuID string, quantity int) error

	// Search
	Search(ctx context.Context, query string, filter ProductFilter) ([]models.Product, int64, error)
}

// ProductFilter represents product filter options
type ProductFilter struct {
	MerchantID string
	CategoryID string
	Status     models.ProductStatus
	MinPrice   int64
	MaxPrice   int64
	Tags       []string
	SortBy     string
	SortOrder  string
	Page       int
	PageSize   int
}

// productRepository implements ProductRepository
type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create creates a new product
func (r *productRepository) Create(ctx context.Context, product *models.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// GetByID gets product by ID
func (r *productRepository) GetByID(ctx context.Context, id string) (*models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).
		Preload("SKUs").
		Preload("Category").
		First(&product, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// GetBySlug gets product by slug
func (r *productRepository) GetBySlug(ctx context.Context, slug string) (*models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).
		Preload("SKUs").
		Preload("Category").
		First(&product, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// Update updates a product
func (r *productRepository) Update(ctx context.Context, product *models.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// Delete deletes a product (soft delete)
func (r *productRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Product{}, "id = ?", id).Error
}

// List lists products with filter
func (r *productRepository) List(ctx context.Context, filter ProductFilter) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Product{})

	// Apply filters
	if filter.MerchantID != "" {
		query = query.Where("merchant_id = ?", filter.MerchantID)
	}
	if filter.CategoryID != "" {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.MinPrice > 0 {
		query = query.Where("base_price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("base_price <= ?", filter.MaxPrice)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := filter.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(sortBy + " " + sortOrder)

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Preload("SKUs").Preload("Category").
		Limit(pageSize).Offset(offset).Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// ListByMerchant lists products by merchant
func (r *productRepository) ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Product, int64, error) {
	filter := ProductFilter{
		MerchantID: merchantID,
		Page:       page,
		PageSize:   pageSize,
	}
	return r.List(ctx, filter)
}

// CreateSKU creates a new SKU
func (r *productRepository) CreateSKU(ctx context.Context, sku *models.ProductSKU) error {
	return r.db.WithContext(ctx).Create(sku).Error
}

// GetSKUByID gets SKU by ID
func (r *productRepository) GetSKUByID(ctx context.Context, id string) (*models.ProductSKU, error) {
	var sku models.ProductSKU
	err := r.db.WithContext(ctx).First(&sku, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

// GetSKUByCode gets SKU by code
func (r *productRepository) GetSKUByCode(ctx context.Context, skuCode string) (*models.ProductSKU, error) {
	var sku models.ProductSKU
	err := r.db.WithContext(ctx).First(&sku, "sku_code = ?", skuCode).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

// UpdateSKU updates a SKU
func (r *productRepository) UpdateSKU(ctx context.Context, sku *models.ProductSKU) error {
	return r.db.WithContext(ctx).Save(sku).Error
}

// DeleteSKU deletes a SKU
func (r *productRepository) DeleteSKU(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ProductSKU{}, "id = ?", id).Error
}

// ListSKUsByProduct lists SKUs by product
func (r *productRepository) ListSKUsByProduct(ctx context.Context, productID string) ([]models.ProductSKU, error) {
	var skus []models.ProductSKU
	err := r.db.WithContext(ctx).
		Where("product_id = ?", productID).
		Find(&skus).Error
	return skus, err
}

// CreateCategory creates a new category
func (r *productRepository) CreateCategory(ctx context.Context, category *models.Category) error {
	return r.db.WithContext(ctx).Create(category).Error
}

// GetCategoryByID gets category by ID
func (r *productRepository) GetCategoryByID(ctx context.Context, id string) (*models.Category, error) {
	var category models.Category
	err := r.db.WithContext(ctx).
		Preload("Children").
		First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// GetCategoryBySlug gets category by slug
func (r *productRepository) GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error) {
	var category models.Category
	err := r.db.WithContext(ctx).
		Preload("Children").
		First(&category, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// UpdateCategory updates a category
func (r *productRepository) UpdateCategory(ctx context.Context, category *models.Category) error {
	return r.db.WithContext(ctx).Save(category).Error
}

// DeleteCategory deletes a category
func (r *productRepository) DeleteCategory(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Category{}, "id = ?", id).Error
}

// ListCategories lists categories
func (r *productRepository) ListCategories(ctx context.Context, parentID string) ([]models.Category, error) {
	var categories []models.Category
	query := r.db.WithContext(ctx).Where("is_active = ?", true)
	if parentID == "" {
		query = query.Where("parent_id IS NULL OR parent_id = ?", "")
	} else {
		query = query.Where("parent_id = ?", parentID)
	}
	err := query.Order("sort_order").Find(&categories).Error
	return categories, err
}

// UpdateStock updates stock quantity
func (r *productRepository) UpdateStock(ctx context.Context, skuID string, delta int) error {
	return r.db.WithContext(ctx).
		Model(&models.ProductSKU{}).
		Where("id = ?", skuID).
		UpdateColumn("stock", gorm.Expr("stock + ?", delta)).Error
}

// ReserveStock reserves stock
func (r *productRepository) ReserveStock(ctx context.Context, skuID string, quantity int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sku models.ProductSKU
		if err := tx.First(&sku, "id = ?", skuID).Error; err != nil {
			return err
		}
		if sku.AvailableStock < quantity {
			return errors.New("insufficient stock")
		}
		return tx.Model(&models.ProductSKU{}).
			Where("id = ?", skuID).
			Updates(map[string]interface{}{
				"available_stock": gorm.Expr("available_stock - ?", quantity),
				"reserved_stock":  gorm.Expr("reserved_stock + ?", quantity),
			}).Error
	})
}

// ReleaseStock releases reserved stock
func (r *productRepository) ReleaseStock(ctx context.Context, skuID string, quantity int) error {
	return r.db.WithContext(ctx).
		Model(&models.ProductSKU{}).
		Where("id = ?", skuID).
		Updates(map[string]interface{}{
			"available_stock": gorm.Expr("available_stock + ?", quantity),
			"reserved_stock":  gorm.Expr("reserved_stock - ?", quantity),
		}).Error
}

// Search searches products
func (r *productRepository) Search(ctx context.Context, query string, filter ProductFilter) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	dbQuery := r.db.WithContext(ctx).Model(&models.Product{}).
		Where("status = ?", models.ProductStatusActive).
		Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%")

	// Apply additional filters
	if filter.CategoryID != "" {
		dbQuery = dbQuery.Where("category_id = ?", filter.CategoryID)
	}
	if filter.MinPrice > 0 {
		dbQuery = dbQuery.Where("base_price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		dbQuery = dbQuery.Where("base_price <= ?", filter.MaxPrice)
	}

	// Count total
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := dbQuery.Preload("SKUs").Preload("Category").
		Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
