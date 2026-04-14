// Package workflow provides AI-driven workflow execution for financial tasks
package workflow

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"gaas-platform/backend/internal/financial/aizc"
)

// Engine manages financial AI workflows
type Engine struct {
	mu         sync.RWMutex
	templates  map[string]*Template
	executions map[string]*Execution
	aizcClient *aizc.Client
}

// Template defines a reusable workflow template
type Template struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Steps       []Step                 `json:"steps"`
	Config      map[string]interface{} `json:"config"`
	CreatedAt   time.Time              `json:"created_at"`
}

// Step represents a single step in a workflow
type Step struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     StepType               `json:"type"`
	Config   map[string]interface{} `json:"config"`
	Inputs   []string               `json:"inputs"`   // IDs of previous steps
	Outputs  []string               `json:"outputs"`  // Output variable names
	Timeout  int                    `json:"timeout"`  // Timeout in seconds
	Retries  int                    `json:"retries"`  // Number of retries
}

// StepType defines the type of workflow step
type StepType string

const (
	StepTypeMarketData    StepType = "market_data"     // 获取市场数据
	StepTypeTechnical     StepType = "technical_analysis" // 技术分析
	StepTypeSentiment     StepType = "sentiment_analysis" // 情绪分析
	StepTypeDecision      StepType = "trading_decision"   // 交易决策
	StepTypeRiskCheck     StepType = "risk_check"      // 风险检查
	StepTypeExecute       StepType = "execute_trade"   // 执行交易
	StepTypeNotification  StepType = "notification"    // 发送通知
	StepTypeAIZC          StepType = "aizc_task"       // AIZC任务
	StepTypeCondition     StepType = "condition"       // 条件判断
	StepTypeLoop          StepType = "loop"            // 循环
)

// Execution represents a running workflow instance
type Execution struct {
	ID        string                 `json:"id"`
	TemplateID string                `json:"template_id"`
	UserID    string                 `json:"user_id"`
	AgentID   string                 `json:"agent_id"`
	Status    ExecutionStatus        `json:"status"`
	Steps     []StepExecution        `json:"steps"`
	Variables map[string]interface{} `json:"variables"`
	StartedAt time.Time              `json:"started_at"`
	EndedAt   *time.Time             `json:"ended_at,omitempty"`
}

// ExecutionStatus represents the status of a workflow execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

// StepExecution represents the execution of a single step
type StepExecution struct {
	StepID     string                 `json:"step_id"`
	Status     StepStatus             `json:"status"`
	Input      map[string]interface{} `json:"input"`
	Output     map[string]interface{} `json:"output"`
	StartedAt  time.Time              `json:"started_at"`
	EndedAt    *time.Time             `json:"ended_at,omitempty"`
	Error      string                 `json:"error,omitempty"`
	RetryCount int                    `json:"retry_count"`
}

// StepStatus represents the status of a step execution
type StepStatus string

const (
	StepStatusPending   StepStatus = "pending"
	StepStatusRunning   StepStatus = "running"
	StepStatusCompleted StepStatus = "completed"
	StepStatusFailed    StepStatus = "failed"
	StepStatusSkipped   StepStatus = "skipped"
)

// NewEngine creates a new workflow engine
func NewEngine() *Engine {
	return &Engine{
		templates:  make(map[string]*Template),
		executions: make(map[string]*Execution),
	}
}

// SetAIZCClient sets the AIZC client for AIZC task execution
func (e *Engine) SetAIZCClient(client *aizc.Client) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.aizcClient = client
}

// RegisterTemplate registers a workflow template
func (e *Engine) RegisterTemplate(template *Template) {
	e.mu.Lock()
	defer e.mu.Unlock()

	template.ID = generateID()
	template.CreatedAt = time.Now()
	e.templates[template.ID] = template

	log.Printf("Registered workflow template: %s (%s)", template.Name, template.ID)
}

