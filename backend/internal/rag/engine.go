// Package rag provides the core RAG (Retrieval-Augmented Generation) engine
//
// The RAG engine orchestrates the complete workflow from document ingestion
// to answer generation. It follows a modular architecture with clear separation
// of concerns:
//
//	Document Ingestion → Text Chunking → Embedding Generation → Vector Storage
//	                                                                    ↓
//	Answer Generation ← Context Assembly ← Prompt Building ← Retrieval
//
// Usage:
//
//	engine, err := rag.NewEngine(rag.Config{
//	    EmbeddingModel: "text-embedding-3-small",
//	    VectorDB:       vectorStore,
//	    LLMProvider:    llmClient,
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer engine.Close()
//
//	// Ingest a document
//	doc, err := engine.Ingest(ctx, &rag.IngestRequest{...})
//
//	// Query with RAG
//	response, err := engine.Query(ctx, &rag.QueryRequest{...})
package rag

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/rag/embed"
	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/ingestion"
	"gaas-platform/backend/internal/rag/retrieval"
	"gaas-platform/backend/internal/rag/types"
)

// Config contains RAG engine configuration
type Config struct {
	// Embedding configuration
	EmbeddingModel      string
	EmbeddingDimensions int
	EmbeddingBatchSize  int

	// Chunking configuration
	ChunkSize      int
	ChunkOverlap   int
	ChunkSeparator string

	// Retrieval configuration
	TopK                int
	SimilarityThreshold float64
	UseHybridSearch     bool
	UseReranking        bool
	RerankTopK          int

	// Generation configuration
	DefaultModel       string
	DefaultTemperature float64
	DefaultMaxTokens   int
	MaxContextLength   int

	// Performance configuration
	EnableMetrics bool
	EnableCache   bool

	// External dependencies
	VectorStore   retrieval.VectorStore
	LLMProvider   generation.LLMProvider
	Embedder      embed.EmbeddingProvider
	Logger        *slog.Logger
}

// DefaultConfig returns default RAG engine configuration
func DefaultConfig() *Config {
	return &Config{
		EmbeddingModel:      "bge-m3",
		EmbeddingDimensions: 1024,
		EmbeddingBatchSize:  100,
		ChunkSize:           1000,
		ChunkOverlap:        200,
		TopK:                10,
		SimilarityThreshold: 0.7,
		UseHybridSearch:     true,
		UseReranking:        true,
		RerankTopK:          5,
		DefaultModel:        "gpt-4",
		DefaultTemperature:  0.7,
		DefaultMaxTokens:    1000,
		MaxContextLength:    4000,
		EnableMetrics:       true,
		EnableCache:         true,
	}
}

// Engine is the core RAG engine that orchestrates the complete RAG workflow
type Engine struct {
	config            *Config
	ingestionPipeline *ingestion.IngestionPipeline
	embedService      *embed.EmbeddingService
	retrievalService  *retrieval.SmartRetrievalService
	generator         *generation.RAGGenerator
	promptManager     *generation.PromptManager
	metrics           *Metrics
	logger            *slog.Logger
	mu                sync.RWMutex
	closed            bool
}

