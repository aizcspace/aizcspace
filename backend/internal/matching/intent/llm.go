package intent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// LLMClient defines the interface for LLM calls
type LLMClient interface {
	ChatCompletion(ctx context.Context, prompt string) (string, error)
}

// LiteLLMClient implements LLMClient using LiteLLM
type LiteLLMClient struct {
	apiKey  string
	baseURL string
	model   string
}

// NewLiteLLMClient creates a new LiteLLM client
func NewLiteLLMClient(apiKey, baseURL string) *LiteLLMClient {
	if baseURL == "" {
		baseURL = "https://api.litellm.ai"
	}
	return &LiteLLMClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   "gpt-4o-mini", // Default model
	}
}

// ChatCompletion calls LiteLLM chat completion
func (c *LiteLLMClient) ChatCompletion(ctx context.Context, prompt string) (string, error) {
	// Construct LiteLLM request
	reqBody := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	// Build URL - LiteLLM uses /chat/completions endpoint
	url := fmt.Sprintf("%s/chat/completions", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("http call: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	// Extract content from response
	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	choice, ok := choices[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid choice format")
	}

	message, ok := choice["message"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("no message in choice")
	}

	content, ok := message["content"].(string)
	if !ok {
		return "", fmt.Errorf("no content in message")
	}

	return content, nil
}