// GetTemplate gets a workflow template by ID
func (e *Engine) GetTemplate(id string) (*Template, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	template, ok := e.templates[id]
	if !ok {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	return template, nil
}

// ListTemplates lists all workflow templates
func (e *Engine) ListTemplates() []*Template {
	e.mu.RLock()
	defer e.mu.RUnlock()

	templates := make([]*Template, 0, len(e.templates))
	for _, t := range e.templates {
		templates = append(templates, t)
	}
	return templates
}

// ExecuteWorkflow starts a new workflow execution
func (e *Engine) ExecuteWorkflow(ctx context.Context, templateID string, userID string, inputs map[string]interface{}) (*Execution, error) {
	template, err := e.GetTemplate(templateID)
	if err != nil {
		return nil, err
	}

	execution := &Execution{
		ID:         generateID(),
		TemplateID: templateID,
		UserID:     userID,
		Status:     ExecutionStatusRunning,
		Steps:      make([]StepExecution, len(template.Steps)),
		Variables:  inputs,
		StartedAt:  time.Now(),
	}

	for i, step := range template.Steps {
		execution.Steps[i] = StepExecution{
			StepID:    step.ID,
			Status:    StepStatusPending,
			Input:     make(map[string]interface{}),
			Output:    make(map[string]interface{}),
			StartedAt: time.Now(),
		}
	}

	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()

	// Execute workflow asynchronously
	go e.runWorkflow(ctx, execution, template)

	return execution, nil
}

// runWorkflow executes the workflow steps
func (e *Engine) runWorkflow(ctx context.Context, execution *Execution, template *Template) {
	defer func() {
		execution.Status = ExecutionStatusCompleted
		execution.EndedAt = &[]time.Time{time.Now()}[0]
		e.saveExecution(execution)
	}()

	for i, step := range template.Steps {
		stepExec := &execution.Steps[i]
		stepExec.Status = StepStatusRunning
		stepExec.StartedAt = time.Now()

		// Prepare step inputs from variables
		for _, inputVar := range step.Inputs {
			if val, ok := execution.Variables[inputVar]; ok {
				stepExec.Input[inputVar] = val
			}
		}

		// Execute step
		output, err := e.executeStep(ctx, step, stepExec.Input)
		if err != nil {
			stepExec.Status = StepStatusFailed
			stepExec.Error = err.Error()
			stepExec.EndedAt = &[]time.Time{time.Now()}[0]

			// Check if we should retry
			if stepExec.RetryCount < step.Retries {
				stepExec.RetryCount++
				i-- // Retry this step
				continue
			}

			execution.Status = ExecutionStatusFailed
			return
		}

		stepExec.Output = output
		stepExec.Status = StepStatusCompleted
		stepExec.EndedAt = &[]time.Time{time.Now()}[0]

		// Update variables with step outputs
		for _, outputVar := range step.Outputs {
			if val, ok := output[outputVar]; ok {
				execution.Variables[outputVar] = val
			}
		}

		e.saveExecution(execution)
	}
}

// executeStep executes a single workflow step
func (e *Engine) executeStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	switch step.Type {
	case StepTypeMarketData:
		return e.executeMarketDataStep(ctx, step, inputs)
	case StepTypeTechnical:
		return e.executeTechnicalStep(ctx, step, inputs)
	case StepTypeDecision:
		return e.executeDecisionStep(ctx, step, inputs)
	case StepTypeRiskCheck:
		return e.executeRiskCheckStep(ctx, step, inputs)
	case StepTypeExecute:
		return e.executeExecuteStep(ctx, step, inputs)
	case StepTypeAIZC:
		return e.executeAIZCStep(ctx, step, inputs)
	case StepTypeCondition:
		return e.executeConditionStep(ctx, step, inputs)
	default:
		return nil, fmt.Errorf("unknown step type: %s", step.Type)
	}
}

// executeMarketDataStep fetches market data
func (e *Engine) executeMarketDataStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	symbol, _ := inputs["symbol"].(string)
	if symbol == "" {
		return nil, fmt.Errorf("symbol is required")
	}

	// Mock market data
	return map[string]interface{}{
		"symbol":     symbol,
		"price":      65000.0,
		"change_24h": 2.5,
		"volume_24h": 1000000000.0,
		"timestamp":  time.Now().Unix(),
	}, nil
}

// executeTechnicalStep performs technical analysis
func (e *Engine) executeTechnicalStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	// Mock technical analysis
	return map[string]interface{}{
		"trend":      "bullish",
		"rsi":        55.0,
		"macd":       0.5,
		"ema20":      64000.0,
		"ema50":      63000.0,
		"signals":    []string{"ema_crossover"},
	}, nil
}

// executeDecisionStep makes trading decisions
func (e *Engine) executeDecisionStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	// Mock decision
	return map[string]interface{}{
		"action":     "BUY",
		"confidence": 0.75,
		"size":       "0.01",
		"price":      "65000",
		"reason":     "Bullish trend with positive MACD",
	}, nil
}

// executeRiskCheckStep performs risk checks
func (e *Engine) executeRiskCheckStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	// Mock risk check
	return map[string]interface{}{
		"passed":   true,
		"risk_level": "low",
		"checks": []map[string]interface{}{
			{"rule": "position_size", "passed": true},
			{"rule": "daily_loss", "passed": true},
		},
	}, nil
}

// executeExecuteStep executes a trade
func (e *Engine) executeExecuteStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	// Mock trade execution
	return map[string]interface{}{
		"order_id": generateID(),
		"status":   "filled",
		"filled_price": inputs["price"],
		"filled_size":  inputs["size"],
		"timestamp":    time.Now().Unix(),
	}, nil
}

