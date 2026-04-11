package retrieval

import (
	"context"
	"math"
	"testing"

	"gaas-platform/backend/internal/rag/types"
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
			expected: 0.7071,
		},
		{
			name:     "different lengths",
			a:        []float32{1, 0, 0},
			b:        []float32{1, 0},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cosineSimilarity(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestInMemoryVectorStore_StoreAndSearch(t *testing.T) {
	store := NewInMemoryVectorStore()
	ctx := context.Background()

	// Store some vectors
	vectors := []struct {
		id     string
		vector []float32
		meta   map[string]interface{}
	}{
		{"chunk1", []float32{1, 0, 0}, map[string]interface{}{"content": "test1"}},
		{"chunk2", []float32{0, 1, 0}, map[string]interface{}{"content": "test2"}},
		{"chunk3", []float32{0, 0, 1}, map[string]interface{}{"content": "test3"}},
	}

	for _, v := range vectors {
		err := store.Store(ctx, v.id, v.vector, v.meta)
		if err != nil {
			t.Fatalf("Failed to store vector: %v", err)
		}
	}

	// Search with query vector close to chunk1
	query := []float32{0.9, 0.1, 0}
	results, err := store.Search(ctx, query, 2, nil)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// First result should be chunk1
	if len(results) > 0 && results[0].ChunkID != "chunk1" {
		t.Errorf("Expected chunk1 as top result, got %s", results[0].ChunkID)
	}
}

func TestInMemoryVectorStore_SearchWithFilters(t *testing.T) {
	store := NewInMemoryVectorStore()
	ctx := context.Background()

	// Store vectors with different metadata
	store.Store(ctx, "chunk1", []float32{1, 0, 0}, map[string]interface{}{"type": "A", "content": "test1"})
	store.Store(ctx, "chunk2", []float32{0.9, 0.1, 0}, map[string]interface{}{"type": "B", "content": "test2"})
	store.Store(ctx, "chunk3", []float32{0.8, 0.2, 0}, map[string]interface{}{"type": "A", "content": "test3"})

	// Search with filter
	query := []float32{1, 0, 0}
	filters := map[string]interface{}{"type": "A"}

	results, err := store.Search(ctx, query, 10, filters)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	// Should only return chunks with type "A"
	for _, r := range results {
		if r.Metadata["type"] != "A" {
			t.Errorf("Expected type A, got %v", r.Metadata["type"])
		}
	}
}

func TestInMemoryVectorStore_Delete(t *testing.T) {
	store := NewInMemoryVectorStore()
	ctx := context.Background()

	// Store and delete
	store.Store(ctx, "chunk1", []float32{1, 0, 0}, nil)
	err := store.Delete(ctx, "chunk1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Search should return no results
	results, _ := store.Search(ctx, []float32{1, 0, 0}, 10, nil)
	for _, r := range results {
		if r.ChunkID == "chunk1" {
			t.Error("Deleted chunk should not appear in search results")
		}
	}
}

func TestInMemoryVectorStore_DeleteByDocument(t *testing.T) {
	store := NewInMemoryVectorStore()
	ctx := context.Background()

	// Store chunks from different documents
	store.Store(ctx, "chunk1", []float32{1, 0, 0}, map[string]interface{}{"document_id": "doc1"})
	store.Store(ctx, "chunk2", []float32{0, 1, 0}, map[string]interface{}{"document_id": "doc1"})
	store.Store(ctx, "chunk3", []float32{0, 0, 1}, map[string]interface{}{"document_id": "doc2"})

	// Delete all chunks from doc1
	err := store.DeleteByDocument(ctx, "doc1")
	if err != nil {
		t.Fatalf("DeleteByDocument failed: %v", err)
	}

	// Search should only return chunk3
	results, _ := store.Search(ctx, []float32{1, 1, 1}, 10, nil)
	if len(results) != 1 || results[0].ChunkID != "chunk3" {
		t.Errorf("Expected only chunk3, got %v", results)
	}
}

func TestRetrievalService_Search(t *testing.T) {
	store := NewInMemoryVectorStore()
	service := NewRetrievalService(store)
	ctx := context.Background()

	// Store test data
	store.Store(ctx, "chunk1", []float32{1, 0, 0}, map[string]interface{}{"content": "test content 1"})
	store.Store(ctx, "chunk2", []float32{0, 1, 0}, map[string]interface{}{"content": "test content 2"})

	// Search
	results, err := service.Search(ctx, []float32{1, 0, 0}, 1, nil)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if len(results) > 0 && results[0].ChunkID != "chunk1" {
		t.Errorf("Expected chunk1, got %s", results[0].ChunkID)
	}
}

func TestRetrievalService_StoreChunk(t *testing.T) {
	store := NewInMemoryVectorStore()
	service := NewRetrievalService(store)
	ctx := context.Background()

	chunk := &types.Chunk{
		ID:              "chunk1",
		DocumentID:      "doc1",
		KnowledgeBaseID: "kb1",
		Content:         "test content",
		Position:        0,
		Metadata:        types.JSONB{"custom": "value"},
	}

	embedding := []float32{1, 0, 0}
	err := service.StoreChunk(ctx, chunk, embedding)
	if err != nil {
		t.Fatalf("StoreChunk failed: %v", err)
	}

	// Verify by searching
	results, _ := store.Search(ctx, embedding, 1, nil)
	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}
}

func TestCrossEncoderReranker_Rerank(t *testing.T) {
	reranker := NewCrossEncoderReranker()
	ctx := context.Background()

	results := []*SearchResult{
		{ChunkID: "chunk1", Score: 0.9, Metadata: map[string]interface{}{"content": "test content"}},
		{ChunkID: "chunk2", Score: 0.8, Metadata: map[string]interface{}{"content": "another test"}},
		{ChunkID: "chunk3", Score: 0.7, Metadata: map[string]interface{}{"content": "different content"}},
	}

	reranked, err := reranker.Rerank(ctx, "test", results, 2)
	if err != nil {
		t.Fatalf("Rerank failed: %v", err)
	}

	if len(reranked) != 2 {
		t.Errorf("Expected 2 results, got %d", len(reranked))
	}
}

func TestSmartRetrievalService_Retrieve(t *testing.T) {
	store := NewInMemoryVectorStore()
	reranker := NewCrossEncoderReranker()
	config := DefaultRetrievalConfig()
	service := NewSmartRetrievalService(store, reranker, config)
	ctx := context.Background()

	// Store test data
	store.Store(ctx, "chunk1", []float32{1, 0, 0}, map[string]interface{}{
		"content":           "test content",
		"knowledge_base_id": "kb1",
	})
	store.Store(ctx, "chunk2", []float32{0.9, 0.1, 0}, map[string]interface{}{
		"content":           "more test content",
		"knowledge_base_id": "kb1",
	})

	// Retrieve
	filters := map[string]interface{}{"knowledge_base_id": "kb1"}
	results, err := service.Retrieve(ctx, []float32{1, 0, 0}, "test", filters)
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected results, got none")
	}
}

func TestSmartRetrievalService_filterByThreshold(t *testing.T) {
	results := []*SearchResult{
		{ChunkID: "chunk1", Score: 0.9},
		{ChunkID: "chunk2", Score: 0.7},
		{ChunkID: "chunk3", Score: 0.5},
		{ChunkID: "chunk4", Score: 0.3},
	}

	service := &SmartRetrievalService{}

	// Filter with threshold 0.6
	filtered := service.filterByThreshold(results, 0.6)
	if len(filtered) != 2 {
		t.Errorf("Expected 2 results, got %d", len(filtered))
	}

	// Filter with threshold 0 (should return all)
	filtered = service.filterByThreshold(results, 0)
	if len(filtered) != 4 {
		t.Errorf("Expected 4 results, got %d", len(filtered))
	}
}

func TestMatchesFilters(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		filters  map[string]interface{}
		expected bool
	}{
		{
			name:     "no filters",
			metadata: map[string]interface{}{"type": "A"},
			filters:  nil,
			expected: true,
		},
		{
			name:     "matching filter",
			metadata: map[string]interface{}{"type": "A"},
			filters:  map[string]interface{}{"type": "A"},
			expected: true,
		},
		{
			name:     "non-matching filter",
			metadata: map[string]interface{}{"type": "A"},
			filters:  map[string]interface{}{"type": "B"},
			expected: false,
		},
		{
			name:     "missing key",
			metadata: map[string]interface{}{"other": "value"},
			filters:  map[string]interface{}{"type": "A"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesFilters(tt.metadata, tt.filters)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
