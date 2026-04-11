package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNATSDispatcher(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	assert.NotNil(t, dispatcher)
	assert.Equal(t, config.TaskQueue, dispatcher.taskQueue)
	assert.Equal(t, config.ResultSubject, dispatcher.resultSubject)
	assert.NotNil(t, dispatcher.workers)
	assert.NotNil(t, dispatcher.workerStats)
}

func TestDispatcher_RegisterWorker(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	worker := &Worker{
		ID:       "worker-1",
		Name:     "Test Worker",
		Capacity: 10,
		Labels: map[string]string{
			"type": "llm",
		},
	}

	err := dispatcher.RegisterWorker(worker)
	require.NoError(t, err)

	// Verify worker was registered
	dispatcher.mu.RLock()
	registeredWorker, ok := dispatcher.workers["worker-1"]
	dispatcher.mu.RUnlock()

	assert.True(t, ok)
	assert.Equal(t, "worker-1", registeredWorker.ID)
	assert.Equal(t, WorkerStatusActive, registeredWorker.Status)
	assert.NotZero(t, registeredWorker.LastHeartbeat)
}

func TestDispatcher_UnregisterWorker(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	worker := &Worker{
		ID:       "worker-1",
		Name:     "Test Worker",
		Capacity: 10,
	}

	err := dispatcher.RegisterWorker(worker)
	require.NoError(t, err)

	err = dispatcher.UnregisterWorker("worker-1")
	require.NoError(t, err)

	// Verify worker was unregistered
	dispatcher.mu.RLock()
	_, ok := dispatcher.workers["worker-1"]
	dispatcher.mu.RUnlock()

	assert.False(t, ok)
}

func TestDispatcher_selectWorker(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	// Register workers
	workers := []*Worker{
		{
			ID:          "worker-1",
			Name:        "Worker 1",
			Capacity:    10,
			CurrentLoad: 5,
			Status:      WorkerStatusActive,
			Labels:      map[string]string{"type": "llm"},
		},
		{
			ID:          "worker-2",
			Name:        "Worker 2",
			Capacity:    10,
			CurrentLoad: 2,
			Status:      WorkerStatusActive,
			Labels:      map[string]string{"type": "llm"},
		},
		{
			ID:          "worker-3",
			Name:        "Worker 3",
			Capacity:    10,
			CurrentLoad: 8,
			Status:      WorkerStatusActive,
			Labels:      map[string]string{"type": "http"},
		},
	}

	for _, w := range workers {
		err := dispatcher.RegisterWorker(w)
		require.NoError(t, err)
	}

	t.Run("select worker with minimum load", func(t *testing.T) {
		task := &DispatchTask{
			Type: "llm",
			RequiredLabels: map[string]string{
				"type": "llm",
			},
		}

		selected := dispatcher.selectWorker(task)
		require.NotNil(t, selected)
		assert.Equal(t, "worker-2", selected.ID) // Has lowest load
	})

	t.Run("select worker by label", func(t *testing.T) {
		task := &DispatchTask{
			Type: "http",
			RequiredLabels: map[string]string{
				"type": "http",
			},
		}

		selected := dispatcher.selectWorker(task)
		require.NotNil(t, selected)
		assert.Equal(t, "worker-3", selected.ID)
	})

	t.Run("no worker matches labels", func(t *testing.T) {
		task := &DispatchTask{
			Type: "unknown",
			RequiredLabels: map[string]string{
				"type": "unknown",
			},
		}

		selected := dispatcher.selectWorker(task)
		assert.Nil(t, selected)
	})

	t.Run("worker at capacity", func(t *testing.T) {
		// Set worker-2 to capacity
		dispatcher.mu.Lock()
		dispatcher.workers["worker-2"].CurrentLoad = 10
		dispatcher.mu.Unlock()

		task := &DispatchTask{
			Type: "llm",
			RequiredLabels: map[string]string{
				"type": "llm",
			},
		}

		selected := dispatcher.selectWorker(task)
		require.NotNil(t, selected)
		assert.Equal(t, "worker-1", selected.ID) // worker-2 is at capacity
	})
}

