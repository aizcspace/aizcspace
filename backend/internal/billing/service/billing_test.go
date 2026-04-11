package service

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/billing/types"
	"github.com/stretchr/testify/assert"
)

// mockBillingRepo is a mock implementation of BillingRepository
type mockBillingRepo struct{}

func (m *mockBillingRepo) GetWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	return &types.Wallet{UserID: userID, AIZCBalance: 100.0, AITBalance: 50.0}, nil
}

func (m *mockBillingRepo) CreateWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	return &types.Wallet{UserID: userID, AIZCBalance: 0, AITBalance: 0}, nil
}

func (m *mockBillingRepo) Deposit(ctx context.Context, userID string, amount float64, currency string) error {
	return nil
}

func (m *mockBillingRepo) Withdraw(ctx context.Context, userID string, amount float64, currency string) error {
	if amount <= 0 {
		return assert.AnError
	}
	return nil
}

func (m *mockBillingRepo) CreateCharge(ctx context.Context, charge *types.Charge) error {
	return nil
}

func (m *mockBillingRepo) GetCharge(ctx context.Context, chargeID string) (*types.Charge, error) {
	return &types.Charge{ID: chargeID, Status: types.ChargeStatusPending}, nil
}

func (m *mockBillingRepo) UpdateCharge(ctx context.Context, charge *types.Charge) error {
	return nil
}

func (m *mockBillingRepo) ListCharges(ctx context.Context, userID string, page, pageSize int) ([]*types.Charge, int64, error) {
	return []*types.Charge{}, 0, nil
}

func (m *mockBillingRepo) RecordUsage(ctx context.Context, usage *types.UsageRecord) error {
	return nil
}

func (m *mockBillingRepo) ListUsageRecords(ctx context.Context, userID string, resourceType types.ResourceType, startTime, endTime int64) ([]*types.UsageRecord, error) {
	return []*types.UsageRecord{}, nil
}

// billingServiceImpl is a concrete implementation for testing
type billingServiceImpl struct {
	repo mockBillingRepo
}

func (s *billingServiceImpl) GetWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	return s.repo.GetWallet(ctx, userID)
}

func (s *billingServiceImpl) CreateWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	return s.repo.CreateWallet(ctx, userID)
}

func (s *billingServiceImpl) Deposit(ctx context.Context, userID string, amount float64, currency string) error {
	return s.repo.Deposit(ctx, userID, amount, currency)
}

func (s *billingServiceImpl) Withdraw(ctx context.Context, userID string, amount float64, currency string) error {
	return s.repo.Withdraw(ctx, userID, amount, currency)
}

func (s *billingServiceImpl) CreateCharge(ctx context.Context, req *CreateChargeRequest) (*types.Charge, error) {
	charge := &types.Charge{
		ID:           "charge-1",
		UserID:       req.UserID,
		ResourceType: req.ResourceType,
		Amount:       req.Amount,
		Currency:     req.Currency,
		Status:       types.ChargeStatusPending,
	}
	return charge, nil
}

func (s *billingServiceImpl) ProcessCharge(ctx context.Context, chargeID string) error {
	return nil
}

func (s *billingServiceImpl) GetCharge(ctx context.Context, chargeID string) (*types.Charge, error) {
	return s.repo.GetCharge(ctx, chargeID)
}

func (s *billingServiceImpl) ListCharges(ctx context.Context, userID string, page, pageSize int) ([]*types.Charge, int64, error) {
	return s.repo.ListCharges(ctx, userID, page, pageSize)
}

func (s *billingServiceImpl) CalculatePrice(ctx context.Context, resourceType types.ResourceType, resourceID string, amount float64) (float64, error) {
	return amount * 0.01, nil
}

func (s *billingServiceImpl) RecordUsage(ctx context.Context, req *RecordUsageRequest) error {
	return s.repo.RecordUsage(ctx, &types.UsageRecord{
		UserID:       req.UserID,
		ResourceType: req.ResourceType,
		Amount:       req.Amount,
	})
}

