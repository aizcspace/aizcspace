// Package service provides RAG (Retrieval-Augmented Generation) functionality
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"gaas-platform/backend/internal/knowledge/domain"
)

// RAGService provides RAG functionality
type RAGService struct {
	kbRepo      domain.KnowledgeBaseRepository
	docRepo     domain.DocumentRepository
	chunkRepo   domain.ChunkRepository
	vectorStore domain.VectorStore
	embedding   EmbeddingService
	llm         LLMProvider
}

// EmbeddingService defines embedding generation interface
type EmbeddingService interface {
	// GenerateEmbedding generates embedding for text
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	// GenerateEmbeddings generates embeddings for multiple texts
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
	// Dimensions returns the embedding vector dimensions
	Dimensions() int
}

// NewRAGService creates a new RAG service
func NewRAGService(
	kbRepo domain.KnowledgeBaseRepository,
	docRepo domain.DocumentRepository,
	chunkRepo domain.ChunkRepository,
	vectorStore domain.VectorStore,
	embedding EmbeddingService,
	llm LLMProvider,
) *RAGService {
	if llm == nil {
		llm = NewSimpleLLMProvider()
	}
	return &RAGService{
		kbRepo:      kbRepo,
		docRepo:     docRepo,
		chunkRepo:   chunkRepo,
		vectorStore: vectorStore,
		embedding:   embedding,
		llm:         llm,
	}
}

// Search performs semantic search in a knowledge base
func (s *RAGService) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	startTime := time.Now()

	// Verify knowledge base exists
	kb, err := s.kbRepo.GetByID(ctx, req.KnowledgeBaseID)
	if err != nil {
		return nil, fmt.Errorf("knowledge base not found: %w", err)
	}

	// Use config defaults if not specified
	topK := req.TopK
	if topK <= 0 {
		topK = kb.Config.RetrievalTopK
	}
	if topK <= 0 {
		topK = 10
	}

	threshold := req.SimilarityThreshold
	if threshold <= 0 {
		threshold = kb.Config.SimilarityThreshold
	}

	// Generate query embedding
	queryVector, err := s.embedding.GenerateEmbedding(ctx, req.Query)
	if err != nil {
		slog.Error("failed to generate query embedding", "error", err)
		return nil, fmt.Errorf("failed to process query: %w", err)
	}

	// Search in vector store
	vectorResults, err := s.vectorStore.Search(ctx, req.KnowledgeBaseID, queryVector, topK*2, threshold)
	if err != nil {
		slog.Error("vector search failed", "error", err)
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Fetch chunk details
	results := make([]*SearchResultItem, 0, len(vectorResults))
	for _, vr := range vectorResults {
		// Get chunk details
		chunks, err := s.chunkRepo.GetByDocumentID(ctx, vr.DocID)
		if err != nil {
			slog.Warn("failed to get chunk details", "error", err, "doc_id", vr.DocID)
			continue
		}

		// Find matching chunk
		var chunk *domain.Chunk
		for _, c := range chunks {
			if c.ID == vr.ChunkID {
				chunk = c
				break
			}
		}
		if chunk == nil {
			continue
		}

		// Get document details
		doc, err := s.docRepo.GetByID(ctx, vr.DocID)
		if err != nil {
			slog.Warn("failed to get document details", "error", err, "doc_id", vr.DocID)
			continue
		}

		results = append(results, &SearchResultItem{
			ChunkID:      chunk.ID,
			DocumentID:   doc.ID,
			DocumentName: doc.Name,
			Content:      chunk.Content,
			Score:        vr.Score,
			Position:     chunk.Position,
			Metadata:     chunk.Metadata,
		})
	}

	// Rerank if enabled
	if req.Rerank && kb.Config.RerankEnabled && len(results) > 0 {
		results = s.rerankResults(req.Query, results)
	}

	// Limit to topK
	if len(results) > topK {
		results = results[:topK]
	}

	latency := time.Since(startTime).Milliseconds()

	response := &SearchResponse{
		Results: results,
		Total:   len(results),
		Query:   req.Query,
		Latency: latency,
	}

	slog.Info("search completed",
		"kb_id", req.KnowledgeBaseID,
		"query", req.Query,
		"results", len(results),
		"latency_ms", latency,
	)

	return response, nil
}

