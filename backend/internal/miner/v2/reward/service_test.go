package reward

import (
	"errors"
	"testing"
	"time"
)

// Mock implementations for testing
type mockTokenService struct {
	balances map[string]int64
}

func (m *mockTokenService) MintTo(minerID string, amount int64) error {
	m.balances[minerID] += amount
	return nil
}

func (m *mockTokenService) Transfer(from, to string, amount int64) error {
	if m.balances[from] < amount {
		return errors.New("insufficient balance")
	}
	m.balances[from] -= amount
	m.balances[to] += amount
	return nil
}

func (m *mockTokenService) BalanceOf(minerID string) (int64, error) {
	return m.balances[minerID], nil
}

type mockOracleService struct {
	prices map[string]float64
}

func (m *mockOracleService) GetPrice(model string) (float64, error) {
	price, ok := m.prices[model]
	if !ok {
		return 10.0, nil // default price
	}
	return price, nil
}

func TestNewService(t *testing.T) {
	token := &mockTokenService{balances: make(map[string]int64)}
	oracle := &mockOracleService{
		prices: map[string]float64{
			"gpt-4": 30.0,
		},
	}

	service := NewService(nil, token, oracle)

	if service == nil {
		t.Error("service should not be nil")
	}

	if service.tokenService == nil {
		t.Error("token service should not be nil")
	}

	if service.oracle == nil {
		t.Error("oracle should not be nil")
	}
}

func TestCalculateReward(t *testing.T) {
	token := &mockTokenService{balances: make(map[string]int64)}
	oracle := &mockOracleService{
		prices: map[string]float64{
			"gpt-4": 30.0,
		},
	}

	service := NewService(nil, token, oracle)

	usage := &ModelUsage{
		Model:  "gpt-4",
		Tokens: 1_000_000,
	}

	reward, platformFee, err := service.CalculateReward(nil, "miner-1", usage)
	if err != nil {
		t.Fatalf("calculate reward failed: %v", err)
	}

	// Expected: cost = $30, platform fee = 20% = $6, reward = $24
	// Convert to cents: $24 = 2400 cents
	expectedReward := int64(2400)
	expectedPlatformFee := int64(600)

	if reward != expectedReward {
		t.Errorf("expected reward %d, got %d", expectedReward, reward)
	}

	if platformFee != expectedPlatformFee {
		t.Errorf("expected platform fee %d, got %d", expectedPlatformFee, platformFee)
	}
}

func TestIssueReward(t *testing.T) {
	token := &mockTokenService{balances: make(map[string]int64)}
	oracle := &mockOracleService{prices: make(map[string]float64)}

	service := NewService(nil, token, oracle)

	minerID := "miner-1"
	amount := int64(1000)

	// This would require a database, so we just test the interfaces
	// In real test, mock the database
	err := service.IssueReward(nil, minerID, amount)
	// Expect error due to nil database
	if err == nil {
		t.Error("expected error due to nil database")
	}
}

func TestAITLock(t *testing.T) {
	lock := &AITLock{
		ID:       "lock-1",
		MinerID:  "miner-1",
		Amount:   1000,
		LockedAt: time.Now(),
		UnlockAt: time.Now().AddDate(0, 0, 30),
		Status:   "locked",
	}

	if lock.Status != "locked" {
		t.Errorf("expected status 'locked', got '%s'", lock.Status)
	}

	if lock.Amount != 1000 {
		t.Errorf("expected amount 1000, got %d", lock.Amount)
	}

	// Check if unlock date is 30 days after lock date
	daysDiff := int(lock.UnlockAt.Sub(lock.LockedAt).Hours() / 24)
	if daysDiff != 30 {
		t.Errorf("expected 30 days lock period, got %d", daysDiff)
	}
}

func TestRewardRecord(t *testing.T) {
	record := &RewardRecord{
		ID:          "record-1",
		MinerID:     "miner-1",
		Amount:      1000,
		Type:        "mining",
		Status:      "pending",
		Model:       "gpt-4",
		TokensUsed:  1000000,
		PlatformFee: 200,
		CreatedAt:   time.Now(),
	}

	if record.Status != "pending" {
		t.Errorf("expected status 'pending', got '%s'", record.Status)
	}

	if record.Type != "mining" {
		t.Errorf("expected type 'mining', got '%s'", record.Type)
	}
}

func TestModelUsage(t *testing.T) {
	usage := &ModelUsage{
		Model:       "gpt-4",
		Tokens:      1_000_000,
		RequestTime: time.Now(),
	}

	if usage.Model != "gpt-4" {
		t.Errorf("expected model 'gpt-4', got '%s'", usage.Model)
	}

	if usage.Tokens != 1_000_000 {
		t.Errorf("expected 1M tokens, got %d", usage.Tokens)
	}
}

func TestErrInsufficientBalance(t *testing.T) {
	if ErrInsufficientBalance.Error() != "insufficient balance" {
		t.Errorf("expected 'insufficient balance', got '%s'", ErrInsufficientBalance.Error())
	}
}

func TestGenerateID(t *testing.T) {
	id1 := generateID()
	id2 := generateID()

	if id1 == id2 {
		t.Error("generated IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated ID should not be empty")
	}
}

func TestRewardOverview(t *testing.T) {
	overview := &RewardOverview{
		TotalRewards:     10000,
		LockedRewards:    3000,
		AvailableRewards: 5000,
		PendingRewards:   2000,
	}

	if overview.TotalRewards != 10000 {
		t.Errorf("expected total rewards 10000, got %d", overview.TotalRewards)
	}

	if overview.LockedRewards != 3000 {
		t.Errorf("expected locked rewards 3000, got %d", overview.LockedRewards)
	}
}
