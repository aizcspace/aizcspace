// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/workflow/models"
)

// LoopNodeExecutor executes loop nodes
type LoopNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewLoopNodeExecutor creates a new loop node executor
func NewLoopNodeExecutor() *LoopNodeExecutor {
	return &LoopNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *LoopNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeLoop
}

// Execute executes the loop node
func (e *LoopNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get loop type
	loopType, _ := models.GetConfigString(config, "loop_type", false)
	if loopType == "" {
		loopType = "for_each"
	}

	switch loopType {
	case "for_each":
		return e.executeForEach(ctx, execCtx, node, config)
	case "while":
		return e.executeWhile(ctx, execCtx, node, config)
	case "repeat":
		return e.executeRepeat(ctx, execCtx, node, config)
	default:
		return models.NewExecutionFailure(node.ID, "INVALID_LOOP_TYPE", fmt.Sprintf("Unknown loop type: %s", loopType))
	}
}

// executeForEach executes a for-each loop
func (e *LoopNodeExecutor) executeForEach(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	items, err := models.GetConfigArray(config, "items", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", "items array is required for for_each loop")
	}

	itemVar, _ := models.GetConfigString(config, "item_variable", false)
	if itemVar == "" {
		itemVar = "item"
	}

	results := make([]interface{}, 0, len(items))
	
	for i, item := range items {
		// Set current item in context
		if execCtx != nil {
			execCtx.SetVariable(itemVar, item)
			execCtx.SetVariable(fmt.Sprintf("%s_index", itemVar), int64(i))
		}
		results = append(results, item)
	}

	return models.NewExecutionResult(map[string]interface{}{
		"results": results,
		"count": int64(len(items)),
		"item_variable": itemVar,
	})
}

// executeWhile executes a while loop
func (e *LoopNodeExecutor) executeWhile(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	condition, _ := models.GetConfigString(config, "condition", false)
	maxIterations, _ := models.GetConfigInt(config, "max_iterations", false, 100)

	return models.NewExecutionResult(map[string]interface{}{
		"condition": condition,
		"max_iterations": maxIterations,
		"iterations": int64(0),
		"note": "While loop execution is handled by the workflow engine",
	})
}

// executeRepeat executes a repeat loop
func (e *LoopNodeExecutor) executeRepeat(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	count, err := models.GetConfigInt(config, "count", true, 0)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", "count is required for repeat loop")
	}

	return models.NewExecutionResult(map[string]interface{}{
		"count": count,
		"note": "Repeat loop execution is handled by the workflow engine",
	})
}

// ValidateConfig validates the node configuration
func (e *LoopNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	loopType, _ := models.GetConfigString(config, "loop_type", false)
	if loopType == "" {
		loopType = "for_each"
	}

	switch loopType {
	case "for_each":
		if _, err := models.GetConfigArray(config, "items", true); err != nil {
			return err
		}
	case "while":
		if _, err := models.GetConfigString(config, "condition", true); err != nil {
			return err
		}
	case "repeat":
		if _, err := models.GetConfigInt(config, "count", true, 0); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid loop_type: %s", loopType)
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *LoopNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Loop Input",
		"Input for loop node",
		[]string{},
		map[string]*models.JSONSchema{
			"loop_type": models.NewStringSchema("Loop Type", "Type of loop (for_each, while, repeat)", false),
			"items": models.NewArraySchema("Items", "Items to iterate over (for for_each)", nil),
			"condition": models.NewStringSchema("Condition", "Loop condition (for while)", false),
			"count": models.NewNumberSchema("Count", "Number of iterations (for repeat)", nil, nil),
			"item_variable": models.NewStringSchema("Item Variable", "Variable name for current item", false),
			"max_iterations": models.NewNumberSchema("Max Iterations", "Maximum number of iterations", nil, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *LoopNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Loop Output",
		"Output from loop execution",
		[]string{},
		map[string]*models.JSONSchema{
			"results": models.NewArraySchema("Results", "Results from each iteration", nil),
			"count": models.NewNumberSchema("Count", "Number of iterations", nil, nil),
			"item_variable": models.NewStringSchema("Item Variable", "Variable name used for items", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *LoopNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *LoopNodeExecutor) SupportsStreaming() bool {
	return false
}
