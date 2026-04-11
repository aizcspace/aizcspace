// Package retrieval provides vector search and retrieval functionality
package retrieval

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"gaas-platform/backend/internal/rag/types"
)

// VectorStore defines the interface for vector storage
type VectorStore interface {
	// Store saves a vector with its associated chunk
	Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error

	// Search performs similarity search
	Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error)

	// Delete removes a vector by chunk ID
	Delete(ctx context.Context, chunkID string) error

	// DeleteByDocument removes all vectors for a document
	DeleteByDocument(ctx context.Context, docID string) error

	// Close closes the vector store connection
	Close() error
}

// SearchResult represents a single search result
type SearchResult struct {
	ChunkID   string                 `json:"chunk_id"`
	Score     float64                `json:"score"`
	Metadata  map[string]interface{} `json:"metadata"`
	Embedding []float32              `json:"-"`
}

// InMemoryVectorStore implements an in-memory vector store for testing
type InMemoryVectorStore struct {
	mu      sync.RWMutex
	vectors map[string]*vectorEntry
}

type vectorEntry struct {
	chunkID   string
	embedding []float32
	metadata  map[string]interface{}
}

// NewInMemoryVectorStore creates a new in-memory vector store
func NewInMemoryVectorStore() *InMemoryVectorStore {
	return &InMemoryVectorStore{
		vectors: make(map[string]*vectorEntry),
	}
}

// Store saves a vector
func (s *InMemoryVectorStore) Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Make a copy of the embedding
	embCopy := make([]float32, len(embedding))
	copy(embCopy, embedding)

	// Make a copy of metadata
	metaCopy := make(map[string]interface{})
	for k, v := range metadata {
		metaCopy[k] = v
	}

	s.vectors[chunkID] = &vectorEntry{
		chunkID:   chunkID,
		embedding: embCopy,
		metadata:  metaCopy,
	}

	return nil
}

// Search performs similarity search using cosine similarity
func (s *InMemoryVectorStore) Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if topK <= 0 {
		topK = 10
	}

	var results []*SearchResult

	for _, entry := range s.vectors {
		// Apply filters if provided
		if !matchesFilters(entry.metadata, filters) {
			continue
		}

		// Calculate cosine similarity
		score := cosineSimilarity(queryVector, entry.embedding)

		results = append(results, &SearchResult{
			ChunkID:   entry.chunkID,
			Score:     score,
			Metadata:  entry.metadata,
			Embedding: entry.embedding,
		})
	}

	// Sort by score (descending)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Return top K
	if len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

// Delete removes a vector
func (s *InMemoryVectorStore) Delete(ctx context.Context, chunkID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.vectors, chunkID)
	return nil
}

// DeleteByDocument removes all vectors for a document
func (s *InMemoryVectorStore) DeleteByDocument(ctx context.Context, docID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, entry := range s.vectors {
		if docIDValue, ok := entry.metadata["document_id"]; ok {
			if docIDValue == docID {
				delete(s.vectors, id)
			}
		}
	}

	return nil
}

// Close closes the vector store
func (s *InMemoryVectorStore) Close() error {
	return nil
}

// matchesFilters checks if metadata matches the given filters
func matchesFilters(metadata, filters map[string]interface{}) bool {
	if len(filters) == 0 {
		return true
	}

	for key, filterValue := range filters {
		metaValue, ok := metadata[key]
		if !ok {
			return false
		}

		// Simple equality check
		if metaValue != filterValue {
			return false
		}
	}

	return true
}

// cosineSimilarity calculates cosine similarity between two vectors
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

// sqrt returns the square root of x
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

// RetrievalService provides high-level retrieval operations
type RetrievalService struct {
	vectorStore VectorStore
}

// NewRetrievalService creates a new retrieval service
func NewRetrievalService(vectorStore VectorStore) *RetrievalService {
	return &RetrievalService{
		vectorStore: vectorStore,
	}
}

// Search performs vector similarity search
func (s *RetrievalService) Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	return s.vectorStore.Search(ctx, queryVector, topK, filters)
}

