// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"
	"strings"

	"gaas-platform/backend/internal/workflow/models"
)

// CodeNodeExecutor executes code nodes
type CodeNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewCodeNodeExecutor creates a new code node executor
func NewCodeNodeExecutor() *CodeNodeExecutor {
	return &CodeNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *CodeNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeCode
}

// Execute executes the code node
func (e *CodeNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get language
	language, _ := models.GetConfigString(config, "language", false)
	if language == "" {
		language = "javascript"
	}

	// Get code
	code, err := models.GetConfigString(config, "code", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Resolve variables in code
	if execCtx != nil {
		code = execCtx.ResolveTemplate(code)
	}

	// Get input variables
	inputVars, _ := models.GetConfigObject(config, "input_variables", false)
	if inputVars == nil {
		inputVars = make(map[string]interface{})
	}

	// For now, return a placeholder result
	// In production, this would execute the code in a sandboxed environment
	return models.NewExecutionResult(map[string]interface{}{
		"language": language,
		"code": code,
		"input_variables": inputVars,
		"output": fmt.Sprintf("Code execution for %s is not implemented in this version", language),
		"note": "Code execution requires a sandboxed runtime environment",
	})
}

// ValidateConfig validates the node configuration
func (e *CodeNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "code", true); err != nil {
		return err
	}

	language, _ := models.GetConfigString(config, "language", false)
	if language != "" {
		supportedLanguages := []string{"javascript", "python", "go", "shell", "bash"}
		found := false
		for _, l := range supportedLanguages {
			if strings.ToLower(language) == l {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unsupported language: %s", language)
		}
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *CodeNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Code Input",
		"Input for code execution node",
		[]string{"code"},
		map[string]*models.JSONSchema{
			"language": models.NewStringSchema("Language", "Programming language (javascript, python, go, shell)", false),
			"code":     models.NewStringSchema("Code", "Code to execute", true),
			"input_variables": models.NewObjectSchema("Input Variables", "Variables to pass to the code", []string{}, nil),
			"timeout":  models.NewNumberSchema("Timeout", "Execution timeout in seconds", nil, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *CodeNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Code Output",
		"Code execution result",
		[]string{},
		map[string]*models.JSONSchema{
			"language": models.NewStringSchema("Language", "Programming language used", false),
			"output":   models.NewStringSchema("Output", "Execution output", false),
			"error":    models.NewStringSchema("Error", "Error message if execution failed", false),
			"result":   models.NewObjectSchema("Result", "Execution result object", []string{}, nil),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *CodeNodeExecutor) IsAsync() bool {
	return true
}

// SupportsStreaming returns whether this executor supports streaming
func (e *CodeNodeExecutor) SupportsStreaming() bool {
	return false
}