// rerankResults reranks search results using cross-encoder
func (s *RAGService) rerankResults(query string, results []*SearchResultItem) []*SearchResultItem {
	// Simple reranking based on keyword matching
	// In production, use a proper cross-encoder model
	type scoredResult struct {
		result *SearchResultItem
		score  float64
	}

	scored := make([]scoredResult, 0, len(results))
	for _, r := range results {
		// Combine vector score with keyword match score
		keywordScore := calculateKeywordScore(query, r.Content)
		combinedScore := r.Score*0.7 + keywordScore*0.3

		scored = append(scored, scoredResult{
			result: r,
			score:  combinedScore,
		})
	}

	// Sort by combined score
	for i := 0; i < len(scored)-1; i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	// Update results with rerank scores
	reranked := make([]*SearchResultItem, 0, len(scored))
	for _, s := range scored {
		s.result.RerankScore = s.score
		reranked = append(reranked, s.result)
	}

	return reranked
}

// calculateKeywordScore calculates keyword match score
func calculateKeywordScore(query, content string) float64 {
	// Simple keyword matching
	// In production, use TF-IDF or BM25
	queryWords := tokenize(query)
	contentWords := tokenize(content)

	if len(queryWords) == 0 {
		return 0
	}

	matchCount := 0
	contentWordSet := make(map[string]bool)
	for _, w := range contentWords {
		contentWordSet[w] = true
	}

	for _, qw := range queryWords {
		if contentWordSet[qw] {
			matchCount++
		}
	}

	return float64(matchCount) / float64(len(queryWords))
}

