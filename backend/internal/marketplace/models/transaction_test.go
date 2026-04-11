package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTransaction(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		resourceID  string
		ownerID     string
		amount      int64
		paymentType PaymentType
		wantErr     bool
	}{
		{
			name:        "valid one-time purchase",
			userID:      "user-1",
			resourceID:  "resource-1",
			ownerID:     "owner-1",
			amount:      1000,
			paymentType: PaymentTypeOneTime,
			wantErr:     false,
		},
		{
			name:        "valid monthly subscription",
			userID:      "user-1",
			resourceID:  "resource-1",
			ownerID:     "owner-1",
			amount:      5000,
			paymentType: PaymentTypeMonthly,
			wantErr:     false,
		},
		{
			name:        "valid yearly subscription",
			userID:      "user-1",
			resourceID:  "resource-1",
			ownerID:     "owner-1",
			amount:      50000,
			paymentType: PaymentTypeYearly,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := NewTransaction(tt.userID, tt.resourceID, tt.ownerID, tt.amount, tt.paymentType)

			assert.NotEmpty(t, tx.ID)
			assert.Equal(t, tt.userID, tx.UserID)
			assert.Equal(t, tt.resourceID, tx.ResourceID)
			assert.Equal(t, tt.ownerID, tx.OwnerID)
			assert.Equal(t, tt.amount, tx.Amount)
			assert.Equal(t, tt.paymentType, tx.Type)
			assert.Equal(t, TransactionStatusPending, tx.Status)

			// Check fee calculation (20% platform fee)
			expectedPlatformFee := int64(float64(tt.amount) * 0.2)
			expectedDeveloperFee := tt.amount - expectedPlatformFee
			assert.Equal(t, expectedPlatformFee, tx.PlatformFee)
			assert.Equal(t, expectedDeveloperFee, tx.DeveloperFee)
		})
	}
}

func TestTransaction_IsValid(t *testing.T) {
	tests := []struct {
		name string
		tx   *Transaction
		want bool
	}{
		{
			name: "valid transaction",
			tx:   NewTransaction("user-1", "resource-1", "owner-1", 1000, PaymentTypeOneTime),
			want: true,
		},
		{
			name: "invalid - zero amount",
			tx:   NewTransaction("user-1", "resource-1", "owner-1", 0, PaymentTypeOneTime),
			want: false,
		},
		{
			name: "invalid - negative amount",
			tx:   NewTransaction("user-1", "resource-1", "owner-1", -100, PaymentTypeOneTime),
			want: false,
		},
		{
			name: "invalid - empty user ID",
			tx:   NewTransaction("", "resource-1", "owner-1", 1000, PaymentTypeOneTime),
			want: false,
		},
		{
			name: "invalid - empty resource ID",
			tx:   NewTransaction("user-1", "", "owner-1", 1000, PaymentTypeOneTime),
			want: false,
		},
		{
			name: "invalid - empty owner ID",
			tx:   NewTransaction("user-1", "resource-1", "", 1000, PaymentTypeOneTime),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tx.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTransaction_CanRefund(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name string
		tx   *Transaction
		want bool
	}{
		{
			name: "can refund - completed",
			tx: &Transaction{
				Status:       TransactionStatusCompleted,
				CompletedAt:  &now,
				RefundTxHash: "",
			},
			want: true,
		},
		{
			name: "cannot refund - pending",
			tx: &Transaction{
				Status:       TransactionStatusPending,
				RefundTxHash: "",
			},
			want: false,
		},
		{
			name: "cannot refund - failed",
			tx: &Transaction{
				Status:       TransactionStatusFailed,
				RefundTxHash: "",
			},
			want: false,
		},
		{
			name: "cannot refund - already refunded",
			tx: &Transaction{
				Status:       TransactionStatusCompleted,
				CompletedAt:  &now,
				RefundTxHash: "0x123",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tx.CanRefund()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTransaction_IsSubscription(t *testing.T) {
	tests := []struct {
		name string
		tx   *Transaction
		want bool
	}{
		{
			name: "is monthly subscription",
			tx:   &Transaction{Type: PaymentTypeMonthly},
			want: true,
		},
		{
			name: "is yearly subscription",
			tx:   &Transaction{Type: PaymentTypeYearly},
			want: true,
		},
		{
			name: "is not subscription - one time",
			tx:   &Transaction{Type: PaymentTypeOneTime},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tx.IsSubscription()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTransaction_CalculateExpiryDate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name string
		tx   *Transaction
		want *time.Time
	}{
		{
			name: "one time - no expiry",
			tx: &Transaction{
				Type:      PaymentTypeOneTime,
				CreatedAt: now,
			},
			want: nil,
		},
		{
			name: "monthly subscription",
			tx: &Transaction{
				Type:      PaymentTypeMonthly,
				CreatedAt: now,
			},
			want: func() *time.Time {
				expiry := now.AddDate(0, 1, 0)
				return &expiry
			}(),
		},
		{
			name: "yearly subscription",
			tx: &Transaction{
				Type:      PaymentTypeYearly,
				CreatedAt: now,
			},
			want: func() *time.Time {
				expiry := now.AddDate(1, 0, 0)
				return &expiry
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tx.CalculateExpiryDate()
			if tt.want == nil {
				assert.Nil(t, got)
			} else {
				assert.NotNil(t, got)
				// Allow 1 second tolerance for time comparison
				assert.WithinDuration(t, *tt.want, *got, time.Second)
			}
		})
	}
}

func TestTransaction_TableName(t *testing.T) {
	tx := Transaction{}
	assert.Equal(t, "marketplace_transactions", tx.TableName())
}

func TestUserPurchase_TableName(t *testing.T) {
	purchase := UserPurchase{}
	assert.Equal(t, "marketplace_user_purchases", purchase.TableName())
}

func TestRefundRequest_TableName(t *testing.T) {
	refund := RefundRequest{}
	assert.Equal(t, "marketplace_refund_requests", refund.TableName())
}
