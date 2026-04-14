// Package mcp provides MCP server management for workspace
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// Manager provides MCP server management functionality
type Manager struct {
	serverRepo repository.MCPServerRepository
}

// NewManager creates a new MCP manager
func NewManager(serverRepo repository.MCPServerRepository) *Manager {
	return &Manager{
		serverRepo: serverRepo,
	}
}

// CreateServerRequest contains MCP server creation parameters
type CreateServerRequest struct {
	WorkspaceID string           `json:"workspace_id" binding:"required"`
	Name        string           `json:"name" binding:"required,max=128"`
	Description string           `json:"description" binding:"max=512"`
	Type        types.MCPServerType `json:"type" binding:"required"`
	Transport   types.MCPTransport  `json:"transport" binding:"required"`
	Endpoint    string           `json:"endpoint" binding:"max=512"`
	Command     string           `json:"command" binding:"max=512"`
	Args        []string         `json:"args"`
	Env         []types.MCPEnv   `json:"env"`
}

// CreateServer creates a new MCP server configuration
func (m *Manager) CreateServer(ctx context.Context, req *CreateServerRequest) (*types.MCPServer, error) {
	server := &types.MCPServer{
		ID:          generateID("mcp"),
		WorkspaceID: req.WorkspaceID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Transport:   req.Transport,
		Endpoint:    req.Endpoint,
		Command:     req.Command,
		Args:        req.Args,
		Env:         req.Env,
		Enabled:     true,
		Status:      types.MCPStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := m.serverRepo.Create(ctx, server); err != nil {
		return nil, fmt.Errorf("failed to create MCP server: %w", err)
	}

	return server, nil
}

// GetServer retrieves an MCP server by ID
func (m *Manager) GetServer(ctx context.Context, id string) (*types.MCPServer, error) {
	server, err := m.serverRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP server: %w", err)
	}
	if server == nil {
		return nil, fmt.Errorf("MCP server not found")
	}
	return server, nil
}

// GetServers retrieves all MCP servers for a workspace
func (m *Manager) GetServers(ctx context.Context, workspaceID string) ([]types.MCPServer, error) {
	return m.serverRepo.GetByWorkspace(ctx, workspaceID)
}

// UpdateServerRequest contains MCP server update parameters
type UpdateServerRequest struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Endpoint    *string         `json:"endpoint,omitempty"`
	Command     *string         `json:"command,omitempty"`
	Args        []string        `json:"args,omitempty"`
	Env         []types.MCPEnv  `json:"env,omitempty"`
	Enabled     *bool           `json:"enabled,omitempty"`
}

// UpdateServer updates an MCP server configuration
func (m *Manager) UpdateServer(ctx context.Context, id string, req *UpdateServerRequest) (*types.MCPServer, error) {
	server, err := m.serverRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP server: %w", err)
	}
	if server == nil {
		return nil, fmt.Errorf("MCP server not found")
	}

	if req.Name != nil {
		server.Name = *req.Name
	}
	if req.Description != nil {
		server.Description = *req.Description
	}
	if req.Endpoint != nil {
		server.Endpoint = *req.Endpoint
	}
	if req.Command != nil {
		server.Command = *req.Command
	}
	if req.Args != nil {
		server.Args = req.Args
	}
	if req.Env != nil {
		server.Env = req.Env
	}
	if req.Enabled != nil {
		server.Enabled = *req.Enabled
		if !*req.Enabled {
			server.Status = types.MCPStatusDisabled
		} else {
			server.Status = types.MCPStatusPending
		}
	}

	server.UpdatedAt = time.Now()

	if err := m.serverRepo.Update(ctx, server); err != nil {
		return nil, fmt.Errorf("failed to update MCP server: %w", err)
	}

	return server, nil
}

// DeleteServer deletes an MCP server
func (m *Manager) DeleteServer(ctx context.Context, id string) error {
	return m.serverRepo.Delete(ctx, id)
}

// UpdateServerStatus updates an MCP server's status
func (m *Manager) UpdateServerStatus(ctx context.Context, id string, status types.MCPStatus) error {
	return m.serverRepo.UpdateStatus(ctx, id, status)
}

// UpdateServerConnected updates the last connected timestamp
func (m *Manager) UpdateServerConnected(ctx context.Context, id string) error {
	return m.serverRepo.UpdateLastConnected(ctx, id)
}

// ListToolsRequest contains tool listing parameters
type ListToolsRequest struct {
	WorkspaceID string `json:"workspace_id" binding:"required"`
}

// ListToolsResponse represents the list of available tools
type ListToolsResponse struct {
	Tools []types.MCPTool `json:"tools"`
}

// ListTools lists all available tools from active MCP servers
func (m *Manager) ListTools(ctx context.Context, req *ListToolsRequest) (*ListToolsResponse, error) {
	servers, err := m.serverRepo.GetByWorkspace(ctx, req.WorkspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP servers: %w", err)
	}

	var allTools []types.MCPTool
	for _, server := range servers {
		if !server.Enabled || server.Status != types.MCPStatusActive {
			continue
		}
		allTools = append(allTools, server.Tools...)
	}

	return &ListToolsResponse{
		Tools: allTools,
	}, nil
}

