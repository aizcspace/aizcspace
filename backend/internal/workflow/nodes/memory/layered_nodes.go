// Package memory provides DeerFlow-inspired layered memory workflow nodes
// These nodes integrate with the new layered memory system
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"gaas-platform/backend/internal/openclaw/memory"
)

// LayeredQueryNode queries layered memory with DeerFlow-style context retrieval
type LayeredQueryNode struct {
	config LayeredQueryNodeConfig
}

// LayeredQueryNodeConfig represents layered query node configuration
type LayeredQueryNodeConfig struct {
	Source      string            `json:"source"`               // workbench type
	SourceID    string            `json:"source_id"`            // workbench instance ID (template)
	Query       string            `json:"query"`                // query text (template)
	Layers      []string          `json:"layers"`               // specific layers to query
	Types       []string          `json:"types"`                // memory types to filter
	IncludeContext bool           `json:"include_context"`      // include full context format
	Limit       int               `json:"limit"`                // max results per layer
}

// NewLayeredQueryNode creates a new layered memory query node
func NewLayeredQueryNode(configJSON json.RawMessage) (*LayeredQueryNode, error) {
	var cfg LayeredQueryNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal layered query config: %w", err)
	}

	if cfg.Limit == 0 {
		cfg.Limit = 20
	}

	return &LayeredQueryNode{config: cfg}, nil
}

