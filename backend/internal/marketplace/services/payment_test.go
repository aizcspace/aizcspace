package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/blockchain"
	"gaas-platform/backend/internal/marketplace/config"
	"gaas-platform/backend/internal/marketplace/models"
)

// Mock implementations
type mockResourceRepository struct {
	mock.Mock
}

func (m *mockResourceRepository) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceRepository) GetPrice(ctx context.Context, id string, paymentType models.PaymentType) (int64, error) {
	args := m.Called(ctx, id, paymentType)
	return args.Get(0).(int64), args.Error(1)
}

type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) GetWalletAddress(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *mockUserRepository) HasPurchased(ctx context.Context, userID, resourceID string) (bool, error) {
	args := m.Called(ctx, userID, resourceID)
	return args.Bool(0), args.Error(1)
}

type mockPurchaseRepository struct {
	mock.Mock
}

func (m *mockPurchaseRepository) CreatePurchase(ctx context.Context, purchase *models.UserPurchase) error {
	args := m.Called(ctx, purchase)
	return args.Error(0)
}

func (m *mockPurchaseRepository) GetPurchase(ctx context.Context, userID, resourceID string) (*models.UserPurchase, error) {
	args := m.Called(ctx, userID, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserPurchase), args.Error(1)
}

func (m *mockPurchaseRepository) UpdatePurchaseExpiry(ctx context.Context, purchaseID string, expiry *time.Time) error {
	args := m.Called(ctx, purchaseID, expiry)
	return args.Error(0)
}

type mockTransactionRepository struct {
	mock.Mock
}

