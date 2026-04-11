// Package types provides marketplace type definitions for different resource types
package types

import (
	"encoding/json"
)

// MCPTransportType represents MCP transport types
type MCPTransportType string

const (
	// MCPTransportTypeStdio - Standard I/O transport
	MCPTransportTypeStdio MCPTransportType = "stdio"
	// MCPTransportTypeHTTP - HTTP transport
	MCPTransportTypeHTTP MCPTransportType = "http"
	// MCPTransportTypeSSE - Server-Sent Events transport
	MCPTransportTypeSSE MCPTransportType = "sse"
	// MCPTransportTypeWebSocket - WebSocket transport
	MCPTransportTypeWebSocket MCPTransportType = "websocket"
)

// MCPMetadata represents MCP (Model Context Protocol) server specific metadata
type MCPMetadata struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Transport   MCPTransport      `json:"transport"`
	Tools       []MCPTool         `json:"tools"`
	Resources   []MCPResource     `json:"resources,omitempty"`
	Prompts     []MCPPrompt       `json:"prompts,omitempty"`
	Config      MCPConfig         `json:"config"`
}

// MCPTransport represents MCP transport configuration
type MCPTransport struct {
	Type MCPTransportType `json:"type"`
	URL  string           `json:"url,omitempty"`
	Port int              `json:"port,omitempty"`
}

// MCPTool represents an MCP tool
type MCPTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  MCPParameters          `json:"parameters"`
	Returns     MCPReturn              `json:"returns"`
	Examples    []MCPToolExample       `json:"examples,omitempty"`
}

// MCPParameters represents tool parameters
type MCPParameters struct {
	Type       string                     `json:"type"`
	Properties map[string]MCPParameter    `json:"properties"`
	Required   []string                   `json:"required,omitempty"`
}

// MCPParameter represents a single parameter
type MCPParameter struct {
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Enum        []string    `json:"enum,omitempty"`
	Default     interface{} `json:"default,omitempty"`
}

// MCPReturn represents tool return type
type MCPReturn struct {
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
}

// MCPToolExample represents a tool usage example
type MCPToolExample struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Output      map[string]interface{} `json:"output"`
}

// MCPResource represents an MCP resource
type MCPResource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MIMEType    string `json:"mime_type,omitempty"`
}

// MCPPrompt represents an MCP prompt
type MCPPrompt struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Arguments   []MCPPromptArg  `json:"arguments,omitempty"`
	Template    string          `json:"template"`
}

// MCPPromptArg represents a prompt argument
type MCPPromptArg struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     string `json:"default,omitempty"`
}

// MCPConfig represents MCP server configuration
type MCPConfig struct {
	Environment map[string]string `json:"environment,omitempty"`
	WorkingDir  string           `json:"working_dir,omitempty"`
	Command     string           `json:"command,omitempty"`
	Args        []string         `json:"args,omitempty"`
}

// ToJSON converts MCPMetadata to JSON
func (m *MCPMetadata) ToJSON() json.RawMessage {
	data, _ := json.Marshal(m)
	return data
}

// MCPMetadataFromJSON parses JSON to MCPMetadata
func MCPMetadataFromJSON(data json.RawMessage) (*MCPMetadata, error) {
	var metadata MCPMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}
