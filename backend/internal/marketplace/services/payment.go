// Package services provides business logic for the marketplace payment system.
package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gaas-platform/backend/internal/marketplace/blockchain"
	"gaas-platform/backend/internal/marketplace/config"
	"gaas-platform/backend/internal/marketplace/models"
)

var (
	// ErrInsufficientBalance is returned when the user has insufficient balance.
	ErrInsufficientBalance = errors.New("insufficient AIZC balance")
	// ErrResourceNotFound is returned when the resource is not found.
	ErrResourceNotFound = errors.New("resource not found")
	// ErrAlreadyPurchased is returned when the user has already purchased the resource.
	ErrAlreadyPurchased = errors.New("resource already purchased")
	// ErrInvalidPaymentType is returned when the payment type is invalid.
	ErrInvalidPaymentType = errors.New("invalid payment type")
	// ErrMinPurchaseAmount is returned when the purchase amount is below minimum.
	ErrMinPurchaseAmount = errors.New("purchase amount below minimum")
	// ErrTransactionFailed is returned when the blockchain transaction fails.
	ErrTransactionFailed = errors.New("blockchain transaction failed")
)


// UserRepository defines the interface for user data access.
type UserRepository interface {
	GetWalletAddress(ctx context.Context, userID string) (string, error)
	HasPurchased(ctx context.Context, userID, resourceID string) (bool, error)
}

// AptosClient defines the interface for Aptos blockchain interactions.
type AptosClient interface {
	TransferAIZC(ctx context.Context, from, to string, amount int64) (string, error)
	GetAIZCBalance(ctx context.Context, address string) (int64, error)
	GetTransactionStatus(ctx context.Context, txHash string) (blockchain.TransactionStatus, error)
	GetTransaction(ctx context.Context, txHash string) (*blockchain.TransactionResponse, error)
	WaitForTransaction(ctx context.Context, txHash string, maxWait time.Duration) (*blockchain.TransactionResponse, error)
	BatchTransferAIZC(ctx context.Context, from string, transfers []blockchain.TransferRequest) ([]string, error)
}

// PurchaseRepository defines the interface for purchase data access.
type PurchaseRepository interface {
	CreatePurchase(ctx context.Context, purchase *models.UserPurchase) error
	GetPurchase(ctx context.Context, userID, resourceID string) (*models.UserPurchase, error)
	UpdatePurchaseExpiry(ctx context.Context, purchaseID string, expiry *time.Time) error
}

// TransactionRepository defines the interface for transaction data access.
type TransactionRepository interface {
	Create(ctx context.Context, tx *models.Transaction) error
	Update(ctx context.Context, tx *models.Transaction) error
	GetByID(ctx context.Context, id string) (*models.Transaction, error)
	GetByTxHash(ctx context.Context, txHash string) (*models.Transaction, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Transaction, int64, error)
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Transaction, int64, error)
	ListBySeller(ctx context.Context, sellerID string, offset, limit int) ([]*models.Transaction, int64, error)
	ListByStatus(ctx context.Context, status models.TransactionStatus, offset, limit int) ([]*models.Transaction, int64, error)
	ListByFilter(ctx context.Context, filter TransactionFilter) ([]*models.Transaction, int64, error)
	CountByFilter(ctx context.Context, filter TransactionFilter) (int64, error)
	ListNeedingSettlement(ctx context.Context, before time.Time, limit int) ([]*models.Transaction, error)
	GetResourceStats(ctx context.Context, resourceID string) (*models.TransactionResourceStats, error)
	GetDeveloperStats(ctx context.Context, developerID string, startTime, endTime *time.Time) (*DeveloperStats, error)
	GetPlatformStats(ctx context.Context, startTime, endTime *time.Time) (*PlatformStats, error)
}