func (m *mockTransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *mockTransactionRepository) Update(ctx context.Context, tx *models.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *mockTransactionRepository) GetByID(ctx context.Context, id string) (*models.Transaction, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *mockTransactionRepository) GetByTxHash(ctx context.Context, txHash string) (*models.Transaction, error) {
	args := m.Called(ctx, txHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *mockTransactionRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Transaction, int64, error) {
	args := m.Called(ctx, resourceID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Get(1).(int64), args.Error(2)
}

func (m *mockTransactionRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Transaction, int64, error) {
	args := m.Called(ctx, userID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Get(1).(int64), args.Error(2)
}

func (m *mockTransactionRepository) ListByStatus(ctx context.Context, status models.TransactionStatus, offset, limit int) ([]*models.Transaction, int64, error) {
	args := m.Called(ctx, status, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Get(1).(int64), args.Error(2)
}

func (m *mockTransactionRepository) ListBySeller(ctx context.Context, sellerID string, offset, limit int) ([]*models.Transaction, int64, error) {
	args := m.Called(ctx, sellerID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Get(1).(int64), args.Error(2)
}

func (m *mockTransactionRepository) ListByFilter(ctx context.Context, filter TransactionFilter) ([]*models.Transaction, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Get(1).(int64), args.Error(2)
}

func (m *mockTransactionRepository) CountByFilter(ctx context.Context, filter TransactionFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockTransactionRepository) ListNeedingSettlement(ctx context.Context, before time.Time, limit int) ([]*models.Transaction, error) {
	args := m.Called(ctx, before, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Transaction), args.Error(1)
}

func (m *mockTransactionRepository) GetResourceStats(ctx context.Context, resourceID string) (*models.TransactionResourceStats, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.TransactionResourceStats), args.Error(1)
}

func (m *mockTransactionRepository) GetDeveloperStats(ctx context.Context, developerID string, startTime, endTime *time.Time) (*DeveloperStats, error) {
	args := m.Called(ctx, developerID, startTime, endTime)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DeveloperStats), args.Error(1)
}

func (m *mockTransactionRepository) GetPlatformStats(ctx context.Context, startTime, endTime *time.Time) (*PlatformStats, error) {
	args := m.Called(ctx, startTime, endTime)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*PlatformStats), args.Error(1)
}

type mockPayoutRepository struct {
	mock.Mock
}

func (m *mockPayoutRepository) Create(ctx context.Context, payout *models.Payout) error {
	args := m.Called(ctx, payout)
	return args.Error(0)
}

func (m *mockPayoutRepository) Update(ctx context.Context, payout *models.Payout) error {
	args := m.Called(ctx, payout)
	return args.Error(0)
}

type mockAptosClient struct {
	mock.Mock
}

func (m *mockAptosClient) TransferAIZC(ctx context.Context, from, to string, amount int64) (string, error) {
	args := m.Called(ctx, from, to, amount)
	return args.String(0), args.Error(1)
}

func (m *mockAptosClient) GetAIZCBalance(ctx context.Context, address string) (int64, error) {
	args := m.Called(ctx, address)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockAptosClient) GetTransactionStatus(ctx context.Context, txHash string) (blockchain.TransactionStatus, error) {
	args := m.Called(ctx, txHash)
	return args.Get(0).(blockchain.TransactionStatus), args.Error(1)
}

func (m *mockAptosClient) GetTransaction(ctx context.Context, txHash string) (*blockchain.TransactionResponse, error) {
	args := m.Called(ctx, txHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*blockchain.TransactionResponse), args.Error(1)
}

func (m *mockAptosClient) WaitForTransaction(ctx context.Context, txHash string, maxWait time.Duration) (*blockchain.TransactionResponse, error) {
	args := m.Called(ctx, txHash, maxWait)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*blockchain.TransactionResponse), args.Error(1)
}

func (m *mockAptosClient) BatchTransferAIZC(ctx context.Context, from string, transfers []blockchain.TransferRequest) ([]string, error) {
	args := m.Called(ctx, from, transfers)
	return args.Get(0).([]string), args.Error(1)
}

func setupPaymentService() (*PaymentService, *mockResourceRepository, *mockUserRepository, *mockPurchaseRepository, *mockTransactionRepository, *mockAptosClient, *mockPayoutRepository) {
	cfg := &config.PaymentConfig{
		PlatformFeeRate:       0.2,
		MinPurchaseAmount:     100,
		MaxPurchaseAmount:     1000000000,
		SettlementInterval:    24 * time.Hour,
		RefundWindow:          24 * time.Hour,
		PlatformWalletAddress: "0xplatform",
		AptosConfig: config.AptosConfig{
			TransactionTimeout: 60 * time.Second,
		},
	}

	resourceRepo := new(mockResourceRepository)
	userRepo := new(mockUserRepository)
	purchaseRepo := new(mockPurchaseRepository)
	transactionRepo := new(mockTransactionRepository)
	aptosClient := new(mockAptosClient)
	payoutRepo := new(mockPayoutRepository)

	service := NewPaymentService(cfg, aptosClient, resourceRepo, userRepo, purchaseRepo, transactionRepo, payoutRepo)

	return service, resourceRepo, userRepo, purchaseRepo, transactionRepo, aptosClient, payoutRepo
}

func TestPaymentService_Purchase_Success(t *testing.T) {
	service, resourceRepo, userRepo, purchaseRepo, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		Name:    "Test Resource",
		OwnerID: "owner-1",
		Price:   1000,
		Status:  models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(false, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(5000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(200)).Return("0xplatform-tx", nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xowner", int64(800)).Return("0xdev-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xplatform-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	aptosClient.On("WaitForTransaction", ctx, "0xdev-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	purchaseRepo.On("CreatePurchase", ctx, mock.AnythingOfType("*models.UserPurchase")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(1000), result.Amount)
	assert.Equal(t, int64(200), result.PlatformFee)
	assert.Equal(t, int64(800), result.DeveloperFee)
	assert.Equal(t, models.TransactionStatusCompleted, result.Status)

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	purchaseRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_ResourceNotFound(t *testing.T) {
	service, resourceRepo, _, _, _, _, _ := setupPaymentService()
	ctx := context.Background()

	resourceRepo.On("GetByID", ctx, "resource-1").Return(nil, errors.New("not found"))

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrResourceNotFound)

	resourceRepo.AssertExpectations(t)
}

func TestPaymentService_Purchase_AlreadyPurchased(t *testing.T) {
	service, resourceRepo, userRepo, _, _, _, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(true, nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrAlreadyPurchased)

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
}

func TestPaymentService_Purchase_InsufficientBalance(t *testing.T) {
	service, resourceRepo, userRepo, _, _, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(false, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(500), nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrInsufficientBalance)

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_BelowMinimum(t *testing.T) {
	service, resourceRepo, _, _, _, _, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        50, // Below minimum
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrMinPurchaseAmount)

	resourceRepo.AssertExpectations(t)
}

func TestPaymentService_Purchase_ResourceNotActive(t *testing.T) {
	service, resourceRepo, _, _, _, _, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       "inactive",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not available")

	resourceRepo.AssertExpectations(t)
}

func TestPaymentService_CheckAccess_HasAccess(t *testing.T) {
	service, _, _, purchaseRepo, _, _, _ := setupPaymentService()
	ctx := context.Background()

	future := time.Now().Add(24 * time.Hour)
	purchase := &models.UserPurchase{
		UserID:     "user-1",
		ResourceID: "resource-1",
		ValidUntil: &future,
	}

	purchaseRepo.On("GetPurchase", ctx, "user-1", "resource-1").Return(purchase, nil)

	hasAccess, err := service.CheckAccess(ctx, "user-1", "resource-1")

	assert.NoError(t, err)
	assert.True(t, hasAccess)

	purchaseRepo.AssertExpectations(t)
}

func TestPaymentService_CheckAccess_NoPurchase(t *testing.T) {
	service, _, _, purchaseRepo, _, _, _ := setupPaymentService()
	ctx := context.Background()

	purchaseRepo.On("GetPurchase", ctx, "user-1", "resource-1").Return(nil, nil)

	hasAccess, err := service.CheckAccess(ctx, "user-1", "resource-1")

	assert.NoError(t, err)
	assert.False(t, hasAccess)

	purchaseRepo.AssertExpectations(t)
}

func TestPaymentService_CheckAccess_ExpiredSubscription(t *testing.T) {
	service, _, _, purchaseRepo, _, _, _ := setupPaymentService()
	ctx := context.Background()

	past := time.Now().Add(-24 * time.Hour)
	purchase := &models.UserPurchase{
		UserID:     "user-1",
		ResourceID: "resource-1",
		ValidUntil: &past,
	}

	purchaseRepo.On("GetPurchase", ctx, "user-1", "resource-1").Return(purchase, nil)

	hasAccess, err := service.CheckAccess(ctx, "user-1", "resource-1")

	assert.NoError(t, err)
	assert.False(t, hasAccess)

	purchaseRepo.AssertExpectations(t)
}

func TestPaymentService_Refund_Success(t *testing.T) {
	service, _, userRepo, purchaseRepo, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	completedAt := time.Now().Add(-1 * time.Hour)
	tx := &models.Transaction{
		ID:          "tx-1",
		UserID:      "user-1",
		ResourceID:  "resource-1",
		OwnerID:     "owner-1",
		Amount:      1000,
		PlatformFee: 200,
		Status:      models.TransactionStatusCompleted,
		CompletedAt: &completedAt,
	}

	purchase := &models.UserPurchase{
		ID:         "purchase-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
	}

	transactionRepo.On("GetByID", ctx, "tx-1").Return(tx, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	aptosClient.On("TransferAIZC", ctx, "0xplatform", "0xuser", int64(1000)).Return("0xrefund-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xrefund-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	purchaseRepo.On("GetPurchase", ctx, "user-1", "resource-1").Return(purchase, nil)
	purchaseRepo.On("UpdatePurchaseExpiry", ctx, "purchase-1", mock.AnythingOfType("*time.Time")).Return(nil)

	err := service.Refund(ctx, "tx-1", "Customer request")

	assert.NoError(t, err)
	assert.Equal(t, models.TransactionStatusRefunded, tx.Status)
	assert.Equal(t, "0xrefund-tx", tx.RefundTxHash)
	assert.Equal(t, "Customer request", tx.RefundReason)

	transactionRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
	purchaseRepo.AssertExpectations(t)
}

func TestPaymentService_Refund_TransactionNotFound(t *testing.T) {
	service, _, _, _, transactionRepo, _, _ := setupPaymentService()
	ctx := context.Background()

	transactionRepo.On("GetByID", ctx, "tx-1").Return(nil, nil)

	err := service.Refund(ctx, "tx-1", "Customer request")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	transactionRepo.AssertExpectations(t)
}

func TestPaymentService_Refund_NotCompleted(t *testing.T) {
	service, _, _, _, transactionRepo, _, _ := setupPaymentService()
	ctx := context.Background()

	tx := &models.Transaction{
		ID:     "tx-1",
		Status: models.TransactionStatusPending,
	}

	transactionRepo.On("GetByID", ctx, "tx-1").Return(tx, nil)

	err := service.Refund(ctx, "tx-1", "Customer request")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be refunded")

	transactionRepo.AssertExpectations(t)
}

func TestPaymentService_Refund_OutsideWindow(t *testing.T) {
	service, _, _, _, transactionRepo, _, _ := setupPaymentService()
	ctx := context.Background()

	completedAt := time.Now().Add(-48 * time.Hour) // Outside 24h window
	tx := &models.Transaction{
		ID:          "tx-1",
		Status:      models.TransactionStatusCompleted,
		CompletedAt: &completedAt,
	}

	transactionRepo.On("GetByID", ctx, "tx-1").Return(tx, nil)

	err := service.Refund(ctx, "tx-1", "Customer request")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "outside refund window")

	transactionRepo.AssertExpectations(t)
}

func TestPaymentService_getPrice(t *testing.T) {
	service, _, _, _, _, _, _ := setupPaymentService()

	resource := &models.Resource{
		Price:        1000,
		MonthlyPrice: 5000,
		YearlyPrice:  50000,
	}

	tests := []struct {
		name        string
		paymentType models.PaymentType
		want        int64
		wantErr     bool
	}{
		{
			name:        "one time",
			paymentType: models.PaymentTypeOneTime,
			want:        1000,
			wantErr:     false,
		},
		{
			name:        "monthly",
			paymentType: models.PaymentTypeMonthly,
			want:        5000,
			wantErr:     false,
		},
		{
			name:        "yearly",
			paymentType: models.PaymentTypeYearly,
			want:        50000,
			wantErr:     false,
		},
		{
			name:        "invalid",
			paymentType: "invalid",
			want:        0,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.getPrice(resource, tt.paymentType)
			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, ErrInvalidPaymentType)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestPaymentService_Purchase_MonthlySubscription(t *testing.T) {
	service, resourceRepo, userRepo, purchaseRepo, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		MonthlyPrice: 5000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(10000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(1000)).Return("0xplatform-tx", nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xowner", int64(4000)).Return("0xdev-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xplatform-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	aptosClient.On("WaitForTransaction", ctx, "0xdev-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	purchaseRepo.On("CreatePurchase", ctx, mock.AnythingOfType("*models.UserPurchase")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeMonthly)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(5000), result.Amount)
	assert.Equal(t, int64(1000), result.PlatformFee)
	assert.Equal(t, int64(4000), result.DeveloperFee)

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	purchaseRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_YearlySubscription(t *testing.T) {
	service, resourceRepo, userRepo, purchaseRepo, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		YearlyPrice:  50000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(100000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(10000)).Return("0xplatform-tx", nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xowner", int64(40000)).Return("0xdev-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xplatform-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	aptosClient.On("WaitForTransaction", ctx, "0xdev-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	purchaseRepo.On("CreatePurchase", ctx, mock.AnythingOfType("*models.UserPurchase")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeYearly)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(50000), result.Amount)

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	purchaseRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_PlatformTransferFailure(t *testing.T) {
	service, resourceRepo, userRepo, _, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(false, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(5000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(200)).Return("", errors.New("transfer failed"))
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrTransactionFailed)
	assert.Contains(t, err.Error(), "platform fee transfer failed")

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_DeveloperTransferFailure(t *testing.T) {
	service, resourceRepo, userRepo, _, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(false, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(5000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(200)).Return("0xplatform-tx", nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xowner", int64(800)).Return("", errors.New("transfer failed"))
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrTransactionFailed)
	assert.Contains(t, err.Error(), "developer fee transfer failed")

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_Purchase_WaitForTransactionFailure(t *testing.T) {
	service, resourceRepo, userRepo, _, transactionRepo, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:           "resource-1",
		Name:         "Test Resource",
		OwnerID:      "owner-1",
		
		Price:        1000,
		Status:       models.ResourceStatusApproved,
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	userRepo.On("HasPurchased", ctx, "user-1", "resource-1").Return(false, nil)
	userRepo.On("GetWalletAddress", ctx, "user-1").Return("0xuser", nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	aptosClient.On("GetAIZCBalance", ctx, "0xuser").Return(int64(5000), nil)
	transactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xplatform", int64(200)).Return("0xplatform-tx", nil)
	aptosClient.On("TransferAIZC", ctx, "0xuser", "0xowner", int64(800)).Return("0xdev-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xplatform-tx", 60*time.Second).Return(nil, errors.New("timeout"))
	transactionRepo.On("Update", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil)

	result, err := service.Purchase(ctx, "user-1", "resource-1", models.PaymentTypeOneTime)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to confirm platform fee transaction")

	resourceRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
}

func TestPaymentService_CheckAccess_Error(t *testing.T) {
	service, _, _, purchaseRepo, _, _, _ := setupPaymentService()
	ctx := context.Background()

	purchaseRepo.On("GetPurchase", ctx, "user-1", "resource-1").Return(nil, errors.New("database error"))

	hasAccess, err := service.CheckAccess(ctx, "user-1", "resource-1")

	assert.Error(t, err)
	assert.False(t, hasAccess)
	assert.Contains(t, err.Error(), "failed to get purchase")

	purchaseRepo.AssertExpectations(t)
}

func TestPaymentService_GetTransaction_Success(t *testing.T) {
	service, _, _, _, transactionRepo, _, _ := setupPaymentService()
	ctx := context.Background()

	tx := &models.Transaction{
		ID:         "tx-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
		Amount:     1000,
		Status:     models.TransactionStatusCompleted,
	}

	transactionRepo.On("GetByID", ctx, "tx-1").Return(tx, nil)

	result, err := service.GetTransaction(ctx, "tx-1")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, tx.ID, result.ID)

	transactionRepo.AssertExpectations(t)
}

func TestPaymentService_GetTransactionStatus(t *testing.T) {
	service, _, _, _, _, aptosClient, _ := setupPaymentService()
	ctx := context.Background()

	aptosClient.On("GetTransactionStatus", ctx, "0xtxhash").Return(blockchain.TransactionStatusSuccess, nil)

	status, err := service.GetTransactionStatus(ctx, "0xtxhash")

	assert.NoError(t, err)
	assert.Equal(t, blockchain.TransactionStatusSuccess, status)

	aptosClient.AssertExpectations(t)
}

func TestPaymentService_SettleEarnings(t *testing.T) {
	service, resourceRepo, userRepo, _, transactionRepo, aptosClient, payoutRepo := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "owner-1",
	}

	transactions := []*models.Transaction{
		{
			ID:           "tx-1",
			ResourceID:   "resource-1",
			Status:       models.TransactionStatusCompleted,
			DeveloperFee: 800,
			CreatedAt:    time.Now().Add(-48 * time.Hour),
		},
		{
			ID:           "tx-2",
			ResourceID:   "resource-1",
			Status:       models.TransactionStatusCompleted,
			DeveloperFee: 800,
			CreatedAt:    time.Now().Add(-24 * time.Hour),
		},
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	transactionRepo.On("ListByResource", ctx, "resource-1", 0, 10000).Return(transactions, int64(2), nil)
	userRepo.On("GetWalletAddress", ctx, "owner-1").Return("0xowner", nil)
	payoutRepo.On("Create", ctx, mock.AnythingOfType("*models.Payout")).Return(nil)
	aptosClient.On("TransferAIZC", ctx, "0xplatform", "0xowner", int64(1600)).Return("0xpayout-tx", nil)
	aptosClient.On("WaitForTransaction", ctx, "0xpayout-tx", 60*time.Second).Return(&blockchain.TransactionResponse{Success: true}, nil)
	payoutRepo.On("Update", ctx, mock.AnythingOfType("*models.Payout")).Return(nil)

	err := service.SettleEarnings(ctx, "resource-1")

	assert.NoError(t, err)

	resourceRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	aptosClient.AssertExpectations(t)
	payoutRepo.AssertExpectations(t)
}

func TestPaymentService_SettleEarnings_ResourceNotFound(t *testing.T) {
	service, resourceRepo, _, _, _, _, _ := setupPaymentService()
	ctx := context.Background()

	resourceRepo.On("GetByID", ctx, "resource-1").Return(nil, errors.New("not found"))

	err := service.SettleEarnings(ctx, "resource-1")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get resource")

	resourceRepo.AssertExpectations(t)
}

func TestPaymentService_SettleEarnings_NoTransactions(t *testing.T) {
	service, resourceRepo, _, _, transactionRepo, _, _ := setupPaymentService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "owner-1",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	transactionRepo.On("ListByResource", ctx, "resource-1", 0, 10000).Return([]*models.Transaction{}, int64(0), nil)

	err := service.SettleEarnings(ctx, "resource-1")

	assert.NoError(t, err)

	resourceRepo.AssertExpectations(t)
	transactionRepo.AssertExpectations(t)
}
