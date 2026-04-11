// Package models provides node-related interfaces and types
package models

import (
	"context"
	"encoding/json"
	"fmt"
)

// NodeExecutor is the interface for node executors
type NodeExecutor interface {
	// GetType returns the node type this executor handles
	GetType() NodeType

	// Execute executes the node with given context and configuration
	Execute(ctx context.Context, execCtx *ExecutionContext, node *Node, config map[string]interface{}) *ExecutionResult

	// ValidateConfig validates the node configuration
	ValidateConfig(config map[string]interface{}) error

	// GetInputSchema returns the input schema for the node
	GetInputSchema() *JSONSchema

	// GetOutputSchema returns the output schema for the node
	GetOutputSchema() *JSONSchema

	// IsAsync returns whether this executor runs asynchronously
	IsAsync() bool

	// SupportsStreaming returns whether this executor supports streaming
	SupportsStreaming() bool
}

// JSONSchema represents a JSON Schema definition
type JSONSchema struct {
	Type                 string                 `json:"type,omitempty"`
	Title                string                 `json:"title,omitempty"`
	Description          string                 `json:"description,omitempty"`
	Required             []string               `json:"required,omitempty"`
	Properties           map[string]*JSONSchema `json:"properties,omitempty"`
	Items                *JSONSchema            `json:"items,omitempty"`
	Enum                 []interface{}          `json:"enum,omitempty"`
	Default              interface{}            `json:"default,omitempty"`
	Format               string                 `json:"format,omitempty"`
	Pattern              string                 `json:"pattern,omitempty"`
	Minimum              *float64               `json:"minimum,omitempty"`
	Maximum              *float64               `json:"maximum,omitempty"`
	MinLength            *int                   `json:"minLength,omitempty"`
	MaxLength            *int                   `json:"maxLength,omitempty"`
	MinItems             *int                   `json:"minItems,omitempty"`
	MaxItems             *int                   `json:"maxItems,omitempty"`
	AdditionalProperties interface{}            `json:"additionalProperties,omitempty"`
}

// NewStringSchema creates a string schema
func NewStringSchema(title, description string, required bool) *JSONSchema {
	return &JSONSchema{
		Type:        "string",
		Title:       title,
		Description: description,
	}
}

// NewNumberSchema creates a number schema
func NewNumberSchema(title, description string, min, max *float64) *JSONSchema {
	return &JSONSchema{
		Type:        "number",
		Title:       title,
		Description: description,
		Minimum:     min,
		Maximum:     max,
	}
}

// NewBooleanSchema creates a boolean schema
func NewBooleanSchema(title, description string, defaultVal bool) *JSONSchema {
	return &JSONSchema{
		Type:        "boolean",
		Title:       title,
		Description: description,
		Default:     defaultVal,
	}
}

// NewObjectSchema creates an object schema
func NewObjectSchema(title, description string, required []string, properties map[string]*JSONSchema) *JSONSchema {
	return &JSONSchema{
		Type:        "object",
		Title:       title,
		Description: description,
		Required:    required,
		Properties:  properties,
	}
}

// NewArraySchema creates an array schema
func NewArraySchema(title, description string, items *JSONSchema) *JSONSchema {
	return &JSONSchema{
		Type:        "array",
		Title:       title,
		Description: description,
		Items:       items,
	}
}

// NodeExecutorRegistry manages node executors
type NodeExecutorRegistry struct {
	executors map[NodeType]NodeExecutor
}

// NewNodeExecutorRegistry creates a new registry
func NewNodeExecutorRegistry() *NodeExecutorRegistry {
	return &NodeExecutorRegistry{
		executors: make(map[NodeType]NodeExecutor),
	}
}

// Register registers a node executor
func (r *NodeExecutorRegistry) Register(nodeType NodeType, executor NodeExecutor) error {
	if _, exists := r.executors[nodeType]; exists {
		return fmt.Errorf("executor already registered for type: %s", nodeType)
	}
	r.executors[nodeType] = executor
	return nil
}

// Get gets a node executor by type
func (r *NodeExecutorRegistry) Get(nodeType NodeType) (NodeExecutor, error) {
	executor, exists := r.executors[nodeType]
	if !exists {
		return nil, fmt.Errorf("no executor found for type: %s", nodeType)
	}
	return executor, nil
}

// Unregister removes a node executor
func (r *NodeExecutorRegistry) Unregister(nodeType NodeType) {
	delete(r.executors, nodeType)
}

// ListTypes returns all registered node types
func (r *NodeExecutorRegistry) ListTypes() []NodeType {
	types := make([]NodeType, 0, len(r.executors))
	for t := range r.executors {
		types = append(types, t)
	}
	return types
}

