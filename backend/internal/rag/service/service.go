// Package service provides RAG business logic
package service

import (
	"context"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/pipeline"
	"gaas-platform/backend/internal/rag/repository"
	"gaas-platform/backend/internal/rag/types"
)

// RAGService defines RAG service interface
type RAGService interface {
	// Document management
	IngestDocument(ctx context.Context, req *types.IngestRequest) (*types.Document, error)
	GetDocument(ctx context.Context, id string) (*types.Document, error)
	DeleteDocument(ctx context.Context, id string) error
	ListDocuments(ctx context.Context, kbID string, page, pageSize int) ([]*types.Document, int64, error)

	// Search
	Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResult, error)

	// Generation with RAG
	Generate(ctx context.Context, req *types.GenerateRequest) (*types.GenerateResponse, error)

	// Stats
	GetStats(ctx context.Context, kbID string) (*types.RAGStats, error)
}

// ragService implements RAGService
type ragService struct {
	pipeline *pipeline.Pipeline
	repo     repository.RAGRepository
	logger   *slog.Logger
}

// NewRAGService creates a new RAG service
func NewRAGService(repo repository.RAGRepository, llmProvider generation.LLMProvider, logger *slog.Logger) (RAGService, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// Create pipeline with default config
	config := pipeline.DefaultPipelineConfig()
	pipe, err := pipeline.NewPipeline(config, repo, llmProvider, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create pipeline: %w", err)
	}

	return &ragService{
		pipeline: pipe,
		repo:     repo,
		logger:   logger,
	}, nil
}

// NewRAGServiceWithConfig creates a new RAG service with custom config
func NewRAGServiceWithConfig(repo repository.RAGRepository, llmProvider generation.LLMProvider, config *pipeline.PipelineConfig, logger *slog.Logger) (RAGService, error) {
	if logger == nil {
		logger = slog.Default()
	}

	pipe, err := pipeline.NewPipeline(config, repo, llmProvider, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create pipeline: %w", err)
	}

	return &ragService{
		pipeline: pipe,
		repo:     repo,
		logger:   logger,
	}, nil
}

// IngestDocument ingests a document into RAG
func (s *ragService) IngestDocument(ctx context.Context, req *types.IngestRequest) (*types.Document, error) {
	return s.pipeline.IngestDocument(ctx, req)
}

// GetDocument gets a document by ID
func (s *ragService) GetDocument(ctx context.Context, id string) (*types.Document, error) {
	return s.pipeline.GetDocument(ctx, id)
}

// DeleteDocument deletes a document
func (s *ragService) DeleteDocument(ctx context.Context, id string) error {
	return s.pipeline.DeleteDocument(ctx, id)
}

// ListDocuments lists documents in a knowledge base
func (s *ragService) ListDocuments(ctx context.Context, kbID string, page, pageSize int) ([]*types.Document, int64, error) {
	return s.pipeline.ListDocuments(ctx, kbID, page, pageSize)
}

// Search performs semantic search
func (s *ragService) Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResult, error) {
	return s.pipeline.Search(ctx, req)
}

// Generate generates answer with RAG
func (s *ragService) Generate(ctx context.Context, req *types.GenerateRequest) (*types.GenerateResponse, error) {
	return s.pipeline.Generate(ctx, req)
}

// GetStats returns RAG statistics for a knowledge base
func (s *ragService) GetStats(ctx context.Context, kbID string) (*types.RAGStats, error) {
	// Get document count
	_, totalDocs, err := s.repo.ListDocuments(ctx, kbID, 1, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to get document count: %w", err)
	}

	// Get pipeline stats
	pipeStats, err := s.pipeline.GetStats(ctx, kbID)
	if err != nil {
		s.logger.Warn("Failed to get pipeline stats", "error", err)
	}

	return &types.RAGStats{
		KnowledgeBaseID:  kbID,
		TotalDocuments:   totalDocs,
		TotalChunks:      pipeStats.TotalChunks,
		EmbeddingModel:   pipeStats.EmbeddingModel,
		EmbeddingDims:    pipeStats.EmbeddingDims,
	}, nil
}

// Close closes the service and releases resources
func (s *ragService) Close() error {
	return s.pipeline.Close()
}

// RAGStats represents RAG system statistics
type RAGStats struct {
	KnowledgeBaseID string `json:"knowledge_base_id"`
	TotalDocuments  int64  `json:"total_documents"`
	TotalChunks     int64  `json:"total_chunks"`
	EmbeddingModel  string `json:"embedding_model"`
	EmbeddingDims   int    `json:"embedding_dims"`
}
