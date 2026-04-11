// Package models provides core workflow data models
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Workflow represents a workflow definition
type Workflow struct {
	ID          string                 `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string                 `json:"name" gorm:"index"`
	Description string                 `json:"description"`
	Version     int                    `json:"version" gorm:"default:1"`
	Nodes       []Node                 `json:"nodes" gorm:"serializer:json"`
	Edges       []Edge                 `json:"edges" gorm:"serializer:json"`
	Variables   map[string]Variable    `json:"variables" gorm:"serializer:json"`
	Settings    WorkflowSettings       `json:"settings" gorm:"serializer:json"`
	Metadata    map[string]interface{} `json:"metadata" gorm:"serializer:json"`
	CreatedBy   string                 `json:"created_by" gorm:"index"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	DeletedAt   *time.Time             `json:"deleted_at,omitempty" gorm:"index"`
}

// NewWorkflow creates a new workflow with generated ID
func NewWorkflow(name, description string) *Workflow {
	return &Workflow{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Version:     1,
		Nodes:       make([]Node, 0),
		Edges:       make([]Edge, 0),
		Variables:   make(map[string]Variable),
		Settings:    DefaultWorkflowSettings(),
		Metadata:    make(map[string]interface{}),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// Node represents a workflow node
type Node struct {
	ID       string                 `json:"id"`
	Type     NodeType               `json:"type"`
	Name     string                 `json:"name"`
	Position Position               `json:"position"`
	Config   map[string]interface{} `json:"config"`
	Inputs   []Port                 `json:"inputs,omitempty"`
	Outputs  []Port                 `json:"outputs,omitempty"`
}

// NodeType represents the type of a workflow node
type NodeType string

// Node type constants based on frontend nodeCatalog.ts
const (
	NodeTypeTask           NodeType = "task"
	NodeTypeLLM            NodeType = "llm.chat"
	NodeTypeLLMTools       NodeType = "llm.tools"
	NodeTypeCondition      NodeType = "control.if"
	NodeTypeSwitch         NodeType = "control.switch"
	NodeTypeLoop           NodeType = "transform.foreach"
	NodeTypeHTTP           NodeType = "http"
	NodeTypeHTTPGet        NodeType = "api.http.get"
	NodeTypeHTTPPost       NodeType = "api.http"
	NodeTypeCode           NodeType = "script"
	NodeTypeRAGSearch      NodeType = "r2r.search"
	NodeTypeRAG            NodeType = "r2r.rag"
	NodeTypeMCP            NodeType = "mcp.shell.exec"
	NodeTypeTransform      NodeType = "transform.map"
	NodeTypeFilter         NodeType = "transform.filter"
	NodeTypeInput          NodeType = "flow.start"
	NodeTypeOutput         NodeType = "flow.end"
	NodeTypeDelay          NodeType = "control.delay"
	NodeTypeRetry          NodeType = "control.retry"
	NodeTypeParallel       NodeType = "control.parallel"
	NodeTypeSubflow        NodeType = "structure.subflow"
	NodeTypeDBQuery        NodeType = "db.query"
	NodeTypeVectorDB       NodeType = "vectordb.query"
	NodeTypePinecone       NodeType = "pinecone.query"
	NodeTypeNotifyEmail    NodeType = "notify.email"
	NodeTypeNotifySMS      NodeType = "notify.sms"
	NodeTypeKafka          NodeType = "queue.kafka.publish"
	NodeTypeBrowser        NodeType = "browser.fetch"
	NodeTypeParseHTML      NodeType = "parse.html"
	NodeTypeParseJSON      NodeType = "parse.json"
	NodeTypeSkill          NodeType = "skill.execute"
	NodeTypeTriggerCron    NodeType = "trigger.cron"
	NodeTypeTriggerWebhook NodeType = "trigger.webhook"
	// AutoResearch Ratchet Loop - 自动迭代优化节点
	// 参考: references/autoresearch/ (Karpathy AutoResearch)
	// 通过矿工 Bifrost AI API 驱动自动化科研迭代
	NodeTypeAutoResearch NodeType = "ai.autoresearch"
)

// Port represents a node port (input or output)
type Port struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Required bool        `json:"required"`
	Default  interface{} `json:"default,omitempty"`
}

// Position represents node position in the editor
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Edge represents a connection between nodes
type Edge struct {
	ID           string                 `json:"id"`
	Source       string                 `json:"source"`
	SourceHandle string                 `json:"sourceHandle,omitempty"`
	Target       string                 `json:"target"`
	TargetHandle string                 `json:"targetHandle,omitempty"`
	Type         string                 `json:"type,omitempty"`
	Animated     bool                   `json:"animated,omitempty"`
	Label        string                 `json:"label,omitempty"`
	Config       map[string]interface{} `json:"config,omitempty"`
}

// Variable represents a workflow variable definition
type Variable struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Description string      `json:"description,omitempty"`
	Default     interface{} `json:"default,omitempty"`
	Required    bool        `json:"required,omitempty"`
}

