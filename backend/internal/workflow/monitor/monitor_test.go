package monitor

import (
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewInMemoryMonitor(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	assert.NotNil(t, monitor)
}

func TestMonitor_RecordExecutionStart(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	executionID := "exec-1"
	workflowID := "workflow-1"
	inputs := map[string]interface{}{"key": "value"}

	monitor.RecordExecutionStart(executionID, workflowID, inputs)

	// Verify execution was recorded
	exec, ok := monitor.executions[executionID]
	require.True(t, ok)
	assert.Equal(t, executionID, exec.ExecutionID)
	assert.Equal(t, workflowID, exec.WorkflowID)
	assert.Equal(t, models.ExecutionStatusRunning, exec.Status)
	assert.NotZero(t, exec.StartedAt)
}

func TestMonitor_RecordExecutionComplete(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	executionID := "exec-1"
	workflowID := "workflow-1"

	// Start execution
	monitor.RecordExecutionStart(executionID, workflowID, nil)

	// Complete execution
	outputs := map[string]interface{}{"result": "success"}
	duration := time.Second * 10
	monitor.RecordExecutionComplete(executionID, models.ExecutionStatusCompleted, outputs, duration)

	// Verify completion
	exec := monitor.executions[executionID]
	assert.Equal(t, models.ExecutionStatusCompleted, exec.Status)
	assert.Equal(t, duration, exec.Duration)
	assert.NotNil(t, exec.CompletedAt)

	// Verify workflow stats
	stats := monitor.workflowStats[workflowID]
	assert.Equal(t, int64(1), stats.successCount)
}

func TestMonitor_RecordNodeExecution(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	executionID := "exec-1"
	workflowID := "workflow-1"

	// Start execution
	monitor.RecordExecutionStart(executionID, workflowID, nil)

	// Record node execution
	nodeID := "node-1"
	nodeType := models.NodeTypeLLM
	duration := time.Second * 2

	// Start node
	monitor.RecordNodeExecution(executionID, nodeID, nodeType, models.ExecutionStatusRunning, 0, nil)

	// Complete node
	monitor.RecordNodeExecution(executionID, nodeID, nodeType, models.ExecutionStatusCompleted, duration, nil)

	// Verify
	exec := monitor.executions[executionID]
	assert.Equal(t, 1, exec.NodeCount)
	assert.Equal(t, 1, exec.NodesCompleted)
	// Node metrics are recorded for each status change
	assert.GreaterOrEqual(t, len(exec.NodeMetrics), 1)

	// Verify node type stats
	nodeStats := monitor.nodeTypeStats[string(nodeType)]
	assert.GreaterOrEqual(t, nodeStats.TotalExecutions, int64(1))
}

func TestMonitor_RecordNodeExecution_Failure(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	executionID := "exec-1"
	workflowID := "workflow-1"

	monitor.RecordExecutionStart(executionID, workflowID, nil)

	nodeID := "node-1"
	nodeType := models.NodeTypeCode
	err := assert.AnError

	// Record failed node
	monitor.RecordNodeExecution(executionID, nodeID, nodeType, models.ExecutionStatusFailed, time.Second, err)

	exec := monitor.executions[executionID]
	assert.Equal(t, 0, exec.NodesCompleted)
	assert.Equal(t, 1, exec.NodesFailed)

	nodeStats := monitor.nodeTypeStats[string(nodeType)]
	assert.Equal(t, int64(1), nodeStats.TotalExecutions)
	assert.Equal(t, int64(0), nodeStats.SuccessCount)
	assert.Equal(t, int64(1), nodeStats.FailureCount)
}

func TestMonitor_GetExecutionMetrics(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	executionID := "exec-1"
	workflowID := "workflow-1"

	monitor.RecordExecutionStart(executionID, workflowID, nil)
	monitor.RecordExecutionComplete(executionID, models.ExecutionStatusCompleted, nil, time.Second*5)

	metrics, err := monitor.GetExecutionMetrics(executionID)
	require.NoError(t, err)
	assert.Equal(t, executionID, metrics.ExecutionID)
	assert.Equal(t, workflowID, metrics.WorkflowID)
	assert.Equal(t, models.ExecutionStatusCompleted, metrics.Status)

	// Test not found
	_, err = monitor.GetExecutionMetrics("non-existent")
	assert.Error(t, err)
}

func TestMonitor_GetWorkflowMetrics(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	workflowID := "workflow-1"

	// Create multiple executions
	for i := 0; i < 5; i++ {
		execID := "exec-" + string(rune('a'+i))
		monitor.RecordExecutionStart(execID, workflowID, nil)

		status := models.ExecutionStatusCompleted
		if i%2 == 0 {
			status = models.ExecutionStatusFailed
		}

		duration := time.Duration(i+1) * time.Second
		monitor.RecordExecutionComplete(execID, status, nil, duration)
	}

	metrics, err := monitor.GetWorkflowMetrics(workflowID, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, workflowID, metrics.WorkflowID)
	assert.Equal(t, int64(5), metrics.TotalExecutions)
	assert.Equal(t, int64(2), metrics.SuccessfulExecutions)
	assert.Equal(t, int64(3), metrics.FailedExecutions)
	assert.Greater(t, metrics.SuccessRate, float64(0))
	assert.NotZero(t, metrics.AvgExecutionTime)
}

func TestMonitor_ListExecutions(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	// Create executions
	for i := 0; i < 10; i++ {
		execID := "exec-" + string(rune('a'+i))
		workflowID := "workflow-1"
		if i%2 == 0 {
			workflowID = "workflow-2"
		}

		monitor.RecordExecutionStart(execID, workflowID, nil)
		monitor.RecordExecutionComplete(execID, models.ExecutionStatusCompleted, nil, time.Second)
	}

	t.Run("list all with pagination", func(t *testing.T) {
		filter := ExecutionFilter{
			Page:     1,
			PageSize: 5,
		}

		executions, err := monitor.ListExecutions(filter)
		require.NoError(t, err)
		assert.Len(t, executions, 5)
	})

	t.Run("filter by workflow", func(t *testing.T) {
		filter := ExecutionFilter{
			WorkflowID: "workflow-1",
		}

		executions, err := monitor.ListExecutions(filter)
		require.NoError(t, err)
		assert.Len(t, executions, 5)
	})

	t.Run("filter by status", func(t *testing.T) {
		filter := ExecutionFilter{
			Status: models.ExecutionStatusCompleted,
		}

		executions, err := monitor.ListExecutions(filter)
		require.NoError(t, err)
		assert.Len(t, executions, 10)
	})
}

func TestMonitor_GetRealTimeStats(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	// Create some executions
	monitor.RecordExecutionStart("exec-1", "workflow-1", nil)
	monitor.RecordExecutionStart("exec-2", "workflow-1", nil)
	// Complete one execution
	monitor.RecordExecutionComplete("exec-1", "workflow-1", nil, time.Second*5)

	stats := monitor.GetRealTimeStats()

	assert.NotNil(t, stats)
	assert.Equal(t, 1, stats.ActiveExecutions)
	assert.Equal(t, int64(2), stats.TotalExecutions)
	assert.NotZero(t, stats.UpdatedAt)
}

func TestMonitor_RegisterEventListener(t *testing.T) {
	monitor := NewInMemoryMonitor(nil)

	eventReceived := false
	listener := func(event *MonitoringEvent) {
		eventReceived = true
	}

	monitor.RegisterEventListener(listener)

	// Trigger an event
	monitor.RecordExecutionStart("exec-1", "workflow-1", nil)

	// Wait for event to be processed
	time.Sleep(100 * time.Millisecond)

	assert.True(t, eventReceived)
}

func TestCalculatePercentile(t *testing.T) {
	durations := []time.Duration{
		time.Second * 1,
		time.Second * 2,
		time.Second * 3,
		time.Second * 4,
		time.Second * 5,
	}

	tests := []struct {
		name       string
		percentile float64
		expected   time.Duration
	}{
		{
			name:       "p50",
			percentile: 0.5,
			expected:   time.Second * 3,
		},
		{
			name:       "p95",
			percentile: 0.95,
			expected:   time.Second * 4,
		},
		{
			name:       "p0",
			percentile: 0.0,
			expected:   time.Second * 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying original
			d := make([]time.Duration, len(durations))
			copy(d, durations)
			result := calculatePercentile(d, tt.percentile)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExecutionMetrics_MarshalJSON(t *testing.T) {
	completedAt := time.Now()
	metrics := ExecutionMetrics{
		ExecutionID: "exec-1",
		Duration:    time.Second * 5,
		CompletedAt: &completedAt,
	}

	data, err := metrics.MarshalJSON()
	require.NoError(t, err)

	// Verify it contains duration_seconds
	assert.Contains(t, string(data), "duration_seconds")
}

func TestWorkflowMetrics_MarshalJSON(t *testing.T) {
	metrics := WorkflowMetrics{
		WorkflowID:       "workflow-1",
		AvgExecutionTime: time.Second * 5,
		P95ExecutionTime: time.Second * 10,
		P99ExecutionTime: time.Second * 15,
	}

	data, err := metrics.MarshalJSON()
	require.NoError(t, err)

	// Verify it contains seconds fields
	assert.Contains(t, string(data), "avg_execution_time_seconds")
	assert.Contains(t, string(data), "p95_execution_time_seconds")
}

func TestMonitoringEvent(t *testing.T) {
	event := MonitoringEvent{
		Type:        EventExecutionStart,
		Timestamp:   time.Now(),
		ExecutionID: "exec-1",
		WorkflowID:  "workflow-1",
		Status:      models.ExecutionStatusRunning,
		Data: map[string]interface{}{
			"key": "value",
		},
	}

	assert.Equal(t, EventExecutionStart, event.Type)
	assert.Equal(t, "exec-1", event.ExecutionID)
	assert.Equal(t, models.ExecutionStatusRunning, event.Status)
}

func TestEventTypes(t *testing.T) {
	types := []EventType{
		EventExecutionStart,
		EventExecutionComplete,
		EventNodeStart,
		EventNodeComplete,
		EventMetric,
	}

	for _, et := range types {
		assert.NotEmpty(t, et)
	}
}

func TestExecutionFilter(t *testing.T) {
	now := time.Now()
	filter := ExecutionFilter{
		WorkflowID:  "workflow-1",
		Status:      models.ExecutionStatusCompleted,
		TriggeredBy: "user-1",
		StartTime:   &now,
		EndTime:     &now,
		Page:        1,
		PageSize:    20,
		SortBy:      "created_at",
		SortOrder:   "desc",
	}

	assert.Equal(t, "workflow-1", filter.WorkflowID)
	assert.Equal(t, models.ExecutionStatusCompleted, filter.Status)
	assert.Equal(t, 1, filter.Page)
	assert.Equal(t, 20, filter.PageSize)
}

func TestNodeMetric(t *testing.T) {
	now := time.Now()
	metric := NodeMetric{
		NodeID:      "node-1",
		NodeType:    models.NodeTypeLLM,
		Status:      models.ExecutionStatusCompleted,
		StartedAt:   &now,
		CompletedAt: &now,
		Duration:    time.Second * 2,
		RetryCount:  1,
	}

	assert.Equal(t, "node-1", metric.NodeID)
	assert.Equal(t, models.NodeTypeLLM, metric.NodeType)
	assert.Equal(t, time.Second*2, metric.Duration)
	assert.Equal(t, 1, metric.RetryCount)
}

func TestNodeTypeStats(t *testing.T) {
	stats := NodeTypeStats{
		NodeType:        models.NodeTypeLLM,
		TotalExecutions: 100,
		SuccessCount:    95,
		FailureCount:    5,
		AvgDuration:     time.Second * 3,
	}

	assert.Equal(t, models.NodeTypeLLM, stats.NodeType)
	assert.Equal(t, int64(100), stats.TotalExecutions)
	assert.Equal(t, float64(95), float64(stats.SuccessCount)/float64(stats.TotalExecutions)*100)
}
