// Package nodes provides workflow node executors
package nodes

import (
	"context"

	"gaas-platform/backend/internal/workflow/models"
)

// OutputNodeExecutor executes output nodes
type OutputNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewOutputNodeExecutor creates a new output node executor
func NewOutputNodeExecutor() *OutputNodeExecutor {
	return &OutputNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *OutputNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeOutput
}

// Execute executes the output node
func (e *OutputNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get output name
	outputName, _ := models.GetConfigString(config, "output_name", false)
	if outputName == "" {
		outputName = "output"
	}

	// Get value from config or from previous node
	value, _ := models.GetConfigValue(config, "value", false)

	// If value is a string, try to resolve it
	if strValue, ok := value.(string); ok && execCtx != nil {
		resolved, err := execCtx.ResolveValue(strValue)
		if err == nil && resolved != nil {
			value = resolved
		} else {
			value = execCtx.ResolveTemplate(strValue)
		}
	}

	// Get value from previous node output if not set
	if value == nil && execCtx != nil {
		// Try to get from workflow incoming edges
		if execCtx.Workflow != nil {
			for _, edge := range execCtx.Workflow.Edges {
				if edge.Target == node.ID {
					if output, ok := execCtx.GetNodeOutput(edge.Source); ok {
						value = output
						break
					}
				}
			}
		}
	}

	return models.NewExecutionResult(map[string]interface{}{
		"output_name": outputName,
		"value":       value,
	})
}

// ValidateConfig validates the node configuration
func (e *OutputNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	return nil
}

// GetInputSchema returns the input schema
func (e *OutputNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Output Node",
		"Workflow output node",
		[]string{},
		map[string]*models.JSONSchema{
			"output_name": models.NewStringSchema("Output Name", "Name of the output", false),
			"value":       models.NewObjectSchema("Value", "Output value or expression", []string{}, nil),
			"description": models.NewStringSchema("Description", "Description of the output", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *OutputNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Output Result",
		"Output result",
		[]string{"output_name", "value"},
		map[string]*models.JSONSchema{
			"output_name": models.NewStringSchema("Output Name", "Name of the output", false),
			"value":       models.NewObjectSchema("Value", "Output value", []string{}, nil),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *OutputNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *OutputNodeExecutor) SupportsStreaming() bool {
	return false
}
