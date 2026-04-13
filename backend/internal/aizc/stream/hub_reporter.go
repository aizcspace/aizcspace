package stream

import (
	"context"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/aizc/task"
	"gaas-platform/backend/internal/realtime"
)

// HubReporter forwards streamed task messages to a WebSocket Hub.
// It resolves workspace IDs via the task queue so messages are routed to the correct room.
type HubReporter struct {
	hub   *realtime.Hub
	queue task.Queue
}

// NewHubReporter creates a new hub-backed reporter.
// If hub is nil, reports are logged but not broadcast.
func NewHubReporter(hub *realtime.Hub, queue task.Queue) *HubReporter {
	return &HubReporter{hub: hub, queue: queue}
}

// Report forwards a single message to the workspace room.
func (r *HubReporter) Report(msg *Message) error {
	if r.hub == nil {
		slog.Debug("stream report (no hub)", "task_id", msg.TaskID, "type", msg.Type)
		return nil
	}
	workspaceID, err := r.resolveWorkspaceID(msg.TaskID)
	if err != nil {
		slog.Warn("failed to resolve workspace for stream message", "task_id", msg.TaskID, "error", err)
		return nil // non-fatal
	}
	return r.hub.BroadcastJSONToWorkspace(workspaceID, msg)
}

// ReportBatch forwards a batch of messages to the workspace room.
func (r *HubReporter) ReportBatch(batch *Batch) error {
	if r.hub == nil {
		slog.Debug("stream batch report (no hub)", "task_id", batch.TaskID, "count", len(batch.Messages))
		return nil
	}
	workspaceID, err := r.resolveWorkspaceID(batch.TaskID)
	if err != nil {
		slog.Warn("failed to resolve workspace for stream batch", "task_id", batch.TaskID, "error", err)
		return nil // non-fatal
	}
	return r.hub.BroadcastJSONToWorkspace(workspaceID, batch)
}

// Flush is a no-op for the hub reporter.
func (r *HubReporter) Flush() error {
	return nil
}

func (r *HubReporter) resolveWorkspaceID(taskID string) (string, error) {
	if r.queue == nil {
		return "", fmt.Errorf("task queue not available")
	}
	t, err := r.queue.GetTask(context.Background(), taskID)
	if err != nil {
		return "", err
	}
	if t.WorkspaceID == "" {
		return "default", nil
	}
	return t.WorkspaceID, nil
}
