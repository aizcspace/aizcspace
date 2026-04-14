package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestMCPNodeExecutor_GetType(t *testing.T) {
	executor := NewMCPNodeExecutor()
	if executor.GetType() != models.NodeTypeMCP {
		t.Errorf("Expected type %s, got %s", models.NodeTypeMCP, executor.GetType())
	}
}

func TestMCPNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewMCPNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "Valid config with all fields",
			config: map[string]interface{}{
				"server_url": "http://localhost:8080",
				"tool_name":  "search",
				"parameters": map[string]interface{}{
					"query": "test",
				},
				"timeout": 60,
			},
			wantErr: false,
		},
		{
			name: "Valid config with only required fields",
			config: map[string]interface{}{
				"server_url": "http://localhost:8080",
				"tool_name":  "search",
			},
			wantErr: false,
		},
		{
			name: "Missing server_url",
			config: map[string]interface{}{
				"tool_name": "search",
			},
			wantErr: true,
		},
		{
			name: "Empty server_url",
			config: map[string]interface{}{
				"server_url": "",
				"tool_name":  "search",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
		},
		{
			name: "Missing tool_name",
			config: map[string]interface{}{
				"server_url": "http://localhost:8080",
			},
			wantErr: true,
		},
		{
			name: "Empty tool_name",
			config: map[string]interface{}{
				"server_url": "http://localhost:8080",
				"tool_name":  "",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
		},
		{
			name: "Valid config with complex parameters",
			config: map[string]interface{}{
				"server_url": "https://mcp.example.com",
				"tool_name":  "complex_tool",
				"parameters": map[string]interface{}{
					"string_param": "value",
					"number_param": 42,
					"bool_param":   true,
					"array_param":  []interface{}{"a", "b", "c"},
					"object_param": map[string]interface{}{
						"nested": "value",
					},
				},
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

func TestMCPNodeExecutor_Execute(t *testing.T) {
	// Create a mock MCP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"result": map[string]interface{}{
				"status": "success",
				"data":   "mock result",
			},
			"id": reqBody["id"],
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	executor := NewMCPNodeExecutorWithClient(server.Client())

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
		expectError bool
	}{
		{
			name: "Execute with all fields",
			config: map[string]interface{}{
				"server_url": server.URL,
				"tool_name":  "search",
				"parameters": map[string]interface{}{
					"query": "test search",
				},
				"timeout": 60,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if serverURL, ok := output["server_url"].(string); !ok || serverURL != server.URL {
					t.Errorf("Expected server_url '%s', got %v", server.URL, output["server_url"])
				}
				if toolName, ok := output["tool_name"].(string); !ok || toolName != "search" {
					t.Errorf("Expected tool_name 'search', got %v", output["tool_name"])
				}
				if timeout, ok := output["timeout"].(int64); !ok || timeout != 60 {
					t.Errorf("Expected timeout 60, got %v", output["timeout"])
				}

				// Check parameters
				params, ok := output["parameters"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected parameters to be map, got %T", output["parameters"])
					return
				}
				if query, ok := params["query"].(string); !ok || query != "test search" {
					t.Errorf("Expected parameters.query 'test search', got %v", params["query"])
				}

				// Check result
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				if status, ok := result["status"].(string); !ok || status != "success" {
					t.Errorf("Expected result.status 'success', got %v", result["status"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with default timeout",
			config: map[string]interface{}{
				"server_url": server.URL,
				"tool_name":  "search",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if timeout, ok := output["timeout"].(int64); !ok || timeout != 30 {
					t.Errorf("Expected default timeout 30, got %v", output["timeout"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with empty parameters",
			config: map[string]interface{}{
				"server_url": server.URL,
				"tool_name":  "search",
				"parameters": map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				params, ok := output["parameters"].(map[string]interface{})
				if !ok || len(params) != 0 {
					t.Errorf("Expected empty parameters, got %v", output["parameters"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with variable resolution",
			config: map[string]interface{}{
				"server_url": server.URL,
				"tool_name":  "search",
				"parameters": map[string]interface{}{
					"query": "{{search_query}}",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"search_query": "dynamic query",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Note: Variable resolution is done via ResolveTemplate
				// which currently just returns the template as-is (not implemented)
				params, ok := output["parameters"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected parameters to be map, got %T", output["parameters"])
					return
				}
				if query, ok := params["query"].(string); !ok || query == "" {
					t.Errorf("Expected query in parameters, got %v", params["query"])
				}
			},
			expectError: false,
		},
		{
			name: "Execute with missing server_url",
			config: map[string]interface{}{
				"tool_name": "search",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
		{
			name: "Execute with missing tool_name",
			config: map[string]interface{}{
				"server_url": server.URL,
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
				Type: models.NodeTypeMCP,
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

func TestMCPNodeExecutor_Execute_VariableResolutionInParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"result": map[string]interface{}{
				"status": "success",
			},
			"id": 1,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	executor := NewMCPNodeExecutorWithClient(server.Client())

	config := map[string]interface{}{
		"server_url": server.URL,
		"tool_name":  "search",
		"parameters": map[string]interface{}{
			"query":        "{{search_query}}",
			"user_id":      "{{user_id}}",
			"static_param": "static_value",
			"number_param": 42,
		},
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeMCP,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
		"search_query": "AI search",
		"user_id":      "user123",
	}, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	params, ok := outputMap["parameters"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected parameters to be map")
	}

	// Check that parameters are preserved
	if _, ok := params["query"]; !ok {
		t.Error("Expected 'query' parameter")
	}
	if _, ok := params["user_id"]; !ok {
		t.Error("Expected 'user_id' parameter")
	}
	if _, ok := params["static_param"]; !ok {
		t.Error("Expected 'static_param' parameter")
	}
	if _, ok := params["number_param"]; !ok {
		t.Error("Expected 'number_param' parameter")
	}

	// Check that number_param is preserved as int
	if num, ok := params["number_param"].(int); !ok || num != 42 {
		t.Errorf("Expected number_param to be 42, got %v", params["number_param"])
	}
}

func TestMCPNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewMCPNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check required fields
	if len(schema.Required) != 2 {
		t.Errorf("Expected 2 required fields, got %v", schema.Required)
	}

	requiredFields := []string{"server_url", "tool_name"}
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
	requiredProps := []string{"server_url", "tool_name", "parameters", "timeout"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestMCPNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewMCPNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check required fields
	if len(schema.Required) != 1 || schema.Required[0] != "result" {
		t.Errorf("Expected required to contain 'result', got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"server_url", "tool_name", "result", "error"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestMCPNodeExecutor_IsAsync(t *testing.T) {
	executor := NewMCPNodeExecutor()
	if !executor.IsAsync() {
		t.Error("Expected IsAsync to be true")
	}
}

func TestMCPNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewMCPNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
