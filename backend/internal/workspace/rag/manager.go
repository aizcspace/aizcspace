// Package rag provides RAG integration for workspace
package rag

import (
	"context"
	"fmt"
	"time"

	ragservice "gaas-platform/backend/internal/rag/service"
	ragtypes "gaas-platform/backend/internal/rag/types"
	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

type Manager struct {
	configRepo repository.RAGConfigRepository
	ragService ragservice.RAGService
}

// NewManager creates a new RAG manager
func NewManager(configRepo repository.RAGConfigRepository, ragService ragservice.RAGService) *Manager {
	return &Manager{
		configRepo: configRepo,
		ragService: ragService,
	}
}

// CreateConfigRequest contains RAG config creation parameters
type CreateConfigRequest struct {
	WorkspaceID    string  `json:"workspace_id" binding:"required"`
	EmbedModel     string  `json:"embed_model" binding:"required"`
	EmbedProvider  string  `json:"embed_provider" binding:"required"`
	ChunkSize      int     `json:"chunk_size" binding:"min=100,max=10000"`
	ChunkOverlap   int     `json:"chunk_overlap" binding:"min=0,max=1000"`
	TopK           int     `json:"top_k" binding:"min=1,max=100"`
	ScoreThreshold float64 `json:"score_threshold" binding:"min=0,max=1"`
}

// CreateConfig creates a new RAG configuration
func (m *Manager) CreateConfig(ctx context.Context, req *CreateConfigRequest) (*types.RAGConfig, error) {
	// Apply defaults
	if req.ChunkSize == 0 {
		req.ChunkSize = 1000
	}
	if req.ChunkOverlap == 0 {
		req.ChunkOverlap = 200
	}
	if req.TopK == 0 {
		req.TopK = 10
	}
	if req.ScoreThreshold == 0 {
		req.ScoreThreshold = 0.7
	}

	config := &types.RAGConfig{
		ID:             generateID("rag"),
		WorkspaceID:    req.WorkspaceID,
		Enabled:        true,
		EmbedModel:     req.EmbedModel,
		EmbedProvider:  req.EmbedProvider,
		ChunkSize:      req.ChunkSize,
		ChunkOverlap:   req.ChunkOverlap,
		TopK:           req.TopK,
		ScoreThreshold: req.ScoreThreshold,
	}

	if err := m.configRepo.Create(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to create RAG config: %w", err)
	}

	return config, nil
}

// GetConfig retrieves RAG configuration for a workspace
func (m *Manager) GetConfig(ctx context.Context, workspaceID string) (*types.RAGConfig, error) {
	return m.configRepo.GetByWorkspace(ctx, workspaceID)
}

// UpdateConfig updates a RAG configuration
func (m *Manager) UpdateConfig(ctx context.Context, id string, updates map[string]interface{}) (*types.RAGConfig, error) {
	config, err := m.configRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get RAG config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("RAG config not found")
	}

	// Apply updates
	if embedModel, ok := updates["embed_model"].(string); ok {
		config.EmbedModel = embedModel
	}
	if embedProvider, ok := updates["embed_provider"].(string); ok {
		config.EmbedProvider = embedProvider
	}
	if chunkSize, ok := updates["chunk_size"].(int); ok {
		config.ChunkSize = chunkSize
	}
	if chunkOverlap, ok := updates["chunk_overlap"].(int); ok {
		config.ChunkOverlap = chunkOverlap
	}
	if topK, ok := updates["top_k"].(int); ok {
		config.TopK = topK
	}
	if scoreThreshold, ok := updates["score_threshold"].(float64); ok {
		config.ScoreThreshold = scoreThreshold
	}
	if enabled, ok := updates["enabled"].(bool); ok {
		config.Enabled = enabled
	}

	if err := m.configRepo.Update(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to update RAG config: %w", err)
	}

	return config, nil
}

// DeleteConfig deletes a RAG configuration
func (m *Manager) DeleteConfig(ctx context.Context, id string) error {
	return m.configRepo.Delete(ctx, id)
}

// CreateCollectionRequest contains collection creation parameters
type CreateCollectionRequest struct {
	RAGConfigID string `json:"rag_config_id" binding:"required"`
	Name        string `json:"name" binding:"required,max=128"`
	Description string `json:"description" binding:"max=512"`
}

// CreateCollection creates a new collection
func (m *Manager) CreateCollection(ctx context.Context, req *CreateCollectionRequest) (*types.Collection, error) {
	collection := &types.Collection{
		ID:          generateID("col"),
		RAGConfigID: req.RAGConfigID,
		Name:        req.Name,
		Description: req.Description,
		Enabled:     true,
	}

	if err := m.configRepo.CreateCollection(ctx, collection); err != nil {
		return nil, fmt.Errorf("failed to create collection: %w", err)
	}

	return collection, nil
}

