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
	_, err = NewMerchant("", "Test Store", "slug")
	assert.Error(t, err)
}

func TestMerchantApprove(t *testing.T) {
	merchant, _ := NewMerchant("user-123", "Test Store", "test-store")
	merchant.Approve("Verified business")

	assert.Equal(t, MerchantStatusApproved, merchant.Status)
	assert.Equal(t, "Verified business", merchant.StatusNote)
	assert.NotNil(t, merchant.ApprovedAt)
}

func TestMerchantReject(t *testing.T) {
	merchant, _ := NewMerchant("user-123", "Test Store", "test-store")
	merchant.Reject("Invalid documents")

	assert.Equal(t, MerchantStatusRejected, merchant.Status)
	assert.Equal(t, "Invalid documents", merchant.StatusNote)
}

func TestMerchantSuspend(t *testing.T) {
	merchant, _ := NewMerchant("user-123", "Test Store", "test-store")
	merchant.Suspend("Policy violation")

	assert.Equal(t, MerchantStatusSuspended, merchant.Status)
	assert.Equal(t, "Policy violation", merchant.StatusNote)
}

func TestMerchantCanSell(t *testing.T) {
	merchant, _ := NewMerchant("user-123", "Test Store", "test-store")
	assert.False(t, merchant.CanSell())

	merchant.Status = MerchantStatusApproved
	assert.True(t, merchant.CanSell())

	merchant.Status = MerchantStatusSuspended
	assert.False(t, merchant.CanSell())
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

func TestSettlementMarkAsProcessing(t *testing.T) {
	settlement, _ := NewSettlement("merchant-123", 10000, 8000, 2000)
	settlement.MarkAsProcessing()

	assert.Equal(t, SettlementStatusProcessing, settlement.Status)
}

func TestSettlementMarkAsCompleted(t *testing.T) {
	settlement, _ := NewSettlement("merchant-123", 10000, 8000, 2000)
	settlement.MarkAsCompleted("tx-hash-123")

	assert.Equal(t, SettlementStatusCompleted, settlement.Status)
	assert.Equal(t, "tx-hash-123", settlement.TxHash)
	assert.NotNil(t, settlement.CompletedAt)
}

func TestSettlementMarkAsFailed(t *testing.T) {
	settlement, _ := NewSettlement("merchant-123", 10000, 8000, 2000)
	settlement.MarkAsFailed()

	assert.Equal(t, SettlementStatusFailed, settlement.Status)
}

func TestNewSettlementWithEmptyMerchantID(t *testing.T) {
	_, err := NewSettlement("", 10000, 8000, 2000)
	assert.Error(t, err)
}

func TestNewSettlementWithInvalidAmount(t *testing.T) {
	_, err := NewSettlement("merchant-123", 0, 0, 0)
	assert.Error(t, err)

	_, err = NewSettlement("merchant-123", -100, 0, 0)
	assert.Error(t, err)
}

func TestNewMerchantAutoGenerateSlug(t *testing.T) {
	merchant, _ := NewMerchant("user-123", "Test Store", "")
	assert.NotEmpty(t, merchant.Slug)
	assert.Contains(t, merchant.Slug, "test-store")
}
