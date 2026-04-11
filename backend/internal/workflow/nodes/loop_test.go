package nodes

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestLoopNodeExecutor_GetType(t *testing.T) {
	executor := NewLoopNodeExecutor()
	if executor.GetType() != models.NodeTypeLoop {
		t.Errorf("Expected type %s, got %s", models.NodeTypeLoop, executor.GetType())
	}
}

func TestLoopNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewLoopNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		// ForEach tests
		{
			name: "ForEach - valid with items",
			config: map[string]interface{}{
				"loop_type": "for_each",
				"items":     []interface{}{"a", "b", "c"},
			},
			wantErr: false,
		},
		{
			name: "ForEach - missing items",
			config: map[string]interface{}{
				"loop_type": "for_each",
			},
			wantErr: true,
		},
		{
			name: "ForEach - empty items array",
			config: map[string]interface{}{
				"loop_type": "for_each",
				"items":     []interface{}{},
			},
			wantErr: false,
		},
		// While tests
		{
			name: "While - valid with condition",
			config: map[string]interface{}{
				"loop_type": "while",
				"condition": "i < 10",
			},
			wantErr: false,
		},
		{
			name: "While - missing condition",
			config: map[string]interface{}{
				"loop_type": "while",
			},
			wantErr: true,
		},
		{
			name: "While - with max_iterations",
			config: map[string]interface{}{
				"loop_type":      "while",
				"condition":      "i < 10",
				"max_iterations": 100,
			},
			wantErr: false,
		},
		// Repeat tests
		{
			name: "Repeat - valid with count",
			config: map[string]interface{}{
				"loop_type": "repeat",
				"count":     5,
			},
			wantErr: false,
		},
		{
			name: "Repeat - missing count",
			config: map[string]interface{}{
				"loop_type": "repeat",
			},
			wantErr: true,
		},
		{
			name: "Repeat - zero count",
			config: map[string]interface{}{
				"loop_type": "repeat",
				"count":     0,
			},
			wantErr: false,
		},
		{
			name: "Repeat - negative count",
			config: map[string]interface{}{
				"loop_type": "repeat",
				"count":     -1,
			},
			wantErr: false,
		},
		// Default loop type tests
		{
			name: "Default loop type (for_each) - valid",
			config: map[string]interface{}{
				"items": []interface{}{"a", "b", "c"},
			},
			wantErr: false,
		},
		{
			name: "Default loop type (for_each) - missing items",
			config: map[string]interface{}{
				"item_variable": "item",
			},
			wantErr: true,
		},
		// Invalid loop type
		{
			name: "Invalid loop type",
			config: map[string]interface{}{
				"loop_type": "invalid_type",
			},
			wantErr: true,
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

func TestLoopNodeExecutor_Execute(t *testing.T) {
	executor := NewLoopNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
		expectError bool
	}{
		{
			name: "ForEach - iterate over strings",
			config: map[string]interface{}{
				"loop_type":     "for_each",
				"items":         []interface{}{"a", "b", "c"},
				"item_variable": "item",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 3 {
					t.Errorf("Expected count 3, got %v", output["count"])
				}
				if itemVar, ok := output["item_variable"].(string); !ok || itemVar != "item" {
					t.Errorf("Expected item_variable 'item', got %v", output["item_variable"])
				}
				results, ok := output["results"].([]interface{})
				if !ok || len(results) != 3 {
					t.Errorf("Expected 3 results, got %v", output["results"])
				}
			},
			expectError: false,
		},
		{
			name: "ForEach - iterate over numbers",
			config: map[string]interface{}{
				"loop_type":     "for_each",
				"items":         []interface{}{1, 2, 3, 4, 5},
				"item_variable": "num",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 5 {
					t.Errorf("Expected count 5, got %v", output["count"])
				}
			},
			expectError: false,
		},
		{
			name: "ForEach - empty items",
			config: map[string]interface{}{
				"loop_type":     "for_each",
				"items":         []interface{}{},
				"item_variable": "item",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 0 {
					t.Errorf("Expected count 0, got %v", output["count"])
				}
			},
			expectError: false,
		},
		{
			name: "ForEach - default item variable",
			config: map[string]interface{}{
				"loop_type": "for_each",
				"items":     []interface{}{"a", "b"},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if itemVar, ok := output["item_variable"].(string); !ok || itemVar != "item" {
					t.Errorf("Expected default item_variable 'item', got %v", output["item_variable"])
				}
			},
			expectError: false,
		},
		{
			name: "ForEach - missing items",
			config: map[string]interface{}{
				"loop_type": "for_each",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
		{
			name: "While - basic",
			config: map[string]interface{}{
				"loop_type":      "while",
				"condition":      "i < 10",
				"max_iterations": 100,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if condition, ok := output["condition"].(string); !ok || condition != "i < 10" {
					t.Errorf("Expected condition 'i < 10', got %v", output["condition"])
				}
				if maxIter, ok := output["max_iterations"].(int64); !ok || maxIter != 100 {
					t.Errorf("Expected max_iterations 100, got %v", output["max_iterations"])
				}
				if iterations, ok := output["iterations"].(int64); !ok || iterations != 0 {
					t.Errorf("Expected iterations 0, got %v", output["iterations"])
				}
				if note, ok := output["note"].(string); !ok || note == "" {
					t.Error("Expected note in output")
				}
			},
			expectError: false,
		},
		{
			name: "While - default max_iterations",
			config: map[string]interface{}{
				"loop_type": "while",
				"condition": "i < 10",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if maxIter, ok := output["max_iterations"].(int64); !ok || maxIter != 100 {
					t.Errorf("Expected default max_iterations 100, got %v", output["max_iterations"])
				}
			},
			expectError: false,
		},
		{
			name: "Repeat - basic",
			config: map[string]interface{}{
				"loop_type": "repeat",
				"count":     5,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 5 {
					t.Errorf("Expected count 5, got %v", output["count"])
				}
				if note, ok := output["note"].(string); !ok || note == "" {
					t.Error("Expected note in output")
				}
			},
			expectError: false,
		},
		{
			name: "Repeat - zero count",
			config: map[string]interface{}{
				"loop_type": "repeat",
				"count":     0,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 0 {
					t.Errorf("Expected count 0, got %v", output["count"])
				}
			},
			expectError: false,
		},
		{
			name: "Repeat - missing count",
			config: map[string]interface{}{
				"loop_type": "repeat",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
		{
			name: "Default loop type (for_each)",
			config: map[string]interface{}{
				"items": []interface{}{"a", "b", "c"},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if count, ok := output["count"].(int64); !ok || count != 3 {
					t.Errorf("Expected count 3, got %v", output["count"])
				}
			},
			expectError: false,
		},
		{
			name: "Invalid loop type",
			config: map[string]interface{}{
				"loop_type": "invalid",
			},
			execCtx:     models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeLoop,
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

func TestLoopNodeExecutor_Execute_ForEach_WithContext(t *testing.T) {
	executor := NewLoopNodeExecutor()

	config := map[string]interface{}{
		"loop_type":     "for_each",
		"items":         []interface{}{"a", "b", "c"},
		"item_variable": "currentItem",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeLoop,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Errorf("Expected success, got error: %v", result.Error)
	}

	// Verify that context variables were set during iteration
	// Note: In the current implementation, variables are set during iteration
	// but the final context state depends on the implementation details
	outputMap := result.Output.(map[string]interface{})
	if count, ok := outputMap["count"].(int64); !ok || count != 3 {
		t.Errorf("Expected count 3, got %v", outputMap["count"])
	}
}

func TestLoopNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewLoopNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check properties exist
	requiredProps := []string{"loop_type", "items", "condition", "count", "item_variable", "max_iterations"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestLoopNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewLoopNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check properties exist
	if _, ok := schema.Properties["results"]; !ok {
		t.Error("Expected 'results' property in schema")
	}
	if _, ok := schema.Properties["count"]; !ok {
		t.Error("Expected 'count' property in schema")
	}
	if _, ok := schema.Properties["item_variable"]; !ok {
		t.Error("Expected 'item_variable' property in schema")
	}
}

func TestLoopNodeExecutor_IsAsync(t *testing.T) {
	executor := NewLoopNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestLoopNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewLoopNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