// GetCollections retrieves all collections for a RAG config
func (m *Manager) GetCollections(ctx context.Context, ragConfigID string) ([]types.Collection, error) {
	return m.configRepo.GetCollections(ctx, ragConfigID)
}

// UpdateCollection updates a collection
func (m *Manager) UpdateCollection(ctx context.Context, collection *types.Collection) error {
	return m.configRepo.UpdateCollection(ctx, collection)
}

// DeleteCollection deletes a collection
func (m *Manager) DeleteCollection(ctx context.Context, id string) error {
	return m.configRepo.DeleteCollection(ctx, id)
}

// SearchRequest contains RAG search parameters
type SearchRequest struct {
	WorkspaceID string   `json:"workspace_id" binding:"required"`
	Query       string   `json:"query" binding:"required"`
	Collections []string `json:"collections"` // specific collections to search
	TopK        int      `json:"top_k"`
	Filters     map[string]interface{} `json:"filters"`
}

// SearchResult represents a RAG search result
type SearchResult struct {
	Content    string  `json:"content"`
	Score      float64 `json:"score"`
	Source     string  `json:"source"`
	ChunkIndex int     `json:"chunk_index"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// SearchResponse represents RAG search response
type SearchResponse struct {
	Results []SearchResult `json:"results"`
	Total   int            `json:"total"`
}

// Search performs RAG search using the configured RAG engine
func (m *Manager) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	// Get RAG config
	config, err := m.configRepo.GetByWorkspace(ctx, req.WorkspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get RAG config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("RAG not configured for this workspace")
	}
	if !config.Enabled {
		return nil, fmt.Errorf("RAG is disabled for this workspace")
	}
	if m.ragService == nil {
		return nil, fmt.Errorf("RAG engine not initialized")
	}

	// Apply config defaults
	topK := req.TopK
	if topK == 0 {
		topK = config.TopK
	}

	// Build collection filter if specified
	filters := req.Filters
	if filters == nil {
		filters = make(map[string]interface{})
	}
	filters["workspace_id"] = req.WorkspaceID

	searchReq := &ragtypes.SearchRequest{
		KnowledgeBaseID:     req.WorkspaceID,
		Query:               req.Query,
		TopK:                topK,
		SimilarityThreshold: config.ScoreThreshold,
		Filters:             filters,
	}

	result, err := m.ragService.Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("RAG search failed: %w", err)
	}

	// Map internal RAG results to workspace RAG response
	results := make([]SearchResult, len(result.Chunks))
	for i, chunk := range result.Chunks {
		results[i] = SearchResult{
			Content:    chunk.Content,
			Score:      chunk.Score,
			Source:     chunk.Source,
			ChunkIndex: chunk.Rank,
			Metadata: map[string]interface{}{
				"chunk_id":       chunk.ChunkID,
				"document_id":    chunk.DocumentID,
				"document_title": chunk.DocumentTitle,
			},
		}
	}

	return &SearchResponse{
		Results: results,
		Total:   result.Total,
	}, nil
}

// IndexDocumentRequest contains document indexing parameters
type IndexDocumentRequest struct {
	WorkspaceID  string                 `json:"workspace_id" binding:"required"`
	CollectionID string                 `json:"collection_id" binding:"required"`
	Content      string                 `json:"content" binding:"required"`
	Source       string                 `json:"source" binding:"required"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// IndexDocument indexes a document into the RAG system
func (m *Manager) IndexDocument(ctx context.Context, req *IndexDocumentRequest) error {
	if m.ragService == nil {
		return fmt.Errorf("RAG engine not initialized")
	}

	collection, err := m.configRepo.GetCollection(ctx, req.CollectionID)
	if err != nil {
		return fmt.Errorf("failed to get collection: %w", err)
	}
	if collection == nil {
		return fmt.Errorf("collection not found")
	}

	// Build metadata from request
	metadata := req.Metadata
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["collection_id"] = req.CollectionID
	metadata["workspace_id"] = req.WorkspaceID

	ingestReq := &ragtypes.IngestRequest{
		KnowledgeBaseID: req.WorkspaceID,
		Title:           req.Source,
		Content:         req.Content,
		Source:          req.Source,
		DocType:         "text",
		Metadata:        metadata,
	}

	_, err = m.ragService.IngestDocument(ctx, ingestReq)
	if err != nil {
		return fmt.Errorf("failed to ingest document: %w", err)
	}

	collection.DocumentCount++
	if err := m.configRepo.UpdateCollection(ctx, collection); err != nil {
		return fmt.Errorf("failed to update collection count: %w", err)
	}

	return nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
