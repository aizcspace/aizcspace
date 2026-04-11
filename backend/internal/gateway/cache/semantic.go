// Package cache provides semantic caching for AI Gateway
// Implements two-tier caching: direct hash matching and semantic similarity search
package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// SemanticCache provides semantic caching for LLM responses
type SemanticCache struct {
	store           VectorStore
	config          *CacheConfig
	embeddingFunc   EmbeddingFunc
	mu              sync.RWMutex
	stats           *CacheStats
}

// CacheConfig holds semantic cache configuration
type CacheConfig struct {
	// Embedding settings
	EmbeddingModel    string        `json:"embedding_model"`
	EmbeddingDimension int          `json:"embedding_dimension"`
	
	// Cache behavior
	TTL                      time.Duration `json:"ttl"`
	Threshold                float64       `json:"threshold"` // Cosine similarity threshold (0-1)
	ConversationThreshold    int           `json:"conversation_threshold"` // Skip caching for long conversations
	
	// Cache key options
	DefaultCacheKey     string `json:"default_cache_key"`
	CacheByModel        bool   `json:"cache_by_model"`
	CacheByProvider     bool   `json:"cache_by_provider"`
	ExcludeSystemPrompt bool   `json:"exclude_system_prompt"`
}

// DefaultCacheConfig returns default cache configuration
func DefaultCacheConfig() *CacheConfig {
	return &CacheConfig{
		EmbeddingModel:          "text-embedding-3-small",
		EmbeddingDimension:      1536,
		TTL:                     5 * time.Minute,
		Threshold:               0.8,
		ConversationThreshold:   3,
		DefaultCacheKey:         "default",
		CacheByModel:            true,
		CacheByProvider:         true,
		ExcludeSystemPrompt:     false,
	}
}

// EmbeddingFunc is a function that generates embeddings for text
type EmbeddingFunc func(ctx context.Context, text string) ([]float32, error)

// VectorStore defines the interface for vector storage
type VectorStore interface {
	// Store saves a vector with associated metadata
	Store(ctx context.Context, key string, vector []float32, metadata map[string]interface{}, ttl time.Duration) error
	
	// Search finds similar vectors
	Search(ctx context.Context, vector []float32, threshold float64, limit int) ([]SearchResult, error)
	
	// Delete removes a vector by key
	Delete(ctx context.Context, key string) error
	
	// Clear removes all vectors
	Clear(ctx context.Context) error
}

// SearchResult represents a search result from vector store
type SearchResult struct {
	Key       string                 `json:"key"`
	Score     float64                `json:"score"`
	Metadata  map[string]interface{} `json:"metadata"`
	Vector    []float32              `json:"vector,omitempty"`
}

