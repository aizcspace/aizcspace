// Package nodes provides workflow node executors
package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// RAGNodeExecutor executes RAG (Retrieval-Augmented Generation) nodes
type RAGNodeExecutor struct {
	baseURL    string
	httpClient *http.Client
}

// NewRAGNodeExecutor creates a new RAG node executor
func NewRAGNodeExecutor() *RAGNodeExecutor {
	return &RAGNodeExecutor{
		baseURL: "http://localhost:8051", // GAAS Gateway default URL
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewRAGNodeExecutorWithClient creates a new RAG node executor with a custom HTTP client and base URL
func NewRAGNodeExecutorWithClient(baseURL string, client *http.Client) *RAGNodeExecutor {
	return &RAGNodeExecutor{
		baseURL:    baseURL,
		httpClient: client,
	}
}

// GetType returns the node type
func (e *RAGNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeRAG
}

// Execute executes the RAG node
func (e *RAGNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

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

	// Build and execute search request to RAG service
	reqBody := map[string]interface{}{
		"knowledge_base_id": kbID,
		"query":             query,
		"top_k":             int(topK),
		"similarity_threshold": threshold,
		"filters":           filters,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_BUILD_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/api/v1/rag/search", bytes.NewBuffer(jsonBody))
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_BUILD_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))).WithDuration(time.Since(startTime))
	}

	var apiResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return models.NewExecutionFailure(node.ID, "RESPONSE_PARSE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Extract data from GAAS standard response format {code: 0, data: ...}
	var searchResult map[string]interface{}
	if data, ok := apiResp["data"].(map[string]interface{}); ok {
		searchResult = data
	} else {
		searchResult = apiResp
	}

	documents := []map[string]interface{}{}
	if chunks, ok := searchResult["chunks"].([]interface{}); ok {
		for _, chunk := range chunks {
			if c, ok := chunk.(map[string]interface{}); ok {
				doc := map[string]interface{}{
					"content":  getStringField(c, "content"),
					"chunk_id": getStringField(c, "chunk_id"),
					"score":    getFloatField(c, "score"),
				}
				if docID := getStringField(c, "document_id"); docID != "" {
					doc["document_id"] = docID
				}
				documents = append(documents, doc)
			}
		}
	}

	if len(documents) == 0 {
		// Fallback: if no documents found via API, return empty result
		documents = []map[string]interface{}{}
	}

	duration := time.Since(startTime)

	return models.NewExecutionResult(map[string]interface{}{
		"query":              query,
		"knowledge_base_id":  kbID,
		"top_k":              topK,
		"similarity_threshold": threshold,
		"filters":            filters,
		"documents":          documents,
		"total":              len(documents),
	}).WithDuration(duration)
}

func getStringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getFloatField(m map[string]interface{}, key string) float64 {
	switch v := m[key].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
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
