package vector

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

// EmbedderConfig holds embedder configuration
type EmbedderConfig struct {
	Model     string // "bge-m3" or other LiteLLM embedding models
	APIKey    string
	BaseURL   string
	Dimension int
}

// Embedder generates embeddings using LiteLLM BGE-M3
type Embedder struct {
	config   *EmbedderConfig
	protocol *LiteLLMProtocol
}

// LiteLLMProtocol defines interface for LiteLLM calls
type LiteLLMProtocol struct {
	apiKey   string
	baseURL  string
	model    string
	endpoint string
}

// NewEmbedder creates a new embedder using LiteLLM
func NewEmbedder(ctx context.Context, cfg *EmbedderConfig) (*Embedder, error) {
	// LiteLLM embedding endpoint
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.litellm.ai"
	}

	return &Embedder{
		config: cfg,
		protocol: &LiteLLMProtocol{
			apiKey:   cfg.APIKey,
			baseURL:  baseURL,
			model:    cfg.Model,
			endpoint: "/embedding",
		},
	}, nil
}

// EmbedQuery embeds a user query string
func (e *Embedder) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
	return e.embed(ctx, query)
}

// EmbedProduct embeds a product
func (e *Embedder) EmbedProduct(ctx context.Context, p *Product) ([]float32, error) {
	text := e.buildProductText(p)
	return e.embed(ctx, text)
}

// buildProductText builds text representation of a product
func (e *Embedder) buildProductText(p *Product) string {
	var parts []string
	parts = append(parts, p.Name)
	parts = append(parts, p.Description)
	if p.CategoryL1 != "" {
		parts = append(parts, p.CategoryL1)
	}
	if p.CategoryL2 != "" {
		parts = append(parts, p.CategoryL2)
	}
	if p.Brand != "" {
		parts = append(parts, p.Brand)
	}
	if len(p.Tags) > 0 {
		parts = append(parts, strings.Join(p.Tags, " "))
	}
	return strings.Join(parts, " ")
}

// embed calls LiteLLM embedding API
func (e *Embedder) embed(ctx context.Context, text string) ([]float32, error) {
	// LiteLLM embedding request format
	reqBody := map[string]interface{}{
		"model": e.config.Model,
		"input": text,
	}

	// Use generic HTTP call through LiteLLM
	// In production, use proper HTTP client
	resp, err := callLiteLLM(ctx, e.protocol, reqBody)
	if err != nil {
		return nil, fmt.Errorf("litellm call: %w", err)
	}

	// Parse LiteLLM response
	// Response format: {"object":"list","data":[{"embedding":[...]}],"model":"bge-m3"}
	data, ok := resp["data"].([]interface{})
	if !ok || len(data) == 0 {
		return nil, fmt.Errorf("invalid response format")
	}

	embeddingData, ok := data[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid embedding data")
	}

	embedding, ok := embeddingData["embedding"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid embedding format")
	}

	result := make([]float32, len(embedding))
	for i, v := range embedding {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("invalid embedding value at %d", i)
		}
		result[i] = float32(f)
	}

	return result, nil
}

// callLiteLLM makes HTTP call to LiteLLM API
func callLiteLLM(ctx context.Context, p *LiteLLMProtocol, reqBody map[string]interface{}) (map[string]interface{}, error) {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := p.baseURL + p.endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http do: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return result, nil
}
