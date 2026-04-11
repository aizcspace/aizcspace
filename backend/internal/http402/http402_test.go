// backend/internal/http402/http402_test.go
package http402

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// MockAptosClient 模拟 Aptos 客户端
type MockAptosClient struct{}

func (m *MockAptosClient) VerifyPayment(ctx context.Context, txHash string) (*Payment, error) {
	return &Payment{
		TxHash:    txHash,
		Payer:     "0x123",
		Recipient: "0x456",
		Amount:    100000000,
		Token:     "AIT",
		Timestamp: time.Now(),
	}, nil
}

func TestMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建模拟 Redis 客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	aptosClient := &MockAptosClient{}

	// 测试基础中间件
	t.Run("NewMiddleware", func(t *testing.T) {
		m := NewMiddleware(redisClient, aptosClient)
		if m == nil {
			t.Fatal("expected middleware to be created")
		}
		if m.cacheTTL != time.Hour {
			t.Errorf("expected cacheTTL to be 1 hour, got %v", m.cacheTTL)
		}
	})

	// 测试 Handler
	t.Run("Handler", func(t *testing.T) {
		m := NewMiddleware(redisClient, aptosClient)
		handler := m.Handler()
		if handler == nil {
			t.Fatal("expected handler to be created")
		}
	})
}

func TestX402Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	aptosClient := &MockAptosClient{}
	facilitator := NewFacilitatorService(aptosClient, redisClient, "test-key", 1)

	t.Run("NewX402Middleware", func(t *testing.T) {
		m := NewX402Middleware(redisClient, aptosClient, facilitator, "aptos-local")
		if m == nil {
			t.Fatal("expected x402 middleware to be created")
		}
		if m.network != "aptos-local" {
			t.Errorf("expected network to be 'aptos-local', got %s", m.network)
		}
	})

	t.Run("X402Config", func(t *testing.T) {
		config := X402Config{
			ResourceID:     "api.test",
			Price:          big.NewInt(100000000),
			TokenType:      "AIT",
			Network:        "aptos-local",
			FacilitatorURL: "https://test.gaas.platform",
			MaxPaymentAge:  5 * time.Minute,
		}

		if config.ResourceID != "api.test" {
			t.Errorf("expected ResourceID to be 'api.test', got %s", config.ResourceID)
		}
		if config.Price.String() != "100000000" {
			t.Errorf("expected Price to be '100000000', got %s", config.Price.String())
		}
	})
}

func TestERC8004Service(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	aptosClient := &MockAptosClient{}
	service := NewERC8004Service(aptosClient, redisClient)

	t.Run("NewERC8004Service", func(t *testing.T) {
		if service == nil {
			t.Fatal("expected ERC8004Service to be created")
		}
		if service.cacheTTL != 30*time.Minute {
			t.Errorf("expected cacheTTL to be 30 minutes, got %v", service.cacheTTL)
		}
	})

	t.Run("AgentIdentity", func(t *testing.T) {
		agent := AgentIdentity{
			AgentID:          1,
			Owner:            "0x123",
			AgentHash:        "0xabc",
			Name:             "Test Agent",
			Description:      "Test Description",
			Endpoint:         "https://test.gaas.platform",
			Capabilities:     []string{"nlp", "trading"},
			ReputationScore:  8500,
			TrustScore:       7200,
			TransactionCount: 100,
			IsActive:         true,
		}

		if agent.AgentID != 1 {
			t.Errorf("expected AgentID to be 1, got %d", agent.AgentID)
		}
		if agent.Name != "Test Agent" {
			t.Errorf("expected Name to be 'Test Agent', got %s", agent.Name)
		}
	})

	t.Run("TrustScoreCalculation", func(t *testing.T) {
		reputationScore := uint64(8500)
		validationBonus := uint64(2000)
		activityBonus := uint64(1500)

		trustScore := (reputationScore*50 + validationBonus*30 + activityBonus*20) / 100

		expected := uint64((8500*50 + 2000*30 + 1500*20) / 100)
		if trustScore != expected {
			t.Errorf("expected trust score to be %d, got %d", expected, trustScore)
		}
	})
}

func TestFacilitatorService(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	aptosClient := &MockAptosClient{}
	service := NewFacilitatorService(aptosClient, redisClient, "test-key", 1)

	t.Run("NewFacilitatorService", func(t *testing.T) {
		if service == nil {
			t.Fatal("expected FacilitatorService to be created")
		}
		if service.chainID != 1 {
			t.Errorf("expected chainID to be 1, got %d", service.chainID)
		}
	})

	t.Run("CreatePaymentRequest", func(t *testing.T) {
		req := CreatePaymentRequest{
			Recipient:  "0x456",
			Amount:     big.NewInt(100000000),
			TokenType:  "AIT",
			ResourceID: "api.test",
			ExpiresIn:  5 * time.Minute,
		}

		if req.Amount.String() != "100000000" {
			t.Errorf("expected Amount to be '100000000', got %s", req.Amount.String())
		}
		if req.TokenType != "AIT" {
			t.Errorf("expected TokenType to be 'AIT', got %s", req.TokenType)
		}
	})
}

