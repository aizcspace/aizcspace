// Package agent provides agent-related workflow nodes
package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"gaas-platform/backend/internal/agent/config"
)

// AgentNode invokes an agent during workflow execution
type AgentNode struct {
	config AgentNodeConfig
}

// AgentNodeConfig represents agent node configuration
type AgentNodeConfig struct {
	AgentID       string            `json:"agent_id"`
	InputMapping  map[string]string `json:"input_mapping"`  // workflow_var -> agent_input
	OutputMapping map[string]string `json:"output_mapping"` // agent_output -> workflow_var
	MemorySync    bool              `json:"memory_sync"`    // sync memory after execution
	Timeout       int               `json:"timeout"`        // timeout in seconds
}

// NewAgentNode creates a new agent node
func NewAgentNode(configJSON json.RawMessage) (*AgentNode, error) {
	var cfg AgentNodeConfig
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal agent node config: %w", err)
	}

	return &AgentNode{config: cfg}, nil
}

// Execute executes the agent node
func (n *AgentNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	// Get agent config service
	agentService := getAgentService()

	// Load agent configuration
	agentConfig, err := agentService.Get(ctx, n.config.AgentID)
	if err != nil {
		return nil, fmt.Errorf("failed to load agent config: %w", err)
	}

	// Build agent input from mapping
	agentInput := make(map[string]interface{})
	for targetKey, sourcePath := range n.config.InputMapping {
		value := getValueByPath(input, sourcePath)
		agentInput[targetKey] = value
	}

	// Add memory context if configured
	if agentConfig.Memory.Source != "" {
		memoryContext, err := n.loadMemoryContext(ctx, agentConfig)
		if err != nil {
			// Log error but continue
			fmt.Printf("Failed to load memory context: %v\n", err)
		} else {
			agentInput["memory_context"] = memoryContext
		}
	}

	// Invoke agent
	agentClient := getAgentClient()
	response, err := agentClient.Invoke(ctx, agentConfig, agentInput)
	if err != nil {
		return nil, fmt.Errorf("failed to invoke agent: %w", err)
	}

	// Map agent output to workflow output
	output := make(map[string]interface{})
	for targetKey, sourcePath := range n.config.OutputMapping {
		value := getValueByPath(response, sourcePath)
		output[targetKey] = value
	}

	// Sync memory if enabled
	if n.config.MemorySync && agentConfig.Memory.Source != "" {
		if err := n.syncMemory(ctx, agentConfig, response); err != nil {
			fmt.Printf("Failed to sync memory: %v\n", err)
		}
	}

	return output, nil
}