// CacheEntry represents a cached response
type CacheEntry struct {
	Key              string                 `json:"key"`
	RequestHash      string                 `json:"request_hash"`
	RequestEmbedding []float32              `json:"request_embedding"`
	Response         string                 `json:"response"`
	Model            string                 `json:"model"`
	Provider         string                 `json:"provider"`
	CacheKey         string                 `json:"cache_key"`
	CreatedAt        time.Time              `json:"created_at"`
	ExpiresAt        time.Time              `json:"expires_at"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// CacheStats tracks cache performance metrics
type CacheStats struct {
	Hits           int64         `json:"hits"`
	Misses         int64         `json:"misses"`
	SemanticHits   int64         `json:"semantic_hits"`
	DirectHits     int64         `json:"direct_hits"`
	Evictions      int64         `json:"evictions"`
	TotalSearches  int64         `json:"total_searches"`
	TotalStores    int64         `json:"total_stores"`
	AvgSearchTime  time.Duration `json:"avg_search_time"`
	AvgStoreTime   time.Duration `json:"avg_store_time"`
	mu             sync.RWMutex
}

// CacheRequest represents a request to check the cache
type CacheRequest struct {
	Messages    []Message `json:"messages"`
	Model       string    `json:"model"`
	Provider    string    `json:"provider"`
	CacheKey    string    `json:"cache_key"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CacheResponse represents a response from the cache
type CacheResponse struct {
	Hit         bool      `json:"hit"`
	HitType     HitType   `json:"hit_type,omitempty"`
	Response    string    `json:"response,omitempty"`
	CacheKey    string    `json:"cache_key"`
	Score       float64   `json:"score,omitempty"`
	Model       string    `json:"model,omitempty"`
	Provider    string    `json:"provider,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

// HitType indicates the type of cache hit
type HitType string

const (
	HitTypeDirect   HitType = "direct"
	HitTypeSemantic HitType = "semantic"
)

// CacheType indicates the type of cache lookup
type CacheType string

const (
	CacheTypeDirect   CacheType = "direct"
	CacheTypeSemantic CacheType = "semantic"
	CacheTypeBoth     CacheType = "both"
)

// NewSemanticCache creates a new semantic cache instance
func NewSemanticCache(store VectorStore, config *CacheConfig, embeddingFunc EmbeddingFunc) (*SemanticCache, error) {
	if store == nil {
		return nil, errors.New("vector store is required")
	}
	if embeddingFunc == nil {
		return nil, errors.New("embedding function is required")
	}
	if config == nil {
		config = DefaultCacheConfig()
	}

	return &SemanticCache{
		store:         store,
		config:        config,
		embeddingFunc: embeddingFunc,
		stats:         &CacheStats{},
	}, nil
}

// Get checks the cache for a matching response
func (sc *SemanticCache) Get(ctx context.Context, req *CacheRequest) (*CacheResponse, error) {
	start := time.Now()
	
	// Check if caching should be skipped
	if sc.shouldSkipCache(req) {
		sc.recordMiss()
		return &CacheResponse{Hit: false}, nil
	}

	// Generate cache key
	cacheKey := sc.generateCacheKey(req)
	
	// 1. Try direct hash match first
	requestHash := sc.generateRequestHash(req)
	if entry := sc.getDirectMatch(ctx, requestHash); entry != nil {
		sc.recordDirectHit()
		return &CacheResponse{
			Hit:       true,
			HitType:   HitTypeDirect,
			Response:  entry.Response,
			CacheKey:  entry.CacheKey,
			Model:     entry.Model,
			Provider:  entry.Provider,
			CreatedAt: entry.CreatedAt,
		}, nil
	}

	// 2. Try semantic similarity search
	embedding, err := sc.embeddingFunc(ctx, sc.extractQueryText(req))
	if err != nil {
		sc.recordMiss()
		return &CacheResponse{Hit: false}, fmt.Errorf("failed to generate embedding: %w", err)
	}

	results, err := sc.store.Search(ctx, embedding, sc.config.Threshold, 1)
	if err != nil {
		sc.recordMiss()
		return &CacheResponse{Hit: false}, fmt.Errorf("failed to search cache: %w", err)
	}

	sc.recordSearchTime(time.Since(start))

	if len(results) > 0 && results[0].Score >= sc.config.Threshold {
		sc.recordSemanticHit()
		return &CacheResponse{
			Hit:       true,
			HitType:   HitTypeSemantic,
			Response:  sc.getResponseFromMetadata(results[0].Metadata),
			CacheKey:  cacheKey,
			Score:     results[0].Score,
			Model:     sc.getStringFromMetadata(results[0].Metadata, "model"),
			Provider:  sc.getStringFromMetadata(results[0].Metadata, "provider"),
		}, nil
	}

	sc.recordMiss()
	return &CacheResponse{Hit: false}, nil
}

// Set stores a response in the cache
func (sc *SemanticCache) Set(ctx context.Context, req *CacheRequest, response string) error {
	start := time.Now()
	
	// Check if caching should be skipped
	if sc.shouldSkipCache(req) {
		return nil
	}

	// Generate embedding for the request
	embedding, err := sc.embeddingFunc(ctx, sc.extractQueryText(req))
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Generate cache key and hash
	cacheKey := sc.generateCacheKey(req)
	requestHash := sc.generateRequestHash(req)

	// Prepare metadata
	metadata := map[string]interface{}{
		"request_hash":      requestHash,
		"response":          response,
		"model":             req.Model,
		"provider":          req.Provider,
		"cache_key":         cacheKey,
		"created_at":        time.Now().Unix(),
		"temperature":       req.Temperature,
		"max_tokens":        req.MaxTokens,
	}

	// Store in vector store
	if err := sc.store.Store(ctx, requestHash, embedding, metadata, sc.config.TTL); err != nil {
		return fmt.Errorf("failed to store in cache: %w", err)
	}

	sc.recordStore()
	sc.recordStoreTime(time.Since(start))
	return nil
}

// shouldSkipCache determines if caching should be skipped for this request
func (sc *SemanticCache) shouldSkipCache(req *CacheRequest) bool {
	// Skip if conversation is too long
	if len(req.Messages) > sc.config.ConversationThreshold {
		return true
	}
	
	// Skip if no messages
	if len(req.Messages) == 0 {
		return true
	}
	
	return false
}

// generateCacheKey generates a cache key for the request
func (sc *SemanticCache) generateCacheKey(req *CacheRequest) string {
	key := req.CacheKey
	if key == "" {
		key = sc.config.DefaultCacheKey
	}
	
	if sc.config.CacheByModel && req.Model != "" {
		key = key + ":" + req.Model
	}
	if sc.config.CacheByProvider && req.Provider != "" {
		key = key + ":" + req.Provider
	}
	
	return key
}

// generateRequestHash generates a hash of the request for direct matching
func (sc *SemanticCache) generateRequestHash(req *CacheRequest) string {
	// Create a normalized representation of the request
	normalized := struct {
		Messages    []Message `json:"messages"`
		Model       string    `json:"model"`
		Provider    string    `json:"provider"`
		Temperature float64   `json:"temperature"`
		MaxTokens   int       `json:"max_tokens"`
	}{
		Messages:    sc.normalizeMessages(req.Messages),
		Model:       req.Model,
		Provider:    req.Provider,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}
	
	data, _ := json.Marshal(normalized)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// normalizeMessages normalizes messages for consistent hashing
func (sc *SemanticCache) normalizeMessages(messages []Message) []Message {
	normalized := make([]Message, 0, len(messages))
	for _, msg := range messages {
		// Skip system prompts if configured
		if sc.config.ExcludeSystemPrompt && msg.Role == "system" {
			continue
		}
		normalized = append(normalized, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	return normalized
}

// extractQueryText extracts the query text for embedding generation
func (sc *SemanticCache) extractQueryText(req *CacheRequest) string {
	// Use the last user message as the query
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			return req.Messages[i].Content
		}
	}
	// Fallback to all messages concatenated
	var text string
	for _, msg := range req.Messages {
		text += msg.Content + " "
	}
	return text
}

// getDirectMatch attempts to get a direct hash match
func (sc *SemanticCache) getDirectMatch(ctx context.Context, hash string) *CacheEntry {
	// This would query the store by hash
	// Implementation depends on the vector store capabilities
	return nil
}

// getResponseFromMetadata extracts response from metadata
func (sc *SemanticCache) getResponseFromMetadata(metadata map[string]interface{}) string {
	if resp, ok := metadata["response"].(string); ok {
		return resp
	}
	return ""
}

// getStringFromMetadata extracts a string value from metadata
func (sc *SemanticCache) getStringFromMetadata(metadata map[string]interface{}, key string) string {
	if val, ok := metadata[key].(string); ok {
		return val
	}
	return ""
}

// Stats returns current cache statistics
func (sc *SemanticCache) Stats() *CacheStats {
	sc.stats.mu.RLock()
	defer sc.stats.mu.RUnlock()
	// Return a copy without the mutex
	return &CacheStats{
		Hits:          sc.stats.Hits,
		Misses:        sc.stats.Misses,
		SemanticHits:  sc.stats.SemanticHits,
		DirectHits:    sc.stats.DirectHits,
		Evictions:     sc.stats.Evictions,
		TotalSearches: sc.stats.TotalSearches,
		TotalStores:   sc.stats.TotalStores,
		AvgSearchTime: sc.stats.AvgSearchTime,
		AvgStoreTime:  sc.stats.AvgStoreTime,
	}
}

// recordHit records a cache hit
func (sc *SemanticCache) recordHit() {
	sc.stats.mu.Lock()
	sc.stats.Hits++
	sc.stats.mu.Unlock()
}

// recordDirectHit records a direct cache hit
func (sc *SemanticCache) recordDirectHit() {
	sc.stats.mu.Lock()
	sc.stats.Hits++
	sc.stats.DirectHits++
	sc.stats.mu.Unlock()
}

// recordSemanticHit records a semantic cache hit
func (sc *SemanticCache) recordSemanticHit() {
	sc.stats.mu.Lock()
	sc.stats.Hits++
	sc.stats.SemanticHits++
	sc.stats.mu.Unlock()
}

// recordMiss records a cache miss
func (sc *SemanticCache) recordMiss() {
	sc.stats.mu.Lock()
	sc.stats.Misses++
	sc.stats.mu.Unlock()
}

// recordSearchTime records search time for statistics
func (sc *SemanticCache) recordSearchTime(duration time.Duration) {
	sc.stats.mu.Lock()
	defer sc.stats.mu.Unlock()
	sc.stats.TotalSearches++
	// Update running average
	sc.stats.AvgSearchTime = (sc.stats.AvgSearchTime*time.Duration(sc.stats.TotalSearches-1) + duration) / time.Duration(sc.stats.TotalSearches)
}

// recordStore records a cache store
func (sc *SemanticCache) recordStore() {
	sc.stats.mu.Lock()
	sc.stats.TotalStores++
	sc.stats.mu.Unlock()
}

// recordStoreTime records store time for statistics
func (sc *SemanticCache) recordStoreTime(duration time.Duration) {
	sc.stats.mu.Lock()
	defer sc.stats.mu.Unlock()
	// Update running average
	sc.stats.AvgStoreTime = (sc.stats.AvgStoreTime*time.Duration(sc.stats.TotalStores-1) + duration) / time.Duration(sc.stats.TotalStores)
}

// Clear clears all cached entries
func (sc *SemanticCache) Clear(ctx context.Context) error {
	return sc.store.Clear(ctx)
}

// CosineSimilarity calculates cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float64 {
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
	
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// InMemoryVectorStore is a simple in-memory vector store implementation
type InMemoryVectorStore struct {
	mu      sync.RWMutex
	vectors map[string]*vectorEntry
}

type vectorEntry struct {
	vector   []float32
	metadata map[string]interface{}
	expires  time.Time
}

// NewInMemoryVectorStore creates a new in-memory vector store
func NewInMemoryVectorStore() *InMemoryVectorStore {
	store := &InMemoryVectorStore{
		vectors: make(map[string]*vectorEntry),
	}
	// Start cleanup goroutine
	go store.cleanup()
	return store
}

// Store implements VectorStore.Store
func (s *InMemoryVectorStore) Store(ctx context.Context, key string, vector []float32, metadata map[string]interface{}, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.vectors[key] = &vectorEntry{
		vector:   vector,
		metadata: metadata,
		expires:  time.Now().Add(ttl),
	}
	return nil
}

// Search implements VectorStore.Search
func (s *InMemoryVectorStore) Search(ctx context.Context, vector []float32, threshold float64, limit int) ([]SearchResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var results []SearchResult
	now := time.Now()
	
	for key, entry := range s.vectors {
		// Skip expired entries
		if entry.expires.Before(now) {
			continue
		}
		
		similarity := CosineSimilarity(vector, entry.vector)
		if similarity >= threshold {
			results = append(results, SearchResult{
				Key:      key,
				Score:    similarity,
				Metadata: entry.metadata,
				Vector:   entry.vector,
			})
		}
	}
	
	// Sort by score descending
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	
	// Limit results
	if len(results) > limit {
		results = results[:limit]
	}
	
	return results, nil
}

// Delete implements VectorStore.Delete
func (s *InMemoryVectorStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	delete(s.vectors, key)
	return nil
}

// Clear implements VectorStore.Clear
func (s *InMemoryVectorStore) Clear(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.vectors = make(map[string]*vectorEntry)
	return nil
}

// cleanup periodically removes expired entries
func (s *InMemoryVectorStore) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for key, entry := range s.vectors {
			if entry.expires.Before(now) {
				delete(s.vectors, key)
			}
		}
		s.mu.Unlock()
	}
}
