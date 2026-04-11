package aimodel

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gaas-platform/backend/internal/gateway/bifrost"
)

func TestHandler_ListModels(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock Bifrost server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"object": "list",
			"data": [
				{
					"id": "gpt-4o",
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

	// Create handler with mock client
	client := bifrost.NewClient(bifrost.Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	})
	handler := NewHandler(client)

	// Setup router
	router := gin.New()
	router.GET("/api/v1/ai-models", handler.ListModels)

	// Make request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/ai-models", nil)
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var resp ListModelsResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, 2, resp.Total)
	assert.Len(t, resp.Models, 2)
	assert.Equal(t, "gpt-4o", resp.Models[0].ID)
	assert.Equal(t, "GPT-4o", resp.Models[0].Name)
	assert.Equal(t, "openai", resp.Models[0].Provider)
}

func TestHandler_GetModel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock Bifrost server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"object": "list",
			"data": [
				{
					"id": "gpt-4o",
					"object": "model",
					"created": 1687882411,
					"owned_by": "openai"
				}
			]
		}`))
	}))
	defer server.Close()

	client := bifrost.NewClient(bifrost.Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	})
	handler := NewHandler(client)

	router := gin.New()
	router.GET("/api/v1/ai-models/:id", handler.GetModel)

	t.Run("returns model when found", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/ai-models/gpt-4o", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp AIModelResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "gpt-4o", resp.ID)
		assert.Equal(t, "GPT-4o", resp.Name)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/ai-models/nonexistent", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestHandler_ChatCompletion(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock Bifrost server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/chat/completions", r.URL.Path)
		assert.Equal(t, "POST", r.Method)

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
						"content": "Hello! How can I help you?"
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

	client := bifrost.NewClient(bifrost.Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	})
	handler := NewHandler(client)

	router := gin.New()
	router.POST("/api/v1/ai-models/chat", handler.ChatCompletion)

	t.Run("returns chat completion", func(t *testing.T) {
		body := map[string]interface{}{
			"model":   "gpt-4o",
			"message": "Hello!",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/ai-models/chat", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp ChatCompletionResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "chatcmpl-123", resp.ID)
		assert.Equal(t, "gpt-4o", resp.Model)
		assert.Equal(t, "Hello! How can I help you?", resp.Content)
		assert.Equal(t, 30, resp.Usage.TotalTokens)
	})

	t.Run("returns error when model is missing", func(t *testing.T) {
		body := map[string]interface{}{
			"message": "Hello!",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/ai-models/chat", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("returns error when message is missing", func(t *testing.T) {
		body := map[string]interface{}{
			"model": "gpt-4o",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/ai-models/chat", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetModelName(t *testing.T) {
	tests := []struct {
		modelID  string
		expected string
	}{
		{"gpt-4", "GPT-4"},
		{"gpt-4o", "GPT-4o"},
		{"gpt-4o-mini", "GPT-4o Mini"},
		{"claude-3-opus", "Claude 3 Opus"},
		{"claude-3-5-sonnet", "Claude 3.5 Sonnet"},
		{"gemini-2.0-flash", "Gemini 2.0 Flash"},
		{"unknown-model", "unknown-model"},
	}

	for _, tt := range tests {
		t.Run(tt.modelID, func(t *testing.T) {
			result := getModelName(tt.modelID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetModelPricing(t *testing.T) {
	// Test known models have pricing
	pricing := getModelPricing("gpt-4o")
	assert.Greater(t, pricing.InputPrice, 0.0)
	assert.Greater(t, pricing.OutputPrice, 0.0)

	pricing = getModelPricing("gpt-4o-mini")
	assert.Greater(t, pricing.InputPrice, 0.0)
	assert.Greater(t, pricing.OutputPrice, 0.0)

	// gpt-4o-mini should be cheaper than gpt-4o
	pricing4o := getModelPricing("gpt-4o")
	pricing4oMini := getModelPricing("gpt-4o-mini")
	assert.Less(t, pricing4oMini.InputPrice, pricing4o.InputPrice)

	// Unknown model should return default pricing
	pricing = getModelPricing("unknown-model")
	assert.Greater(t, pricing.InputPrice, 0.0)
	assert.Greater(t, pricing.OutputPrice, 0.0)
}

func TestGetModelCapabilities(t *testing.T) {
	// Test vision models
	caps := getModelCapabilities("gpt-4o")
	assert.Contains(t, caps, "text-generation")
	assert.Contains(t, caps, "vision")

	caps = getModelCapabilities("claude-3-opus")
	assert.Contains(t, caps, "text-generation")
	assert.Contains(t, caps, "vision")

	// Test non-vision model
	caps = getModelCapabilities("gpt-3.5-turbo")
	assert.Contains(t, caps, "text-generation")
	assert.NotContains(t, caps, "vision")
}
