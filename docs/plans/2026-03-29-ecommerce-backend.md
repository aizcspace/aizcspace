# Ecommerce Workbench Backend Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a complete ecommerce backend module for GAAS Platform supporting product management, orders, payments with AIZC/AIT tokens, logistics tracking, merchant management, and marketing tools.

**Architecture:** Follow the existing marketplace module patterns with clean separation between models, repositories, services, and API handlers. Integrate with token module for payments and marketplace for product discovery.

**Tech Stack:** Go 1.24, Gin, GORM, PostgreSQL, Redis, existing token/marketplace modules

---

## Directory Structure

```
backend/internal/ecommerce/
├── models/              # Data models
│   ├── product.go       # Product, SKU, Category models
│   ├── order.go         # Order, OrderItem, Cart models
│   ├── payment.go       # Payment, PaymentRecord models
│   ├── logistics.go     # Shipment, Tracking models
│   ├── merchant.go      # Merchant, Settlement models
│   └── promotion.go     # Coupon, FlashSale, Discount models
├── repository/          # Data access layer
│   ├── product_repo.go
│   ├── order_repo.go
│   ├── payment_repo.go
│   ├── logistics_repo.go
│   ├── merchant_repo.go
│   └── promotion_repo.go
├── service/             # Business logic
│   ├── product_service.go
│   ├── order_service.go
│   ├── payment_service.go
│   ├── logistics_service.go
│   ├── merchant_service.go
│   └── promotion_service.go
├── api/                 # HTTP handlers
│   ├── handler.go       # Main handler
│   ├── product_handler.go
│   ├── order_handler.go
│   ├── payment_handler.go
│   ├── logistics_handler.go
│   ├── merchant_handler.go
│   └── promotion_handler.go
├── types/               # Type definitions
│   └── types.go
├── module.go            # Module initialization
└── ecommerce_test.go    # Integration tests
```

---

## Task 1: Create Base Directory Structure

**Files:**
- Create directories: `backend/internal/ecommerce/{models,repository,service,api,types}/`

**Step 1: Create directory structure**

```bash
mkdir -p /home/anzhe/gaas-platform/backend/internal/ecommerce/{models,repository,service,api,types}
```

**Step 2: Verify structure**

```bash
ls -la /home/anzhe/gaas-platform/backend/internal/ecommerce/
```

Expected: models, repository, service, api, types directories exist

**Step 3: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/
git commit -m "chore(ecommerce): create base directory structure"
```

---

## Task 2: Product Models

**Files:**
- Create: `backend/internal/ecommerce/models/product.go`
- Test: `backend/internal/ecommerce/models/product_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/product_test.go`:

```go
package models