// executeAIZCStep executes an AIZC task
func (e *Engine) executeAIZCStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	e.mu.RLock()
	client := e.aizcClient
	e.mu.RUnlock()

	if client == nil {
		return nil, fmt.Errorf("AIZC client not configured")
	}

	taskType, _ := step.Config["task_type"].(string)
	if taskType == "" {
		taskType = "financial_analysis"
	}

	timeout := 30
	if t, ok := step.Config["timeout"].(int); ok && t > 0 {
		timeout = t
	}

	task := &aizc.TaskRequest{
		TaskType: taskType,
		Input:    inputs,
		Context: map[string]interface{}{
			"step_id":    step.ID,
			"step_name":  step.Name,
			"config":     step.Config,
		},
		Timeout: timeout,
	}

	response, err := client.ExecuteTask(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("AIZC task execution failed: %w", err)
	}

	result := map[string]interface{}{
		"aizc_result": response.Result,
		"success":     response.Success,
		"output":      inputs,
	}

	if response.Data != nil {
		for k, v := range response.Data {
			result[k] = v
		}
	}

	if response.Error != "" {
		result["error"] = response.Error
		return result, fmt.Errorf("AIZC task error: %s", response.Error)
	}

	return result, nil
}

// executeConditionStep evaluates a condition
func (e *Engine) executeConditionStep(ctx context.Context, step Step, inputs map[string]interface{}) (map[string]interface{}, error) {
	// Mock condition evaluation
	return map[string]interface{}{
		"condition_met": true,
		"result":        true,
	}, nil
}

// GetExecution gets a workflow execution by ID
func (e *Engine) GetExecution(id string) (*Execution, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	execution, ok := e.executions[id]
	if !ok {
		return nil, fmt.Errorf("execution not found: %s", id)
	}
	return execution, nil
}

// ListExecutions lists workflow executions
func (e *Engine) ListExecutions(userID string) []*Execution {
	e.mu.RLock()
	defer e.mu.RUnlock()

	executions := make([]*Execution, 0)
	for _, exec := range e.executions {
		if exec.UserID == userID {
			executions = append(executions, exec)
		}
	}
	return executions
}

// CancelExecution cancels a running workflow
func (e *Engine) CancelExecution(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	execution, ok := e.executions[id]
	if !ok {
		return fmt.Errorf("execution not found: %s", id)
	}

	if execution.Status != ExecutionStatusRunning {
		return fmt.Errorf("execution is not running")
	}

	execution.Status = ExecutionStatusCancelled
	execution.EndedAt = &[]time.Time{time.Now()}[0]

	return nil
}

// saveExecution saves execution state
func (e *Engine) saveExecution(execution *Execution) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.executions[execution.ID] = execution
}

// CreateDefaultTemplates creates default workflow templates
func (e *Engine) CreateDefaultTemplates() {
	// Trading workflow template
	tradingTemplate := &Template{
		Name:        "Automated Trading",
		Description: "Standard automated trading workflow",
		Steps: []Step{
			{
				ID:   "step1",
				Name: "Get Market Data",
				Type: StepTypeMarketData,
				Config: map[string]interface{}{
					"timeframe": "1h",
				},
				Outputs: []string{"market_data"},
			},
			{
				ID:      "step2",
				Name:    "Technical Analysis",
				Type:    StepTypeTechnical,
				Inputs:  []string{"market_data"},
				Outputs: []string{"analysis"},
			},
			{
				ID:      "step3",
				Name:    "Trading Decision",
				Type:    StepTypeDecision,
				Inputs:  []string{"market_data", "analysis"},
				Outputs: []string{"decision"},
			},
			{
				ID:      "step4",
				Name:    "Risk Check",
				Type:    StepTypeRiskCheck,
				Inputs:  []string{"decision"},
				Outputs: []string{"risk_result"},
			},
			{
				ID:      "step5",
				Name:    "Execute Trade",
				Type:    StepTypeExecute,
				Inputs:  []string{"decision", "risk_result"},
				Outputs: []string{"trade_result"},
				Timeout: 30,
			},
		},
	}
	e.RegisterTemplate(tradingTemplate)

	// Market analysis workflow
	analysisTemplate := &Template{
		Name:        "Market Analysis",
		Description: "Comprehensive market analysis workflow",
		Steps: []Step{
			{
				ID:      "step1",
				Name:    "Get Market Data",
				Type:    StepTypeMarketData,
				Outputs: []string{"market_data"},
			},
			{
				ID:      "step2",
				Name:    "Technical Analysis",
				Type:    StepTypeTechnical,
				Inputs:  []string{"market_data"},
				Outputs: []string{"technical"},
			},
			{
				ID:      "step3",
				Name:    "Sentiment Analysis",
				Type:    StepTypeAIZC,
				Inputs:  []string{"market_data"},
				Config: map[string]interface{}{
					"task_type": "sentiment_analysis",
				},
				Outputs: []string{"sentiment"},
			},
		},
	}
	e.RegisterTemplate(analysisTemplate)
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
