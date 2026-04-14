// Package engine provides the core workflow execution engine
// implementing DAG-based workflow orchestration with state management
package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// WorkflowStatus represents the current state of a workflow
type WorkflowStatus string

const (
	WorkflowStatusPending    WorkflowStatus = "pending"
	WorkflowStatusRunning    WorkflowStatus = "running"
	WorkflowStatusPaused     WorkflowStatus = "paused"
	WorkflowStatusCompleted  WorkflowStatus = "completed"
	WorkflowStatusFailed     WorkflowStatus = "failed"
	WorkflowStatusCancelled  WorkflowStatus = "cancelled"
	WorkflowStatusRetrying   WorkflowStatus = "retrying"
)

// TaskStatus represents the current state of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusScheduled  TaskStatus = "scheduled"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusSkipped    TaskStatus = "skipped"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// RetryPolicy defines how retries should be handled
type RetryPolicy struct {
	MaxRetries      int           `json:"max_retries"`
	InitialInterval time.Duration `json:"initial_interval"`
	MaxInterval     time.Duration `json:"max_interval"`
	BackoffFactor   float64       `json:"backoff_factor"`
	RetryableErrors []string      `json:"retryable_errors"`
}

// DefaultRetryPolicy returns a default retry policy
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxRetries:      3,
		InitialInterval: 1 * time.Second,
		MaxInterval:     60 * time.Second,
		BackoffFactor:   2.0,
		RetryableErrors: []string{},
	}
}

// WorkflowDefinition defines a workflow DAG
type WorkflowDefinition struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Tasks       []*TaskDefinition      `json:"tasks"`
	Variables   map[string]interface{} `json:"variables"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// TaskDefinition defines a single task in a workflow
type TaskDefinition struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Type          string            `json:"type"`
	Config        map[string]interface{} `json:"config"`
	Dependencies  []string          `json:"dependencies"`
	RetryPolicy   *RetryPolicy      `json:"retry_policy"`
	Timeout       time.Duration     `json:"timeout"`
	Inputs        map[string]string `json:"inputs"`  // task_id.output_key -> input_key
	Outputs       []string          `json:"outputs"`
	Conditions    *TaskConditions   `json:"conditions,omitempty"`
}

// TaskConditions defines conditional execution
type TaskConditions struct {
	If     string `json:"if,omitempty"`     // Expression to evaluate
	Unless string `json:"unless,omitempty"` // Expression that must be false
	Loop   *LoopConfig `json:"loop,omitempty"`
}

// LoopConfig defines loop configuration
type LoopConfig struct {
	ForEach string `json:"for_each"` // Variable to iterate over
	Index   string `json:"index"`    // Index variable name
	Item    string `json:"item"`     // Item variable name
}

// WorkflowInstance represents a running workflow instance
type WorkflowInstance struct {
	ID               string                 `json:"id"`
	DefinitionID     string                 `json:"definition_id"`
	Status           WorkflowStatus         `json:"status"`
	Variables        map[string]interface{} `json:"variables"`
	TaskStates       map[string]*TaskState  `json:"task_states"`
	StartedAt        *time.Time             `json:"started_at"`
	CompletedAt      *time.Time             `json:"completed_at"`
	CurrentTaskIDs   []string               `json:"current_task_ids"`
	CompletedTasks   []string               `json:"completed_tasks"`
	FailedTasks      []string               `json:"failed_tasks"`
	RetryCount       map[string]int         `json:"retry_count"`
	ParentID         *string                `json:"parent_id,omitempty"`
	TriggeredBy      string                 `json:"triggered_by"`
	mu               sync.RWMutex
}

// TaskState represents the state of a task execution
type TaskState struct {
	TaskID        string                 `json:"task_id"`
	Status        TaskStatus             `json:"status"`
	Inputs        map[string]interface{} `json:"inputs"`
	Outputs       map[string]interface{} `json:"outputs"`
	Error         *TaskError             `json:"error,omitempty"`
	StartedAt     *time.Time             `json:"started_at"`
	CompletedAt   *time.Time             `json:"completed_at"`
	Attempts      int                    `json:"attempts"`
	Logs          []TaskLog              `json:"logs"`
}

// TaskError represents a task execution error
type TaskError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details"`
}