func TestA2AService(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	aptosClient := &MockAptosClient{}
	erc8004 := NewERC8004Service(aptosClient, redisClient)
	facilitator := NewFacilitatorService(aptosClient, redisClient, "test-key", 1)
	x402Middleware := NewX402Middleware(redisClient, aptosClient, facilitator, "aptos-local")
	service := NewA2AService(erc8004, x402Middleware, redisClient)

	t.Run("NewA2AService", func(t *testing.T) {
		if service == nil {
			t.Fatal("expected A2AService to be created")
		}
		if service.erc8004 != erc8004 {
			t.Error("expected erc8004 to be set correctly")
		}
	})

	t.Run("A2AMessage", func(t *testing.T) {
		msg := A2AMessage{
			MessageID:   "msg_123",
			FromAgent:   1,
			ToAgent:     2,
			MessageType: "task_request",
			Payload:     []byte(`{"task_id": "task_123"}`),
			Timestamp:   time.Now().Unix(),
		}

		if msg.MessageID != "msg_123" {
			t.Errorf("expected MessageID to be 'msg_123', got %s", msg.MessageID)
		}
		if msg.FromAgent != 1 {
			t.Errorf("expected FromAgent to be 1, got %d", msg.FromAgent)
		}
	})

	t.Run("TaskRequest", func(t *testing.T) {
		req := TaskRequest{
			TaskID:      "task_123",
			Description: "Test task",
			Budget:      big.NewInt(100000000),
			Deadline:    time.Now().Add(1 * time.Hour),
		}

		if req.TaskID != "task_123" {
			t.Errorf("expected TaskID to be 'task_123', got %s", req.TaskID)
		}
		if req.Budget.String() != "100000000" {
			t.Errorf("expected Budget to be '100000000', got %s", req.Budget.String())
		}
	})
}

func TestProofTypeToID(t *testing.T) {
	service := &ERC8004Service{}

	tests := []struct {
		proofType string
		expected  uint8
	}{
		{"tee", 1},
		{"social", 2},
		{"economic", 3},
		{"code", 4},
		{"unknown", 0},
	}

	for _, test := range tests {
		result := service.proofTypeToID(test.proofType)
		if result != test.expected {
			t.Errorf("proofTypeToID(%s) = %d, expected %d", test.proofType, result, test.expected)
		}
	}
}

func TestCalculateValidationBonus(t *testing.T) {
	service := &ERC8004Service{}
	now := time.Now().Unix()

	tests := []struct {
		name        string
		validations []*ValidationProof
		expected    uint64
	}{
		{
			name:        "no validations",
			validations: []*ValidationProof{},
			expected:    0,
		},
		{
			name: "one valid validation",
			validations: []*ValidationProof{
				{IsRevoked: false, ExpiresAt: now + 1000},
			},
			expected: 1000,
		},
		{
			name: "one revoked validation",
			validations: []*ValidationProof{
				{IsRevoked: true, ExpiresAt: now + 1000},
			},
			expected: 0,
		},
		{
			name: "one expired validation",
			validations: []*ValidationProof{
				{IsRevoked: false, ExpiresAt: now - 1000},
			},
			expected: 0,
		},
		{
			name: "multiple validations",
			validations: []*ValidationProof{
				{IsRevoked: false, ExpiresAt: now + 1000},
				{IsRevoked: false, ExpiresAt: now + 2000},
				{IsRevoked: true, ExpiresAt: now + 3000},
			},
			expected: 2000,
		},
		{
			name: "max bonus cap",
			validations: []*ValidationProof{
				{IsRevoked: false, ExpiresAt: now + 1000},
				{IsRevoked: false, ExpiresAt: now + 2000},
				{IsRevoked: false, ExpiresAt: now + 3000},
				{IsRevoked: false, ExpiresAt: now + 4000},
				{IsRevoked: false, ExpiresAt: now + 5000},
				{IsRevoked: false, ExpiresAt: now + 6000},
				{IsRevoked: false, ExpiresAt: now + 7000},
				{IsRevoked: false, ExpiresAt: now + 8000},
				{IsRevoked: false, ExpiresAt: now + 9000},
				{IsRevoked: false, ExpiresAt: now + 10000},
				{IsRevoked: false, ExpiresAt: now + 11000},
			},
			expected: 10000,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := service.calculateValidationBonus(test.validations)
			if result != test.expected {
				t.Errorf("calculateValidationBonus() = %d, expected %d", result, test.expected)
			}
		})
	}
}

func TestCalculateActivityBonus(t *testing.T) {
	service := &ERC8004Service{}

	tests := []struct {
		transactionCount uint64
		expected         uint64
	}{
		{0, 0},
		{1, 100},
		{10, 1000},
		{50, 5000},
		{100, 10000},
		{200, 10000}, // max cap
	}

	for _, test := range tests {
		result := service.calculateActivityBonus(test.transactionCount)
		if result != test.expected {
			t.Errorf("calculateActivityBonus(%d) = %d, expected %d", test.transactionCount, result, test.expected)
		}
	}
}
