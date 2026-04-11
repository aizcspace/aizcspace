// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/workflow/models"
)

// RAGNodeExecutor executes RAG (Retrieval-Augmented Generation) nodes
type RAGNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewRAGNodeExecutor creates a new RAG node executor
func NewRAGNodeExecutor() *RAGNodeExecutor {
	return &RAGNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *RAGNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeRAG
}

// Execute executes the RAG node
func (e *RAGNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get query
	query, err := models.GetConfigString(config, "query", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Resolve variables in query
	if execCtx != nil {
		query = execCtx.ResolveTemplate(query)
	}

	// Get knowledge base ID
	kbID, _ := models.GetConfigString(config, "knowledge_base_id", false)
	if kbID == "" {
		kbID = "default"
	}

	// Get top_k
	topK, _ := models.GetConfigInt(config, "top_k", false, 5)

	// Get similarity threshold
	threshold, _ := models.GetConfigValue(config, "similarity_threshold", false)
	if threshold == nil {
		threshold = 0.7
	}

	// Get filters
	filters, _ := models.GetConfigObject(config, "filters", false)
	if filters == nil {
		filters = make(map[string]interface{})
	}

	// For now, return a placeholder result
	// In production, this would query the RAG service
	return models.NewExecutionResult(map[string]interface{}{
		"query": query,
		"knowledge_base_id": kbID,
		"top_k": topK,
		"similarity_threshold": threshold,
		"filters": filters,
		"documents": []map[string]interface{}{
			{
				"content": "Sample retrieved document content",
				"source": "sample_source.pdf",
				"score": 0.95,
				"metadata": map[string]interface{}{
					"page": 1,
				},
			},
		},
		"note": "RAG retrieval requires connection to a vector database",
	})
}

// ValidateConfig validates the node configuration
func (e *RAGNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "query", true); err != nil {
		return err
	}

	if topK, err := models.GetConfigInt(config, "top_k", false, 5); err != nil {
		return err
	} else if topK < 1 || topK > 100 {
		return fmt.Errorf("top_k must be between 1 and 100")
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *RAGNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"RAG Input",
		"Input for RAG retrieval node",
		[]string{"query"},
		map[string]*models.JSONSchema{
			"query": models.NewStringSchema("Query", "Search query for retrieval", true),
			"knowledge_base_id": models.NewStringSchema("Knowledge Base ID", "ID of the knowledge base to search", false),
			"top_k": models.NewNumberSchema("Top K", "Number of documents to retrieve", nil, nil),
			"similarity_threshold": models.NewNumberSchema("Similarity Threshold", "Minimum similarity score (0-1)", nil, nil),
			"filters": models.NewObjectSchema("Filters", "Metadata filters for documents", []string{}, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *RAGNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"RAG Output",
		"RAG retrieval results",
		[]string{"query", "documents"},
		map[string]*models.JSONSchema{
			"query": models.NewStringSchema("Query", "The search query", false),
			"knowledge_base_id": models.NewStringSchema("Knowledge Base ID", "ID of the knowledge base", false),
			"documents": models.NewArraySchema("Documents", "Retrieved documents", nil),
			"top_k": models.NewNumberSchema("Top K", "Number of documents retrieved", nil, nil),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *RAGNodeExecutor) IsAsync() bool {
	return true
}

// SupportsStreaming returns whether this executor supports streaming
func (e *RAGNodeExecutor) SupportsStreaming() bool {
	return false
}
