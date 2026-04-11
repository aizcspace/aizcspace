package nodes

import (
	"context"
	"strings"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestTransformNodeExecutor_GetType(t *testing.T) {
	executor := NewTransformNodeExecutor()
	if executor.GetType() != models.NodeTypeTransform {
		t.Errorf("Expected type %s, got %s", models.NodeTypeTransform, executor.GetType())
	}
}

func TestTransformNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		// Valid transform types
		{
			name: "Valid template transform",
			config: map[string]interface{}{
				"transform_type": "template",
			},
			wantErr: false,
		},
		{
			name: "Valid json transform",
			config: map[string]interface{}{
				"transform_type": "json",
			},
			wantErr: false,
		},
		{
			name: "Valid map transform",
			config: map[string]interface{}{
				"transform_type": "map",
			},
			wantErr: false,
		},
		{
			name: "Valid filter transform",
			config: map[string]interface{}{
				"transform_type": "filter",
			},
			wantErr: false,
		},
		{
			name: "Valid aggregate transform",
			config: map[string]interface{}{
				"transform_type": "aggregate",
			},
			wantErr: false,
		},
		{
			name: "Default transform type (empty string becomes template)",
			config: map[string]interface{}{
				"transform_type": "",
			},
			wantErr: false,
		},
		{
			name: "Default transform type (not specified)",
			config: map[string]interface{}{
				"input": "test",
			},
			wantErr: false,
		},
		// Invalid transform type
		{
			name: "Invalid transform type",
			config: map[string]interface{}{
				"transform_type": "invalid",
			},
			wantErr: true,
		},
		{
			name: "Another invalid transform type",
			config: map[string]interface{}{
				"transform_type": "custom",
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

func TestTransformNodeExecutor_Execute_Template(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "Template with simple replacement",
			config: map[string]interface{}{
				"transform_type": "template",
				"input": map[string]interface{}{
					"name": "John",
				},
				"config": map[string]interface{}{
					"template": "Hello {{name}}!",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if transformType, ok := output["transform_type"].(string); !ok || transformType != "template" {
					t.Errorf("Expected transform_type 'template', got %v", output["transform_type"])
				}
				if result, ok := output["result"].(string); !ok || result != "Hello John!" {
					t.Errorf("Expected result 'Hello John!', got %v", output["result"])
				}
			},
		},
		{
			name: "Template with multiple replacements",
			config: map[string]interface{}{
				"transform_type": "template",
				"input": map[string]interface{}{
					"firstName": "John",
					"lastName":  "Doe",
				},
				"config": map[string]interface{}{
					"template": "{{firstName}} {{lastName}}",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(string); !ok || result != "John Doe" {
					t.Errorf("Expected result 'John Doe', got %v", output["result"])
				}
			},
		},
		{
			name: "Template with empty input",
			config: map[string]interface{}{
				"transform_type": "template",
				"input":          map[string]interface{}{},
				"config": map[string]interface{}{
					"template": "Hello {{name}}!",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Template placeholders not in input remain as-is
				if result, ok := output["result"].(string); !ok || result != "Hello {{name}}!" {
					t.Errorf("Expected result 'Hello {{name}}!', got %v", output["result"])
				}
			},
		},
		{
			name: "Template with missing template config",
			config: map[string]interface{}{
				"transform_type": "template",
				"input": map[string]interface{}{
					"name": "John",
				},
				"config": map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when template is empty
				input, ok := output["input"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected input to be map, got %T", output["input"])
					return
				}
				if name, ok := input["name"].(string); !ok || name != "John" {
					t.Errorf("Expected input.name 'John', got %v", input["name"])
				}
			},
		},
		{
			name: "Template with non-map input",
			config: map[string]interface{}{
				"transform_type": "template",
				"input":          "string input",
				"config": map[string]interface{}{
					"template": "Hello {{name}}!",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// When input is not a map, template replacements don't happen
				if result, ok := output["result"].(string); !ok || result != "Hello {{name}}!" {
					t.Errorf("Expected result 'Hello {{name}}!', got %v", output["result"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeTransform,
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

func TestTransformNodeExecutor_Execute_JSON(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "JSON parse",
			config: map[string]interface{}{
				"transform_type": "json",
				"input":          `{"key": "value", "num": 42}`,
				"config": map[string]interface{}{
					"operation": "parse",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				if key, ok := result["key"].(string); !ok || key != "value" {
					t.Errorf("Expected result.key 'value', got %v", result["key"])
				}
				if num, ok := result["num"].(float64); !ok || num != 42 {
					t.Errorf("Expected result.num 42, got %v", result["num"])
				}
			},
		},
		{
			name: "JSON parse array",
			config: map[string]interface{}{
				"transform_type": "json",
				"input":          `["a", "b", "c"]`,
				"config": map[string]interface{}{
					"operation": "parse",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].([]interface{})
				if !ok {
					t.Errorf("Expected result to be array, got %T", output["result"])
					return
				}
				if len(result) != 3 {
					t.Errorf("Expected result length 3, got %d", len(result))
				}
			},
		},
		{
			name: "JSON stringify",
			config: map[string]interface{}{
				"transform_type": "json",
				"input": map[string]interface{}{
					"key": "value",
					"num": 42,
				},
				"config": map[string]interface{}{
					"operation": "stringify",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].(string)
				if !ok {
					t.Errorf("Expected result to be string, got %T", output["result"])
					return
				}
				// Check that result contains expected JSON
				if !strings.Contains(result, `"key":"value"`) && !strings.Contains(result, `"key": "value"`) {
					t.Errorf("Expected result to contain key:value, got %s", result)
				}
			},
		},
		{
			name: "JSON parse invalid",
			config: map[string]interface{}{
				"transform_type": "json",
				"input":          "not valid json",
				"config": map[string]interface{}{
					"operation": "parse",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when parse fails
				if result, ok := output["result"].(string); !ok || result != "not valid json" {
					t.Errorf("Expected result 'not valid json', got %v", output["result"])
				}
			},
		},
		{
			name: "JSON default operation (empty string)",
			config: map[string]interface{}{
				"transform_type": "json",
				"input":          `{"key": "value"}`,
				"config":         map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when operation is not specified
				if _, ok := output["result"]; !ok {
					t.Error("Expected result in output")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeTransform,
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

func TestTransformNodeExecutor_Execute_Map(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "Map with field reference",
			config: map[string]interface{}{
				"transform_type": "map",
				"input": map[string]interface{}{
					"oldField1": "value1",
					"oldField2": "value2",
				},
				"config": map[string]interface{}{
					"mappings": map[string]interface{}{
						"newField1": "$.oldField1",
						"newField2": "$.oldField2",
					},
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				if val, ok := result["newField1"].(string); !ok || val != "value1" {
					t.Errorf("Expected result.newField1 'value1', got %v", result["newField1"])
				}
				if val, ok := result["newField2"].(string); !ok || val != "value2" {
					t.Errorf("Expected result.newField2 'value2', got %v", result["newField2"])
				}
				// Old fields should not be present
				if _, ok := result["oldField1"]; ok {
					t.Error("Expected oldField1 to not be in result")
				}
			},
		},
		{
			name: "Map with static value",
			config: map[string]interface{}{
				"transform_type": "map",
				"input": map[string]interface{}{
					"field": "value",
				},
				"config": map[string]interface{}{
					"mappings": map[string]interface{}{
						"newField": "static value",
					},
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				if val, ok := result["newField"].(string); !ok || val != "static value" {
					t.Errorf("Expected result.newField 'static value', got %v", result["newField"])
				}
			},
		},
		{
			name: "Map with missing mappings",
			config: map[string]interface{}{
				"transform_type": "map",
				"input": map[string]interface{}{
					"field": "value",
				},
				"config": map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when mappings is missing
				input, ok := output["input"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected input to be map, got %T", output["input"])
					return
				}
				if val, ok := input["field"].(string); !ok || val != "value" {
					t.Errorf("Expected input.field 'value', got %v", input["field"])
				}
			},
		},
		{
			name: "Map with non-map input",
			config: map[string]interface{}{
				"transform_type": "map",
				"input":          "string input",
				"config": map[string]interface{}{
					"mappings": map[string]interface{}{
						"newField": "$.oldField",
					},
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// When input is not a map, field references return nil but static values work
				result, ok := output["result"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be map, got %T", output["result"])
					return
				}
				// Field reference returns nil when input is not a map
				if result["newField"] != nil {
					t.Errorf("Expected result.newField to be nil, got %v", result["newField"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeTransform,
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

func TestTransformNodeExecutor_Execute_Filter(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "Filter array (returns all for now)",
			config: map[string]interface{}{
				"transform_type": "filter",
				"input":          []interface{}{"a", "b", "c"},
				"config": map[string]interface{}{
					"condition": "item != 'b'",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Currently filter just returns all items
				result, ok := output["result"].([]interface{})
				if !ok {
					t.Errorf("Expected result to be array, got %T", output["result"])
					return
				}
				if len(result) != 3 {
					t.Errorf("Expected result length 3, got %d", len(result))
				}
			},
		},
		{
			name: "Filter with missing condition",
			config: map[string]interface{}{
				"transform_type": "filter",
				"input":          []interface{}{"a", "b", "c"},
				"config":         map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when condition is missing
				input, ok := output["input"].([]interface{})
				if !ok {
					t.Errorf("Expected input to be array, got %T", output["input"])
					return
				}
				if len(input) != 3 {
					t.Errorf("Expected input length 3, got %d", len(input))
				}
			},
		},
		{
			name: "Filter with non-array input",
			config: map[string]interface{}{
				"transform_type": "filter",
				"input":          "string input",
				"config": map[string]interface{}{
					"condition": "item != 'b'",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when input is not an array
				if result, ok := output["result"].(string); !ok || result != "string input" {
					t.Errorf("Expected result 'string input', got %v", output["result"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeTransform,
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

func TestTransformNodeExecutor_Execute_Aggregate(t *testing.T) {
	executor := NewTransformNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name: "Aggregate count",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{"a", "b", "c", "d", "e"},
				"config": map[string]interface{}{
					"operation": "count",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(int64); !ok || result != 5 {
					t.Errorf("Expected result 5, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate sum with float64",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{1.0, 2.0, 3.0, 4.0, 5.0},
				"config": map[string]interface{}{
					"operation": "sum",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(float64); !ok || result != 15.0 {
					t.Errorf("Expected result 15.0, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate sum with int64",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{int64(1), int64(2), int64(3)},
				"config": map[string]interface{}{
					"operation": "sum",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(float64); !ok || result != 6.0 {
					t.Errorf("Expected result 6.0, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate first",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{"first", "second", "third"},
				"config": map[string]interface{}{
					"operation": "first",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(string); !ok || result != "first" {
					t.Errorf("Expected result 'first', got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate last",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{"first", "second", "third"},
				"config": map[string]interface{}{
					"operation": "last",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(string); !ok || result != "third" {
					t.Errorf("Expected result 'third', got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate first on empty array",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{},
				"config": map[string]interface{}{
					"operation": "first",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if output["result"] != nil {
					t.Errorf("Expected nil result for empty array, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate last on empty array",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{},
				"config": map[string]interface{}{
					"operation": "last",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if output["result"] != nil {
					t.Errorf("Expected nil result for empty array, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate default operation (count)",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          []interface{}{"a", "b", "c"},
				"config":         map[string]interface{}{},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if result, ok := output["result"].(int64); !ok || result != 3 {
					t.Errorf("Expected result 3, got %v", output["result"])
				}
			},
		},
		{
			name: "Aggregate with non-array input",
			config: map[string]interface{}{
				"transform_type": "aggregate",
				"input":          "string input",
				"config": map[string]interface{}{
					"operation": "count",
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Returns input when input is not an array
				if result, ok := output["result"].(string); !ok || result != "string input" {
					t.Errorf("Expected result 'string input', got %v", output["result"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeTransform,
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

func TestTransformNodeExecutor_Execute_FromPreviousNode(t *testing.T) {
	executor := NewTransformNodeExecutor()

	// Create a workflow with two nodes connected by an edge
	wf := &models.Workflow{
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeInput},
			{ID: "node-2", Type: models.NodeTypeTransform},
		},
		Edges: []models.Edge{
			{Source: "node-1", Target: "node-2"},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = wf
	execCtx.SetNodeOutput("node-1", map[string]interface{}{
		"name": "John",
		"age":  30,
	})

	config := map[string]interface{}{
		"transform_type": "template",
		"config": map[string]interface{}{
			"template": "Hello {{name}}!",
		},
	}
	node := &models.Node{
		ID:   "node-2",
		Type: models.NodeTypeTransform,
	}

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	if transformType, ok := outputMap["transform_type"].(string); !ok || transformType != "template" {
		t.Errorf("Expected transform_type 'template', got %v", outputMap["transform_type"])
	}

	// The input should be retrieved from the previous node
	input, ok := outputMap["input"].(map[string]interface{})
	if !ok {
		t.Errorf("Expected input to be map, got %T", outputMap["input"])
		return
	}
	if name, ok := input["name"].(string); !ok || name != "John" {
		t.Errorf("Expected input.name 'John', got %v", input["name"])
	}
}

func TestTransformNodeExecutor_Execute_InvalidTransformType(t *testing.T) {
	executor := NewTransformNodeExecutor()

	config := map[string]interface{}{
		"transform_type": "invalid",
		"input":          "test",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeTransform,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Errorf("Expected success (returns input for unknown types), got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	if result, ok := outputMap["result"].(string); !ok || result != "test" {
		t.Errorf("Expected result 'test', got %v", outputMap["result"])
	}
}

func TestTransformNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewTransformNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check no required fields
	if len(schema.Required) != 0 {
		t.Errorf("Expected no required fields, got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"transform_type", "input", "config"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestTransformNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewTransformNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check required fields
	if len(schema.Required) != 2 {
		t.Errorf("Expected 2 required fields, got %v", schema.Required)
	}
	requiredFields := []string{"transform_type", "result"}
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
	requiredProps := []string{"transform_type", "input", "result"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestTransformNodeExecutor_IsAsync(t *testing.T) {
	executor := NewTransformNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestTransformNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewTransformNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
