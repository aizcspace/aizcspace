// Package mcp provides MCP (Model Context Protocol) Gateway support
// Enables AI models to discover and invoke tools through a standardized protocol
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Gateway provides MCP protocol support for the AI Gateway
type Gateway struct {
	config       *GatewayConfig
	toolRegistry *ToolRegistry
	servers      map[string]*ServerConnection
	sessions     map[string]*Session
	mu           sync.RWMutex
}

// GatewayConfig configures the MCP Gateway
type GatewayConfig struct {
	// Server configuration
	ServerName    string        `json:"server_name"`
	ServerVersion string        `json:"server_version"`
	ProtocolVersion string      `json:"protocol_version"`
	
	// Timeouts
	ToolTimeout       time.Duration `json:"tool_timeout"`
	ConnectionTimeout time.Duration `json:"connection_timeout"`
	
	// Limits
	MaxToolsPerServer   int `json:"max_tools_per_server"`
	MaxConcurrentCalls  int `json:"max_concurrent_calls"`
	
	// Security
	RequireAuth     bool   `json:"require_auth"`
	AllowedOrigins  []string `json:"allowed_origins"`
}

// DefaultGatewayConfig returns default MCP gateway configuration
func DefaultGatewayConfig() *GatewayConfig {
	return &GatewayConfig{
		ServerName:          "gaas-mcp-gateway",
		ServerVersion:       "1.0.0",
		ProtocolVersion:     "2024-11-05",
		ToolTimeout:         30 * time.Second,
		ConnectionTimeout:   10 * time.Second,
		MaxToolsPerServer:   100,
		MaxConcurrentCalls:  10,
		RequireAuth:         true,
	}
}

// NewGateway creates a new MCP gateway
func NewGateway(config *GatewayConfig) *Gateway {
	if config == nil {
		config = DefaultGatewayConfig()
	}
	
	return &Gateway{
		config:       config,
		toolRegistry: NewToolRegistry(),
		servers:      make(map[string]*ServerConnection),
		sessions:     make(map[string]*Session),
	}
}

// ToolRegistry manages registered MCP tools
type ToolRegistry struct {
	tools   map[string]*Tool
	servers map[string][]string // server_id -> []tool_name
	mu      sync.RWMutex
}

// Tool represents an MCP tool
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema InputSchema            `json:"inputSchema"`
	Server      string                 `json:"server"` // Server that provides this tool
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// InputSchema defines the expected input for a tool
type InputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]Property    `json:"properties"`
	Required   []string               `json:"required"`
}

// Property defines a property in the input schema
type Property struct {
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Enum        []string    `json:"enum,omitempty"`
	Default     interface{} `json:"default,omitempty"`
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools:   make(map[string]*Tool),
		servers: make(map[string][]string),
	}
}

// Register registers a tool
func (tr *ToolRegistry) Register(tool *Tool) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	
	if tool.Name == "" {
		return errors.New("tool name is required")
	}
	
	tr.tools[tool.Name] = tool
	tr.servers[tool.Server] = append(tr.servers[tool.Server], tool.Name)
	
	return nil
}

// Unregister removes a tool
func (tr *ToolRegistry) Unregister(name string) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	
	tool, exists := tr.tools[name]
	if !exists {
		return fmt.Errorf("tool not found: %s", name)
	}
	
	delete(tr.tools, name)
	
	// Remove from server mapping
	if tools, ok := tr.servers[tool.Server]; ok {
		filtered := make([]string, 0, len(tools)-1)
		for _, t := range tools {
			if t != name {
				filtered = append(filtered, t)
			}
		}
		tr.servers[tool.Server] = filtered
	}
	
	return nil
}

// Get retrieves a tool by name
func (tr *ToolRegistry) Get(name string) (*Tool, error) {
	tr.mu.RLock()
	defer tr.mu.RUnlock()
	
	tool, exists := tr.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	return tool, nil
}

