// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"    // 待付款
	OrderStatusPaid       OrderStatus = "paid"       // 已付款
	OrderStatusProcessing OrderStatus = "processing" // 处理中
	OrderStatusShipped    OrderStatus = "shipped"    // 已发货
	OrderStatusDelivered  OrderStatus = "delivered"  // 已送达
	OrderStatusCompleted  OrderStatus = "completed"  // 已完成
	OrderStatusCancelled  OrderStatus = "cancelled"  // 已取消
	OrderStatusRefunding  OrderStatus = "refunding"  // 退款中
	OrderStatusRefunded   OrderStatus = "refunded"   // 已退款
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
	ID         string      `json:"id" gorm:"primaryKey;type:uuid"`
	OrderNumber string     `json:"order_number" gorm:"uniqueIndex;not null"`
	UserID     string      `json:"user_id" gorm:"index;not null"`
	MerchantID string      `json:"merchant_id" gorm:"index;not null"`

	// Amounts (in smallest unit)
	Subtotal       int64 `json:"subtotal" gorm:"not null"`
	DiscountAmount int64 `json:"discount_amount" gorm:"default:0"`
	ShippingFee    int64 `json:"shipping_fee" gorm:"default:0"`
	TaxAmount      int64 `json:"tax_amount" gorm:"default:0"`
	TotalAmount    int64 `json:"total_amount" gorm:"not null"`

	// Status
	Status     OrderStatus `json:"status" gorm:"default:pending;index"`
	StatusNote string      `json:"status_note"`

	// Payment
	PaymentMethod string     `json:"payment_method"`
	PaymentStatus string     `json:"payment_status" gorm:"default:'unpaid'"`
	PaidAt        *time.Time `json:"paid_at"`
	PaymentTxID   string     `json:"payment_tx_id"`

	// Shipping
	ShippingMethod string     `json:"shipping_method"`
	TrackingNumber string     `json:"tracking_number"`
	ShippedAt      *time.Time `json:"shipped_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`

	// Refund
	RefundAmount int64      `json:"refund_amount" gorm:"default:0"`
	RefundReason string     `json:"refund_reason"`
	RefundedAt   *time.Time `json:"refunded_at"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	CompletedAt *time.Time     `json:"completed_at"`
	CancelledAt *time.Time     `json:"cancelled_at"`

	// Relationships
	Items   []OrderItem   `json:"items,omitempty" gorm:"foreignKey:OrderID"`
	Address *OrderAddress `json:"address,omitempty" gorm:"foreignKey:OrderID"`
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
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID      string    `json:"order_id" gorm:"index;not null"`
	ProductID    string    `json:"product_id" gorm:"index;not null"`
	SKUCode      string    `json:"sku_code"`
	ProductName  string    `json:"product_name" gorm:"not null"`
	ProductImage string    `json:"product_image"`
	Quantity     int       `json:"quantity" gorm:"not null"`
	UnitPrice    int64     `json:"unit_price" gorm:"not null"`
	Subtotal     int64     `json:"subtotal" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name
func (OrderItem) TableName() string {
	return "ecommerce_order_items"
}

// OrderAddress represents shipping address for an order
type OrderAddress struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID   string    `json:"order_id" gorm:"uniqueIndex;not null"`
	Name      string    `json:"name" gorm:"not null"`
	Phone     string    `json:"phone" gorm:"not null"`
	Country   string    `json:"country"`
	Province  string    `json:"province"`
	City      string    `json:"city"`
	District  string    `json:"district"`
	Street    string    `json:"street"`
	ZipCode   string    `json:"zip_code"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (OrderAddress) TableName() string {
	return "ecommerce_order_addresses"
}

// Cart represents a shopping cart
type Cart struct {
	ID          string     `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string     `json:"user_id" gorm:"uniqueIndex;not null"`
	Items       []CartItem `json:"items,omitempty" gorm:"foreignKey:CartID"`
	TotalAmount int64      `json:"total_amount" gorm:"default:0"`
	Currency    string     `json:"currency" gorm:"default:'AIZC'"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name
func (Cart) TableName() string {
	return "ecommerce_carts"
}

// NewCart creates a new cart
func NewCart(userID string) *Cart {
	now := time.Now()
	return &Cart{
		ID:          uuid.New().String(),
		UserID:      userID,
		Items:       make([]CartItem, 0),
		TotalAmount: 0,
		Currency:    "AIZC",
		CreatedAt:   now,
		UpdatedAt:   now,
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