import (
	"testing"
	"time"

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
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v 2>&1 | head -30
```

Expected: FAIL - package not found or undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/product.go`:

```go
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
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusPending   ProductStatus = "pending"
	ProductStatusActive    ProductStatus = "active"
	ProductStatusInactive  ProductStatus = "inactive"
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
	BasePrice   int64  `json:"base_price" gorm:"not null"` // In smallest unit (cents)
	Currency    string `json:"currency" gorm:"default:'AIZC'"`

	// Inventory
	HasSKU      bool `json:"has_sku" gorm:"default:false"`
	TotalStock  int  `json:"total_stock" gorm:"default:0"`

	// Media
	MainImage   string   `json:"main_image"`
	Images      []string `json:"images" gorm:"serializer:json"`
	VideoURL    string   `json:"video_url"`

	// Categorization
	CategoryID  string   `json:"category_id" gorm:"index"`
	Tags        []string `json:"tags" gorm:"serializer:json"`

	// SEO
	Slug        string `json:"slug" gorm:"uniqueIndex;not null"`
	MetaTitle   string `json:"meta_title"`
	MetaDesc    string `json:"meta_desc"`

	// Statistics
	ViewCount   int64 `json:"view_count" gorm:"default:0"`
	SaleCount   int64 `json:"sale_count" gorm:"default:0"`
	Rating      float64 `json:"rating" gorm:"default:0"`
	ReviewCount int   `json:"review_count" gorm:"default:0"`

	// Status
	Status      ProductStatus `json:"status" gorm:"default:draft;index"`
	IsFeatured  bool          `json:"is_featured" gorm:"default:false"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
	PublishedAt *time.Time     `json:"published_at"`

	// Relationships
	SKUs        []ProductSKU    `json:"skus,omitempty" gorm:"foreignKey:ProductID"`
	Category    *Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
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
	ID             string    `json:"id" gorm:"primaryKey;type:uuid"`
	ProductID      string    `json:"product_id" gorm:"index;not null"`
	SKUCode        string    `json:"sku_code" gorm:"uniqueIndex;not null"`
	Attributes     string    `json:"attributes"` // JSON: {"color": "red", "size": "L"}
	Price          int64     `json:"price" gorm:"not null"`
	OriginalPrice  int64     `json:"original_price"`
	Stock          int       `json:"stock" gorm:"default:0"`
	ReservedStock  int       `json:"reserved_stock" gorm:"default:0"`
	AvailableStock int       `json:"available_stock" gorm:"default:0"`
	Image          string    `json:"image"`
	Status         string    `json:"status" gorm:"default:'active'"`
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
	Parent   *Category   `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Category  `json:"children,omitempty" gorm:"foreignKey:ParentID"`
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
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add product models with SKU and category support"
```

---

## Task 3: Order Models

**Files:**
- Create: `backend/internal/ecommerce/models/order.go`
- Test: `backend/internal/ecommerce/models/order_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/order_test.go`:

```go
package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewOrder(t *testing.T) {
	items := []OrderItem{
		{ProductID: "prod-1", SKUCode: "SKU-001", Quantity: 2, UnitPrice: 1000},
	}
	order, err := NewOrder("user-123", "merchant-123", items, 2000, 0, 2000)
	assert.NoError(t, err)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "user-123", order.UserID)
	assert.Equal(t, OrderStatusPending, order.Status)
	assert.Equal(t, int64(2000), order.TotalAmount)
}

func TestOrderStatusTransition(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	order, _ := NewOrder("user-123", "merchant-123", items, 1000, 0, 1000)

	// Pending -> Paid
	assert.True(t, order.CanTransitionTo(OrderStatusPaid))
	order.Status = OrderStatusPaid

	// Paid -> Shipped
	assert.True(t, order.CanTransitionTo(OrderStatusShipped))
	order.Status = OrderStatusShipped

	// Shipped -> Completed
	assert.True(t, order.CanTransitionTo(OrderStatusCompleted))

	// Cannot go back
	assert.False(t, order.CanTransitionTo(OrderStatusPending))
}

func TestNewCart(t *testing.T) {
	cart := NewCart("user-123")
	assert.NotEmpty(t, cart.ID)
	assert.Equal(t, "user-123", cart.UserID)
	assert.Empty(t, cart.Items)
}

func TestCartAddItem(t *testing.T) {
	cart := NewCart("user-123")

	item, err := cart.AddItem("prod-1", "SKU-001", "Test Product", 2, 1000)
	assert.NoError(t, err)
	assert.Equal(t, 2, item.Quantity)
	assert.Equal(t, int64(2000), item.Subtotal)

	// Add same item again
	item, err = cart.AddItem("prod-1", "SKU-001", "Test Product", 1, 1000)
	assert.NoError(t, err)
	assert.Equal(t, 3, item.Quantity)
}

func TestCartRemoveItem(t *testing.T) {
	cart := NewCart("user-123")
	cart.AddItem("prod-1", "SKU-001", "Test Product", 2, 1000)

	err := cart.RemoveItem("prod-1", "SKU-001")
	assert.NoError(t, err)
	assert.Empty(t, cart.Items)

	// Remove non-existent item
	err = cart.RemoveItem("prod-2", "SKU-002")
	assert.Error(t, err)
}

func TestCartCalculateTotals(t *testing.T) {
	cart := NewCart("user-123")
	cart.AddItem("prod-1", "SKU-001", "Product 1", 2, 1000)
	cart.AddItem("prod-2", "SKU-002", "Product 2", 1, 500)

	total := cart.CalculateTotals()
	assert.Equal(t, int64(2500), total)
	assert.Equal(t, int64(2500), cart.TotalAmount)
}
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -run TestOrder -v 2>&1 | head -30
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/order.go`:

```go
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"     // 待付款
	OrderStatusPaid       OrderStatus = "paid"        // 已付款
	OrderStatusProcessing OrderStatus = "processing"  // 处理中
	OrderStatusShipped    OrderStatus = "shipped"     // 已发货
	OrderStatusDelivered  OrderStatus = "delivered"   // 已送达
	OrderStatusCompleted  OrderStatus = "completed"   // 已完成
	OrderStatusCancelled  OrderStatus = "cancelled"   // 已取消
	OrderStatusRefunding  OrderStatus = "refunding"   // 退款中
	OrderStatusRefunded   OrderStatus = "refunded"    // 已退款
)

// Valid status transitions
var validStatusTransitions = map[OrderStatus][]OrderStatus{
	OrderStatusPending:    {OrderStatusPaid, OrderStatusCancelled},
	OrderStatusPaid:       {OrderStatusProcessing, OrderStatusRefunding, OrderStatusCancelled},
	OrderStatusProcessing: {OrderStatusShipped, OrderStatusRefunding},
	OrderStatusShipped:    {OrderStatusDelivered, OrderStatusRefunding},
	OrderStatusDelivered:  {OrderStatusCompleted, OrderStatusRefunding},
	OrderStatusCompleted:  {OrderStatusRefunding},
	OrderStatusRefunding:  {OrderStatusRefunded, OrderStatusPaid},
}

// Order represents an ecommerce order
type Order struct {
	ID          string      `json:"id" gorm:"primaryKey;type:uuid"`
	OrderNumber string      `json:"order_number" gorm:"uniqueIndex;not null"`
	UserID      string      `json:"user_id" gorm:"index;not null"`
	MerchantID  string      `json:"merchant_id" gorm:"index;not null"`

	// Amounts (in smallest unit)
	Subtotal       int64 `json:"subtotal" gorm:"not null"`
	DiscountAmount int64 `json:"discount_amount" gorm:"default:0"`
	ShippingFee    int64 `json:"shipping_fee" gorm:"default:0"`
	TaxAmount      int64 `json:"tax_amount" gorm:"default:0"`
	TotalAmount    int64 `json:"total_amount" gorm:"not null"`

	// Status
	Status      OrderStatus `json:"status" gorm:"default:pending;index"`
	StatusNote  string      `json:"status_note"`

	// Payment
	PaymentMethod   string    `json:"payment_method"`
	PaymentStatus   string    `json:"payment_status" gorm:"default:'unpaid'"`
	PaidAt          *time.Time `json:"paid_at"`
	PaymentTxID     string    `json:"payment_tx_id"`

	// Shipping
	ShippingMethod  string    `json:"shipping_method"`
	TrackingNumber  string    `json:"tracking_number"`
	ShippedAt       *time.Time `json:"shipped_at"`
	DeliveredAt     *time.Time `json:"delivered_at"`

	// Refund
	RefundAmount    int64      `json:"refund_amount" gorm:"default:0"`
	RefundReason    string     `json:"refund_reason"`
	RefundedAt      *time.Time `json:"refunded_at"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	CompletedAt *time.Time     `json:"completed_at"`
	CancelledAt *time.Time     `json:"cancelled_at"`

	// Relationships
	Items       []OrderItem    `json:"items,omitempty" gorm:"foreignKey:OrderID"`
	Address     *OrderAddress  `json:"address,omitempty" gorm:"foreignKey:OrderID"`
}

// TableName returns the table name
func (Order) TableName() string {
	return "ecommerce_orders"
}

