package nodes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

func TestHTTPNodeExecutor_GetType(t *testing.T) {
	executor := NewHTTPNodeExecutor()
	if executor.GetType() != models.NodeTypeHTTPPost {
		t.Errorf("Expected type %s, got %s", models.NodeTypeHTTPPost, executor.GetType())
	}
}

func TestHTTPNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewHTTPNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "Valid GET request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "GET",
			},
			wantErr: false,
		},
		{
			name: "Valid POST request with body",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "POST",
				"body":   `{"key":"value"}`,
			},
			wantErr: false,
		},
		{
			name: "Valid PUT request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data/1",
				"method": "PUT",
				"body":   `{"key":"updated"}`,
			},
			wantErr: false,
		},
		{
			name: "Valid PATCH request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data/1",
				"method": "PATCH",
				"body":   `{"key":"patched"}`,
			},
			wantErr: false,
		},
		{
			name: "Valid DELETE request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data/1",
				"method": "DELETE",
			},
			wantErr: false,
		},
		{
			name: "Valid with headers",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "GET",
				"headers": map[string]interface{}{
					"Authorization": "Bearer token123",
					"Content-Type":  "application/json",
				},
			},
			wantErr: false,
		},
		{
			name: "Missing URL",
			config: map[string]interface{}{
				"method": "GET",
			},
			wantErr: true,
		},
		{
			name: "Empty URL",
			config: map[string]interface{}{
				"url":    "",
				"method": "GET",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
		},
		{
			name: "Invalid HTTP method",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "INVALID",
			},
			wantErr: true,
		},
		{
			name: "Default method (GET) when not specified",
			config: map[string]interface{}{
				"url": "https://api.example.com/data",
			},
			wantErr: false,
		},
		{
			name: "Valid HEAD request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "HEAD",
			},
			wantErr: false,
		},
		{
			name: "Valid OPTIONS request",
			config: map[string]interface{}{
				"url":    "https://api.example.com/data",
				"method": "OPTIONS",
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

func TestHTTPNodeExecutor_Execute(t *testing.T) {
	// Create a mock server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Echo back request details
		response := map[string]interface{}{
			"method":  r.Method,
			"path":    r.URL.Path,
			"headers": r.Header,
		}

		// Read body if present
		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			if len(body) > 0 {
				response["body"] = string(body)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Custom-Header", "custom-value")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	executor := NewHTTPNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
		expectError bool
	}{
		{
			name: "GET request",
			config: map[string]interface{}{
				"url":    mockServer.URL + "/test",
				"method": "GET",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if status, ok := output["status_code"].(int64); !ok || status != 200 {
					t.Errorf("Expected status_code 200, got %v", output["status_code"])
				}
				if method, ok := output["method"].(string); !ok || method != "GET" {
					t.Errorf("Expected method 'GET', got %v", output["method"])
				}
			},
			expectError: false,
		},
		{
			name: "POST request with body",
			config: map[string]interface{}{
				"url":    mockServer.URL + "/test",
				"method": "POST",
				"body":   `{"key":"value"}`,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if status, ok := output["status_code"].(int64); !ok || status != 200 {
					t.Errorf("Expected status_code 200, got %v", output["status_code"])
				}
				if method, ok := output["method"].(string); !ok || method != "POST" {
					t.Errorf("Expected method 'POST', got %v", output["method"])
				}
			},
			expectError: false,
		},
		{
			name: "Request with headers",
			config: map[string]interface{}{
				"url":    mockServer.URL + "/test",
				"method": "GET",
				"headers": map[string]interface{}{
					"X-Custom-Request-Header": "custom-value",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if status, ok := output["status_code"].(int64); !ok || status != 200 {
					t.Errorf("Expected status_code 200, got %v", output["status_code"])
				}
			},
			expectError: false,
		},
		{
			name: "Default method (GET)",
			config: map[string]interface{}{
				"url": mockServer.URL + "/test",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if method, ok := output["method"].(string); !ok || method != "GET" {
					t.Errorf("Expected method 'GET', got %v", output["method"])
				}
			},
			expectError: false,
		},
		{
			name: "Variable resolution in URL",
			config: map[string]interface{}{
				"url":    mockServer.URL + "/{{id}}",
				"method": "GET",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"id": "12345",
			}, models.DefaultWorkflowSettings()),
			expectError: false,
		},
		{
			name: "Variable resolution in body",
			config: map[string]interface{}{
				"url":    mockServer.URL + "/test",
				"method": "POST",
				"body":   `{"name":"{{name}}"}`,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"name": "John",
			}, models.DefaultWorkflowSettings()),
			expectError: false,
		},
		{
			name: "Missing URL",
			config: map[string]interface{}{
				"method": "GET",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeHTTPPost,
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

func TestHTTPNodeExecutor_Execute_ErrorCases(t *testing.T) {
	executor := NewHTTPNodeExecutor()

	t.Run("Connection error", func(t *testing.T) {
		config := map[string]interface{}{
			"url":    "http://localhost:99999/invalid",
			"method": "GET",
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeHTTPPost,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if result.Success {
			t.Error("Expected failure due to connection error")
		}
		if result.Error == nil || result.Error.Code != "HTTP_ERROR" {
			t.Errorf("Expected HTTP_ERROR, got %v", result.Error)
		}
	})

	t.Run("Invalid URL", func(t *testing.T) {
		config := map[string]interface{}{
			"url":    "://invalid-url",
			"method": "GET",
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeHTTPPost,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if result.Success {
			t.Error("Expected failure due to invalid URL")
		}
	})
}

func TestHTTPNodeExecutor_Execute_Timeout(t *testing.T) {
	// Create a slow server
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer slowServer.Close()

	executor := NewHTTPNodeExecutor()
	// Set a very short timeout
	executor.client = &http.Client{
		Timeout: 1 * time.Millisecond,
	}

	config := map[string]interface{}{
		"url":    slowServer.URL + "/test",
		"method": "GET",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeHTTPPost,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if result.Success {
		t.Error("Expected failure due to timeout")
	}
	if result.Error == nil || result.Error.Code != "HTTP_ERROR" {
		t.Errorf("Expected HTTP_ERROR, got %v", result.Error)
	}
}

func TestHTTPNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewHTTPNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "url" {
		t.Errorf("Expected required to contain 'url', got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"url", "method", "headers", "body", "timeout"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestHTTPNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewHTTPNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "status_code" {
		t.Errorf("Expected required to contain 'status_code', got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"status_code", "body", "headers", "url", "method"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestHTTPNodeExecutor_IsAsync(t *testing.T) {
	executor := NewHTTPNodeExecutor()
	if !executor.IsAsync() {
		t.Error("Expected IsAsync to be true")
	}
}

func TestHTTPNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewHTTPNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