// Execute executes the layered memory query node
func (n *LayeredQueryNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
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

	// Get layered memory service
	memoryService := getLayeredMemoryService()

	// Convert layer strings to LayerType
	var layers []memory.LayerType
	if len(n.config.Layers) > 0 {
		for _, l := range n.config.Layers {
			layers = append(layers, memory.LayerType(l))
		}
	}

	// Query memories
	memories, err := memoryService.Query(ctx, &memory.QueryRequest{
		UserID:   userID,
		Source:   n.config.Source,
		SourceID: sourceID,
		Query:    query,
		Types:    n.config.Types,
		Layers:   layers,
		Limit:    n.config.Limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query layered memory: %w", err)
	}

	// Format output
	result := map[string]interface{}{
		"memories": n.formatLayeredMemories(memories),
		"count":    len(memories),
		"query":    query,
		"source":   n.config.Source,
	}

	// Include full context format if requested
	if n.config.IncludeContext {
		memCtx, err := memoryService.GetMemoryContext(ctx, userID, n.config.Source, sourceID, query)
		if err == nil {
			result["memory_context"] = memCtx.ToPromptFormat()
			result["context_layers"] = memCtx.Layers
		}
	}

	return result, nil
}

// renderTemplate renders a template string with data
func (n *LayeredQueryNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("layered_query").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// formatLayeredMemories formats layered memory results
func (n *LayeredQueryNode) formatLayeredMemories(memories []*memory.LayeredMemory) []map[string]interface{} {
	formatted := make([]map[string]interface{}, 0, len(memories))
	for _, mem := range memories {
		formatted = append(formatted, map[string]interface{}{
			"id":             mem.ID,
			"layer":          mem.Layer,
			"type":           mem.Type,
			"key":            mem.Key,
			"content":        mem.Content,
			"importance":     mem.Importance,
			"access_count":   mem.AccessCount,
			"last_accessed":  mem.LastAccessed,
			"metadata":       mem.Metadata,
			"created_at":     mem.CreatedAt,
		})
	}
	return formatted
}

// LayeredStoreNode stores data to layered memory with appropriate layer selection
type LayeredStoreNode struct {
	config LayeredStoreNodeConfig
}

// LayeredStoreNodeConfig represents layered store node configuration
type LayeredStoreNodeConfig struct {
	Source     string            `json:"source"`              // workbench type
	SourceID   string            `json:"source_id"`           // workbench instance ID (template)
	Layer      string            `json:"layer"`               // target layer: work_context, top_of_mind, recent_context, etc.
	Type       string            `json:"type"`                // memory type
	Key        string            `json:"key"`                 // memory key (template)
	Content    string            `json:"content"`             // memory content (template)
	Importance int               `json:"importance"`          // importance score (1-10)
	Metadata   map[string]string `json:"metadata"`            // metadata (template)
}

// NewLayeredStoreNode creates a new layered memory store node
func NewLayeredStoreNode(configJSON json.RawMessage) (*LayeredStoreNode, error) {
	var cfg LayeredStoreNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal layered store config: %w", err)
	}

	// Default layer
	if cfg.Layer == "" {
		cfg.Layer = string(memory.LayerRecentContext)
	}

	// Default importance
	if cfg.Importance == 0 {
		cfg.Importance = memory.ImportanceMedium
	}

	return &LayeredStoreNode{config: cfg}, nil
}

// Execute executes the layered memory store node
func (n *LayeredStoreNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	key, err := n.renderTemplate(n.config.Key, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render key template: %w", err)
	}

	content, err := n.renderTemplate(n.config.Content, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render content template: %w", err)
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

	// Store to layered memory
	memoryService := getLayeredMemoryService()

	mem := &memory.LayeredMemory{
		UserID:     userID,
		Source:     n.config.Source,
		SourceID:   sourceID,
		Layer:      memory.LayerType(n.config.Layer),
		Type:       n.config.Type,
		Key:        key,
		Content:    content,
		Importance: n.config.Importance,
		Metadata:   metadata,
	}

	stored, err := memoryService.Store(ctx, mem)
	if err != nil {
		return nil, fmt.Errorf("failed to store layered memory: %w", err)
	}

	return map[string]interface{}{
		"memory_id":  stored.ID,
		"stored":     true,
		"layer":      n.config.Layer,
		"key":        key,
		"type":       n.config.Type,
		"importance": n.config.Importance,
	}, nil
}

// renderTemplate renders a template string with data
func (n *LayeredStoreNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("layered_store").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// ContextInjectionNode injects full DeerFlow-style memory context into workflow
// This is the primary node for memory context injection
type ContextInjectionNode struct {
	config ContextInjectionNodeConfig
}

// ContextInjectionNodeConfig represents context injection node configuration
type ContextInjectionNodeConfig struct {
	Source        string   `json:"source"`               // workbench type
	SourceID      string   `json:"source_id"`            // workbench instance ID (template)
	Query         string   `json:"query"`                // query for relevance ranking (template)
	OutputKey     string   `json:"output_key"`           // output key for context
	IncludeLayers []string `json:"include_layers"`       // layers to include (empty = all)
	MaxTokens     int      `json:"max_tokens"`           // max tokens in context
}

// NewContextInjectionNode creates a new context injection node
func NewContextInjectionNode(configJSON json.RawMessage) (*ContextInjectionNode, error) {
	var cfg ContextInjectionNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal context injection config: %w", err)
	}

	if cfg.OutputKey == "" {
		cfg.OutputKey = "memory_context"
	}

	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 4000
	}

	return &ContextInjectionNode{config: cfg}, nil
}

// Execute executes the context injection node
func (n *ContextInjectionNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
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

	// Get full memory context
	memoryService := getLayeredMemoryService()
	memCtx, err := memoryService.GetMemoryContext(ctx, userID, n.config.Source, sourceID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get memory context: %w", err)
	}

	// Build output
	output := make(map[string]interface{})
	for k, v := range input {
		output[k] = v
	}

	// Add context in prompt format
	output[n.config.OutputKey] = memCtx.ToPromptFormat()

	// Add structured context data
	output[n.config.OutputKey+"_structured"] = map[string]interface{}{
		"work_context":      n.formatMemories(memCtx.WorkContext),
		"top_of_mind":       n.formatMemories(memCtx.TopOfMind),
		"recent_context":    n.formatMemories(memCtx.RecentContext),
		"long_term_context": n.formatMemories(memCtx.LongTermContext),
		"background":        n.formatMemories(memCtx.Background),
		"facts":             n.formatMemories(memCtx.Facts),
	}

	output["memory_count"] = len(memCtx.WorkContext) +
		len(memCtx.TopOfMind) +
		len(memCtx.RecentContext) +
		len(memCtx.LongTermContext) +
		len(memCtx.Background) +
		len(memCtx.Facts)

	return output, nil
}

// renderTemplate renders a template string with data
func (n *ContextInjectionNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("context_injection").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// formatMemories formats memories for output
func (n *ContextInjectionNode) formatMemories(memories []*memory.LayeredMemory) []map[string]interface{} {
	formatted := make([]map[string]interface{}, 0, len(memories))
	for _, mem := range memories {
		formatted = append(formatted, map[string]interface{}{
			"id":        mem.ID,
			"layer":     mem.Layer,
			"type":      mem.Type,
			"key":       mem.Key,
			"content":   mem.Content,
			"importance": mem.Importance,
		})
	}
	return formatted
}

// LayeredExtractionNode extracts and stores memories from workflow data
// Automatically determines appropriate layer based on importance
type LayeredExtractionNode struct {
	config LayeredExtractionNodeConfig
}

// LayeredExtractionNodeConfig represents layered extraction node configuration
type LayeredExtractionNodeConfig struct {
	Source        string            `json:"source"`              // workbench type
	SourceID      string            `json:"source_id"`           // workbench instance ID (template)
	ContentPath   string            `json:"content_path"`        // path to content in input
	Type          string            `json:"type"`                // memory type
	Key           string            `json:"key"`                 // memory key (template)
	Layer         string            `json:"layer"`               // target layer (auto if empty)
	Importance    int               `json:"importance"`          // importance (auto if 0)
	MetadataPaths map[string]string `json:"metadata_paths"`      // paths to metadata
}

// NewLayeredExtractionNode creates a new layered extraction node
func NewLayeredExtractionNode(configJSON json.RawMessage) (*LayeredExtractionNode, error) {
	var cfg LayeredExtractionNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal layered extraction config: %w", err)
	}

	return &LayeredExtractionNode{config: cfg}, nil
}

// Execute executes the layered extraction node
func (n *LayeredExtractionNode) Execute(ctx context.Context, input map[string]interface{}, execContext ExecutionContext) (map[string]interface{}, error) {
	// Parse templates
	sourceID, err := n.renderTemplate(n.config.SourceID, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render source_id template: %w", err)
	}

	key, err := n.renderTemplate(n.config.Key, input)
	if err != nil {
		return nil, fmt.Errorf("failed to render key template: %w", err)
	}

	// Extract content from input
	content := getValueByPath(input, n.config.ContentPath)
	if content == nil {
		return nil, fmt.Errorf("content not found at path: %s", n.config.ContentPath)
	}

	contentStr, ok := content.(string)
	if !ok {
		// Try to marshal to JSON
		contentBytes, err := json.Marshal(content)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal content: %w", err)
		}
		contentStr = string(contentBytes)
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

	// Determine layer and importance
	layer := memory.LayerType(n.config.Layer)
	if layer == "" {
		layer = n.autoDetermineLayer(contentStr, n.config.Type)
	}

	importance := n.config.Importance
	if importance == 0 {
		importance = n.autoDetermineImportance(contentStr, n.config.Type)
	}

	// Store to layered memory
	memoryService := getLayeredMemoryService()

	mem := &memory.LayeredMemory{
		UserID:     userID,
		Source:     n.config.Source,
		SourceID:   sourceID,
		Layer:      layer,
		Type:       n.config.Type,
		Key:        key,
		Content:    contentStr,
		Importance: importance,
		Metadata:   metadata,
	}

	stored, err := memoryService.Store(ctx, mem)
	if err != nil {
		return nil, fmt.Errorf("failed to store extracted memory: %w", err)
	}

	return map[string]interface{}{
		"memory_id":  stored.ID,
		"extracted":  true,
		"layer":      layer,
		"key":        key,
		"type":       n.config.Type,
		"importance": importance,
	}, nil
}

// autoDetermineLayer automatically determines the appropriate layer
func (n *LayeredExtractionNode) autoDetermineLayer(content, memType string) memory.LayerType {
	// Simple heuristics - in production, use LLM
	switch memType {
	case "fact":
		return memory.LayerFacts
	case "preference":
		return memory.LayerBackground
	case "decision":
		return memory.LayerTopOfMind
	case "context":
		return memory.LayerRecentContext
	default:
		return memory.LayerRecentContext
	}
}

// autoDetermineImportance automatically determines importance
func (n *LayeredExtractionNode) autoDetermineImportance(content, memType string) int {
	// Simple heuristics
	switch memType {
	case "fact":
		return memory.ImportanceHigh
	case "preference":
		return memory.ImportanceHigh
	case "decision":
		return memory.ImportanceCritical
	case "context":
		return memory.ImportanceMedium
	default:
		return memory.ImportanceMedium
	}
}

// renderTemplate renders a template string with data
func (n *LayeredExtractionNode) renderTemplate(tmpl string, data map[string]interface{}) (string, error) {
	if tmpl == "" {
		return "", nil
	}

	t, err := template.New("layered_extraction").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// Service provider functions (to be set by DI)
var (
	getLayeredMemoryService = func() *memory.LayeredMemoryService {
		return nil // Will be set by DI
	}
)

// SetLayeredMemoryService sets the layered memory service
func SetLayeredMemoryService(service *memory.LayeredMemoryService) {
	getLayeredMemoryService = func() *memory.LayeredMemoryService {
		return service
	}
}
