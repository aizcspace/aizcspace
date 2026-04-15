// Package pipeline provides the RAG pipeline orchestration
package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/rag/embed"
	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/ingestion"
	"gaas-platform/backend/internal/rag/repository"
	"gaas-platform/backend/internal/rag/retrieval"
	"gaas-platform/backend/internal/rag/types"
)

// Pipeline orchestrates the RAG workflow
type Pipeline struct {
	ingestionPipeline *ingestion.IngestionPipeline
	embedService      *embed.EmbeddingService
	retrievalService  *retrieval.SmartRetrievalService
	generator         *generation.RAGGenerator
	repo              repository.RAGRepository
	logger            *slog.Logger
}

// PipelineConfig contains pipeline configuration
type PipelineConfig struct {
	EmbedderConfig      embed.OpenAIEmbedderConfig
	RetrievalConfig     *retrieval.RetrievalConfig
	GenerationConfig    *generation.GenerationConfig
	UseBifrost          bool
	BifrostURL          string
	Embedder            embed.EmbeddingProvider
}

// DefaultPipelineConfig returns default pipeline configuration
func DefaultPipelineConfig() *PipelineConfig {
	return &PipelineConfig{
		EmbedderConfig: embed.OpenAIEmbedderConfig{
			Model:      "text-embedding-3-small",
			Dimensions: 1536,
			BatchSize:  100,
		},
		RetrievalConfig:  retrieval.DefaultRetrievalConfig(),
		GenerationConfig: generation.DefaultGenerationConfig(),
		UseBifrost:       false,
	}
}

// NewPipeline creates a new RAG pipeline
func NewPipeline(config *PipelineConfig, repo repository.RAGRepository, llmProvider generation.LLMProvider, logger *slog.Logger) (*Pipeline, error) {
	if config == nil {
		config = DefaultPipelineConfig()
	}

	if logger == nil {
		logger = slog.Default()
	}

	// Initialize embedding provider
	var embedProvider embed.EmbeddingProvider
	if config.Embedder != nil {
		embedProvider = config.Embedder
	} else if config.UseBifrost && config.BifrostURL != "" {
		embedProvider = embed.NewBifrostEmbedder(embed.BifrostEmbedderConfig{
			BaseURL:    config.BifrostURL,
			Model:      config.EmbedderConfig.Model,
			Dimensions: config.EmbedderConfig.Dimensions,
		})
	} else {
		embedProvider = embed.NewOpenAIEmbedder(config.EmbedderConfig)
	}

	// Initialize embedding service with cache
	cache := embed.NewMemoryCache()
	embedService := embed.NewEmbeddingService(embedProvider, cache)

	// Initialize vector store (in-memory for now, can be replaced with PGVector)
	vectorStore := retrieval.NewInMemoryVectorStore()

	// Initialize retrieval service
	retrievalService := retrieval.NewSmartRetrievalService(
		vectorStore,
		retrieval.NewCrossEncoderReranker(),
		config.RetrievalConfig,
	)

	// Initialize generator
	generator := generation.NewRAGGenerator(llmProvider)

	return &Pipeline{
		ingestionPipeline: ingestion.NewIngestionPipeline(),
		embedService:      embedService,
		retrievalService:  retrievalService,
		generator:         generator,
		repo:              repo,
		logger:            logger,
	}, nil
}

