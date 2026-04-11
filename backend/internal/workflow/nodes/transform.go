// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gaas-platform/backend/internal/workflow/models"
)

// TransformNodeExecutor executes data transformation nodes
type TransformNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewTransformNodeExecutor creates a new transform node executor
func NewTransformNodeExecutor() *TransformNodeExecutor {
	return &TransformNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *TransformNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeTransform
}

// Execute executes the transform node
func (e *TransformNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get transformation type
	transformType, _ := models.GetConfigString(config, "transform_type", false)
	if transformType == "" {
		transformType = "template"
	}

	// Get input data
	inputData, _ := models.GetConfigValue(config, "input", false)

	// If input is a string reference, resolve it
	if strInput, ok := inputData.(string); ok && execCtx != nil {
		resolved, err := execCtx.ResolveValue(strInput)
		if err == nil && resolved != nil {
			inputData = resolved
		}
	}

	// Get from previous node if input not set
	if inputData == nil && execCtx != nil {
		if execCtx.Workflow != nil {
			for _, edge := range execCtx.Workflow.Edges {
				if edge.Target == node.ID {
					if output, ok := execCtx.GetNodeOutput(edge.Source); ok {
						inputData = output
						break
					}
				}
			}
		}
	}

	// Get transformation configuration
	transformConfig, _ := models.GetConfigObject(config, "config", false)
	if transformConfig == nil {
		transformConfig = make(map[string]interface{})
	}

	// Perform transformation based on type
	var result interface{}
	switch transformType {
	case "template":
		result = e.transformTemplate(inputData, transformConfig, execCtx)
	case "json":
		result = e.transformJSON(inputData, transformConfig)
	case "map":
		result = e.transformMap(inputData, transformConfig, execCtx)
	case "filter":
		result = e.transformFilter(inputData, transformConfig)
	case "aggregate":
		result = e.transformAggregate(inputData, transformConfig)
	default:
		result = inputData
	}

	return models.NewExecutionResult(map[string]interface{}{
		"transform_type": transformType,
		"input":          inputData,
		"result":         result,
	})
}

// transformTemplate performs template-based transformation
func (e *TransformNodeExecutor) transformTemplate(input interface{}, config map[string]interface{}, execCtx *models.ExecutionContext) interface{} {
	template, _ := config["template"].(string)
	if template == "" {
		return input
	}

	if execCtx != nil {
		template = execCtx.ResolveTemplate(template)
	}

	// Simple template replacement
	result := template
	if inputMap, ok := input.(map[string]interface{}); ok {
		for key, value := range inputMap {
			placeholder := fmt.Sprintf("{{%s}}", key)
			result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
		}
	}

	return result
}

// transformJSON performs JSON transformation
func (e *TransformNodeExecutor) transformJSON(input interface{}, config map[string]interface{}) interface{} {
	operation, _ := config["operation"].(string)

	switch operation {
	case "parse":
		if str, ok := input.(string); ok {
			var result interface{}
			if err := json.Unmarshal([]byte(str), &result); err == nil {
				return result
			}
		}
		return input
	case "stringify":
		if data, err := json.Marshal(input); err == nil {
			return string(data)
		}
		return input
	default:
		return input
	}
}

// transformMap performs mapping transformation
func (e *TransformNodeExecutor) transformMap(input interface{}, config map[string]interface{}, execCtx *models.ExecutionContext) interface{} {
	mappings, _ := config["mappings"].(map[string]interface{})
	if mappings == nil {
		return input
	}

	result := make(map[string]interface{})
	inputMap, _ := input.(map[string]interface{})

	for key, value := range mappings {
		if strValue, ok := value.(string); ok {
			// Check if it's a reference to input field
			if strings.HasPrefix(strValue, "$") {
				fieldName := strings.TrimPrefix(strValue, "$.")
				if inputMap != nil {
					result[key] = inputMap[fieldName]
				}
			} else if execCtx != nil {
				result[key] = execCtx.ResolveTemplate(strValue)
			} else {
				result[key] = value
			}
		} else {
			result[key] = value
		}
	}

	return result
}

// transformFilter performs filtering transformation
func (e *TransformNodeExecutor) transformFilter(input interface{}, config map[string]interface{}) interface{} {
	condition, _ := config["condition"].(string)
	if condition == "" {
		return input
	}

	inputArray, ok := input.([]interface{})
	if !ok {
		return input
	}

	// Simple filter - return all for now
	// In production, this would evaluate the condition for each item
	_ = condition
	return inputArray
}

// transformAggregate performs aggregation transformation
func (e *TransformNodeExecutor) transformAggregate(input interface{}, config map[string]interface{}) interface{} {
	operation, _ := config["operation"].(string)
	if operation == "" {
		operation = "count"
	}

	inputArray, ok := input.([]interface{})
	if !ok {
		return input
	}

	switch operation {
	case "count":
		return int64(len(inputArray))
	case "sum":
		var sum float64
		for _, item := range inputArray {
			if num, ok := item.(float64); ok {
				sum += num
			} else if num, ok := item.(int64); ok {
				sum += float64(num)
			}
		}
		return sum
	case "first":
		if len(inputArray) > 0 {
			return inputArray[0]
		}
		return nil
	case "last":
		if len(inputArray) > 0 {
			return inputArray[len(inputArray)-1]
		}
		return nil
	default:
		return inputArray
	}
}

// ValidateConfig validates the node configuration
func (e *TransformNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	transformType, _ := models.GetConfigString(config, "transform_type", false)
	if transformType == "" {
		transformType = "template"
	}

	validTypes := []string{"template", "json", "map", "filter", "aggregate"}
	found := false
	for _, t := range validTypes {
		if t == transformType {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid transform_type: %s", transformType)
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *TransformNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Transform Input",
		"Input for data transformation node",
		[]string{},
		map[string]*models.JSONSchema{
			"transform_type": models.NewStringSchema("Transform Type", "Type of transformation (template, json, map, filter, aggregate)", false),
			"input":          models.NewObjectSchema("Input", "Input data to transform", []string{}, nil),
			"config":         models.NewObjectSchema("Config", "Transformation configuration", []string{}, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *TransformNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Transform Output",
		"Transformed data",
		[]string{"transform_type", "result"},
		map[string]*models.JSONSchema{
			"transform_type": models.NewStringSchema("Transform Type", "Type of transformation applied", false),
			"input":          models.NewObjectSchema("Input", "Original input data", []string{}, nil),
			"result":         models.NewObjectSchema("Result", "Transformed result", []string{}, nil),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *TransformNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *TransformNodeExecutor) SupportsStreaming() bool {
	return false
}
