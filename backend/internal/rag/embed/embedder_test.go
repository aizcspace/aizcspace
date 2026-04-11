package embed

import (
	"context"
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float64
	}{
		{
			name:     "identical vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{0, 1, 0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{-1, 0, 0},
			expected: -1.0,
		},
		{
			name:     "45 degree angle",
			a:        []float32{1, 0},
			b:        []float32{1, 1},
			expected: 0.7071, // approximately sqrt(2)/2
		},
		{
			name:     "different lengths",
			a:        []float32{1, 0, 0},
			b:        []float32{1, 0},
			expected: 0.0,
		},
		{
			name:     "zero vector",
			a:        []float32{0, 0, 0},
			b:        []float32{1, 0, 0},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineSimilarity(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestNormalizeVector(t *testing.T) {
	tests := []struct {
		name     string
		input    []float32
		expected float64 // expected norm after normalization
	}{
		{
			name:     "simple vector",
			input:    []float32{3, 4},
			expected: 1.0,
		},
		{
			name:     "unit vector",
			input:    []float32{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "zero vector",
			input:    []float32{0, 0, 0},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeVector(tt.input)

			// Calculate norm of result
			var norm float64
			for _, v := range result {
				norm += float64(v) * float64(v)
			}
			norm = math.Sqrt(norm)

			if math.Abs(norm-tt.expected) > 0.01 {
				t.Errorf("Expected norm %f, got %f", tt.expected, norm)
			}
		})
	}
}

func TestMemoryCache(t *testing.T) {
	cache := NewMemoryCache()
	ctx := context.Background()

	// Test Set and Get
	embedding := []float32{0.1, 0.2, 0.3, 0.4}
	text := "test text"

	cache.Set(ctx, text, embedding)

	// Retrieve from cache
	cached, ok := cache.Get(ctx, text)
	if !ok {
		t.Error("Expected to find cached embedding")
	}

	if len(cached) != len(embedding) {
		t.Errorf("Expected %d dimensions, got %d", len(embedding), len(cached))
	}

	for i := range embedding {
		if cached[i] != embedding[i] {
			t.Errorf("Mismatch at index %d: expected %f, got %f", i, embedding[i], cached[i])
		}
	}

	// Test cache isolation (modifying returned slice shouldn't affect cache)
	cached[0] = 999.0
	cached2, _ := cache.Get(ctx, text)
	if cached2[0] == 999.0 {
		t.Error("Cache value was modified - cache is not properly isolated")
	}

	// Test non-existent key
	_, ok = cache.Get(ctx, "non-existent")
	if ok {
		t.Error("Expected not to find non-existent key")
	}
}

func TestMemoryCache_Concurrent(t *testing.T) {
	cache := NewMemoryCache()
	ctx := context.Background()

	// Concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			embedding := []float32{float32(idx), float32(idx + 1), float32(idx + 2)}
			cache.Set(ctx, string(rune('a'+idx)), embedding)
			done <- true
		}(i)
	}

	// Wait for all writes
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all values are present
	for i := 0; i < 10; i++ {
		key := string(rune('a' + i))
		embedding, ok := cache.Get(ctx, key)
		if !ok {
			t.Errorf("Expected to find key %s", key)
			continue
		}
		if len(embedding) != 3 {
			t.Errorf("Expected 3 dimensions for key %s, got %d", key, len(embedding))
		}
	}
}

func TestNewOpenAIEmbedder(t *testing.T) {
	config := OpenAIEmbedderConfig{
		APIKey:     "test-key",
		Model:      "text-embedding-3-small",
		Dimensions: 1536,
	}

	embedder := NewOpenAIEmbedder(config)

	if embedder.apiKey != "test-key" {
		t.Error("API key not set correctly")
	}

	if embedder.Model() != "text-embedding-3-small" {
		t.Errorf("Expected model 'text-embedding-3-small', got '%s'", embedder.Model())
	}

	if embedder.Dimensions() != 1536 {
		t.Errorf("Expected 1536 dimensions, got %d", embedder.Dimensions())
	}
}

func TestNewOpenAIEmbedder_Defaults(t *testing.T) {
	config := OpenAIEmbedderConfig{
		APIKey: "test-key",
	}

	embedder := NewOpenAIEmbedder(config)

	if embedder.baseURL != "https://api.openai.com/v1" {
		t.Errorf("Expected default base URL, got '%s'", embedder.baseURL)
	}

	if embedder.Model() != "text-embedding-3-small" {
		t.Errorf("Expected default model, got '%s'", embedder.Model())
	}

	if embedder.Dimensions() != 1536 {
		t.Errorf("Expected default dimensions, got %d", embedder.Dimensions())
	}
}

func TestEmbeddingService_WithCache(t *testing.T) {
	// Create a mock provider
	provider := NewOpenAIEmbedder(OpenAIEmbedderConfig{APIKey: "test-key", Model: "text-embedding-3-small"})
	cache := NewMemoryCache()
	service := NewEmbeddingService(provider, cache)

	if service.Dimensions() != provider.Dimensions() {
		t.Error("Dimensions mismatch")
	}

	if service.Model() != provider.Model() {
		t.Error("Model mismatch")
	}
}

func TestEmbeddingService_WithoutCache(t *testing.T) {
	provider := NewOpenAIEmbedder(OpenAIEmbedderConfig{APIKey: "test-key", Model: "text-embedding-3-small"})
	service := NewEmbeddingService(provider, nil)

	if service.cache != nil {
		t.Error("Expected nil cache")
	}
}
