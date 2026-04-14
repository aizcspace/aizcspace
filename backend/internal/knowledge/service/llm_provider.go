package service

import (
	"context"
	"fmt"
	"os"

	"gaas-platform/backend/internal/gateway/bifrost"
)

// LLMProvider defines the interface for LLM providers used in RAG
type LLMProvider interface {
	Complete(ctx context.Context, messages []LLMMessage, config *LLMConfig) (*LLMCompletionResponse, error)
}

// LLMMessage represents a message in the chat completion request
type LLMMessage struct {
	Role    string
	Content string
}

// LLMConfig contains generation parameters
type LLMConfig struct {
	Model        string
	Temperature  float64
	MaxTokens    int
	TopP         float64
	SystemPrompt string
}

// LLMCompletionResponse represents a completion response
type LLMCompletionResponse struct {
	Content          string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// BifrostLLMProvider implements LLMProvider using Bifrost AI Gateway
type BifrostLLMProvider struct {
	client *bifrost.Client
	model  string
}

// NewBifrostLLMProvider creates a new Bifrost-based LLM provider
func NewBifrostLLMProvider() *BifrostLLMProvider {
	baseURL := os.Getenv("BIFROST_URL")
	if baseURL == "" {
		baseURL = "http://localhost:7080"
	}
	apiKey := os.Getenv("BIFROST_API_KEY")

	model := os.Getenv("RAG_DEFAULT_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	return &BifrostLLMProvider{
		client: bifrost.NewClient(bifrost.Config{
			BaseURL: baseURL,
			APIKey:  apiKey,
		}),
		model: model,
	}
}

// NewBifrostLLMProviderWithClient creates a provider with an existing Bifrost client
func NewBifrostLLMProviderWithClient(client *bifrost.Client, model string) *BifrostLLMProvider {
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &BifrostLLMProvider{
		client: client,
		model:  model,
	}
}

// Complete sends a chat completion request to Bifrost
func (p *BifrostLLMProvider) Complete(ctx context.Context, messages []LLMMessage, config *LLMConfig) (*LLMCompletionResponse, error) {
	if config == nil {
		config = &LLMConfig{
			Model:       p.model,
			Temperature: 0.7,
			MaxTokens:   1000,
			TopP:        1.0,
		}
	}
	if config.Model == "" {
		config.Model = p.model
	}

	bifrostMessages := make([]bifrost.ChatMessage, len(messages))
	for i, m := range messages {
		bifrostMessages[i] = bifrost.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	req := &bifrost.ChatCompletionRequest{
		Model:       config.Model,
		Messages:    bifrostMessages,
		Temperature: config.Temperature,
		MaxTokens:   config.MaxTokens,
		TopP:        config.TopP,
	}

	resp, err := p.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("llm completion failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("llm returned no choices")
	}

	return &LLMCompletionResponse{
		Content:          resp.Choices[0].Message.Content,
		PromptTokens:     resp.Usage.PromptTokens,
		CompletionTokens: resp.Usage.CompletionTokens,
		TotalTokens:      resp.Usage.TotalTokens,
	}, nil
}

// SimpleLLMProvider provides a fallback LLM provider that echoes context
// Useful for development and testing when Bifrost is unavailable
type SimpleLLMProvider struct{}

// NewSimpleLLMProvider creates a simple fallback LLM provider
func NewSimpleLLMProvider() *SimpleLLMProvider {
	return &SimpleLLMProvider{}
}

// Complete returns a simple fallback response
func (p *SimpleLLMProvider) Complete(ctx context.Context, messages []LLMMessage, config *LLMConfig) (*LLMCompletionResponse, error) {
	var content string
	for _, m := range messages {
		if m.Role == "user" {
			content = fmt.Sprintf("Based on the retrieved information, here is the answer to your question:\n\n%s", m.Content)
			break
		}
	}
	if content == "" {
		content = "Based on the retrieved information, I can provide the following answer."
	}

	promptLen := 0
	for _, m := range messages {
		promptLen += len(m.Content)
	}

	return &LLMCompletionResponse{
		Content:          content,
		PromptTokens:     promptLen / 4,
		CompletionTokens: len(content) / 4,
		TotalTokens:      (promptLen + len(content)) / 4,
	}, nil
}

// Ensure interfaces are implemented
var _ LLMProvider = (*BifrostLLMProvider)(nil)
var _ LLMProvider = (*SimpleLLMProvider)(nil)