// NewOrder creates a new order
func NewOrder(userID, merchantID string, items []OrderItem, subtotal, discount, total int64) (*Order, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}
	if len(items) == 0 {
		return nil, errors.New("order must have at least one item")
	}
	if total <= 0 {
		return nil, errors.New("total amount must be positive")
	}

	now := time.Now()
	order := &Order{
		ID:             uuid.New().String(),
		OrderNumber:    generateOrderNumber(),
		UserID:         userID,
		MerchantID:     merchantID,
		Subtotal:       subtotal,
		DiscountAmount: discount,
		TotalAmount:    total,
		Status:         OrderStatusPending,
		PaymentStatus:  "unpaid",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Set order ID for items
	for i := range items {
		items[i].ID = uuid.New().String()
		items[i].OrderID = order.ID
	}
	order.Items = items

	return order, nil
}

// CanTransitionTo checks if status can transition to target
func (o *Order) CanTransitionTo(target OrderStatus) bool {
	if o.Status == target {
		return true
	}
	validTargets, exists := validStatusTransitions[o.Status]
	if !exists {
		return false
	}
	for _, valid := range validTargets {
		if valid == target {
			return true
		}
	}
	return false
}

// TransitionTo transitions order to new status
func (o *Order) TransitionTo(status OrderStatus, note string) error {
	if !o.CanTransitionTo(status) {
		return errors.New("invalid status transition")
	}

	o.Status = status
	o.StatusNote = note
	o.UpdatedAt = time.Now()

	now := time.Now()
	switch status {
	case OrderStatusPaid:
		o.PaymentStatus = "paid"
		o.PaidAt = &now
	case OrderStatusShipped:
		o.ShippedAt = &now
	case OrderStatusDelivered:
		o.DeliveredAt = &now
	case OrderStatusCompleted:
		o.CompletedAt = &now
	case OrderStatusCancelled:
		o.CancelledAt = &now
	case OrderStatusRefunded:
		o.RefundedAt = &now
	}

	return nil
}

// CanCancel checks if order can be cancelled
func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusPaid
}