// tokenize simple word tokenization
func tokenize(text string) []string {
	// Simple tokenization - split by spaces and remove punctuation
	// In production, use proper NLP tokenization
	words := make([]string, 0)
	current := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			current += string(r)
		} else if current != "" {
			words = append(words, current)
			current = ""
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

// QueryRequest represents RAG query request
type QueryRequest struct {
	KnowledgeBaseID string                 `json:"knowledge_base_id" binding:"required"`
	Query           string                 `json:"query" binding:"required"`
	TopK            int                    `json:"top_k,omitempty"`
	SimilarityThreshold float64            `json:"similarity_threshold,omitempty"`
	Rerank          bool                   `json:"rerank,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
	// LLM configuration
	LLMConfig       *LLMConfig             `json:"llm_config,omitempty"`
}

// QueryResponse represents RAG query response
type QueryResponse struct {
	Answer      string              `json:"answer"`
	Sources     []*SourceReference  `json:"sources"`
	Query       string              `json:"query"`
	Latency     int64               `json:"latency_ms"`
	TokenUsage  TokenUsage          `json:"token_usage"`
}

// SourceReference represents a source reference
type SourceReference struct {
	DocumentID   string  `json:"document_id"`
	DocumentName string  `json:"document_name"`
	ChunkID      string  `json:"chunk_id"`
	Content      string  `json:"content"`
	Score        float64 `json:"score"`
}

// TokenUsage represents token usage
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Query performs RAG query (retrieve + generate)
func (s *RAGService) Query(ctx context.Context, req *QueryRequest) (*QueryResponse, error) {
	startTime := time.Now()

	// Step 1: Retrieve relevant chunks
	searchReq := &SearchRequest{
		KnowledgeBaseID:     req.KnowledgeBaseID,
		Query:               req.Query,
		TopK:                req.TopK,
		SimilarityThreshold: req.SimilarityThreshold,
		Rerank:              req.Rerank,
		Filters:             req.Filters,
	}

	searchResp, err := s.Search(ctx, searchReq)
	if err != nil {
		return nil, err
	}

	// Step 2: Build context from retrieved chunks
	contextText := buildContext(searchResp.Results)

	// Step 3: Generate answer using LLM
	messages := []LLMMessage{
		{
			Role:    "system",
			Content: buildRAGSystemPrompt(req.LLMConfig),
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("Use the following retrieved documents to answer the question.\n\nRetrieved Documents:\n%s\n\nQuestion: %s\n\nAnswer:", contextText, req.Query),
		},
	}

	llmConfig := &LLMConfig{
		Model:       "gpt-4o-mini",
		Temperature: 0.7,
		MaxTokens:   1000,
		TopP:        1.0,
	}
	if req.LLMConfig != nil {
		if req.LLMConfig.Model != "" {
			llmConfig.Model = req.LLMConfig.Model
		}
		if req.LLMConfig.Temperature > 0 {
			llmConfig.Temperature = req.LLMConfig.Temperature
		}
		if req.LLMConfig.MaxTokens > 0 {
			llmConfig.MaxTokens = req.LLMConfig.MaxTokens
		}
		if req.LLMConfig.SystemPrompt != "" {
			messages[0].Content = req.LLMConfig.SystemPrompt
		}
	}

	var answer string
	var promptTokens, completionTokens int

	if s.llm != nil {
		llmResp, err := s.llm.Complete(ctx, messages, llmConfig)
		if err != nil {
			slog.Error("failed to generate answer with LLM", "error", err)
			// Fallback to context summary
			answer = fmt.Sprintf("Based on the retrieved information:\n\n%s", contextText)
			promptTokens = len(contextText) / 4
			completionTokens = len(answer) / 4
		} else {
			answer = llmResp.Content
			promptTokens = llmResp.PromptTokens
			completionTokens = llmResp.CompletionTokens
		}
	} else {
		answer = fmt.Sprintf("Based on the retrieved information:\n\n%s", contextText)
		promptTokens = len(contextText) / 4
		completionTokens = len(answer) / 4
	}

	// Build source references
	sources := make([]*SourceReference, 0, len(searchResp.Results))
	for _, r := range searchResp.Results {
		sources = append(sources, &SourceReference{
			DocumentID:   r.DocumentID,
			DocumentName: r.DocumentName,
			ChunkID:      r.ChunkID,
			Content:      r.Content,
			Score:        r.Score,
		})
	}

	latency := time.Since(startTime).Milliseconds()

	return &QueryResponse{
		Answer:  answer,
		Sources: sources,
		Query:   req.Query,
		Latency: latency,
		TokenUsage: TokenUsage{
			PromptTokens:     promptTokens,
			CompletionTokens: completionTokens,
			TotalTokens:      promptTokens + completionTokens,
		},
	}, nil
}

// buildContext builds context string from search results
func buildContext(results []*SearchResultItem) string {
	var context string
	for i, r := range results {
		context += fmt.Sprintf("[%d] From %s:\n%s\n\n", i+1, r.DocumentName, r.Content)
	}
	return context
}

// buildRAGSystemPrompt builds the system prompt for RAG answer generation
func buildRAGSystemPrompt(config *LLMConfig) string {
	if config != nil && config.SystemPrompt != "" {
		return config.SystemPrompt
	}
	return "You are a helpful assistant that answers questions based on retrieved documents. " +
		"Use only the information from the provided documents. " +
		"If the documents don't contain the answer, say so clearly. " +
		"Cite the document names when referencing specific information."
}

// LiteLLMEmbeddingService calls LiteLLM gateway for BGE-M3 embeddings
type LiteLLMEmbeddingService struct {
	baseURL    string
	apiKey     string
	model      string
	dimensions int
	client     *http.Client
}

// NewLiteLLMEmbeddingService creates a LiteLLM embedding service with BGE-M3 defaults
func NewLiteLLMEmbeddingService() *LiteLLMEmbeddingService {
	baseURL := os.Getenv("LITELLM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://192.168.15.239:4000/v1"
	}
	apiKey := os.Getenv("LITELLM_API_KEY")
	if apiKey == "" {
		apiKey = "sk-49483041aAxa"
	}
	return &LiteLLMEmbeddingService{
		baseURL:    baseURL,
		apiKey:     apiKey,
		model:      "bge-m3",
		dimensions: 1024,
		client:     &http.Client{Timeout: 60 * time.Second},
	}
}

// GenerateEmbedding generates embedding via LiteLLM BGE-M3
func (s *LiteLLMEmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := s.GenerateEmbeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding generated")
	}
	return embeddings[0], nil
}

// GenerateEmbeddings generates embeddings for multiple texts via LiteLLM
func (s *LiteLLMEmbeddingService) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	type liteLLMEmbeddingRequest struct {
		Model          string   `json:"model"`
		Input          []string `json:"input"`
		EncodingFormat string   `json:"encoding_format"`
	}
	type liteLLMEmbeddingResponse struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
			Index     int       `json:"index"`
		} `json:"data"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}

	reqBody := liteLLMEmbeddingRequest{
		Model:          s.model,
		Input:          texts,
		EncodingFormat: "float",
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send embedding request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read embedding response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding API returned status %d: %s", resp.StatusCode, string(body))
	}

	var embedResp liteLLMEmbeddingResponse
	if err := json.Unmarshal(body, &embedResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal embedding response: %w", err)
	}

	if embedResp.Error != nil {
		return nil, fmt.Errorf("embedding API error: %s", embedResp.Error.Message)
	}

	embeddings := make([][]float32, len(texts))
	for _, data := range embedResp.Data {
		if data.Index < len(embeddings) {
			embeddings[data.Index] = data.Embedding
		}
	}
	return embeddings, nil
}

