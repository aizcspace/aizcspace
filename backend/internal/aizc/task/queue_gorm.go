package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/aizc/model"

	"gorm.io/gorm"
)

// GormQueue implements Queue using GORM and PostgreSQL
type GormQueue struct {
	db *gorm.DB
}

// NewGormQueue creates a new GORM-based task queue
func NewGormQueue(db *gorm.DB) *GormQueue {
	return &GormQueue{db: db}
}

// Enqueue adds a new task to the queue
func (q *GormQueue) Enqueue(ctx context.Context, task *Task) error {
	if task.ID == "" {
		task.ID = generateTaskID()
	}
	if task.Status == "" {
		task.Status = StatusPending
	}
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}

	m := toModel(task)
	return q.db.WithContext(ctx).Create(m).Error
}

// ClaimTask pulls the next available task for a daemon using optimistic locking
func (q *GormQueue) ClaimTask(ctx context.Context, daemonID string) (*Task, error) {
	now := time.Now()
	result := q.db.WithContext(ctx).Exec(`
		UPDATE aizc_tasks
		SET status = ?, daemon_id = ?, claimed_at = ?, updated_at = ?
		WHERE id = (
			SELECT id FROM aizc_tasks
			WHERE status = ?
			ORDER BY created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING *
	`, model.TaskStatusClaimed, daemonID, now, now, model.TaskStatusPending)

	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil // no task available
	}

	var m model.Task
	if err := q.db.WithContext(ctx).Raw(`SELECT * FROM aizc_tasks WHERE daemon_id = ? AND claimed_at = ? ORDER BY id DESC LIMIT 1`, daemonID, now).Scan(&m).Error; err != nil {
		return nil, err
	}
	if m.ID == 0 {
		return nil, nil
	}

	return fromModel(&m), nil
}

// CompleteTask marks a task as successfully finished
func (q *GormQueue) CompleteTask(ctx context.Context, taskID string, result *TaskResult) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":       model.TaskStatusCompleted,
		"result":       result.Output,
		"error_msg":    "",
		"duration_ms":  result.DurationMs,
		"completed_at": &now,
		"updated_at":   now,
	}
	if len(result.Messages) > 0 {
		// Store messages inline for now; advanced use can store in aizc_task_messages
		updates["result"] = result.Messages
	}

	return q.db.WithContext(ctx).Model(&model.Task{}).
		Where("task_id = ?", taskID).
		Updates(updates).Error
}

// FailTask marks a task as failed with an error message
func (q *GormQueue) FailTask(ctx context.Context, taskID string, errMsg string) error {
	now := time.Now()
	return q.db.WithContext(ctx).Model(&model.Task{}).
		Where("task_id = ?", taskID).
		Updates(map[string]interface{}{
			"status":       model.TaskStatusFailed,
			"error_msg":    errMsg,
			"completed_at": &now,
			"updated_at":   now,
		}).Error
}

// CancelTask cancels a pending or claimed task
func (q *GormQueue) CancelTask(ctx context.Context, taskID string) error {
	now := time.Now()
	return q.db.WithContext(ctx).Model(&model.Task{}).
		Where("task_id = ? AND status IN (?)", taskID, []model.TaskStatus{model.TaskStatusPending, model.TaskStatusClaimed, model.TaskStatusRunning}).
		Updates(map[string]interface{}{
			"status":       model.TaskStatusCancelled,
			"completed_at": &now,
			"updated_at":   now,
		}).Error
}

// GetTask retrieves a task by ID
func (q *GormQueue) GetTask(ctx context.Context, taskID string) (*Task, error) {
	var m model.Task
	if err := q.db.WithContext(ctx).Where("task_id = ?", taskID).First(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("task not found: %s", taskID)
		}
		return nil, err
	}
	return fromModel(&m), nil
}

// ListPendingTasks returns pending tasks for a user/workspace
func (q *GormQueue) ListPendingTasks(ctx context.Context, userID, workspaceID string) ([]*Task, error) {
	var models []model.Task
	query := q.db.WithContext(ctx).Where("status = ? AND user_id = ?", model.TaskStatusPending, userID)
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}
	if err := query.Order("created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}

	tasks := make([]*Task, len(models))
	for i := range models {
		tasks[i] = fromModel(&models[i])
	}
	return tasks, nil
}

// toModel converts domain Task to GORM model
func toModel(t *Task) *model.Task {
	var payload []byte
	if len(t.Payload) > 0 {
		payload = t.Payload
	}
	return &model.Task{
		TaskID:         t.ID,
		UserID:         t.UserID,
		WorkspaceID:    t.WorkspaceID,
		SessionID:      t.SessionID,
		PriorSessionID: t.PriorSessionID,
		Type:           t.Type,
		Payload:        payload,
		Status:         model.TaskStatus(t.Status),
		DaemonID:       t.DaemonID,
		Result:         t.Result,
		ErrorMsg:       t.ErrorMsg,
		DurationMs:     t.DurationMs,
		ClaimedAt:      t.ClaimedAt,
		CompletedAt:    t.CompletedAt,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}

// fromModel converts GORM model to domain Task
func fromModel(m *model.Task) *Task {
	return &Task{
		ID:             m.TaskID,
		UserID:         m.UserID,
		WorkspaceID:    m.WorkspaceID,
		SessionID:      m.SessionID,
		Type:           m.Type,
		Payload:        m.Payload,
		Status:         Status(m.Status),
		DaemonID:       m.DaemonID,
		Result:         m.Result,
		ErrorMsg:       m.ErrorMsg,
		DurationMs:     m.DurationMs,
		PriorSessionID: m.PriorSessionID,
		CreatedAt:      m.CreatedAt,
		ClaimedAt:      m.ClaimedAt,
		CompletedAt:    m.CompletedAt,
	}
}

// generateTaskID creates a unique task identifier
func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// SaveMessages persists a batch of task messages
func (q *GormQueue) SaveMessages(ctx context.Context, taskID string, messages []map[string]interface{}) error {
	if len(messages) == 0 {
		return nil
	}
	now := time.Now()
	for _, msg := range messages {
		content, _ := json.Marshal(msg)
		m := &model.TaskMessage{
			TaskID:    taskID,
			Type:      getString(msg, "type"),
			Content:   getString(msg, "content"),
			Metadata:  getString(msg, "metadata"),
			Timestamp: now,
			CreatedAt: now,
		}
		if ts, ok := msg["timestamp"].(time.Time); ok {
			m.Timestamp = ts
		}
		if err := q.db.WithContext(ctx).Create(m).Error; err != nil {
			return err
		}
	}
	return nil
}

func getString(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}
