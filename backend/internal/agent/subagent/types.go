// Package subagent provides DeerFlow-inspired sub-agent system
// Sub-agents are specialized agents that handle specific tasks
package subagent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/agent/config"
)

// SubAgent represents a specialized sub-agent
// Similar to DeerFlow's built-in agents (bash, python, browser)
type SubAgent interface {
	// GetName returns the sub-agent name
	GetName() string

	// GetDescription returns the sub-agent description
	GetDescription() string

	// GetCapabilities returns the sub-agent capabilities
	GetCapabilities() []string

	// CanHandle checks if this sub-agent can handle the task
	CanHandle(ctx context.Context, task *Task) bool

	// Execute executes the task
	Execute(ctx context.Context, task *Task) (*Result, error)
}

// Task represents a task to be executed by a sub-agent
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`        // e.g., "bash", "python", "search", "file"
	Description string                 `json:"description"` // Natural language description
	Input       map[string]interface{} `json:"input"`       // Task input parameters
	Context     *TaskContext           `json:"context"`     // Execution context
	Timeout     time.Duration          `json:"timeout"`     // Execution timeout
	CreatedAt   time.Time              `json:"created_at"`
}

// TaskContext provides context for task execution
type TaskContext struct {
	UserID      string                 `json:"user_id"`
	WorkspaceID string                 `json:"workspace_id"`
	SessionID   string                 `json:"session_id"`
	AgentConfig *config.AgentConfig    `json:"agent_config,omitempty"`
	Memory      map[string]interface{} `json:"memory,omitempty"`
	Variables   map[string]interface{} `json:"variables,omitempty"`
}

// Result represents the result of a sub-agent execution
type Result struct {
	TaskID      string                 `json:"task_id"`
	Status      Status                 `json:"status"`
	Output      string                 `json:"output"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Artifacts   []Artifact             `json:"artifacts,omitempty"`
	Duration    time.Duration          `json:"duration"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt time.Time              `json:"completed_at"`
}

// Status represents the execution status
type Status string

const (
	StatusPending    Status = "pending"
	StatusRunning    Status = "running"
	StatusSuccess    Status = "success"
	StatusFailed     Status = "failed"
	StatusCancelled  Status = "cancelled"
	StatusTimeout    Status = "timeout"
)

// Artifact represents an artifact produced by sub-agent execution
type Artifact struct {
	Type        string `json:"type"`        // e.g., "file", "image", "code", "log"
	Name        string `json:"name"`
	Content     string `json:"content,omitempty"`
	Path        string `json:"path,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Size        int64  `json:"size,omitempty"`
}

// Registry manages sub-agents
type Registry struct {
	agents map[string]SubAgent
}

// NewRegistry creates a new sub-agent registry
func NewRegistry() *Registry {
	return &Registry{
		agents: make(map[string]SubAgent),
	}
}

// Register registers a sub-agent
func (r *Registry) Register(agent SubAgent) {
	r.agents[agent.GetName()] = agent
}

// Get retrieves a sub-agent by name
func (r *Registry) Get(name string) (SubAgent, bool) {
	agent, ok := r.agents[name]
	return agent, ok
}

// List lists all registered sub-agents
func (r *Registry) List() []SubAgent {
	agents := make([]SubAgent, 0, len(r.agents))
	for _, agent := range r.agents {
		agents = append(agents, agent)
	}
	return agents
}

// Find finds a sub-agent that can handle the task
func (r *Registry) Find(ctx context.Context, task *Task) (SubAgent, bool) {
	// First, try to find by exact type match
	if agent, ok := r.agents[task.Type]; ok {
		if agent.CanHandle(ctx, task) {
			return agent, true
		}
	}

	// Otherwise, find any agent that can handle the task
	for _, agent := range r.agents {
		if agent.CanHandle(ctx, task) {
			return agent, true
		}
	}

	return nil, false
}

// Manager manages sub-agent execution
type Manager struct {
	registry *Registry
}

// NewManager creates a new sub-agent manager
func NewManager(registry *Registry) *Manager {
	return &Manager{registry: registry}
}

// Execute executes a task using the appropriate sub-agent
func (m *Manager) Execute(ctx context.Context, task *Task) (*Result, error) {
	// Find appropriate sub-agent
	agent, ok := m.registry.Find(ctx, task)
	if !ok {
		return nil, fmt.Errorf("no sub-agent found for task type: %s", task.Type)
	}

	// Set default timeout
	if task.Timeout == 0 {
		task.Timeout = 5 * time.Minute
	}

	// Create timeout context
	ctx, cancel := context.WithTimeout(ctx, task.Timeout)
	defer cancel()

	// Execute task
	return agent.Execute(ctx, task)
}

// ExecuteByName executes a task using a specific sub-agent by name
func (m *Manager) ExecuteByName(ctx context.Context, agentName string, task *Task) (*Result, error) {
	agent, ok := m.registry.Get(agentName)
	if !ok {
		return nil, fmt.Errorf("sub-agent not found: %s", agentName)
	}

	// Set default timeout
	if task.Timeout == 0 {
		task.Timeout = 5 * time.Minute
	}

	// Create timeout context
	ctx, cancel := context.WithTimeout(ctx, task.Timeout)
	defer cancel()

	// Execute task
	return agent.Execute(ctx, task)
}

// NewTask creates a new task
func NewTask(taskType, description string, input map[string]interface{}) *Task {
	return &Task{
		ID:          generateTaskID(),
		Type:        taskType,
		Description: description,
		Input:       input,
		CreatedAt:   time.Now(),
	}
}

// WithContext sets the task context
func (t *Task) WithContext(ctx *TaskContext) *Task {
	t.Context = ctx
	return t
}

// WithTimeout sets the task timeout
func (t *Task) WithTimeout(timeout time.Duration) *Task {
	t.Timeout = timeout
	return t
}

// NewSuccessResult creates a successful result
func NewSuccessResult(taskID, output string, data map[string]interface{}) *Result {
	return &Result{
		TaskID:      taskID,
		Status:      StatusSuccess,
		Output:      output,
		Data:        data,
		CompletedAt: time.Now(),
	}
}

// NewErrorResult creates an error result
func NewErrorResult(taskID, errMsg string) *Result {
	return &Result{
		TaskID:      taskID,
		Status:      StatusFailed,
		Error:       errMsg,
		CompletedAt: time.Now(),
	}
}

// AddArtifact adds an artifact to the result
func (r *Result) AddArtifact(artifact Artifact) *Result {
	r.Artifacts = append(r.Artifacts, artifact)
	return r
}

// IsSuccess checks if the result is successful
func (r *Result) IsSuccess() bool {
	return r.Status == StatusSuccess
}

// ToJSON converts result to JSON
func (r *Result) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}

// FromJSON parses result from JSON
func ResultFromJSON(data []byte) (*Result, error) {
	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Helper functions
func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// DefaultSubAgents returns the list of default sub-agents to register
func DefaultSubAgents() []SubAgent {
	return []SubAgent{
		&CodeSubAgent{},
		&SearchSubAgent{},
		&AnalysisSubAgent{},
		&PlanningSubAgent{},
	}
}

// Built-in Sub-Agent Types
const (
	SubAgentTypeCode     = "code"     // Code generation/editing
	SubAgentTypeSearch   = "search"   // Information search
	SubAgentTypeAnalysis = "analysis" // Data analysis
	SubAgentTypePlanning = "planning" // Task planning
	SubAgentTypeReview   = "review"   // Code/content review
	SubAgentTypeTest     = "test"     // Testing
	SubAgentTypeDoc      = "doc"      // Documentation
)
