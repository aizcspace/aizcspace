package worker

import (
	"context"
	"testing"
	"time"
)

func TestNewWorker(t *testing.T) {
	worker := &Worker{
		ID:       "worker-1",
		Name:     "Test Worker",
		Capacity: 10,
		Labels: map[string]string{
			"type": "llm",
			"gpu":  "true",
		},
		Version: "1.0.0",
		Address: "localhost:8080",
	}

	if worker.ID != "worker-1" {
		t.Errorf("Expected ID worker-1, got %s", worker.ID)
	}

	if worker.Capacity != 10 {
		t.Errorf("Expected capacity 10, got %d", worker.Capacity)
	}
}

func TestMatchesLabels(t *testing.T) {
	workerLabels := map[string]string{
		"type": "llm",
		"gpu":  "true",
	}

	// Test matching labels
	if !matchesLabels(workerLabels, map[string]string{"type": "llm"}) {
		t.Error("Expected labels to match")
	}

	if !matchesLabels(workerLabels, map[string]string{"type": "llm", "gpu": "true"}) {
		t.Error("Expected labels to match")
	}

	// Test non-matching labels
	if matchesLabels(workerLabels, map[string]string{"type": "api"}) {
		t.Error("Expected labels not to match")
	}

	if matchesLabels(workerLabels, map[string]string{"type": "llm", "region": "us"}) {
		t.Error("Expected labels not to match")
	}

	// Test empty required labels
	if !matchesLabels(workerLabels, map[string]string{}) {
		t.Error("Expected empty labels to match")
	}
}

func TestLeastConnectionsBalancer(t *testing.T) {
	balancer := &LeastConnectionsBalancer{}

	workers := []*Worker{
		{ID: "w1", CurrentLoad: 5, Capacity: 10, Status: WorkerStatusActive},
		{ID: "w2", CurrentLoad: 3, Capacity: 10, Status: WorkerStatusActive},
		{ID: "w3", CurrentLoad: 7, Capacity: 10, Status: WorkerStatusActive},
	}

	selected := balancer.Select(workers, nil)
	if selected == nil {
		t.Fatal("Expected worker to be selected")
	}

	if selected.ID != "w2" {
		t.Errorf("Expected worker w2 (lowest load), got %s", selected.ID)
	}
}

func TestRoundRobinBalancer(t *testing.T) {
	balancer := &RoundRobinBalancer{}

	workers := []*Worker{
		{ID: "w1", Status: WorkerStatusActive},
		{ID: "w2", Status: WorkerStatusActive},
		{ID: "w3", Status: WorkerStatusActive},
	}

	// First selection
	selected1 := balancer.Select(workers, nil)
	if selected1 == nil {
		t.Fatal("Expected worker to be selected")
	}

	// Second selection
	selected2 := balancer.Select(workers, nil)
	if selected2 == nil {
		t.Fatal("Expected worker to be selected")
	}

	// Third selection
	selected3 := balancer.Select(workers, nil)
	if selected3 == nil {
		t.Fatal("Expected worker to be selected")
	}

	// Fourth selection should cycle back
	selected4 := balancer.Select(workers, nil)
	if selected4 == nil {
		t.Fatal("Expected worker to be selected")
	}

	// Check that selection cycles
	if selected4.ID != selected1.ID {
		t.Errorf("Expected round-robin to cycle back to %s, got %s", selected1.ID, selected4.ID)
	}
}

func TestDefaultWorkerPool_Register(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	worker := &Worker{
		ID:       "worker-1",
		Name:     "Test Worker",
		Capacity: 10,
	}

	if err := pool.Register(worker); err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Verify worker was registered
	retrieved, err := pool.GetWorker("worker-1")
	if err != nil {
		t.Fatalf("Failed to get worker: %v", err)
	}

	if retrieved.ID != "worker-1" {
		t.Errorf("Expected worker ID worker-1, got %s", retrieved.ID)
	}

	if retrieved.Status != WorkerStatusActive {
		t.Errorf("Expected status active, got %s", retrieved.Status)
	}
}

func TestDefaultWorkerPool_Unregister(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	worker := &Worker{
		ID:       "worker-1",
		Capacity: 10,
	}

	pool.Register(worker)
	pool.Unregister("worker-1")

	// Verify worker was unregistered
	_, err := pool.GetWorker("worker-1")
	if err == nil {
		t.Error("Expected error when getting unregistered worker")
	}
}