// TransactionFilter provides filtering options for transaction queries.
type TransactionFilter struct {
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

// PayoutRepository defines the interface for payout data access.
type PayoutRepository interface {
	Create(ctx context.Context, payout *models.Payout) error
	Update(ctx context.Context, payout *models.Payout) error
}

// PaymentService handles payment operations in the marketplace.
type PaymentService struct {
	config          *config.PaymentConfig
	aptosClient     AptosClient
	resourceRepo    PaymentResourceRepository
	userRepo        UserRepository
	purchaseRepo    PurchaseRepository
	transactionRepo TransactionRepository
	payoutRepo      PayoutRepository
}

// PaymentResourceRepository is the interface for resource repository used by payment service
type PaymentResourceRepository interface {
	GetByID(ctx context.Context, id string) (*models.Resource, error)
}

// NewPaymentService creates a new payment service.
func NewPaymentService(
	cfg *config.PaymentConfig,
	aptosClient AptosClient,
	resourceRepo PaymentResourceRepository,
	userRepo UserRepository,
	purchaseRepo PurchaseRepository,
	transactionRepo TransactionRepository,
	payoutRepo PayoutRepository,
) *PaymentService {
	return &PaymentService{
		config:          cfg,
		aptosClient:     aptosClient,
		resourceRepo:    resourceRepo,
		userRepo:        userRepo,
		purchaseRepo:    purchaseRepo,
		transactionRepo: transactionRepo,
		payoutRepo:      payoutRepo,
	}
}

// PurchaseResult contains the result of a purchase operation.
type PurchaseResult struct {
	TransactionID string
	TxHash        string
	Status        models.TransactionStatus
	Amount        int64
	PlatformFee   int64
	DeveloperFee  int64
}

// Purchase handles the purchase of a resource.
// The payment flow:
// 1. Get resource info and price
// 2. Check user balance
// 3. Check if already purchased (for one-time purchases)
// 4. Create pending transaction record
// 5. Execute blockchain transfer (user -> platform -> developer)
// 6. Update transaction status
// 7. Grant access to resource
func (s *PaymentService) Purchase(
	ctx context.Context,
	userID string,
	resourceID string,
	paymentType models.PaymentType,
) (*PurchaseResult, error) {
	// 1. Get resource info
	resource, err := s.resourceRepo.GetByID(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrResourceNotFound, err)
	}

	if resource.Status != models.ResourceStatusApproved {
		return nil, errors.New("resource is not available for purchase")
	}

	// 2. Get price based on payment type
	amount, err := s.getPrice(resource, paymentType)
	if err != nil {
		return nil, err
	}

	if amount < s.config.MinPurchaseAmount {
		return nil, fmt.Errorf("%w: minimum %d", ErrMinPurchaseAmount, s.config.MinPurchaseAmount)
	}

	// 3. Check if already purchased (for one-time purchases)
	if paymentType == models.PaymentTypeOneTime {
		purchased, err := s.userRepo.HasPurchased(ctx, userID, resourceID)
		if err != nil {
			return nil, fmt.Errorf("failed to check purchase status: %w", err)
		}
		if purchased {
			return nil, ErrAlreadyPurchased
		}
	}

	// 4. Get user wallet address
	userAddress, err := s.userRepo.GetWalletAddress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user wallet address: %w", err)
	}

	// 5. Check user balance
	balance, err := s.aptosClient.GetAIZCBalance(ctx, userAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get user balance: %w", err)
	}

	if balance < amount {
		return nil, ErrInsufficientBalance
	}

	// 6. Create pending transaction
	tx := models.NewTransaction(userID, resourceID, resource.OwnerID, amount, paymentType)
	if err := s.transactionRepo.Create(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 7. Execute blockchain transfers
	// First, transfer from user to platform
	platformFee := s.config.GetPlatformFee(amount)
	developerFee := s.config.GetDeveloperFee(amount)

	// Transfer platform fee to platform wallet
	platformTxHash, err := s.aptosClient.TransferAIZC(ctx, userAddress, s.config.PlatformWalletAddress, platformFee)
	if err != nil {
		s.markTransactionFailed(ctx, tx, err)
		return nil, fmt.Errorf("%w: platform fee transfer failed: %v", ErrTransactionFailed, err)
	}

	// Get resource owner's wallet address
	ownerAddress, err := s.userRepo.GetWalletAddress(ctx, resource.OwnerID)
	if err != nil {
		s.markTransactionFailed(ctx, tx, err)
		return nil, fmt.Errorf("failed to get resource owner wallet address: %w", err)
	}

	// Transfer developer fee to resource owner
	developerTxHash, err := s.aptosClient.TransferAIZC(ctx, userAddress, ownerAddress, developerFee)
	if err != nil {
		s.markTransactionFailed(ctx, tx, err)
		return nil, fmt.Errorf("%w: developer fee transfer failed: %v", ErrTransactionFailed, err)
	}

	// 8. Wait for transactions to be confirmed
	_, err = s.aptosClient.WaitForTransaction(ctx, platformTxHash, s.config.AptosConfig.TransactionTimeout)
	if err != nil {
		s.markTransactionFailed(ctx, tx, err)
		return nil, fmt.Errorf("failed to confirm platform fee transaction: %w", err)
	}

	_, err = s.aptosClient.WaitForTransaction(ctx, developerTxHash, s.config.AptosConfig.TransactionTimeout)
	if err != nil {
		s.markTransactionFailed(ctx, tx, err)
		return nil, fmt.Errorf("failed to confirm developer fee transaction: %w", err)
	}

	// 9. Update transaction status
	now := time.Now()
	tx.Status = models.TransactionStatusCompleted
	tx.TxHash = developerTxHash // Use developer tx hash as primary
	tx.CompletedAt = &now
	if tx.IsSubscription() {
		expiry := tx.CalculateExpiryDate()
		tx.ExpiresAt = expiry
	}

	if err := s.transactionRepo.Update(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to update transaction: %w", err)
	}

	// 10. Grant access to resource
	purchase := &models.UserPurchase{
		UserID:     userID,
		ResourceID: resourceID,
		TxID:       tx.ID,
		Type:       paymentType,
	}

	if tx.IsSubscription() {
		expiry := tx.CalculateExpiryDate()
		purchase.ValidUntil = expiry
	}

	if err := s.purchaseRepo.CreatePurchase(ctx, purchase); err != nil {
		return nil, fmt.Errorf("failed to create purchase record: %w", err)
	}

	return &PurchaseResult{
		TransactionID: tx.ID,
		TxHash:        tx.TxHash,
		Status:        tx.Status,
		Amount:        amount,
		PlatformFee:   platformFee,
		DeveloperFee:  developerFee,
	}, nil
}

