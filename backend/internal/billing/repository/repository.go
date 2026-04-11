// Package repository provides billing data access
package repository

import (
	"context"

	"gaas-platform/backend/internal/billing/types"
)

// BillingRepository defines billing data access interface
type BillingRepository interface {
	// Charge operations
	CreateCharge(ctx context.Context, charge *types.Charge) error
	GetCharge(ctx context.Context, id string) (*types.Charge, error)
	UpdateCharge(ctx context.Context, charge *types.Charge) error
	ListCharges(ctx context.Context, userID string, page, pageSize int) ([]*types.Charge, int64, error)

	// Wallet operations
	CreateWallet(ctx context.Context, wallet *types.Wallet) error
	GetWallet(ctx context.Context, userID string) (*types.Wallet, error)
	UpdateWallet(ctx context.Context, wallet *types.Wallet) error
	UpdateBalance(ctx context.Context, userID string, amount float64, currency string) error

	// Transaction operations
	CreateTransaction(ctx context.Context, tx *types.Transaction) error
	ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error)

	// Pricing operations
	GetPricingTier(ctx context.Context, resourceType types.ResourceType, resourceID string, quantity float64) (*types.PricingTier, error)
	ListPricingTiers(ctx context.Context, resourceType types.ResourceType) ([]*types.PricingTier, error)

	// Usage operations
	CreateUsageRecord(ctx context.Context, record *types.UsageRecord) error
	GetUnbilledUsage(ctx context.Context, userID string, resourceType types.ResourceType) ([]*types.UsageRecord, error)
	MarkUsageAsBilled(ctx context.Context, recordIDs []string, chargeID string) error
}
