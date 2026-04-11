// Package graph provides workflow graph structures for strategy workbench
package graph

import (
	"encoding/json"
	"fmt"
	"time"
)

// Workflow represents a trading strategy workflow
type Workflow struct {
	ID          string                 `json:"id" gorm:"primaryKey"`
	UserID      string                 `json:"user_id" gorm:"index"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     int                    `json:"version"`
	Nodes       []Node                 `json:"nodes" gorm:"serializer:json"`
	Edges       []Edge                 `json:"edges" gorm:"serializer:json"`
	Variables   map[string]interface{} `json:"variables" gorm:"serializer:json"`
	Status      WorkflowStatus         `json:"status"`
	IsPublic    bool                   `json:"is_public"`
	Price       string                 `json:"price,omitempty"` // For marketplace
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// WorkflowStatus represents the status of a workflow
type WorkflowStatus string

const (
	WorkflowStatusDraft     WorkflowStatus = "draft"
	WorkflowStatusActive    WorkflowStatus = "active"
	WorkflowStatusPaused    WorkflowStatus = "paused"
	WorkflowStatusArchived  WorkflowStatus = "archived"
)

// Node represents a node in the workflow graph
type Node struct {
	ID       string                 `json:"id"`
	Type     NodeType               `json:"type"`
	Position Position               `json:"position"`
	Data     map[string]interface{} `json:"data"`
	Config   NodeConfig             `json:"config"`
}

// NodeType defines the type of workflow node
type NodeType string

const (
	// Data Nodes
	NodeTypeMarketData   NodeType = "market_data"   // 获取市场数据
	NodeTypeIndicator    NodeType = "indicator"     // 技术指标计算
	NodeTypeSentiment    NodeType = "sentiment"     // 情绪分析

	// Analysis Nodes
	NodeTypeTechnical    NodeType = "technical"     // 技术分析
	NodeTypeMLModel      NodeType = "ml_model"      // ML模型预测
	NodeTypeRLAgent      NodeType = "rl_agent"      // 强化学习Agent

	// Decision Nodes
	NodeTypeCondition    NodeType = "condition"     // 条件判断
	NodeTypeSignal       NodeType = "signal"        // 信号生成
	NodeTypePortfolio    NodeType = "portfolio"     // 组合优化

	// Action Nodes
	NodeTypeRiskCheck    NodeType = "risk_check"    // 风险检查
	NodeTypeExecute      NodeType = "execute"       // 执行交易
	NodeTypeNotify       NodeType = "notify"        // 发送通知

	// Control Nodes
	NodeTypeStart        NodeType = "start"         // 开始节点
	NodeTypeEnd          NodeType = "end"           // 结束节点
	NodeTypeDelay        NodeType = "delay"         // 延迟
	NodeTypeLoop         NodeType = "loop"          // 循环
)

// Position represents node position in the graph
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// NodeConfig contains node-specific configuration
type NodeConfig struct {
	Timeout     int                    `json:"timeout,omitempty"`      // 超时秒数
	Retries     int                    `json:"retries,omitempty"`      // 重试次数
	Inputs      []string               `json:"inputs,omitempty"`       // 输入变量
	Outputs     []string               `json:"outputs,omitempty"`      // 输出变量
	Parameters  map[string]interface{} `json:"parameters,omitempty"`   // 节点参数
	Conditions  []Condition            `json:"conditions,omitempty"`   // 条件配置
}

// Condition represents a conditional branch
type Condition struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Field     string `json:"field"`
	Operator  string `json:"operator"` // eq, ne, gt, lt, gte, lte, contains
	Value     interface{} `json:"value"`
}

// Edge represents a connection between nodes
type Edge struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	Label    string `json:"label,omitempty"`
	Condition string `json:"condition,omitempty"` // 条件边
}

// Execution represents a workflow execution instance
type Execution struct {
	ID         string            `json:"id" gorm:"primaryKey"`
	WorkflowID string            `json:"workflow_id" gorm:"index"`
	UserID     string            `json:"user_id" gorm:"index"`
	AgentID    string            `json:"agent_id,omitempty"`
	Status     ExecutionStatus   `json:"status"`
	Input      map[string]interface{} `json:"input" gorm:"serializer:json"`
	Output     map[string]interface{} `json:"output" gorm:"serializer:json"`
	NodeStates map[string]NodeState   `json:"node_states" gorm:"serializer:json"`
	StartedAt  time.Time         `json:"started_at"`
	EndedAt    *time.Time        `json:"ended_at,omitempty"`
	Error      string            `json:"error,omitempty"`
}

// ExecutionStatus represents execution status
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

// NodeState represents the execution state of a node
type NodeState struct {
	NodeID    string                 `json:"node_id"`
	Status    NodeExecutionStatus    `json:"status"`
	Input     map[string]interface{} `json:"input,omitempty"`
	Output    map[string]interface{} `json:"output,omitempty"`
	StartedAt time.Time              `json:"started_at,omitempty"`
	EndedAt   time.Time              `json:"ended_at,omitempty"`
	Error     string                 `json:"error,omitempty"`
	RetryCount int                   `json:"retry_count"`
}

// NodeExecutionStatus represents node execution status
type NodeExecutionStatus string

const (
	NodeStatusPending   NodeExecutionStatus = "pending"
	NodeStatusRunning   NodeExecutionStatus = "running"
	NodeStatusCompleted NodeExecutionStatus = "completed"
	NodeStatusFailed    NodeExecutionStatus = "failed"
	NodeStatusSkipped   NodeExecutionStatus = "skipped"
)

// Validate validates the workflow graph
func (w *Workflow) Validate() error {
	if len(w.Nodes) == 0 {
		return fmt.Errorf("workflow must have at least one node")
	}

	// Check for start node
	hasStart := false
	for _, node := range w.Nodes {
		if node.Type == NodeTypeStart {
			hasStart = true
			break
		}
	}
	if !hasStart {
		return fmt.Errorf("workflow must have a start node")
	}

	// Check node IDs are unique
	nodeIDs := make(map[string]bool)
	for _, node := range w.Nodes {
		if nodeIDs[node.ID] {
			return fmt.Errorf("duplicate node ID: %s", node.ID)
		}
		nodeIDs[node.ID] = true
	}

	// Check edge references are valid
	for _, edge := range w.Edges {
		if !nodeIDs[edge.Source] {
			return fmt.Errorf("edge references unknown source: %s", edge.Source)
		}
		if !nodeIDs[edge.Target] {
			return fmt.Errorf("edge references unknown target: %s", edge.Target)
		}
	}

	return nil
}

// GetNode gets a node by ID
func (w *Workflow) GetNode(id string) *Node {
	for i := range w.Nodes {
		if w.Nodes[i].ID == id {
			return &w.Nodes[i]
		}
	}
	return nil
}

// GetNextNodes gets the next nodes from a given node
func (w *Workflow) GetNextNodes(nodeID string) []*Node {
	var next []*Node
	for _, edge := range w.Edges {
		if edge.Source == nodeID {
			if node := w.GetNode(edge.Target); node != nil {
				next = append(next, node)
			}
		}
	}
	return next
}

// GetPrevNodes gets the previous nodes from a given node
func (w *Workflow) GetPrevNodes(nodeID string) []*Node {
	var prev []*Node
	for _, edge := range w.Edges {
		if edge.Target == nodeID {
			if node := w.GetNode(edge.Source); node != nil {
				prev = append(prev, node)
			}
		}
	}
	return prev
}

// Clone creates a deep copy of the workflow
func (w *Workflow) Clone() *Workflow {
	data, _ := json.Marshal(w)
	var clone Workflow
	json.Unmarshal(data, &clone)
	clone.ID = ""
	clone.Version = 1
	clone.CreatedAt = time.Time{}
	clone.UpdatedAt = time.Time{}
	return &clone
}

// StrategyTemplate represents a reusable strategy template
type StrategyTemplate struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"` // trend_following, mean_reversion, arbitrage, etc.
	AuthorID    string    `json:"author_id"`
	Workflow    Workflow  `json:"workflow" gorm:"serializer:json"`
	Tags        []string  `json:"tags" gorm:"serializer:json"`
	UsageCount  int       `json:"usage_count"`
	Rating      float64   `json:"rating"`
	IsOfficial  bool      `json:"is_official"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TemplateCategories defines available template categories
var TemplateCategories = []string{
	"trend_following",      // 趋势跟踪
	"mean_reversion",       // 均值回归
	"arbitrage",            // 套利
	"grid_trading",         // 网格交易
	"breakout",             // 突破策略
	"momentum",             // 动量策略
	"ml_prediction",        // ML预测
	"rl_optimized",         // RL优化
	"portfolio_optimization", // 组合优化
	"custom",               // 自定义
}
