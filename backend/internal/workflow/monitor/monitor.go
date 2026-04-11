// Package monitor provides workflow execution monitoring and observability
package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// Monitor provides monitoring capabilities for workflow execution
type Monitor interface {
	// Start starts the monitor
	Start(ctx context.Context) error
	// Stop stops the monitor
	Stop() error
	// RecordExecutionStart records the start of a workflow execution
	RecordExecutionStart(executionID, workflowID string, inputs map[string]interface{})
	// RecordExecutionComplete records the completion of a workflow execution
	RecordExecutionComplete(executionID string, status models.ExecutionStatus, outputs map[string]interface{}, duration time.Duration)
	// RecordNodeExecution records a node execution event
	RecordNodeExecution(executionID, nodeID string, nodeType models.NodeType, status models.ExecutionStatus, duration time.Duration, err error)
	// RecordMetric records a custom metric
	RecordMetric(name string, value float64, tags map[string]string)
	// GetExecutionMetrics gets metrics for an execution
	GetExecutionMetrics(executionID string) (*ExecutionMetrics, error)
	// GetWorkflowMetrics gets aggregated metrics for a workflow
	GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*WorkflowMetrics, error)
	// ListExecutions lists executions with filtering
	ListExecutions(filter ExecutionFilter) ([]*ExecutionSummary, error)
	// GetRealTimeStats gets real-time execution statistics
	GetRealTimeStats() *RealTimeStats
}

// ExecutionMetrics contains metrics for a single execution
type ExecutionMetrics struct {
	ExecutionID    string                 `json:"execution_id"`
	WorkflowID     string                 `json:"workflow_id"`
	Status         models.ExecutionStatus `json:"status"`
	StartedAt      time.Time              `json:"started_at"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	Duration       time.Duration          `json:"duration"`
	NodeCount      int                    `json:"node_count"`
	NodesCompleted int                    `json:"nodes_completed"`
	NodesFailed    int                    `json:"nodes_failed"`
	NodesSkipped   int                    `json:"nodes_skipped"`
	NodeMetrics    []NodeMetric           `json:"node_metrics"`
	Error          string                 `json:"error,omitempty"`
}

// NodeMetric contains metrics for a single node execution
type NodeMetric struct {
	NodeID      string                 `json:"node_id"`
	NodeType    models.NodeType        `json:"node_type"`
	Status      models.ExecutionStatus `json:"status"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration"`
	Error       string                 `json:"error,omitempty"`
	RetryCount  int                    `json:"retry_count"`
}

// WorkflowMetrics contains aggregated metrics for a workflow
type WorkflowMetrics struct {
	WorkflowID          string          `json:"workflow_id"`
	TotalExecutions     int64           `json:"total_executions"`
	SuccessfulExecutions int64          `json:"successful_executions"`
	FailedExecutions    int64           `json:"failed_executions"`
	CancelledExecutions int64           `json:"cancelled_executions"`
	SuccessRate         float64         `json:"success_rate"`
	AvgExecutionTime    time.Duration   `json:"avg_execution_time"`
	MinExecutionTime    time.Duration   `json:"min_execution_time"`
	MaxExecutionTime    time.Duration   `json:"max_execution_time"`
	P50ExecutionTime    time.Duration   `json:"p50_execution_time"`
	P95ExecutionTime    time.Duration   `json:"p95_execution_time"`
	P99ExecutionTime    time.Duration   `json:"p99_execution_time"`
	ExecutionsPerHour   float64         `json:"executions_per_hour"`
	TimeRange           time.Duration   `json:"time_range"`
	NodeTypeStats       map[string]NodeTypeStats `json:"node_type_stats"`
}

// NodeTypeStats contains statistics for a node type
type NodeTypeStats struct {
	NodeType        models.NodeType `json:"node_type"`
	TotalExecutions int64           `json:"total_executions"`
	SuccessCount    int64           `json:"success_count"`
	FailureCount    int64           `json:"failure_count"`
	AvgDuration     time.Duration   `json:"avg_duration"`
}

