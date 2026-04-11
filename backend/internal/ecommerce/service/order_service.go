// Package service provides business logic for ecommerce module
package service

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
)

// OrderService defines the interface for order business logic
type OrderService interface {
	// Cart operations
	GetCart(ctx context.Context, userID string) (*models.Cart, error)
	AddToCart(ctx context.Context, userID string, req AddToCartRequest) (*models.CartItem, error)
	UpdateCartItem(ctx context.Context, userID string, productID, skuCode string, quantity int) error
	RemoveFromCart(ctx context.Context, userID string, productID, skuCode string) error
	ClearCart(ctx context.Context, userID string) error

	// Order operations
	CreateOrder(ctx context.Context, req CreateOrderRequest) (*models.Order, error)
	GetOrder(ctx context.Context, orderID string) (*models.Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	ListOrders(ctx context.Context, userID string, page, pageSize int) ([]models.Order, int64, error)
	ListMerchantOrders(ctx context.Context, merchantID string, page, pageSize int) ([]models.Order, int64, error)

	// Order status
	UpdateOrderStatus(ctx context.Context, orderID string, status models.OrderStatus, note string) error
	CancelOrder(ctx context.Context, orderID string, reason string) error
	RefundOrder(ctx context.Context, orderID string, amount int64, reason string) error
}

// AddToCartRequest represents add to cart request
type AddToCartRequest struct {
	ProductID   string `json:"product_id" binding:"required"`
	SKUCode     string `json:"sku_code"`
	ProductName string `json:"product_name" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	UnitPrice   int64  `json:"unit_price" binding:"required,min=0"`
}

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	UserID       string          `json:"user_id" binding:"required"`
	MerchantID   string          `json:"merchant_id" binding:"required"`
	Items        []OrderItemReq  `json:"items" binding:"required,min=1"`
	ShippingFee  int64           `json:"shipping_fee"`
	CouponCode   string          `json:"coupon_code"`
	Address      OrderAddressReq `json:"address" binding:"required"`
}

// OrderItemReq represents order item request
type OrderItemReq struct {
	ProductID    string `json:"product_id" binding:"required"`
	SKUCode      string `json:"sku_code"`
	ProductName  string `json:"product_name" binding:"required"`
	ProductImage string `json:"product_image"`
	Quantity     int    `json:"quantity" binding:"required,min=1"`
	UnitPrice    int64  `json:"unit_price" binding:"required,min=0"`
}

// OrderAddressReq represents order address request
type OrderAddressReq struct {
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Country  string `json:"country"`
	Province string `json:"province"`
	City     string `json:"city"`
	District string `json:"district"`
	Street   string `json:"street" binding:"required"`
	ZipCode  string `json:"zip_code"`
}

// orderService implements OrderService
type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// GetCart gets user's cart
func (s *orderService) GetCart(ctx context.Context, userID string) (*models.Cart, error) {
	cart, err := s.orderRepo.GetCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		// Create new cart if not exists
		cart = models.NewCart(userID)
		if err := s.orderRepo.CreateCart(ctx, cart); err != nil {
			return nil, err
		}
	}
	return cart, nil
}

// AddToCart adds item to cart
func (s *orderService) AddToCart(ctx context.Context, userID string, req AddToCartRequest) (*models.CartItem, error) {
	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	item, err := cart.AddItem(req.ProductID, req.SKUCode, req.ProductName, req.Quantity, req.UnitPrice)
	if err != nil {
		return nil, err
	}

	// Check if item already exists in DB
	if err := s.orderRepo.AddCartItem(ctx, item); err != nil {
		return nil, err
	}

	// Update cart total
	if err := s.orderRepo.UpdateCart(ctx, cart); err != nil {
		return nil, err
	}

	return item, nil
}

// UpdateCartItem updates cart item quantity
func (s *orderService) UpdateCartItem(ctx context.Context, userID string, productID, skuCode string, quantity int) error {
	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return err
	}

	if err := cart.UpdateItemQuantity(productID, skuCode, quantity); err != nil {
		return err
	}

	return s.orderRepo.UpdateCart(ctx, cart)
}

// RemoveFromCart removes item from cart
func (s *orderService) RemoveFromCart(ctx context.Context, userID string, productID, skuCode string) error {
	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return err
	}

	if err := cart.RemoveItem(productID, skuCode); err != nil {
		return err
	}

	return s.orderRepo.UpdateCart(ctx, cart)
}

// ClearCart clears user's cart
func (s *orderService) ClearCart(ctx context.Context, userID string) error {
	return s.orderRepo.ClearCart(ctx, userID)
}

// CreateOrder creates a new order
func (s *orderService) CreateOrder(ctx context.Context, req CreateOrderRequest) (*models.Order, error) {
	// Build order items
	var orderItems []models.OrderItem
	var subtotal int64

	for _, item := range req.Items {
		orderItem := models.OrderItem{
			ProductID:    item.ProductID,
			SKUCode:      item.SKUCode,
			ProductName:  item.ProductName,
			ProductImage: item.ProductImage,
			Quantity:     item.Quantity,
			UnitPrice:    item.UnitPrice,
			Subtotal:     int64(item.Quantity) * item.UnitPrice,
		}
		orderItems = append(orderItems, orderItem)
		subtotal += orderItem.Subtotal
	}

	// Calculate total
	total := subtotal + req.ShippingFee

	// Create order
	order, err := models.NewOrder(req.UserID, req.MerchantID, orderItems, subtotal, 0, total)
	if err != nil {
		return nil, err
	}

	order.ShippingFee = req.ShippingFee

	// Set address
	order.Address = &models.OrderAddress{
		ID:       order.ID, // Same ID as order for 1:1 relationship
		OrderID:  order.ID,
		Name:     req.Address.Name,
		Phone:    req.Address.Phone,
		Country:  req.Address.Country,
		Province: req.Address.Province,
		City:     req.Address.City,
		District: req.Address.District,
		Street:   req.Address.Street,
		ZipCode:  req.Address.ZipCode,
	}

	// Reserve stock for each item
	for _, item := range orderItems {
		if item.SKUCode != "" {
			if err := s.productRepo.ReserveStock(ctx, item.SKUCode, item.Quantity); err != nil {
				// Release already reserved stock
				for _, reserved := range orderItems {
					if reserved.SKUCode != "" {
						s.productRepo.ReleaseStock(ctx, reserved.SKUCode, reserved.Quantity)
					}
				}
				return nil, err
			}
		}
	}

	// Save order
	if err := s.orderRepo.Create(ctx, order); err != nil {
		// Release reserved stock
		for _, item := range orderItems {
			if item.SKUCode != "" {
				s.productRepo.ReleaseStock(ctx, item.SKUCode, item.Quantity)
			}
		}
		return nil, err
	}

	return order, nil
}

// GetOrder gets order by ID
func (s *orderService) GetOrder(ctx context.Context, orderID string) (*models.Order, error) {
	return s.orderRepo.GetByID(ctx, orderID)
}

// GetOrderByNumber gets order by order number
func (s *orderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	return s.orderRepo.GetByOrderNumber(ctx, orderNumber)
}

// ListOrders lists orders by user
func (s *orderService) ListOrders(ctx context.Context, userID string, page, pageSize int) ([]models.Order, int64, error) {
	return s.orderRepo.ListByUser(ctx, userID, page, pageSize)
}

// ListMerchantOrders lists orders by merchant
func (s *orderService) ListMerchantOrders(ctx context.Context, merchantID string, page, pageSize int) ([]models.Order, int64, error) {
	return s.orderRepo.ListByMerchant(ctx, merchantID, page, pageSize)
}

// UpdateOrderStatus updates order status
func (s *orderService) UpdateOrderStatus(ctx context.Context, orderID string, status models.OrderStatus, note string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	if !order.CanTransitionTo(status) {
		return errors.New("invalid status transition")
	}

	return order.TransitionTo(status, note)
}

// CancelOrder cancels an order
func (s *orderService) CancelOrder(ctx context.Context, orderID string, reason string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	if !order.CanCancel() {
		return errors.New("order cannot be cancelled")
	}

	// Release reserved stock
	for _, item := range order.Items {
		if item.SKUCode != "" {
			s.productRepo.ReleaseStock(ctx, item.SKUCode, item.Quantity)
		}
	}

	return order.TransitionTo(models.OrderStatusCancelled, reason)
}

// RefundOrder refunds an order
func (s *orderService) RefundOrder(ctx context.Context, orderID string, amount int64, reason string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	if !order.CanRefund() {
		return errors.New("order cannot be refunded")
	}

	order.RefundAmount = amount
	order.RefundReason = reason

	return order.TransitionTo(models.OrderStatusRefunding, reason)
}
