// Package memory provides memory-related workflow nodes
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/google/uuid"
	"gaas-platform/backend/internal/openclaw/memory"
)

// ExecutionContext provides access to workflow execution context
type ExecutionContext interface {
	GetUserID() string
}

// QueryNode queries workbench memory
type QueryNode struct {
	config QueryNodeConfig
}

// QueryNodeConfig represents query node configuration
type QueryNodeConfig struct {
	Source   string            `json:"source"`              // workbench type: financial, video, dev
	SourceID string            `json:"source_id"`           // workbench instance ID (support template)
	Types    []string          `json:"types"`               // memory types: session, context, preference, skill
	Query    string            `json:"query"`               // query text (support template)
	Limit    int               `json:"limit"`               // max results
	Filters  map[string]string `json:"filters"`             // additional filters
}

// NewQueryNode creates a new memory query node
func NewQueryNode(configJSON json.RawMessage) (*QueryNode, error) {
	var cfg QueryNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query node config: %w", err)
	}

	if cfg.Limit == 0 {
		cfg.Limit = 10
	}

	return &QueryNode{config: cfg}, nil
}

// Execute executes the memory query node
func (n *QueryNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	query, err := n.renderTemplate(n.config.Query, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render query template: %w", err)
	}

	// Get user ID from context
	userID := execContext.GetUserID()
	if userID == "" {
		userID = getStringValue(input, "user_id")
	}

	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	// Query memory service
	memoryService := getMemoryService()

	memories, err := memoryService.Query(ctx, &QueryRequest{
		UserID:   userID,
		Source:   n.config.Source,
		SourceID: sourceID,
		Types:    n.config.Types,
		Query:    query,
		Limit:    n.config.Limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query memory: %w", err)
	}

	// Format memories for output
	formattedMemories := n.formatMemories(memories)

	return map[string]interface{}{
		"memories": formattedMemories,
		"count":    len(formattedMemories),
		"query":    query,
		"source":   n.config.Source,
	}, nil
}

// renderTemplate renders a template string with data
func (n *QueryNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("query").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// formatMemories formats memory results
func (n *QueryNode) formatMemories(memories []*memory.Memory) []map[string]interface{} {
	formatted := make([]map[string]interface{}, 0, len(memories))
	for _, mem := range memories {
		formatted = append(formatted, map[string]interface{}{
			"id":        mem.ID,
			"type":      mem.Type,
			"key":       mem.Key,
			"value":     mem.Value,
			"metadata":  mem.Metadata,
			"created_at": mem.CreatedAt,
		})
	}
	return formatted
}

// StoreNode stores data to workbench memory
type StoreNode struct {
	config StoreNodeConfig
}

// StoreNodeConfig represents store node configuration
type StoreNodeConfig struct {
	Source   string            `json:"source"`              // workbench type
	SourceID string            `json:"source_id"`           // workbench instance ID (support template)
	Type     string            `json:"type"`                // memory type
	Key      string            `json:"key"`                 // memory key (support template)
	Value    string            `json:"value"`               // memory value (support template)
	Metadata map[string]string `json:"metadata"`            // metadata (support template)
	TTL      int               `json:"ttl"`                 // time to live in seconds (0 = no expiration)
}

// NewStoreNode creates a new memory store node
func NewStoreNode(configJSON json.RawMessage) (*StoreNode, error) {
	var cfg StoreNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal store node config: %w", err)
	}

	return &StoreNode{config: cfg}, nil
}

// Execute executes the memory store node
func (n *StoreNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	key, err := n.renderTemplate(n.config.Key, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render key template: %w", err)
	}

	value, err := n.renderTemplate(n.config.Value, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render value template: %w", err)
	}

	// Get user ID from context
	userID := execContext.GetUserID()
	if userID == "" {
		userID = getStringValue(input, "user_id")
	}

	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	// Render metadata
	metadata := make(map[string]interface{})
	for k, v := range n.config.Metadata {
		rendered, err := n.renderTemplate(v, input)
		if err != nil {
			metadata[k] = v
		} else {
			metadata[k] = rendered
		}
	}

	// Store memory
	memoryService := getMemoryService()

	mem, err := memoryService.Store(ctx, &memory.Memory{
		UserID:   userID,
		Source:   n.config.Source,
		SourceID: sourceID,
		Type:     memory.MemoryType(n.config.Type),
		Key:      key,
		Value:    value,
		Metadata: metadata,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to store memory: %w", err)
	}

	return map[string]interface{}{
		"memory_id": mem.ID,
		"stored":    true,
		"key":       key,
		"type":      n.config.Type,
	}, nil
}

// renderTemplate renders a template string with data
func (n *StoreNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("store").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// InjectionNode injects memory context into workflow
type InjectionNode struct {
	config InjectionNodeConfig
}

// InjectionNodeConfig represents injection node configuration
type InjectionNodeConfig struct {
	Source     string   `json:"source"`              // workbench type
	SourceID   string   `json:"source_id"`           // workbench instance ID (support template)
	Types      []string `json:"types"`               // memory types to inject
	Query      string   `json:"query"`               // optional query to filter memories
	Limit      int      `json:"limit"`               // max memories to inject
	OutputKey  string   `json:"output_key"`          // output key for injected context
}

// NewInjectionNode creates a new memory injection node
func NewInjectionNode(configJSON json.RawMessage) (*InjectionNode, error) {
	var cfg InjectionNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal injection node config: %w", err)
	}

	if cfg.Limit == 0 {
		cfg.Limit = 5
	}

	if cfg.OutputKey == "" {
		cfg.OutputKey = "memory_context"
	}

	return &InjectionNode{config: cfg}, nil
}

// Execute executes the memory injection node
func (n *InjectionNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	query, err := n.renderTemplate(n.config.Query, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render query template: %w", err)
	}

	// Get user ID from context
	userID := execContext.GetUserID()
	if userID == "" {
		userID = getStringValue(input, "user_id")
	}

	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	// Query memory service
	memoryService := getMemoryService()

	memories, err := memoryService.Query(ctx, &QueryRequest{
		UserID:   userID,
		Source:   n.config.Source,
		SourceID: sourceID,
		Types:    n.config.Types,
		Query:    query,
		Limit:    n.config.Limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query memory: %w", err)
	}

	// Build memory context
	context := n.buildMemoryContext(memories)

	// Create output
	output := make(map[string]interface{})
	for k, v := range input {
		output[k] = v
	}
	output[n.config.OutputKey] = context
	output["memory_count"] = len(memories)

	return output, nil
}

// buildMemoryContext builds memory context from memories
func (n *InjectionNode) buildMemoryContext(memories []*memory.Memory) map[string]interface{} {
	context := map[string]interface{}{
		"memories": make([]map[string]interface{}, 0),
		"summary":  "",
	}

	memList := make([]map[string]interface{}, 0, len(memories))
	for _, mem := range memories {
		memList = append(memList, map[string]interface{}{
			"type":  mem.Type,
			"key":   mem.Key,
			"value": mem.Value,
		})
	}
	context["memories"] = memList

	return context
}

// renderTemplate renders a template string with data
func (n *InjectionNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("injection").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// ExtractionNode extracts memories from workflow data
type ExtractionNode struct {
	config ExtractionNodeConfig
}

// ExtractionNodeConfig represents extraction node configuration
type ExtractionNodeConfig struct {
	Source        string   `json:"source"`              // workbench type
	SourceID      string   `json:"source_id"`           // workbench instance ID (support template)
	Type          string   `json:"type"`                // memory type to store
	Key           string   `json:"key"`                 // memory key (support template)
	ValuePath     string   `json:"value_path"`          // path to value in input
	MetadataPaths map[string]string `json:"metadata_paths"` // paths to metadata
}

// NewExtractionNode creates a new memory extraction node
func NewExtractionNode(configJSON json.RawMessage) (*ExtractionNode, error) {
	var cfg ExtractionNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal extraction node config: %w", err)
	}

	return &ExtractionNode{config: cfg}, nil
}

// Execute executes the memory extraction node
func (n *ExtractionNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	key, err := n.renderTemplate(n.config.Key, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render key template: %w", err)
	}

	// Extract value from input
	value := getValueByPath(input, n.config.ValuePath)
	if value == nil {
		return nil, fmt.Errorf("value not found at path: %s", n.config.ValuePath)
	}

	valueStr, ok := value.(string)
	if !ok {
		// Try to marshal to JSON
		valueBytes, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal value: %w", err)
		}
		valueStr = string(valueBytes)
	}

	// Get user ID from context
	userID := execContext.GetUserID()
	if userID == "" {
		userID = getStringValue(input, "user_id")
	}

	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	// Extract metadata
	metadata := make(map[string]interface{})
	for k, path := range n.config.MetadataPaths {
		metadata[k] = getValueByPath(input, path)
	}

	// Store memory
	memoryService := getMemoryService()

	mem, err := memoryService.Store(ctx, &memory.Memory{
		UserID:   userID,
		Source:   n.config.Source,
		SourceID: sourceID,
		Type:     memory.MemoryType(n.config.Type),
		Key:      key,
		Value:    valueStr,
		Metadata: metadata,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to store memory: %w", err)
	}

	return map[string]interface{}{
		"memory_id": mem.ID,
		"extracted": true,
		"key":       key,
		"type":      n.config.Type,
	}, nil
}

// renderTemplate renders a template string with data
func (n *ExtractionNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("extraction").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// getValueByPath gets value from nested map by dot-separated path
func getValueByPath(data map[string]interface{}, path string) interface{} {
	if path == "" {
		return nil
	}

	parts := strings.Split(path, ".")
	current := data

	for i, part := range parts {
		if i == len(parts)-1 {
			return current[part]
		}

		next, ok := current[part].(map[string]interface{})
		if !ok {
			return nil
		}
		current = next
	}

	return nil
}

// getStringValue gets string value from map
func getStringValue(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

// QueryRequest represents a memory query request
type QueryRequest struct {
	UserID   string   `json:"user_id"`
	Source   string   `json:"source"`
	SourceID string   `json:"source_id"`
	Types    []string `json:"types"`
	Query    string   `json:"query"`
	Limit    int      `json:"limit"`
}

// MemoryService interface
type MemoryService interface {
	Query(ctx context.Context, req *QueryRequest) ([]*memory.Memory, error)
	Store(ctx context.Context, mem *memory.Memory) (*memory.Memory, error)
}

// getMemoryService returns memory service (placeholder)
var getMemoryService = func() MemoryService {
	return defaultMemoryServiceInstance
}

// SetMemoryService sets the memory service
func SetMemoryService(service MemoryService) {
	getMemoryService = func() MemoryService {
		return service
	}
}

// defaultMemoryService provides a thread-safe in-memory fallback for workflow memory nodes.
// It is used when no external memory service (e.g. DB-backed) is injected.
type defaultMemoryService struct {
	mu       sync.RWMutex
	memories map[string]*memory.Memory
}

var defaultMemoryServiceInstance = &defaultMemoryService{
	memories: make(map[string]*memory.Memory),
}

func (s *defaultMemoryService) Query(ctx context.Context, req *QueryRequest) ([]*memory.Memory, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if req.Limit <= 0 {
		req.Limit = 10
	}

	results := make([]*memory.Memory, 0, req.Limit)
	for _, mem := range s.memories {
		if mem.UserID != req.UserID {
			continue
		}
		if req.Source != "" && mem.Source != req.Source {
			continue
		}
		if req.SourceID != "" && mem.SourceID != req.SourceID {
			continue
		}
		if len(req.Types) > 0 && !containsString(req.Types, string(mem.Type)) {
			continue
		}
		if req.Query != "" {
			q := strings.ToLower(req.Query)
			if !strings.Contains(strings.ToLower(mem.Key), q) && !strings.Contains(strings.ToLower(mem.Value), q) {
				continue
			}
		}

		results = append(results, mem)
		if len(results) >= req.Limit {
			break
		}
	}

	return results, nil
}

func (s *defaultMemoryService) Store(ctx context.Context, mem *memory.Memory) (*memory.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if mem.ID == "" {
		mem.ID = uuid.New().String()
	}
	now := time.Now()
	if mem.CreatedAt.IsZero() {
		mem.CreatedAt = now
	}
	mem.UpdatedAt = now

	s.memories[mem.ID] = mem
	return mem, nil
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
