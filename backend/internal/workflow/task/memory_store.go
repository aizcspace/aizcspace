// Package task provides in-memory task store implementation
package task

import (
	"context"
	"errors"
	"sync"
	"time"
)

// MemoryStore implements TaskStore interface with in-memory storage
type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

// NewMemoryStore creates a new in-memory task store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]*Task),
	}
}

// Save saves a task
func (s *MemoryStore) Save(ctx context.Context, task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.ID == "" {
		return errors.New("task ID cannot be empty")
	}

	s.tasks[task.ID] = task
	return nil
}

// Get gets a task by ID
func (s *MemoryStore) Get(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, errors.New("task not found")
	}

	return task, nil
}

// Delete deletes a task
func (s *MemoryStore) Delete(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tasks, taskID)
	return nil
}

// List lists tasks with filters
func (s *MemoryStore) List(ctx context.Context, filters TaskFilters) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Task

	for _, task := range s.tasks {
		// Apply state filter
		if filters.State != "" && task.State != filters.State {
			continue
		}

		// Apply type filter (check both task.Type and task.Spec.Type)
		if filters.Type != "" {
			if task.Type != filters.Type && task.Spec.Type != filters.Type {
				continue
			}
		}

		// Apply workflow ID filter
		if filters.WorkflowID != "" && task.WorkflowID != filters.WorkflowID {
			continue
		}

		// Apply execution ID filter
		if filters.ExecutionID != "" && task.ExecutionID != filters.ExecutionID {
			continue
		}

		// Apply worker ID filter
		if filters.WorkerID != "" && task.WorkerID != filters.WorkerID {
			continue
		}

		// Apply user ID filter
		if filters.UserID != "" && task.UserID != filters.UserID {
			continue
		}

		// Apply limit
		if filters.Limit > 0 && len(result) >= filters.Limit {
			break
		}

		result = append(result, task)
	}

	return result, nil
}

// UpdateState updates task state
func (s *MemoryStore) UpdateState(ctx context.Context, taskID string, state TaskState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return errors.New("task not found")
	}

	task.State = state
	task.UpdatedAt = time.Now()

	return nil
}

// GetStats returns store statistics
func (s *MemoryStore) GetStats() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]int{
		"total": len(s.tasks),
	}

	for _, task := range s.tasks {
		stats[string(task.State)]++
	}

	return stats
}
