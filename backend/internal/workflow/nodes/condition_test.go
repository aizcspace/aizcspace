package nodes

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestConditionNodeExecutor_GetType(t *testing.T) {
	executor := NewConditionNodeExecutor()
	if executor.GetType() != models.NodeTypeCondition {
		t.Errorf("Expected type %s, got %s", models.NodeTypeCondition, executor.GetType())
	}
}

func TestConditionNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewConditionNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "Valid config with expression",
			config: map[string]interface{}{
				"expression": "true",
			},
			wantErr: false,
		},
		{
			name: "Valid config with complex expression",
			config: map[string]interface{}{
				"expression": "value == 'test'",
				"true_branch": "node-true",
				"false_branch": "node-false",
			},
			wantErr: false,
		},
		{
			name:    "Missing expression",
			config:  map[string]interface{}{},
			wantErr: true,
		},
		{
			name: "Empty expression",
			config: map[string]interface{}{
				"expression": "",
			},
			wantErr: false, // Empty string is allowed by GetConfigString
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

func TestConditionNodeExecutor_Execute(t *testing.T) {
	executor := NewConditionNodeExecutor()

	tests := []struct {
		name           string
		config         map[string]interface{}
		execCtx        *models.ExecutionContext
		expectedResult bool
		expectError    bool
	}{
		{
			name: "True literal",
			config: map[string]interface{}{
				"expression": "true",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: true,
			expectError:    false,
		},
		{
			name: "False literal",
			config: map[string]interface{}{
				"expression": "false",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "1 literal (truthy)",
			config: map[string]interface{}{
				"expression": "1",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: true,
			expectError:    false,
		},
		{
			name: "0 literal (falsy)",
			config: map[string]interface{}{
				"expression": "0",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "Yes literal (truthy)",
			config: map[string]interface{}{
				"expression": "yes",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: true,
			expectError:    false,
		},
		{
			name: "No literal (falsy)",
			config: map[string]interface{}{
				"expression": "no",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "Empty string (falsy)",
			config: map[string]interface{}{
				"expression": "",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "Equality check - equal values",
			config: map[string]interface{}{
				"expression": "value == value",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: true,
			expectError:    false,
		},
		{
			name: "Equality check - different values",
			config: map[string]interface{}{
				"expression": "abc == xyz",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "Complex expression (not supported, returns false)",
			config: map[string]interface{}{
				"expression": "value > 10",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectedResult: false,
			expectError:    false,
		},
		{
			name: "Missing expression",
			config: map[string]interface{}{
				"true_branch": "node-true",
			},
			execCtx:        models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeCondition,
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

			resultVal, ok := outputMap["result"].(bool)
			if !ok {
				t.Errorf("Expected result to be bool, got %T", outputMap["result"])
				return
			}

			if resultVal != tt.expectedResult {
				t.Errorf("Expected result to be %v, got %v", tt.expectedResult, resultVal)
			}

			// Check that expression is included in output
			if _, ok := outputMap["expression"]; !ok {
				t.Error("Expected expression to be in output")
			}
		})
	}
}

func TestConditionNodeExecutor_Execute_WithVariableResolution(t *testing.T) {
	executor := NewConditionNodeExecutor()

	config := map[string]interface{}{
		"expression": "{{status}} == active",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeCondition,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
		"status": "active",
	}, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Errorf("Expected success, got error: %v", result.Error)
	}

	// Note: Variable resolution in expression is done via ResolveTemplate
	// which currently just returns the template as-is (not implemented)
	// So the expression will be the resolved template string
	outputMap := result.Output.(map[string]interface{})
	if _, ok := outputMap["expression"]; !ok {
		t.Error("Expected expression in output")
	}
}

func TestConditionNodeExecutor_evaluateCondition(t *testing.T) {
	executor := NewConditionNodeExecutor()

	tests := []struct {
		name       string
		expression string
		expected   bool
	}{
		// Boolean literals
		{"True lowercase", "true", true},
		{"True uppercase", "TRUE", true},
		{"True mixed case", "True", true},
		{"False lowercase", "false", false},
		{"False uppercase", "FALSE", false},

		// Numeric literals
		{"One string", "1", true},
		{"Zero string", "0", false},

		// Yes/No literals
		{"Yes lowercase", "yes", true},
		{"Yes uppercase", "YES", true},
		{"No lowercase", "no", false},
		{"No uppercase", "NO", false},

		// Empty string
		{"Empty string", "", false},
		{"Whitespace only", "   ", false},

		// Equality checks
		{"Equal strings", "a == a", true},
		{"Different strings", "a == b", false},
		{"Equal with spaces", "  a  ==  a  ", true},
		{"Equal numbers", "123 == 123", true},

		// Complex expressions (not supported, should return false)
		{"Greater than", "5 > 3", false},
		{"Less than", "3 < 5", false},
		{"Not equal", "a != b", false},
		{"Logical AND", "true && true", false},
		{"Logical OR", "true || false", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := executor.evaluateCondition(tt.expression, nil)
			if result != tt.expected {
				t.Errorf("evaluateCondition(%q) = %v, want %v", tt.expression, result, tt.expected)
			}
		})
	}
}

func TestConditionNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewConditionNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "expression" {
		t.Errorf("Expected required to contain 'expression', got %v", schema.Required)
	}

	// Check properties
	if _, ok := schema.Properties["expression"]; !ok {
		t.Error("Expected 'expression' property in schema")
	}
	if _, ok := schema.Properties["true_branch"]; !ok {
		t.Error("Expected 'true_branch' property in schema")
	}
	if _, ok := schema.Properties["false_branch"]; !ok {
		t.Error("Expected 'false_branch' property in schema")
	}
}

func TestConditionNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewConditionNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "result" {
		t.Errorf("Expected required to contain 'result', got %v", schema.Required)
	}

	// Check properties
	if _, ok := schema.Properties["result"]; !ok {
		t.Error("Expected 'result' property in schema")
	}
	if _, ok := schema.Properties["expression"]; !ok {
		t.Error("Expected 'expression' property in schema")
	}
}

func TestConditionNodeExecutor_IsAsync(t *testing.T) {
	executor := NewConditionNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestConditionNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewConditionNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
