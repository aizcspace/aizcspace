package content

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// LiteLLMClient implements LLMClient using LiteLLM gateway
type LiteLLMClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// NewLiteLLMClient creates a new LiteLLM client for marketing content generation.
// It reads LITELLM_BASE_URL and LITELLM_API_KEY from environment variables,
// matching the configuration pattern used by the knowledge module.
func NewLiteLLMClient() *LiteLLMClient {
	baseURL := os.Getenv("LITELLM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://192.168.15.239:4000/v1"
	}
	apiKey := os.Getenv("LITELLM_API_KEY")
	if apiKey == "" {
		apiKey = "sk-49483041aAxa"
	}
	return &LiteLLMClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   "gpt-4o-mini",
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

// ChatCompletion calls the LiteLLM /chat/completions endpoint.
func (c *LiteLLMClient) ChatCompletion(ctx context.Context, messages []Message, model string) (*ChatResponse, error) {
	reqModel := model
	if reqModel == "" {
		reqModel = c.model
	}

	type liteLLMMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	type liteLLMRequest struct {
		Model    string           `json:"model"`
		Messages []liteLLMMessage `json:"messages"`
	}

	type liteLLMResponse struct {
		Choices []struct {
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
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}

	llmMessages := make([]liteLLMMessage, len(messages))
	for i, m := range messages {
		llmMessages[i] = liteLLMMessage{Role: m.Role, Content: m.Content}
	}

	reqBody := liteLLMRequest{
		Model:    reqModel,
		Messages: llmMessages,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal chat request: %w", err)
	}

	url := c.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chat http call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read chat response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("chat API returned status %d: %s", resp.StatusCode, string(body))
	}

	var chatResp liteLLMResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshal chat response: %w", err)
	}

	if chatResp.Error != nil {
		return nil, fmt.Errorf("chat API error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in chat response")
	}

	return &ChatResponse{
		Content: chatResp.Choices[0].Message.Content,
		Tokens:  chatResp.Usage.TotalTokens,
	}, nil
}
