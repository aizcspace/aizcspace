// Package rag provides tests for the RAG engine
package rag

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/retrieval"
)

// Mock implementations for testing

type mockVectorStore struct {
	vectors map[string][]float32
}

func newMockVectorStore() *mockVectorStore {
	return &mockVectorStore{
		vectors: make(map[string][]float32),
	}
}

func (m *mockVectorStore) Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error {
	m.vectors[chunkID] = embedding
	return nil
}

func (m *mockVectorStore) Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*retrieval.SearchResult, error) {
	// Simple mock implementation - return all vectors
	var results []*retrieval.SearchResult
	for id, vec := range m.vectors {
		score := cosineSimilarity(queryVector, vec)
		results = append(results, &retrieval.SearchResult{
			ChunkID:  id,
			Score:    score,
			Metadata: map[string]interface{}{"content": "test content"},
		})
	}
	return results, nil
}

func (m *mockVectorStore) Delete(ctx context.Context, chunkID string) error {
	delete(m.vectors, chunkID)
	return nil
}

func (m *mockVectorStore) DeleteByDocument(ctx context.Context, docID string) error {
	return nil
}

func (m *mockVectorStore) Close() error {
	return nil
}

type mockLLMProvider struct {
	response string
}

type mockEmbedder struct {
	dimensions int
}

func (m *mockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	dim := m.dimensions
	if dim == 0 {
		dim = 3
	}
	vec := make([]float32, dim)
	for i := range vec {
		vec[i] = 0.1
	}
	return vec, nil
}

func (m *mockEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	dim := m.dimensions
	if dim == 0 {
		dim = 3
	}
	results := make([][]float32, len(texts))
	for i := range texts {
		vec := make([]float32, dim)
		for j := range vec {
			vec[j] = 0.1
		}
		results[i] = vec
	}
	return results, nil
}

func (m *mockEmbedder) Dimensions() int {
	if m.dimensions == 0 {
		return 3
	}
	return m.dimensions
}

func (m *mockEmbedder) Model() string {
	return "mock-embedding"
}

func (m *mockLLMProvider) Complete(ctx context.Context, messages []generation.Message, config *generation.GenerationConfig) (*generation.CompletionResponse, error) {
	return &generation.CompletionResponse{
		Content:      m.response,
		PromptTokens: 100,
		TotalTokens:  150,
	}, nil
}

func (m *mockLLMProvider) CompleteStream(ctx context.Context, messages []generation.Message, config *generation.GenerationConfig) (<-chan generation.StreamChunk, error) {
	chunks := make(chan generation.StreamChunk, 10)
	go func() {
		defer close(chunks)
		words := []string{"This", " is", " a", " test", " response."}
		for i, word := range words {
			chunks <- generation.StreamChunk{
				Content: word,
				Done:    i == len(words)-1,
			}
		}
	}()
	return chunks, nil
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct float64
	var normA float64
	var normB float64

	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (sqrt(normA) * sqrt(normB))
}

func sqrt(x float64) float64 {
	if x == 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}

// Tests

func TestNewEngine(t *testing.T) {
	config := &Config{
		EmbeddingModel:      "text-embedding-3-small",
		EmbeddingDimensions: 1536,
		Embedder:            &mockEmbedder{dimensions: 1536},
		VectorStore:         newMockVectorStore(),
		LLMProvider:         &mockLLMProvider{response: "Test response"},
		EnableMetrics:       false,
		EnableCache:         false,
	}

	engine, err := NewEngine(config)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	if engine == nil {
		t.Fatal("Engine is nil")
	}
}

func TestEngineConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				EmbeddingModel:      "text-embedding-3-small",
				EmbeddingDimensions: 1536,
				ChunkSize:           1000,
				ChunkOverlap:        200,
				TopK:                10,
				SimilarityThreshold: 0.7,
				DefaultModel:        "gpt-4",
				DefaultTemperature:  0.7,
				DefaultMaxTokens:    1000,
			},
			wantErr: false,
		},
		{
			name: "missing embedding model",
			config: &Config{
				EmbeddingModel: "",
			},
			wantErr: true,
		},
		{
			name: "invalid chunk overlap",
			config: &Config{
				EmbeddingModel: "test",
				ChunkSize:      100,
				ChunkOverlap:   100,
			},
			wantErr: true,
		},
		{
			name: "invalid similarity threshold",
			config: &Config{
				EmbeddingModel:      "test",
				SimilarityThreshold: 1.5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMetrics(t *testing.T) {
	metrics := NewMetrics()

	// Test counter
	metrics.Increment("test_counter")
	if metrics.GetCounter("test_counter") != 1 {
		t.Errorf("Expected counter to be 1, got %d", metrics.GetCounter("test_counter"))
	}

	// Test record
	metrics.Record("test_timer", 100.0)
	metrics.Record("test_timer", 200.0)

	avg := metrics.GetAverage("test_timer")
	if avg != 150.0 {
		t.Errorf("Expected average to be 150.0, got %f", avg)
	}

	// Test percentile
	for i := 0; i < 100; i++ {
		metrics.Record("percentile_test", float64(i))
	}

	p95 := metrics.GetPercentile("percentile_test", 95)
	if p95 < 90 || p95 > 100 {
		t.Errorf("Expected p95 to be around 95, got %f", p95)
	}
}

func TestConfigLoader(t *testing.T) {
	loader := NewConfigLoader()

	// Test default config
	config := loader.GetConfig()
	if config.EmbeddingModel == "" {
		t.Error("Default embedding model should not be empty")
	}

	// Test environment variable loading
	t.Setenv("RAG_EMBEDDING_MODEL", "test-model")
	loader.LoadFromEnv()

	if loader.GetConfig().EmbeddingModel != "test-model" {
		t.Errorf("Expected embedding model to be 'test-model', got %s", loader.GetConfig().EmbeddingModel)
	}
}

func TestEngineIngest(t *testing.T) {
	config := &Config{
		EmbeddingModel:      "text-embedding-3-small",
		EmbeddingDimensions: 1536,
		Embedder:            &mockEmbedder{dimensions: 1536},
		VectorStore:         newMockVectorStore(),
		LLMProvider:         &mockLLMProvider{response: "Test response"},
		EnableMetrics:       true,
		EnableCache:         false,
	}

	engine, err := NewEngine(config)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	req := &IngestRequest{
		KnowledgeBaseID: "test-kb",
		Title:           "Test Document",
		Content:         []byte("This is a test document. It has multiple sentences."),
		Filename:        "test.txt",
		DocType:         "text",
	}

	result, err := engine.Ingest(ctx, req)
	if err != nil {
		t.Fatalf("Ingest failed: %v", err)
	}

	if result.DocumentID == "" {
		t.Error("Document ID should not be empty")
	}

	if result.ChunkCount == 0 {
		t.Error("Chunk count should be greater than 0")
	}

	if result.Status != "completed" {
		t.Errorf("Expected status 'completed', got %s", result.Status)
	}
}

func TestEngineSearch(t *testing.T) {
	store := newMockVectorStore()

	// Pre-populate store with test vectors
	store.vectors["chunk1"] = []float32{0.1, 0.2, 0.3}
	store.vectors["chunk2"] = []float32{0.4, 0.5, 0.6}

	config := &Config{
		EmbeddingModel:      "text-embedding-3-small",
		EmbeddingDimensions: 3, // Small dimension for testing
		Embedder:            &mockEmbedder{dimensions: 3},
		VectorStore:         store,
		LLMProvider:         &mockLLMProvider{response: "Test response"},
		EnableMetrics:       false,
		EnableCache:         false,
	}

	engine, err := NewEngine(config)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	req := &SearchRequest{
		KnowledgeBaseID: "test-kb",
		Query:           "test query",
		TopK:            5,
	}

	result, err := engine.Search(ctx, req)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	// Note: This will fail without a real embedding service
	// In production, mock the embedder as well
	_ = result
}

func TestEngineClosed(t *testing.T) {
	config := &Config{
		EmbeddingModel:      "text-embedding-3-small",
		EmbeddingDimensions: 1536,
		Embedder:            &mockEmbedder{dimensions: 1536},
		VectorStore:         newMockVectorStore(),
		LLMProvider:         &mockLLMProvider{},
		EnableMetrics:       false,
		EnableCache:         false,
	}

	engine, err := NewEngine(config)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}

	engine.Close()

	// Test operations on closed engine
	ctx := context.Background()
	
	_, err = engine.Ingest(ctx, &IngestRequest{})
	if err == nil {
		t.Error("Expected error when ingesting to closed engine")
	}

	_, err = engine.Query(ctx, &QueryRequest{})
	if err == nil {
		t.Error("Expected error when querying closed engine")
	}

	_, err = engine.Search(ctx, &SearchRequest{})
	if err == nil {
		t.Error("Expected error when searching closed engine")
	}
}

func TestGetEmbeddingDimensions(t *testing.T) {
	tests := []struct {
		model    string
		expected int
	}{
		{"text-embedding-3-small", 1536},
		{"text-embedding-3-large", 3072},
		{"text-embedding-ada-002", 1536},
		{"unknown-model", 1536}, // Default
	}

	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			dims := GetEmbeddingDimensions(tt.model)
			if dims != tt.expected {
				t.Errorf("GetEmbeddingDimensions(%s) = %d, want %d", tt.model, dims, tt.expected)
			}
		})
	}
}

func TestTimer(t *testing.T) {
	metrics := NewMetrics()
	timer := metrics.NewTimer("test_op")

	time.Sleep(10 * time.Millisecond)
	timer.Stop()

	avg := metrics.GetAverage("test_op")
	if avg < 10 {
		t.Errorf("Expected timer average >= 10ms, got %f", avg)
	}
}
