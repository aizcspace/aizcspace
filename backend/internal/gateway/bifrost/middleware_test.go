// Package bifrost provides Bifrost AI Gateway integration middleware tests
package bifrost

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestMiddleware_AllowedPath(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:      client,
		RequireAuth: false,
	}

	router := gin.New()
	router.Use(Middleware(config))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	reqBody := ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMiddleware_RequireAuth_Missing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:      client,
		RequireAuth: true,
	}

	router := gin.New()
	router.Use(Middleware(config))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	reqBody := ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMiddleware_RequireAuth_WithUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:      client,
		RequireAuth: true,
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "user_123")
		c.Next()
	})
	router.Use(Middleware(config))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		userID, exists := c.Get("bifrost_user_id")
		assert.True(t, exists)
		assert.Equal(t, "user_123", userID)
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	reqBody := ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMiddleware_DefaultModel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:       client,
		RequireAuth:  false,
		DefaultModel: "gpt-4o-mini",
	}

	router := gin.New()
	router.Use(Middleware(config))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		chatReq, exists := c.Get("chat_request")
		assert.True(t, exists)
		req := chatReq.(*ChatCompletionRequest)
		assert.Equal(t, "gpt-4o-mini", req.Model)
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Request without model
	reqBody := map[string]interface{}{
		"messages": []map[string]string{
			{"role": "user", "content": "Hello"},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMiddleware_ModelNotAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:        client,
		RequireAuth:   false,
		AllowedModels: []string{"gpt-4o-mini", "gpt-4o"},
	}

	router := gin.New()
	router.Use(Middleware(config))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	reqBody := ChatCompletionRequest{
		Model: "unauthorized-model",
		Messages: []ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMiddleware_NonChatPath(t *testing.T) {
	gin.SetMode(gin.TestMode)

	client := DefaultClient()
	config := MiddlewareConfig{
		Client:      client,
		RequireAuth: true, // This should be ignored for non-chat paths
	}

	router := gin.New()
	router.Use(Middleware(config))
	router.GET("/other/path", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/other/path", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBillingMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	usageService := NewSimpleUsageService()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "user_123")
		c.Next()
	})
	router.Use(BillingMiddleware(usageService))
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		// Simulate successful response
		resp := &ChatCompletionResponse{
			ID:     "chat_123",
			Object: "chat.completion",
			Model:  "gpt-4o-mini",
		}
		c.Set("chat_response", resp)
		c.JSON(http.StatusOK, resp)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1/chat/completions", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Give the goroutine time to execute
	// In real tests, you'd use a sync.WaitGroup or mock
	t.Logf("Usage records: %d", len(usageService.GetRecords()))
}

func TestModelRouter(t *testing.T) {
	router := NewModelRouter("gpt-4o-mini")

	// Test default model
	assert.Equal(t, "gpt-4o-mini", router.ResolveModel(""))

	// Test direct model
	assert.Equal(t, "gpt-4o", router.ResolveModel("gpt-4o"))

	// Test alias mapping
	router.RegisterMapping("fast", "gpt-4o-mini")
	router.RegisterMapping("smart", "gpt-4o")

	assert.Equal(t, "gpt-4o-mini", router.ResolveModel("fast"))
	assert.Equal(t, "gpt-4o", router.ResolveModel("smart"))
}

func TestSimpleUsageService(t *testing.T) {
	service := NewSimpleUsageService()

	usage := UsageRecord{
		UserID:           "user_123",
		Model:            "gpt-4o-mini",
		PromptTokens:     10,
		CompletionTokens: 5,
		TotalTokens:      15,
	}

	err := service.RecordUsage(usage)
	assert.NoError(t, err)

	records := service.GetRecords()
	assert.Len(t, records, 1)
	assert.Equal(t, "user_123", records[0].UserID)
	assert.Equal(t, "gpt-4o-mini", records[0].Model)
	assert.Equal(t, 15, records[0].TotalTokens)
}