// List returns all registered tools
func (tr *ToolRegistry) List() []*Tool {
	tr.mu.RLock()
	defer tr.mu.RUnlock()
	
	tools := make([]*Tool, 0, len(tr.tools))
	for _, tool := range tr.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ListByServer returns tools for a specific server
func (tr *ToolRegistry) ListByServer(serverID string) []*Tool {
	tr.mu.RLock()
	defer tr.mu.RUnlock()
	
	toolNames := tr.servers[serverID]
	tools := make([]*Tool, 0, len(toolNames))
	for _, name := range toolNames {
		if tool, exists := tr.tools[name]; exists {
			tools = append(tools, tool)
		}
	}
	return tools
}

// ServerConnection represents a connection to an MCP server
type ServerConnection struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     ServerType             `json:"type"`
	Endpoint string                 `json:"endpoint"`
	Config   map[string]interface{} `json:"config"`
	Status   ServerStatus           `json:"status"`
	Tools    []string               `json:"tools"`
	Client   MCPClient              `json:"-"`
}

// ServerType defines the type of MCP server
type ServerType string

const (
	ServerTypeSTDIO   ServerType = "stdio"
	ServerTypeHTTP    ServerType = "http"
	ServerTypeSSE     ServerType = "sse"
)

// ServerStatus represents the connection status
type ServerStatus string

const (
	ServerStatusConnected    ServerStatus = "connected"
	ServerStatusDisconnected ServerStatus = "disconnected"
	ServerStatusError        ServerStatus = "error"
)

// MCPClient defines the interface for MCP server communication
type MCPClient interface {
	// Initialize initializes the connection
	Initialize(ctx context.Context) error
	
	// CallTool invokes a tool on the server
	CallTool(ctx context.Context, name string, args map[string]interface{}) (*ToolResult, error)
	
	// ListTools returns available tools from the server
	ListTools(ctx context.Context) ([]*Tool, error)
	
	// Close closes the connection
	Close() error
}

// ToolResult represents the result of a tool call
type ToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError"`
}

// Content represents content in a tool result
type Content struct {
	Type     string `json:"type"` // "text", "image", "resource"
	Text     string `json:"text,omitempty"`
	Data     []byte `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// Session represents an MCP session
type Session struct {
	ID        string                 `json:"id"`
	UserID    string                 `json:"user_id"`
	Tools     []string               `json:"tools"`
	Context   map[string]interface{} `json:"context"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// RegisterServer registers a new MCP server
func (g *Gateway) RegisterServer(conn *ServerConnection) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if conn.ID == "" {
		return errors.New("server ID is required")
	}
	
	// Initialize connection
	ctx, cancel := context.WithTimeout(context.Background(), g.config.ConnectionTimeout)
	defer cancel()
	
	if err := conn.Client.Initialize(ctx); err != nil {
		conn.Status = ServerStatusError
		return fmt.Errorf("failed to initialize server: %w", err)
	}
	
	// List available tools
	tools, err := conn.Client.ListTools(ctx)
	if err != nil {
		conn.Status = ServerStatusError
		return fmt.Errorf("failed to list tools: %w", err)
	}
	
	// Register tools
	for _, tool := range tools {
		tool.Server = conn.ID
		if err := g.toolRegistry.Register(tool); err != nil {
			// Log error but continue
			continue
		}
		conn.Tools = append(conn.Tools, tool.Name)
	}
	
	conn.Status = ServerStatusConnected
	g.servers[conn.ID] = conn
	
	return nil
}

// UnregisterServer removes a server and its tools
func (g *Gateway) UnregisterServer(serverID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	conn, exists := g.servers[serverID]
	if !exists {
		return fmt.Errorf("server not found: %s", serverID)
	}
	
	// Unregister all tools
	for _, toolName := range conn.Tools {
		g.toolRegistry.Unregister(toolName)
	}
	
	// Close connection
	if conn.Client != nil {
		conn.Client.Close()
	}
	
	delete(g.servers, serverID)
	return nil
}