// ExecutionSummary provides a summary of an execution
type ExecutionSummary struct {
	ExecutionID   string                 `json:"execution_id"`
	WorkflowID    string                 `json:"workflow_id"`
	WorkflowName  string                 `json:"workflow_name"`
	Status        models.ExecutionStatus `json:"status"`
	TriggeredBy   string                 `json:"triggered_by"`
	StartedAt     time.Time              `json:"started_at"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
	Duration      time.Duration          `json:"duration"`
	NodeCount     int                    `json:"node_count"`
}

// ExecutionFilter provides filtering for execution queries
type ExecutionFilter struct {
	WorkflowID   string
	Status       models.ExecutionStatus
	TriggeredBy  string
	StartTime    *time.Time
	EndTime      *time.Time
	Page         int
	PageSize     int
	SortBy       string
	SortOrder    string
}

// RealTimeStats provides real-time execution statistics
type RealTimeStats struct {
	ActiveExecutions    int                    `json:"active_executions"`
	QueuedExecutions    int                    `json:"queued_executions"`
	TotalExecutions     int64                  `json:"total_executions"`
	ExecutionsLastHour  int64                  `json:"executions_last_hour"`
	AvgExecutionTime    time.Duration          `json:"avg_execution_time"`
	SuccessRate         float64                `json:"success_rate"`
	WorkerCount         int                    `json:"worker_count"`
	ActiveWorkers       int                    `json:"active_workers"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// InMemoryMonitor is an in-memory implementation of Monitor
type InMemoryMonitor struct {
	executions     map[string]*ExecutionMetrics
	workflowStats  map[string]*workflowStat
	nodeTypeStats  map[string]*NodeTypeStats
	eventListeners []EventListener
	mu             sync.RWMutex
	logger         *slog.Logger
	retentionTime  time.Duration
}

// workflowStat holds aggregated statistics for a workflow
type workflowStat struct {
	executions      []*ExecutionMetrics
	totalDuration   time.Duration
	successCount    int64
	failureCount    int64
	cancelledCount  int64
}

// EventListener is a function that receives monitoring events
type EventListener func(event *MonitoringEvent)

// MonitoringEvent represents a monitoring event
type MonitoringEvent struct {
	Type        EventType              `json:"type"`
	Timestamp   time.Time              `json:"timestamp"`
	ExecutionID string                 `json:"execution_id"`
	WorkflowID  string                 `json:"workflow_id"`
	NodeID      string                 `json:"node_id,omitempty"`
	Status      models.ExecutionStatus `json:"status,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

// EventType represents the type of monitoring event
type EventType string

const (
	EventExecutionStart    EventType = "execution_start"
	EventExecutionComplete EventType = "execution_complete"
	EventNodeStart         EventType = "node_start"
	EventNodeComplete      EventType = "node_complete"
	EventMetric            EventType = "metric"
)

// NewInMemoryMonitor creates a new in-memory monitor
func NewInMemoryMonitor(logger *slog.Logger) *InMemoryMonitor {
	if logger == nil {
		logger = slog.Default()
	}

	m := &InMemoryMonitor{
		executions:    make(map[string]*ExecutionMetrics),
		workflowStats: make(map[string]*workflowStat),
		nodeTypeStats: make(map[string]*NodeTypeStats),
		logger:        logger,
		retentionTime: time.Hour * 24,
	}

	// Start cleanup goroutine
	go m.cleanupLoop()

	return m
}

// Start implements Monitor interface
func (m *InMemoryMonitor) Start(ctx context.Context) error {
	m.logger.Info("InMemoryMonitor started")
	return nil
}

// Stop implements Monitor interface
func (m *InMemoryMonitor) Stop() error {
	m.logger.Info("InMemoryMonitor stopped")
	return nil
}

// cleanupLoop periodically cleans up old execution data
func (m *InMemoryMonitor) cleanupLoop() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanup()
	}
}

// cleanup removes old execution data
func (m *InMemoryMonitor) cleanup() {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := time.Now().Add(-m.retentionTime)
	for id, exec := range m.executions {
		if exec.StartedAt.Before(cutoff) {
			delete(m.executions, id)
		}
	}
}

// RecordExecutionStart records the start of a workflow execution
func (m *InMemoryMonitor) RecordExecutionStart(executionID, workflowID string, inputs map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()

	exec := &ExecutionMetrics{
		ExecutionID: executionID,
		WorkflowID:  workflowID,
		Status:      models.ExecutionStatusRunning,
		StartedAt:   time.Now(),
		NodeMetrics: make([]NodeMetric, 0),
	}

	m.executions[executionID] = exec

	// Initialize workflow stats if needed
	if _, ok := m.workflowStats[workflowID]; !ok {
		m.workflowStats[workflowID] = &workflowStat{
			executions: make([]*ExecutionMetrics, 0),
		}
	}

	// Emit event
	m.emitEvent(&MonitoringEvent{
		Type:        EventExecutionStart,
		Timestamp:   time.Now(),
		ExecutionID: executionID,
		WorkflowID:  workflowID,
		Status:      models.ExecutionStatusRunning,
		Data: map[string]interface{}{
			"inputs": inputs,
		},
	})
}

// RecordExecutionComplete records the completion of a workflow execution
func (m *InMemoryMonitor) RecordExecutionComplete(executionID string, status models.ExecutionStatus, outputs map[string]interface{}, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	exec, ok := m.executions[executionID]
	if !ok {
		m.logger.Warn("Execution not found for completion", "execution_id", executionID)
		return
	}

	exec.Status = status
	exec.Duration = duration
	now := time.Now()
	exec.CompletedAt = &now

	// Update workflow stats
	if stats, ok := m.workflowStats[exec.WorkflowID]; ok {
		stats.executions = append(stats.executions, exec)
		stats.totalDuration += duration

		switch status {
		case models.ExecutionStatusCompleted:
			stats.successCount++
		case models.ExecutionStatusFailed:
			stats.failureCount++
		case models.ExecutionStatusCancelled:
			stats.cancelledCount++
		}
	}

	// Emit event
	m.emitEvent(&MonitoringEvent{
		Type:        EventExecutionComplete,
		Timestamp:   time.Now(),
		ExecutionID: executionID,
		WorkflowID:  exec.WorkflowID,
		Status:      status,
		Data: map[string]interface{}{
			"duration": duration.Seconds(),
			"outputs":  outputs,
		},
	})
}

// RecordNodeExecution records a node execution event
func (m *InMemoryMonitor) RecordNodeExecution(executionID, nodeID string, nodeType models.NodeType, status models.ExecutionStatus, duration time.Duration, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	exec, ok := m.executions[executionID]
	if !ok {
		return
	}

	nodeMetric := NodeMetric{
		NodeID:     nodeID,
		NodeType:   nodeType,
		Status:     status,
		Duration:   duration,
	}

	now := time.Now()
	switch status {
	case models.ExecutionStatusRunning:
		nodeMetric.StartedAt = &now
		exec.NodeCount++
	case models.ExecutionStatusCompleted:
		nodeMetric.CompletedAt = &now
		exec.NodesCompleted++
	case models.ExecutionStatusFailed:
		nodeMetric.CompletedAt = &now
		exec.NodesFailed++
		if err != nil {
			nodeMetric.Error = err.Error()
			exec.Error = err.Error()
		}
	}

	exec.NodeMetrics = append(exec.NodeMetrics, nodeMetric)

	// Update node type stats
	nodeTypeKey := string(nodeType)
	if _, ok := m.nodeTypeStats[nodeTypeKey]; !ok {
		m.nodeTypeStats[nodeTypeKey] = &NodeTypeStats{
			NodeType: nodeType,
		}
	}

	nodeStats := m.nodeTypeStats[nodeTypeKey]
	nodeStats.TotalExecutions++
	if status == models.ExecutionStatusCompleted {
		nodeStats.SuccessCount++
	} else if status == models.ExecutionStatusFailed {
		nodeStats.FailureCount++
	}

	// Update average duration
	if nodeStats.AvgDuration == 0 {
		nodeStats.AvgDuration = duration
	} else {
		nodeStats.AvgDuration = (nodeStats.AvgDuration + duration) / 2
	}

	// Emit event
	eventType := EventNodeComplete
	if status == models.ExecutionStatusRunning {
		eventType = EventNodeStart
	}

	m.emitEvent(&MonitoringEvent{
		Type:        eventType,
		Timestamp:   time.Now(),
		ExecutionID: executionID,
		WorkflowID:  exec.WorkflowID,
		NodeID:      nodeID,
		Status:      status,
		Data: map[string]interface{}{
			"node_type": nodeType,
			"duration":  duration.Seconds(),
		},
	})
}

// RecordMetric records a custom metric
func (m *InMemoryMonitor) RecordMetric(name string, value float64, tags map[string]string) {
	m.emitEvent(&MonitoringEvent{
		Type:      EventMetric,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"name":  name,
			"value": value,
			"tags":  tags,
		},
	})
}

// GetExecutionMetrics gets metrics for an execution
func (m *InMemoryMonitor) GetExecutionMetrics(executionID string) (*ExecutionMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	exec, ok := m.executions[executionID]
	if !ok {
		return nil, fmt.Errorf("execution not found: %s", executionID)
	}

	// Return a copy
	execCopy := *exec
	return &execCopy, nil
}

// GetWorkflowMetrics gets aggregated metrics for a workflow
func (m *InMemoryMonitor) GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*WorkflowMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats, ok := m.workflowStats[workflowID]
	if !ok || len(stats.executions) == 0 {
		return &WorkflowMetrics{
			WorkflowID: workflowID,
			TimeRange:  timeRange,
		}, nil
	}

	// Filter executions by time range
	cutoff := time.Now().Add(-timeRange)
	var filtered []*ExecutionMetrics
	for _, exec := range stats.executions {
		if exec.StartedAt.After(cutoff) {
			filtered = append(filtered, exec)
		}
	}

	if len(filtered) == 0 {
		return &WorkflowMetrics{
			WorkflowID: workflowID,
			TimeRange:  timeRange,
		}, nil
	}

	// Calculate metrics
	var totalDuration time.Duration
	var minDuration time.Duration = filtered[0].Duration
	var maxDuration time.Duration
	var successCount, failureCount, cancelledCount int64

	durations := make([]time.Duration, len(filtered))
	for i, exec := range filtered {
		durations[i] = exec.Duration
		totalDuration += exec.Duration

		if exec.Duration < minDuration {
			minDuration = exec.Duration
		}
		if exec.Duration > maxDuration {
			maxDuration = exec.Duration
		}

		switch exec.Status {
		case models.ExecutionStatusCompleted:
			successCount++
		case models.ExecutionStatusFailed:
			failureCount++
		case models.ExecutionStatusCancelled:
			cancelledCount++
		}
	}

	total := int64(len(filtered))
	avgDuration := totalDuration / time.Duration(total)

	// Calculate percentiles
	p50 := calculatePercentile(durations, 0.5)
	p95 := calculatePercentile(durations, 0.95)
	p99 := calculatePercentile(durations, 0.99)

	// Calculate success rate
	successRate := float64(successCount) / float64(total) * 100

	// Calculate executions per hour
	hours := timeRange.Hours()
	execsPerHour := float64(total) / hours

	// Collect node type stats
	nodeTypeStats := make(map[string]NodeTypeStats)
	for _, nodeStats := range m.nodeTypeStats {
		nodeTypeStats[string(nodeStats.NodeType)] = *nodeStats
	}

	return &WorkflowMetrics{
		WorkflowID:           workflowID,
		TotalExecutions:      total,
		SuccessfulExecutions: successCount,
		FailedExecutions:     failureCount,
		CancelledExecutions:  cancelledCount,
		SuccessRate:          successRate,
		AvgExecutionTime:     avgDuration,
		MinExecutionTime:     minDuration,
		MaxExecutionTime:     maxDuration,
		P50ExecutionTime:     p50,
		P95ExecutionTime:     p95,
		P99ExecutionTime:     p99,
		ExecutionsPerHour:    execsPerHour,
		TimeRange:            timeRange,
		NodeTypeStats:        nodeTypeStats,
	}, nil
}

// ListExecutions lists executions with filtering
func (m *InMemoryMonitor) ListExecutions(filter ExecutionFilter) ([]*ExecutionSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []*ExecutionSummary

	for _, exec := range m.executions {
		// Apply filters
		if filter.WorkflowID != "" && exec.WorkflowID != filter.WorkflowID {
			continue
		}
		if filter.Status != "" && exec.Status != filter.Status {
			continue
		}
		if filter.StartTime != nil && exec.StartedAt.Before(*filter.StartTime) {
			continue
		}
		if filter.EndTime != nil && exec.StartedAt.After(*filter.EndTime) {
			continue
		}

		summary := &ExecutionSummary{
			ExecutionID: exec.ExecutionID,
			WorkflowID:  exec.WorkflowID,
			Status:      exec.Status,
			StartedAt:   exec.StartedAt,
			CompletedAt: exec.CompletedAt,
			Duration:    exec.Duration,
			NodeCount:   exec.NodeCount,
		}

		results = append(results, summary)
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	start := (page - 1) * pageSize
	if start > len(results) {
		return []*ExecutionSummary{}, nil
	}
	end := start + pageSize
	if end > len(results) {
		end = len(results)
	}

	return results[start:end], nil
}

// GetRealTimeStats gets real-time execution statistics
func (m *InMemoryMonitor) GetRealTimeStats() *RealTimeStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var activeExecutions int
	var totalExecutions int64
	var executionsLastHour int64
	var totalDuration time.Duration
	var successCount int64

	cutoff := time.Now().Add(-time.Hour)

	for _, exec := range m.executions {
		totalExecutions++

		if exec.Status == models.ExecutionStatusRunning {
			activeExecutions++
		}

		if exec.StartedAt.After(cutoff) {
			executionsLastHour++
		}

		if exec.Status == models.ExecutionStatusCompleted {
			totalDuration += exec.Duration
			successCount++
		}
	}

	var avgDuration time.Duration
	var successRate float64
	if totalExecutions > 0 {
		avgDuration = totalDuration / time.Duration(totalExecutions)
		successRate = float64(successCount) / float64(totalExecutions) * 100
	}

	return &RealTimeStats{
		ActiveExecutions:   activeExecutions,
		TotalExecutions:    totalExecutions,
		ExecutionsLastHour: executionsLastHour,
		AvgExecutionTime:   avgDuration,
		SuccessRate:        successRate,
		UpdatedAt:          time.Now(),
	}
}

// RegisterEventListener registers an event listener
func (m *InMemoryMonitor) RegisterEventListener(listener EventListener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.eventListeners = append(m.eventListeners, listener)
}

// emitEvent emits an event to all listeners
func (m *InMemoryMonitor) emitEvent(event *MonitoringEvent) {
	for _, listener := range m.eventListeners {
		go listener(event)
	}
}

// calculatePercentile calculates the percentile of a slice of durations
func calculatePercentile(durations []time.Duration, percentile float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	// Simple sort (for production, use a more efficient algorithm)
	for i := 0; i < len(durations); i++ {
		for j := i + 1; j < len(durations); j++ {
			if durations[i] > durations[j] {
				durations[i], durations[j] = durations[j], durations[i]
			}
		}
	}

	index := int(float64(len(durations)-1) * percentile)
	return durations[index]
}

// MarshalJSON custom JSON marshaling for ExecutionMetrics
func (e *ExecutionMetrics) MarshalJSON() ([]byte, error) {
	type Alias ExecutionMetrics
	return json.Marshal(&struct {
		Duration float64 `json:"duration_seconds"`
		*Alias
	}{
		Duration: e.Duration.Seconds(),
		Alias:    (*Alias)(e),
	})
}

// MarshalJSON custom JSON marshaling for WorkflowMetrics
func (w *WorkflowMetrics) MarshalJSON() ([]byte, error) {
	type Alias WorkflowMetrics
	return json.Marshal(&struct {
		AvgExecutionTime  float64 `json:"avg_execution_time_seconds"`
		MinExecutionTime  float64 `json:"min_execution_time_seconds"`
		MaxExecutionTime  float64 `json:"max_execution_time_seconds"`
		P50ExecutionTime  float64 `json:"p50_execution_time_seconds"`
		P95ExecutionTime  float64 `json:"p95_execution_time_seconds"`
		P99ExecutionTime  float64 `json:"p99_execution_time_seconds"`
		*Alias
	}{
		AvgExecutionTime: w.AvgExecutionTime.Seconds(),
		MinExecutionTime: w.MinExecutionTime.Seconds(),
		MaxExecutionTime: w.MaxExecutionTime.Seconds(),
		P50ExecutionTime: w.P50ExecutionTime.Seconds(),
		P95ExecutionTime: w.P95ExecutionTime.Seconds(),
		P99ExecutionTime: w.P99ExecutionTime.Seconds(),
		Alias:            (*Alias)(w),
	})
}
