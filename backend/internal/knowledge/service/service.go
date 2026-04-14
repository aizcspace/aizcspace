// Package service provides knowledge base business logic
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gaas-platform/backend/internal/knowledge/domain"
)

// KnowledgeService defines knowledge base service interface
type KnowledgeService interface {
	// Knowledge Base operations
	CreateKnowledgeBase(ctx context.Context, userID string, req *CreateKBRequest) (*domain.KnowledgeBase, error)
	GetKnowledgeBase(ctx context.Context, id string) (*domain.KnowledgeBase, error)
	ListKnowledgeBases(ctx context.Context, userID string, page, limit int) ([]*domain.KnowledgeBase, int64, error)
	UpdateKnowledgeBase(ctx context.Context, id string, req *UpdateKBRequest) (*domain.KnowledgeBase, error)
	DeleteKnowledgeBase(ctx context.Context, id string) error

	// Document operations
	UploadDocument(ctx context.Context, kbID string, req *UploadDocRequest, data []byte) (*domain.Document, error)
	GetDocument(ctx context.Context, id string) (*domain.Document, error)
	ListDocuments(ctx context.Context, kbID string, page, limit int) ([]*domain.Document, int64, error)
	DeleteDocument(ctx context.Context, id string) error

	// Search operations
	Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error)
}

// CreateKBRequest represents create knowledge base request
type CreateKBRequest struct {
	Name        string         `json:"name" binding:"required,max=100"`
	Description string         `json:"description" binding:"max=500"`
	ProjectID   *string        `json:"project_id,omitempty"`
	Config      *domain.KBConfig `json:"config,omitempty"`
}

// UpdateKBRequest represents update knowledge base request
type UpdateKBRequest struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Status      *domain.KBStatus `json:"status,omitempty"`
	Config      *domain.KBConfig `json:"config,omitempty"`
}

// UploadDocRequest represents upload document request
type UploadDocRequest struct {
	Name        string            `json:"name" binding:"required,max=200"`
	Type        domain.DocType    `json:"type" binding:"required"`
	ContentType string            `json:"content_type"`
	Size        int64             `json:"size"`
	Metadata    domain.DocMetadata `json:"metadata,omitempty"`
}

