// Package service provides business logic for ecommerce module
package service

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
)

// ProductService defines the interface for product business logic
type ProductService interface {
	// Product management
	CreateProduct(ctx context.Context, req CreateProductRequest) (*models.Product, error)
	GetProduct(ctx context.Context, id string) (*models.Product, error)
	GetProductBySlug(ctx context.Context, slug string) (*models.Product, error)
	UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*models.Product, error)
	DeleteProduct(ctx context.Context, id string) error
	ListProducts(ctx context.Context, filter repository.ProductFilter) ([]models.Product, int64, error)
	SearchProducts(ctx context.Context, query string, filter repository.ProductFilter) ([]models.Product, int64, error)

	// SKU management
	CreateSKU(ctx context.Context, productID string, req CreateSKURequest) (*models.ProductSKU, error)
	UpdateSKU(ctx context.Context, skuID string, req UpdateSKURequest) (*models.ProductSKU, error)
	DeleteSKU(ctx context.Context, skuID string) error

	// Category management
	CreateCategory(ctx context.Context, req CreateCategoryRequest) (*models.Category, error)
	GetCategory(ctx context.Context, id string) (*models.Category, error)
	ListCategories(ctx context.Context, parentID string) ([]models.Category, error)

	// Stock management
	UpdateStock(ctx context.Context, skuID string, delta int) error
	ReserveStock(ctx context.Context, skuID string, quantity int) error
	ReleaseStock(ctx context.Context, skuID string, quantity int) error
}

// CreateProductRequest represents create product request
type CreateProductRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	ShortDesc   string   `json:"short_desc"`
	MerchantID  string   `json:"merchant_id" binding:"required"`
	BasePrice   int64    `json:"base_price" binding:"required,min=0"`
	CategoryID  string   `json:"category_id"`
	Tags        []string `json:"tags"`
	Images      []string `json:"images"`
	MainImage   string   `json:"main_image"`
}

// UpdateProductRequest represents update product request
type UpdateProductRequest struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	ShortDesc   string              `json:"short_desc"`
	BasePrice   int64               `json:"base_price"`
	CategoryID  string              `json:"category_id"`
	Tags        []string            `json:"tags"`
	Images      []string            `json:"images"`
	MainImage   string              `json:"main_image"`
	Status      models.ProductStatus `json:"status"`
	IsFeatured  *bool               `json:"is_featured"`
}

// CreateSKURequest represents create SKU request
type CreateSKURequest struct {
	SKUCode    string `json:"sku_code" binding:"required"`
	Attributes string `json:"attributes"`
	Price      int64  `json:"price" binding:"required,min=0"`
	Stock      int    `json:"stock" binding:"required,min=0"`
	Image      string `json:"image"`
}

// UpdateSKURequest represents update SKU request
type UpdateSKURequest struct {
	Attributes string `json:"attributes"`
	Price      int64  `json:"price"`
	Stock      int    `json:"stock"`
	Image      string `json:"image"`
	Status     string `json:"status"`
}

// CreateCategoryRequest represents create category request
type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug" binding:"required"`
	Description string `json:"description"`
	ParentID    string `json:"parent_id"`
	Image       string `json:"image"`
	SortOrder   int    `json:"sort_order"`
}

// productService implements ProductService
type productService struct {
	repo repository.ProductRepository
}

// NewProductService creates a new product service
func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

// CreateProduct creates a new product
func (s *productService) CreateProduct(ctx context.Context, req CreateProductRequest) (*models.Product, error) {
	product, err := models.NewProduct(req.Name, req.Description, req.MerchantID, req.BasePrice)
	if err != nil {
		return nil, err
	}

	product.ShortDesc = req.ShortDesc
	product.CategoryID = req.CategoryID
	product.Tags = req.Tags
	product.Images = req.Images
	product.MainImage = req.MainImage

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// GetProduct gets product by ID
func (s *productService) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	return s.repo.GetByID(ctx, id)
}

// GetProductBySlug gets product by slug
func (s *productService) GetProductBySlug(ctx context.Context, slug string) (*models.Product, error) {
	return s.repo.GetBySlug(ctx, slug)
}

