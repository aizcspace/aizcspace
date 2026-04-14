package services

import (
	"context"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
)

// StubPaymentService is a database-backed payment service that skips blockchain transfers.
// It is useful when Aptos client configuration is not yet available.
type StubPaymentService struct {
	resourceRepo    PaymentResourceRepository
	purchaseRepo    PurchaseRepository
	transactionRepo TransactionRepository
}

// NewStubPaymentService creates a new stub payment service.
func NewStubPaymentService(
	resourceRepo PaymentResourceRepository,
	purchaseRepo PurchaseRepository,
	transactionRepo TransactionRepository,
) *StubPaymentService {
	return &StubPaymentService{
		resourceRepo:    resourceRepo,
		purchaseRepo:    purchaseRepo,
		transactionRepo: transactionRepo,
	}
}

// Purchase handles the purchase of a resource without executing blockchain transfers.
func (s *StubPaymentService) Purchase(
	ctx context.Context,
	userID string,
	resourceID string,
	paymentType models.PaymentType,
) (*PurchaseResult, error) {
	// 1. Get resource info
	resource, err := s.resourceRepo.GetByID(ctx, resourceID)
	if err != nil {
		return nil, ErrResourceNotFound
	}
	if resource == nil || resource.Status != models.ResourceStatusApproved {
		return nil, ErrResourceNotFound
	}

	// 2. Get price
	amount, err := s.getPrice(resource, paymentType)
	if err != nil {
		return nil, err
	}

	// 3. Check if already purchased (for one-time purchases)
	if paymentType == models.PaymentTypeOneTime {
		existing, err := s.purchaseRepo.GetPurchase(ctx, userID, resourceID)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, ErrAlreadyPurchased
		}
	}

	// 4. Create transaction (directly completed since no blockchain)
	tx := models.NewTransaction(userID, resourceID, resource.OwnerID, amount, paymentType)
	now := time.Now()
	tx.Status = models.TransactionStatusCompleted
	tx.TxHash = "stub-tx-" + tx.ID
	tx.CompletedAt = &now
	if tx.IsSubscription() {
		expiry := tx.CalculateExpiryDate()
		tx.ExpiresAt = expiry
	}
	if err := s.transactionRepo.Create(ctx, tx); err != nil {
		return nil, err
	}

	// 5. Grant access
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
		return nil, err
	}

	return &PurchaseResult{
		TransactionID: tx.ID,
		TxHash:        tx.TxHash,
		Status:        tx.Status,
		Amount:        amount,
		PlatformFee:   tx.PlatformFee,
		DeveloperFee:  tx.DeveloperFee,
	}, nil
}

// CheckAccess checks if a user has access to a resource.
func (s *StubPaymentService) CheckAccess(ctx context.Context, userID string, resourceID string) (bool, error) {
	purchase, err := s.purchaseRepo.GetPurchase(ctx, userID, resourceID)
	if err != nil {
		return false, err
	}
	if purchase == nil {
		return false, nil
	}
	if purchase.ValidUntil != nil && time.Now().After(*purchase.ValidUntil) {
		return false, nil
	}
	return true, nil
}

// GetTransaction retrieves a transaction by ID.
func (s *StubPaymentService) GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error) {
	return s.transactionRepo.GetByID(ctx, transactionID)
}

func (s *StubPaymentService) getPrice(resource *models.Resource, paymentType models.PaymentType) (int64, error) {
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
