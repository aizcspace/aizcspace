// Package embed provides embedding generation services
package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// EmbeddingProvider defines the interface for embedding providers
type EmbeddingProvider interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	Dimensions() int
	Model() string
}

// OpenAIEmbedder implements embedding generation using OpenAI API
type OpenAIEmbedder struct {
	apiKey       string
	baseURL      string
	model        string
	dimensions   int
	httpClient   *http.Client
	batchSize    int
	maxRetries   int
	initialDelay time.Duration
}

// OpenAIEmbedderConfig contains configuration for OpenAI embedder
type OpenAIEmbedderConfig struct {
	APIKey       string
	BaseURL      string
	Model        string
	Dimensions   int
	Timeout      time.Duration
	BatchSize    int
	MaxRetries   int
	InitialDelay time.Duration
}

// NewOpenAIEmbedder creates a new OpenAI embedder
func NewOpenAIEmbedder(config OpenAIEmbedderConfig) *OpenAIEmbedder {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com/v1"
	}
	if config.Model == "" {
		config.Model = "text-embedding-3-small"
	}
	if config.Dimensions == 0 {
		config.Dimensions = 1536
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.BatchSize == 0 {
		config.BatchSize = 100
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.InitialDelay == 0 {
		config.InitialDelay = 1 * time.Second
	}

	return &OpenAIEmbedder{
		apiKey:       config.APIKey,
		baseURL:      config.BaseURL,
		model:        config.Model,
		dimensions:   config.Dimensions,
		httpClient:   &http.Client{Timeout: config.Timeout},
		batchSize:    config.BatchSize,
		maxRetries:   config.MaxRetries,
		initialDelay: config.InitialDelay,
	}
}

// embeddingRequest represents the request body for embedding API
type embeddingRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

// embeddingResponse represents the response from embedding API
type embeddingResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// Embed generates embedding for a single text
func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding generated")
	}
	return embeddings[0], nil
}

// EmbedBatch generates embeddings for multiple texts
func (e *OpenAIEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	// Process in batches
	var allEmbeddings [][]float32
	for i := 0; i < len(texts); i += e.batchSize {
		end := i + e.batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]
		embeddings, err := e.embedBatchWithRetry(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to embed batch %d-%d: %w", i, end, err)
		}

		allEmbeddings = append(allEmbeddings, embeddings...)
	}

	return allEmbeddings, nil
}

// embedBatchWithRetry performs embedding with retry logic
func (e *OpenAIEmbedder) embedBatchWithRetry(ctx context.Context, texts []string) ([][]float32, error) {
	var lastErr error
	delay := e.initialDelay

	for attempt := 0; attempt < e.maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(delay)
			delay *= 2 // Exponential backoff
		}

		embeddings, err := e.embedBatch(ctx, texts)
		if err == nil {
			return embeddings, nil
		}

		lastErr = err
		// Don't retry on authentication errors
		if isAuthError(err) {
			break
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", e.maxRetries, lastErr)
}

// embedBatch performs a single embedding API call
func (e *OpenAIEmbedder) embedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	reqBody := embeddingRequest{
		Model: e.model,
		Input: texts,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var embedResp embeddingResponse
	if err := json.Unmarshal(body, &embedResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if embedResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", embedResp.Error.Message)
	}

	// Extract embeddings in correct order
	embeddings := make([][]float32, len(texts))
	for _, data := range embedResp.Data {
		if data.Index < len(embeddings) {
			embeddings[data.Index] = data.Embedding
		}
	}

	return embeddings, nil
}

// Dimensions returns the embedding dimensions
func (e *OpenAIEmbedder) Dimensions() int {
	return e.dimensions
}

// Model returns the model name
func (e *OpenAIEmbedder) Model() string {
	return e.model
}

// isAuthError checks if error is authentication related
func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "401") || contains(errStr, "403") || contains(errStr, "authentication")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr, 0))
}

func containsAt(s, substr string, start int) bool {
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// BifrostEmbedder implements embedding using Bifrost AI Gateway
type BifrostEmbedder struct {
	baseURL    string
	apiKey     string
	model      string
	dimensions int
	client     *http.Client
}

// BifrostEmbedderConfig contains configuration for Bifrost embedder
type BifrostEmbedderConfig struct {
	BaseURL    string
	APIKey     string
	Model      string
	Dimensions int
	Timeout    time.Duration
}

// NewBifrostEmbedder creates a new Bifrost embedder
func NewBifrostEmbedder(config BifrostEmbedderConfig) *BifrostEmbedder {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.Dimensions == 0 {
		config.Dimensions = 1536
	}

	return &BifrostEmbedder{
		baseURL:    config.BaseURL,
		apiKey:     config.APIKey,
		model:      config.Model,
		dimensions: config.Dimensions,
		client:     &http.Client{Timeout: config.Timeout},
	}
}

// Embed generates embedding using Bifrost
func (e *BifrostEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	// Similar to OpenAI but calls Bifrost endpoint
	reqBody := map[string]interface{}{
		"model": e.model,
		"input": text,
	}

	jsonBody, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/v1/embeddings", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result embeddingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if len(result.Data) > 0 {
		return result.Data[0].Embedding, nil
	}

	return nil, fmt.Errorf("no embedding returned")
}