// NewEngine creates a new RAG engine with the given configuration
func NewEngine(config *Config) (*Engine, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if config.Logger == nil {
		config.Logger = slog.Default()
	}

	if config.VectorStore == nil {
		return nil, fmt.Errorf("vector store is required")
	}

	if config.LLMProvider == nil {
		return nil, fmt.Errorf("LLM provider is required")
	}

	// Initialize embedding provider
	var embedProvider embed.EmbeddingProvider
	if config.Embedder != nil {
		embedProvider = config.Embedder
	} else {
		embedProvider = embed.NewOpenAIEmbedder(embed.OpenAIEmbedderConfig{
			Model:      config.EmbeddingModel,
			Dimensions: config.EmbeddingDimensions,
			BatchSize:  config.EmbeddingBatchSize,
		})
	}

	// Initialize embedding service with optional cache
	var cache embed.EmbeddingCache
	if config.EnableCache {
		cache = embed.NewMemoryCache()
	}
	embedService := embed.NewEmbeddingService(embedProvider, cache)

	// Initialize retrieval service
	retrievalConfig := &retrieval.RetrievalConfig{
		TopK:                config.TopK,
		SimilarityThreshold: config.SimilarityThreshold,
		UseHybridSearch:     config.UseHybridSearch,
		UseReranking:        config.UseReranking,
		RerankTopK:          config.RerankTopK,
	}
	retrievalService := retrieval.NewSmartRetrievalService(
		config.VectorStore,
		retrieval.NewCrossEncoderReranker(),
		retrievalConfig,
	)

	// Initialize generator
	generator := generation.NewRAGGenerator(config.LLMProvider)

	// Initialize metrics
	var metrics *Metrics
	if config.EnableMetrics {
		metrics = NewMetrics()
	}

	engine := &Engine{
		config:            config,
		ingestionPipeline: ingestion.NewIngestionPipeline(),
		embedService:      embedService,
		retrievalService:  retrievalService,
		generator:         generator,
		promptManager:     generation.NewPromptManager(),
		metrics:           metrics,
		logger:            config.Logger,
	}

	// Configure chunking strategy
	chunker := ingestion.NewRecursiveChunker()
	engine.ingestionPipeline.SetChunker(chunker)

	config.Logger.Info("RAG engine initialized",
		"embedding_model", config.EmbeddingModel,
		"dimensions", config.EmbeddingDimensions,
	)

	return engine, nil
}

// IngestRequest represents a document ingestion request
type IngestRequest struct {
	KnowledgeBaseID string
	Title           string
	Content         []byte
	Filename        string
	DocType         string
	Metadata        map[string]string
}

// IngestResult represents the result of document ingestion
type IngestResult struct {
	DocumentID string
	ChunkCount int
	Status     string
	Duration   time.Duration
}