// CanRefund checks if order can be refunded
func (o *Order) CanRefund() bool {
	return o.Status == OrderStatusPaid ||
		o.Status == OrderStatusProcessing ||
		o.Status == OrderStatusShipped ||
		o.Status == OrderStatusDelivered ||
		o.Status == OrderStatusCompleted
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID     string `json:"order_id" gorm:"index;not null"`
	ProductID   string `json:"product_id" gorm:"index;not null"`
	SKUCode     string `json:"sku_code"`
	ProductName string `json:"product_name" gorm:"not null"`
	ProductImage string `json:"product_image"`
	Quantity    int    `json:"quantity" gorm:"not null"`
	UnitPrice   int64  `json:"unit_price" gorm:"not null"`
	Subtotal    int64  `json:"subtotal" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name
func (OrderItem) TableName() string {
	return "ecommerce_order_items"
}

// OrderAddress represents shipping address for an order
type OrderAddress struct {
	ID         string `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID    string `json:"order_id" gorm:"uniqueIndex;not null"`
	Name       string `json:"name" gorm:"not null"`
	Phone      string `json:"phone" gorm:"not null"`
	Country    string `json:"country"`
	Province   string `json:"province"`
	City       string `json:"city"`
	District   string `json:"district"`
	Street     string `json:"street"`
	ZipCode    string `json:"zip_code"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the table name
func (OrderAddress) TableName() string {
	return "ecommerce_order_addresses"
}

// Cart represents a shopping cart
type Cart struct {
	ID         string     `json:"id" gorm:"primaryKey;type:uuid"`
	UserID     string     `json:"user_id" gorm:"uniqueIndex;not null"`
	Items      []CartItem `json:"items,omitempty" gorm:"foreignKey:CartID"`
	TotalAmount int64     `json:"total_amount" gorm:"default:0"`
	Currency   string     `json:"currency" gorm:"default:'AIZC'"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// TableName returns the table name
func (Cart) TableName() string {
	return "ecommerce_carts"
}

// NewCart creates a new cart
func NewCart(userID string) *Cart {
	now := time.Now()
	return &Cart{
		ID:         uuid.New().String(),
		UserID:     userID,
		Items:      make([]CartItem, 0),
		TotalAmount: 0,
		Currency:   "AIZC",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// AddItem adds an item to cart
func (c *Cart) AddItem(productID, skuCode, productName string, quantity int, unitPrice int64) (*CartItem, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}

	// Check if item already exists
	for i := range c.Items {
		if c.Items[i].ProductID == productID && c.Items[i].SKUCode == skuCode {
			c.Items[i].Quantity += quantity
			c.Items[i].Subtotal = int64(c.Items[i].Quantity) * unitPrice
			c.Items[i].UpdatedAt = time.Now()
			c.CalculateTotals()
			return &c.Items[i], nil
		}
	}

	// Add new item
	item := CartItem{
		ID:          uuid.New().String(),
		CartID:      c.ID,
		ProductID:   productID,
		SKUCode:     skuCode,
		ProductName: productName,
		Quantity:    quantity,
		UnitPrice:   unitPrice,
		Subtotal:    int64(quantity) * unitPrice,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	c.Items = append(c.Items, item)
	c.CalculateTotals()

	return &item, nil
}

// RemoveItem removes an item from cart
func (c *Cart) RemoveItem(productID, skuCode string) error {
	for i := range c.Items {
		if c.Items[i].ProductID == productID && c.Items[i].SKUCode == skuCode {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			c.CalculateTotals()
			return nil
		}
	}
	return errors.New("item not found in cart")
}

// UpdateItemQuantity updates item quantity
func (c *Cart) UpdateItemQuantity(productID, skuCode string, quantity int) error {
	if quantity <= 0 {
		return c.RemoveItem(productID, skuCode)
	}

	for i := range c.Items {
		if c.Items[i].ProductID == productID && c.Items[i].SKUCode == skuCode {
			c.Items[i].Quantity = quantity
			c.Items[i].Subtotal = int64(quantity) * c.Items[i].UnitPrice
			c.Items[i].UpdatedAt = time.Now()
			c.CalculateTotals()
			return nil
		}
	}
	return errors.New("item not found in cart")
}

// CalculateTotals recalculates cart totals
func (c *Cart) CalculateTotals() int64 {
	var total int64
	for _, item := range c.Items {
		total += item.Subtotal
	}
	c.TotalAmount = total
	c.UpdatedAt = time.Now()
	return total
}

// Clear clears the cart
func (c *Cart) Clear() {
	c.Items = make([]CartItem, 0)
	c.TotalAmount = 0
	c.UpdatedAt = time.Now()
}

// CartItem represents an item in cart
type CartItem struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	CartID      string    `json:"cart_id" gorm:"index;not null"`
	ProductID   string    `json:"product_id" gorm:"index;not null"`
	SKUCode     string    `json:"sku_code"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity" gorm:"not null"`
	UnitPrice   int64     `json:"unit_price" gorm:"not null"`
	Subtotal    int64     `json:"subtotal" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name
func (CartItem) TableName() string {
	return "ecommerce_cart_items"
}

// generateOrderNumber generates a unique order number
func generateOrderNumber() string {
	return "ORD" + time.Now().Format("20060102") + uuid.New().String()[:8]
}
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add order models with status machine and cart support"
```

---

## Task 4: Payment Models

**Files:**
- Create: `backend/internal/ecommerce/models/payment.go`
- Test: `backend/internal/ecommerce/models/payment_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/payment_test.go`:

```go
package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPayment(t *testing.T) {
	payment, err := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	assert.NoError(t, err)
	assert.NotEmpty(t, payment.ID)
	assert.Equal(t, "order-123", payment.OrderID)
	assert.Equal(t, int64(1000), payment.Amount)
	assert.Equal(t, PaymentStatusPending, payment.Status)
	assert.Equal(t, PaymentMethodAIZC, payment.Method)
}

func TestPaymentStatusTransition(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)

	// Pending -> Processing
	assert.True(t, payment.CanTransitionTo(PaymentStatusProcessing))
	payment.Status = PaymentStatusProcessing

	// Processing -> Completed
	assert.True(t, payment.CanTransitionTo(PaymentStatusCompleted))

	// Cannot go from Completed back to Pending
	payment.Status = PaymentStatusCompleted
	assert.False(t, payment.CanTransitionTo(PaymentStatusPending))
}

func TestNewPaymentRecord(t *testing.T) {
	record := NewPaymentRecord("payment-123", "tx-hash-123", PaymentMethodAIZC, 1000, "success")
	assert.NotEmpty(t, record.ID)
	assert.Equal(t, "payment-123", record.PaymentID)
	assert.Equal(t, "tx-hash-123", record.TxHash)
	assert.Equal(t, int64(1000), record.Amount)
}
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -run TestPayment -v 2>&1 | head -30
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/payment.go`:

```go
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// PaymentMethod represents payment method
type PaymentMethod string

const (
	PaymentMethodAIZC PaymentMethod = "AIZC"
	PaymentMethodAIT  PaymentMethod = "AIT"
)

// PaymentStatus represents payment status
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

// Payment represents a payment transaction
type Payment struct {
	ID         string        `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID    string        `json:"order_id" gorm:"uniqueIndex;not null"`
	UserID     string        `json:"user_id" gorm:"index;not null"`
	MerchantID string        `json:"merchant_id" gorm:"index;not null"`

	// Payment details
	Amount        int64         `json:"amount" gorm:"not null"`
	Currency      string        `json:"currency" gorm:"default:'AIZC'"`
	Method        PaymentMethod `json:"method" gorm:"not null"`
	Status        PaymentStatus `json:"status" gorm:"default:pending;index"`

	// Token payment details
	TokenType     string    `json:"token_type"`      // AIZC or AIT
	TxHash        string    `json:"tx_hash" gorm:"index"`
	BlockHeight   int64     `json:"block_height"`
	Confirmations int       `json:"confirmations"`

	// Fee breakdown
	PlatformFee   int64 `json:"platform_fee" gorm:"default:0"`   // 20%
	MerchantFee   int64 `json:"merchant_fee" gorm:"default:0"`   // 80%

	// Callback
	CallbackURL   string    `json:"callback_url"`
	CallbackSent  bool      `json:"callback_sent" gorm:"default:false"`
	CallbackAt    *time.Time `json:"callback_at"`

	// Error handling
	ErrorCode     string    `json:"error_code"`
	ErrorMessage  string    `json:"error_message"`

	// Timestamps
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	CompletedAt   *time.Time `json:"completed_at"`
}

// TableName returns the table name
func (Payment) TableName() string {
	return "ecommerce_payments"
}

// NewPayment creates a new payment
func NewPayment(orderID, userID, merchantID string, amount int64, method PaymentMethod) (*Payment, error) {
	if orderID == "" {
		return nil, errors.New("order ID is required")
	}
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Calculate fees (20% platform, 80% merchant)
	platformFee := int64(float64(amount) * 0.2)
	merchantFee := amount - platformFee

	now := time.Now()
	return &Payment{
		ID:          uuid.New().String(),
		OrderID:     orderID,
		UserID:      userID,
		MerchantID:  merchantID,
		Amount:      amount,
		Currency:    "AIZC",
		Method:      method,
		Status:      PaymentStatusPending,
		PlatformFee: platformFee,
		MerchantFee: merchantFee,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// CanTransitionTo checks if status can transition to target
func (p *Payment) CanTransitionTo(target PaymentStatus) bool {
	validTransitions := map[PaymentStatus][]PaymentStatus{
		PaymentStatusPending:    {PaymentStatusProcessing, PaymentStatusFailed},
		PaymentStatusProcessing: {PaymentStatusCompleted, PaymentStatusFailed},
		PaymentStatusCompleted:  {PaymentStatusRefunded},
		PaymentStatusFailed:     {PaymentStatusPending},
	}

	if p.Status == target {
		return true
	}

	validTargets, exists := validTransitions[p.Status]
	if !exists {
		return false
	}

	for _, valid := range validTargets {
		if valid == target {
			return true
		}
	}
	return false
}

// MarkAsProcessing marks payment as processing
func (p *Payment) MarkAsProcessing(txHash string) error {
	if !p.CanTransitionTo(PaymentStatusProcessing) {
		return errors.New("cannot transition to processing")
	}
	p.Status = PaymentStatusProcessing
	p.TxHash = txHash
	p.UpdatedAt = time.Now()
	return nil
}

// MarkAsCompleted marks payment as completed
func (p *Payment) MarkAsCompleted(confirmations int) error {
	if !p.CanTransitionTo(PaymentStatusCompleted) {
		return errors.New("cannot transition to completed")
	}
	p.Status = PaymentStatusCompleted
	p.Confirmations = confirmations
	now := time.Now()
	p.CompletedAt = &now
	p.UpdatedAt = now
	return nil
}

// MarkAsFailed marks payment as failed
func (p *Payment) MarkAsFailed(code, message string) error {
	if !p.CanTransitionTo(PaymentStatusFailed) {
		return errors.New("cannot transition to failed")
	}
	p.Status = PaymentStatusFailed
	p.ErrorCode = code
	p.ErrorMessage = message
	p.UpdatedAt = time.Now()
	return nil
}

// MarkAsRefunded marks payment as refunded
func (p *Payment) MarkAsRefunded() error {
	if !p.CanTransitionTo(PaymentStatusRefunded) {
		return errors.New("cannot transition to refunded")
	}
	p.Status = PaymentStatusRefunded
	p.UpdatedAt = time.Now()
	return nil
}

// IsCompleted returns true if payment is completed
func (p *Payment) IsCompleted() bool {
	return p.Status == PaymentStatusCompleted
}

// IsFinal returns true if payment is in final state
func (p *Payment) IsFinal() bool {
	return p.Status == PaymentStatusCompleted ||
		p.Status == PaymentStatusFailed ||
		p.Status == PaymentStatusRefunded
}

// PaymentRecord represents a payment record for audit
type PaymentRecord struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	PaymentID   string    `json:"payment_id" gorm:"index;not null"`
	TxHash      string    `json:"tx_hash" gorm:"index"`
	Method      PaymentMethod `json:"method"`
	Amount      int64     `json:"amount"`
	Status      string    `json:"status"`
	Details     string    `json:"details" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name
func (PaymentRecord) TableName() string {
	return "ecommerce_payment_records"
}

// NewPaymentRecord creates a new payment record
func NewPaymentRecord(paymentID, txHash string, method PaymentMethod, amount int64, status string) *PaymentRecord {
	return &PaymentRecord{
		ID:        uuid.New().String(),
		PaymentID: paymentID,
		TxHash:    txHash,
		Method:    method,
		Amount:    amount,
		Status:    status,
		CreatedAt: time.Now(),
	}
}

// PaymentCallback represents a payment callback
type PaymentCallback struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	PaymentID    string    `json:"payment_id" gorm:"index;not null"`
	OrderID      string    `json:"order_id" gorm:"index;not null"`
	Status       string    `json:"status"`
	TxHash       string    `json:"tx_hash"`
	Amount       int64     `json:"amount"`
	CallbackURL  string    `json:"callback_url"`
	ResponseCode int       `json:"response_code"`
	ResponseBody string    `json:"response_body" gorm:"type:text"`
	RetryCount   int       `json:"retry_count" gorm:"default:0"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name
func (PaymentCallback) TableName() string {
	return "ecommerce_payment_callbacks"
}
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add payment models with AIZC/AIT token support"
```

---

## Task 5: Logistics Models

**Files:**
- Create: `backend/internal/ecommerce/models/logistics.go`
- Test: `backend/internal/ecommerce/models/logistics_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/logistics_test.go`:

```go
package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewShipment(t *testing.T) {
	shipment, err := NewShipment("order-123", "SF Express", "SF1234567890")
	assert.NoError(t, err)
	assert.NotEmpty(t, shipment.ID)
	assert.Equal(t, "order-123", shipment.OrderID)
	assert.Equal(t, "SF Express", shipment.Carrier)
	assert.Equal(t, "SF1234567890", shipment.TrackingNumber)
	assert.Equal(t, ShipmentStatusPending, shipment.Status)
}

func TestShipmentStatusTransition(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")

	// Pending -> PickedUp
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusPickedUp))
	shipment.Status = ShipmentStatusPickedUp

	// PickedUp -> InTransit
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusInTransit))
	shipment.Status = ShipmentStatusInTransit

	// InTransit -> Delivered
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusDelivered))
}

