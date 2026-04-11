// Package dispatcher provides task execution functionality
package dispatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/workflow/models"
)

// NodeTaskExecutor executes workflow nodes
type NodeTaskExecutor struct {
	registry *models.NodeExecutorRegistry
	logger   *slog.Logger
}

// NewNodeTaskExecutor creates a new node task executor
func NewNodeTaskExecutor(registry *models.NodeExecutorRegistry, logger *slog.Logger) *NodeTaskExecutor {
	if logger == nil {
		logger = slog.Default()
	}

	return &NodeTaskExecutor{
		registry: registry,
		logger:   logger,
	}
}

// Execute executes a node task
func (e *NodeTaskExecutor) Execute(ctx context.Context, task *DispatchTask) (*TaskResult, error) {
	// Parse node type from task
	nodeType := models.NodeType(task.Type)

	// Get executor from registry
	executor, err := e.registry.Get(nodeType)
	if err != nil {
		return &TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   fmt.Sprintf("no executor found for node type: %s", task.Type),
		}, nil
	}

	// Build node from task payload
	node := &models.Node{
		ID:     task.NodeID,
		Type:   nodeType,
		Config: task.Payload,
	}

	// Build execution context
	execCtx := models.NewExecutionContext(task.ExecutionID, task.WorkflowID, task.Payload, models.WorkflowSettings{
		DefaultTimeout: task.Timeout,
	})

	// Execute node
	result := executor.Execute(ctx, execCtx, node, task.Payload)

	// Convert to task result
	taskResult := &TaskResult{
		TaskID:   task.ID,
		WorkerID: task.WorkerID,
		Success:  result.Success,
	}

	if result.Success {
		taskResult.Output = result.Output
	} else if result.Error != nil {
		taskResult.Error = result.Error.Error()
	}

	return taskResult, nil
}

// CanExecute checks if this executor can handle the given task type
func (e *NodeTaskExecutor) CanExecute(taskType string) bool {
	nodeType := models.NodeType(taskType)
	_, err := e.registry.Get(nodeType)
	return err == nil
}

// MultiExecutor combines multiple executors
type MultiExecutor struct {
	executors []TaskExecutor
	logger    *slog.Logger
}

// NewMultiExecutor creates a new multi-executor
func NewMultiExecutor(logger *slog.Logger) *MultiExecutor {
	if logger == nil {
		logger = slog.Default()
	}

	return &MultiExecutor{
		executors: make([]TaskExecutor, 0),
		logger:    logger,
	}
}

// Register registers an executor
func (m *MultiExecutor) Register(executor TaskExecutor) {
	m.executors = append(m.executors, executor)
}

// Execute executes a task using the first compatible executor
func (m *MultiExecutor) Execute(ctx context.Context, task *DispatchTask) (*TaskResult, error) {
	for _, executor := range m.executors {
		if executor.CanExecute(task.Type) {
			return executor.Execute(ctx, task)
		}
	}

	return &TaskResult{
		TaskID:  task.ID,
		Success: false,
		Error:   fmt.Sprintf("no executor found for task type: %s", task.Type),
	}, nil
}

// CanExecute checks if any registered executor can handle the task type
func (m *MultiExecutor) CanExecute(taskType string) bool {
	for _, executor := range m.executors {
		if executor.CanExecute(taskType) {
			return true
		}
	}
	return false
}

// HTTPExecutor executes HTTP tasks
type HTTPExecutor struct {
	client HTTPClient
	logger *slog.Logger
}

// HTTPClient interface for HTTP requests
type HTTPClient interface {
	Do(ctx context.Context, method, url string, body interface{}, headers map[string]string) (*HTTPResponse, error)
}

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// NewHTTPExecutor creates a new HTTP executor
func NewHTTPExecutor(client HTTPClient, logger *slog.Logger) *HTTPExecutor {
	if logger == nil {
		logger = slog.Default()
	}

	return &HTTPExecutor{
		client: client,
		logger: logger,
	}
}

// Execute executes an HTTP task
func (e *HTTPExecutor) Execute(ctx context.Context, task *DispatchTask) (*TaskResult, error) {
	// Extract HTTP parameters from payload
	method, _ := task.Payload["method"].(string)
	if method == "" {
		method = "GET"
	}

	url, _ := task.Payload["url"].(string)
	if url == "" {
		return &TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   "URL is required",
		}, nil
	}

	var body interface{}
	if b, ok := task.Payload["body"]; ok {
		body = b
	}

	headers := make(map[string]string)
	if h, ok := task.Payload["headers"].(map[string]interface{}); ok {
		for k, v := range h {
			if s, ok := v.(string); ok {
				headers[k] = s
			}
		}
	}

	// Execute HTTP request
	resp, err := e.client.Do(ctx, method, url, body, headers)
	if err != nil {
		return &TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Parse response body as JSON if possible
	var output interface{}
	if err := json.Unmarshal(resp.Body, &output); err != nil {
		// If not JSON, use raw body as string
		output = string(resp.Body)
	}

	return &TaskResult{
		TaskID:  task.ID,
		Success: resp.StatusCode >= 200 && resp.StatusCode < 300,
		Output: map[string]interface{}{
			"status_code": resp.StatusCode,
			"headers":     resp.Headers,
			"body":        output,
		},
	}, nil
}

// CanExecute checks if this executor can handle HTTP tasks
func (e *HTTPExecutor) CanExecute(taskType string) bool {
	return taskType == "http" || taskType == "api.http" || taskType == "api.http.get"
}

// ScriptExecutor executes script tasks
type ScriptExecutor struct {
	runtime ScriptRuntime
	logger  *slog.Logger
}

// ScriptRuntime interface for script execution
type ScriptRuntime interface {
	Execute(ctx context.Context, language, script string, vars map[string]interface{}) (map[string]interface{}, error)
}

// NewScriptExecutor creates a new script executor
func NewScriptExecutor(runtime ScriptRuntime, logger *slog.Logger) *ScriptExecutor {
	if logger == nil {
		logger = slog.Default()
	}

	return &ScriptExecutor{
		runtime: runtime,
		logger:  logger,
	}
}

// Execute executes a script task
func (e *ScriptExecutor) Execute(ctx context.Context, task *DispatchTask) (*TaskResult, error) {
	// Extract script parameters from payload
	language, _ := task.Payload["language"].(string)
	if language == "" {
		language = "javascript"
	}

	script, _ := task.Payload["script"].(string)
	if script == "" {
		return &TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   "script is required",
		}, nil
	}

	vars := make(map[string]interface{})
	if v, ok := task.Payload["variables"].(map[string]interface{}); ok {
		vars = v
	}

	// Execute script
	output, err := e.runtime.Execute(ctx, language, script, vars)
	if err != nil {
		return &TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output:  output,
	}, nil
}

// CanExecute checks if this executor can handle script tasks
func (e *ScriptExecutor) CanExecute(taskType string) bool {
	return taskType == "script" || taskType == "code"
}
