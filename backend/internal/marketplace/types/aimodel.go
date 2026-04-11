// Package types provides marketplace type definitions for different resource types
package types

import (
	"encoding/json"
)

// AIModelType represents AI model types
type AIModelType string

const (
	// AIModelTypeLLM - Large Language Model
	AIModelTypeLLM AIModelType = "llm"
	// AIModelTypeEmbedding - Embedding Model
	AIModelTypeEmbedding AIModelType = "embedding"
	// AIModelTypeImage - Image Generation Model
	AIModelTypeImage AIModelType = "image"
	// AIModelTypeAudio - Audio Model
	AIModelTypeAudio AIModelType = "audio"
	// AIModelTypeVideo - Video Model
	AIModelTypeVideo AIModelType = "video"
	// AIModelTypeMultimodal - Multimodal Model
	AIModelTypeMultimodal AIModelType = "multimodal"
)

// AIModelProvider represents AI model providers
type AIModelProvider string

const (
	// AIModelProviderOpenAI
	AIModelProviderOpenAI AIModelProvider = "openai"
	// AIModelProviderAnthropic
	AIModelProviderAnthropic AIModelProvider = "anthropic"
	// AIModelProviderGoogle
	AIModelProviderGoogle AIModelProvider = "google"
	// AIModelProviderAzure
	AIModelProviderAzure AIModelProvider = "azure"
	// AIModelProviderAWS
	AIModelProviderAWS AIModelProvider = "aws"
	// AIModelProviderLocal
	AIModelProviderLocal AIModelProvider = "local"
	// AIModelProviderCustom
	AIModelProviderCustom AIModelProvider = "custom"
)

// AIModelMetadata represents AI model specific metadata
type AIModelMetadata struct {
	Provider      AIModelProvider        `json:"provider"`
	ModelID       string                 `json:"model_id"`
	ModelType     AIModelType            `json:"model_type"`
	ContextWindow int                    `json:"context_window"`
	MaxTokens     int                    `json:"max_tokens"`
	Capabilities  []string               `json:"capabilities"`
	Pricing       AIModelPricing         `json:"pricing"`
	Parameters    map[string]interface{} `json:"parameters"`
	Endpoints     AIModelEndpoints       `json:"endpoints"`
}

// AIModelPricing represents AI model pricing
type AIModelPricing struct {
	InputPricePerToken  float64 `json:"input_price_per_token"`
	OutputPricePerToken float64 `json:"output_price_per_token"`
	CachePricePerToken  float64 `json:"cache_price_per_token"`
}

// AIModelEndpoints represents AI model endpoints
type AIModelEndpoints struct {
	Chat        string `json:"chat,omitempty"`
	Completion  string `json:"completion,omitempty"`
	Embeddings  string `json:"embeddings,omitempty"`
	Images      string `json:"images,omitempty"`
	Audio       string `json:"audio,omitempty"`
}

// ToJSON converts AIModelMetadata to JSON
func (m *AIModelMetadata) ToJSON() json.RawMessage {
	data, _ := json.Marshal(m)
	return data
}

// AIModelMetadataFromJSON parses JSON to AIModelMetadata
func AIModelMetadataFromJSON(data json.RawMessage) (*AIModelMetadata, error) {
	var metadata AIModelMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}
