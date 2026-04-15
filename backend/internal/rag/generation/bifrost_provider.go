package generation

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/gateway/bifrost"
)

// BifrostLLMProvider implements LLMProvider using Bifrost AI Gateway
type BifrostLLMProvider struct {
	client *bifrost.Client
	model  string
}

// NewBifrostLLMProvider creates a new Bifrost-based LLM provider
func NewBifrostLLMProvider(client *bifrost.Client, model string) *BifrostLLMProvider {
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &BifrostLLMProvider{
		client: client,
		model:  model,
	}
}

// Complete generates a chat completion via Bifrost
func (p *BifrostLLMProvider) Complete(ctx context.Context, messages []Message, config *GenerationConfig) (*CompletionResponse, error) {
	if config == nil {
		config = DefaultGenerationConfig()
	}

	bfMessages := make([]bifrost.ChatMessage, len(messages))
	for i, m := range messages {
		bfMessages[i] = bifrost.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	req := &bifrost.ChatCompletionRequest{
		Model:       p.resolveModel(config),
		Messages:    bfMessages,
		MaxTokens:   config.MaxTokens,
		Temperature: config.Temperature,
		TopP:        config.TopP,
		Stream:      false,
	}

	resp, err := p.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("bifrost completion failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no completion choices returned")
	}

	return &CompletionResponse{
		Content:          resp.Choices[0].Message.Content,
		PromptTokens:     resp.Usage.PromptTokens,
		CompletionTokens: resp.Usage.CompletionTokens,
		TotalTokens:      resp.Usage.TotalTokens,
	}, nil
}

// CompleteStream generates a streaming chat completion via Bifrost
func (p *BifrostLLMProvider) CompleteStream(ctx context.Context, messages []Message, config *GenerationConfig) (<-chan StreamChunk, error) {
	if config == nil {
		config = DefaultGenerationConfig()
	}

	bfMessages := make([]bifrost.ChatMessage, len(messages))
	for i, m := range messages {
		bfMessages[i] = bifrost.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	req := &bifrost.ChatCompletionRequest{
		Model:       p.resolveModel(config),
		Messages:    bfMessages,
		MaxTokens:   config.MaxTokens,
		Temperature: config.Temperature,
		TopP:        config.TopP,
		Stream:      true,
	}

	// Bifrost client doesn't expose native streaming yet; emulate it
	resp, err := p.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, err
	}

	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}

	chunks := make(chan StreamChunk, 10)
	go func() {
		defer close(chunks)
		words := splitIntoWords(content)
		for i, word := range words {
			delimiter := ""
			if i < len(words)-1 {
				delimiter = " "
			}
			chunks <- StreamChunk{Content: word + delimiter, Done: false}
		}
		chunks <- StreamChunk{Done: true}
	}()

	return chunks, nil
}

func (p *BifrostLLMProvider) resolveModel(config *GenerationConfig) string {
	if config.Model != "" {
		return config.Model
	}
	return p.model
}

func splitIntoWords(s string) []string {
	var words []string
	var current string
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' {
			if current != "" {
				words = append(words, current)
				current = ""
			}
			if r == '\n' {
				words = append(words, "\n")
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}
