package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/aizc/model"
	"gaas-platform/backend/internal/aizc/task"

	"gorm.io/gorm"
)

// State holds the recovered context for a resumed session.
type State struct {
	SessionID      string                 `json:"session_id"`
	UserID         string                 `json:"user_id"`
	WorkspaceID    string                 `json:"workspace_id"`
	Type           string                 `json:"type"`
	Payload        map[string]interface{} `json:"payload"`
	PriorSessionID string                 `json:"prior_session_id,omitempty"`
	RecentMessages []Message              `json:"recent_messages"`
	ResumedAt      time.Time              `json:"resumed_at"`
}

// Message is a lightweight snapshot of recent task messages.
type Message struct {
	Type      string         `json:"type"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

// Manager defines the interface for session resumption.
type Manager interface {
	// ResumeSession recovers session context and reassigns pending tasks to the new daemon.
	ResumeSession(ctx context.Context, sessionID string, daemonID string) (*State, error)

	// SaveCheckpoint persists a session checkpoint (e.g. after a tool call turn).
	SaveCheckpoint(ctx context.Context, sessionID string, payload map[string]interface{}) error

	// GetLastCheckpoint retrieves the most recent checkpoint for a session.
	GetLastCheckpoint(ctx context.Context, sessionID string) (map[string]interface{}, time.Time, error)
}

// GormManager implements Manager using GORM and PostgreSQL.
type GormManager struct {
	db *gorm.DB
}

// NewGormManager creates a new GORM-based session manager.
func NewGormManager(db *gorm.DB) *GormManager {
	return &GormManager{db: db}
}

// ResumeSession recovers the session state and reassigns pending tasks.
func (m *GormManager) ResumeSession(ctx context.Context, sessionID string, daemonID string) (*State, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	// 1. Find the most recent task associated with this session.
	var latestTask model.Task
	if err := m.db.WithContext(ctx).
		Where("session_id = ? OR prior_session_id = ?", sessionID, sessionID).
		Order("created_at DESC").
		First(&latestTask).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("session not found: %s", sessionID)
		}
		return nil, err
	}

	// 2. Load recent messages for context restoration.
	recentMessages, err := m.loadRecentMessages(ctx, latestTask.TaskID, 50)
	if err != nil {
		return nil, err
	}

	// 3. Reassign any pending tasks tied to this session to the new daemon.
	now := time.Now()
	if err := m.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("(session_id = ? OR prior_session_id = ?) AND status = ?", sessionID, sessionID, model.TaskStatusPending).
		Updates(map[string]interface{}{
			"daemon_id": daemonID,
			"status":    model.TaskStatusClaimed,
			"claimed_at": &now,
			"updated_at": now,
		}).Error; err != nil {
		return nil, err
	}

	// 4. Load checkpoint if available.
	checkpointPayload, _, err := m.GetLastCheckpoint(ctx, sessionID)
	if err == nil && len(checkpointPayload) > 0 {
		// Merge checkpoint payload over task payload for richer context.
		for k, v := range checkpointPayload {
			latestTask.Payload = mergeJSONValue(latestTask.Payload, k, v)
		}
	}

	payload := make(map[string]interface{})
	if len(latestTask.Payload) > 0 {
		_ = json.Unmarshal(latestTask.Payload, &payload)
	}

	state := &State{
		SessionID:      sessionID,
		UserID:         latestTask.UserID,
		WorkspaceID:    latestTask.WorkspaceID,
		Type:           latestTask.Type,
		Payload:        payload,
		PriorSessionID: latestTask.PriorSessionID,
		RecentMessages: recentMessages,
		ResumedAt:      time.Now(),
	}

	return state, nil
}

// SaveCheckpoint persists a session checkpoint.
func (m *GormManager) SaveCheckpoint(ctx context.Context, sessionID string, payload map[string]interface{}) error {
	if sessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	cp := &model.SessionCheckpoint{
		SessionID: sessionID,
		Payload:   string(payloadBytes),
		CreatedAt: time.Now(),
	}
	return m.db.WithContext(ctx).Create(cp).Error
}

// GetLastCheckpoint retrieves the most recent checkpoint for a session.
func (m *GormManager) GetLastCheckpoint(ctx context.Context, sessionID string) (map[string]interface{}, time.Time, error) {
	if sessionID == "" {
		return nil, time.Time{}, fmt.Errorf("session_id is required")
	}
	var cp model.SessionCheckpoint
	if err := m.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at DESC").
		First(&cp).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, time.Time{}, fmt.Errorf("checkpoint not found")
		}
		return nil, time.Time{}, err
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(cp.Payload), &payload); err != nil {
		return nil, time.Time{}, err
	}
	return payload, cp.CreatedAt, nil
}

// loadRecentMessages fetches the last N messages for a task.
func (m *GormManager) loadRecentMessages(ctx context.Context, taskID string, limit int) ([]Message, error) {
	var models []model.TaskMessage
	if err := m.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("created_at DESC").
		Limit(limit).
		Find(&models).Error; err != nil {
		return nil, err
	}

	messages := make([]Message, len(models))
	for i := range models {
		metadata := make(map[string]any)
		if models[i].Metadata != "" {
			_ = json.Unmarshal([]byte(models[i].Metadata), &metadata)
		}
		messages[len(models)-1-i] = Message{
			Type:      models[i].Type,
			Content:   models[i].Content,
			Metadata:  metadata,
			Timestamp: models[i].Timestamp,
		}
	}
	return messages, nil
}

// mergeJSONValue inserts or overwrites a key in a JSON-encoded byte slice.
func mergeJSONValue(raw []byte, key string, value interface{}) []byte {
	m := make(map[string]interface{})
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	m[key] = value
	b, _ := json.Marshal(m)
	return b
}

// Compile-time interface check.
var _ Manager = (*GormManager)(nil)

// Helper: Map task.Status to session resume eligibility.
func CanResume(status task.Status) bool {
	return status == task.StatusClaimed || status == task.StatusRunning || status == task.StatusPending
}