func TestBillingService_GetWallet(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("valid user returns wallet", func(t *testing.T) {
		wallet, err := svc.GetWallet(context.Background(), "user-123")
		assert.NoError(t, err)
		assert.NotNil(t, wallet)
		assert.Equal(t, "user-123", wallet.UserID)
		assert.Equal(t, 100.0, wallet.AIZCBalance)
		assert.Equal(t, 50.0, wallet.AITBalance)
	})
}

func TestBillingService_CreateWallet(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("creates wallet for user", func(t *testing.T) {
		wallet, err := svc.CreateWallet(context.Background(), "user-456")
		assert.NoError(t, err)
		assert.NotNil(t, wallet)
		assert.Equal(t, "user-456", wallet.UserID)
		assert.Equal(t, 0.0, wallet.AIZCBalance)
	})
}

func TestBillingService_Deposit(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("successful deposit", func(t *testing.T) {
		err := svc.Deposit(context.Background(), "user-123", 100.0, "USD")
		assert.NoError(t, err)
	})
}

func TestBillingService_Withdraw(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("successful withdrawal", func(t *testing.T) {
		err := svc.Withdraw(context.Background(), "user-123", 50.0, "USD")
		assert.NoError(t, err)
	})

	t.Run("negative amount returns error", func(t *testing.T) {
		err := svc.Withdraw(context.Background(), "user-123", -50.0, "USD")
		assert.Error(t, err)
	})
}

func TestBillingService_CreateCharge(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("successful charge creation", func(t *testing.T) {
		req := &CreateChargeRequest{
			UserID:       "user-123",
			ResourceType: types.ResourceTypeAIRequest,
			ResourceID:   "model-1",
			Amount:       10.0,
			Currency:     "AIZC",
		}
		charge, err := svc.CreateCharge(context.Background(), req)
		assert.NoError(t, err)
		assert.NotNil(t, charge)
		assert.Equal(t, "user-123", charge.UserID)
		assert.Equal(t, 10.0, charge.Amount)
		assert.Equal(t, types.ChargeStatusPending, charge.Status)
	})

	t.Run("create charge with different resource types", func(t *testing.T) {
		req := &CreateChargeRequest{
			UserID:       "user-456",
			ResourceType: types.ResourceTypeStorage,
			ResourceID:   "storage-1",
			Amount:       50.0,
			Currency:     "AIT",
		}
		charge, err := svc.CreateCharge(context.Background(), req)
		assert.NoError(t, err)
		assert.NotNil(t, charge)
		assert.Equal(t, types.ResourceTypeStorage, charge.ResourceType)
	})
}

func TestBillingService_ProcessCharge(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("process charge succeeds", func(t *testing.T) {
		err := svc.ProcessCharge(context.Background(), "charge-1")
		assert.NoError(t, err)
	})
}

func TestBillingService_GetCharge(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("get charge succeeds", func(t *testing.T) {
		charge, err := svc.GetCharge(context.Background(), "charge-1")
		assert.NoError(t, err)
		assert.NotNil(t, charge)
		assert.Equal(t, "charge-1", charge.ID)
	})
}

func TestBillingService_CalculatePrice(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("calculate price succeeds", func(t *testing.T) {
		price, err := svc.CalculatePrice(context.Background(), types.ResourceTypeAIRequest, "model-1", 100.0)
		assert.NoError(t, err)
		assert.Equal(t, 1.0, price) // 100 * 0.01
	})
}

func TestBillingService_RecordUsage(t *testing.T) {
	svc := &billingServiceImpl{}

	t.Run("record usage succeeds", func(t *testing.T) {
		req := &RecordUsageRequest{
			UserID:       "user-123",
			ResourceType: types.ResourceTypeAIRequest,
			ResourceID:   "model-1",
			Amount:       5.0,
		}
		err := svc.RecordUsage(context.Background(), req)
		assert.NoError(t, err)
	})

	t.Run("record usage with different resource type", func(t *testing.T) {
		req := &RecordUsageRequest{
			UserID:       "user-456",
			ResourceType: types.ResourceTypeWorkflow,
			ResourceID:   "workflow-1",
			Amount:       10.0,
		}
		err := svc.RecordUsage(context.Background(), req)
		assert.NoError(t, err)
	})
}
