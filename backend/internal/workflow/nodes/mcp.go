// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/workflow/models"
)

// MCPNodeExecutor executes MCP (Model Context Protocol) tool nodes
type MCPNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewMCPNodeExecutor creates a new MCP node executor
func NewMCPNodeExecutor() *MCPNodeExecutor {
	return &MCPNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *MCPNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeMCP
}

// Execute executes the MCP node
func (e *MCPNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get server URL
	serverURL, err := models.GetConfigString(config, "server_url", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Get tool name
	toolName, err := models.GetConfigString(config, "tool_name", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Get tool parameters
	parameters, _ := models.GetConfigObject(config, "parameters", false)
	if parameters == nil {
		parameters = make(map[string]interface{})
	}

	// Resolve variables in parameters
	if execCtx != nil {
		for key, value := range parameters {
			if str, ok := value.(string); ok {
				parameters[key] = execCtx.ResolveTemplate(str)
			}
		}
	}

	// Get timeout
	timeout, _ := models.GetConfigInt(config, "timeout", false, 30)

	// For now, return a placeholder result
	// In production, this would call the MCP server
	return models.NewExecutionResult(map[string]interface{}{
		"server_url": serverURL,
		"tool_name": toolName,
		"parameters": parameters,
		"timeout": timeout,
		"result": map[string]interface{}{
			"status": "success",
			"data": fmt.Sprintf("MCP tool '%s' execution placeholder", toolName),
		},
		"note": "MCP tool execution requires connection to an MCP server",
	})
}

// ValidateConfig validates the node configuration
func (e *MCPNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "server_url", true); err != nil {
		return err
	}

	if _, err := models.GetConfigString(config, "tool_name", true); err != nil {
		return err
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *MCPNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"MCP Input",
		"Input for MCP tool node",
		[]string{"server_url", "tool_name"},
		map[string]*models.JSONSchema{
			"server_url": models.NewStringSchema("Server URL", "URL of the MCP server", true),
			"tool_name":  models.NewStringSchema("Tool Name", "Name of the tool to call", true),
			"parameters": models.NewObjectSchema("Parameters", "Tool parameters", []string{}, nil),
			"timeout":    models.NewNumberSchema("Timeout", "Request timeout in seconds", nil, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *MCPNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"MCP Output",
		"MCP tool execution result",
		[]string{"result"},
		map[string]*models.JSONSchema{
			"server_url": models.NewStringSchema("Server URL", "MCP server URL", false),
			"tool_name":  models.NewStringSchema("Tool Name", "Tool that was called", false),
			"result":     models.NewObjectSchema("Result", "Tool execution result", []string{}, nil),
			"error":      models.NewStringSchema("Error", "Error message if execution failed", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *MCPNodeExecutor) IsAsync() bool {
	return true
}

// SupportsStreaming returns whether this executor supports streaming
func (e *MCPNodeExecutor) SupportsStreaming() bool {
	return false
}
