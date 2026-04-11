// Package service provides knowledge base service with Weaviate vector database
package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/auth"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/filters"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/graphql"
	"github.com/weaviate/weaviate/entities/models"
)

// WeaviateClient wraps Weaviate client for knowledge base operations
type WeaviateClient struct {
	client    *weaviate.Client
	className string
}

// NewWeaviateClient creates a new Weaviate client
func NewWeaviateClient(scheme, host string) (*WeaviateClient, error) {
	cfg := weaviate.Config{
		Host:   host,
		Scheme: scheme,
	}

	// Add API key if configured
	apiKey := getEnv("WEAVIATE_API_KEY", "")
	if apiKey != "" {
		cfg.AuthConfig = auth.ApiKey{Value: apiKey}
	}

	client, err := weaviate.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create weaviate client: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	live, err := client.Misc().LiveChecker().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("weaviate connection failed: %w", err)
	}
	if !live {
		return nil, fmt.Errorf("weaviate is not live")
	}

	wc := &WeaviateClient{
		client:    client,
		className: "KnowledgeChunk",
	}

	// Ensure schema exists
	if err := wc.ensureSchema(ctx); err != nil {
		return nil, fmt.Errorf("failed to ensure schema: %w", err)
	}

	return wc, nil
}

// ensureSchema creates the KnowledgeChunk class if it doesn't exist
func (w *WeaviateClient) ensureSchema(ctx context.Context) error {
	exists, err := w.client.Schema().ClassExistenceChecker().WithClassName(w.className).Do(ctx)
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	// Create class
	class := &models.Class{
		Class:      w.className,
		Vectorizer: "none", // We provide our own vectors
		Properties: []*models.Property{
			{
				Name:     "content",
				DataType: []string{"text"},
			},
			{
				Name:     "knowledge_base_id",
				DataType: []string{"text"},
			},
			{
				Name:     "document_id",
				DataType: []string{"text"},
			},
			{
				Name:     "chunk_id",
				DataType: []string{"text"},
			},
			{
				Name:     "user_id",
				DataType: []string{"text"},
			},
			{
				Name:     "metadata",
				DataType: []string{"text"},
			},
		},
	}

	return w.client.Schema().ClassCreator().WithClass(class).Do(ctx)
}

// StoreChunk stores a chunk with its vector in Weaviate
func (w *WeaviateClient) StoreChunk(ctx context.Context, chunk *ChunkVector) error {
	properties := map[string]interface{}{
		"content":           chunk.Content,
		"knowledge_base_id": chunk.KnowledgeBaseID,
		"document_id":       chunk.DocumentID,
		"chunk_id":          chunk.ChunkID,
		"user_id":           chunk.UserID,
		"metadata":          chunk.Metadata,
	}

	_, err := w.client.Data().Creator().
		WithClassName(w.className).
		WithProperties(properties).
		WithVector(chunk.Vector).
		Do(ctx)

	return err
}

// StoreChunks stores multiple chunks in batch
func (w *WeaviateClient) StoreChunks(ctx context.Context, chunks []*ChunkVector) error {
	objects := make([]*models.Object, len(chunks))
	for i, chunk := range chunks {
		objects[i] = &models.Object{
			Class: w.className,
			Properties: map[string]interface{}{
				"content":           chunk.Content,
				"knowledge_base_id": chunk.KnowledgeBaseID,
				"document_id":       chunk.DocumentID,
				"chunk_id":          chunk.ChunkID,
				"user_id":           chunk.UserID,
				"metadata":          chunk.Metadata,
			},
			Vector: chunk.Vector,
		}
	}

	response, err := w.client.Batch().ObjectsBatcher().WithObjects(objects...).Do(ctx)
	if err != nil {
		return err
	}

	// Check for errors
	for _, res := range response {
		if res.Result != nil && res.Result.Errors != nil {
			return fmt.Errorf("batch insert error: %v", res.Result.Errors)
		}
	}

	return nil
}

// Search performs vector similarity search
func (w *WeaviateClient) Search(ctx context.Context, knowledgeBaseID string, vector []float32, topK int) ([]*SearchResult, error) {
	// Build filter for knowledge base
	whereFilter := filters.Where().
		WithPath([]string{"knowledge_base_id"}).
		WithOperator(filters.Equal).
		WithValueString(knowledgeBaseID)

	fields := []graphql.Field{
		{Name: "content"},
		{Name: "document_id"},
		{Name: "chunk_id"},
		{Name: "metadata"},
		{Name: "_additional", Fields: []graphql.Field{
			{Name: "distance"},
			{Name: "id"},
		}},
	}

	result, err := w.client.GraphQL().Get().
		WithClassName(w.className).
		WithFields(fields...).
		WithNearVector(w.client.GraphQL().NearVectorArgBuilder().
			WithVector(vector).
			WithDistance(0.7)).
		WithWhere(whereFilter).
		WithLimit(topK).
		Do(ctx)

	if err != nil {
		return nil, err
	}

	return w.parseSearchResults(result)
}