func TestDefaultWorkerPool_SelectWorker(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Register workers
	pool.Register(&Worker{
		ID:       "w1",
		Capacity: 10,
		Labels:   map[string]string{"type": "llm"},
		Status:   WorkerStatusActive,
	})

	pool.Register(&Worker{
		ID:       "w2",
		Capacity: 10,
		Labels:   map[string]string{"type": "api"},
		Status:   WorkerStatusActive,
	})

	// Select worker without labels
	selected, err := pool.SelectWorker(nil)
	if err != nil {
		t.Fatalf("Failed to select worker: %v", err)
	}

	if selected == nil {
		t.Fatal("Expected worker to be selected")
	}

	// Select worker with specific labels
	selected, err = pool.SelectWorker(map[string]string{"type": "llm"})
	if err != nil {
		t.Fatalf("Failed to select worker: %v", err)
	}

	if selected.ID != "w1" {
		t.Errorf("Expected worker w1, got %s", selected.ID)
	}
}

func TestDefaultWorkerPool_SelectWorker_NoMatch(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	pool.Register(&Worker{
		ID:       "w1",
		Capacity: 10,
		Labels:   map[string]string{"type": "llm"},
		Status:   WorkerStatusActive,
	})

	// Try to select worker with non-matching labels
	_, err := pool.SelectWorker(map[string]string{"type": "api"})
	if err == nil {
		t.Error("Expected error when no worker matches labels")
	}
}

func TestDefaultWorkerPool_GetAllWorkers(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Register workers
	pool.Register(&Worker{ID: "w1", Capacity: 10})
	pool.Register(&Worker{ID: "w2", Capacity: 10})

	workers := pool.GetAllWorkers()
	if len(workers) != 2 {
		t.Errorf("Expected 2 workers, got %d", len(workers))
	}
}

func TestDefaultWorkerPool_GetActiveWorkers(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Register workers with different statuses
	pool.Register(&Worker{ID: "w1", Capacity: 10, Status: WorkerStatusActive})
	pool.Register(&Worker{ID: "w2", Capacity: 10, Status: WorkerStatusInactive})
	pool.Register(&Worker{ID: "w3", Capacity: 10, Status: WorkerStatusActive})

	workers := pool.GetActiveWorkers()
	if len(workers) != 2 {
		t.Errorf("Expected 2 active workers, got %d", len(workers))
	}
}

func TestDefaultWorkerPool_UpdateHeartbeat(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	worker := &Worker{
		ID:       "w1",
		Capacity: 10,
		Status:   WorkerStatusInactive,
	}
	pool.Register(worker)

	// Update heartbeat
	time.Sleep(10 * time.Millisecond) // Ensure time advances
	if err := pool.UpdateHeartbeat("w1"); err != nil {
		t.Fatalf("Failed to update heartbeat: %v", err)
	}

	// Verify worker is now active
	retrieved, _ := pool.GetWorker("w1")
	if retrieved.Status != WorkerStatusActive {
		t.Errorf("Expected status active after heartbeat, got %s", retrieved.Status)
	}
}

func TestDefaultWorkerPool_LoadTracking(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	pool.Register(&Worker{ID: "w1", Capacity: 10, Stats: &WorkerStats{}})

	// Increment load
	if err := pool.IncrementLoad("w1"); err != nil {
		t.Fatalf("Failed to increment load: %v", err)
	}

	// Check load
	worker, _ := pool.GetWorker("w1")
	if worker.CurrentLoad != 1 {
		t.Errorf("Expected load 1, got %d", worker.CurrentLoad)
	}

	// Decrement load
	if err := pool.DecrementLoad("w1"); err != nil {
		t.Fatalf("Failed to decrement load: %v", err)
	}

	// Check load
	worker, _ = pool.GetWorker("w1")
	if worker.CurrentLoad != 0 {
		t.Errorf("Expected load 0, got %d", worker.CurrentLoad)
	}
}

func TestDefaultWorkerPool_RecordTaskCompletion(t *testing.T) {
	pool := NewDefaultWorkerPool(DefaultDefaultWorkerPoolConfig(), nil)
	ctx := context.Background()

	if err := pool.Start(ctx); err != nil {
		t.Fatalf("Failed to start pool: %v", err)
	}
	defer pool.Stop()

	pool.Register(&Worker{ID: "w1", Capacity: 10, Stats: &WorkerStats{}})

	// Record successful completion
	pool.RecordTaskCompletion("w1", true, time.Second)

	// Record failed completion
	pool.RecordTaskCompletion("w1", false, time.Second)

	// Check stats
	stats := pool.GetWorkerStats()
	w1Stats := stats["w1"]

	if w1Stats.TasksCompleted != 1 {
		t.Errorf("Expected 1 completed task, got %d", w1Stats.TasksCompleted)
	}

	if w1Stats.TasksFailed != 1 {
		t.Errorf("Expected 1 failed task, got %d", w1Stats.TasksFailed)
	}
}