// HybridSearch performs hybrid search combining vector and keyword search
func (s *RetrievalService) HybridSearch(ctx context.Context, queryVector []float32, queryText string, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	// Get vector search results
	vectorResults, err := s.vectorStore.Search(ctx, queryVector, topK*2, filters)
	if err != nil {
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	// Score by keyword matching (simple BM25-like scoring)
	queryTerms := strings.Fields(strings.ToLower(queryText))
	for _, result := range vectorResults {
		keywordScore := s.calculateKeywordScore(result, queryTerms)
		// Combine scores: 70% vector, 30% keyword
		result.Score = result.Score*0.7 + keywordScore*0.3
	}

	// Re-sort by combined score
	sort.Slice(vectorResults, func(i, j int) bool {
		return vectorResults[i].Score > vectorResults[j].Score
	})

	// Return top K
	if len(vectorResults) > topK {
		vectorResults = vectorResults[:topK]
	}

	return vectorResults, nil
}

// calculateKeywordScore calculates a simple keyword matching score
func (s *RetrievalService) calculateKeywordScore(result *SearchResult, queryTerms []string) float64 {
	if len(queryTerms) == 0 {
		return 0
	}

	// Get content from metadata
	content, ok := result.Metadata["content"].(string)
	if !ok {
		return 0
	}

	content = strings.ToLower(content)
	matches := 0

	for _, term := range queryTerms {
		if strings.Contains(content, term) {
			matches++
		}
	}

	return float64(matches) / float64(len(queryTerms))
}

// StoreChunk stores a chunk with its embedding
func (s *RetrievalService) StoreChunk(ctx context.Context, chunk *types.Chunk, embedding []float32) error {
	metadata := map[string]interface{}{
		"chunk_id":       chunk.ID,
		"document_id":    chunk.DocumentID,
		"knowledge_base_id": chunk.KnowledgeBaseID,
		"position":       chunk.Position,
		"content":        chunk.Content,
	}

	// Add custom metadata
	for k, v := range chunk.Metadata {
		metadata[k] = v
	}

	return s.vectorStore.Store(ctx, chunk.ID, embedding, metadata)
}

// DeleteDocument removes all chunks for a document
func (s *RetrievalService) DeleteDocument(ctx context.Context, docID string) error {
	return s.vectorStore.DeleteByDocument(ctx, docID)
}

// Close closes the retrieval service
func (s *RetrievalService) Close() error {
	return s.vectorStore.Close()
}

// Reranker defines the interface for result reranking
type Reranker interface {
	Rerank(ctx context.Context, query string, results []*SearchResult, topK int) ([]*SearchResult, error)
}

// CrossEncoderReranker implements cross-encoder reranking
type CrossEncoderReranker struct {
	// In production, this would call a cross-encoder model API
	// For now, we use a simple implementation
}

// NewCrossEncoderReranker creates a new cross-encoder reranker
func NewCrossEncoderReranker() *CrossEncoderReranker {
	return &CrossEncoderReranker{}
}

// Rerank reranks search results based on query relevance
func (r *CrossEncoderReranker) Rerank(ctx context.Context, query string, results []*SearchResult, topK int) ([]*SearchResult, error) {
	if len(results) == 0 {
		return results, nil
	}

	// In production, this would:
	// 1. Send query + each result content to a cross-encoder model
	// 2. Get relevance scores
	// 3. Re-rank based on those scores

	// For now, we use a simple keyword overlap scoring
	queryTerms := strings.Fields(strings.ToLower(query))

	scoredResults := make([]*ScoredResult, len(results))
	for i, result := range results {
		content, _ := result.Metadata["content"].(string)
		score := r.calculateRelevanceScore(queryTerms, content)

		scoredResults[i] = &ScoredResult{
			Result: result,
			Score:  score*0.5 + result.Score*0.5, // Combine with original score
		}
	}

	// Sort by new score
	sort.Slice(scoredResults, func(i, j int) bool {
		return scoredResults[i].Score > scoredResults[j].Score
	})

	// Return top K
	if topK > 0 && len(scoredResults) > topK {
		scoredResults = scoredResults[:topK]
	}

	// Extract results
	reranked := make([]*SearchResult, len(scoredResults))
	for i, sr := range scoredResults {
		sr.Result.Score = sr.Score
		reranked[i] = sr.Result
	}

	return reranked, nil
}

// ScoredResult wraps a search result with a score
type ScoredResult struct {
	Result *SearchResult
	Score  float64
}

// calculateRelevanceScore calculates a simple relevance score
func (r *CrossEncoderReranker) calculateRelevanceScore(queryTerms []string, content string) float64 {
	if len(queryTerms) == 0 || content == "" {
		return 0
	}

	content = strings.ToLower(content)
	contentTerms := strings.Fields(content)

	if len(contentTerms) == 0 {
		return 0
	}

	// Calculate term frequency
	termFreq := make(map[string]int)
	for _, term := range contentTerms {
		termFreq[term]++
	}

	// Calculate score based on query term presence and frequency
	var score float64
	for _, term := range queryTerms {
		if freq, ok := termFreq[term]; ok {
			// TF-like scoring
			score += float64(freq) / float64(len(contentTerms))
		}
	}

	return score
}

// RetrievalConfig contains configuration for retrieval
type RetrievalConfig struct {
	TopK                int
	SimilarityThreshold float64
	UseHybridSearch     bool
	UseReranking        bool
	RerankTopK          int
}

// DefaultRetrievalConfig returns default retrieval configuration
func DefaultRetrievalConfig() *RetrievalConfig {
	return &RetrievalConfig{
		TopK:                10,
		SimilarityThreshold: 0.7,
		UseHybridSearch:     true,
		UseReranking:        true,
		RerankTopK:          5,
	}
}

// SmartRetrievalService provides intelligent retrieval with multiple strategies
type SmartRetrievalService struct {
	vectorStore VectorStore
	reranker    Reranker
	config      *RetrievalConfig
}

// NewSmartRetrievalService creates a new smart retrieval service
func NewSmartRetrievalService(vectorStore VectorStore, reranker Reranker, config *RetrievalConfig) *SmartRetrievalService {
	if config == nil {
		config = DefaultRetrievalConfig()
	}

	return &SmartRetrievalService{
		vectorStore: vectorStore,
		reranker:    reranker,
		config:      config,
	}
}

// Retrieve performs intelligent retrieval with configured strategies
func (s *SmartRetrievalService) Retrieve(ctx context.Context, queryVector []float32, queryText string, filters map[string]interface{}) ([]*SearchResult, error) {
	var results []*SearchResult
	var err error

	// Step 1: Initial retrieval
	if s.config.UseHybridSearch {
		results, err = s.hybridSearch(ctx, queryVector, queryText, s.config.TopK*2, filters)
	} else {
		results, err = s.vectorStore.Search(ctx, queryVector, s.config.TopK*2, filters)
	}

	if err != nil {
		return nil, fmt.Errorf("retrieval failed: %w", err)
	}

	// Step 2: Filter by similarity threshold
	results = s.filterByThreshold(results, s.config.SimilarityThreshold)

	// Step 3: Rerank if enabled
	if s.config.UseReranking && s.reranker != nil && len(results) > 0 {
		results, err = s.reranker.Rerank(ctx, queryText, results, s.config.RerankTopK)
		if err != nil {
			// Log error but continue with unranked results
			fmt.Printf("Reranking failed: %v, using original results\n", err)
		}
	}

	// Step 4: Limit to TopK
	if len(results) > s.config.TopK {
		results = results[:s.config.TopK]
	}

	return results, nil
}

// hybridSearch performs hybrid vector + keyword search
func (s *SmartRetrievalService) hybridSearch(ctx context.Context, queryVector []float32, queryText string, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	// Get vector results
	vectorResults, err := s.vectorStore.Search(ctx, queryVector, topK, filters)
	if err != nil {
		return nil, err
	}

	// Get keyword results (simplified implementation)
	// In production, this would use a proper full-text search index
	keywordResults := s.keywordSearch(queryText, topK, filters)

	// Merge and deduplicate results
	merged := s.mergeResults(vectorResults, keywordResults)

	return merged, nil
}

// keywordSearch performs simple keyword search
func (s *SmartRetrievalService) keywordSearch(queryText string, topK int, filters map[string]interface{}) []*SearchResult {
	// This is a simplified implementation
	// In production, use Elasticsearch, PostgreSQL full-text search, etc.
	return nil
}

// mergeResults merges vector and keyword search results
func (s *SmartRetrievalService) mergeResults(vectorResults, keywordResults []*SearchResult) []*SearchResult {
	// Use a map to deduplicate
	seen := make(map[string]*SearchResult)

	// Add vector results with higher weight
	for _, r := range vectorResults {
		r.Score = r.Score * 0.7 // Vector score weight
		seen[r.ChunkID] = r
	}

	// Add keyword results
	for _, r := range keywordResults {
		if existing, ok := seen[r.ChunkID]; ok {
			// Combine scores if chunk exists in both
			existing.Score = existing.Score + r.Score*0.3
		} else {
			r.Score = r.Score * 0.3 // Keyword score weight
			seen[r.ChunkID] = r
		}
	}

	// Convert map to slice
	var merged []*SearchResult
	for _, r := range seen {
		merged = append(merged, r)
	}

	// Sort by score
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Score > merged[j].Score
	})

	return merged
}

