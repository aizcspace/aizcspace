// Package rag provides examples for using the RAG engine
package rag_test

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/rag"
)

// ExampleEngine demonstrates basic RAG engine usage
func ExampleEngine() {
	// Create configuration
	config := &rag.Config{
		EmbeddingModel:      "text-embedding-3-small",
		EmbeddingDimensions: 1536,
		ChunkSize:           1000,
		ChunkOverlap:        200,
		TopK:                10,
		SimilarityThreshold: 0.7,
		UseHybridSearch:     true,
		UseReranking:        true,
		DefaultModel:        "gpt-4",
		DefaultTemperature:  0.7,
		DefaultMaxTokens:    1000,
		EnableMetrics:       true,
		EnableCache:         true,
		// In production, provide actual implementations:
		// VectorStore:   actualVectorStore,
		// LLMProvider:   actualLLMProvider,
	}

	// Validate config
	if err := config.Validate(); err != nil {
		fmt.Println("Config validation error:", err)
		return
	}

	fmt.Println("RAG engine configuration created successfully")
	_ = context.Background()
}

// ExampleConfigLoader demonstrates configuration loading
func ExampleConfigLoader() {
	// Create loader
	loader := rag.NewConfigLoader()

	// Load from file (optional)
	// loader.LoadFromFile("rag-config.json")

	// Load from environment variables
	loader.LoadFromEnv()

	// Get configuration
	config := loader.GetConfig()

	// Validate
	if err := config.Validate(); err != nil {
		fmt.Println("Validation error:", err)
		return
	}

	fmt.Println("Configuration loaded and validated")
}

// ExampleMetrics demonstrates metrics collection
func ExampleMetrics() {
	metrics := rag.NewMetrics()

	// Record some values
	metrics.Record("query_duration", 150.0)
	metrics.Record("query_duration", 200.0)
	metrics.Record("query_duration", 180.0)

	// Get statistics
	avg := metrics.GetAverage("query_duration")
	p95 := metrics.GetPercentile("query_duration", 95)

	fmt.Printf("Average query duration: %.2fms\n", avg)
	fmt.Printf("P95 query duration: %.2fms\n", p95)
}
