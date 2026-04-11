package models

import (
	"testing"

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

	// Paid -> Processing
	assert.True(t, order.CanTransitionTo(OrderStatusProcessing))
	order.Status = OrderStatusProcessing

	// Processing -> Shipped
	assert.True(t, order.CanTransitionTo(OrderStatusShipped))
	order.Status = OrderStatusShipped

	// Shipped -> Delivered
	assert.True(t, order.CanTransitionTo(OrderStatusDelivered))

	// Cannot go back
	assert.False(t, order.CanTransitionTo(OrderStatusPending))
}

func TestOrderTransitionTo(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	order, _ := NewOrder("user-123", "merchant-123", items, 1000, 0, 1000)

	err := order.TransitionTo(OrderStatusPaid, "Payment received")
	assert.NoError(t, err)
	assert.Equal(t, OrderStatusPaid, order.Status)
	assert.Equal(t, "paid", order.PaymentStatus)
	assert.NotNil(t, order.PaidAt)

	// Invalid transition
	err = order.TransitionTo(OrderStatusPending, "Should fail")
	assert.Error(t, err)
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

func TestCartUpdateItemQuantity(t *testing.T) {
	cart := NewCart("user-123")
	cart.AddItem("prod-1", "SKU-001", "Product 1", 2, 1000)

	err := cart.UpdateItemQuantity("prod-1", "SKU-001", 5)
	assert.NoError(t, err)
	assert.Equal(t, 5, cart.Items[0].Quantity)
	assert.Equal(t, int64(5000), cart.Items[0].Subtotal)

	// Update to 0 should remove item
	err = cart.UpdateItemQuantity("prod-1", "SKU-001", 0)
	assert.NoError(t, err)
	assert.Empty(t, cart.Items)
}

func TestCartClear(t *testing.T) {
	cart := NewCart("user-123")
	cart.AddItem("prod-1", "SKU-001", "Product 1", 2, 1000)

	cart.Clear()
	assert.Empty(t, cart.Items)
	assert.Equal(t, int64(0), cart.TotalAmount)
}

func TestOrderCanCancel(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	order, _ := NewOrder("user-123", "merchant-123", items, 1000, 0, 1000)
	assert.True(t, order.CanCancel())

	order.Status = OrderStatusPaid
	assert.True(t, order.CanCancel())

	order.Status = OrderStatusShipped
	assert.False(t, order.CanCancel())
}

func TestOrderCanRefund(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	order, _ := NewOrder("user-123", "merchant-123", items, 1000, 0, 1000)
	assert.False(t, order.CanRefund())

	order.Status = OrderStatusPaid
	assert.True(t, order.CanRefund())

	order.Status = OrderStatusCompleted
	assert.True(t, order.CanRefund())
}

func TestNewOrderWithEmptyUserID(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	_, err := NewOrder("", "merchant-123", items, 1000, 0, 1000)
	assert.Error(t, err)
}

func TestNewOrderWithEmptyMerchantID(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	_, err := NewOrder("user-123", "", items, 1000, 0, 1000)
	assert.Error(t, err)
}

func TestNewOrderWithNoItems(t *testing.T) {
	_, err := NewOrder("user-123", "merchant-123", []OrderItem{}, 1000, 0, 1000)
	assert.Error(t, err)
}

func TestNewOrderWithInvalidTotal(t *testing.T) {
	items := []OrderItem{{ProductID: "prod-1", Quantity: 1, UnitPrice: 1000}}
	_, err := NewOrder("user-123", "merchant-123", items, 1000, 0, 0)
	assert.Error(t, err)
}

func TestCartAddItemWithInvalidQuantity(t *testing.T) {
	cart := NewCart("user-123")
	_, err := cart.AddItem("prod-1", "SKU-001", "Product", 0, 1000)
	assert.Error(t, err)
}

func TestGenerateOrderNumber(t *testing.T) {
	orderNum := generateOrderNumber()
	assert.True(t, len(orderNum) > 0)
	assert.Contains(t, orderNum, "ORD")
}
