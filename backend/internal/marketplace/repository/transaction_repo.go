// Package repository provides data access layer for the marketplace
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"

	"gorm.io/gorm"
)

// TransactionRepository provides data access for transactions
type TransactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create creates a new transaction
func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// Update updates a transaction
func (r *TransactionRepository) Update(ctx context.Context, tx *models.Transaction) error {
	return r.db.WithContext(ctx).Save(tx).Error
}

// GetByID gets a transaction by ID
func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.WithContext(ctx).Preload("Resource").First(&tx, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

// GetByTxHash gets a transaction by blockchain transaction hash
func (r *TransactionRepository) GetByTxHash(ctx context.Context, txHash string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.WithContext(ctx).First(&tx, "tx_hash = ?", txHash).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

// ListByUser lists transactions by user (as buyer)
func (r *TransactionRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Transaction, int64, error) {
	var transactions []*models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Resource").Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// ListByResource lists transactions by resource
func (r *TransactionRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Transaction, int64, error) {
	var transactions []*models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("resource_id = ?", resourceID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// ListBySeller lists transactions by seller (resource owner)
func (r *TransactionRepository) ListBySeller(ctx context.Context, sellerID string, offset, limit int) ([]*models.Transaction, int64, error) {
	var transactions []*models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("owner_id = ?", sellerID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Resource").Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// ListByStatus lists transactions by status
func (r *TransactionRepository) ListByStatus(ctx context.Context, status models.TransactionStatus, offset, limit int) ([]*models.Transaction, int64, error) {
	var transactions []*models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("status = ?", status)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// HasCompletedTransaction checks if a user has a completed transaction for a resource
func (r *TransactionRepository) HasCompletedTransaction(ctx context.Context, userID, resourceID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ? AND resource_id = ? AND status = ?", userID, resourceID, models.TransactionStatusCompleted).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTotalRevenue gets the total revenue for a resource
func (r *TransactionRepository) GetTotalRevenue(ctx context.Context, resourceID string) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("resource_id = ? AND status = ?", resourceID, models.TransactionStatusCompleted).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// GetTotalSales gets the total number of sales for a resource
func (r *TransactionRepository) GetTotalSales(ctx context.Context, resourceID string) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("resource_id = ? AND status = ?", resourceID, models.TransactionStatusCompleted).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// UserPurchaseRepository provides data access for user purchases
type UserPurchaseRepository struct {
	db *gorm.DB
}

// NewUserPurchaseRepository creates a new user purchase repository
func NewUserPurchaseRepository(db *gorm.DB) *UserPurchaseRepository {
	return &UserPurchaseRepository{db: db}
}

// CreatePurchase creates a new purchase record
func (r *UserPurchaseRepository) CreatePurchase(ctx context.Context, purchase *models.UserPurchase) error {
	return r.db.WithContext(ctx).Create(purchase).Error
}

// GetPurchase gets a purchase by user and resource
func (r *UserPurchaseRepository) GetPurchase(ctx context.Context, userID, resourceID string) (*models.UserPurchase, error) {
	var purchase models.UserPurchase
	if err := r.db.WithContext(ctx).Where("user_id = ? AND resource_id = ?", userID, resourceID).First(&purchase).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &purchase, nil
}

// UpdatePurchaseExpiry updates the expiry date of a purchase
func (r *UserPurchaseRepository) UpdatePurchaseExpiry(ctx context.Context, purchaseID string, expiry *time.Time) error {
	return r.db.WithContext(ctx).Model(&models.UserPurchase{}).
		Where("id = ?", purchaseID).
		Update("valid_until", expiry).Error
}

// HasPurchased checks if a user has purchased a resource
func (r *UserPurchaseRepository) HasPurchased(ctx context.Context, userID, resourceID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.UserPurchase{}).
		Where("user_id = ? AND resource_id = ?", userID, resourceID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListPurchasesByUser lists purchases by user
func (r *UserPurchaseRepository) ListPurchasesByUser(ctx context.Context, userID string, offset, limit int) ([]*models.UserPurchase, int64, error) {
	var purchases []*models.UserPurchase
	var total int64

	query := r.db.WithContext(ctx).Model(&models.UserPurchase{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&purchases).Error; err != nil {
		return nil, 0, err
	}

	return purchases, total, nil
}

// RefundRequestRepository provides data access for refund requests
type RefundRequestRepository struct {
	db *gorm.DB
}

// NewRefundRequestRepository creates a new refund request repository
func NewRefundRequestRepository(db *gorm.DB) *RefundRequestRepository {
	return &RefundRequestRepository{db: db}
}

// Create creates a new refund request
func (r *RefundRequestRepository) Create(ctx context.Context, req *models.RefundRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

// GetByID gets a refund request by ID
func (r *RefundRequestRepository) GetByID(ctx context.Context, id string) (*models.RefundRequest, error) {
	var req models.RefundRequest
	if err := r.db.WithContext(ctx).First(&req, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &req, nil
}

// GetByTxID gets a refund request by transaction ID
func (r *RefundRequestRepository) GetByTxID(ctx context.Context, txID string) (*models.RefundRequest, error) {
	var req models.RefundRequest
	if err := r.db.WithContext(ctx).First(&req, "tx_id = ?", txID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &req, nil
}

// Update updates a refund request
func (r *RefundRequestRepository) Update(ctx context.Context, req *models.RefundRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}

// ListByUser lists refund requests by user
func (r *RefundRequestRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.RefundRequest, int64, error) {
	var requests []*models.RefundRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&models.RefundRequest{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&requests).Error; err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

// ListByStatus lists refund requests by status
func (r *RefundRequestRepository) ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.RefundRequest, int64, error) {
	var requests []*models.RefundRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&models.RefundRequest{}).Where("status = ?", status)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&requests).Error; err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

// PayoutRepository provides data access for payouts
type PayoutRepository struct {
	db *gorm.DB
}

// NewPayoutRepository creates a new payout repository
func NewPayoutRepository(db *gorm.DB) *PayoutRepository {
	return &PayoutRepository{db: db}
}

// Create creates a new payout
func (r *PayoutRepository) Create(ctx context.Context, payout *models.Payout) error {
	return r.db.WithContext(ctx).Create(payout).Error
}

// GetByID gets a payout by ID
func (r *PayoutRepository) GetByID(ctx context.Context, id string) (*models.Payout, error) {
	var payout models.Payout
	if err := r.db.WithContext(ctx).First(&payout, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &payout, nil
}

// Update updates a payout
func (r *PayoutRepository) Update(ctx context.Context, payout *models.Payout) error {
	return r.db.WithContext(ctx).Save(payout).Error
}

// ListBySeller lists payouts by seller
func (r *PayoutRepository) ListBySeller(ctx context.Context, sellerID string, offset, limit int) ([]*models.Payout, int64, error) {
	var payouts []*models.Payout
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Payout{}).Where("seller_id = ?", sellerID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&payouts).Error; err != nil {
		return nil, 0, err
	}

	return payouts, total, nil
}

// ListByStatus lists payouts by status
func (r *PayoutRepository) ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.Payout, int64, error) {
	var payouts []*models.Payout
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Payout{}).Where("status = ?", status)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&payouts).Error; err != nil {
		return nil, 0, err
	}

	return payouts, total, nil
}

// ListByFilter lists transactions by flexible filter options
func (r *TransactionRepository) ListByFilter(ctx context.Context, filter services.TransactionFilter) ([]*models.Transaction, int64, error) {
	var transactions []*models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.ResourceID != "" {
		query = query.Where("resource_id = ?", filter.ResourceID)
	}
	if filter.OwnerID != "" {
		query = query.Where("owner_id = ?", filter.OwnerID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.StartTime != nil {
		query = query.Where("created_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("created_at <= ?", *filter.EndTime)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	if err := query.Preload("Resource").Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// CountByFilter counts transactions by flexible filter options
func (r *TransactionRepository) CountByFilter(ctx context.Context, filter services.TransactionFilter) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.ResourceID != "" {
		query = query.Where("resource_id = ?", filter.ResourceID)
	}
	if filter.OwnerID != "" {
		query = query.Where("owner_id = ?", filter.OwnerID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.StartTime != nil {
		query = query.Where("created_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("created_at <= ?", *filter.EndTime)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// ListNeedingSettlement lists completed transactions needing settlement
func (r *TransactionRepository) ListNeedingSettlement(ctx context.Context, before time.Time, limit int) ([]*models.Transaction, error) {
	var transactions []*models.Transaction

	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	if err := r.db.WithContext(ctx).
		Where("status = ? AND created_at <= ?", models.TransactionStatusCompleted, before).
		Order("created_at ASC").
		Limit(limit).
		Find(&transactions).Error; err != nil {
		return nil, err
	}

	return transactions, nil
}

// GetResourceStats gets aggregate stats for a resource
func (r *TransactionRepository) GetResourceStats(ctx context.Context, resourceID string) (*models.TransactionResourceStats, error) {
	var stats models.TransactionResourceStats
	stats.ResourceID = resourceID

	if err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("resource_id = ? AND status = ?", resourceID, models.TransactionStatusCompleted).
		Select("COALESCE(SUM(amount), 0) as total_revenue, COUNT(*) as total_sales").
		Scan(&stats).Error; err != nil {
		return nil, err
	}

	var refundStats struct {
		Count  int64
		Amount int64
	}
	if err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("resource_id = ? AND status = ?", resourceID, models.TransactionStatusRefunded).
		Select("COALESCE(SUM(amount), 0) as amount, COUNT(*) as count").
		Scan(&refundStats).Error; err != nil {
		return nil, err
	}
	stats.RefundCount = refundStats.Count
	stats.RefundAmount = refundStats.Amount

	// Assume 20% platform, 80% developer split
	stats.PlatformRevenue = int64(float64(stats.TotalRevenue) * 0.2)
	stats.DeveloperRevenue = stats.TotalRevenue - stats.PlatformRevenue

	return &stats, nil
}

// GetDeveloperStats gets aggregate stats for a developer
func (r *TransactionRepository) GetDeveloperStats(ctx context.Context, developerID string, startTime, endTime *time.Time) (*services.DeveloperStats, error) {
	var stats services.DeveloperStats
	stats.DeveloperID = developerID
	if startTime != nil {
		stats.PeriodStart = *startTime
	}
	if endTime != nil {
		stats.PeriodEnd = *endTime
	}

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("owner_id = ? AND status = ?", developerID, models.TransactionStatusCompleted)
	if startTime != nil {
		query = query.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", *endTime)
	}

	var result struct {
		Sales   int64
		Revenue int64
	}
	if err := query.Select("COALESCE(SUM(amount), 0) as revenue, COUNT(*) as sales").Scan(&result).Error; err != nil {
		return nil, err
	}
	stats.TotalSales = result.Sales
	stats.TotalRevenue = result.Revenue
	stats.PlatformRevenue = int64(float64(result.Revenue) * 0.2)
	stats.DeveloperRevenue = result.Revenue - stats.PlatformRevenue

	return &stats, nil
}

// GetPlatformStats gets aggregate platform-wide stats
func (r *TransactionRepository) GetPlatformStats(ctx context.Context, startTime, endTime *time.Time) (*services.PlatformStats, error) {
	var stats services.PlatformStats
	if startTime != nil {
		stats.PeriodStart = *startTime
	}
	if endTime != nil {
		stats.PeriodEnd = *endTime
	}

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("status = ?", models.TransactionStatusCompleted)
	if startTime != nil {
		query = query.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", *endTime)
	}

	var result struct {
		Count        int64
		Volume       int64
		PlatformFee  int64
		DeveloperFee int64
	}
	if err := query.Select("COUNT(*) as count, COALESCE(SUM(amount), 0) as volume, COALESCE(SUM(platform_fee), 0) as platform_fee, COALESCE(SUM(developer_fee), 0) as developer_fee").Scan(&result).Error; err != nil {
		return nil, err
	}
	stats.TotalTransactions = result.Count
	stats.TotalVolume = result.Volume
	stats.TotalPlatformFee = result.PlatformFee
	stats.TotalDeveloperFee = result.DeveloperFee

	var refundResult struct {
		Count  int64
		Amount int64
	}
	refundQuery := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("status = ?", models.TransactionStatusRefunded)
	if startTime != nil {
		refundQuery = refundQuery.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		refundQuery = refundQuery.Where("created_at <= ?", *endTime)
	}
	if err := refundQuery.Select("COUNT(*) as count, COALESCE(SUM(amount), 0) as amount").Scan(&refundResult).Error; err != nil {
		return nil, err
	}
	stats.TotalRefunds = refundResult.Count
	stats.TotalRefundAmount = refundResult.Amount

	return &stats, nil
}

// GetPendingPayoutAmount gets the total pending payout amount for a seller
func (r *PayoutRepository) GetPendingPayoutAmount(ctx context.Context, sellerID string) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Payout{}).
		Where("seller_id = ? AND status = ?", sellerID, "pending").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// Ensure TransactionRepository implements the required interfaces
var _ interface {
	Create(ctx context.Context, tx *models.Transaction) error
	Update(ctx context.Context, tx *models.Transaction) error
	GetByID(ctx context.Context, id string) (*models.Transaction, error)
	GetByTxHash(ctx context.Context, txHash string) (*models.Transaction, error)
} = (*TransactionRepository)(nil)

// Ensure UserPurchaseRepository implements the required interface
var _ interface {
	CreatePurchase(ctx context.Context, purchase *models.UserPurchase) error
	GetPurchase(ctx context.Context, userID, resourceID string) (*models.UserPurchase, error)
	UpdatePurchaseExpiry(ctx context.Context, purchaseID string, expiry *time.Time) error
} = (*UserPurchaseRepository)(nil)
