package gateway

import (
	"testing"
	"time"
)

func TestNewBifrostClient(t *testing.T) {
	client := NewBifrostClient("http://localhost:8080", "test-api-key", nil)

	if client == nil {
		t.Error("client should not be nil")
	}

	if client.baseURL != "http://localhost:8080" {
		t.Errorf("expected base URL 'http://localhost:8080', got '%s'", client.baseURL)
	}

	if client.apiKey != "test-api-key" {
		t.Error("API key should be set")
	}
}

func TestNewBifrostClientDefaultURL(t *testing.T) {
	client := NewBifrostClient("", "test-api-key", nil)

	if client.baseURL != "http://localhost:8080" {
		t.Errorf("expected default base URL 'http://localhost:8080', got '%s'", client.baseURL)
	}
}

func TestChatCompletionRequest(t *testing.T) {
	req := &ChatCompletionRequest{
		Model:       "gpt-4",
		MaxTokens:   100,
		Temperature: 0.7,
		Stream:      false,
		Messages: []ChatMessage{
			{Role: "system", Content: "You are a helpful assistant"},
			{Role: "user", Content: "Hello"},
		},
	}

	if req.Model != "gpt-4" {
		t.Errorf("expected model 'gpt-4', got '%s'", req.Model)
	}

	if len(req.Messages) != 2 {
		t.Errorf("expected 2 messages, got %d", len(req.Messages))
	}
}

func TestChatMessage(t *testing.T) {
	msg := ChatMessage{
		Role:    "user",
		Content: "Hello, world!",
	}

	if msg.Role != "user" {
		t.Errorf("expected role 'user', got '%s'", msg.Role)
	}

	if msg.Content != "Hello, world!" {
		t.Errorf("expected content 'Hello, world!', got '%s'", msg.Content)
	}
}

func TestRequestRecord(t *testing.T) {
	record := &RequestRecord{
		ID:           "req-1",
		MinerID:      "miner-1",
		AccountID:    "account-1",
		Model:        "gpt-4",
		Provider:     "openai",
		Status:       "processing",
		InputTokens:  100,
		OutputTokens: 50,
		Latency:      500,
		CreatedAt:    time.Now(),
	}

	if record.Status != "processing" {
		t.Errorf("expected status 'processing', got '%s'", record.Status)
	}

	if record.InputTokens != 100 {
		t.Errorf("expected 100 input tokens, got %d", record.InputTokens)
	}

	if record.OutputTokens != 50 {
		t.Errorf("expected 50 output tokens, got %d", record.OutputTokens)
	}
}

func TestUsageStats(t *testing.T) {
	stats := &UsageStats{
		TotalRequests:     100,
		TotalTokens:       50000,
		TotalInputTokens:  30000,
		TotalOutputTokens: 20000,
		AvgLatency:        250,
	}

	if stats.TotalRequests != 100 {
		t.Errorf("expected 100 total requests, got %d", stats.TotalRequests)
	}

	if stats.TotalTokens != 50000 {
		t.Errorf("expected 50000 total tokens, got %d", stats.TotalTokens)
	}

	// Verify token calculation
	expectedTotal := stats.TotalInputTokens + stats.TotalOutputTokens
	if stats.TotalTokens != expectedTotal {
		t.Errorf("total tokens should equal input + output: %d != %d", stats.TotalTokens, expectedTotal)
	}
}

func TestGenerateRequestID(t *testing.T) {
	id1 := generateRequestID()
	id2 := generateRequestID()

	if id1 == id2 {
		t.Error("generated request IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated request ID should not be empty")
	}

	// Should start with "req-"
	if len(id1) < 4 || id1[:4] != "req-" {
		t.Error("generated request ID should start with 'req-'")
	}
}

func TestClientRequestTracking(t *testing.T) {
	client := NewBifrostClient("http://localhost:8080", "test-key", nil)

	// Add a mock request record
	record := &RequestRecord{
		ID:        "req-test",
		MinerID:   "miner-1",
		Model:     "gpt-4",
		Status:    "completed",
		CreatedAt: time.Now(),
	}

	client.mu.Lock()
	client.requests[record.ID] = record
	client.mu.Unlock()

	// Retrieve the record
	retrieved, err := client.GetRequestRecord("req-test")
	if err != nil {
		t.Errorf("should be able to retrieve request: %v", err)
	}

	if retrieved.ID != "req-test" {
		t.Errorf("expected ID 'req-test', got '%s'", retrieved.ID)
	}

	// Try to retrieve non-existent record
	_, err = client.GetRequestRecord("non-existent")
	if err == nil {
		t.Error("should return error for non-existent record")
	}
}

func TestGetMinerUsageStats(t *testing.T) {
	client := NewBifrostClient("http://localhost:8080", "test-key", nil)

	// Add mock records
	now := time.Now()
	records := []*RequestRecord{
		{
			ID:           "req-1",
			MinerID:      "miner-1",
			InputTokens:  100,
			OutputTokens: 50,
			Latency:      200,
			CreatedAt:    now,
		},
		{
			ID:           "req-2",
			MinerID:      "miner-1",
			InputTokens:  200,
			OutputTokens: 100,
			Latency:      300,
			CreatedAt:    now,
		},
		{
			ID:           "req-3",
			MinerID:      "miner-2",
			InputTokens:  50,
			OutputTokens: 25,
			Latency:      100,
			CreatedAt:    now,
		},
	}

	client.mu.Lock()
	for _, r := range records {
		client.requests[r.ID] = r
	}
	client.mu.Unlock()

	// Get stats for miner-1
	stats, err := client.GetMinerUsageStats("miner-1", now.Add(-time.Hour))
	if err != nil {
		t.Errorf("should be able to get stats: %v", err)
	}

	if stats.TotalRequests != 2 {
		t.Errorf("expected 2 requests for miner-1, got %d", stats.TotalRequests)
	}

	if stats.TotalInputTokens != 300 {
		t.Errorf("expected 300 input tokens, got %d", stats.TotalInputTokens)
	}

	if stats.TotalOutputTokens != 150 {
		t.Errorf("expected 150 output tokens, got %d", stats.TotalOutputTokens)
	}

	// Average latency should be (200 + 300) / 2 = 250
	if stats.AvgLatency != 250 {
		t.Errorf("expected average latency 250, got %d", stats.AvgLatency)
	}
}
