// Package aizc provides AIZC CLI integration for financial workbench
package aizc

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Client represents AIZC CLI client
type Client struct {
	cliPath string
	timeout time.Duration
}

// NewClient creates a new AIZC CLI client
func NewClient(cliPath string) *Client {
	if cliPath == "" {
		cliPath = "aizc"
	}
	return &Client{
		cliPath: cliPath,
		timeout: 30 * time.Second,
	}
}

// SetTimeout sets the CLI timeout
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// ExecuteCommand executes an AIZC CLI command
func (c *Client) ExecuteCommand(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.cliPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("aizc command failed: %w, output: %s", err, string(output))
	}
	return output, nil
}

// CreateAgent creates a new agent via AIZC CLI
func (c *Client) CreateAgent(ctx context.Context, config *AgentConfig) (*AgentResponse, error) {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("marshal config failed: %w", err)
	}

	output, err := c.ExecuteCommand(ctx, "agent", "create", "--config", string(configJSON))
	if err != nil {
		return nil, err
	}

	var response AgentResponse
	if err := json.Unmarshal(output, &response); err != nil {
		// If output is not JSON, treat it as agent ID
		response.ID = strings.TrimSpace(string(output))
	}

	return &response, nil
}

// StartAgent starts an agent via AIZC CLI
func (c *Client) StartAgent(ctx context.Context, agentID string) error {
	_, err := c.ExecuteCommand(ctx, "agent", "start", agentID)
	return err
}

// StopAgent stops an agent via AIZC CLI
func (c *Client) StopAgent(ctx context.Context, agentID string) error {
	_, err := c.ExecuteCommand(ctx, "agent", "stop", agentID)
	return err
}

// GetAgentStatus gets agent status via AIZC CLI
func (c *Client) GetAgentStatus(ctx context.Context, agentID string) (*AgentStatus, error) {
	output, err := c.ExecuteCommand(ctx, "agent", "status", agentID)
	if err != nil {
		return nil, err
	}

	var status AgentStatus
	if err := json.Unmarshal(output, &status); err != nil {
		// Fallback to string status
		status.Status = strings.TrimSpace(string(output))
	}

	return &status, nil
}

// ExecuteTask executes a task via AIZC CLI
func (c *Client) ExecuteTask(ctx context.Context, task *TaskRequest) (*TaskResponse, error) {
	taskJSON, err := json.Marshal(task)
	if err != nil {
		return nil, fmt.Errorf("marshal task failed: %w", err)
	}

	output, err := c.ExecuteCommand(ctx, "task", "execute", "--input", string(taskJSON))
	if err != nil {
		return nil, err
	}

	var response TaskResponse
	if err := json.Unmarshal(output, &response); err != nil {
		// If not JSON, wrap the output
		response.Result = string(output)
		response.Success = true
	}

	return &response, nil
}

// QueryKnowledge queries knowledge base via AIZC CLI
func (c *Client) QueryKnowledge(ctx context.Context, query string) (*KnowledgeResponse, error) {
	output, err := c.ExecuteCommand(ctx, "knowledge", "query", query)
	if err != nil {
		return nil, err
	}

	var response KnowledgeResponse
	if err := json.Unmarshal(output, &response); err != nil {
		response.Answer = string(output)
	}

	return &response, nil
}

// AgentConfig represents agent configuration
type AgentConfig struct {
	ID          string                 `json:"id,omitempty"`
	Name        string                 `json:"name"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Skills      []string               `json:"skills"`
	Config      map[string]interface{} `json:"config"`
	LLMConfig   *LLMConfig             `json:"llm_config,omitempty"`
}

// LLMConfig represents LLM configuration
type LLMConfig struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"api_key,omitempty"`
}

// AgentResponse represents agent creation response
type AgentResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// AgentStatus represents agent status
type AgentStatus struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	State     string    `json:"state,omitempty"`
	LastActive time.Time `json:"last_active,omitempty"`
	Metrics   map[string]interface{} `json:"metrics,omitempty"`
}

// TaskRequest represents a task execution request
type TaskRequest struct {
	AgentID     string                 `json:"agent_id,omitempty"`
	TaskType    string                 `json:"task_type"`
	Input       map[string]interface{} `json:"input"`
	Context     map[string]interface{} `json:"context,omitempty"`
	Timeout     int                    `json:"timeout,omitempty"`
}

// TaskResponse represents task execution response
type TaskResponse struct {
	Success bool                   `json:"success"`
	Result  string                 `json:"result"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

// KnowledgeResponse represents knowledge query response
type KnowledgeResponse struct {
	Answer    string   `json:"answer"`
	Sources   []string `json:"sources,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
}
