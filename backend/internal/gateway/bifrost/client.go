// Package bifrost provides a Go client for Bifrost AI Gateway integration
// Bifrost is a unified AI Gateway that supports 15+ LLM providers with
// semantic caching, MCP protocol support, and intelligent routing.
package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is the Bifrost AI Gateway client
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// Config holds the client configuration
type Config struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

// NewClient creates a new Bifrost client
func NewClient(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	return &Client{
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// DefaultClient returns a client with default configuration for GAAS
func DefaultClient() *Client {
	return NewClient(Config{
		BaseURL: "http://localhost:7080", // GAAS Bifrost port
		APIKey:  "",
		Timeout: 30 * time.Second,
	})
}

// ChatMessage represents a message in the chat completion request
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionRequest represents a request to the chat completions API
type ChatCompletionRequest struct {
	Model       string                 `json:"model"`
	Messages    []ChatMessage          `json:"messages"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	Temperature float64                `json:"temperature,omitempty"`
	TopP        float64                `json:"top_p,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	User        string                 `json:"user,omitempty"`
	GAASContext *GAASContext           `json:"gaas_context,omitempty"`
}

// GAASContext contains GAAS-specific context for billing and auth
type GAASContext struct {
	UserID         string `json:"user_id,omitempty"`
	OrganizationID string `json:"organization_id,omitempty"`
	ProjectID      string `json:"project_id,omitempty"`
	APIKeyID       string `json:"api_key_id,omitempty"`
}

// ChatCompletionResponse represents the response from the chat completions API
type ChatCompletionResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// CreateChatCompletion sends a chat completion request to Bifrost
func (c *Client) CreateChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	url := fmt.Sprintf("%s/v1/chat/completions", c.baseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// Model represents a model available through Bifrost
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ListModelsResponse represents the response from the list models API
type ListModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// ListModels returns a list of available models
func (c *Client) ListModels(ctx context.Context) (*ListModelsResponse, error) {
	url := fmt.Sprintf("%s/v1/models", c.baseURL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result ListModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// 处理模型数据：移除 litellm-proxy 前缀，清理 owned_by
	for i := range result.Data {
		model := &result.Data[i]
		// 移除 ID 中的 litellm-proxy 前缀（支持横杠和斜杠两种格式）
		model.ID = strings.TrimPrefix(model.ID, "litellm-proxy-")
		model.ID = strings.TrimPrefix(model.ID, "litellm-proxy/")
		// 如果 owned_by 是 litellm-proxy，则根据模型ID推断实际的提供商
		if model.OwnedBy == "litellm-proxy" {
			model.OwnedBy = inferProviderFromModelID(model.ID)
		}
	}

	return &result, nil
}

// inferProviderFromModelID 从模型ID推断提供商
func inferProviderFromModelID(modelID string) string {
	id := strings.ToLower(modelID)
	switch {
	case strings.Contains(id, "gpt") || strings.Contains(id, "openai") || strings.Contains(id, "dall") || strings.Contains(id, "whisper"):
		return "openai"
	case strings.Contains(id, "claude"):
		return "anthropic"
	case strings.Contains(id, "gemini") || strings.Contains(id, "palm"):
		return "google"
	case strings.Contains(id, "llama"):
		return "meta"
	case strings.Contains(id, "mistral") || strings.Contains(id, "mixtral") || strings.Contains(id, "codestral"):
		return "mistral"
	case strings.Contains(id, "qwen"):
		return "alibaba"
	case strings.Contains(id, "kimi"):
		return "moonshot"
	case strings.Contains(id, "deepseek"):
		return "deepseek"
	case strings.Contains(id, "groq"):
		return "groq"
	case strings.Contains(id, "command") || strings.Contains(id, "c4ai"):
		return "cohere"
	case strings.Contains(id, "grok"):
		return "xai"
	case strings.Contains(id, "azure"):
		return "azure"
	case strings.Contains(id, "bedrock"):
		return "aws"
	default:
		return "unknown"
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp int64  `json:"timestamp"`
}

// Health checks the health of the Bifrost gateway
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	url := fmt.Sprintf("%s/health", c.baseURL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// BillingClient provides billing integration with GAAS
type BillingClient struct {
	*Client
	billingService BillingService
}

// BillingService interface for token deduction
type BillingService interface {
	DeductTokens(ctx context.Context, userID string, tokens int, cost float64) error
}

// NewBillingClient creates a new client with billing integration
func NewBillingClient(cfg Config, billingService BillingService) *BillingClient {
	return &BillingClient{
		Client:         NewClient(cfg),
		billingService: billingService,
	}
}

// CreateChatCompletionWithBilling sends a request and deducts tokens from user's account
func (c *BillingClient) CreateChatCompletionWithBilling(ctx context.Context, userID string, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	// Add GAAS context for billing
	if req.GAASContext == nil {
		req.GAASContext = &GAASContext{}
	}
	req.GAASContext.UserID = userID

	// Call Bifrost
	resp, err := c.Client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, err
	}

	// Deduct tokens if billing service is configured
	if c.billingService != nil && resp.Usage.TotalTokens > 0 {
		// Calculate cost based on model pricing (simplified)
		cost := calculateCost(req.Model, resp.Usage)
		if err := c.billingService.DeductTokens(ctx, userID, resp.Usage.TotalTokens, cost); err != nil {
			// Log error but don't fail the request
			fmt.Printf("Failed to deduct tokens: %v\n", err)
		}
	}

	return resp, nil
}

// EmbeddingRequest represents a request to the embeddings API
type EmbeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
	User  string   `json:"user,omitempty"`
}

// EmbeddingData represents a single embedding in the response
type EmbeddingData struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

// EmbeddingResponse represents the response from the embeddings API
type EmbeddingResponse struct {
	Object string          `json:"object"`
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
	Usage  struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

// CreateEmbedding sends an embedding request to Bifrost
func (c *Client) CreateEmbedding(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	url := fmt.Sprintf("%s/v1/embeddings", c.baseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// calculateCost calculates the cost based on model pricing (simplified)
func calculateCost(model string, usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}) float64 {
	// Simplified pricing - in production, fetch from Bifrost config
	pricing := map[string]struct {
		Input  float64
		Output float64
	}{
		"gpt-4o":              {Input: 0.0025, Output: 0.01},
		"gpt-4o-mini":         {Input: 0.00015, Output: 0.0006},
		"claude-3-5-sonnet":   {Input: 0.003, Output: 0.015},
		"claude-3-haiku":      {Input: 0.00025, Output: 0.00125},
		"gemini-2.0-flash":    {Input: 0.0001, Output: 0.0004},
		"gemini-1.5-pro":      {Input: 0.00125, Output: 0.005},
	}

	p, ok := pricing[model]
	if !ok {
		p = pricing["gpt-4o-mini"] // Default pricing
	}

	inputCost := float64(usage.PromptTokens) * p.Input / 1000
	outputCost := float64(usage.CompletionTokens) * p.Output / 1000

	return inputCost + outputCost
}