func TestAddTrackingEvent(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")

	event := shipment.AddTrackingEvent(ShipmentStatusInTransit, "Package in transit", "Beijing", time.Now())
	assert.NotEmpty(t, event.ID)
	assert.Equal(t, ShipmentStatusInTransit, event.Status)
	assert.Equal(t, "Package in transit", event.Description)
	assert.Equal(t, "Beijing", event.Location)
	assert.Len(t, shipment.TrackingEvents, 1)
}
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -run TestShipment -v 2>&1 | head -30
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/logistics.go`:

```go
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ShipmentStatus represents shipment status
type ShipmentStatus string

const (
	ShipmentStatusPending    ShipmentStatus = "pending"     // 待发货
	ShipmentStatusPickedUp   ShipmentStatus = "picked_up"   // 已揽收
	ShipmentStatusInTransit  ShipmentStatus = "in_transit"  // 运输中
	ShipmentStatusOutForDelivery ShipmentStatus = "out_for_delivery" // 派送中
	ShipmentStatusDelivered  ShipmentStatus = "delivered"   // 已送达
	ShipmentStatusFailed     ShipmentStatus = "failed"      // 派送失败
	ShipmentStatusReturned   ShipmentStatus = "returned"    // 已退回
)

// Shipment represents a shipment
type Shipment struct {
	ID             string         `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID        string         `json:"order_id" gorm:"uniqueIndex;not null"`
	Carrier        string         `json:"carrier" gorm:"not null"`
	TrackingNumber string         `json:"tracking_number" gorm:"not null"`
	Status         ShipmentStatus `json:"status" gorm:"default:pending;index"`

	// Shipping details
	Weight         float64   `json:"weight"`           // kg
	Dimensions     string    `json:"dimensions"`       // LxWxH cm
	ShippingFee    int64     `json:"shipping_fee"`
	Currency       string    `json:"currency" gorm:"default:'AIZC'"`

	// Addresses
	FromAddress    string    `json:"from_address"`
	ToAddress      string    `json:"to_address"`

	// Timestamps
	PickedUpAt     *time.Time `json:"picked_up_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	EstimatedDelivery *time.Time `json:"estimated_delivery"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// Relationships
	TrackingEvents []TrackingEvent `json:"tracking_events,omitempty" gorm:"foreignKey:ShipmentID"`
}

