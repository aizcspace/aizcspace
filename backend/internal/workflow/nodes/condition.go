// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"strings"

	"gaas-platform/backend/internal/workflow/models"
)

// ConditionNodeExecutor executes condition branch nodes
type ConditionNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewConditionNodeExecutor creates a new condition node executor
func NewConditionNodeExecutor() *ConditionNodeExecutor {
	return &ConditionNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *ConditionNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeCondition
}

// Execute executes the condition node
func (e *ConditionNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get condition expression
	expression, err := models.GetConfigString(config, "expression", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Resolve variables in expression
	if execCtx != nil {
		expression = execCtx.ResolveTemplate(expression)
	}

	// Evaluate condition (simple evaluation for now)
	result := e.evaluateCondition(expression, execCtx)

	return models.NewExecutionResult(map[string]interface{}{
		"result": result,
		"expression": expression,
	})
}

// evaluateCondition evaluates the condition expression
func (e *ConditionNodeExecutor) evaluateCondition(expression string, execCtx *models.ExecutionContext) bool {
	// Simple evaluation - check if expression contains "true" or evaluates to truthy
	expression = strings.TrimSpace(strings.ToLower(expression))
	
	if expression == "true" || expression == "1" || expression == "yes" {
		return true
	}
	
	if expression == "false" || expression == "0" || expression == "no" || expression == "" {
		return false
	}
	
	// Check for comparison operators
	if strings.Contains(expression, "==") {
		parts := strings.Split(expression, "==")
		if len(parts) == 2 {
			left := strings.TrimSpace(parts[0])
			right := strings.TrimSpace(parts[1])
			return left == right
		}
	}
	
	// Default to false for complex expressions not yet supported
	return false
}

// ValidateConfig validates the node configuration
func (e *ConditionNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "expression", true); err != nil {
		return err
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *ConditionNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Condition Input",
		"Input for condition node",
		[]string{"expression"},
		map[string]*models.JSONSchema{
			"expression": models.NewStringSchema("Expression", "Condition expression to evaluate", true),
			"true_branch": models.NewStringSchema("True Branch", "Node ID for true branch", false),
			"false_branch": models.NewStringSchema("False Branch", "Node ID for false branch", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *ConditionNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Condition Output",
		"Output from condition evaluation",
		[]string{"result"},
		map[string]*models.JSONSchema{
			"result": models.NewBooleanSchema("Result", "Evaluation result (true/false)", false),
			"expression": models.NewStringSchema("Expression", "Evaluated expression", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *ConditionNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *ConditionNodeExecutor) SupportsStreaming() bool {
	return false
}