// WorkflowSettings represents workflow execution settings
type WorkflowSettings struct {
	MaxConcurrentRuns int               `json:"max_concurrent_runs"`
	DefaultTimeout    time.Duration     `json:"default_timeout"`
	RetryPolicy       RetryPolicy       `json:"retry_policy"`
	ErrorStrategy     ErrorStrategy     `json:"error_strategy"`
	Environment       map[string]string `json:"environment,omitempty"`
}

// DefaultWorkflowSettings returns default workflow settings
func DefaultWorkflowSettings() WorkflowSettings {
	return WorkflowSettings{
		MaxConcurrentRuns: 100,
		DefaultTimeout:    time.Hour,
		RetryPolicy: RetryPolicy{
			MaxRetries:  3,
			BackoffType: BackoffExponential,
			BaseDelay:   time.Second,
		},
		ErrorStrategy: ErrorStrategyStop,
		Environment:   make(map[string]string),
	}
}

// RetryPolicy represents retry configuration
type RetryPolicy struct {
	MaxRetries  int           `json:"max_retries"`
	BackoffType BackoffType   `json:"backoff_type"`
	BaseDelay   time.Duration `json:"base_delay"`
	MaxDelay    time.Duration `json:"max_delay,omitempty"`
}

// BackoffType represents retry backoff strategy
type BackoffType string

const (
	BackoffFixed       BackoffType = "fixed"
	BackoffLinear      BackoffType = "linear"
	BackoffExponential BackoffType = "expo"
)

// ErrorStrategy represents error handling strategy
type ErrorStrategy string

const (
	ErrorStrategyStop     ErrorStrategy = "stop"
	ErrorStrategyContinue ErrorStrategy = "continue"
	ErrorStrategyRetry    ErrorStrategy = "retry"
)

// Execution represents a workflow execution instance
type Execution struct {
	ID          string          `json:"id" gorm:"primaryKey;type:uuid"`
	WorkflowID  string          `json:"workflow_id" gorm:"index"`
	Workflow    *Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	Status      ExecutionStatus `json:"status" gorm:"index"`
	Inputs      json.RawMessage `json:"inputs" gorm:"type:jsonb"`
	Outputs     json.RawMessage `json:"outputs" gorm:"type:jsonb"`
	NodeStates  []NodeState     `json:"node_states" gorm:"serializer:json"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	TriggeredBy string          `json:"triggered_by"`
	TriggerType TriggerType     `json:"trigger_type"`
}

// NewExecution creates a new execution instance
func NewExecution(workflowID string, inputs map[string]interface{}) (*Execution, error) {
	inputsJSON, err := json.Marshal(inputs)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal inputs: %w", err)
	}

	return &Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		Status:     ExecutionStatusPending,
		Inputs:     inputsJSON,
		NodeStates: make([]NodeState, 0),
		StartedAt:  time.Now(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}, nil
}

// ExecutionStatus represents the status of a workflow execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusPaused    ExecutionStatus = "paused"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
	ExecutionStatusRetrying  ExecutionStatus = "retrying"
	ExecutionStatusTimedOut  ExecutionStatus = "timed_out"
)

// TriggerType represents how the execution was triggered
type TriggerType string

const (
	TriggerTypeManual  TriggerType = "manual"
	TriggerTypeCron    TriggerType = "cron"
	TriggerTypeWebhook TriggerType = "webhook"
	TriggerTypeAPI     TriggerType = "api"
	TriggerTypeSubflow TriggerType = "subflow"
	TriggerTypeEvent   TriggerType = "event"
)

// NodeState represents the execution state of a node
type NodeState struct {
	NodeID      string          `json:"node_id"`
	Status      ExecutionStatus `json:"status"`
	Inputs      json.RawMessage `json:"inputs,omitempty"`
	Outputs     json.RawMessage `json:"outputs,omitempty"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Error       string          `json:"error,omitempty"`
	RetryCount  int             `json:"retry_count"`
}