// Dimensions returns embedding dimensions
func (s *LiteLLMEmbeddingService) Dimensions() int {
	return s.dimensions
}

// SimpleEmbeddingService provides simple embedding generation (placeholder)
type SimpleEmbeddingService struct{}

// NewSimpleEmbeddingService creates a simple embedding service
func NewSimpleEmbeddingService() *SimpleEmbeddingService {
	return &SimpleEmbeddingService{}
}

// GenerateEmbedding generates a simple embedding (placeholder implementation)
func (s *SimpleEmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	// This is a placeholder - in production, use a real embedding model
	// e.g., OpenAI text-embedding-3-large, BGE-M3, etc.

	// Generate a deterministic pseudo-random vector based on text hash
	// This is NOT for production use
	vector := make([]float32, 1536) // OpenAI embedding dimension
	hash := hashString(text)

	for i := 0; i < len(vector); i++ {
		vector[i] = float32((hash + uint64(i)*31) % 1000) / 1000.0
	}

	// Normalize
	norm := float32(0)
	for _, v := range vector {
		norm += v * v
	}
	norm = float32(sqrt(float64(norm)))
	if norm > 0 {
		for i := range vector {
			vector[i] /= norm
		}
	}

	return vector, nil
}

// Dimensions returns the embedding dimensions (OpenAI default)
func (s *SimpleEmbeddingService) Dimensions() int {
	return 1536
}

// GenerateEmbeddings generates embeddings for multiple texts
func (s *SimpleEmbeddingService) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	embeddings := make([][]float32, 0, len(texts))
	for _, text := range texts {
		emb, err := s.GenerateEmbedding(ctx, text)
		if err != nil {
			return nil, err
		}
		embeddings = append(embeddings, emb)
	}
	return embeddings, nil
}

// hashString generates a simple hash for a string
func hashString(s string) uint64 {
	h := uint64(5381)
	for _, c := range s {
		h = ((h << 5) + h) + uint64(c)
	}
	return h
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

// Ensure interfaces are implemented
var _ EmbeddingService = (*LiteLLMEmbeddingService)(nil)
var _ EmbeddingService = (*SimpleEmbeddingService)(nil)