// TaskLog represents a log entry for a task
type TaskLog struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// Engine is the core workflow execution engine
type Engine struct {
	definitions map[string]*WorkflowDefinition
	instances   map[string]*WorkflowInstance
	dispatcher  Dispatcher
	storage     Storage
	taskHandlers map[string]TaskHandler
	mu          sync.RWMutex
	eventChan   chan *WorkflowEvent
	stopChan    chan struct{}
	wg          sync.WaitGroup
}

// Dispatcher handles task scheduling
type Dispatcher interface {
	Schedule(ctx context.Context, task *TaskExecution) error
	Cancel(ctx context.Context, taskID string) error
}

// Storage handles persistence
type Storage interface {
	SaveDefinition(ctx context.Context, def *WorkflowDefinition) error
	GetDefinition(ctx context.Context, id string) (*WorkflowDefinition, error)
	SaveInstance(ctx context.Context, instance *WorkflowInstance) error
	GetInstance(ctx context.Context, id string) (*WorkflowInstance, error)
	ListInstances(ctx context.Context, filter InstanceFilter) ([]*WorkflowInstance, error)
}

// TaskHandler executes a specific task type
type TaskHandler interface {
	Execute(ctx context.Context, task *TaskExecution) (map[string]interface{}, error)
	Validate(config map[string]interface{}) error
}

// TaskExecution represents a task ready for execution
type TaskExecution struct {
	InstanceID   string
	TaskID       string
	TaskType     string
	Config       map[string]interface{}
	Inputs       map[string]interface{}
	Timeout      time.Duration
	RetryPolicy  *RetryPolicy
}

