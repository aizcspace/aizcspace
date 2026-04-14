// Package api provides stub implementations for the flowengine API
package api

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/flowengine/scheduler"
)

// StubWorkflowEngine is a lightweight in-memory workflow engine stub
type StubWorkflowEngine struct {
	mu          sync.RWMutex
	definitions map[string]interface{}
	instances   map[string]interface{}
}

// NewStubWorkflowEngine creates a new stub workflow engine
func NewStubWorkflowEngine() WorkflowEngine {
	return &StubWorkflowEngine{
		definitions: make(map[string]interface{}),
		instances:   make(map[string]interface{}),
	}
}

// RegisterDefinition registers a workflow definition in memory
func (e *StubWorkflowEngine) RegisterDefinition(ctx context.Context, def interface{}) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	m, ok := def.(map[string]interface{})
	if !ok {
		return errors.New("invalid definition format")
	}
	id, _ := m["id"].(string)
	if id == "" {
		id = generateStubID()
		m["id"] = id
	}
	m["created_at"] = time.Now().Format(time.RFC3339)
	e.definitions[id] = m
	return nil
}

// GetDefinition returns a workflow definition by ID
func (e *StubWorkflowEngine) GetDefinition(ctx context.Context, id string) (interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	def, ok := e.definitions[id]
	if !ok {
		return nil, errors.New("workflow not found")
	}
	return def, nil
}

// ListDefinitions lists all workflow definitions
func (e *StubWorkflowEngine) ListDefinitions(ctx context.Context) ([]interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	list := make([]interface{}, 0, len(e.definitions))
	for _, def := range e.definitions {
		list = append(list, def)
	}
	return list, nil
}

// DeleteDefinition deletes a workflow definition
func (e *StubWorkflowEngine) DeleteDefinition(ctx context.Context, id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.definitions[id]; !ok {
		return errors.New("workflow not found")
	}
	delete(e.definitions, id)
	return nil
}

// StartWorkflow starts a stub workflow instance
func (e *StubWorkflowEngine) StartWorkflow(ctx context.Context, definitionID string, variables map[string]interface{}, triggeredBy string) (interface{}, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.definitions[definitionID]; !ok {
		return nil, errors.New("workflow definition not found")
	}
	instance := map[string]interface{}{
		"id":             generateStubID(),
		"definition_id":  definitionID,
		"status":         "running",
		"variables":      variables,
		"triggered_by":   triggeredBy,
		"started_at":     time.Now().Format(time.RFC3339),
	}
	e.instances[instance["id"].(string)] = instance
	return instance, nil
}

// GetInstance returns a workflow instance by ID
func (e *StubWorkflowEngine) GetInstance(ctx context.Context, id string) (interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	inst, ok := e.instances[id]
	if !ok {
		return nil, errors.New("instance not found")
	}
	return inst, nil
}

// ListInstances lists workflow instances
func (e *StubWorkflowEngine) ListInstances(ctx context.Context, filter interface{}) ([]interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	list := make([]interface{}, 0, len(e.instances))
	for _, inst := range e.instances {
		list = append(list, inst)
	}
	return list, nil
}

// CancelInstance cancels a workflow instance
func (e *StubWorkflowEngine) CancelInstance(ctx context.Context, id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	inst, ok := e.instances[id]
	if !ok {
		return errors.New("instance not found")
	}
	m := inst.(map[string]interface{})
	m["status"] = "cancelled"
	m["completed_at"] = time.Now().Format(time.RFC3339)
	return nil
}

// PauseInstance pauses a workflow instance
func (e *StubWorkflowEngine) PauseInstance(ctx context.Context, id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	inst, ok := e.instances[id]
	if !ok {
		return errors.New("instance not found")
	}
	m := inst.(map[string]interface{})
	m["status"] = "paused"
	return nil
}

// ResumeInstance resumes a workflow instance
func (e *StubWorkflowEngine) ResumeInstance(ctx context.Context, id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	inst, ok := e.instances[id]
	if !ok {
		return errors.New("instance not found")
	}
	m := inst.(map[string]interface{})
	m["status"] = "running"
	return nil
}

// StubScheduler is a lightweight scheduler stub
type StubScheduler struct{}

// NewStubScheduler creates a new stub scheduler
func NewStubScheduler() Scheduler {
	return &StubScheduler{}
}

// GetQueueStats returns mock queue statistics
func (s *StubScheduler) GetQueueStats() map[string]interface{} {
	return map[string]interface{}{
		"pending_tasks":   0,
		"running_tasks":   0,
		"completed_tasks": 0,
		"failed_tasks":    0,
		"workers":         0,
	}
}

// GetWorker returns a mock worker by ID
func (s *StubScheduler) GetWorker(id string) (*scheduler.Worker, error) {
	return nil, errors.New("worker not found")
}

// ListWorkers returns an empty list of workers
func (s *StubScheduler) ListWorkers() []*scheduler.Worker {
	return []*scheduler.Worker{}
}

var stubIDCounter int
var stubIDMu sync.Mutex

func generateStubID() string {
	stubIDMu.Lock()
	defer stubIDMu.Unlock()
	stubIDCounter++
	return fmt.Sprintf("stub-%d-%d", time.Now().Unix(), stubIDCounter)
}