// SearchWithFilter performs vector search with additional filters
func (w *WeaviateClient) SearchWithFilter(ctx context.Context, knowledgeBaseID string, vector []float32, documentIDs []string, topK int) ([]*SearchResult, error) {
	// Build filters
	var filtersBuilder *filters.WhereBuilder

	// Knowledge base filter
	kbFilter := filters.Where().
		WithPath([]string{"knowledge_base_id"}).
		WithOperator(filters.Equal).
		WithValueString(knowledgeBaseID)

	filtersBuilder = kbFilter

	// Document ID filter if provided
	if len(documentIDs) > 0 {
		docFilters := make([]*filters.WhereBuilder, len(documentIDs))
		for i, docID := range documentIDs {
			docFilters[i] = filters.Where().
				WithPath([]string{"document_id"}).
				WithOperator(filters.Equal).
				WithValueString(docID)
		}

		docOrFilter := filters.Where().
			WithOperator(filters.Or).
			WithOperands(docFilters)

		filtersBuilder = filters.Where().
			WithOperator(filters.And).
			WithOperands([]*filters.WhereBuilder{kbFilter, docOrFilter})
	}

	fields := []graphql.Field{
		{Name: "content"},
		{Name: "document_id"},
		{Name: "chunk_id"},
		{Name: "metadata"},
		{Name: "_additional", Fields: []graphql.Field{
			{Name: "distance"},
			{Name: "id"},
		}},
	}

	result, err := w.client.GraphQL().Get().
		WithClassName(w.className).
		WithFields(fields...).
		WithNearVector(w.client.GraphQL().NearVectorArgBuilder().
			WithVector(vector).
			WithDistance(0.7)).
		WithWhere(filtersBuilder).
		WithLimit(topK).
		Do(ctx)

	if err != nil {
		return nil, err
	}

	return w.parseSearchResults(result)
}

// DeleteByKnowledgeBase deletes all chunks for a knowledge base
func (w *WeaviateClient) DeleteByKnowledgeBase(ctx context.Context, knowledgeBaseID string) error {
	where := filters.Where().
		WithPath([]string{"knowledge_base_id"}).
		WithOperator(filters.Equal).
		WithValueString(knowledgeBaseID)

	_, err := w.client.Batch().ObjectsBatchDeleter().
		WithClassName(w.className).
		WithWhere(where).
		Do(ctx)
	return err
}

// DeleteByDocument deletes all chunks for a document
func (w *WeaviateClient) DeleteByDocument(ctx context.Context, documentID string) error {
	where := filters.Where().
		WithPath([]string{"document_id"}).
		WithOperator(filters.Equal).
		WithValueString(documentID)

	_, err := w.client.Batch().ObjectsBatchDeleter().
		WithClassName(w.className).
		WithWhere(where).
		Do(ctx)
	return err
}

// parseSearchResults parses Weaviate search results
func (w *WeaviateClient) parseSearchResults(result *models.GraphQLResponse) ([]*SearchResult, error) {
	if result.Errors != nil {
		return nil, fmt.Errorf("graphql errors: %v", result.Errors)
	}

	data, ok := result.Data["Get"].(map[string]interface{})
	if !ok {
		return nil, nil
	}

	chunks, ok := data[w.className].([]interface{})
	if !ok || len(chunks) == 0 {
		return nil, nil
	}

	results := make([]*SearchResult, 0, len(chunks))
	for _, chunk := range chunks {
		chunkMap, ok := chunk.(map[string]interface{})
		if !ok {
			continue
		}

		additional, _ := chunkMap["_additional"].(map[string]interface{})
		distance, _ := additional["distance"].(float64)
		weaviateID, _ := additional["id"].(string)

		// Convert distance to similarity score (1 - distance)
		score := 1.0 - distance

		results = append(results, &SearchResult{
			Content:    getString(chunkMap, "content"),
			DocumentID: getString(chunkMap, "document_id"),
			ChunkID:    getString(chunkMap, "chunk_id"),
			WeaviateID: weaviateID,
			Score:      score,
			Metadata:   chunkMap["metadata"],
		})
	}

	return results, nil
}

// ChunkVector represents a chunk with its vector embedding
type ChunkVector struct {
	Content         string
	KnowledgeBaseID string
	DocumentID      string
	ChunkID         string
	UserID          string
	Vector          []float32
	Metadata        interface{}
}

// SearchResult represents a search result from Weaviate
type SearchResult struct {
	Content    string
	DocumentID string
	ChunkID    string
	WeaviateID string
	Score      float64
	Metadata   interface{}
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