// IngestDocument ingests a document into the RAG system
func (p *Pipeline) IngestDocument(ctx context.Context, req *types.IngestRequest) (*types.Document, error) {
	start := time.Now()
	p.logger.Info("Starting document ingestion", "title", req.Title)

	// 1. Create document record
	doc := &types.Document{
		ID:              generateID(),
		KnowledgeBaseID: req.KnowledgeBaseID,
		Title:           req.Title,
		Content:         req.Content,
		Source:          req.Source,
		DocType:         req.DocType,
		Metadata:        types.JSONB(req.Metadata),
		Status:          "processing",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := p.repo.CreateDocument(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// 2. Process document asynchronously
	go p.processDocumentAsync(doc)

	p.logger.Info("Document ingestion started",
		"doc_id", doc.ID,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return doc, nil
}

// processDocumentAsync processes the document in the background
func (p *Pipeline) processDocumentAsync(doc *types.Document) {
	ctx := context.Background()

	// 1. Parse and chunk document
	parsedDoc, err := p.ingestionPipeline.ProcessDocument(ctx, []byte(doc.Content), doc.Source)
	if err != nil {
		p.logger.Error("Failed to process document", "doc_id", doc.ID, "error", err)
		p.updateDocumentStatus(ctx, doc.ID, "error", 0)
		return
	}

	// 2. Generate embeddings for chunks
	chunkTexts := make([]string, len(parsedDoc.Chunks))
	for i, chunk := range parsedDoc.Chunks {
		chunkTexts[i] = chunk.Content
	}

	embeddings, err := p.embedService.EmbedBatch(ctx, chunkTexts)
	if err != nil {
		p.logger.Error("Failed to generate embeddings", "doc_id", doc.ID, "error", err)
		p.updateDocumentStatus(ctx, doc.ID, "error", 0)
		return
	}

	// 3. Save chunks to database and vector store
	for i, chunk := range parsedDoc.Chunks {
		// Create chunk record
		chunkRecord := &types.Chunk{
			ID:              chunk.ID,
			DocumentID:      doc.ID,
			KnowledgeBaseID: doc.KnowledgeBaseID,
			Content:         chunk.Content,
			Position:        chunk.Position,
			TokenCount:      ingestion.TokenCount(chunk.Content),
			Metadata:        types.JSONB(toInterfaceMap(chunk.Metadata)),
			CreatedAt:       time.Now(),
		}

		if i < len(embeddings) {
			chunkRecord.Embedding = embeddings[i]
		}

		if err := p.repo.CreateChunk(ctx, chunkRecord); err != nil {
			p.logger.Error("Failed to create chunk", "chunk_id", chunk.ID, "error", err)
			continue
		}

		// Store in vector store
		if i < len(embeddings) {
			if err := p.retrievalService.StoreChunk(ctx, chunkRecord, embeddings[i]); err != nil {
				p.logger.Error("Failed to store chunk in vector store", "chunk_id", chunk.ID, "error", err)
			}
		}
	}

	// 4. Update document status
	p.updateDocumentStatus(ctx, doc.ID, "completed", len(parsedDoc.Chunks))

	p.logger.Info("Document processing completed",
		"doc_id", doc.ID,
		"chunks", len(parsedDoc.Chunks),
	)
}

// updateDocumentStatus updates document status
func (p *Pipeline) updateDocumentStatus(ctx context.Context, docID, status string, chunkCount int) {
	doc, err := p.repo.GetDocument(ctx, docID)
	if err != nil {
		p.logger.Error("Failed to get document for status update", "doc_id", docID, "error", err)
		return
	}

	doc.Status = status
	doc.ChunkCount = chunkCount
	doc.UpdatedAt = time.Now()

	if err := p.repo.UpdateDocument(ctx, doc); err != nil {
		p.logger.Error("Failed to update document status", "doc_id", docID, "error", err)
	}
}

// Search performs semantic search
func (p *Pipeline) Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResult, error) {
	start := time.Now()
	p.logger.Info("Starting search", "query", req.Query)

	// 1. Generate query embedding
	queryEmbedding, err := p.embedService.Embed(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 2. Set default topK
	topK := req.TopK
	if topK == 0 {
		topK = 10
	}

	// 3. Build filters
	filters := map[string]interface{}{
		"knowledge_base_id": req.KnowledgeBaseID,
	}
	for k, v := range req.Filters {
		filters[k] = v
	}

	// 4. Retrieve relevant chunks
	results, err := p.retrievalService.Retrieve(ctx, queryEmbedding, req.Query, filters)
	if err != nil {
		return nil, fmt.Errorf("retrieval failed: %w", err)
	}

	// 5. Build search results
	chunkResults := make([]*types.ChunkResult, len(results))
	for i, result := range results {
		chunkResults[i] = &types.ChunkResult{
			ChunkID: result.ChunkID,
			Content: getStringFromMetadata(result.Metadata, "content"),
			Score:   result.Score,
			Rank:    i + 1,
		}

		// Get document info
		if docID := getStringFromMetadata(result.Metadata, "document_id"); docID != "" {
			chunkResults[i].DocumentID = docID
			doc, _ := p.repo.GetDocument(ctx, docID)
			if doc != nil {
				chunkResults[i].DocumentTitle = doc.Title
				chunkResults[i].Source = doc.Source
			}
		}
	}

	latency := time.Since(start).Milliseconds()
	p.logger.Info("Search completed",
		"query", req.Query,
		"results", len(chunkResults),
		"latency_ms", latency,
	)

	return &types.SearchResult{
		Chunks:  chunkResults,
		Total:   len(chunkResults),
		Query:   req.Query,
		Latency: latency,
	}, nil
}

// Generate generates an answer with RAG
func (p *Pipeline) Generate(ctx context.Context, req *types.GenerateRequest) (*types.GenerateResponse, error) {
	start := time.Now()
	p.logger.Info("Starting RAG generation", "query", req.Query)

	// 1. Search for relevant chunks
	searchReq := &types.SearchRequest{
		KnowledgeBaseID:     req.KnowledgeBaseID,
		Query:               req.Query,
		TopK:                req.TopK,
		SimilarityThreshold: 0.7,
	}

	searchResult, err := p.Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// 2. Convert chunks to sources
	sources := make([]*generation.Source, len(searchResult.Chunks))
	for i, chunk := range searchResult.Chunks {
		sources[i] = &generation.Source{
			ChunkID:       chunk.ChunkID,
			DocumentID:    chunk.DocumentID,
			DocumentTitle: chunk.DocumentTitle,
			Content:       chunk.Content,
			Score:         chunk.Score,
		}
	}

	// 3. Generate answer
	genReq := &generation.GenerateRequest{
		Query:        req.Query,
		Sources:      sources,
		SystemPrompt: req.SystemPrompt,
		Config: &generation.GenerationConfig{
			Model:       req.Model,
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
		},
	}

	genResp, err := p.generator.Generate(ctx, genReq)
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	latency := time.Since(start).Milliseconds()
	p.logger.Info("RAG generation completed",
		"query", req.Query,
		"sources", len(sources),
		"latency_ms", latency,
	)

	// 4. Convert to response type
	chunkSources := make([]*types.ChunkResult, len(genResp.Sources))
	for i, source := range genResp.Sources {
		chunkSources[i] = &types.ChunkResult{
			ChunkID:       source.ChunkID,
			DocumentID:    source.DocumentID,
			DocumentTitle: source.DocumentTitle,
			Content:       source.Content,
			Score:         source.Score,
			Rank:          i + 1,
		}
	}

	return &types.GenerateResponse{
		Answer:  genResp.Answer,
		Sources: chunkSources,
		Usage: types.TokenUsage{
			PromptTokens:     genResp.PromptTokens,
			CompletionTokens: genResp.CompletionTokens,
			TotalTokens:      genResp.TotalTokens,
		},
		Latency: latency,
	}, nil
}

// DeleteDocument deletes a document and its associated data
func (p *Pipeline) DeleteDocument(ctx context.Context, docID string) error {
	p.logger.Info("Deleting document", "doc_id", docID)

	// 1. Delete from vector store
	if err := p.retrievalService.DeleteDocument(ctx, docID); err != nil {
		p.logger.Error("Failed to delete from vector store", "doc_id", docID, "error", err)
		// Continue with database deletion
	}

	// 2. Delete chunks from database
	if err := p.repo.DeleteChunksByDocument(ctx, docID); err != nil {
		return fmt.Errorf("failed to delete chunks: %w", err)
	}

	// 3. Delete document from database
	if err := p.repo.DeleteDocument(ctx, docID); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	p.logger.Info("Document deleted", "doc_id", docID)
	return nil
}

// GetDocument retrieves a document by ID
func (p *Pipeline) GetDocument(ctx context.Context, docID string) (*types.Document, error) {
	return p.repo.GetDocument(ctx, docID)
}

// ListDocuments lists documents in a knowledge base
func (p *Pipeline) ListDocuments(ctx context.Context, kbID string, page, pageSize int) ([]*types.Document, int64, error) {
	return p.repo.ListDocuments(ctx, kbID, page, pageSize)
}

// Close closes the pipeline and releases resources
func (p *Pipeline) Close() error {
	return p.retrievalService.Close()
}

// Helper functions

func generateID() string {
	// Simple ID generation - in production use proper UUID
	return fmt.Sprintf("doc_%d", time.Now().UnixNano())
}

func getStringFromMetadata(metadata map[string]interface{}, key string) string {
	if val, ok := metadata[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// PipelineStats provides statistics about the pipeline
type PipelineStats struct {
	TotalDocuments int64
	TotalChunks    int64
	EmbeddingModel string
	EmbeddingDims  int
}

// Helper function to convert map[string]string to map[string]interface{}
func toInterfaceMap(m map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		result[k] = v
	}
	return result
}

// GetStats returns pipeline statistics
func (p *Pipeline) GetStats(ctx context.Context, kbID string) (*PipelineStats, error) {
	_, totalDocs, err := p.repo.ListDocuments(ctx, kbID, 1, 1)
	if err != nil {
		return nil, err
	}

	// Count total documents and chunks
	var totalChunks int64

	// This is a simplified implementation
	// In production, use aggregate queries
	_, _, err = p.repo.ListDocuments(ctx, kbID, 1, 1000000)
	if err != nil {
		return nil, err
	}

	return &PipelineStats{
		TotalDocuments: totalDocs,
		TotalChunks:    totalChunks,
		EmbeddingModel: p.embedService.Model(),
		EmbeddingDims:  p.embedService.Dimensions(),
	}, nil
}
