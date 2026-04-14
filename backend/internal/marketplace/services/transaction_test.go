package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/models"
)

func TestTransactionService_CreateTransaction(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tests := []struct {
		name    string
		tx      *models.Transaction
		wantErr bool
	}{
		{
			name: "valid transaction",
			tx:   models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime),
			wantErr: false,
		},
		{
			name:    "nil transaction",
			tx:      nil,
			wantErr: true,
		},
		{
			name: "invalid transaction - empty user",
			tx: func() *models.Transaction {
				tx := models.NewTransaction("", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
				return tx
			}(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.tx != nil && tt.tx.UserID != "" {
				repo.On("Create", ctx, tt.tx).Return(nil).Once()
			}

			err := service.CreateTransaction(ctx, tt.tx)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestTransactionService_GetTransaction(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("existing transaction", func(t *testing.T) {
		expectedTx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		repo.On("GetByID", ctx, "tx-1").Return(expectedTx, nil).Once()

		tx, err := service.GetTransaction(ctx, "tx-1")

		assert.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, expectedTx.UserID, tx.UserID)
		repo.AssertExpectations(t)
	})

	t.Run("non-existing transaction", func(t *testing.T) {
		repo.On("GetByID", ctx, "tx-2").Return(nil, nil).Once()

		tx, err := service.GetTransaction(ctx, "tx-2")

		assert.NoError(t, err)
		assert.Nil(t, tx)
		repo.AssertExpectations(t)
	})

	t.Run("empty transaction ID", func(t *testing.T) {
		tx, err := service.GetTransaction(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, tx)
	})
}

func TestTransactionService_GetTransactionByHash(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("existing transaction", func(t *testing.T) {
		expectedTx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		expectedTx.TxHash = "0x123"
		repo.On("GetByTxHash", ctx, "0x123").Return(expectedTx, nil).Once()

		tx, err := service.GetTransactionByHash(ctx, "0x123")

		assert.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, "0x123", tx.TxHash)
		repo.AssertExpectations(t)
	})

	t.Run("empty hash", func(t *testing.T) {
		tx, err := service.GetTransactionByHash(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, tx)
	})
}

func TestTransactionService_UpdateTransaction(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("valid update", func(t *testing.T) {
		tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		repo.On("Update", ctx, tx).Return(nil).Once()

		err := service.UpdateTransaction(ctx, tx)

		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("nil transaction", func(t *testing.T) {
		err := service.UpdateTransaction(ctx, nil)

		assert.Error(t, err)
	})

	t.Run("empty ID", func(t *testing.T) {
		tx := &models.Transaction{
			ID: "",
		}

		err := service.UpdateTransaction(ctx, tx)

		assert.Error(t, err)
	})
}

func TestTransactionService_GetResourceStats(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("valid resource ID", func(t *testing.T) {
		repo.On("GetResourceStats", ctx, "resource-1").Return(&models.TransactionResourceStats{
			ResourceID:    "resource-1",
			TotalSales:    10,
			TotalRevenue:  10000,
		}, nil).Once()

		stats, err := service.GetResourceStats(ctx, "resource-1")

		assert.NoError(t, err)
		assert.NotNil(t, stats)
		assert.Equal(t, "resource-1", stats.ResourceID)
		repo.AssertExpectations(t)
	})

	t.Run("empty resource ID", func(t *testing.T) {
		stats, err := service.GetResourceStats(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, stats)
	})
}

func TestTransactionService_GetDeveloperStats(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("valid developer ID", func(t *testing.T) {
		now := time.Now()
		repo.On("GetDeveloperStats", ctx, "developer-1", &now, &now).Return(&DeveloperStats{
			DeveloperID:      "developer-1",
			TotalSales:       5,
			TotalRevenue:     5000,
			PlatformRevenue:  1000,
			DeveloperRevenue: 4000,
			PeriodStart:      now,
			PeriodEnd:        now,
		}, nil).Once()

		stats, err := service.GetDeveloperStats(ctx, "developer-1", &now, &now)

		assert.NoError(t, err)
		assert.NotNil(t, stats)
		assert.Equal(t, "developer-1", stats.DeveloperID)
		repo.AssertExpectations(t)
	})

	t.Run("empty developer ID", func(t *testing.T) {
		stats, err := service.GetDeveloperStats(ctx, "", nil, nil)

		assert.Error(t, err)
		assert.Nil(t, stats)
	})
}

func TestTransactionService_GetPlatformStats(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	now := time.Now()
	repo.On("GetPlatformStats", ctx, &now, &now).Return(&PlatformStats{
		TotalTransactions:  100,
		TotalVolume:        100000,
		TotalPlatformFee:   20000,
		TotalDeveloperFee:  80000,
		TotalRefunds:       0,
		TotalRefundAmount:  0,
		PeriodStart:        now,
		PeriodEnd:          now,
	}, nil).Once()

	stats, err := service.GetPlatformStats(ctx, &now, &now)

	assert.NoError(t, err)
	assert.NotNil(t, stats)
	repo.AssertExpectations(t)
}

func TestTransactionService_CancelTransaction(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("cancel pending transaction", func(t *testing.T) {
		tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		tx.Status = models.TransactionStatusPending

		repo.On("GetByID", ctx, "tx-1").Return(tx, nil).Once()
		repo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil).Once()

		err := service.CancelTransaction(ctx, "tx-1", "User cancelled")

		assert.NoError(t, err)
		assert.Equal(t, models.TransactionStatusFailed, tx.Status)
		assert.Equal(t, "User cancelled", tx.RefundReason)
		repo.AssertExpectations(t)
	})

	t.Run("cancel non-pending transaction", func(t *testing.T) {
		tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		tx.Status = models.TransactionStatusCompleted

		repo.On("GetByID", ctx, "tx-1").Return(tx, nil).Once()

		err := service.CancelTransaction(ctx, "tx-1", "User cancelled")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only pending transactions can be cancelled")
		repo.AssertExpectations(t)
	})

	t.Run("transaction not found", func(t *testing.T) {
		repo.On("GetByID", ctx, "tx-1").Return(nil, nil).Once()

		err := service.CancelTransaction(ctx, "tx-1", "User cancelled")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
		repo.AssertExpectations(t)
	})

	t.Run("empty transaction ID", func(t *testing.T) {
		err := service.CancelTransaction(ctx, "", "User cancelled")

		assert.Error(t, err)
	})
}

func TestTransactionService_RetryTransaction(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	t.Run("retry failed transaction", func(t *testing.T) {
		tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		tx.Status = models.TransactionStatusFailed
		tx.TxHash = "0xoldhash"

		repo.On("GetByID", ctx, "tx-1").Return(tx, nil).Once()
		repo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil).Once()

		err := service.RetryTransaction(ctx, "tx-1")

		assert.NoError(t, err)
		assert.Equal(t, models.TransactionStatusPending, tx.Status)
		assert.Equal(t, "", tx.TxHash)
		repo.AssertExpectations(t)
	})

	t.Run("retry non-failed transaction", func(t *testing.T) {
		tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
		tx.Status = models.TransactionStatusCompleted

		repo.On("GetByID", ctx, "tx-1").Return(tx, nil).Once()

		err := service.RetryTransaction(ctx, "tx-1")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only failed transactions can be retried")
		repo.AssertExpectations(t)
	})

	t.Run("transaction not found", func(t *testing.T) {
		repo.On("GetByID", ctx, "tx-1").Return(nil, errors.New("not found")).Once()

		err := service.RetryTransaction(ctx, "tx-1")

		assert.Error(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("empty transaction ID", func(t *testing.T) {
		err := service.RetryTransaction(ctx, "")

		assert.Error(t, err)
	})
}

func TestTransactionService_ListTransactions(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tests := []struct {
		name    string
		options TransactionListOptions
		wantErr bool
	}{
		{
			name: "default pagination",
			options: TransactionListOptions{
				UserID: "user-1",
			},
			wantErr: true, // Not implemented yet
		},
		{
			name: "with custom limit",
			options: TransactionListOptions{
				UserID: "user-1",
				Limit:  50,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				repo.On("ListByFilter", ctx, mock.AnythingOfType("TransactionFilter")).Return(nil, int64(0), errors.New("list error")).Once()
			}

			_, err := service.ListTransactions(ctx, tt.options)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestTransactionService_CountTransactions(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	options := TransactionListOptions{
		UserID: "user-1",
	}

	repo.On("CountByFilter", ctx, mock.Anything).Return(int64(5), nil).Once()

	count, err := service.CountTransactions(ctx, options)

	assert.NoError(t, err)
	assert.Equal(t, int64(5), count)
	repo.AssertExpectations(t)
}

func TestTransactionService_GetUserTransactions(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
	repo.On("ListByUser", ctx, "user-1", 0, 10).Return([]*models.Transaction{tx}, int64(1), nil).Once()

	result, err := service.GetUserTransactions(ctx, "user-1", 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "user-1", result[0].UserID)
	repo.AssertExpectations(t)
}

func TestTransactionService_GetUserTransactionsByStatus(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
	tx.Status = models.TransactionStatusCompleted
	repo.On("ListByStatus", ctx, models.TransactionStatusCompleted, 0, 10).Return([]*models.Transaction{tx}, int64(1), nil).Once()

	result, err := service.GetUserTransactionsByStatus(ctx, "user-1", models.TransactionStatusCompleted, 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, models.TransactionStatusCompleted, result[0].Status)
	repo.AssertExpectations(t)
}

func TestTransactionService_GetResourceTransactions(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
	repo.On("ListByResource", ctx, "resource-1", 0, 10).Return([]*models.Transaction{tx}, int64(1), nil).Once()

	result, err := service.GetResourceTransactions(ctx, "resource-1", 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "resource-1", result[0].ResourceID)
	repo.AssertExpectations(t)
}

func TestTransactionService_GetPendingTransactions(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
	tx.Status = models.TransactionStatusPending
	repo.On("ListByStatus", ctx, models.TransactionStatusPending, 0, 100).Return([]*models.Transaction{tx}, int64(1), nil).Once()

	result, err := service.GetPendingTransactions(ctx, 100)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, models.TransactionStatusPending, result[0].Status)
	repo.AssertExpectations(t)
}

func TestTransactionService_GetTransactionsNeedingSettlement(t *testing.T) {
	repo := new(mockTransactionRepository)
	service := NewTransactionService(repo)
	ctx := context.Background()

	now := time.Now()
	tx := models.NewTransaction("user-1", "resource-1", "owner-1", 1000, models.PaymentTypeOneTime)
	repo.On("ListNeedingSettlement", ctx, now, 100).Return([]*models.Transaction{tx}, nil).Once()

	result, err := service.GetTransactionsNeedingSettlement(ctx, now, 100)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	repo.AssertExpectations(t)
}