// loadMemoryContext loads memory context for the agent
func (n *AgentNode) loadMemoryContext(ctx context.Context, agentConfig *config.AgentConfig) (map[string]interface{}, error) {
	memoryService := getMemoryService()

	memories, err := memoryService.Query(ctx, &MemoryQueryRequest{
		UserID:   agentConfig.UserID,
		Source:   agentConfig.Memory.Source,
		SourceID: agentConfig.Memory.SourceID,
		Types:    agentConfig.Memory.Types,
		Limit:    10,
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"memories": memories,
		"count":    len(memories),
	}, nil
}

// syncMemory extracts and stores memories from agent response
func (n *AgentNode) syncMemory(ctx context.Context, agentConfig *config.AgentConfig, response map[string]interface{}) error {
	if !agentConfig.Memory.AutoExtract {
		return nil
	}

	// Extract memories from response
	extractedMemories := n.extractMemories(response, agentConfig.Memory.ExtractPrompt)

	// Store memories
	memoryService := getMemoryService()
	for _, mem := range extractedMemories {
		_, err := memoryService.Store(ctx, &MemoryStoreRequest{
			UserID:   agentConfig.UserID,
			Source:   agentConfig.Memory.Source,
			SourceID: agentConfig.Memory.SourceID,
			Type:     mem.Type,
			Key:      mem.Key,
			Value:    mem.Value,
			Metadata: mem.Metadata,
		})
		if err != nil {
			fmt.Printf("Failed to store memory: %v\n", err)
		}
	}

	return nil
}

// extractMemories extracts memories from agent response
func (n *AgentNode) extractMemories(response map[string]interface{}, prompt string) []ExtractedMemory {
	var memories []ExtractedMemory

	// Simple extraction logic - can be enhanced with LLM
	if output, ok := response["output"].(string); ok {
		memories = append(memories, ExtractedMemory{
			Type:    "context",
			Key:     "agent_output",
			Value:   output,
			Metadata: map[string]interface{}{
				"source": "agent_execution",
				"time":   "now",
			},
		})
	}

	return memories
}

// ExtractedMemory represents an extracted memory
type ExtractedMemory struct {
	Type     string
	Key      string
	Value    string
	Metadata map[string]interface{}
}

// getValueByPath gets value from nested map by dot-separated path
func getValueByPath(data map[string]interface{}, path string) interface{} {
	// Simple implementation - can be enhanced
	if value, ok := data[path]; ok {
		return value
	}
	return nil
}

// GetAgentService returns agent config service (placeholder)
var getAgentService = func() AgentConfigService {
	return &defaultAgentConfigService{}
}

// GetMemoryService returns memory service (placeholder)
var getMemoryService = func() MemoryService {
	return &defaultMemoryService{}
}

// GetAgentClient returns agent client (placeholder)
var getAgentClient = func() AgentClient {
	return &defaultAgentClient{}
}

// AgentConfigService interface
type AgentConfigService interface {
	Get(ctx context.Context, id string) (*config.AgentConfig, error)
}

type defaultAgentConfigService struct{}

func (s *defaultAgentConfigService) Get(ctx context.Context, id string) (*config.AgentConfig, error) {
	// Placeholder implementation
	return nil, fmt.Errorf("not implemented")
}

// MemoryService interface
type MemoryService interface {
	Query(ctx context.Context, req *MemoryQueryRequest) ([]*MemoryResult, error)
	Store(ctx context.Context, req *MemoryStoreRequest) (*MemoryResult, error)
}

type defaultMemoryService struct{}

func (s *defaultMemoryService) Query(ctx context.Context, req *MemoryQueryRequest) ([]*MemoryResult, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *defaultMemoryService) Store(ctx context.Context, req *MemoryStoreRequest) (*MemoryResult, error) {
	return nil, fmt.Errorf("not implemented")
}

// MemoryQueryRequest represents memory query request
type MemoryQueryRequest struct {
	UserID   string
	Source   string
	SourceID string
	Types    []string
	Query    string
	Limit    int
}

// MemoryStoreRequest represents memory store request
type MemoryStoreRequest struct {
	UserID   string
	Source   string
	SourceID string
	Type     string
	Key      string
	Value    string
	Metadata map[string]interface{}
}

// MemoryResult represents memory result
type MemoryResult struct {
	ID    string
	Key   string
	Value string
	Type  string
}

// AgentClient interface
type AgentClient interface {
	Invoke(ctx context.Context, config *config.AgentConfig, input map[string]interface{}) (map[string]interface{}, error)
}

type defaultAgentClient struct{}

func (c *defaultAgentClient) Invoke(ctx context.Context, config *config.AgentConfig, input map[string]interface{}) (map[string]interface{}, error) {
	return nil, fmt.Errorf("not implemented")
}

// SetAgentService sets the agent config service
func SetAgentService(service AgentConfigService) {
	getAgentService = func() AgentConfigService {
		return service
	}
}

// SetMemoryService sets the memory service
func SetMemoryService(service MemoryService) {
	getMemoryService = func() MemoryService {
		return service
	}
}

// SetAgentClient sets the agent client
func SetAgentClient(client AgentClient) {
	getAgentClient = func() AgentClient {
		return client
	}
}