// TableName returns the table name
func (Shipment) TableName() string {
	return "ecommerce_shipments"
}

// NewShipment creates a new shipment
func NewShipment(orderID, carrier, trackingNumber string) (*Shipment, error) {
	if orderID == "" {
		return nil, errors.New("order ID is required")
	}
	if carrier == "" {
		return nil, errors.New("carrier is required")
	}
	if trackingNumber == "" {
		return nil, errors.New("tracking number is required")
	}

	now := time.Now()
	return &Shipment{
		ID:             uuid.New().String(),
		OrderID:        orderID,
		Carrier:        carrier,
		TrackingNumber: trackingNumber,
		Status:         ShipmentStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// CanTransitionTo checks if status can transition to target
func (s *Shipment) CanTransitionTo(target ShipmentStatus) bool {
	validTransitions := map[ShipmentStatus][]ShipmentStatus{
		ShipmentStatusPending:        {ShipmentStatusPickedUp, ShipmentStatusFailed},
		ShipmentStatusPickedUp:       {ShipmentStatusInTransit, ShipmentStatusFailed},
		ShipmentStatusInTransit:      {ShipmentStatusOutForDelivery, ShipmentStatusFailed, ShipmentStatusReturned},
		ShipmentStatusOutForDelivery: {ShipmentStatusDelivered, ShipmentStatusFailed},
		ShipmentStatusFailed:         {ShipmentStatusInTransit, ShipmentStatusReturned},
	}

	if s.Status == target {
		return true
	}

	validTargets, exists := validTransitions[s.Status]
	if !exists {
		return false
	}

	for _, valid := range validTargets {
		if valid == target {
			return true
		}
	}
	return false
}

// UpdateStatus updates shipment status
func (s *Shipment) UpdateStatus(status ShipmentStatus) error {
	if !s.CanTransitionTo(status) {
		return errors.New("invalid status transition")
	}

	s.Status = status
	s.UpdatedAt = time.Now()

	now := time.Now()
	switch status {
	case ShipmentStatusPickedUp:
		s.PickedUpAt = &now
	case ShipmentStatusDelivered:
		s.DeliveredAt = &now
	}

	return nil
}

// AddTrackingEvent adds a tracking event
func (s *Shipment) AddTrackingEvent(status ShipmentStatus, description, location string, timestamp time.Time) *TrackingEvent {
	event := TrackingEvent{
		ID:          uuid.New().String(),
		ShipmentID:  s.ID,
		Status:      status,
		Description: description,
		Location:    location,
		Timestamp:   timestamp,
		CreatedAt:   time.Now(),
	}
	s.TrackingEvents = append(s.TrackingEvents, event)
	return &event
}

// TrackingEvent represents a tracking event
type TrackingEvent struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid"`
	ShipmentID  string         `json:"shipment_id" gorm:"index;not null"`
	Status      ShipmentStatus `json:"status"`
	Description string         `json:"description"`
	Location    string         `json:"location"`
	Timestamp   time.Time      `json:"timestamp"`
	CreatedAt   time.Time      `json:"created_at"`
}

// TableName returns the table name
func (TrackingEvent) TableName() string {
	return "ecommerce_tracking_events"
}

// LogisticsCarrier represents a logistics carrier
type LogisticsCarrier struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string    `json:"name" gorm:"not null"`
	Code        string    `json:"code" gorm:"uniqueIndex;not null"`
	APIEndpoint string    `json:"api_endpoint"`
	APIKey      string    `json:"api_key"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name
func (LogisticsCarrier) TableName() string {
	return "ecommerce_logistics_carriers"
}

// ShippingTemplate represents a shipping fee template
type ShippingTemplate struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID  string    `json:"merchant_id" gorm:"index;not null"`
	Name        string    `json:"name" gorm:"not null"`
	IsDefault   bool      `json:"is_default" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Rules []ShippingRule `json:"rules,omitempty" gorm:"foreignKey:TemplateID"`
}

// TableName returns the table name
func (ShippingTemplate) TableName() string {
	return "ecommerce_shipping_templates"
}

