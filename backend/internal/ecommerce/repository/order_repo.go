// Package repository provides data access for ecommerce module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gorm.io/gorm"
)

// OrderRepository defines the interface for order data access
type OrderRepository interface {
	// Order CRUD
	Create(ctx context.Context, order *models.Order) error
	GetByID(ctx context.Context, id string) (*models.Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	Update(ctx context.Context, order *models.Order) error

	// Order listing
	List(ctx context.Context, filter OrderFilter) ([]models.Order, int64, error)
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]models.Order, int64, error)
	ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Order, int64, error)

	// Status management
	UpdateStatus(ctx context.Context, orderID string, status models.OrderStatus, note string) error

	// Cart operations
	GetCart(ctx context.Context, userID string) (*models.Cart, error)
	CreateCart(ctx context.Context, cart *models.Cart) error
	UpdateCart(ctx context.Context, cart *models.Cart) error
	ClearCart(ctx context.Context, userID string) error

	// Cart item operations
	AddCartItem(ctx context.Context, item *models.CartItem) error
	UpdateCartItem(ctx context.Context, item *models.CartItem) error
	RemoveCartItem(ctx context.Context, cartID, productID, skuCode string) error
}

// OrderFilter represents order filter options
type OrderFilter struct {
	UserID     string
	MerchantID string
	Status     models.OrderStatus
	StartDate  string
	EndDate    string
	Page       int
	PageSize   int
}

// orderRepository implements OrderRepository
type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create creates a new order
func (r *orderRepository) Create(ctx context.Context, order *models.Order) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		// Create order items
		for i := range order.Items {
			if err := tx.Create(&order.Items[i]).Error; err != nil {
				return err
			}
		}
		// Create order address if exists
		if order.Address != nil {
			if err := tx.Create(order.Address).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetByID gets order by ID
func (r *orderRepository) GetByID(ctx context.Context, id string) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Address").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// GetByOrderNumber gets order by order number
func (r *orderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Address").
		First(&order, "order_number = ?", orderNumber).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// Update updates an order
func (r *orderRepository) Update(ctx context.Context, order *models.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}

// List lists orders with filter
func (r *orderRepository) List(ctx context.Context, filter OrderFilter) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Order{})

	// Apply filters
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.MerchantID != "" {
		query = query.Where("merchant_id = ?", filter.MerchantID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.StartDate != "" {
		query = query.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != "" {
		query = query.Where("created_at <= ?", filter.EndDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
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

	err := query.Preload("Items").Preload("Address").
		Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// ListByUser lists orders by user
func (r *orderRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]models.Order, int64, error) {
	filter := OrderFilter{
		UserID:   userID,
		Page:     page,
		PageSize: pageSize,
	}
	return r.List(ctx, filter)
}

// ListByMerchant lists orders by merchant
func (r *orderRepository) ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Order, int64, error) {
	filter := OrderFilter{
		MerchantID: merchantID,
		Page:       page,
		PageSize:   pageSize,
	}
	return r.List(ctx, filter)
}

// UpdateStatus updates order status
func (r *orderRepository) UpdateStatus(ctx context.Context, orderID string, status models.OrderStatus, note string) error {
	return r.db.WithContext(ctx).
		Model(&models.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":      status,
			"status_note": note,
		}).Error
}

// GetCart gets cart by user ID
func (r *orderRepository) GetCart(ctx context.Context, userID string) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.WithContext(ctx).
		Preload("Items").
		First(&cart, "user_id = ?", userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cart, nil
}

// CreateCart creates a new cart
func (r *orderRepository) CreateCart(ctx context.Context, cart *models.Cart) error {
	return r.db.WithContext(ctx).Create(cart).Error
}

// UpdateCart updates a cart
func (r *orderRepository) UpdateCart(ctx context.Context, cart *models.Cart) error {
	return r.db.WithContext(ctx).Save(cart).Error
}

// ClearCart clears cart items
func (r *orderRepository) ClearCart(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cart models.Cart
		if err := tx.First(&cart, "user_id = ?", userID).Error; err != nil {
			return err
		}
		// Delete cart items
		if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		// Update cart total
		return tx.Model(&models.Cart{}).Where("id = ?", cart.ID).
			Update("total_amount", 0).Error
	})
}

// AddCartItem adds item to cart
func (r *orderRepository) AddCartItem(ctx context.Context, item *models.CartItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

// UpdateCartItem updates cart item
func (r *orderRepository) UpdateCartItem(ctx context.Context, item *models.CartItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

// RemoveCartItem removes item from cart
func (r *orderRepository) RemoveCartItem(ctx context.Context, cartID, productID, skuCode string) error {
	return r.db.WithContext(ctx).
		Where("cart_id = ? AND product_id = ? AND sku_code = ?", cartID, productID, skuCode).
		Delete(&models.CartItem{}).Error
}