// SearchRequest represents search request
type SearchRequest struct {
	KnowledgeBaseID string                 `json:"knowledge_base_id" binding:"required"`
	Query           string                 `json:"query" binding:"required,max=1000"`
	TopK            int                    `json:"top_k,omitempty"`
	SimilarityThreshold float64            `json:"similarity_threshold,omitempty"`
	Rerank          bool                   `json:"rerank,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// SearchResponse represents search response
type SearchResponse struct {
	Results []*SearchResultItem `json:"results"`
	Total   int                 `json:"total"`
	Query   string              `json:"query"`
	Latency int64               `json:"latency_ms"`
}

// SearchResultItem represents a search result item
type SearchResultItem struct {
	ChunkID      string           `json:"chunk_id"`
	DocumentID   string           `json:"document_id"`
	DocumentName string           `json:"document_name"`
	Content      string           `json:"content"`
	Score        float64          `json:"score"`
	RerankScore  float64          `json:"rerank_score,omitempty"`
	Position     int              `json:"position"`
	Metadata     domain.ChunkMeta `json:"metadata"`
}

// knowledgeService implements KnowledgeService
type knowledgeService struct {
	kbRepo      domain.KnowledgeBaseRepository
	docRepo     domain.DocumentRepository
	chunkRepo   domain.ChunkRepository
	fileStore   domain.FileStore
	vectorStore domain.VectorStore
	embedding   EmbeddingService
}

// NewKnowledgeService creates a new knowledge service
func NewKnowledgeService(
	kbRepo domain.KnowledgeBaseRepository,
	docRepo domain.DocumentRepository,
	chunkRepo domain.ChunkRepository,
	fileStore domain.FileStore,
	vectorStore domain.VectorStore,
	embedding EmbeddingService,
) KnowledgeService {
	if embedding == nil {
		embedding = NewSimpleEmbeddingService()
	}
	return &knowledgeService{
		kbRepo:      kbRepo,
		docRepo:     docRepo,
		chunkRepo:   chunkRepo,
		fileStore:   fileStore,
		vectorStore: vectorStore,
		embedding:   embedding,
	}
}

// CreateKnowledgeBase creates a new knowledge base
func (s *knowledgeService) CreateKnowledgeBase(ctx context.Context, userID string, req *CreateKBRequest) (*domain.KnowledgeBase, error) {
	config := domain.DefaultKBConfig()
	if req.Config != nil {
		config = *req.Config
	}

	kb := &domain.KnowledgeBase{
		Name:        req.Name,
		Description: req.Description,
		UserID:      userID,
		ProjectID:   req.ProjectID,
		Status:      domain.KBStatusActive,
		Config:      config,
		Stats: domain.KBStats{
			DocumentCount: 0,
			ChunkCount:    0,
			TotalTokens:   0,
			StorageSize:   0,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.kbRepo.Create(ctx, kb); err != nil {
		slog.Error("failed to create knowledge base", "error", err, "name", req.Name)
		return nil, fmt.Errorf("failed to create knowledge base: %w", err)
	}

	// Create vector collection for this knowledge base
	if err := s.vectorStore.CreateCollection(ctx, kb.ID, s.embedding.Dimensions()); err != nil {
		slog.Error("failed to create vector collection", "error", err, "kb_id", kb.ID)
		// Continue - the KB is created, we can handle vector store separately
	}

	slog.Info("knowledge base created", "id", kb.ID, "name", kb.Name, "user_id", userID)
	return kb, nil
}

// GetKnowledgeBase gets a knowledge base by ID
func (s *knowledgeService) GetKnowledgeBase(ctx context.Context, id string) (*domain.KnowledgeBase, error) {
	kb, err := s.kbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return kb, nil
}

// ListKnowledgeBases lists knowledge bases for a user
func (s *knowledgeService) ListKnowledgeBases(ctx context.Context, userID string, page, limit int) ([]*domain.KnowledgeBase, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.kbRepo.GetByUserID(ctx, userID, page, limit)
}

// Namespace represents a knowledge namespace for v2 API
type Namespace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListNamespaces returns knowledge bases as namespaces for v2 API
func (s *knowledgeService) ListNamespaces(ctx context.Context, userID string) ([]*Namespace, error) {
	kbs, _, err := s.kbRepo.GetByUserID(ctx, userID, 1, 100)
	if err != nil {
		return nil, err
	}

	namespaces := make([]*Namespace, len(kbs))
	for i, kb := range kbs {
		namespaces[i] = &Namespace{
			ID:   kb.ID,
			Name: kb.Name,
		}
	}

	return namespaces, nil
}

// UpdateKnowledgeBase updates a knowledge base
func (s *knowledgeService) UpdateKnowledgeBase(ctx context.Context, id string, req *UpdateKBRequest) (*domain.KnowledgeBase, error) {
	kb, err := s.kbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		kb.Name = *req.Name
	}
	if req.Description != nil {
		kb.Description = *req.Description
	}
	if req.Status != nil {
		kb.Status = *req.Status
	}
	if req.Config != nil {
		kb.Config = *req.Config
	}

	kb.UpdatedAt = time.Now()

	if err := s.kbRepo.Update(ctx, kb); err != nil {
		slog.Error("failed to update knowledge base", "error", err, "id", id)
		return nil, fmt.Errorf("failed to update knowledge base: %w", err)
	}

	slog.Info("knowledge base updated", "id", id)
	return kb, nil
}

// DeleteKnowledgeBase deletes a knowledge base and all its documents
func (s *knowledgeService) DeleteKnowledgeBase(ctx context.Context, id string) error {
	// Delete all chunks
	if err := s.chunkRepo.DeleteByKnowledgeBaseID(ctx, id); err != nil {
		slog.Error("failed to delete chunks", "error", err, "kb_id", id)
		// Continue to delete other data
	}

	// Delete all documents
	if err := s.docRepo.DeleteByKnowledgeBaseID(ctx, id); err != nil {
		slog.Error("failed to delete documents", "error", err, "kb_id", id)
		// Continue
	}

	// Delete vector collection
	if err := s.vectorStore.DeleteCollection(ctx, id); err != nil {
		slog.Error("failed to delete vector collection", "error", err, "kb_id", id)
		// Continue
	}

	// Delete knowledge base
	if err := s.kbRepo.Delete(ctx, id); err != nil {
		slog.Error("failed to delete knowledge base", "error", err, "id", id)
		return fmt.Errorf("failed to delete knowledge base: %w", err)
	}

	slog.Info("knowledge base deleted", "id", id)
	return nil
}

// UploadDocument uploads and processes a document
func (s *knowledgeService) UploadDocument(ctx context.Context, kbID string, req *UploadDocRequest, data []byte) (*domain.Document, error) {
	// Verify knowledge base exists
	_, err := s.kbRepo.GetByID(ctx, kbID)
	if err != nil {
		return nil, fmt.Errorf("knowledge base not found: %w", err)
	}

	// Generate storage key
	storageKey := fmt.Sprintf("knowledge/%s/%s_%d%s", kbID, generateID(), time.Now().Unix(), getExtension(req.Name))

	// Upload to file store
	if err := s.fileStore.Upload(ctx, storageKey, data, req.ContentType); err != nil {
		slog.Error("failed to upload file", "error", err, "kb_id", kbID)
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	doc := &domain.Document{
		KnowledgeBaseID: kbID,
		Name:            req.Name,
		Type:            req.Type,
		Status:          domain.DocStatusPending,
		StorageKey:      storageKey,
		Size:            req.Size,
		ContentType:     req.ContentType,
		Metadata:        req.Metadata,
		ChunkCount:      0,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.docRepo.Create(ctx, doc); err != nil {
		slog.Error("failed to create document record", "error", err, "kb_id", kbID)
		// Try to delete uploaded file
		s.fileStore.Delete(ctx, storageKey)
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	slog.Info("document uploaded", "id", doc.ID, "kb_id", kbID, "name", doc.Name)
	return doc, nil
}

// GetDocument gets a document by ID
func (s *knowledgeService) GetDocument(ctx context.Context, id string) (*domain.Document, error) {
	return s.docRepo.GetByID(ctx, id)
}

// ListDocuments lists documents in a knowledge base
func (s *knowledgeService) ListDocuments(ctx context.Context, kbID string, page, limit int) ([]*domain.Document, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.docRepo.GetByKnowledgeBaseID(ctx, kbID, page, limit)
}

// DeleteDocument deletes a document
func (s *knowledgeService) DeleteDocument(ctx context.Context, id string) error {
	doc, err := s.docRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete chunks
	if err := s.chunkRepo.DeleteByDocumentID(ctx, id); err != nil {
		slog.Error("failed to delete chunks", "error", err, "doc_id", id)
	}

	// Delete from vector store
	if err := s.vectorStore.DeleteDocument(ctx, doc.KnowledgeBaseID, id); err != nil {
		slog.Error("failed to delete vectors", "error", err, "doc_id", id)
	}

	// Delete file from storage
	if err := s.fileStore.Delete(ctx, doc.StorageKey); err != nil {
		slog.Error("failed to delete file", "error", err, "storage_key", doc.StorageKey)
	}

	// Delete document record
	if err := s.docRepo.Delete(ctx, id); err != nil {
		slog.Error("failed to delete document", "error", err, "id", id)
		return err
	}

	slog.Info("document deleted", "id", id)
	return nil
}

// Search performs semantic search in a knowledge base
func (s *knowledgeService) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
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

	// Fetch chunk details and build results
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

	slog.Info("search completed", "kb_id", req.KnowledgeBaseID, "query", req.Query, "results", len(results), "latency_ms", latency)
	return response, nil
}

// Helper functions

func generateID() string {
	// Simple ID generation - in production use UUID
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func getExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return "." + parts[len(parts)-1]
	}
	return ""
}

// Ensure knowledgeService implements KnowledgeService
var _ KnowledgeService = (*knowledgeService)(nil)

// JSONB support for GORM
type JSONB map[string]interface{}

func (j JSONB) Value() (interface{}, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSONB: %v", value)
	}
	return json.Unmarshal(bytes, j)
}