// ShippingRule represents a shipping rule
type ShippingRule struct {
	ID           string `json:"id" gorm:"primaryKey;type:uuid"`
	TemplateID   string `json:"template_id" gorm:"index;not null"`
	Region       string `json:"region" gorm:"not null"`
	FirstWeight  int    `json:"first_weight"`      // g
	FirstFee     int64  `json:"first_fee"`
	ContinueWeight int  `json:"continue_weight"`   // g
	ContinueFee  int64  `json:"continue_fee"`
	FreeShippingAmount int64 `json:"free_shipping_amount"` // Free shipping if order >= this amount
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name
func (ShippingRule) TableName() string {
	return "ecommerce_shipping_rules"
}
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add logistics models with shipment tracking"
```

---

## Task 6: Merchant Models

**Files:**
- Create: `backend/internal/ecommerce/models/merchant.go`
- Test: `backend/internal/ecommerce/models/merchant_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/merchant_test.go`:

```go
package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMerchant(t *testing.T) {
	merchant, err := NewMerchant("user-123", "Test Store", "test-store")
	assert.NoError(t, err)
	assert.NotEmpty(t, merchant.ID)
	assert.Equal(t, "user-123", merchant.UserID)
	assert.Equal(t, "Test Store", merchant.Name)
	assert.Equal(t, "test-store", merchant.Slug)
	assert.Equal(t, MerchantStatusPending, merchant.Status)
}

func TestMerchantValidation(t *testing.T) {
	// Missing name
	_, err := NewMerchant("user-123", "", "slug")
	assert.Error(t, err)

	// Missing user ID
	_, err := NewMerchant("", "Test Store", "slug")
	assert.Error(t, err)
}

func TestNewSettlement(t *testing.T) {
	settlement, err := NewSettlement("merchant-123", 10000, 8000, 2000)
	assert.NoError(t, err)
	assert.NotEmpty(t, settlement.ID)
	assert.Equal(t, "merchant-123", settlement.MerchantID)
	assert.Equal(t, int64(10000), settlement.TotalAmount)
	assert.Equal(t, int64(8000), settlement.MerchantAmount)
	assert.Equal(t, int64(2000), settlement.PlatformFee)
	assert.Equal(t, SettlementStatusPending, settlement.Status)
}
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -run TestMerchant -v 2>&1 | head -30
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/merchant.go`:

```go
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MerchantStatus represents merchant status
type MerchantStatus string

const (
	MerchantStatusPending  MerchantStatus = "pending"   // 待审核
	MerchantStatusApproved MerchantStatus = "approved"  // 已通过
	MerchantStatusRejected MerchantStatus = "rejected"  // 已拒绝
	MerchantStatusSuspended MerchantStatus = "suspended" // 已暂停
)

// Merchant represents a merchant
type Merchant struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string         `json:"user_id" gorm:"uniqueIndex;not null"`

	// Store info
	Name        string         `json:"name" gorm:"not null"`
	Slug        string         `json:"slug" gorm:"uniqueIndex;not null"`
	Description string         `json:"description" gorm:"type:text"`
	Logo        string         `json:"logo"`
	Banner      string         `json:"banner"`

	// Contact
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`

	// Business info
	BusinessType string        `json:"business_type"`
	BusinessLicense string     `json:"business_license"`
	TaxID       string         `json:"tax_id"`

	// Address
	Country     string         `json:"country"`
	Province    string         `json:"province"`
	City        string         `json:"city"`
	Address     string         `json:"address"`

	// Status
	Status      MerchantStatus `json:"status" gorm:"default:pending;index"`
	StatusNote  string         `json:"status_note"`

	// Statistics
	ProductCount int64         `json:"product_count" gorm:"default:0"`
	OrderCount   int64         `json:"order_count" gorm:"default:0"`
	TotalRevenue int64         `json:"total_revenue" gorm:"default:0"`
	Rating       float64       `json:"rating" gorm:"default:0"`

	// Settlement
	SettlementAccount string   `json:"settlement_account"`
	SettlementMethod  string   `json:"settlement_method"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	ApprovedAt  *time.Time     `json:"approved_at"`
}

// TableName returns the table name
func (Merchant) TableName() string {
	return "ecommerce_merchants"
}

