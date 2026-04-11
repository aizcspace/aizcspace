// Package repository provides vector store implementations
package repository

import (
	"context"
	"fmt"
	"sync"

	"gaas-platform/backend/internal/knowledge/domain"
)

// MemoryVectorStore implements VectorStore using in-memory storage (for development/testing)
type MemoryVectorStore struct {
	collections map[string]*VectorCollection
	mu          sync.RWMutex
}

// VectorCollection represents a vector collection
type VectorCollection struct {
	ID        string
	Dimension int
	Vectors   map[string]*domain.Vector // key: vector ID
}

// NewMemoryVectorStore creates a new memory vector store
func NewMemoryVectorStore() *MemoryVectorStore {
	return &MemoryVectorStore{
		collections: make(map[string]*VectorCollection),
	}
}

// CreateCollection creates a vector collection
func (s *MemoryVectorStore) CreateCollection(ctx context.Context, kbID string, dimension int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.collections[kbID] = &VectorCollection{
		ID:        kbID,
		Dimension: dimension,
		Vectors:   make(map[string]*domain.Vector),
	}

	return nil
}

// DeleteCollection deletes a vector collection
func (s *MemoryVectorStore) DeleteCollection(ctx context.Context, kbID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.collections, kbID)
	return nil
}

// Upsert inserts or updates vectors
func (s *MemoryVectorStore) Upsert(ctx context.Context, kbID string, vectors []*domain.Vector) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	collection, exists := s.collections[kbID]
	if !exists {
		return fmt.Errorf("collection not found: %s", kbID)
	}

	for _, v := range vectors {
		collection.Vectors[v.ID] = v
	}

	return nil
}

// Search performs vector similarity search (cosine similarity)
func (s *MemoryVectorStore) Search(ctx context.Context, kbID string, queryVector []float32, topK int, threshold float64) ([]*domain.VectorSearchResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	collection, exists := s.collections[kbID]
	if !exists {
		return nil, fmt.Errorf("collection not found: %s", kbID)
	}

	if topK <= 0 {
		topK = 10
	}

	// Calculate cosine similarity for all vectors
	type scoredVector struct {
		vector *domain.Vector
		score  float64
	}

	var scored []*scoredVector
	for _, v := range collection.Vectors {
		score := cosineSimilarity(queryVector, v.Vector)
		if score >= threshold {
			scored = append(scored, &scoredVector{vector: v, score: score})
		}
	}

	// Sort by score (descending) - simple bubble sort for small datasets
	for i := 0; i < len(scored); i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	// Return topK results
	var results []*domain.VectorSearchResult
	for i := 0; i < len(scored) && i < topK; i++ {
		results = append(results, &domain.VectorSearchResult{
			ChunkID:  scored[i].vector.ChunkID,
			DocID:    scored[i].vector.DocID,
			Content:  scored[i].vector.Content,
			Score:    scored[i].score,
			Metadata: scored[i].vector.Metadata,
		})
	}

	return results, nil
}

// DeleteDocument deletes all vectors of a document
func (s *MemoryVectorStore) DeleteDocument(ctx context.Context, kbID string, docID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	collection, exists := s.collections[kbID]
	if !exists {
		return nil
	}

	// Remove vectors belonging to the document
	for id, v := range collection.Vectors {
		if v.DocID == docID {
			delete(collection.Vectors, id)
		}
	}

	return nil
}

// cosineSimilarity calculates cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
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
	// Simple Newton's method for square root
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}

// Ensure MemoryVectorStore implements VectorStore
var _ domain.VectorStore = (*MemoryVectorStore)(nil)