// CallToolRequest contains tool call parameters
type CallToolRequest struct {
	WorkspaceID string                 `json:"workspace_id" binding:"required"`
	ServerID    string                 `json:"server_id" binding:"required"`
	ToolName    string                 `json:"tool_name" binding:"required"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// CallToolResponse represents tool call response
type CallToolResponse struct {
	Result interface{} `json:"result"`
	Error  string      `json:"error,omitempty"`
}

// CallTool calls an MCP tool via the configured transport
func (m *Manager) CallTool(ctx context.Context, req *CallToolRequest) (*CallToolResponse, error) {
	server, err := m.serverRepo.GetByID(ctx, req.ServerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP server: %w", err)
	}
	if server == nil {
		return nil, fmt.Errorf("MCP server not found")
	}
	if !server.Enabled {
		return nil, fmt.Errorf("MCP server is disabled")
	}

	// For HTTP/SSE transports, attempt to call the tool endpoint
	if server.Transport == types.MCPTransportHTTP || server.Transport == types.MCPTransportSSE {
		if server.Endpoint == "" {
			return nil, fmt.Errorf("MCP server endpoint not configured")
		}
		return m.callToolHTTP(ctx, server, req)
	}

	// stdio transport not yet implemented
	return nil, fmt.Errorf("MCP transport %s not yet supported for tool calls", server.Transport)
}

// callToolHTTP sends an HTTP POST request to the MCP server tool endpoint
func (m *Manager) callToolHTTP(ctx context.Context, server *types.MCPServer, req *CallToolRequest) (*CallToolResponse, error) {
	endpoint := server.Endpoint
	if !strings.HasSuffix(endpoint, "/") {
		endpoint += "/"
	}

	// Build request body (JSON-RPC 2.0 style)
	body := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      req.ToolName,
			"arguments": req.Parameters,
		},
		"id": fmt.Sprintf("%s_%d", req.ToolName, time.Now().UnixNano()),
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tool call request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("MCP tool call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read MCP response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MCP server returned HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return &CallToolResponse{Result: string(respBody)}, nil
	}

	// Extract result from JSON-RPC response
	if res, ok := result["result"]; ok {
		return &CallToolResponse{Result: res}, nil
	}
	if rpcErr, ok := result["error"]; ok {
		return &CallToolResponse{Result: result, Error: fmt.Sprintf("MCP error: %v", rpcErr)}, nil
	}

	return &CallToolResponse{Result: result}, nil
}

// TestConnection tests the connection to an MCP server
func (m *Manager) TestConnection(ctx context.Context, id string) error {
	server, err := m.serverRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get MCP server: %w", err)
	}
	if server == nil {
		return fmt.Errorf("MCP server not found")
	}

	var status types.MCPStatus
	var statusErr error

	switch server.Transport {
	case types.MCPTransportHTTP, types.MCPTransportSSE:
		status, statusErr = m.testHTTPConnection(ctx, server)
	case types.MCPTransportStdio:
		status, statusErr = m.testStdioConnection(server)
	default:
		status = types.MCPStatusError
		statusErr = fmt.Errorf("unsupported transport: %s", server.Transport)
	}

	if err := m.serverRepo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("failed to update server status: %w", err)
	}

	if statusErr != nil {
		return statusErr
	}

	return m.serverRepo.UpdateLastConnected(ctx, id)
}

// testHTTPConnection attempts an HTTP GET to verify connectivity
func (m *Manager) testHTTPConnection(ctx context.Context, server *types.MCPServer) (types.MCPStatus, error) {
	if server.Endpoint == "" {
		return types.MCPStatusError, fmt.Errorf("endpoint not configured")
	}

	u, err := url.Parse(server.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return types.MCPStatusError, fmt.Errorf("invalid endpoint URL: %s", server.Endpoint)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.Endpoint, nil)
	if err != nil {
		return types.MCPStatusError, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return types.MCPStatusError, fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	// Accept any 2xx or 404 as "reachable" (MCP servers may not have a root handler)
	if resp.StatusCode < 200 || (resp.StatusCode >= 300 && resp.StatusCode != 404) {
		return types.MCPStatusError, fmt.Errorf("server returned HTTP %d", resp.StatusCode)
	}

	return types.MCPStatusActive, nil
}

// testStdioConnection checks if the configured command exists
func (m *Manager) testStdioConnection(server *types.MCPServer) (types.MCPStatus, error) {
	if server.Command == "" {
		return types.MCPStatusError, fmt.Errorf("command not configured")
	}

	_, err := exec.LookPath(server.Command)
	if err != nil {
		return types.MCPStatusError, fmt.Errorf("command not found in PATH: %s", server.Command)
	}

	return types.MCPStatusActive, nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