func TestDispatcher_matchesLabels(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	worker := &Worker{
		ID: "worker-1",
		Labels: map[string]string{
			"type":   "llm",
			"region": "us-east",
		},
	}

	tests := []struct {
		name     string
		required map[string]string
		expected bool
	}{
		{
			name:     "all labels match",
			required: map[string]string{"type": "llm", "region": "us-east"},
			expected: true,
		},
		{
			name:     "partial labels match",
			required: map[string]string{"type": "llm"},
			expected: true,
		},
		{
			name:     "no required labels",
			required: map[string]string{},
			expected: true,
		},
		{
			name:     "label value mismatch",
			required: map[string]string{"type": "http"},
			expected: false,
		},
		{
			name:     "missing label",
			required: map[string]string{"gpu": "true"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := dispatcher.matchesLabels(worker, tt.required)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDispatcher_GetWorkerStats(t *testing.T) {
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	// Register a worker with stats
	worker := &Worker{
		ID:       "worker-1",
		Name:     "Test Worker",
		Capacity: 10,
	}
	err := dispatcher.RegisterWorker(worker)
	require.NoError(t, err)

	// Add some stats
	dispatcher.mu.Lock()
	dispatcher.workerStats["worker-1"].TasksAssigned = 10
	dispatcher.workerStats["worker-1"].TasksCompleted = 8
	dispatcher.workerStats["worker-1"].TasksFailed = 2
	dispatcher.mu.Unlock()

	stats := dispatcher.GetWorkerStats()

	require.NotNil(t, stats["worker-1"])
	assert.Equal(t, int64(10), stats["worker-1"].TasksAssigned)
	assert.Equal(t, int64(8), stats["worker-1"].TasksCompleted)
	assert.Equal(t, int64(2), stats["worker-1"].TasksFailed)
}

func TestWorkerHeartbeat(t *testing.T) {
	heartbeat := WorkerHeartbeat{
		WorkerID:    "worker-1",
		WorkerName:  "Test Worker",
		Labels:      map[string]string{"type": "llm"},
		Capacity:    10,
		CurrentLoad: 5,
		Version:     "1.0.0",
		Address:     "localhost:8080",
	}

	assert.Equal(t, "worker-1", heartbeat.WorkerID)
	assert.Equal(t, "Test Worker", heartbeat.WorkerName)
	assert.Equal(t, 10, heartbeat.Capacity)
	assert.Equal(t, 5, heartbeat.CurrentLoad)
}

func TestTaskResult(t *testing.T) {
	result := TaskResult{
		TaskID:   "task-1",
		WorkerID: "worker-1",
		Success:  true,
		Output:   map[string]string{"result": "success"},
		Duration: time.Second * 5,
	}

	assert.Equal(t, "task-1", result.TaskID)
	assert.Equal(t, "worker-1", result.WorkerID)
	assert.True(t, result.Success)
	assert.Equal(t, time.Second*5, result.Duration)
}

func TestDispatchTask(t *testing.T) {
	task := &DispatchTask{
		ID:          "task-1",
		Type:        "llm",
		WorkflowID:  "workflow-1",
		ExecutionID: "exec-1",
		NodeID:      "node-1",
		Payload: map[string]interface{}{
			"prompt": "Hello",
		},
		Priority:    5,
		MaxRetries:  3,
		RetryCount:  0,
		Timeout:     time.Minute,
	}

	assert.Equal(t, "task-1", task.ID)
	assert.Equal(t, "llm", task.Type)
	assert.Equal(t, "workflow-1", task.WorkflowID)
	assert.Equal(t, 5, task.Priority)
	assert.Equal(t, 3, task.MaxRetries)
}

func TestWorkerStatus(t *testing.T) {
	statuses := []WorkerStatus{
		WorkerStatusActive,
		WorkerStatusInactive,
		WorkerStatusDraining,
		WorkerStatusOffline,
	}

	for _, status := range statuses {
		assert.NotEmpty(t, status)
	}
}

// Integration test (skipped by default)
func TestDispatcherIntegration(t *testing.T) {
	t.Skip("Skipping integration test - requires NATS server")

	ctx := context.Background()
	config := DefaultNATSDispatcherConfig()
	dispatcher := NewNATSDispatcher(config, nil)

	// Connect to NATS
	err := dispatcher.Connect(ctx)
	require.NoError(t, err)

	// Start dispatcher
	err = dispatcher.Start(ctx)
	require.NoError(t, err)

	defer dispatcher.Stop()

	// Register a worker
	worker := &Worker{
		ID:       "test-worker",
		Name:     "Test Worker",
		Capacity: 5,
		Labels:   map[string]string{"type": "test"},
	}

	err = dispatcher.RegisterWorker(worker)
	require.NoError(t, err)

	// Dispatch a task
	task := &DispatchTask{
		Type:   "test",
		NodeID: "node-1",
		Payload: map[string]interface{}{
			"data": "test",
		},
	}

	err = dispatcher.Dispatch(ctx, task)
	require.NoError(t, err)
	assert.NotEmpty(t, task.ID)
	assert.Equal(t, "test-worker", task.WorkerID)

	// Wait a bit for processing
	time.Sleep(time.Second)

	// Get stats
	stats := dispatcher.GetWorkerStats()
	assert.NotNil(t, stats["test-worker"])
}
