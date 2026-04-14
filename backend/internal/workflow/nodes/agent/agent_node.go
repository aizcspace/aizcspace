// Package agent provides agent-related workflow nodes
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/agent/config"
	"gaas-platform/backend/internal/gateway/bifrost"
	hubrepo "gaas-platform/backend/internal/hub/repository"
	hubsvc "gaas-platform/backend/internal/hub/service"
	hubtypes "gaas-platform/backend/internal/hub/types"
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
			Type:  "context",
			Key:   "agent_output",
			Value: output,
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

// ─────────────────────────────────────────────────────────────────────────────
// Dependency injection defaults
// ─────────────────────────────────────────────────────────────────────────────

var (
	getAgentService  func() AgentConfigService
	getMemoryService func() MemoryService
	getAgentClient   func() AgentClient
	initOnce         sync.Once
)

func init() {
	getAgentService = func() AgentConfigService {
		return &defaultAgentConfigService{}
	}
	getMemoryService = func() MemoryService {
		return &defaultMemoryService{}
	}
	getAgentClient = func() AgentClient {
		return &defaultAgentClient{}
	}
}

// InitializeDefaults wires real implementations using the provided DB.
// Call this once during application startup (e.g. in workflow module init).
func InitializeDefaults(db *gorm.DB) {
	if db == nil {
		return
	}
	initOnce.Do(func() {
		// Agent config service
		agentSvc := config.NewService(db)
		SetAgentService(&dbAgentConfigService{svc: agentSvc})

		// Memory service adapter over hub repository
		memRepo := hubrepo.NewMemoryRepository(db)
		SetMemoryService(&hubMemoryServiceAdapter{repo: memRepo})

		// Agent client via Bifrost
		bifrostURL := os.Getenv("BIFROST_URL")
		if bifrostURL == "" {
			bifrostURL = "http://localhost:7080"
		}
		bifrostAPIKey := os.Getenv("BIFROST_API_KEY")
		SetAgentClient(newBifrostAgentClient(bifrostURL, bifrostAPIKey))
	})
}

// AgentConfigService interface
type AgentConfigService interface {
	Get(ctx context.Context, id string) (*config.AgentConfig, error)
}

type defaultAgentConfigService struct{}

func (s *defaultAgentConfigService) Get(ctx context.Context, id string) (*config.AgentConfig, error) {
	return nil, fmt.Errorf("agent config service not initialized: call agent.InitializeDefaults(db)")
}

// dbAgentConfigService wraps the real agent/config service
type dbAgentConfigService struct {
	svc *config.Service
}

func (s *dbAgentConfigService) Get(ctx context.Context, id string) (*config.AgentConfig, error) {
	return s.svc.Get(ctx, id)
}

// MemoryService interface
type MemoryService interface {
	Query(ctx context.Context, req *MemoryQueryRequest) ([]*MemoryResult, error)
	Store(ctx context.Context, req *MemoryStoreRequest) (*MemoryResult, error)
}

type defaultMemoryService struct{}

func (s *defaultMemoryService) Query(ctx context.Context, req *MemoryQueryRequest) ([]*MemoryResult, error) {
	return nil, fmt.Errorf("memory service not initialized: call agent.InitializeDefaults(db)")
}

func (s *defaultMemoryService) Store(ctx context.Context, req *MemoryStoreRequest) (*MemoryResult, error) {
	return nil, fmt.Errorf("memory service not initialized: call agent.InitializeDefaults(db)")
}

// hubMemoryServiceAdapter adapts hub memory repository to agent node MemoryService
type hubMemoryServiceAdapter struct {
	repo hubrepo.IMemoryRepository
}

func (a *hubMemoryServiceAdapter) Query(ctx context.Context, req *MemoryQueryRequest) ([]*MemoryResult, error) {
	// Use ListByUser and filter by source/type in-memory (repository doesn't have exact query)
	memories, err := a.repo.ListByUser(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	var results []*MemoryResult
	for _, mem := range memories {
		if req.Source != "" && mem.Source != req.Source {
			continue
		}
		if req.SourceID != "" && mem.WorkbenchID != req.SourceID {
			continue
		}
		if len(req.Types) > 0 && !containsString(req.Types, mem.Type) {
			continue
		}
		results = append(results, &MemoryResult{
			ID:    mem.ID,
			Key:   mem.Key,
			Value: mem.Value,
			Type:  mem.Type,
		})
		if req.Limit > 0 && len(results) >= req.Limit {
			break
		}
	}
	return results, nil
}

func (a *hubMemoryServiceAdapter) Store(ctx context.Context, req *MemoryStoreRequest) (*MemoryResult, error) {
	mem := &hubtypes.Memory{
		UserID: req.UserID,
		Source: req.Source,
		Type:   req.Type,
		Key:    req.Key,
		Value:  req.Value,
	}
	if req.Metadata != nil {
		mem.Metadata = hubtypes.JSONB(req.Metadata)
	}
	if req.SourceID != "" {
		mem.WorkbenchID = req.SourceID
	}
	if err := a.repo.Create(ctx, mem); err != nil {
		return nil, err
	}
	return &MemoryResult{
		ID:    mem.ID,
		Key:   mem.Key,
		Value: mem.Value,
		Type:  mem.Type,
	}, nil
}

func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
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
	return nil, fmt.Errorf("agent client not initialized: call agent.InitializeDefaults(db)")
}

// bifrostAgentClient invokes agents through the Bifrost AI Gateway
type bifrostAgentClient struct {
	client *bifrost.Client
}

func newBifrostAgentClient(baseURL, apiKey string) *bifrostAgentClient {
	return &bifrostAgentClient{
		client: bifrost.NewClient(bifrost.Config{
			BaseURL: baseURL,
			APIKey:  apiKey,
		}),
	}
}

func (c *bifrostAgentClient) Invoke(ctx context.Context, cfg *config.AgentConfig, input map[string]interface{}) (map[string]interface{}, error) {
	// Build user message from input
	userContent := ""
	if msg, ok := input["message"].(string); ok {
		userContent = msg
	} else if q, ok := input["query"].(string); ok {
		userContent = q
	} else {
		// Serialize input as JSON fallback
		b, _ := json.Marshal(input)
		userContent = string(b)
	}

	messages := []bifrost.ChatMessage{
		{Role: "system", Content: cfg.SystemPrompt},
		{Role: "user", Content: userContent},
	}

	// Prepend memory context if present
	if memCtx, ok := input["memory_context"]; ok {
		memJSON, _ := json.Marshal(memCtx)
		messages[0].Content += "\n\nMemory Context:\n" + string(memJSON)
	}

	req := &bifrost.ChatCompletionRequest{
		Model:       cfg.Model.Name,
		Messages:    messages,
		Temperature: cfg.Model.Temperature,
		MaxTokens:   cfg.Model.MaxTokens,
		TopP:        cfg.Model.TopP,
		User:        cfg.UserID,
	}
	if req.Model == "" {
		req.Model = "gpt-4o-mini"
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 2000
	}

	resp, err := c.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("bifrost chat completion failed: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("bifrost returned no choices")
	}

	return map[string]interface{}{
		"output": resp.Choices[0].Message.Content,
		"usage": map[string]interface{}{
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
			"total_tokens":      resp.Usage.TotalTokens,
		},
	}, nil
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
