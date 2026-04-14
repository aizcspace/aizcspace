// Package automation provides automation engine for virtual phones
package automation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/client"
)

// Engine defines automation engine interface
type Engine interface {
	// Script management
	CreateScript(ctx context.Context, script *Script) error
	GetScript(ctx context.Context, scriptID string) (*Script, error)
	ListScripts(ctx context.Context, userID string) ([]*Script, error)
	DeleteScript(ctx context.Context, scriptID string) error

	// Script execution
	ExecuteScript(ctx context.Context, instanceID string, scriptID string, params map[string]interface{}) (*ExecutionResult, error)
	ExecuteActions(ctx context.Context, instanceID string, actions []Action) (*ExecutionResult, error)

	// Execution control
	StopExecution(executionID string) error
	GetExecution(executionID string) (*Execution, bool)
	ListExecutions(instanceID string) ([]*Execution, error)
}

// Script represents an automation script
type Script struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Actions     []Action   `json:"actions"`
	Variables   []Variable `json:"variables"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Action represents a single automation action
type Action struct {
	ID       string                 `json:"id"`
	Type     ActionType             `json:"type"`
	Params   map[string]interface{} `json:"params"`
	Delay    int                    `json:"delay"`    // Delay in milliseconds before next action
	Optional bool                   `json:"optional"` // Whether this action is optional
}

// ActionType represents automation action type
type ActionType string

const (
	ActionTypeClick      ActionType = "click"
	ActionTypeSwipe      ActionType = "swipe"
	ActionTypeType       ActionType = "type"
	ActionTypeKey        ActionType = "key"
	ActionTypeWait       ActionType = "wait"
	ActionTypeScreenshot ActionType = "screenshot"
	ActionTypeLaunchApp  ActionType = "launch_app"
	ActionTypeStopApp    ActionType = "stop_app"
	ActionTypeAssert     ActionType = "assert"
	ActionTypeCondition  ActionType = "condition"
	ActionTypeLoop       ActionType = "loop"
)

// Variable represents a script variable
type Variable struct {
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	DefaultValue interface{} `json:"default_value,omitempty"`
	Required     bool        `json:"required"`
}

// Execution represents a script execution
type Execution struct {
	ID         string          `json:"id"`
	ScriptID   string          `json:"script_id"`
	InstanceID string          `json:"instance_id"`
	UserID     string          `json:"user_id"`
	Status     ExecutionStatus `json:"status"`
	Progress   int             `json:"progress"` // 0-100
	Results    []ActionResult  `json:"results"`
	Error      string          `json:"error,omitempty"`
	StartedAt  time.Time       `json:"started_at"`
	EndedAt    *time.Time      `json:"ended_at,omitempty"`

	// Internal
	stopCh chan struct{} `json:"-"`
}

// ExecutionStatus represents execution status
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusStopped   ExecutionStatus = "stopped"
)

// ActionResult represents the result of an action execution
type ActionResult struct {
	ActionID  string    `json:"action_id"`
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	Duration  int64     `json:"duration"` // milliseconds
	Timestamp time.Time `json:"timestamp"`
}

// ExecutionResult represents the result of a script execution
type ExecutionResult struct {
	ExecutionID string         `json:"execution_id"`
	Success     bool           `json:"success"`
	Message     string         `json:"message,omitempty"`
	Duration    int64          `json:"duration"` // milliseconds
	Results     []ActionResult `json:"results"`
}

// engine implements Engine interface
type engine struct {
	repo           Repository
	adbClient      *client.ADBClient
	logger         *slog.Logger
	serialResolver func(instanceID string) (string, error)

	mu         sync.RWMutex
	executions map[string]*Execution
}

// Repository defines automation repository interface
type Repository interface {
	CreateScript(ctx context.Context, script *Script) error
	GetScript(ctx context.Context, id string) (*Script, error)
	ListScripts(ctx context.Context, userID string) ([]*Script, error)
	DeleteScript(ctx context.Context, id string) error
}

// NewEngine creates a new automation engine
func NewEngine(repo Repository, adbClient *client.ADBClient, logger *slog.Logger, serialResolver func(instanceID string) (string, error)) Engine {
	if logger == nil {
		logger = slog.Default()
	}

	return &engine{
		repo:           repo,
		adbClient:      adbClient,
		logger:         logger,
		serialResolver: serialResolver,
		executions:     make(map[string]*Execution),
	}
}

// CreateScript creates a new script
func (e *engine) CreateScript(ctx context.Context, script *Script) error {
	if script.ID == "" {
		script.ID = generateID()
	}
	script.CreatedAt = time.Now()
	script.UpdatedAt = time.Now()

	return e.repo.CreateScript(ctx, script)
}

// GetScript gets a script by ID
func (e *engine) GetScript(ctx context.Context, scriptID string) (*Script, error) {
	return e.repo.GetScript(ctx, scriptID)
}

// ListScripts lists scripts for a user
func (e *engine) ListScripts(ctx context.Context, userID string) ([]*Script, error) {
	return e.repo.ListScripts(ctx, userID)
}

// DeleteScript deletes a script
func (e *engine) DeleteScript(ctx context.Context, scriptID string) error {
	return e.repo.DeleteScript(ctx, scriptID)
}

// ExecuteScript executes a script on an instance
func (e *engine) ExecuteScript(ctx context.Context, instanceID string, scriptID string, params map[string]interface{}) (*ExecutionResult, error) {
	// Get script
	script, err := e.repo.GetScript(ctx, scriptID)
	if err != nil {
		return nil, fmt.Errorf("failed to get script: %w", err)
	}
	if script == nil {
		return nil, errors.New("script not found")
	}

	// Create execution
	execution := &Execution{
		ID:         generateID(),
		ScriptID:   scriptID,
		InstanceID: instanceID,
		UserID:     script.UserID,
		Status:     ExecutionStatusRunning,
		Results:    make([]ActionResult, 0),
		StartedAt:  time.Now(),
		stopCh:     make(chan struct{}),
	}

	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()

	// Execute in background
	go e.runExecution(execution, script, params)

	return &ExecutionResult{
		ExecutionID: execution.ID,
		Success:     true,
		Message:     "Execution started",
	}, nil
}

// ExecuteActions executes a list of actions directly
func (e *engine) ExecuteActions(ctx context.Context, instanceID string, actions []Action) (*ExecutionResult, error) {
	execution := &Execution{
		ID:         generateID(),
		InstanceID: instanceID,
		Status:     ExecutionStatusRunning,
		Results:    make([]ActionResult, 0),
		StartedAt:  time.Now(),
		stopCh:     make(chan struct{}),
	}

	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()

	// Execute in background
	go e.runActions(execution, actions)

	return &ExecutionResult{
		ExecutionID: execution.ID,
		Success:     true,
		Message:     "Execution started",
	}, nil
}

// runExecution runs a script execution
func (e *engine) runExecution(execution *Execution, script *Script, params map[string]interface{}) {
	defer func() {
		now := time.Now()
		execution.EndedAt = &now
		e.updateExecution(execution)
	}()

	e.logger.Info("script execution started",
		"execution_id", execution.ID,
		"script_id", script.ID,
		"instance_id", execution.InstanceID,
	)

	// Execute actions
	totalActions := len(script.Actions)
	for i, action := range script.Actions {
		select {
		case <-execution.stopCh:
			execution.Status = ExecutionStatusStopped
			return
		default:
		}

		// Update progress
		execution.Progress = (i * 100) / totalActions
		e.updateExecution(execution)

		// Execute action
		result := e.executeAction(execution.InstanceID, action)
		execution.Results = append(execution.Results, result)

		if !result.Success && !action.Optional {
			execution.Status = ExecutionStatusFailed
			execution.Error = fmt.Sprintf("Action %s failed: %s", action.ID, result.Message)
			return
		}

		// Delay before next action
		if action.Delay > 0 {
			time.Sleep(time.Duration(action.Delay) * time.Millisecond)
		}
	}

	execution.Progress = 100
	execution.Status = ExecutionStatusCompleted

	e.logger.Info("script execution completed",
		"execution_id", execution.ID,
		"status", execution.Status,
	)
}

// runActions runs a list of actions
func (e *engine) runActions(execution *Execution, actions []Action) {
	defer func() {
		now := time.Now()
		execution.EndedAt = &now
		e.updateExecution(execution)
	}()

	totalActions := len(actions)
	for i, action := range actions {
		select {
		case <-execution.stopCh:
			execution.Status = ExecutionStatusStopped
			return
		default:
		}

		execution.Progress = (i * 100) / totalActions
		e.updateExecution(execution)

		result := e.executeAction(execution.InstanceID, action)
		execution.Results = append(execution.Results, result)

		if !result.Success && !action.Optional {
			execution.Status = ExecutionStatusFailed
			execution.Error = fmt.Sprintf("Action %s failed: %s", action.ID, result.Message)
			return
		}

		if action.Delay > 0 {
			time.Sleep(time.Duration(action.Delay) * time.Millisecond)
		}
	}

	execution.Progress = 100
	execution.Status = ExecutionStatusCompleted
}

// executeAction executes a single action
func (e *engine) executeAction(instanceID string, action Action) ActionResult {
	start := time.Now()
	result := ActionResult{
		ActionID:  action.ID,
		Timestamp: start,
	}

	serial, err := e.serialResolver(instanceID)
	if err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("failed to resolve device serial: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	switch action.Type {
	case ActionTypeClick:
		x, _ := action.Params["x"].(float64)
		y, _ := action.Params["y"].(float64)
		err := e.adbClient.Tap(serial, int(x), int(y))
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	case ActionTypeSwipe:
		x1, _ := action.Params["x1"].(float64)
		y1, _ := action.Params["y1"].(float64)
		x2, _ := action.Params["x2"].(float64)
		y2, _ := action.Params["y2"].(float64)
		duration, _ := action.Params["duration"].(float64)
		err := e.adbClient.Swipe(serial, int(x1), int(y1), int(x2), int(y2), int(duration))
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	case ActionTypeType:
		text, _ := action.Params["text"].(string)
		err := e.adbClient.InputText(serial, text)
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	case ActionTypeKey:
		keyCode, _ := action.Params["key_code"].(float64)
		err := e.adbClient.PressKey(serial, int(keyCode))
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	case ActionTypeWait:
		duration, _ := action.Params["duration"].(float64)
		time.Sleep(time.Duration(duration) * time.Millisecond)
		result.Success = true

	case ActionTypeLaunchApp:
		packageName, _ := action.Params["package_name"].(string)
		activity, _ := action.Params["activity"].(string)
		err := e.adbClient.LaunchApp(serial, packageName, activity)
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	case ActionTypeStopApp:
		packageName, _ := action.Params["package_name"].(string)
		err := e.adbClient.StopApp(serial, packageName)
		result.Success = err == nil
		if err != nil {
			result.Message = err.Error()
		}

	default:
		result.Success = false
		result.Message = fmt.Sprintf("unknown action type: %s", action.Type)
	}

	result.Duration = time.Since(start).Milliseconds()
	return result
}

// StopExecution stops a running execution
func (e *engine) StopExecution(executionID string) error {
	e.mu.RLock()
	execution, ok := e.executions[executionID]
	e.mu.RUnlock()

	if !ok {
		return errors.New("execution not found")
	}

	if execution.Status != ExecutionStatusRunning {
		return errors.New("execution is not running")
	}

	close(execution.stopCh)
	return nil
}

// GetExecution gets an execution by ID
func (e *engine) GetExecution(executionID string) (*Execution, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	execution, ok := e.executions[executionID]
	return execution, ok
}

// ListExecutions lists executions for an instance
func (e *engine) ListExecutions(instanceID string) ([]*Execution, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var executions []*Execution
	for _, execution := range e.executions {
		if execution.InstanceID == instanceID {
			executions = append(executions, execution)
		}
	}

	return executions, nil
}

// updateExecution updates execution in the map
func (e *engine) updateExecution(execution *Execution) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.executions[execution.ID] = execution
}

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("exec_%d", time.Now().UnixNano())
}

// ParseScript parses a script from JSON
func ParseScript(data []byte) (*Script, error) {
	var script Script
	if err := json.Unmarshal(data, &script); err != nil {
		return nil, err
	}
	return &script, nil
}
