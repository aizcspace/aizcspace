package nodes

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestCodeNodeExecutor_GetType(t *testing.T) {
	executor := NewCodeNodeExecutor()
	if executor.GetType() != models.NodeTypeCode {
		t.Errorf("Expected type %s, got %s", models.NodeTypeCode, executor.GetType())
	}
}

func TestCodeNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewCodeNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		// Valid cases
		{
			name: "Valid JavaScript",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "console.log('Hello');",
			},
			wantErr: false,
		},
		{
			name: "Valid Python",
			config: map[string]interface{}{
				"language": "python",
				"code":     "print('Hello')",
			},
			wantErr: false,
		},
		{
			name: "Valid Go",
			config: map[string]interface{}{
				"language": "go",
				"code":     "package main\nfunc main() {}",
			},
			wantErr: false,
		},
		{
			name: "Valid Shell",
			config: map[string]interface{}{
				"language": "shell",
				"code":     "echo 'Hello'",
			},
			wantErr: false,
		},
		{
			name: "Valid Bash",
			config: map[string]interface{}{
				"language": "bash",
				"code":     "echo 'Hello'",
			},
			wantErr: false,
		},
		{
			name: "Language case insensitive",
			config: map[string]interface{}{
				"language": "JavaScript",
				"code":     "console.log('Hello');",
			},
			wantErr: false,
		},
		{
			name: "Language uppercase",
			config: map[string]interface{}{
				"language": "PYTHON",
				"code":     "print('Hello')",
			},
			wantErr: false,
		},
		// Invalid cases
		{
			name: "Missing code",
			config: map[string]interface{}{
				"language": "javascript",
			},
			wantErr: true,
		},
		{
			name: "Empty code",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
		},
		{
			name: "Invalid language",
			config: map[string]interface{}{
				"language": "ruby",
				"code":     "puts 'Hello'",
			},
			wantErr: true,
		},
		{
			name: "Another invalid language",
			config: map[string]interface{}{
				"language": "cpp",
				"code":     "int main() { return 0; }",
			},
			wantErr: true,
		},
		// Default language
		{
			name: "Default language (javascript) when not specified",
			config: map[string]interface{}{
				"code": "console.log('Hello');",
			},
			wantErr: false,
		},
		// With input variables
		{
			name: "With input variables",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "inputs.data",
				"input_variables": map[string]interface{}{
					"data": "test",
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

func TestCodeNodeExecutor_Execute(t *testing.T) {
	executor := NewCodeNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "Execute JavaScript simple math",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "1 + 1",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if lang, ok := output["language"].(string); !ok || lang != "javascript" {
					t.Errorf("Expected language 'javascript', got %v", output["language"])
				}
				result, ok := output["result"]
				if !ok {
					t.Errorf("Expected result in output")
					return
				}
				if result != float64(2) && result != int64(2) {
					t.Errorf("Expected result 2, got %v (type %T)", result, result)
				}
			},
		},
		{
			name: "Execute JavaScript with return",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "var x = 5; return x * 2;",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"]
				if !ok {
					t.Errorf("Expected result in output")
					return
				}
				if result != float64(10) && result != int64(10) {
					t.Errorf("Expected result 10, got %v (type %T)", result, result)
				}
			},
		},
		{
			name: "Execute with default language",
			config: map[string]interface{}{
				"code": "2 + 3",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if lang, ok := output["language"].(string); !ok || lang != "javascript" {
					t.Errorf("Expected default language 'javascript', got %v", output["language"])
				}
				result, ok := output["result"]
				if !ok {
					t.Errorf("Expected result in output")
					return
				}
				if result != float64(5) && result != int64(5) {
					t.Errorf("Expected result 5, got %v (type %T)", result, result)
				}
			},
		},
		{
			name: "Execute with input variables",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "inputs.data + inputs.number",
				"input_variables": map[string]interface{}{
					"data":   "test value ",
					"number": 42,
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"]
				if !ok {
					t.Errorf("Expected result in output")
					return
				}
				if result != "test value 42" {
					t.Errorf("Expected result 'test value 42', got %v", result)
				}
			},
		},
		{
			name: "Execute with variable resolution",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "'{{message}}'",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"message": "Hello from context",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"]
				if !ok {
					t.Errorf("Expected result in output")
					return
				}
				if result != "Hello from context" {
					t.Errorf("Expected result 'Hello from context', got %v", result)
				}
			},
		},
		{
			name: "Execute JavaScript object manipulation",
			config: map[string]interface{}{
				"language": "javascript",
				"code":     "var obj = {a: 1, b: 2}; obj.c = 3; obj;",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				aVal, _ := result["a"].(int64)
				if aVal == 0 {
					if af, ok := result["a"].(float64); ok {
						aVal = int64(af)
					}
				}
				if aVal != 1 {
					t.Errorf("Expected a=1, got %v (type %T)", result["a"], result["a"])
				}
				cVal, _ := result["c"].(int64)
				if cVal == 0 {
					if cf, ok := result["c"].(float64); ok {
						cVal = int64(cf)
					}
				}
				if cVal != 3 {
					t.Errorf("Expected c=3, got %v (type %T)", result["c"], result["c"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeCode,
			}

			result := executor.Execute(context.Background(), tt.execCtx, node, tt.config)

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

func TestCodeNodeExecutor_Execute_UnsupportedLanguages(t *testing.T) {
	executor := NewCodeNodeExecutor()

	unsupportedLanguages := []string{"python", "go", "shell", "bash"}
	for _, lang := range unsupportedLanguages {
		t.Run(lang, func(t *testing.T) {
			config := map[string]interface{}{
				"language": lang,
				"code":     "print('hello')",
			}
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeCode,
			}
			execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

			result := executor.Execute(context.Background(), execCtx, node, config)
			if result.Success {
				t.Errorf("Expected failure for %s, got success", lang)
			}
			if result.Error == nil || result.Error.Code != "NOT_IMPLEMENTED" {
				t.Errorf("Expected NOT_IMPLEMENTED error for %s, got %v", lang, result.Error)
			}
		})
	}
}

func TestCodeNodeExecutor_Execute_ErrorCases(t *testing.T) {
	executor := NewCodeNodeExecutor()

	t.Run("Execute with invalid config - missing code", func(t *testing.T) {
		config := map[string]interface{}{
			"language": "javascript",
			// Missing code
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeCode,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		// Execute validates config and returns error for missing code
		result := executor.Execute(context.Background(), execCtx, node, config)
		if result.Success {
			t.Error("Expected failure due to missing code")
		}
		if result.Error == nil || result.Error.Code != "CONFIG_ERROR" {
			t.Errorf("Expected CONFIG_ERROR, got %v", result.Error)
		}
	})

	t.Run("Execute with JavaScript syntax error", func(t *testing.T) {
		config := map[string]interface{}{
			"language": "javascript",
			"code":     "var x = {",
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeCode,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if result.Success {
			t.Error("Expected failure due to syntax error")
		}
		if result.Error == nil || result.Error.Code != "EXECUTION_ERROR" {
			t.Errorf("Expected EXECUTION_ERROR, got %v", result.Error)
		}
	})
}

func TestCodeNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewCodeNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "code" {
		t.Errorf("Expected required to contain 'code', got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"language", "code", "input_variables", "timeout"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestCodeNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewCodeNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check properties
	requiredProps := []string{"language", "output", "error", "result"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestCodeNodeExecutor_IsAsync(t *testing.T) {
	executor := NewCodeNodeExecutor()
	if !executor.IsAsync() {
		t.Error("Expected IsAsync to be true")
	}
}

func TestCodeNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewCodeNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}

// Test supported languages
func TestCodeNodeExecutor_SupportedLanguages(t *testing.T) {
	executor := NewCodeNodeExecutor()

	supportedLanguages := []string{"javascript", "python", "go", "shell", "bash"}

	for _, lang := range supportedLanguages {
		t.Run("Language: "+lang, func(t *testing.T) {
			config := map[string]interface{}{
				"language": lang,
				"code":     "test code",
			}
			if err := executor.ValidateConfig(config); err != nil {
				t.Errorf("Expected %s to be valid, got error: %v", lang, err)
			}
		})
	}

	// Test case variations
	caseVariations := []string{"JavaScript", "PYTHON", "Go", "SHELL", "Bash"}
	for _, lang := range caseVariations {
		t.Run("Language case: "+lang, func(t *testing.T) {
			config := map[string]interface{}{
				"language": lang,
				"code":     "test code",
			}
			if err := executor.ValidateConfig(config); err != nil {
				t.Errorf("Expected %s to be valid, got error: %v", lang, err)
			}
		})
	}
}
