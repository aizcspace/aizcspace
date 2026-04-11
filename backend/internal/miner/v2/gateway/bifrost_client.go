// Package gateway provides Bifrost AI Gateway integration for miner v2
package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// BifrostClient provides integration with Bifrost AI Gateway
type BifrostClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger

	// Request tracking
	mu       sync.RWMutex
	requests map[string]*RequestRecord
}

// RequestRecord tracks a request through the gateway
type RequestRecord struct {
	ID          string    `json:"id"`
	MinerID     string    `json:"miner_id"`
	AccountID   string    `json:"account_id"`
	Model       string    `json:"model"`
	Provider    string    `json:"provider"`
	Status      string    `json:"status"`
	InputTokens int64     `json:"input_tokens"`
	OutputTokens int64    `json:"output_tokens"`
	Latency     int64     `json:"latency_ms"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model       string          `json:"model"`
	Messages    []ChatMessage   `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int         `json:"index"`
		Message ChatMessage `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// UsageStats tracks usage statistics
type UsageStats struct {
	TotalRequests   int64
	TotalTokens     int64
	TotalInputTokens int64
	TotalOutputTokens int64
	AvgLatency      int64
}

// NewBifrostClient creates a new Bifrost client
func NewBifrostClient(baseURL, apiKey string, logger *slog.Logger) *BifrostClient {
	if baseURL == "" {
		baseURL = "http://localhost:8080" // Default Bifrost port
	}

	return &BifrostClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 120 * time.Second},
		logger:     logger,
		requests:   make(map[string]*RequestRecord),
	}
}

// ForwardRequest forwards a request to the appropriate AI provider through Bifrost
func (c *BifrostClient) ForwardRequest(ctx context.Context, minerID, accountID, provider string, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	start := time.Now()

	// Create request record
	record := &RequestRecord{
		ID:        generateRequestID(),
		MinerID:   minerID,
		AccountID: accountID,
		Model:     req.Model,
		Provider:  provider,
		Status:    "processing",
		CreatedAt: time.Now(),
	}

	c.mu.Lock()
	c.requests[record.ID] = record
	c.mu.Unlock()

	// Build target URL based on provider
	targetURL := fmt.Sprintf("%s/v1/chat/completions", c.baseURL)

	// Prepare request body
	body, err := json.Marshal(req)
	if err != nil {
		record.Status = "error"
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewReader(body))
	if err != nil {
		record.Status = "error"
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("X-Miner-ID", minerID)
	httpReq.Header.Set("X-Account-ID", accountID)
	httpReq.Header.Set("X-Provider", provider)

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		record.Status = "error"
		c.updateRecord(record, 0, 0, time.Since(start).Milliseconds())
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		record.Status = "error"
		c.updateRecord(record, 0, 0, time.Since(start).Milliseconds())
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		record.Status = "error"
		c.updateRecord(record, 0, 0, time.Since(start).Milliseconds())
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		record.Status = "error"
		c.updateRecord(record, 0, 0, time.Since(start).Milliseconds())
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Update record with usage
	record.Status = "completed"
	c.updateRecord(record, int64(chatResp.Usage.PromptTokens), int64(chatResp.Usage.CompletionTokens), time.Since(start).Milliseconds())

	c.logger.Info("request forwarded",
		"request_id", record.ID,
		"miner_id", minerID,
		"model", req.Model,
		"tokens", chatResp.Usage.TotalTokens,
		"latency_ms", time.Since(start).Milliseconds(),
	)

	return &chatResp, nil
}

// updateRecord updates the request record
func (c *BifrostClient) updateRecord(record *RequestRecord, inputTokens, outputTokens, latency int64) {
	now := time.Now()
	record.CompletedAt = &now
	record.InputTokens = inputTokens
	record.OutputTokens = outputTokens
	record.Latency = latency

	c.mu.Lock()
	c.requests[record.ID] = record
	c.mu.Unlock()
}

// GetRequestRecord returns a request record by ID
func (c *BifrostClient) GetRequestRecord(requestID string) (*RequestRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	record, ok := c.requests[requestID]
	if !ok {
		return nil, errors.New("request not found")
	}
	return record, nil
}

// GetMinerUsageStats returns usage statistics for a miner
func (c *BifrostClient) GetMinerUsageStats(minerID string, since time.Time) (*UsageStats, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var stats UsageStats
	var totalLatency int64
	var count int64

	for _, record := range c.requests {
		if record.MinerID == minerID && record.CreatedAt.After(since) {
			stats.TotalRequests++
			stats.TotalInputTokens += record.InputTokens
			stats.TotalOutputTokens += record.OutputTokens
			stats.TotalTokens += record.InputTokens + record.OutputTokens
			if record.Latency > 0 {
				totalLatency += record.Latency
				count++
			}
		}
	}

	if count > 0 {
		stats.AvgLatency = totalLatency / count
	}

	return &stats, nil
}

// GetAccountUsageStats returns usage statistics for an account
func (c *BifrostClient) GetAccountUsageStats(accountID string, since time.Time) (*UsageStats, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var stats UsageStats
	var totalLatency int64
	var count int64

	for _, record := range c.requests {
		if record.AccountID == accountID && record.CreatedAt.After(since) {
			stats.TotalRequests++
			stats.TotalInputTokens += record.InputTokens
			stats.TotalOutputTokens += record.OutputTokens
			stats.TotalTokens += record.InputTokens + record.OutputTokens
			if record.Latency > 0 {
				totalLatency += record.Latency
				count++
			}
		}
	}

	if count > 0 {
		stats.AvgLatency = totalLatency / count
	}

	return &stats, nil
}

// ListModels returns available models from Bifrost
func (c *BifrostClient) ListModels(ctx context.Context) ([]string, error) {
	url := fmt.Sprintf("%s/v1/models", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var models []string
	for _, m := range result.Data {
		models = append(models, m.ID)
	}

	return models, nil
}

// CheckHealth checks if Bifrost is healthy
func (c *BifrostClient) CheckHealth(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bifrost health check failed: %d", resp.StatusCode)
	}

	return nil
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	return fmt.Sprintf("req-%d-%s", time.Now().UnixNano(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