// Has checks if a node type is registered
func (r *NodeExecutorRegistry) Has(nodeType NodeType) bool {
	_, exists := r.executors[nodeType]
	return exists
}

// BaseNodeExecutor provides common functionality for node executors
type BaseNodeExecutor struct {
	nodeType         NodeType
	inputSchema      *JSONSchema
	outputSchema     *JSONSchema
	async            bool
	streamingSupport bool
}

// GetType returns the node type
func (e *BaseNodeExecutor) GetType() NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *BaseNodeExecutor) GetInputSchema() *JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *BaseNodeExecutor) GetOutputSchema() *JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *BaseNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *BaseNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// ValidateConfig performs basic schema validation
func (e *BaseNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}

	// Check required fields
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}

	return nil
}

// GetConfigValue gets a value from config with type checking
func GetConfigValue(config map[string]interface{}, key string, required bool) (interface{}, error) {
	val, ok := config[key]
	if !ok {
		if required {
			return nil, fmt.Errorf("required config field missing: %s", key)
		}
		return nil, nil
	}
	return val, nil
}

// GetConfigString gets a string value from config
func GetConfigString(config map[string]interface{}, key string, required bool) (string, error) {
	val, err := GetConfigValue(config, key, required)
	if err != nil {
		return "", err
	}
	if val == nil {
		return "", nil
	}
	s, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("field %s must be a string", key)
	}
	return s, nil
}

// GetConfigInt gets an int value from config
func GetConfigInt(config map[string]interface{}, key string, required bool, defaultVal int64) (int64, error) {
	val, err := GetConfigValue(config, key, required)
	if err != nil {
		return 0, err
	}
	if val == nil {
		return defaultVal, nil
	}
	switch v := val.(type) {
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case float32:
		return int64(v), nil
	case float64:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("field %s must be a number", key)
	}
}

// GetConfigBool gets a boolean value from config
func GetConfigBool(config map[string]interface{}, key string, required bool, defaultVal bool) (bool, error) {
	val, err := GetConfigValue(config, key, required)
	if err != nil {
		return false, err
	}
	if val == nil {
		return defaultVal, nil
	}
	switch v := val.(type) {
	case bool:
		return v, nil
	case string:
		return v == "true" || v == "1", nil
	default:
		return false, fmt.Errorf("field %s must be a boolean", key)
	}
}

// GetConfigObject gets an object (map) value from config
func GetConfigObject(config map[string]interface{}, key string, required bool) (map[string]interface{}, error) {
	val, err := GetConfigValue(config, key, required)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, nil
	}
	obj, ok := val.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("field %s must be an object", key)
	}
	return obj, nil
}

// GetConfigArray gets an array value from config
func GetConfigArray(config map[string]interface{}, key string, required bool) ([]interface{}, error) {
	val, err := GetConfigValue(config, key, required)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, nil
	}
	arr, ok := val.([]interface{})
	if !ok {
		return nil, fmt.Errorf("field %s must be an array", key)
	}
	return arr, nil
}

// StreamEvent represents a streaming event from node execution
type StreamEvent struct {
	NodeID    string                 `json:"node_id"`
	Type      StreamEventType        `json:"type"`
	Data      interface{}            `json:"data"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp int64                  `json:"timestamp"`
}

// StreamEventType represents the type of stream event
type StreamEventType string

const (
	StreamEventTypeChunk    StreamEventType = "chunk"
	StreamEventTypeComplete StreamEventType = "complete"
	StreamEventTypeError    StreamEventType = "error"
	StreamEventTypeProgress StreamEventType = "progress"
)

// NodeDefinition represents a node type definition for the frontend
type NodeDefinition struct {
	Type          string                 `json:"type"`
	Category      string                 `json:"category"`
	Label         map[string]string      `json:"label"`
	Description   map[string]string      `json:"description"`
	Icon          string                 `json:"icon"`
	InputSchema   *JSONSchema            `json:"input_schema"`
	OutputSchema  *JSONSchema            `json:"output_schema"`
	DefaultConfig map[string]interface{} `json:"default_config,omitempty"`
}

// NodeCategory represents node categories
type NodeCategory string

const (
	NodeCategoryR2R     NodeCategory = "r2r"
	NodeCategoryAPI     NodeCategory = "api"
	NodeCategoryMCP     NodeCategory = "mcp"
	NodeCategoryControl NodeCategory = "control"
	NodeCategoryCommon  NodeCategory = "common"
	NodeCategorySkill   NodeCategory = "skill"
)

// ToJSON converts node definition to JSON
func (d *NodeDefinition) ToJSON() ([]byte, error) {
	return json.Marshal(d)
}

// FromJSON parses node definition from JSON
func (d *NodeDefinition) FromJSON(data []byte) error {
	return json.Unmarshal(data, d)
}
