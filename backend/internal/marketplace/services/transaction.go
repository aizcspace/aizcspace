// Package services provides transaction management services for the marketplace.
package services

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
)

// TransactionService handles transaction management operations.
type TransactionService struct {
	repo TransactionRepository
}

// NewTransactionService creates a new transaction service.
func NewTransactionService(repo TransactionRepository) *TransactionService {
	return &TransactionService{
		repo: repo,
	}
}

// CreateTransaction creates a new transaction record.
func (s *TransactionService) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction cannot be nil")
	}

	if !tx.IsValid() {
		return fmt.Errorf("invalid transaction data")
	}

	if err := s.repo.Create(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetTransaction retrieves a transaction by ID.
func (s *TransactionService) GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error) {
	if transactionID == "" {
		return nil, fmt.Errorf("transaction ID is required")
	}

	tx, err := s.repo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return tx, nil
}

// GetTransactionByHash retrieves a transaction by blockchain hash.
func (s *TransactionService) GetTransactionByHash(ctx context.Context, txHash string) (*models.Transaction, error) {
	if txHash == "" {
		return nil, fmt.Errorf("transaction hash is required")
	}

	tx, err := s.repo.GetByTxHash(ctx, txHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction by hash: %w", err)
	}

	return tx, nil
}

// UpdateTransaction updates an existing transaction.
func (s *TransactionService) UpdateTransaction(ctx context.Context, tx *models.Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction cannot be nil")
	}

	if tx.ID == "" {
		return fmt.Errorf("transaction ID is required")
	}

	if err := s.repo.Update(ctx, tx); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	return nil
}