// WorkflowEvent represents a workflow lifecycle event
type WorkflowEvent struct {
	Type        string                 `json:"type"`
	WorkflowID  string                 `json:"workflow_id"`
	TaskID      string                 `json:"task_id,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Data        map[string]interface{} `json:"data"`
}

// InstanceFilter filters workflow instances
type InstanceFilter struct {
	DefinitionID string
	Status       WorkflowStatus
	Limit        int
	Offset       int
}

// NewEngine creates a new workflow engine
func NewEngine(dispatcher Dispatcher, storage Storage) *Engine {
	return &Engine{
		definitions:  make(map[string]*WorkflowDefinition),
		instances:    make(map[string]*WorkflowInstance),
		dispatcher:   dispatcher,
		storage:      storage,
		taskHandlers: make(map[string]TaskHandler),
		eventChan:    make(chan *WorkflowEvent, 1000),
		stopChan:     make(chan struct{}),
	}
}

// RegisterTaskHandler registers a handler for a task type
func (e *Engine) RegisterTaskHandler(taskType string, handler TaskHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.taskHandlers[taskType] = handler
}

// registerDefinitionInternal registers a workflow definition with concrete type
func (e *Engine) registerDefinitionInternal(ctx context.Context, def *WorkflowDefinition) error {
	// Validate the definition
	if err := e.validateDefinition(def); err != nil {
		return fmt.Errorf("invalid workflow definition: %w", err)
	}

	// Set timestamps
	now := time.Now()
	if def.CreatedAt.IsZero() {
		def.CreatedAt = now
	}
	def.UpdatedAt = now

	// Generate ID if not provided
	if def.ID == "" {
		def.ID = uuid.New().String()
	}

	// Store in memory
	e.mu.Lock()
	e.definitions[def.ID] = def
	e.mu.Unlock()

	// Persist to storage
	if e.storage != nil {
		if err := e.storage.SaveDefinition(ctx, def); err != nil {
			return fmt.Errorf("failed to save definition: %w", err)
		}
	}

	return nil
}

// RegisterDefinition registers a workflow definition (satisfies api.WorkflowEngine)
func (e *Engine) RegisterDefinition(ctx context.Context, def interface{}) error {
	switch d := def.(type) {
	case *WorkflowDefinition:
		return e.registerDefinitionInternal(ctx, d)
	case map[string]interface{}:
		workflowDef := mapToWorkflowDefinition(d)
		return e.registerDefinitionInternal(ctx, workflowDef)
	default:
		return fmt.Errorf("unsupported definition type: %T", def)
	}
}

// mapToWorkflowDefinition converts a map to WorkflowDefinition
func mapToWorkflowDefinition(m map[string]interface{}) *WorkflowDefinition {
	def := &WorkflowDefinition{
		ID:          getString(m, "id"),
		Name:        getString(m, "name"),
		Description: getString(m, "description"),
		Version:     getString(m, "version"),
		Variables:   getMap(m, "variables"),
	}
	if tasksRaw, ok := m["tasks"].([]interface{}); ok {
		for _, tr := range tasksRaw {
			if tm, ok := tr.(map[string]interface{}); ok {
				task := &TaskDefinition{
					ID:           getString(tm, "id"),
					Name:         getString(tm, "name"),
					Type:         getString(tm, "type"),
					Config:       getMap(tm, "config"),
					Dependencies: getStringSlice(tm, "dependencies"),
					Inputs:       getStringMap(tm, "inputs"),
					Outputs:      getStringSlice(tm, "outputs"),
				}
				if timeoutStr := getString(tm, "timeout"); timeoutStr != "" {
					if dur, err := time.ParseDuration(timeoutStr); err == nil {
						task.Timeout = dur
					}
				}
				def.Tasks = append(def.Tasks, task)
			}
		}
	}
	return def
}

// getString extracts a string value from a map
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// getMap extracts a map value from a map
func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

// getStringSlice extracts a string slice from a map
func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key].([]string); ok {
		return v
	}
	if arr, ok := m[key].([]interface{}); ok {
		result := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

// getStringMap extracts a map[string]string value from a map
func getStringMap(m map[string]interface{}, key string) map[string]string {
	if v, ok := m[key].(map[string]string); ok {
		return v
	}
	if raw, ok := m[key].(map[string]interface{}); ok {
		result := make(map[string]string, len(raw))
		for k, v := range raw {
			if s, ok := v.(string); ok {
				result[k] = s
			}
		}
		return result
	}
	return nil
}

// validateDefinition validates a workflow definition
func (e *Engine) validateDefinition(def *WorkflowDefinition) error {
	if def.Name == "" {
		return fmt.Errorf("workflow name is required")
	}

	if len(def.Tasks) == 0 {
		return fmt.Errorf("workflow must have at least one task")
	}

	// Check for duplicate task IDs
	taskIDs := make(map[string]bool)
	for _, task := range def.Tasks {
		if task.ID == "" {
			return fmt.Errorf("task ID is required")
		}
		if taskIDs[task.ID] {
			return fmt.Errorf("duplicate task ID: %s", task.ID)
		}
		taskIDs[task.ID] = true

		// Validate dependencies exist
		for _, depID := range task.Dependencies {
			if !taskIDs[depID] {
				// Check if dependency exists in task list
				found := false
				for _, t := range def.Tasks {
					if t.ID == depID {
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("task %s has unknown dependency: %s", task.ID, depID)
				}
			}
		}

		// Check for circular dependencies
		if err := e.checkCircularDependencies(def, task.ID, make(map[string]bool)); err != nil {
			return err
		}
	}

	return nil
}

// checkCircularDependencies checks for circular dependencies
func (e *Engine) checkCircularDependencies(def *WorkflowDefinition, taskID string, visited map[string]bool) error {
	if visited[taskID] {
		return fmt.Errorf("circular dependency detected involving task: %s", taskID)
	}

	visited[taskID] = true

	// Find the task
	var task *TaskDefinition
	for _, t := range def.Tasks {
		if t.ID == taskID {
			task = t
			break
		}
	}

	if task == nil {
		return nil
	}

	// Check dependencies
	for _, depID := range task.Dependencies {
		if err := e.checkCircularDependencies(def, depID, visited); err != nil {
			return err
		}
	}

	delete(visited, taskID)
	return nil
}

// StartWorkflow starts a new workflow instance
func (e *Engine) StartWorkflow(ctx context.Context, definitionID string, variables map[string]interface{}, triggeredBy string) (interface{}, error) {
	// Get the definition
	e.mu.RLock()
	def, ok := e.definitions[definitionID]
	e.mu.RUnlock()

	if !ok && e.storage != nil {
		var err error
		def, err = e.storage.GetDefinition(ctx, definitionID)
		if err != nil {
			return nil, fmt.Errorf("workflow definition not found: %w", err)
		}
	}

	if def == nil {
		return nil, fmt.Errorf("workflow definition not found: %s", definitionID)
	}

	// Create instance
	now := time.Now()
	instance := &WorkflowInstance{
		ID:             uuid.New().String(),
		DefinitionID:   definitionID,
		Status:         WorkflowStatusPending,
		Variables:      variables,
		TaskStates:     make(map[string]*TaskState),
		StartedAt:      &now,
		CurrentTaskIDs: []string{},
		CompletedTasks: []string{},
		FailedTasks:    []string{},
		RetryCount:     make(map[string]int),
		TriggeredBy:    triggeredBy,
	}

	// Initialize task states
	for _, task := range def.Tasks {
		instance.TaskStates[task.ID] = &TaskState{
			TaskID:  task.ID,
			Status:  TaskStatusPending,
			Inputs:  make(map[string]interface{}),
			Outputs: make(map[string]interface{}),
			Logs:    []TaskLog{},
		}
	}

	// Find initial tasks (no dependencies)
	for _, task := range def.Tasks {
		if len(task.Dependencies) == 0 {
			instance.CurrentTaskIDs = append(instance.CurrentTaskIDs, task.ID)
		}
	}

	// Store instance
	e.mu.Lock()
	e.instances[instance.ID] = instance
	e.mu.Unlock()

	// Persist
	if e.storage != nil {
		if err := e.storage.SaveInstance(ctx, instance); err != nil {
			return nil, fmt.Errorf("failed to save instance: %w", err)
		}
	}

	// Emit event
	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.started",
		WorkflowID: instance.ID,
		Timestamp:  now,
		Data: map[string]interface{}{
			"definition_id": definitionID,
			"variables":     variables,
		},
	})

	// Start execution
	go e.executeWorkflow(instance)

	return instance, nil
}

// executeWorkflow executes a workflow instance
func (e *Engine) executeWorkflow(instance *WorkflowInstance) {
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	// Update status to running
	instance.mu.Lock()
	instance.Status = WorkflowStatusRunning
	instance.mu.Unlock()

	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.running",
		WorkflowID: instance.ID,
		Timestamp:  time.Now(),
	})

	// Process current tasks
	for len(instance.CurrentTaskIDs) > 0 {
		select {
		case <-e.stopChan:
			return
		default:
		}

		// Get next batch of tasks to execute
		taskIDs := make([]string, len(instance.CurrentTaskIDs))
		copy(taskIDs, instance.CurrentTaskIDs)
		instance.CurrentTaskIDs = []string{}

		var wg sync.WaitGroup
		for _, taskID := range taskIDs {
			wg.Add(1)
			go func(tid string) {
				defer wg.Done()
				e.executeTask(ctx, instance, tid)
			}(taskID)
		}
		wg.Wait()

		// Check if workflow should continue
		instance.mu.RLock()
		status := instance.Status
		instance.mu.RUnlock()

		if status == WorkflowStatusFailed || status == WorkflowStatusCancelled {
			return
		}

		// Schedule next tasks
		e.scheduleNextTasks(instance)
	}

	// Mark workflow as completed
	now := time.Now()
	instance.mu.Lock()
	instance.Status = WorkflowStatusCompleted
	instance.CompletedAt = &now
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.completed",
		WorkflowID: instance.ID,
		Timestamp:  now,
		Data: map[string]interface{}{
			"completed_tasks": instance.CompletedTasks,
		},
	})
}

// executeTask executes a single task
func (e *Engine) executeTask(ctx context.Context, instance *WorkflowInstance, taskID string) {
	instance.mu.Lock()
	taskState := instance.TaskStates[taskID]
	taskState.Status = TaskStatusRunning
	taskState.StartedAt = &time.Time{}
	*taskState.StartedAt = time.Now()
	instance.mu.Unlock()

	// Get task definition
	e.mu.RLock()
	def := e.definitions[instance.DefinitionID]
	e.mu.RUnlock()

	var taskDef *TaskDefinition
	for _, t := range def.Tasks {
		if t.ID == taskID {
			taskDef = t
			break
		}
	}

	if taskDef == nil {
		e.failTask(ctx, instance, taskID, &TaskError{
			Code:    "TASK_NOT_FOUND",
			Message: fmt.Sprintf("Task definition not found: %s", taskID),
		})
		return
	}

	// Prepare inputs
	inputs := e.prepareTaskInputs(instance, taskDef)

	// Get task handler
	e.mu.RLock()
	handler, ok := e.taskHandlers[taskDef.Type]
	e.mu.RUnlock()

	if !ok {
		e.failTask(ctx, instance, taskID, &TaskError{
			Code:    "UNKNOWN_TASK_TYPE",
			Message: fmt.Sprintf("No handler for task type: %s", taskDef.Type),
		})
		return
	}

	// Execute task
	taskExec := &TaskExecution{
		InstanceID:  instance.ID,
		TaskID:      taskID,
		TaskType:    taskDef.Type,
		Config:      taskDef.Config,
		Inputs:      inputs,
		Timeout:     taskDef.Timeout,
		RetryPolicy: taskDef.RetryPolicy,
	}

	// Apply default retry policy if not set
	if taskExec.RetryPolicy == nil {
		taskExec.RetryPolicy = DefaultRetryPolicy()
	}

	// Execute with retry logic
	outputs, err := e.executeWithRetry(ctx, handler, taskExec)

	if err != nil {
		e.failTask(ctx, instance, taskID, &TaskError{
			Code:    "TASK_EXECUTION_FAILED",
			Message: err.Error(),
		})
		return
	}

	// Mark task as completed
	now := time.Now()
	instance.mu.Lock()
	taskState.Status = TaskStatusCompleted
	taskState.Outputs = outputs
	taskState.CompletedAt = &now
	taskState.Attempts++
	instance.CompletedTasks = append(instance.CompletedTasks, taskID)
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "task.completed",
		WorkflowID: instance.ID,
		TaskID:     taskID,
		Timestamp:  now,
		Data: map[string]interface{}{
			"outputs": outputs,
		},
	})
}

// executeWithRetry executes a task with retry logic
func (e *Engine) executeWithRetry(ctx context.Context, handler TaskHandler, task *TaskExecution) (map[string]interface{}, error) {
	var lastErr error
	retryCount := 0
	interval := task.RetryPolicy.InitialInterval

	for {
		outputs, err := handler.Execute(ctx, task)
		if err == nil {
			return outputs, nil
		}

		lastErr = err
		retryCount++

		if retryCount > task.RetryPolicy.MaxRetries {
			return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
		}

		// Check if error is retryable
		if !e.isRetryableError(err, task.RetryPolicy.RetryableErrors) {
			return nil, err
		}

		// Wait before retry
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}

		// Calculate next interval with backoff
		interval = time.Duration(float64(interval) * task.RetryPolicy.BackoffFactor)
		if interval > task.RetryPolicy.MaxInterval {
			interval = task.RetryPolicy.MaxInterval
		}
	}
}

// isRetryableError checks if an error is retryable
func (e *Engine) isRetryableError(err error, retryableErrors []string) bool {
	if len(retryableErrors) == 0 {
		return true // Default to retryable
	}

	errStr := err.Error()
	for _, code := range retryableErrors {
		if code == errStr {
			return true
		}
	}
	return false
}

// prepareTaskInputs prepares inputs for a task
func (e *Engine) prepareTaskInputs(instance *WorkflowInstance, taskDef *TaskDefinition) map[string]interface{} {
	inputs := make(map[string]interface{})

	// Add workflow variables
	instance.mu.RLock()
	for k, v := range instance.Variables {
		inputs[k] = v
	}

	// Add inputs from dependencies
	for sourceKey, targetKey := range taskDef.Inputs {
		// Parse sourceKey (format: "task_id.output_key")
		var sourceTaskID, outputKey string
		fmt.Sscanf(sourceKey, "%s.%s", &sourceTaskID, &outputKey)

		if sourceTaskState, ok := instance.TaskStates[sourceTaskID]; ok {
			if outputVal, ok := sourceTaskState.Outputs[outputKey]; ok {
				inputs[targetKey] = outputVal
			}
		}
	}
	instance.mu.RUnlock()

	return inputs
}

// scheduleNextTasks schedules the next tasks after dependencies are met
func (e *Engine) scheduleNextTasks(instance *WorkflowInstance) {
	e.mu.RLock()
	def := e.definitions[instance.DefinitionID]
	e.mu.RUnlock()

	instance.mu.Lock()
	defer instance.mu.Unlock()

	for _, task := range def.Tasks {
		// Skip if already processed
		if _, ok := instance.TaskStates[task.ID]; !ok {
			continue
		}
		if instance.TaskStates[task.ID].Status != TaskStatusPending {
			continue
		}

		// Check if all dependencies are completed
		allDepsCompleted := true
		for _, depID := range task.Dependencies {
			if depState, ok := instance.TaskStates[depID]; !ok || depState.Status != TaskStatusCompleted {
				allDepsCompleted = false
				break
			}
		}

		if allDepsCompleted {
			instance.CurrentTaskIDs = append(instance.CurrentTaskIDs, task.ID)
		}
	}
}

// failTask marks a task as failed
func (e *Engine) failTask(ctx context.Context, instance *WorkflowInstance, taskID string, taskErr *TaskError) {
	now := time.Now()

	instance.mu.Lock()
	taskState := instance.TaskStates[taskID]
	taskState.Status = TaskStatusFailed
	taskState.Error = taskErr
	taskState.CompletedAt = &now
	taskState.Attempts++
	instance.FailedTasks = append(instance.FailedTasks, taskID)
	instance.Status = WorkflowStatusFailed
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "task.failed",
		WorkflowID: instance.ID,
		TaskID:     taskID,
		Timestamp:  now,
		Data: map[string]interface{}{
			"error": taskErr,
		},
	})
}

// emitEvent emits a workflow event
func (e *Engine) emitEvent(event *WorkflowEvent) {
	select {
	case e.eventChan <- event:
	default:
		// Channel full, drop event
	}
}

// getInstanceInternal gets a workflow instance by ID with concrete type
func (e *Engine) getInstanceInternal(ctx context.Context, instanceID string) (*WorkflowInstance, error) {
	e.mu.RLock()
	instance, ok := e.instances[instanceID]
	e.mu.RUnlock()

	if !ok && e.storage != nil {
		var err error
		instance, err = e.storage.GetInstance(ctx, instanceID)
		if err != nil {
			return nil, fmt.Errorf("instance not found: %w", err)
		}
	}

	if instance == nil {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}

	return instance, nil
}

// GetInstance gets a workflow instance by ID (satisfies api.WorkflowEngine)
func (e *Engine) GetInstance(ctx context.Context, instanceID string) (interface{}, error) {
	return e.getInstanceInternal(ctx, instanceID)
}

// GetDefinition gets a workflow definition by ID (satisfies api.WorkflowEngine)
func (e *Engine) GetDefinition(ctx context.Context, id string) (interface{}, error) {
	e.mu.RLock()
	def, ok := e.definitions[id]
	e.mu.RUnlock()

	if !ok && e.storage != nil {
		var err error
		def, err = e.storage.GetDefinition(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("workflow definition not found: %w", err)
		}
	}

	if def == nil {
		return nil, fmt.Errorf("workflow definition not found: %s", id)
	}

	return def, nil
}

// DeleteDefinition deletes a workflow definition (satisfies api.WorkflowEngine)
func (e *Engine) DeleteDefinition(ctx context.Context, id string) error {
	e.mu.Lock()
	delete(e.definitions, id)
	e.mu.Unlock()

	// Note: Storage interface does not have DeleteDefinition, so we only delete from memory
	// If persistence is needed, the storage interface should be extended
	return nil
}

// ListDefinitions lists all workflow definitions (satisfies api.WorkflowEngine)
func (e *Engine) ListDefinitions(ctx context.Context) ([]interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	list := make([]interface{}, 0, len(e.definitions))
	for _, def := range e.definitions {
		list = append(list, def)
	}

	return list, nil
}

// ListInstances lists workflow instances (satisfies api.WorkflowEngine)
func (e *Engine) ListInstances(ctx context.Context, filter interface{}) ([]interface{}, error) {
	var instanceFilter InstanceFilter

	if filter != nil {
		switch f := filter.(type) {
		case InstanceFilter:
			instanceFilter = f
		case map[string]interface{}:
			if defID, ok := f["definition_id"].(string); ok {
				instanceFilter.DefinitionID = defID
			}
			if status, ok := f["status"].(string); ok {
				instanceFilter.Status = WorkflowStatus(status)
			}
			if limit, ok := f["limit"].(int); ok {
				instanceFilter.Limit = limit
			}
			if offset, ok := f["offset"].(int); ok {
				instanceFilter.Offset = offset
			}
		}
	}

	var instances []*WorkflowInstance

	if e.storage != nil {
		var err error
		instances, err = e.storage.ListInstances(ctx, instanceFilter)
		if err != nil {
			return nil, fmt.Errorf("failed to list instances: %w", err)
		}
	} else {
		e.mu.RLock()
		instances = make([]*WorkflowInstance, 0, len(e.instances))
		for _, inst := range e.instances {
			// Apply filter
			if instanceFilter.DefinitionID != "" && inst.DefinitionID != instanceFilter.DefinitionID {
				continue
			}
			if instanceFilter.Status != "" && inst.Status != instanceFilter.Status {
				continue
			}
			instances = append(instances, inst)
		}
		e.mu.RUnlock()
	}

	// Apply limit and offset in memory if storage didn't
	if instanceFilter.Offset >= len(instances) {
		return []interface{}{}, nil
	}
	end := len(instances)
	if instanceFilter.Limit > 0 {
		end = instanceFilter.Offset + instanceFilter.Limit
		if end > len(instances) {
			end = len(instances)
		}
	}
	instances = instances[instanceFilter.Offset:end]

	result := make([]interface{}, len(instances))
	for i, inst := range instances {
		result[i] = inst
	}

	return result, nil
}

// CancelInstance cancels a running workflow (satisfies api.WorkflowEngine)
func (e *Engine) CancelInstance(ctx context.Context, instanceID string) error {
	instance, err := e.getInstanceInternal(ctx, instanceID)
	if err != nil {
		return err
	}

	instance.mu.Lock()
	if instance.Status == WorkflowStatusCompleted || instance.Status == WorkflowStatusFailed {
		instance.mu.Unlock()
		return fmt.Errorf("workflow is already in terminal state: %s", instance.Status)
	}

	instance.Status = WorkflowStatusCancelled
	now := time.Now()
	instance.CompletedAt = &now
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.cancelled",
		WorkflowID: instance.ID,
		Timestamp:  now,
	})

	return nil
}

// PauseInstance pauses a running workflow (satisfies api.WorkflowEngine)
func (e *Engine) PauseInstance(ctx context.Context, instanceID string) error {
	instance, err := e.getInstanceInternal(ctx, instanceID)
	if err != nil {
		return err
	}

	instance.mu.Lock()
	if instance.Status != WorkflowStatusRunning {
		instance.mu.Unlock()
		return fmt.Errorf("workflow is not running: %s", instance.Status)
	}

	instance.Status = WorkflowStatusPaused
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.paused",
		WorkflowID: instance.ID,
		Timestamp:  time.Now(),
	})

	return nil
}

// ResumeInstance resumes a paused workflow (satisfies api.WorkflowEngine)
func (e *Engine) ResumeInstance(ctx context.Context, instanceID string) error {
	instance, err := e.getInstanceInternal(ctx, instanceID)
	if err != nil {
		return err
	}

	instance.mu.Lock()
	if instance.Status != WorkflowStatusPaused {
		instance.mu.Unlock()
		return fmt.Errorf("workflow is not paused: %s", instance.Status)
	}

	instance.Status = WorkflowStatusRunning
	instance.mu.Unlock()

	if e.storage != nil {
		e.storage.SaveInstance(ctx, instance)
	}

	e.emitEvent(&WorkflowEvent{
		Type:       "workflow.resumed",
		WorkflowID: instance.ID,
		Timestamp:  time.Now(),
	})

	return nil
}

// GetEventChannel returns the event channel for subscribing to events
func (e *Engine) GetEventChannel() <-chan *WorkflowEvent {
	return e.eventChan
}

// Stop stops the workflow engine
func (e *Engine) Stop() {
	close(e.stopChan)
	e.wg.Wait()
}

// Built-in Task Types
const (
	TaskTypeHTTP      = "http"
	TaskTypeCondition = "condition"
	TaskTypeParallel  = "parallel"
	TaskTypeSleep     = "sleep"
	TaskTypeLog       = "log"
	TaskTypeCustom    = "custom"
)

// HTTPTaskConfig configuration for HTTP task
type HTTPTaskConfig struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// ConditionTaskConfig configuration for condition task
type ConditionTaskConfig struct {
	Condition string `json:"condition"` // Expression to evaluate
	IfTask    string `json:"if_task"`   // Task to run if condition is true
	ElseTask  string `json:"else_task"` // Task to run if condition is false
}

// ParallelTaskConfig configuration for parallel task
type ParallelTaskConfig struct {
	Tasks []string `json:"tasks"` // List of task IDs to run in parallel
}

// SleepTaskConfig configuration for sleep task
type SleepTaskConfig struct {
	Duration string `json:"duration"` // Duration to sleep (e.g., "5s", "1m")
}

// LogTaskConfig configuration for log task
type LogTaskConfig struct {
	Level   string `json:"level"`   // Log level (debug, info, warn, error)
	Message string `json:"message"` // Log message
}

// MarshalJSON custom JSON marshaling for WorkflowInstance
func (w *WorkflowInstance) MarshalJSON() ([]byte, error) {
	type Alias WorkflowInstance
	return json.Marshal(&struct {
		*Alias
		StartedAt   *int64 `json:"started_at,omitempty"`
		CompletedAt *int64 `json:"completed_at,omitempty"`
	}{
		Alias:       (*Alias)(w),
		StartedAt:   timeToInt64(w.StartedAt),
		CompletedAt: timeToInt64(w.CompletedAt),
	})
}

func timeToInt64(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	unix := t.Unix()
	return &unix
}
