// Package aiapi provides HTTP handlers for miner AI API
package aiapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/miner/aiapi/service"
	"gaas-platform/backend/internal/miner/aiapi/types"
	"github.com/gin-gonic/gin"
)

// ListModels handles list models request (OpenAI compatible)
func (h *Handler) ListModels(c *gin.Context) {
	models, err := h.service.ListModels(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"object": "list",
		"data":   models,
	})
}

// ChatCompletion handles chat completion request (OpenAI compatible)
func (h *Handler) ChatCompletion(c *gin.Context) {
	// Get API key from header
	apiKey := c.GetHeader("X-API-Key")
	if apiKey == "" {
		apiKey = c.GetHeader("Authorization")
		if len(apiKey) > 7 && apiKey[:7] == "Bearer " {
			apiKey = apiKey[7:]
		}
	}

	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
		return
	}

	// Validate API key
	key, err := h.service.ValidateAPIKey(c.Request.Context(), apiKey)
	if err != nil {
		switch err {
		case service.ErrInvalidAPIKey:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
		case service.ErrAPIKeyDisabled:
			c.JSON(http.StatusForbidden, gin.H{"error": "API key is disabled"})
		case service.ErrAPIKeyExpired:
			c.JSON(http.StatusForbidden, gin.H{"error": "API key has expired"})
		case service.ErrBudgetExceeded:
			c.JSON(http.StatusForbidden, gin.H{"error": "monthly budget exceeded"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Check rate limit
	if err := h.service.CheckRateLimit(c.Request.Context(), key); err != nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
		return
	}

	// Parse request
	var req types.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle streaming
	if req.Stream {
		// Set headers for streaming
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")

		// Get streaming response
		stream, err := h.service.StreamChatCompletion(c.Request.Context(), key, &req)
		if err != nil {
			switch err {
			case service.ErrBifrostNotConfigured:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI gateway not configured"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Stream responses
		c.Stream(func(w io.Writer) bool {
			resp, ok := <-stream
			if !ok {
				return false
			}

			data, _ := json.Marshal(resp)
			w.Write([]byte("data: "))
			w.Write(data)
			w.Write([]byte("\n\n"))
			return true
		})

		// Send DONE
		c.Writer.Write([]byte("data: [DONE]\n\n"))
		return
	}

	// Handle non-streaming
	resp, err := h.service.ChatCompletion(c.Request.Context(), key, &req)
	if err != nil {
		switch err {
		case service.ErrInsufficientBalance:
			c.JSON(http.StatusPaymentRequired, gin.H{"error": "insufficient balance"})
		case service.ErrNoAvailableMiner:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no available miners"})
		case service.ErrBifrostNotConfigured:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI gateway not configured"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateAPIKey handles create API key request
func (h *Handler) CreateAPIKey(c *gin.Context) {
	userID := c.GetString("user_id")

	var req types.CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	key, err := h.service.CreateAPIKey(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, key)
}

// ListAPIKeys handles list API keys request
func (h *Handler) ListAPIKeys(c *gin.Context) {
	userID := c.GetString("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	keys, total, err := h.service.ListAPIKeys(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"keys":      keys,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetAPIKey handles get API key request
func (h *Handler) GetAPIKey(c *gin.Context) {
	userID := c.GetString("user_id")
	keyID := c.Param("id")

	key, err := h.service.GetAPIKey(c.Request.Context(), userID, keyID)
	if err != nil {
		if err == service.ErrInvalidAPIKey {
			c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, key)
}

// DeleteAPIKey handles delete API key request
func (h *Handler) DeleteAPIKey(c *gin.Context) {
	userID := c.GetString("user_id")
	keyID := c.Param("id")

	if err := h.service.DeleteAPIKey(c.Request.Context(), userID, keyID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API key deleted"})
}

// GetUsage handles get usage statistics request
func (h *Handler) GetUsage(c *gin.Context) {
	userID := c.GetString("user_id")
	period := c.DefaultQuery("period", "")

	if period == "" {
		// Default to current month
		period = time.Now().Format("2006-01")
	}

	stats, err := h.service.GetUsageStats(c.Request.Context(), userID, period)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAPIKeyUsage handles get API key usage request
func (h *Handler) GetAPIKeyUsage(c *gin.Context) {
	userID := c.GetString("user_id")
	keyID := c.Param("key_id")

	stats, err := h.service.GetAPIKeyUsage(c.Request.Context(), userID, keyID)
	if err != nil {
		if err == service.ErrInvalidAPIKey {
			c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetPricing handles get model pricing request
func (h *Handler) GetPricing(c *gin.Context) {
	pricing := h.service.GetModelPricing()
	c.JSON(http.StatusOK, gin.H{"pricing": pricing})
}