// GetUserTransactions retrieves all transactions for a user.
func (s *TransactionService) GetUserTransactions(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
) ([]models.Transaction, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		offset = 0
	}

	transactions, _, err := s.repo.ListByUser(ctx, userID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list user transactions: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// GetUserTransactionsByStatus retrieves user transactions filtered by status.
func (s *TransactionService) GetUserTransactionsByStatus(
	ctx context.Context,
	userID string,
	status models.TransactionStatus,
	limit int,
	offset int,
) ([]models.Transaction, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		offset = 0
	}

	transactions, _, err := s.repo.ListByStatus(ctx, status, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list user transactions by status: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// GetResourceTransactions retrieves all transactions for a resource.
func (s *TransactionService) GetResourceTransactions(
	ctx context.Context,
	resourceID string,
	limit int,
	offset int,
) ([]models.Transaction, error) {
	if resourceID == "" {
		return nil, fmt.Errorf("resource ID is required")
	}

	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		offset = 0
	}

	transactions, _, err := s.repo.ListByResource(ctx, resourceID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list resource transactions: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// GetResourceStats retrieves sales statistics for a resource.
func (s *TransactionService) GetResourceStats(ctx context.Context, resourceID string) (*models.TransactionResourceStats, error) {
	if resourceID == "" {
		return nil, fmt.Errorf("resource ID is required")
	}

	stats, err := s.repo.GetResourceStats(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource stats: %w", err)
	}
	return stats, nil
}

// GetDeveloperStats retrieves sales statistics for a developer.
func (s *TransactionService) GetDeveloperStats(
	ctx context.Context,
	developerID string,
	startTime *time.Time,
	endTime *time.Time,
) (*DeveloperStats, error) {
	if developerID == "" {
		return nil, fmt.Errorf("developer ID is required")
	}

	stats, err := s.repo.GetDeveloperStats(ctx, developerID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get developer stats: %w", err)
	}
	return stats, nil
}

// DeveloperStats represents statistics for a developer.
type DeveloperStats struct {
	DeveloperID      string    `json:"developer_id"`
	TotalSales       int64     `json:"total_sales"`
	TotalRevenue     int64     `json:"total_revenue"`
	PlatformRevenue  int64     `json:"platform_revenue"`
	DeveloperRevenue int64     `json:"developer_revenue"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
}

// GetPlatformStats retrieves platform-wide statistics.
func (s *TransactionService) GetPlatformStats(
	ctx context.Context,
	startTime *time.Time,
	endTime *time.Time,
) (*PlatformStats, error) {
	stats, err := s.repo.GetPlatformStats(ctx, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get platform stats: %w", err)
	}
	return stats, nil
}

// PlatformStats represents platform-wide statistics.
type PlatformStats struct {
	TotalTransactions int64     `json:"total_transactions"`
	TotalVolume       int64     `json:"total_volume"`
	TotalPlatformFee  int64     `json:"total_platform_fee"`
	TotalDeveloperFee int64     `json:"total_developer_fee"`
	TotalRefunds      int64     `json:"total_refunds"`
	TotalRefundAmount int64     `json:"total_refund_amount"`
	PeriodStart       time.Time `json:"period_start"`
	PeriodEnd         time.Time `json:"period_end"`
}

// GetPendingTransactions retrieves all pending transactions.
func (s *TransactionService) GetPendingTransactions(
	ctx context.Context,
	limit int,
) ([]models.Transaction, error) {
	if limit <= 0 {
		limit = 100
	}

	if limit > 1000 {
		limit = 1000
	}

	transactions, _, err := s.repo.ListByStatus(ctx, models.TransactionStatusPending, 0, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending transactions: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// GetTransactionsNeedingSettlement retrieves transactions that need settlement.
func (s *TransactionService) GetTransactionsNeedingSettlement(
	ctx context.Context,
	before time.Time,
	limit int,
) ([]models.Transaction, error) {
	if limit <= 0 {
		limit = 100
	}

	if limit > 1000 {
		limit = 1000
	}

	transactions, err := s.repo.ListNeedingSettlement(ctx, before, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions needing settlement: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// CancelTransaction cancels a pending transaction.
func (s *TransactionService) CancelTransaction(
	ctx context.Context,
	transactionID string,
	reason string,
) error {
	if transactionID == "" {
		return fmt.Errorf("transaction ID is required")
	}

	tx, err := s.repo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	if tx == nil {
		return fmt.Errorf("transaction not found")
	}

	if tx.Status != models.TransactionStatusPending {
		return fmt.Errorf("only pending transactions can be cancelled")
	}

	tx.Status = models.TransactionStatusFailed
	tx.RefundReason = reason

	if err := s.repo.Update(ctx, tx); err != nil {
		return fmt.Errorf("failed to cancel transaction: %w", err)
	}

	return nil
}

// RetryTransaction retries a failed transaction.
func (s *TransactionService) RetryTransaction(ctx context.Context, transactionID string) error {
	if transactionID == "" {
		return fmt.Errorf("transaction ID is required")
	}

	tx, err := s.repo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	if tx == nil {
		return fmt.Errorf("transaction not found")
	}

	if tx.Status != models.TransactionStatusFailed {
		return fmt.Errorf("only failed transactions can be retried")
	}

	// Reset status to pending
	tx.Status = models.TransactionStatusPending
	tx.TxHash = ""

	if err := s.repo.Update(ctx, tx); err != nil {
		return fmt.Errorf("failed to retry transaction: %w", err)
	}

	return nil
}

// TransactionListOptions provides options for listing transactions.
type TransactionListOptions struct {
	UserID     string
	ResourceID string
	OwnerID    string
	Status     models.TransactionStatus
	Type       models.PaymentType
	StartTime  *time.Time
	EndTime    *time.Time
	Limit      int
	Offset     int
}

// ListTransactions retrieves transactions based on filter options.
func (s *TransactionService) ListTransactions(
	ctx context.Context,
	options TransactionListOptions,
) ([]models.Transaction, error) {
	if options.Limit <= 0 {
		options.Limit = 20
	}

	if options.Limit > 100 {
		options.Limit = 100
	}

	if options.Offset < 0 {
		options.Offset = 0
	}

	filter := TransactionFilter{
		UserID:     options.UserID,
		ResourceID: options.ResourceID,
		OwnerID:    options.OwnerID,
		Status:     options.Status,
		Type:       options.Type,
		StartTime:  options.StartTime,
		EndTime:    options.EndTime,
		Limit:      options.Limit,
		Offset:     options.Offset,
	}

	transactions, _, err := s.repo.ListByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}

	result := make([]models.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}

	return result, nil
}

// CountTransactions counts transactions based on filter options.
func (s *TransactionService) CountTransactions(
	ctx context.Context,
	options TransactionListOptions,
) (int64, error) {
	filter := TransactionFilter{
		UserID:     options.UserID,
		ResourceID: options.ResourceID,
		OwnerID:    options.OwnerID,
		Status:     options.Status,
		Type:       options.Type,
		StartTime:  options.StartTime,
		EndTime:    options.EndTime,
	}

	count, err := s.repo.CountByFilter(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	return count, nil
}
