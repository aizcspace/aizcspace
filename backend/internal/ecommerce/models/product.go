// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProductStatus represents product status
type ProductStatus string

const (
	ProductStatusDraft      ProductStatus = "draft"
	ProductStatusPending    ProductStatus = "pending"
	ProductStatusActive     ProductStatus = "active"
	ProductStatusInactive   ProductStatus = "inactive"
	ProductStatusOutOfStock ProductStatus = "out_of_stock"
)

// Product represents an ecommerce product
type Product struct {
	ID          string        `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string        `json:"name" gorm:"not null;index"`
	Description string        `json:"description" gorm:"type:text"`
	ShortDesc   string        `json:"short_desc" gorm:"size:200"`
	MerchantID  string        `json:"merchant_id" gorm:"index;not null"`

	// Pricing
	BasePrice int64  `json:"base_price" gorm:"not null"` // In smallest unit (cents)
	Currency  string `json:"currency" gorm:"default:'AIZC'"`

	// Inventory
	HasSKU     bool `json:"has_sku" gorm:"default:false"`
	TotalStock int  `json:"total_stock" gorm:"default:0"`

	// Media
	MainImage    string   `json:"main_image"`
	Images       []string `json:"images" gorm:"serializer:json"`
	VideoURL     string   `json:"video_url"`
	VideoCover   string   `json:"video_cover"`

	// Categorization
	CategoryID string   `json:"category_id" gorm:"index"`
	Tags       []string `json:"tags" gorm:"serializer:json"`

	// SEO
	Slug      string `json:"slug" gorm:"uniqueIndex;not null"`
	MetaTitle string `json:"meta_title"`
	MetaDesc  string `json:"meta_desc"`

	// Statistics
	ViewCount   int64   `json:"view_count" gorm:"default:0"`
	SaleCount   int64   `json:"sale_count" gorm:"default:0"`
	Rating      float64 `json:"rating" gorm:"default:0"`
	ReviewCount int     `json:"review_count" gorm:"default:0"`

	// Status
	Status     ProductStatus `json:"status" gorm:"default:draft;index"`
	IsFeatured bool          `json:"is_featured" gorm:"default:false"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
	PublishedAt *time.Time     `json:"published_at"`

	// Relationships
	SKUs     []ProductSKU `json:"skus,omitempty" gorm:"foreignKey:ProductID"`
	Category *Category    `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

// TableName returns the table name
func (Product) TableName() string {
	return "ecommerce_products"
}

// NewProduct creates a new product
func NewProduct(name, description, merchantID string, basePrice int64) (*Product, error) {
	if name == "" {
		return nil, errors.New("product name is required")
	}
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}

	now := time.Now()
	return &Product{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		MerchantID:  merchantID,
		BasePrice:   basePrice,
		Status:      ProductStatusDraft,
		Slug:        generateSlug(name),
		Images:      make([]string, 0),
		Tags:        make([]string, 0),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Validate validates the product
func (p *Product) Validate() error {
	if p.Name == "" {
		return errors.New("product name is required")
	}
	if p.MerchantID == "" {
		return errors.New("merchant ID is required")
	}
	if p.BasePrice < 0 {
		return errors.New("base price cannot be negative")
	}
	return nil
}

// IsActive returns true if product is active
func (p *Product) IsActive() bool {
	return p.Status == ProductStatusActive
}

// CanBeSold returns true if product can be sold
func (p *Product) CanBeSold() bool {
	if p.Status != ProductStatusActive {
		return false
	}
	if p.HasSKU {
		return p.TotalStock > 0
	}
	return true
}

// UpdateRating updates product rating
func (p *Product) UpdateRating(newRating int) {
	totalRating := p.Rating * float64(p.ReviewCount)
	p.ReviewCount++
	p.Rating = (totalRating + float64(newRating)) / float64(p.ReviewCount)
}

// ProductSKU represents a product SKU (Stock Keeping Unit)
type ProductSKU struct {
	ID             string `json:"id" gorm:"primaryKey;type:uuid"`
	ProductID      string `json:"product_id" gorm:"index;not null"`
	SKUCode        string `json:"sku_code" gorm:"uniqueIndex;not null"`
	Attributes     string `json:"attributes"` // JSON: {"color": "red", "size": "L"}
	Price          int64  `json:"price" gorm:"not null"`
	OriginalPrice  int64  `json:"original_price"`
	Stock          int    `json:"stock" gorm:"default:0"`
	ReservedStock  int    `json:"reserved_stock" gorm:"default:0"`
	AvailableStock int    `json:"available_stock" gorm:"default:0"`
	Image          string `json:"image"`
	Status         string `json:"status" gorm:"default:'active'"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TableName returns the table name
func (ProductSKU) TableName() string {
	return "ecommerce_product_skus"
}

// NewProductSKU creates a new product SKU
func NewProductSKU(productID, skuCode, attributes string, price int64, stock int) (*ProductSKU, error) {
	if productID == "" {
		return nil, errors.New("product ID is required")
	}
	if skuCode == "" {
		return nil, errors.New("SKU code is required")
	}

	now := time.Now()
	return &ProductSKU{
		ID:             uuid.New().String(),
		ProductID:      productID,
		SKUCode:        skuCode,
		Attributes:     attributes,
		Price:          price,
		Stock:          stock,
		AvailableStock: stock,
		Status:         "active",
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// ReserveStock reserves stock for an order
func (s *ProductSKU) ReserveStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	if s.AvailableStock < quantity {
		return errors.New("insufficient stock")
	}
	s.AvailableStock -= quantity
	s.ReservedStock += quantity
	s.UpdatedAt = time.Now()
	return nil
}

// ReleaseStock releases reserved stock
func (s *ProductSKU) ReleaseStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	if s.ReservedStock < quantity {
		return errors.New("cannot release more than reserved")
	}
	s.ReservedStock -= quantity
	s.AvailableStock += quantity
	s.UpdatedAt = time.Now()
	return nil
}

// ConfirmStock confirms reserved stock (deducts from total)
func (s *ProductSKU) ConfirmStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	if s.ReservedStock < quantity {
		return errors.New("cannot confirm more than reserved")
	}
	s.ReservedStock -= quantity
	s.Stock -= quantity
	s.UpdatedAt = time.Now()
	return nil
}

// Category represents a product category
type Category struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string    `json:"name" gorm:"not null"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;not null"`
	Description string    `json:"description"`
	ParentID    string    `json:"parent_id" gorm:"index"`
	Image       string    `json:"image"`
	SortOrder   int       `json:"sort_order" gorm:"default:0"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Parent   *Category  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Category `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// TableName returns the table name
func (Category) TableName() string {
	return "ecommerce_categories"
}

// NewCategory creates a new category
func NewCategory(name, slug, parentID string) (*Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}
	if slug == "" {
		return nil, errors.New("category slug is required")
	}

	now := time.Now()
	return &Category{
		ID:        uuid.New().String(),
		Name:      name,
		Slug:      slug,
		ParentID:  parentID,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// generateSlug generates a URL-friendly slug
func generateSlug(name string) string {
	slug := ""
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			slug += string(r)
		case r >= 'A' && r <= 'Z':
			slug += string(r - 'A' + 'a')
		case r == ' ', r == '-', r == '_':
			slug += "-"
		}
	}
	return slug + "-" + uuid.New().String()[:8]
}

// BeforeCreate hook
func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	if p.Slug == "" {
		p.Slug = generateSlug(p.Name)
	}
	return nil
}