// UpdateProduct updates a product
func (s *productService) UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*models.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("product not found")
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.ShortDesc != "" {
		product.ShortDesc = req.ShortDesc
	}
	if req.BasePrice > 0 {
		product.BasePrice = req.BasePrice
	}
	if req.CategoryID != "" {
		product.CategoryID = req.CategoryID
	}
	if req.Tags != nil {
		product.Tags = req.Tags
	}
	if req.Images != nil {
		product.Images = req.Images
	}
	if req.MainImage != "" {
		product.MainImage = req.MainImage
	}
	if req.Status != "" {
		product.Status = req.Status
	}
	if req.IsFeatured != nil {
		product.IsFeatured = *req.IsFeatured
	}

	if err := s.repo.Update(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// DeleteProduct deletes a product
func (s *productService) DeleteProduct(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// ListProducts lists products
func (s *productService) ListProducts(ctx context.Context, filter repository.ProductFilter) ([]models.Product, int64, error) {
	return s.repo.List(ctx, filter)
}

// SearchProducts searches products
func (s *productService) SearchProducts(ctx context.Context, query string, filter repository.ProductFilter) ([]models.Product, int64, error) {
	return s.repo.Search(ctx, query, filter)
}

// CreateSKU creates a new SKU
func (s *productService) CreateSKU(ctx context.Context, productID string, req CreateSKURequest) (*models.ProductSKU, error) {
	sku, err := models.NewProductSKU(productID, req.SKUCode, req.Attributes, req.Price, req.Stock)
	if err != nil {
		return nil, err
	}
	sku.Image = req.Image

	if err := s.repo.CreateSKU(ctx, sku); err != nil {
		return nil, err
	}

	return sku, nil
}

// UpdateSKU updates a SKU
func (s *productService) UpdateSKU(ctx context.Context, skuID string, req UpdateSKURequest) (*models.ProductSKU, error) {
	sku, err := s.repo.GetSKUByID(ctx, skuID)
	if err != nil {
		return nil, err
	}
	if sku == nil {
		return nil, errors.New("SKU not found")
	}

	if req.Attributes != "" {
		sku.Attributes = req.Attributes
	}
	if req.Price > 0 {
		sku.Price = req.Price
	}
	if req.Stock >= 0 {
		sku.Stock = req.Stock
		sku.AvailableStock = req.Stock - sku.ReservedStock
	}
	if req.Image != "" {
		sku.Image = req.Image
	}
	if req.Status != "" {
		sku.Status = req.Status
	}

	if err := s.repo.UpdateSKU(ctx, sku); err != nil {
		return nil, err
	}

	return sku, nil
}

// DeleteSKU deletes a SKU
func (s *productService) DeleteSKU(ctx context.Context, skuID string) error {
	return s.repo.DeleteSKU(ctx, skuID)
}

// CreateCategory creates a new category
func (s *productService) CreateCategory(ctx context.Context, req CreateCategoryRequest) (*models.Category, error) {
	category, err := models.NewCategory(req.Name, req.Slug, req.ParentID)
	if err != nil {
		return nil, err
	}
	category.Description = req.Description
	category.Image = req.Image
	category.SortOrder = req.SortOrder

	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// GetCategory gets category by ID
func (s *productService) GetCategory(ctx context.Context, id string) (*models.Category, error) {
	return s.repo.GetCategoryByID(ctx, id)
}

// ListCategories lists categories
func (s *productService) ListCategories(ctx context.Context, parentID string) ([]models.Category, error) {
	return s.repo.ListCategories(ctx, parentID)
}

// UpdateStock updates stock
func (s *productService) UpdateStock(ctx context.Context, skuID string, delta int) error {
	return s.repo.UpdateStock(ctx, skuID, delta)
}

// ReserveStock reserves stock
func (s *productService) ReserveStock(ctx context.Context, skuID string, quantity int) error {
	return s.repo.ReserveStock(ctx, skuID, quantity)
}

// ReleaseStock releases stock
func (s *productService) ReleaseStock(ctx context.Context, skuID string, quantity int) error {
	return s.repo.ReleaseStock(ctx, skuID, quantity)
}