// CheckAccess checks if a user has access to a resource.
func (s *PaymentService) CheckAccess(
	ctx context.Context,
	userID string,
	resourceID string,
) (bool, error) {
	purchase, err := s.purchaseRepo.GetPurchase(ctx, userID, resourceID)
	if err != nil {
		return false, fmt.Errorf("failed to get purchase: %w", err)
	}

	if purchase == nil {
		return false, nil
	}

	// Check if subscription has expired
	if purchase.ValidUntil != nil && time.Now().After(*purchase.ValidUntil) {
		return false, nil
	}

	return true, nil
}

// SettleEarnings settles earnings for a resource (developer 80%, platform 20%).
// This is called periodically to batch settle accumulated earnings.
func (s *PaymentService) SettleEarnings(
	ctx context.Context,
	resourceID string,
) error {
	// Get resource info
	resource, err := s.resourceRepo.GetByID(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("failed to get resource: %w", err)
	}
	if resource == nil {
		return errors.New("resource not found")
	}

	// Get all completed transactions for this resource
	transactions, _, err := s.transactionRepo.ListByResource(ctx, resourceID, 0, 10000)
	if err != nil {
		return fmt.Errorf("failed to list transactions: %w", err)
	}

	var totalDeveloperFee int64
	var periodStart *time.Time
	now := time.Now()
	for _, tx := range transactions {
		if tx.Status == models.TransactionStatusCompleted {
			totalDeveloperFee += tx.DeveloperFee
			if periodStart == nil || tx.CreatedAt.Before(*periodStart) {
				periodStart = &tx.CreatedAt
			}
		}
	}

	if totalDeveloperFee <= 0 {
		return nil
	}

	// Get resource owner's wallet address
	ownerAddress, err := s.userRepo.GetWalletAddress(ctx, resource.OwnerID)
	if err != nil {
		return fmt.Errorf("failed to get owner wallet address: %w", err)
	}

	// Create pending payout record
	payout := &models.Payout{
		ID:          uuid.New().String(),
		SellerID:    resource.OwnerID,
		Amount:      totalDeveloperFee,
		Status:      models.PayoutStatusPending,
		Description: fmt.Sprintf("Settlement for resource %s", resourceID),
		PeriodEnd:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if periodStart != nil {
		payout.PeriodStart = *periodStart
	}

	if s.payoutRepo != nil {
		if err := s.payoutRepo.Create(ctx, payout); err != nil {
			return fmt.Errorf("failed to create payout record: %w", err)
		}
	}

	// Transfer developer's share to their wallet
	if s.aptosClient != nil {
		txHash, err := s.aptosClient.TransferAIZC(ctx, s.config.PlatformWalletAddress, ownerAddress, totalDeveloperFee)
		if err != nil {
			if s.payoutRepo != nil {
				payout.Status = models.PayoutStatusFailed
				_ = s.payoutRepo.Update(ctx, payout)
			}
			return fmt.Errorf("failed to transfer developer earnings: %w", err)
		}

		_, err = s.aptosClient.WaitForTransaction(ctx, txHash, s.config.AptosConfig.TransactionTimeout)
		if err != nil {
			if s.payoutRepo != nil {
				payout.Status = models.PayoutStatusFailed
				_ = s.payoutRepo.Update(ctx, payout)
			}
			return fmt.Errorf("failed to confirm developer earnings transfer: %w", err)
		}

		payout.TxHash = txHash
	}

	// Mark payout as completed
	if s.payoutRepo != nil {
		payout.Status = models.PayoutStatusCompleted
		payout.CompletedAt = &now
		payout.UpdatedAt = now
		if err := s.payoutRepo.Update(ctx, payout); err != nil {
			return fmt.Errorf("failed to update payout record: %w", err)
		}
	}

	return nil
}

// Refund handles refunding a transaction.
// Only transactions within the refund window can be refunded.
func (s *PaymentService) Refund(
	ctx context.Context,
	transactionID string,
	reason string,
) error {
	// Get transaction
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	if tx == nil {
		return errors.New("transaction not found")
	}

	// Check if transaction can be refunded
	if !tx.CanRefund() {
		return errors.New("transaction cannot be refunded")
	}

	// Check if within refund window
	if !s.config.IsWithinRefundWindow(*tx.CompletedAt) {
		return errors.New("transaction is outside refund window")
	}

	// Get user wallet address
	userAddress, err := s.userRepo.GetWalletAddress(ctx, tx.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user wallet address: %w", err)
	}

	// Refund the full amount to user
	refundTxHash, err := s.aptosClient.TransferAIZC(
		ctx,
		s.config.PlatformWalletAddress,
		userAddress,
		tx.Amount,
	)
	if err != nil {
		return fmt.Errorf("failed to execute refund: %w", err)
	}

	// Wait for refund transaction
	_, err = s.aptosClient.WaitForTransaction(ctx, refundTxHash, s.config.AptosConfig.TransactionTimeout)
	if err != nil {
		return fmt.Errorf("failed to confirm refund: %w", err)
	}

	// Update transaction status
	now := time.Now()
	tx.Status = models.TransactionStatusRefunded
	tx.RefundTxHash = refundTxHash
	tx.RefundReason = reason
	tx.RefundedAt = &now

	if err := s.transactionRepo.Update(ctx, tx); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Revoke access by setting purchase expiry to now
	purchase, err := s.purchaseRepo.GetPurchase(ctx, tx.UserID, tx.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get purchase for access revocation: %w", err)
	}
	if purchase != nil {
		now := time.Now()
		if err := s.purchaseRepo.UpdatePurchaseExpiry(ctx, purchase.ID, &now); err != nil {
			return fmt.Errorf("failed to revoke access: %w", err)
		}
	}

	return nil
}

// GetTransaction retrieves a transaction by ID.
func (s *PaymentService) GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error) {
	return s.transactionRepo.GetByID(ctx, transactionID)
}

// GetTransactionStatus gets the status of a transaction from the blockchain.
func (s *PaymentService) GetTransactionStatus(ctx context.Context, txHash string) (blockchain.TransactionStatus, error) {
	return s.aptosClient.GetTransactionStatus(ctx, txHash)
}

// getPrice returns the price for a resource based on payment type.
func (s *PaymentService) getPrice(resource *models.Resource, paymentType models.PaymentType) (int64, error) {
	switch paymentType {
	case models.PaymentTypeOneTime:
		return resource.Price, nil
	case models.PaymentTypeMonthly:
		return resource.MonthlyPrice, nil
	case models.PaymentTypeYearly:
		return resource.YearlyPrice, nil
	default:
		return 0, ErrInvalidPaymentType
	}
}

// markTransactionFailed marks a transaction as failed.
func (s *PaymentService) markTransactionFailed(ctx context.Context, tx *models.Transaction, err error) {
	tx.Status = models.TransactionStatusFailed
	tx.ErrorMessage = err.Error()
	_ = s.transactionRepo.Update(ctx, tx)
}
