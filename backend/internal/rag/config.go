// Package rag provides configuration management for the RAG engine
package rag

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// ConfigLoader loads RAG configuration from various sources
type ConfigLoader struct {
	config *Config
}

// NewConfigLoader creates a new configuration loader
func NewConfigLoader() *ConfigLoader {
	return &ConfigLoader{
		config: DefaultConfig(),
	}
}

// LoadFromFile loads configuration from a JSON file
func (cl *ConfigLoader) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var fileConfig Config
	if err := json.Unmarshal(data, &fileConfig); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Merge with defaults
	cl.mergeConfig(&fileConfig)
	return nil
}

// LoadFromEnv loads configuration from environment variables
func (cl *ConfigLoader) LoadFromEnv() {
	if v := os.Getenv("RAG_EMBEDDING_MODEL"); v != "" {
		cl.config.EmbeddingModel = v
	}
	if v := os.Getenv("RAG_EMBEDDING_DIMENSIONS"); v != "" {
		if d, err := strconv.Atoi(v); err == nil {
			cl.config.EmbeddingDimensions = d
		}
	}
	if v := os.Getenv("RAG_CHUNK_SIZE"); v != "" {
		if s, err := strconv.Atoi(v); err == nil {
			cl.config.ChunkSize = s
		}
	}
	if v := os.Getenv("RAG_CHUNK_OVERLAP"); v != "" {
		if o, err := strconv.Atoi(v); err == nil {
			cl.config.ChunkOverlap = o
		}
	}
	if v := os.Getenv("RAG_TOP_K"); v != "" {
		if k, err := strconv.Atoi(v); err == nil {
			cl.config.TopK = k
		}
	}
	if v := os.Getenv("RAG_SIMILARITY_THRESHOLD"); v != "" {
		if t, err := strconv.ParseFloat(v, 64); err == nil {
			cl.config.SimilarityThreshold = t
		}
	}
	if v := os.Getenv("RAG_USE_HYBRID_SEARCH"); v != "" {
		cl.config.UseHybridSearch = v == "true" || v == "1"
	}
	if v := os.Getenv("RAG_USE_RERANKING"); v != "" {
		cl.config.UseReranking = v == "true" || v == "1"
	}
	if v := os.Getenv("RAG_DEFAULT_MODEL"); v != "" {
		cl.config.DefaultModel = v
	}
	if v := os.Getenv("RAG_DEFAULT_TEMPERATURE"); v != "" {
		if t, err := strconv.ParseFloat(v, 64); err == nil {
			cl.config.DefaultTemperature = t
		}
	}
	if v := os.Getenv("RAG_DEFAULT_MAX_TOKENS"); v != "" {
		if m, err := strconv.Atoi(v); err == nil {
			cl.config.DefaultMaxTokens = m
		}
	}
	if v := os.Getenv("RAG_ENABLE_METRICS"); v != "" {
		cl.config.EnableMetrics = v == "true" || v == "1"
	}
	if v := os.Getenv("RAG_ENABLE_CACHE"); v != "" {
		cl.config.EnableCache = v == "true" || v == "1"
	}
}

// GetConfig returns the loaded configuration
func (cl *ConfigLoader) GetConfig() *Config {
	return cl.config
}

// mergeConfig merges file config with defaults
func (cl *ConfigLoader) mergeConfig(fileConfig *Config) {
	if fileConfig.EmbeddingModel != "" {
		cl.config.EmbeddingModel = fileConfig.EmbeddingModel
	}
	if fileConfig.EmbeddingDimensions != 0 {
		cl.config.EmbeddingDimensions = fileConfig.EmbeddingDimensions
	}
	if fileConfig.EmbeddingBatchSize != 0 {
		cl.config.EmbeddingBatchSize = fileConfig.EmbeddingBatchSize
	}
	if fileConfig.ChunkSize != 0 {
		cl.config.ChunkSize = fileConfig.ChunkSize
	}
	if fileConfig.ChunkOverlap != 0 {
		cl.config.ChunkOverlap = fileConfig.ChunkOverlap
	}
	if fileConfig.TopK != 0 {
		cl.config.TopK = fileConfig.TopK
	}
	if fileConfig.SimilarityThreshold != 0 {
		cl.config.SimilarityThreshold = fileConfig.SimilarityThreshold
	}
	if fileConfig.RerankTopK != 0 {
		cl.config.RerankTopK = fileConfig.RerankTopK
	}
	if fileConfig.DefaultModel != "" {
		cl.config.DefaultModel = fileConfig.DefaultModel
	}
	if fileConfig.DefaultTemperature != 0 {
		cl.config.DefaultTemperature = fileConfig.DefaultTemperature
	}
	if fileConfig.DefaultMaxTokens != 0 {
		cl.config.DefaultMaxTokens = fileConfig.DefaultMaxTokens
	}
	if fileConfig.MaxContextLength != 0 {
		cl.config.MaxContextLength = fileConfig.MaxContextLength
	}
}

// SaveToFile saves configuration to a JSON file
func (cl *ConfigLoader) SaveToFile(path string) error {
	data, err := json.MarshalIndent(cl.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.EmbeddingModel == "" {
		return fmt.Errorf("embedding model is required")
	}
	if c.EmbeddingDimensions <= 0 {
		return fmt.Errorf("embedding dimensions must be positive")
	}
	if c.ChunkSize <= 0 {
		return fmt.Errorf("chunk size must be positive")
	}
	if c.ChunkOverlap < 0 {
		return fmt.Errorf("chunk overlap must be non-negative")
	}
	if c.ChunkOverlap >= c.ChunkSize {
		return fmt.Errorf("chunk overlap must be less than chunk size")
	}
	if c.TopK <= 0 {
		return fmt.Errorf("top_k must be positive")
	}
	if c.SimilarityThreshold < 0 || c.SimilarityThreshold > 1 {
		return fmt.Errorf("similarity threshold must be between 0 and 1")
	}
	if c.DefaultModel == "" {
		return fmt.Errorf("default model is required")
	}
	if c.DefaultTemperature < 0 || c.DefaultTemperature > 2 {
		return fmt.Errorf("temperature must be between 0 and 2")
	}
	if c.DefaultMaxTokens <= 0 {
		return fmt.Errorf("max_tokens must be positive")
	}
	return nil
}

// EmbeddingModelInfo contains information about embedding models
var EmbeddingModelInfo = map[string]struct {
	Dimensions  int
	MaxTokens   int
	Description string
}{
	"text-embedding-3-small": {
		Dimensions:  1536,
		MaxTokens:   8191,
		Description: "OpenAI text-embedding-3-small",
	},
	"text-embedding-3-large": {
		Dimensions:  3072,
		MaxTokens:   8191,
		Description: "OpenAI text-embedding-3-large",
	},
	"text-embedding-ada-002": {
		Dimensions:  1536,
		MaxTokens:   8191,
		Description: "OpenAI text-embedding-ada-002 (legacy)",
	},
}

// GetEmbeddingDimensions returns the dimensions for an embedding model
func GetEmbeddingDimensions(model string) int {
	if info, ok := EmbeddingModelInfo[model]; ok {
		return info.Dimensions
	}
	return 1536 // Default
}
