package nodes

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestInputNodeExecutor_GetType(t *testing.T) {
	executor := NewInputNodeExecutor()
	if executor.GetType() != models.NodeTypeInput {
		t.Errorf("Expected type %s, got %s", models.NodeTypeInput, executor.GetType())
	}
}

func TestInputNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewInputNodeExecutor()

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
			name: "Config with variable_name",
			config: map[string]interface{}{
				"variable_name": "myInput",
			},
			wantErr: false,
		},
		{
			name: "Config with data_type",
			config: map[string]interface{}{
				"data_type": "string",
			},
			wantErr: false,
		},
		{
			name: "Config with default_value",
			config: map[string]interface{}{
				"default_value": "default",
			},
			wantErr: false,
		},
		{
			name: "Config with description",
			config: map[string]interface{}{
				"description": "This is an input",
			},
			wantErr: false,
		},
		{
			name: "Config with required flag",
			config: map[string]interface{}{
				"required": true,
			},
			wantErr: false,
		},
		{
			name: "Full config",
			config: map[string]interface{}{
				"variable_name": "myInput",
				"data_type":     "string",
				"default_value": "default",
				"description":   "This is an input",
				"required":      true,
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

func TestInputNodeExecutor_Execute(t *testing.T) {
	executor := NewInputNodeExecutor()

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
				if varName, ok := output["variable_name"].(string); !ok || varName != "input" {
					t.Errorf("Expected default variable_name 'input', got %v", output["variable_name"])
				}
				if dataType, ok := output["data_type"].(string); !ok || dataType != "string" {
					t.Errorf("Expected default data_type 'string', got %v", output["data_type"])
				}
				if output["value"] != nil {
					t.Errorf("Expected nil value, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with variable from context",
			config: map[string]interface{}{
				"variable_name": "myVar",
				"data_type":     "string",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"myVar": "context value",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if varName, ok := output["variable_name"].(string); !ok || varName != "myVar" {
					t.Errorf("Expected variable_name 'myVar', got %v", output["variable_name"])
				}
				if value, ok := output["value"].(string); !ok || value != "context value" {
					t.Errorf("Expected value 'context value', got %v", output["value"])
				}
				if dataType, ok := output["data_type"].(string); !ok || dataType != "string" {
					t.Errorf("Expected data_type 'string', got %v", output["data_type"])
				}
			},
		},
		{
			name: "Execute with default value when variable not in context",
			config: map[string]interface{}{
				"variable_name": "myVar",
				"default_value": "default value",
				"data_type":     "string",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if value, ok := output["value"].(string); !ok || value != "default value" {
					t.Errorf("Expected value 'default value', got %v", output["value"])
				}
				if defaultValue, ok := output["default_value"].(string); !ok || defaultValue != "default value" {
					t.Errorf("Expected default_value 'default value', got %v", output["default_value"])
				}
			},
		},
		{
			name: "Execute with context overriding default",
			config: map[string]interface{}{
				"variable_name": "myVar",
				"default_value": "default value",
				"data_type":     "string",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"myVar": "context value",
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// Context value should take precedence over default
				if value, ok := output["value"].(string); !ok || value != "context value" {
					t.Errorf("Expected value 'context value', got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with number data type",
			config: map[string]interface{}{
				"variable_name": "count",
				"data_type":     "number",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"count": 42,
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if dataType, ok := output["data_type"].(string); !ok || dataType != "number" {
					t.Errorf("Expected data_type 'number', got %v", output["data_type"])
				}
				if value, ok := output["value"].(int); !ok || value != 42 {
					t.Errorf("Expected value 42, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with boolean data type",
			config: map[string]interface{}{
				"variable_name": "enabled",
				"data_type":     "boolean",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"enabled": true,
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if dataType, ok := output["data_type"].(string); !ok || dataType != "boolean" {
					t.Errorf("Expected data_type 'boolean', got %v", output["data_type"])
				}
				if value, ok := output["value"].(bool); !ok || value != true {
					t.Errorf("Expected value true, got %v", output["value"])
				}
			},
		},
		{
			name: "Execute with object data type",
			config: map[string]interface{}{
				"variable_name": "config",
				"data_type":     "object",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"config": map[string]interface{}{
					"key": "value",
				},
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if dataType, ok := output["data_type"].(string); !ok || dataType != "object" {
					t.Errorf("Expected data_type 'object', got %v", output["data_type"])
				}
				value, ok := output["value"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected value to be map, got %T", output["value"])
					return
				}
				if key, ok := value["key"].(string); !ok || key != "value" {
					t.Errorf("Expected value.key 'value', got %v", value["key"])
				}
			},
		},
		{
			name: "Execute with array data type",
			config: map[string]interface{}{
				"variable_name": "items",
				"data_type":     "array",
			},
			execCtx: models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
				"items": []interface{}{"a", "b", "c"},
			}, models.DefaultWorkflowSettings()),
			checkResult: func(t *testing.T, output map[string]interface{}) {
				if dataType, ok := output["data_type"].(string); !ok || dataType != "array" {
					t.Errorf("Expected data_type 'array', got %v", output["data_type"])
				}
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
				"variable_name": "myVar",
				"default_value": "default",
			},
			execCtx: nil,
			checkResult: func(t *testing.T, output map[string]interface{}) {
				// When context is nil, should use default value
				if value, ok := output["value"].(string); !ok || value != "default" {
					t.Errorf("Expected value 'default', got %v", output["value"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &models.Node{
				ID:   "node-1",
				Type: models.NodeTypeInput,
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

func TestInputNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewInputNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}

	// Check no required fields (input node is flexible)
	if len(schema.Required) != 0 {
		t.Errorf("Expected no required fields, got %v", schema.Required)
	}

	// Check properties
	requiredProps := []string{"variable_name", "data_type", "default_value", "description", "required"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestInputNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewInputNodeExecutor()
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
	requiredFields := []string{"variable_name", "value"}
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
	requiredProps := []string{"variable_name", "value", "data_type"}
	for _, prop := range requiredProps {
		if _, ok := schema.Properties[prop]; !ok {
			t.Errorf("Expected '%s' property in schema", prop)
		}
	}
}

func TestInputNodeExecutor_IsAsync(t *testing.T) {
	executor := NewInputNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestInputNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewInputNodeExecutor()
	if executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be false")
	}
}
