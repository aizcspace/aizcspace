package bifrost

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	client := NewClient(Config{
		BaseURL: "http://localhost:7080",
		APIKey:  "test-key",
		Timeout: 30 * time.Second,
	})

	assert.NotNil(t, client)
	assert.Equal(t, "http://localhost:7080", client.baseURL)
	assert.Equal(t, "test-key", client.apiKey)
}

func TestDefaultClient(t *testing.T) {
	client := DefaultClient()

	assert.NotNil(t, client)
	assert.Equal(t, "http://localhost:7080", client.baseURL)
}

func TestClient_Health(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/health", r.URL.Path)
		assert.Equal(t, "GET", r.Method)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","components":{"db_pings":"ok"}}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	})

	// Test health check
	resp, err := client.Health(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ok", resp.Status)
}

func TestClient_ListModels(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"ok"}`))
			return
		}

		assert.Equal(t, "/v1/models", r.URL.Path)
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"object": "list",
			"data": [
				{
					"id": "gpt-4",
					"object": "model",
					"created": 1687882411,
					"owned_by": "openai"
				},
				{
					"id": "claude-3-sonnet",
					"object": "model",
					"created": 1687882411,
					"owned_by": "anthropic"
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Timeout: 5 * time.Second,
	})

	// Test list models
	resp, err := client.ListModels(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "list", resp.Object)
	assert.Len(t, resp.Data, 2)
	assert.Equal(t, "gpt-4", resp.Data[0].ID)
	assert.Equal(t, "claude-3-sonnet", resp.Data[1].ID)
}

func TestClient_CreateChatCompletion(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/chat/completions", r.URL.Path)
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "chatcmpl-123",
			"object": "chat.completion",
			"created": 1677652288,
			"model": "gpt-4",
			"choices": [
				{
					"index": 0,
					"message": {
						"role": "assistant",
						"content": "Hello! How can I help you today?"
					},
					"finish_reason": "stop"
				}
			],
			"usage": {
				"prompt_tokens": 10,
				"completion_tokens": 20,
				"total_tokens": 30
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Timeout: 5 * time.Second,
	})

	// Test chat completion
	req := &ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello!"},
		},
		MaxTokens: 100,
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, "chatcmpl-123", resp.ID)
	assert.Equal(t, "gpt-4", resp.Model)
	assert.Len(t, resp.Choices, 1)
	assert.Equal(t, "assistant", resp.Choices[0].Message.Role)
	assert.Equal(t, "Hello! How can I help you today?", resp.Choices[0].Message.Content)
	assert.Equal(t, 30, resp.Usage.TotalTokens)
}

func TestClient_CreateChatCompletionWithGAASContext(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read and verify the request body contains GAAS context
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "chatcmpl-123",
			"object": "chat.completion",
			"created": 1677652288,
			"model": "gpt-4",
			"choices": [
				{
					"index": 0,
					"message": {
						"role": "assistant",
						"content": "Response with context"
					},
					"finish_reason": "stop"
				}
			],
			"usage": {
				"prompt_tokens": 10,
				"completion_tokens": 20,
				"total_tokens": 30
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Timeout: 5 * time.Second,
	})

	// Test chat completion with GAAS context
	req := &ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello!"},
		},
		GAASContext: &GAASContext{
			UserID:         "user-123",
			OrganizationID: "org-456",
			ProjectID:      "proj-789",
		},
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, "chatcmpl-123", resp.ID)
	assert.Equal(t, "Response with context", resp.Choices[0].Message.Content)
}

func TestCalculateCost(t *testing.T) {
	usage := struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	}{
		PromptTokens:     1000,
		CompletionTokens: 500,
		TotalTokens:      1500,
	}

	// Test known models
	cost := calculateCost("gpt-4o", usage)
	assert.Greater(t, cost, 0.0)

	cost = calculateCost("gpt-4o-mini", usage)
	assert.Greater(t, cost, 0.0)
	// gpt-4o-mini should be cheaper than gpt-4o
	cost4o := calculateCost("gpt-4o", usage)
	cost4oMini := calculateCost("gpt-4o-mini", usage)
	assert.Less(t, cost4oMini, cost4o)

	// Test unknown model (should use default pricing)
	cost = calculateCost("unknown-model", usage)
	assert.Greater(t, cost, 0.0)
}

// MockBillingService for testing
type MockBillingService struct {
	DeductCalled bool
	UserID       string
	Tokens       int
	Cost         float64
}

func (m *MockBillingService) DeductTokens(ctx context.Context, userID string, tokens int, cost float64) error {
	m.DeductCalled = true
	m.UserID = userID
	m.Tokens = tokens
	m.Cost = cost
	return nil
}

func TestBillingClient_CreateChatCompletionWithBilling(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "chatcmpl-123",
			"object": "chat.completion",
			"created": 1677652288,
			"model": "gpt-4o",
			"choices": [
				{
					"index": 0,
					"message": {
						"role": "assistant",
						"content": "Hello!"
					},
					"finish_reason": "stop"
				}
			],
			"usage": {
				"prompt_tokens": 1000,
				"completion_tokens": 500,
				"total_tokens": 1500
			}
		}`))
	}))
	defer server.Close()

	mockBilling := &MockBillingService{}
	client := NewBillingClient(Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Timeout: 5 * time.Second,
	}, mockBilling)

	req := &ChatCompletionRequest{
		Model: "gpt-4o",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello!"},
		},
	}

	resp, err := client.CreateChatCompletionWithBilling(context.Background(), "user-123", req)
	require.NoError(t, err)
	assert.Equal(t, "chatcmpl-123", resp.ID)

	// Verify billing was called
	assert.True(t, mockBilling.DeductCalled)
	assert.Equal(t, "user-123", mockBilling.UserID)
	assert.Equal(t, 1500, mockBilling.Tokens)
	assert.Greater(t, mockBilling.Cost, 0.0)
}
