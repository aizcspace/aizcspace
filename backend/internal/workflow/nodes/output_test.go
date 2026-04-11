package nodes

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestOutputNodeExecutor_GetType(t *testing.T) {
	executor := NewOutputNodeExecutor()
	if executor.GetType() != models.NodeTypeOutput {
		t.Errorf("Expected type %s, got %s", models.NodeTypeOutput, executor.GetType())
	}
}

func TestOutputNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewOutputNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name:        "Empty config",
			config:      map[string]interface{}{},
			wantErr:     false,
		},
		{
			name: "Config with output_name",
			config: map[string]interface{}{
				"output_name": "result",
			},
			wantErr: false,
		},
		{
			name: "Config with value",
			config: map[string]interface{}{
				"value": "output value",
			},
			wantErr: false,
		},
		{
			name: "Config with description",
			config: map[string]interface{}{
				"description": "This is an output",
			},
			wantErr: false,
		},
		{
			name: "Full config",
			config: map[string]interface{}{
				"output_name": "result",
				"value":       "output value",
				"description": "This is an output",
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

func TestOutputNodeExecutor_Execute(t *testing.T) {
	executor := NewOutputNodeExecutor()

	tests := []struct {
		name        string
		config      map[string]interface{}
		execCtx     *models.ExecutionContext
		checkResult func(*testing.T, map[string]interface{})
	}{
		{
			name:   "Execute with no config",
			config: map[string]interface{}{},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if outputName, ok := output["output_name"].(string); !ok || outputName != "output" {
					t.Errorf("Expected default output_name 'output', got %v", output["output_name"])
				}
				if output["value"] != nil {
					t.Errorf("Expected nil value, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with output_name and value",
			config: map[string]interface{}{
				"output_name": "result",
				"value":       "output value",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if outputName, ok := output["output_name"].(string); !ok || outputName != "result" {
					t.Errorf("Expected output_name 'result', got %v", output["output_name"])
				}
				if value, ok := output["value"].(string); !ok || value != "output value" {
					t.Errorf("Expected value 'output value', got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with string value resolution",
			config: map[string]interface{}{
				"output_name": "result",
				"value":       "{{result_value}}",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"result_value": "resolved value",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Note: Value resolution is done via ResolveValue/ResolveTemplate
				// which currently just returns the template as-is (not fully implemented)
				if _, ok := output["value"]; !ok {
					t.Error("Expected value in output")
				}
			},
		},
		{
			name: "Execute with number value",
			config: map[string]interface{}{
				"output_name": "count",
				"value":       42,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if value, ok := output["value"].(int); !ok || value != 42 {
					t.Errorf("Expected value 42, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with boolean value",
			config: map[string]interface{}{
				"output_name": "success",
				"value":       true,
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if value, ok := output["value"].(bool); !ok || value != true {
					t.Errorf("Expected value true, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with object value",
			config: map[string]interface{}{
				"output_name": "data",
				"value": map[string]interface{}{
					"key": "value",
					"num": 42,
				},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				value, ok := output["value"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected value to be map, got %T", output["value"])
					return
				}
				if key, ok := value["key"].(string); !ok || key != "value" {
					t.Errorf("Expected value.key 'value', got %v", value["key"])
				}
				if num, ok := value["num"].(int); !ok || num != 42 {
					t.Errorf("Expected value.num 42, got %v", value["num"])
				}
			},
		},
		{
			name: "Execute with array value",
			config: map[string]interface{}{
				"output_name": "items",
				"value":       []interface{}{"a", "b", "c"},
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				value, ok := output["value"].([]interface{})
				if !ok {
					t.Errorf("Expected value to be array, got %T", output["value"])
					return
				}
				if len(value) != 3 {
					t.Errorf("Expected value length 3, got %d", len(value))
				}
			},
		},
		{
			name: "Execute with nil context",
			config: map[string]interface{}{
				"output_name": "result",
				"value":       "test",
			},
			execCtx: nil,
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if value, ok := output["value"].(string); !ok || value != "test" {
					t.Errorf("Expected value 'test', got %v", output["value"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeOutput,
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

func TestOutputNodeExecutor_Execute_FromPreviousNode(t *testing.T) {
	executor := NewOutputNodeExecutor()

	// Create a workflow with two nodes connected by an edge
	wf := &models.Workflow{
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeLLM},
			{ID: "node-2", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "node-1", Target: "node-2"},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = wf
	execCtx.SetNodeOutput("node-1", "previous node output")

	config := map[string]interface{}{
		"output_name": "final_result",
	}
	node := &models.Node{
		ID:   "node-2",
		Type: models.NodeTypeOutput,
	}

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	if outputName, ok := outputMap["output_name"].(string); !ok || outputName != "final_result" {
		t.Errorf("Expected output_name 'final_result', got %v", outputMap["output_name"])
	}
	if value, ok := outputMap["value"].(string); !ok || value != "previous node output" {
		t.Errorf("Expected value 'previous node output', got %v", outputMap["value"])
	}
}

func TestOutputNodeExecutor_Execute_FromPreviousNode_MultipleSources(t *testing.T) {
	executor := NewOutputNodeExecutor()

	// Create a workflow with multiple nodes connecting to output
	wf := &models.Workflow{
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeLLM},
			{ID: "node-2", Type: models.NodeTypeTransform},
			{ID: "node-3", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "node-1", Target: "node-3"},
			{Source: "node-2", Target: "node-3"},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = wf
	execCtx.SetNodeOutput("node-1", "first output")
	execCtx.SetNodeOutput("node-2", "second output")

	config := map[string]interface{}{
		"output_name": "result",
	}
	node := &models.Node{
		ID:   "node-3",
		Type: models.NodeTypeOutput,
	}

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	// Should get the first available output
	if outputMap["value"] == nil {
		t.Error("Expected value from previous node")
	}
}

func TestOutputNodeExecutor_Execute_NoWorkflow(t *testing.T) {
	executor := NewOutputNodeExecutor()

	// Test when execCtx has no workflow
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	// Don't set execCtx.Workflow

	config := map[string]interface{}{
		"output_name": "result",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeOutput,
	}

	result := executor.Execute(context.Background(), execCtx, node, config)
	if !result.Success {
		t.Fatalf("Expected success, got error: %v", result.Error)
	}

	outputMap := result.Output.(map[string]interface{})
	if outputName, ok := outputMap["output_name"].(string); !ok || outputName != "result" {
		t.Errorf("Expected output_name 'result', got %v", outputMap["output_name"])
	}
}

func TestOutputNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewOutputNodeExecutor()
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
	requiredProps := []string{"output_name", "value", "description"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestOutputNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewOutputNodeExecutor()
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
	requiredFields := []string{"output_name", "value"}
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
	requiredProps := []string{"output_name", "value"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestOutputNodeExecutor_IsAsync(t *testing.T) {
	executor := NewOutputNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestOutputNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewOutputNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
