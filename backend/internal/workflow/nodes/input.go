// Package nodes provides workflow node executors
package nodes

import (
	"context"

	"gaas-platform/backend/internal/workflow/models"
)

// InputNodeExecutor executes input nodes
type InputNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewInputNodeExecutor creates a new input node executor
func NewInputNodeExecutor() *InputNodeExecutor {
	return &InputNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *InputNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeInput
}

// Execute executes the input node
func (e *InputNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get variable name
	varName, _ := models.GetConfigString(config, "variable_name", false)
	if varName == "" {
		varName = "input"
	}

	// Get default value
	defaultValue, _ := models.GetConfigValue(config, "default_value", false)

	// Get value from context or use default
	var value interface{}
	if execCtx != nil {
		if v, ok := execCtx.GetVariable(varName); ok {
			value = v
		} else {
			value = defaultValue
		}
	} else {
		value = defaultValue
	}

	// Get data type
	dataType, _ := models.GetConfigString(config, "data_type", false)
	if dataType == "" {
		dataType = "string"
	}

	return models.NewExecutionResult(map[string]interface{}{
		"variable_name": varName,
		"value":         value,
		"data_type":     dataType,
		"default_value": defaultValue,
	})
}

// ValidateConfig validates the node configuration
func (e *InputNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	return nil
}

// GetInputSchema returns the input schema
func (e *InputNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Input Node",
		"Workflow input node",
		[]string{},
		map[string]*models.JSONSchema{
			"variable_name": models.NewStringSchema("Variable Name", "Name of the input variable", false),
			"data_type":     models.NewStringSchema("Data Type", "Expected data type (string, number, boolean, object, array)", false),
			"default_value": models.NewObjectSchema("Default Value", "Default value if not provided", []string{}, nil),
			"description":   models.NewStringSchema("Description", "Description of the input", false),
			"required":      models.NewBooleanSchema("Required", "Whether this input is required", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *InputNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Input Output",
		"Input value",
		[]string{"variable_name", "value"},
		map[string]*models.JSONSchema{
			"variable_name": models.NewStringSchema("Variable Name", "Name of the input variable", false),
			"value":         models.NewObjectSchema("Value", "Input value", []string{}, nil),
			"data_type":     models.NewStringSchema("Data Type", "Data type of the value", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *InputNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *InputNodeExecutor) SupportsStreaming() bool {
	return false
}