// Ingest ingests a document into the RAG system
func (e *Engine) Ingest(ctx context.Context, req *IngestRequest) (*IngestResult, error) {
	start := time.Now()
	e.logger.Info("Starting document ingestion",
		"title", req.Title,
		"knowledge_base", req.KnowledgeBaseID,
	)

	if e.closed {
		return nil, fmt.Errorf("engine is closed")
	}

	// 1. Parse and chunk document
	parsedDoc, err := e.ingestionPipeline.ProcessDocument(ctx, req.Content, req.Filename)
	if err != nil {
		e.recordMetric("ingest_errors", 1)
		return nil, fmt.Errorf("failed to process document: %w", err)
	}

	// 2. Generate embeddings for chunks
	chunkTexts := make([]string, len(parsedDoc.Chunks))
	for i, chunk := range parsedDoc.Chunks {
		chunkTexts[i] = chunk.Content
	}

	embeddings, err := e.embedService.EmbedBatch(ctx, chunkTexts)
	if err != nil {
		e.recordMetric("ingest_errors", 1)
		return nil, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// 3. Store chunks in vector store
	for i, chunk := range parsedDoc.Chunks {
		if i >= len(embeddings) {
			break
		}

		chunkRecord := &types.Chunk{
			ID:              chunk.ID,
			DocumentID:      parsedDoc.ID,
			KnowledgeBaseID: req.KnowledgeBaseID,
			Content:         chunk.Content,
			Position:        chunk.Position,
			TokenCount:      ingestion.TokenCount(chunk.Content),
			Metadata:        types.JSONB(e.mergeMetadata(chunk.Metadata, req.Metadata)),
			CreatedAt:       time.Now(),
		}

		if err := e.retrievalService.StoreChunk(ctx, chunkRecord, embeddings[i]); err != nil {
			e.logger.Error("Failed to store chunk",
				"chunk_id", chunk.ID,
				"error", err,
			)
		}
	}

	duration := time.Since(start)
	e.recordMetric("ingest_duration", float64(duration.Milliseconds()))
	e.recordMetric("chunks_created", float64(len(parsedDoc.Chunks)))

	e.logger.Info("Document ingestion completed",
		"document_id", parsedDoc.ID,
		"chunks", len(parsedDoc.Chunks),
		"duration_ms", duration.Milliseconds(),
	)

	return &IngestResult{
		DocumentID: parsedDoc.ID,
		ChunkCount: len(parsedDoc.Chunks),
		Status:     "completed",
		Duration:   duration,
	}, nil
}

// QueryRequest represents a RAG query request
type QueryRequest struct {
	KnowledgeBaseID string
	Query           string
	TopK            int
	SimilarityThreshold float64
	SystemPrompt    string
	ConversationHistory []generation.Message
	Model           string
	Temperature     float64
	MaxTokens       int
}

// QueryResult represents the result of a RAG query
type QueryResult struct {
	Answer           string
	Sources          []*Source
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	Latency          time.Duration
	RetrievalLatency time.Duration
	GenerationLatency time.Duration
}

// Source represents a source document used in the answer
type Source struct {
	ChunkID       string
	DocumentID    string
	DocumentTitle string
	Content       string
	Score         float64
	Rank          int
}

// Query performs a RAG query and generates an answer
func (e *Engine) Query(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	start := time.Now()
	e.logger.Info("Starting RAG query",
		"query", req.Query,
		"knowledge_base", req.KnowledgeBaseID,
	)

	if e.closed {
		return nil, fmt.Errorf("engine is closed")
	}

	// Set defaults
	if req.TopK == 0 {
		req.TopK = e.config.TopK
	}
	if req.SimilarityThreshold == 0 {
		req.SimilarityThreshold = e.config.SimilarityThreshold
	}
	if req.Model == "" {
		req.Model = e.config.DefaultModel
	}
	if req.Temperature == 0 {
		req.Temperature = e.config.DefaultTemperature
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = e.config.DefaultMaxTokens
	}

	// Step 1: Retrieve relevant chunks
	retrievalStart := time.Now()
	chunks, err := e.retrieve(ctx, req)
	if err != nil {
		e.recordMetric("query_errors", 1)
		return nil, fmt.Errorf("retrieval failed: %w", err)
	}
	retrievalLatency := time.Since(retrievalStart)

	// Step 2: Generate answer
	generationStart := time.Now()
	answer, usage, err := e.generate(ctx, req, chunks)
	if err != nil {
		e.recordMetric("query_errors", 1)
		return nil, fmt.Errorf("generation failed: %w", err)
	}
	generationLatency := time.Since(generationStart)

	totalLatency := time.Since(start)

	// Record metrics
	e.recordMetric("query_duration", float64(totalLatency.Milliseconds()))
	e.recordMetric("retrieval_duration", float64(retrievalLatency.Milliseconds()))
	e.recordMetric("generation_duration", float64(generationLatency.Milliseconds()))
	e.recordMetric("chunks_retrieved", float64(len(chunks)))

	e.logger.Info("RAG query completed",
		"query", req.Query,
		"chunks", len(chunks),
		"total_latency_ms", totalLatency.Milliseconds(),
	)

	return &QueryResult{
		Answer:            answer,
		Sources:           chunks,
		PromptTokens:      usage.PromptTokens,
		CompletionTokens:  usage.CompletionTokens,
		TotalTokens:       usage.TotalTokens,
		Latency:           totalLatency,
		RetrievalLatency:  retrievalLatency,
		GenerationLatency: generationLatency,
	}, nil
}

// retrieve performs the retrieval step
func (e *Engine) retrieve(ctx context.Context, req *QueryRequest) ([]*Source, error) {
	// Generate query embedding
	queryEmbedding, err := e.embedService.Embed(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// Build filters
	filters := map[string]interface{}{
		"knowledge_base_id": req.KnowledgeBaseID,
	}

	// Retrieve chunks
	results, err := e.retrievalService.Retrieve(ctx, queryEmbedding, req.Query, filters)
	if err != nil {
		return nil, err
	}

	// Convert to sources
	sources := make([]*Source, len(results))
	for i, result := range results {
		sources[i] = &Source{
			ChunkID:  result.ChunkID,
			Content:  getStringFromMetadata(result.Metadata, "content"),
			Score:    result.Score,
			Rank:     i + 1,
		}

		if docID := getStringFromMetadata(result.Metadata, "document_id"); docID != "" {
			sources[i].DocumentID = docID
		}
	}

	return sources, nil
}

// generate performs the generation step
func (e *Engine) generate(ctx context.Context, req *QueryRequest, sources []*Source) (string, *TokenUsage, error) {
	// Convert sources to generation sources
	genSources := make([]*generation.Source, len(sources))
	for i, s := range sources {
		genSources[i] = &generation.Source{
			ChunkID:       s.ChunkID,
			DocumentID:    s.DocumentID,
			DocumentTitle: s.DocumentTitle,
			Content:       s.Content,
			Score:         s.Score,
		}
	}

	// Build generation request
	genReq := &generation.GenerateRequest{
		Query:               req.Query,
		Sources:             genSources,
		SystemPrompt:        req.SystemPrompt,
		ConversationHistory: req.ConversationHistory,
		Config: &generation.GenerationConfig{
			Model:       req.Model,
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
		},
	}

	// Generate answer
	resp, err := e.generator.Generate(ctx, genReq)
	if err != nil {
		return "", nil, err
	}

	usage := &TokenUsage{
		PromptTokens:     resp.PromptTokens,
		CompletionTokens: resp.CompletionTokens,
		TotalTokens:      resp.TotalTokens,
	}

	return resp.Answer, usage, nil
}

// SearchRequest represents a search request (retrieval only)
type SearchRequest struct {
	KnowledgeBaseID     string
	Query               string
	TopK                int
	SimilarityThreshold float64
	Filters             map[string]interface{}
}

// SearchResult represents search results
type SearchResult struct {
	Chunks  []*Source
	Total   int
	Latency time.Duration
}

// Search performs semantic search without generation
func (e *Engine) Search(ctx context.Context, req *SearchRequest) (*SearchResult, error) {
	start := time.Now()

	if e.closed {
		return nil, fmt.Errorf("engine is closed")
	}

	// Set defaults
	if req.TopK == 0 {
		req.TopK = e.config.TopK
	}

	// Generate query embedding
	queryEmbedding, err := e.embedService.Embed(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// Build filters
	filters := map[string]interface{}{
		"knowledge_base_id": req.KnowledgeBaseID,
	}
	for k, v := range req.Filters {
		filters[k] = v
	}

	// Retrieve
	results, err := e.retrievalService.Retrieve(ctx, queryEmbedding, req.Query, filters)
	if err != nil {
		return nil, fmt.Errorf("retrieval failed: %w", err)
	}

	// Convert to sources
	sources := make([]*Source, len(results))
	for i, result := range results {
		sources[i] = &Source{
			ChunkID: result.ChunkID,
			Content: getStringFromMetadata(result.Metadata, "content"),
			Score:   result.Score,
			Rank:    i + 1,
		}
	}

	latency := time.Since(start)
	e.recordMetric("search_duration", float64(latency.Milliseconds()))

	return &SearchResult{
		Chunks:  sources,
		Total:   len(sources),
		Latency: latency,
	}, nil
}

// DeleteDocument deletes a document and all its chunks
func (e *Engine) DeleteDocument(ctx context.Context, docID string) error {
	if e.closed {
		return fmt.Errorf("engine is closed")
	}

	e.logger.Info("Deleting document", "document_id", docID)

	// Delete from vector store
	if err := e.retrievalService.DeleteDocument(ctx, docID); err != nil {
		e.logger.Error("Failed to delete from vector store",
			"document_id", docID,
			"error", err,
		)
	}

	return nil
}

// GetStats returns RAG engine statistics
func (e *Engine) GetStats() *EngineStats {
	if e.metrics == nil {
		return &EngineStats{}
	}

	return &EngineStats{
		TotalQueries:      e.metrics.GetCounter("queries"),
		TotalIngestions:   e.metrics.GetCounter("ingestions"),
		AverageQueryTime:  e.metrics.GetAverage("query_duration"),
		AverageIngestTime: e.metrics.GetAverage("ingest_duration"),
	}
}

// EngineStats represents RAG engine statistics
type EngineStats struct {
	TotalQueries      int64
	TotalIngestions   int64
	AverageQueryTime  float64
	AverageIngestTime float64
}

// Close closes the RAG engine and releases resources
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil
	}

	e.closed = true
	e.logger.Info("RAG engine closed")

	return e.retrievalService.Close()
}

// Helper functions

func (e *Engine) recordMetric(name string, value float64) {
	if e.metrics != nil {
		e.metrics.Record(name, value)
	}
}

func (e *Engine) mergeMetadata(maps ...map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

func getStringFromMetadata(metadata map[string]interface{}, key string) string {
	if val, ok := metadata[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// TokenUsage represents token usage statistics
type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}