// EmbedBatch generates embeddings in batch
func (e *BifrostEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	var embeddings [][]float32
	for _, text := range texts {
		emb, err := e.Embed(ctx, text)
		if err != nil {
			return nil, err
		}
		embeddings = append(embeddings, emb)
	}
	return embeddings, nil
}

// Dimensions returns the embedding dimensions
func (e *BifrostEmbedder) Dimensions() int {
	return e.dimensions
}

// Model returns the model name
func (e *BifrostEmbedder) Model() string {
	return e.model
}

// EmbeddingService provides high-level embedding operations
type EmbeddingService struct {
	provider EmbeddingProvider
	cache    EmbeddingCache
}

// EmbeddingCache defines the interface for embedding cache
type EmbeddingCache interface {
	Get(ctx context.Context, text string) ([]float32, bool)
	Set(ctx context.Context, text string, embedding []float32)
}

// NewEmbeddingService creates a new embedding service
func NewEmbeddingService(provider EmbeddingProvider, cache EmbeddingCache) *EmbeddingService {
	return &EmbeddingService{
		provider: provider,
		cache:    cache,
	}
}

// Embed generates embedding with caching
func (s *EmbeddingService) Embed(ctx context.Context, text string) ([]float32, error) {
	// Check cache first
	if s.cache != nil {
		if cached, ok := s.cache.Get(ctx, text); ok {
			return cached, nil
		}
	}

	// Generate embedding
	embedding, err := s.provider.Embed(ctx, text)
	if err != nil {
		return nil, err
	}

	// Store in cache
	if s.cache != nil {
		s.cache.Set(ctx, text, embedding)
	}

	return embedding, nil
}

// EmbedBatch generates embeddings in parallel with caching
func (s *EmbeddingService) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	var toEmbed []string
	var toEmbedIndices []int

	// Check cache first
	if s.cache != nil {
		for i, text := range texts {
			if cached, ok := s.cache.Get(ctx, text); ok {
				results[i] = cached
			} else {
				toEmbed = append(toEmbed, text)
				toEmbedIndices = append(toEmbedIndices, i)
			}
		}
	} else {
		toEmbed = texts
		toEmbedIndices = make([]int, len(texts))
		for i := range texts {
			toEmbedIndices[i] = i
		}
	}

	// Embed missing texts
	if len(toEmbed) > 0 {
		embeddings, err := s.provider.EmbedBatch(ctx, toEmbed)
		if err != nil {
			return nil, err
		}

		// Store results and cache
		for i, emb := range embeddings {
			idx := toEmbedIndices[i]
			results[idx] = emb
			if s.cache != nil {
				s.cache.Set(ctx, toEmbed[i], emb)
			}
		}
	}

	return results, nil
}

// Dimensions returns the embedding dimensions
func (s *EmbeddingService) Dimensions() int {
	return s.provider.Dimensions()
}

// Model returns the model name
func (s *EmbeddingService) Model() string {
	return s.provider.Model()
}

// MemoryCache implements in-memory embedding cache
type MemoryCache struct {
	mu    sync.RWMutex
	cache map[string][]float32
}

// NewMemoryCache creates a new in-memory cache
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		cache: make(map[string][]float32),
	}
}

// Get retrieves embedding from cache
func (c *MemoryCache) Get(ctx context.Context, text string) ([]float32, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	emb, ok := c.cache[text]
	if !ok {
		return nil, false
	}
	// Return a copy to avoid external modifications
	embCopy := make([]float32, len(emb))
	copy(embCopy, emb)
	return embCopy, true
}

// Set stores embedding in cache
func (c *MemoryCache) Set(ctx context.Context, text string, embedding []float32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Make a copy to avoid external modifications
	embCopy := make([]float32, len(embedding))
	copy(embCopy, embedding)
	c.cache[text] = embCopy
}

// CosineSimilarity calculates cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float64 {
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

// NormalizeVector normalizes a vector to unit length
func NormalizeVector(v []float32) []float32 {
	var norm float64
	for _, val := range v {
		norm += float64(val) * float64(val)
	}

	if norm == 0 {
		return v
	}

	norm = sqrt(norm)
	result := make([]float32, len(v))
	for i, val := range v {
		result[i] = float32(float64(val) / norm)
	}

	return result
}
