// Package nodes provides workflow node executors
package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// MCPNodeExecutor executes MCP (Model Context Protocol) tool nodes
type MCPNodeExecutor struct {
	httpClient *http.Client
}

// NewMCPNodeExecutor creates a new MCP node executor
func NewMCPNodeExecutor() *MCPNodeExecutor {
	return &MCPNodeExecutor{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewMCPNodeExecutorWithClient creates a new MCP node executor with a custom HTTP client
func NewMCPNodeExecutorWithClient(client *http.Client) *MCPNodeExecutor {
	return &MCPNodeExecutor{
		httpClient: client,
	}
}

// GetType returns the node type
func (e *MCPNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeMCP
}

// Execute executes the MCP node
func (e *MCPNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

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
	timeoutSec, _ := models.GetConfigInt(config, "timeout", false, 30)
	timeout := time.Duration(timeoutSec) * time.Second
	if timeout < 5*time.Second {
		timeout = 5 * time.Second
	}
	if timeout > 300*time.Second {
		timeout = 300 * time.Second
	}

	// Build JSON-RPC request for MCP tool call
	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      toolName,
			"arguments": parameters,
		},
		"id": node.ID + "_" + fmt.Sprintf("%d", time.Now().Unix()),
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_BUILD_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "POST", serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_BUILD_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))).WithDuration(time.Since(startTime))
	}

	var rpcResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return models.NewExecutionFailure(node.ID, "RESPONSE_PARSE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Check for JSON-RPC error
	if rpcErr, ok := rpcResp["error"].(map[string]interface{}); ok {
		code := getFloatField(rpcErr, "code")
		msg := getStringField(rpcErr, "message")
		return models.NewExecutionFailure(node.ID, "MCP_ERROR", fmt.Sprintf("code=%.0f: %s", code, msg)).WithDuration(time.Since(startTime))
	}

	// Extract result from JSON-RPC response
	var resultData map[string]interface{}
	if result, ok := rpcResp["result"].(map[string]interface{}); ok {
		resultData = result
	} else {
		resultData = map[string]interface{}{"raw": rpcResp["result"]}
	}

	duration := time.Since(startTime)

	return models.NewExecutionResult(map[string]interface{}{
		"server_url": serverURL,
		"tool_name":  toolName,
		"parameters": parameters,
		"timeout":    timeoutSec,
		"result":     resultData,
	}).WithDuration(duration)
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