// NewMerchant creates a new merchant
func NewMerchant(userID, name, slug string) (*Merchant, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if name == "" {
		return nil, errors.New("merchant name is required")
	}
	if slug == "" {
		slug = generateSlug(name)
	}

	now := time.Now()
	return &Merchant{
		ID:         uuid.New().String(),
		UserID:     userID,
		Name:       name,
		Slug:       slug,
		Status:     MerchantStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

// Approve approves the merchant
func (m *Merchant) Approve(note string) {
	m.Status = MerchantStatusApproved
	m.StatusNote = note
	now := time.Now()
	m.ApprovedAt = &now
	m.UpdatedAt = now
}

// Reject rejects the merchant
func (m *Merchant) Reject(reason string) {
	m.Status = MerchantStatusRejected
	m.StatusNote = reason
	m.UpdatedAt = time.Now()
}

// Suspend suspends the merchant
func (m *Merchant) Suspend(reason string) {
	m.Status = MerchantStatusSuspended
	m.StatusNote = reason
	m.UpdatedAt = time.Now()
}

// CanSell checks if merchant can sell
func (m *Merchant) CanSell() bool {
	return m.Status == MerchantStatusApproved
}

// SettlementStatus represents settlement status
type SettlementStatus string

const (
	SettlementStatusPending   SettlementStatus = "pending"
	SettlementStatusProcessing SettlementStatus = "processing"
	SettlementStatusCompleted SettlementStatus = "completed"
	SettlementStatusFailed    SettlementStatus = "failed"
)

// Settlement represents a merchant settlement
type Settlement struct {
	ID             string           `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID     string           `json:"merchant_id" gorm:"index;not null"`

	// Amounts
	TotalAmount    int64            `json:"total_amount" gorm:"not null"`
	MerchantAmount int64            `json:"merchant_amount" gorm:"not null"`
	PlatformFee    int64            `json:"platform_fee" gorm:"not null"`

	// Period
	PeriodStart    time.Time        `json:"period_start"`
	PeriodEnd      time.Time        `json:"period_end"`

	// Status
	Status         SettlementStatus `json:"status" gorm:"default:pending;index"`
	TxHash         string           `json:"tx_hash" gorm:"index"`

	// Timestamps
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	CompletedAt    *time.Time       `json:"completed_at"`
}

// TableName returns the table name
func (Settlement) TableName() string {
	return "ecommerce_settlements"
}

// NewSettlement creates a new settlement
func NewSettlement(merchantID string, total, merchantAmount, platformFee int64) (*Settlement, error) {
	if merchantID == "" {
		return nil, errors.New("merchant ID is required")
	}
	if total <= 0 {
		return nil, errors.New("total amount must be positive")
	}

	now := time.Now()
	return &Settlement{
		ID:             uuid.New().String(),
		MerchantID:     merchantID,
		TotalAmount:    total,
		MerchantAmount: merchantAmount,
		PlatformFee:    platformFee,
		Status:         SettlementStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// MarkAsProcessing marks settlement as processing
func (s *Settlement) MarkAsProcessing() {
	s.Status = SettlementStatusProcessing
	s.UpdatedAt = time.Now()
}

// MarkAsCompleted marks settlement as completed
func (s *Settlement) MarkAsCompleted(txHash string) {
	s.Status = SettlementStatusCompleted
	s.TxHash = txHash
	now := time.Now()
	s.CompletedAt = &now
	s.UpdatedAt = now
}

// MarkAsFailed marks settlement as failed
func (s *Settlement) MarkAsFailed() {
	s.Status = SettlementStatusFailed
	s.UpdatedAt = time.Now()
}

// MerchantDocument represents merchant verification documents
type MerchantDocument struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID string    `json:"merchant_id" gorm:"index;not null"`
	Type       string    `json:"type" gorm:"not null"` // business_license, id_card, etc.
	FileURL    string    `json:"file_url" gorm:"not null"`
	Status     string    `json:"status" gorm:"default:'pending'"`
	VerifiedAt *time.Time `json:"verified_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the table name
func (MerchantDocument) TableName() string {
	return "ecommerce_merchant_documents"
}
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add merchant models with settlement support"
```

---

## Task 7: Promotion Models

**Files:**
- Create: `backend/internal/ecommerce/models/promotion.go`
- Test: `backend/internal/ecommerce/models/promotion_test.go`

**Step 1: Write the failing test**

Create `backend/internal/ecommerce/models/promotion_test.go`:

```go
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
	coupon, _ = NewCoupon("SAVE50", "fixed", 0, 500, 100, startAt, endAt)
	coupon.DiscountAmount = 500
	discount = coupon.CalculateDiscount(1000)
	assert.Equal(t, int64(500), discount)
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
	assert.Equal(t, FlashSaleStatusUpcoming, sale.Status)
}
```

**Step 2: Run test to verify it fails**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -run TestPromotion -v 2>&1 | head -30
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `backend/internal/ecommerce/models/promotion.go`:

```go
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
	ID             string       `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID     string       `json:"merchant_id" gorm:"index"`
	Code           string       `json:"code" gorm:"uniqueIndex;not null"`

	// Coupon details
	Type           string       `json:"type" gorm:"not null"` // percentage, fixed
	Value          int          `json:"value"`                // percentage value (1-100) or fixed amount
	DiscountAmount int64        `json:"discount_amount"`      // fixed amount

	// Limits
	MinOrderAmount int64        `json:"min_order_amount" gorm:"default:0"`
	MaxDiscount    int64        `json:"max_discount" gorm:"default:0"` // 0 = no limit

	// Quantity
	TotalQuantity  int          `json:"total_quantity" gorm:"not null"`
	UsedQuantity   int          `json:"used_quantity" gorm:"default:0"`
	PerUserLimit   int          `json:"per_user_limit" gorm:"default:1"`

	// Time
	StartAt        time.Time    `json:"start_at"`
	EndAt          time.Time    `json:"end_at"`

	// Status
	Status         CouponStatus `json:"status" gorm:"default:active;index"`

	// Timestamps
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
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
	ID          string          `json:"id" gorm:"primaryKey;type:uuid"`
	ProductID   string          `json:"product_id" gorm:"index;not null"`
	MerchantID  string          `json:"merchant_id" gorm:"index"`

	// Pricing
	OriginalPrice int64       `json:"original_price" gorm:"not null"`
	SalePrice     int64       `json:"sale_price" gorm:"not null"`

	// Stock
	TotalStock    int         `json:"total_stock" gorm:"not null"`
	SoldStock     int         `json:"sold_stock" gorm:"default:0"`

	// Time
	StartAt       time.Time   `json:"start_at" gorm:"not null"`
	EndAt         time.Time   `json:"end_at" gorm:"not null"`

	// Status
	Status        FlashSaleStatus `json:"status" gorm:"default:upcoming;index"`

	// Timestamps
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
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
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID   string    `json:"merchant_id" gorm:"index"`
	Name         string    `json:"name" gorm:"not null"`

	// Rule
	Type         string    `json:"type" gorm:"not null"` // full_reduction (满减), full_gift (满赠)
	MinAmount    int64     `json:"min_amount"`           // Minimum order amount
	Discount     int64     `json:"discount"`             // Discount amount
	GiftProductID string   `json:"gift_product_id"`      // For full_gift

	// Time
	StartAt      time.Time `json:"start_at"`
	EndAt        time.Time `json:"end_at"`

	// Status
	Status       string    `json:"status" gorm:"default:'active'"`

	// Timestamps
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName returns the table name
func (DiscountActivity) TableName() string {
	return "ecommerce_discount_activities"
}
```

**Step 4: Run test to verify it passes**

```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
```

Expected: All tests PASS

**Step 5: Commit**

```bash
cd /home/anzhe/gaas-platform
git add backend/internal/ecommerce/models/
git commit -m "feat(ecommerce): add promotion models with coupons and flash sales"
```

---

## Remaining Tasks Summary

The following tasks need to be implemented following the same pattern:

1. **Task 8: Product Repository** - CRUD operations for products, SKUs, categories
2. **Task 9: Order Repository** - Order management, cart operations
3. **Task 10: Payment Repository** - Payment records and callbacks
4. **Task 11: Logistics Repository** - Shipment and tracking
5. **Task 12: Merchant Repository** - Merchant and settlement management
6. **Task 13: Promotion Repository** - Coupons and flash sales
7. **Task 14: Product Service** - Business logic for products
8. **Task 15: Order Service** - Order processing, cart, checkout
9. **Task 16: Payment Service** - Token payment integration
10. **Task 17: Logistics Service** - Shipping and tracking
11. **Task 18: Merchant Service** - Merchant management
12. **Task 19: Promotion Service** - Coupon and discount logic
13. **Task 20: API Handlers** - HTTP endpoints
14. **Task 21: Module Integration** - Wire everything together
15. **Task 22: Integration Tests** - End-to-end testing

Each task follows the same pattern:
1. Write failing test
2. Run to verify failure
3. Implement minimal code
4. Run to verify pass
5. Commit

---

## References

- Marketplace module: `/home/anzhe/gaas-platform/backend/internal/marketplace/`
- Token module: `/home/anzhe/gaas-platform/backend/internal/token/`
- Go testing best practices: Use table-driven tests, mock external dependencies