// Validate validates the workflow definition
func (w *Workflow) Validate() error {
	if w.Name == "" {
		return errors.New("workflow name is required")
	}

	if len(w.Nodes) == 0 {
		return errors.New("workflow must have at least one node")
	}

	// Check for duplicate node IDs
	nodeIDs := make(map[string]bool)
	for _, node := range w.Nodes {
		if node.ID == "" {
			return errors.New("node ID is required")
		}
		if nodeIDs[node.ID] {
			return fmt.Errorf("duplicate node ID: %s", node.ID)
		}
		nodeIDs[node.ID] = true
	}

	// Validate edges reference existing nodes
	for _, edge := range w.Edges {
		if edge.Source == "" || edge.Target == "" {
			return errors.New("edge source and target are required")
		}
		if !nodeIDs[edge.Source] {
			return fmt.Errorf("edge references non-existent source node: %s", edge.Source)
		}
		if !nodeIDs[edge.Target] {
			return fmt.Errorf("edge references non-existent target node: %s", edge.Target)
		}
	}

	// Check for cycles
	if err := w.checkCycles(); err != nil {
		return err
	}

	return nil
}

// checkCycles performs a simple cycle detection
func (w *Workflow) checkCycles() error {
	// Build adjacency list
	adj := make(map[string][]string)
	for _, edge := range w.Edges {
		adj[edge.Source] = append(adj[edge.Source], edge.Target)
	}

	// DFS to detect cycles
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var dfs func(node string) bool
	dfs = func(node string) bool {
		visited[node] = true
		recStack[node] = true

		for _, neighbor := range adj[node] {
			if !visited[neighbor] {
				if dfs(neighbor) {
					return true
				}
			} else if recStack[neighbor] {
				return true
			}
		}

		recStack[node] = false
		return false
	}

	for _, node := range w.Nodes {
		if !visited[node.ID] {
			if dfs(node.ID) {
				return errors.New("workflow contains a cycle")
			}
		}
	}

	return nil
}

// GetNodeByID returns a node by its ID
func (w *Workflow) GetNodeByID(id string) (*Node, error) {
	for i := range w.Nodes {
		if w.Nodes[i].ID == id {
			return &w.Nodes[i], nil
		}
	}
	return nil, fmt.Errorf("node not found: %s", id)
}

// GetOutgoingEdges returns all edges originating from a node
func (w *Workflow) GetOutgoingEdges(nodeID string) []Edge {
	edges := make([]Edge, 0)
	for _, edge := range w.Edges {
		if edge.Source == nodeID {
			edges = append(edges, edge)
		}
	}
	return edges
}

// GetIncomingEdges returns all edges targeting a node
func (w *Workflow) GetIncomingEdges(nodeID string) []Edge {
	edges := make([]Edge, 0)
	for _, edge := range w.Edges {
		if edge.Target == nodeID {
			edges = append(edges, edge)
		}
	}
	return edges
}

// GetRootNodes returns nodes with no incoming edges (entry points)
func (w *Workflow) GetRootNodes() []Node {
	inDegree := make(map[string]int)
	for _, node := range w.Nodes {
		inDegree[node.ID] = 0
	}
	for _, edge := range w.Edges {
		inDegree[edge.Target]++
	}

	roots := make([]Node, 0)
	for _, node := range w.Nodes {
		if inDegree[node.ID] == 0 {
			roots = append(roots, node)
		}
	}
	return roots
}

// TopologicalSort returns nodes sorted in topological order
func (w *Workflow) TopologicalSort() ([]Node, error) {
	// Build in-degree map
	inDegree := make(map[string]int)
	for _, node := range w.Nodes {
		inDegree[node.ID] = 0
	}
	for _, edge := range w.Edges {
		inDegree[edge.Target]++
	}

	// Build adjacency list
	adj := make(map[string][]string)
	for _, edge := range w.Edges {
		adj[edge.Source] = append(adj[edge.Source], edge.Target)
	}

	// Kahn's algorithm
	queue := make([]string, 0)
	for _, node := range w.Nodes {
		if inDegree[node.ID] == 0 {
			queue = append(queue, node.ID)
		}
	}

	sorted := make([]Node, 0, len(w.Nodes))
	nodeMap := make(map[string]Node)
	for _, node := range w.Nodes {
		nodeMap[node.ID] = node
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		sorted = append(sorted, nodeMap[current])

		for _, neighbor := range adj[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(sorted) != len(w.Nodes) {
		return nil, errors.New("workflow contains a cycle")
	}

	return sorted, nil
}

// TableName returns the database table name for Workflow
func (Workflow) TableName() string {
	return "workflows"
}

// TableName returns the database table name for Execution
func (Execution) TableName() string {
	return "workflow_executions"
}