// filterByThreshold filters results by similarity threshold
func (s *SmartRetrievalService) filterByThreshold(results []*SearchResult, threshold float64) []*SearchResult {
	if threshold <= 0 {
		return results
	}

	var filtered []*SearchResult
	for _, r := range results {
		if r.Score >= threshold {
			filtered = append(filtered, r)
		}
	}

	return filtered
}

// StoreChunk stores a chunk with its embedding
func (s *SmartRetrievalService) StoreChunk(ctx context.Context, chunk *types.Chunk, embedding []float32) error {
	metadata := map[string]interface{}{
		"chunk_id":          chunk.ID,
		"document_id":       chunk.DocumentID,
		"knowledge_base_id": chunk.KnowledgeBaseID,
		"position":          chunk.Position,
		"content":           chunk.Content,
	}

	// Add custom metadata
	for k, v := range chunk.Metadata {
		metadata[k] = v
	}

	return s.vectorStore.Store(ctx, chunk.ID, embedding, metadata)
}

// DeleteDocument removes all chunks for a document
func (s *SmartRetrievalService) DeleteDocument(ctx context.Context, docID string) error {
	return s.vectorStore.DeleteByDocument(ctx, docID)
}

// Close closes the retrieval service
func (s *SmartRetrievalService) Close() error {
	return s.vectorStore.Close()
}
