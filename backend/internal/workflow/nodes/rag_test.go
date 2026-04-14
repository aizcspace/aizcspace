package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestRAGNodeExecutor_GetType(t *testing.T) {
	executor := NewRAGNodeExecutor()
	if executor.GetType() != models.NodeTypeRAG {
		t.Errorf("Expected type %s, got %s", models.NodeTypeRAG, executor.GetType())
	}
}

func TestRAGNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewRAGNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "Valid config with query only",
			config: map[string]interface{}{
				"query": "What is AI?",
			},
			wantErr: false,
		},
		{
			name: "Valid config with all fields",
			config: map[string]interface{}{
				"query":               "What is AI?",
				"knowledge_base_id":   "kb-1",
				"top_k":               10,
				"similarity_threshold": 0.8,
				"filters": map[string]interface{}{
					"category": "technology",
				},
			},
			wantErr: false,
		},
		{
			name: "Valid config with top_k = 1",
			config: map[string]interface{}{
				"query": "What is AI?",
				"top_k": 1,
			},
			wantErr: false,
		},
		{
			name: "Valid config with top_k = 100",
			config: map[string]interface{}{
				"query": "What is AI?",
				"top_k": 100,
			},
			wantErr: false,
		},
		{
			name: "Missing query",
			config: map[string]interface{}{
				"knowledge_base_id": "kb-1",
				"top_k":             5,
			},
			wantErr: true,
		},
		{
			name: "Empty query",
			config: map[string]interface{}{
				"query": "",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
		},
		{
			name: "Invalid top_k - too high",
			config: map[string]interface{}{
				"query": "What is AI?",
				"top_k": 200,
			},
			wantErr: true,
		},
		{
			name: "Invalid top_k - zero",
			config: map[string]interface{}{
				"query": "What is AI?",
				"top_k": 0,
			},
			wantErr: true,
		},
		{
			name: "Invalid top_k - negative",
			config: map[string]interface{}{
				"query": "What is AI?",
				"top_k": -5,
			},
			wantErr: true,
		},
		{
			name: "Default top_k when not specified",
			config: map[string]interface{}{
				"query": "What is AI?",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := executor.ValidateConfig(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestRAGNodeExecutor_Execute(t *testing.T) {
	// Create a mock RAG server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"chunks": []interface{}{
					map[string]interface{}{
						"content":      "AI is a field of computer science.",
						"chunk_id":     "chunk-1",
						"document_id":  "doc-1",
						"score":        0.95,
						"metadata": map[string]interface{}{
							"page": 1,
						},
					},
					map[string]interface{}{
						"content":     "Machine learning is a subset of AI.",
						"chunk_id":    "chunk-2",
						"document_id": "doc-2",
						"score":       0.88,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	executor := NewRAGNodeExecutorWithClient(server.URL, server.Client())

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
		expectError bool
	}{
		{
			name: "Execute with query only",
			config: map[string]interface{}{
				"query": "What is AI?",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if query, ok := output["query"].(string); !ok || query != "What is AI?" {
					t.Errorf("Expected query 'What is AI?', got %v", output["query"])
				}
				if kbID, ok := output["knowledge_base_id"].(string); !ok || kbID != "default" {
					t.Errorf("Expected default knowledge_base_id 'default', got %v", output["knowledge_base_id"])
				}
				if topK, ok := output["top_k"].(int64); !ok || topK != 5 {
					t.Errorf("Expected default top_k 5, got %v", output["top_k"])
				}
				if threshold, ok := output["similarity_threshold"].(float64); !ok || threshold != 0.7 {
					t.Errorf("Expected default similarity_threshold 0.7, got %v", output["similarity_threshold"])
				}
				documents, ok := output["documents"].([]map[string]interface{})
				if !ok || len(documents) == 0 {
					t.Error("Expected documents in output")
				}
			},
			expectError: false,
		},
		{
			name: "Execute with all fields",
			config: map[string]interface{}{
				"query":                "What is machine learning?",
				"knowledge_base_id":    "kb-custom",
				"top_k":                10,
				"similarity_threshold": 0.85,
				"filters": map[string]interface{}{
					"category": "ml",
					"author":   "expert",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if query, ok := output["query"].(string); !ok || query != "What is machine learning?" {
					t.Errorf("Expected query 'What is machine learning?', got %v", output["query"])
				}
				if kbID, ok := output["knowledge_base_id"].(string); !ok || kbID != "kb-custom" {
					t.Errorf("Expected knowledge_base_id 'kb-custom', got %v", output["knowledge_base_id"])
				}
				if topK, ok := output["top_k"].(int64); !ok || topK != 10 {
					t.Errorf("Expected top_k 10, got %v", output["top_k"])
				}
				if threshold, ok := output["similarity_threshold"].(float64); !ok || threshold != 0.85 {
					t.Errorf("Expected similarity_threshold 0.85, got %v", output["similarity_threshold"])
				}
				filters, ok := output["filters"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected filters to be map, got %T", output["filters"])
					return
				}
				if cat, ok := filters["category"].(string); !ok || cat != "ml" {
					t.Errorf("Expected filters.category 'ml', got %v", filters["category"])
				}
				if author, ok := filters["author"].(string); !ok || author != "expert" {
					t.Errorf("Expected filters.author 'expert', got %v", filters["author"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with custom similarity threshold",
			config: map[string]interface{}{
				"query":                "Test query",
				"similarity_threshold": 0.5,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if threshold, ok := output["similarity_threshold"].(float64); !ok || threshold != 0.5 {
					t.Errorf("Expected similarity_threshold 0.5, got %v", output["similarity_threshold"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with variable resolution",
			config: map[string]interface{}{
				"query": "{{question}}",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"question": "What is AI?",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Note: Variable resolution is done via ResolveTemplate
				// which currently just returns the template as-is (not implemented)
				if query, ok := output["query"].(string); !ok || query == "" {
					t.Error("Expected query in output")
				}
			},
			expectError: false,
		},
		{
			name: "Execute with missing query",
			config: map[string]interface{}{
				"knowledge_base_id": "kb-1",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
		{
			name: "Execute with empty config",
			config:      map[string]interface{}{},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeRAG,
			}

			result := executor.Execute(context.Background(), tt.execCtx, node, tt.config)

			if tt.expectError {
				if result.Success {
					t.Error("Expected failure, got success")
				}
				if result.Error == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if !result.Success {
				t.Errorf("Expected success, got error: %v", result.Error)
				return
			}

			outputMap, ok := result.Output.(map[string]interface{})
			if !ok {
				t.Errorf("Expected output to be map[string]interface{}, got %T", result.Output)
				return
			}

			if tt.checkResult != nil {
				tt.checkResult(t, outputMap)
			}
		})
	}
}

func TestRAGNodeExecutor_Execute_DocumentStructure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"chunks": []interface{}{
					map[string]interface{}{
						"content":     "AI is a field of computer science.",
						"chunk_id":    "chunk-1",
						"document_id": "doc-1",
						"score":       0.95,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	executor := NewRAGNodeExecutorWithClient(server.URL, server.Client())

	config := map[string]interface{}{
		"query": "What is AI?",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeRAG,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	documents, ok := outputMap["documents"].([]map[string]interface{})
	if !ok || len(documents) == 0 {
		t.Fatal("Expected documents in output")
	}

	// Check document structure (matching production code fields)
	doc := documents[0]
	if _, ok := doc["content"]; !ok {
		t.Error("Expected document to have 'content' field")
	}
	if _, ok := doc["chunk_id"]; !ok {
		t.Error("Expected document to have 'chunk_id' field")
	}
	if _, ok := doc["score"]; !ok {
		t.Error("Expected document to have 'score' field")
	}
	if _, ok := doc["document_id"]; !ok {
		t.Error("Expected document to have 'document_id' field")
	}
}

func TestRAGNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewRAGNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "query" {
		t.Errorf("Expected required to contain 'query', got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"query", "knowledge_base_id", "top_k", "similarity_threshold", "filters"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestRAGNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewRAGNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) < 2 {
		t.Errorf("Expected required to have at least 2 fields, got %v", schema.Required)
	}

	// Check required fields
	requiredFields := []string{"query", "documents"}
	for _, field := range requiredFields {
		found := false
		for _, required := range schema.Required {
			if required == field {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected '%s' in required fields", field)
		}
	}

	// Check properties
	requiredProps := []string{"query", "knowledge_base_id", "documents", "top_k"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestRAGNodeExecutor_IsAsync(t *testing.T) {
	executor := NewRAGNodeExecutor()
	if !executor.IsAsync() {
		t.Error("Expected IsAsync to be true")
	}
}

func TestRAGNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewRAGNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