// GetServer retrieves a server by ID
func (g *Gateway) GetServer(id string) (*ServerConnection, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	conn, exists := g.servers[id]
	if !exists {
		return nil, fmt.Errorf("server not found: %s", id)
	}
	return conn, nil
}

// ListServers returns all registered servers
func (g *Gateway) ListServers() []*ServerConnection {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	servers := make([]*ServerConnection, 0, len(g.servers))
	for _, conn := range g.servers {
		servers = append(servers, conn)
	}
	return servers
}

// CallTool invokes a tool
func (g *Gateway) CallTool(ctx context.Context, sessionID, toolName string, args map[string]interface{}) (*ToolResult, error) {
	// Get tool
	tool, err := g.toolRegistry.Get(toolName)
	if err != nil {
		return nil, err
	}
	
	// Get server
	g.mu.RLock()
	conn, exists := g.servers[tool.Server]
	g.mu.RUnlock()
	
	if !exists {
		return nil, fmt.Errorf("server not found: %s", tool.Server)
	}
	
	// Validate arguments against schema
	if err := validateArgs(tool.InputSchema, args); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	
	// Call tool with timeout
	ctx, cancel := context.WithTimeout(ctx, g.config.ToolTimeout)
	defer cancel()
	
	return conn.Client.CallTool(ctx, toolName, args)
}

// validateArgs validates arguments against the input schema
func validateArgs(schema InputSchema, args map[string]interface{}) error {
	// Check required fields
	for _, required := range schema.Required {
		if _, exists := args[required]; !exists {
			return fmt.Errorf("missing required field: %s", required)
		}
	}
	
	// Validate types (simplified - would need full JSON Schema validation)
	for key, value := range args {
		prop, exists := schema.Properties[key]
		if !exists {
			return fmt.Errorf("unknown field: %s", key)
		}
		
		// Check enum
		if len(prop.Enum) > 0 {
			valid := false
			for _, enum := range prop.Enum {
				if enum == value {
					valid = true
					break
				}
			}
			if !valid {
				return fmt.Errorf("invalid value for %s: %v", key, value)
			}
		}
	}
	
	return nil
}

// CreateSession creates a new MCP session
func (g *Gateway) CreateSession(userID string, tools []string) (*Session, error) {
	session := &Session{
		ID:        generateSessionID(),
		UserID:    userID,
		Tools:     tools,
		Context:   make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	g.mu.Lock()
	g.sessions[session.ID] = session
	g.mu.Unlock()
	
	return session, nil
}

// GetSession retrieves a session
func (g *Gateway) GetSession(id string) (*Session, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	session, exists := g.sessions[id]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", id)
	}
	return session, nil
}

// DeleteSession removes a session
func (g *Gateway) DeleteSession(id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	delete(g.sessions, id)
	return nil
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

// GetToolsForModel returns available tools formatted for an LLM
func (g *Gateway) GetToolsForModel(sessionID string) ([]map[string]interface{}, error) {
	var tools []*Tool
	
	if sessionID != "" {
		// Get session-specific tools
		session, err := g.GetSession(sessionID)
		if err != nil {
			return nil, err
		}
		
		for _, toolName := range session.Tools {
			tool, err := g.toolRegistry.Get(toolName)
			if err == nil {
				tools = append(tools, tool)
			}
		}
	} else {
		// Get all tools
		tools = g.toolRegistry.List()
	}

	// Format for LLM
	result := make([]map[string]interface{}, 0, len(tools))
	for _, tool := range tools {
		result = append(result, map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters":  tool.InputSchema,
			},
		})
	}
	
	return result, nil
}

// HandleToolCall handles a tool call from an LLM
func (g *Gateway) HandleToolCall(ctx context.Context, sessionID string, call ToolCall) (*ToolResult, error) {
	// Parse arguments
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		return nil, fmt.Errorf("failed to parse arguments: %w", err)
	}
	
	// Call the tool
	return g.CallTool(ctx, sessionID, call.Name, args)
}

// ToolCall represents a tool call from an LLM
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
