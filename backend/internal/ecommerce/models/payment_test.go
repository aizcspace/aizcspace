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
	assert.Equal(t, int64(200), payment.PlatformFee) // 20%
	assert.Equal(t, int64(800), payment.MerchantFee) // 80%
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

func TestPaymentMarkAsProcessing(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)

	err := payment.MarkAsProcessing("tx-hash-123")
	assert.NoError(t, err)
	assert.Equal(t, PaymentStatusProcessing, payment.Status)
	assert.Equal(t, "tx-hash-123", payment.TxHash)
}

func TestPaymentMarkAsCompleted(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	payment.MarkAsProcessing("tx-hash-123")

	err := payment.MarkAsCompleted(6)
	assert.NoError(t, err)
	assert.Equal(t, PaymentStatusCompleted, payment.Status)
	assert.Equal(t, 6, payment.Confirmations)
	assert.NotNil(t, payment.CompletedAt)
}

func TestPaymentMarkAsFailed(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)

	err := payment.MarkAsFailed("INSUFFICIENT_FUNDS", "Insufficient balance")
	assert.NoError(t, err)
	assert.Equal(t, PaymentStatusFailed, payment.Status)
	assert.Equal(t, "INSUFFICIENT_FUNDS", payment.ErrorCode)
	assert.Equal(t, "Insufficient balance", payment.ErrorMessage)
}

func TestPaymentMarkAsRefunded(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	payment.MarkAsProcessing("tx-hash-123")
	payment.MarkAsCompleted(6)

	err := payment.MarkAsRefunded()
	assert.NoError(t, err)
	assert.Equal(t, PaymentStatusRefunded, payment.Status)
}

func TestPaymentIsCompleted(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	assert.False(t, payment.IsCompleted())

	payment.Status = PaymentStatusCompleted
	assert.True(t, payment.IsCompleted())
}

func TestPaymentIsFinal(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	assert.False(t, payment.IsFinal())

	payment.Status = PaymentStatusCompleted
	assert.True(t, payment.IsFinal())

	payment.Status = PaymentStatusFailed
	assert.True(t, payment.IsFinal())

	payment.Status = PaymentStatusRefunded
	assert.True(t, payment.IsFinal())
}

func TestNewPaymentWithEmptyOrderID(t *testing.T) {
	_, err := NewPayment("", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	assert.Error(t, err)
}

func TestNewPaymentWithEmptyUserID(t *testing.T) {
	_, err := NewPayment("order-123", "", "merchant-123", 1000, PaymentMethodAIZC)
	assert.Error(t, err)
}

func TestNewPaymentWithEmptyMerchantID(t *testing.T) {
	_, err := NewPayment("order-123", "user-123", "", 1000, PaymentMethodAIZC)
	assert.Error(t, err)
}

func TestNewPaymentWithInvalidAmount(t *testing.T) {
	_, err := NewPayment("order-123", "user-123", "merchant-123", 0, PaymentMethodAIZC)
	assert.Error(t, err)

	_, err = NewPayment("order-123", "user-123", "merchant-123", -100, PaymentMethodAIZC)
	assert.Error(t, err)
}

func TestPaymentInvalidTransition(t *testing.T) {
	payment, _ := NewPayment("order-123", "user-123", "merchant-123", 1000, PaymentMethodAIZC)
	payment.Status = PaymentStatusCompleted

	err := payment.MarkAsProcessing("tx-hash")
	assert.Error(t, err)
}
