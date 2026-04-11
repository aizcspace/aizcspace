// Package learning provides feedback collection for AIZC
package learning

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FeedbackStore stores feedback data
type FeedbackStore interface {
	Save(ctx context.Context, feedback *types.Feedback) error
	GetByID(ctx context.Context, id string) (*types.Feedback, error)
	GetByTaskID(ctx context.Context, taskID string) ([]*types.Feedback, error)
	GetByUserID(ctx context.Context, userID string, limit int) ([]*types.Feedback, error)
	GetByTaskType(ctx context.Context, taskType types.TaskType, userID string) ([]*types.Feedback, error)
	GetByToolName(ctx context.Context, toolName string, userID string) ([]*types.Feedback, error)
	GetByTimeRange(ctx context.Context, start, end time.Time) ([]*types.Feedback, error)
	Delete(ctx context.Context, id string) error
}

// GormFeedbackStore implements FeedbackStore using GORM
type GormFeedbackStore struct {
	db *gorm.DB
}

// FeedbackModel represents feedback in the database
type FeedbackModel struct {
	ID        string            `gorm:"primaryKey"`
	Type      string            `gorm:"index:idx_feedback_type"`
	TaskID    string            `gorm:"index:idx_feedback_task"`
	UserID    string            `gorm:"index:idx_feedback_user"`
	ToolName  string            `gorm:"index:idx_feedback_tool"`
	Score     float64
	Metadata  map[string]interface{} `gorm:"serializer:json"`
	Timestamp time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName returns the table name
func (FeedbackModel) TableName() string {
	return "aizc_feedback"
}

// NewGormFeedbackStore creates a new GORM feedback store
func NewGormFeedbackStore(db *gorm.DB) (*GormFeedbackStore, error) {
	if err := db.AutoMigrate(&FeedbackModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate feedback table: %w", err)
	}
	return &GormFeedbackStore{db: db}, nil
}

// Save saves a feedback
func (s *GormFeedbackStore) Save(ctx context.Context, feedback *types.Feedback) error {
	if feedback.ID == "" {
		feedback.ID = uuid.New().String()
	}

	model := &FeedbackModel{
		ID:        feedback.ID,
		Type:      string(feedback.Type),
		TaskID:    feedback.TaskID,
		UserID:    feedback.UserID,
		ToolName:  feedback.ToolName,
		Score:     feedback.Score,
		Metadata:  feedback.Metadata,
		Timestamp: feedback.Timestamp,
	}

	return s.db.WithContext(ctx).Save(model).Error
}

// GetByID gets a feedback by ID
func (s *GormFeedbackStore) GetByID(ctx context.Context, id string) (*types.Feedback, error) {
	model := &FeedbackModel{}
	if err := s.db.WithContext(ctx).First(model, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, types.ErrFeedbackNotFound
		}
		return nil, err
	}
	return modelToFeedback(model), nil
}

// GetByTaskID gets feedback by task ID
func (s *GormFeedbackStore) GetByTaskID(ctx context.Context, taskID string) ([]*types.Feedback, error) {
	var models []FeedbackModel
	if err := s.db.WithContext(ctx).Where("task_id = ?", taskID).Find(&models).Error; err != nil {
		return nil, err
	}

	feedbacks := make([]*types.Feedback, len(models))
	for i, model := range models {
		feedbacks[i] = modelToFeedback(&model)
	}
	return feedbacks, nil
}

// GetByUserID gets feedback by user ID
func (s *GormFeedbackStore) GetByUserID(ctx context.Context, userID string, limit int) ([]*types.Feedback, error) {
	var models []FeedbackModel
	query := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("timestamp desc")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	feedbacks := make([]*types.Feedback, len(models))
	for i, model := range models {
		feedbacks[i] = modelToFeedback(&model)
	}
	return feedbacks, nil
}

// GetByTaskType gets feedback by task type
func (s *GormFeedbackStore) GetByTaskType(ctx context.Context, taskType types.TaskType, userID string) ([]*types.Feedback, error) {
	var models []FeedbackModel
	query := s.db.WithContext(ctx).Where("type = ? AND user_id = ?", string(taskType), userID)
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	feedbacks := make([]*types.Feedback, len(models))
	for i, model := range models {
		feedbacks[i] = modelToFeedback(&model)
	}
	return feedbacks, nil
}

// GetByToolName gets feedback by tool name
func (s *GormFeedbackStore) GetByToolName(ctx context.Context, toolName string, userID string) ([]*types.Feedback, error) {
	var models []FeedbackModel
	if err := s.db.WithContext(ctx).Where("tool_name = ? AND user_id = ?", toolName, userID).Find(&models).Error; err != nil {
		return nil, err
	}

	feedbacks := make([]*types.Feedback, len(models))
	for i, model := range models {
		feedbacks[i] = modelToFeedback(&model)
	}
	return feedbacks, nil
}

// GetByTimeRange gets feedback by time range
func (s *GormFeedbackStore) GetByTimeRange(ctx context.Context, start, end time.Time) ([]*types.Feedback, error) {
	var models []FeedbackModel
	if err := s.db.WithContext(ctx).Where("timestamp >= ? AND timestamp <= ?", start, end).Find(&models).Error; err != nil {
		return nil, err
	}

	feedbacks := make([]*types.Feedback, len(models))
	for i, model := range models {
		feedbacks[i] = modelToFeedback(&model)
	}
	return feedbacks, nil
}

// Delete deletes a feedback
func (s *GormFeedbackStore) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&FeedbackModel{}, "id = ?", id).Error
}

// modelToFeedback converts a model to feedback
func modelToFeedback(model *FeedbackModel) *types.Feedback {
	return &types.Feedback{
		ID:        model.ID,
		Type:      types.FeedbackType(model.Type),
		TaskID:    model.TaskID,
		UserID:    model.UserID,
		ToolName:  model.ToolName,
		Score:     model.Score,
		Metadata:  model.Metadata,
		Timestamp: model.Timestamp,
	}
}

// FeedbackCollector collects feedback from AIZC operations
type FeedbackCollector struct {
	store    FeedbackStore
	handlers []FeedbackHandler
	mu       sync.RWMutex
}

// FeedbackHandler is a handler for feedback events
type FeedbackHandler func(*types.Feedback)

// NewFeedbackCollector creates a new feedback collector
func NewFeedbackCollector(store FeedbackStore) *FeedbackCollector {
	return &FeedbackCollector{
		store:    store,
		handlers: make([]FeedbackHandler, 0),
	}
}

// NewFeedbackCollectorWithDB creates a feedback collector with database
func NewFeedbackCollectorWithDB(db *gorm.DB) (*FeedbackCollector, error) {
	store, err := NewGormFeedbackStore(db)
	if err != nil {
		return nil, err
	}
	return NewFeedbackCollector(store), nil
}

// Collect collects a feedback
func (c *FeedbackCollector) Collect(ctx context.Context, feedback *types.Feedback) error {
	if feedback.ID == "" {
		feedback.ID = uuid.New().String()
	}
	if feedback.Timestamp.IsZero() {
		feedback.Timestamp = time.Now()
	}

	// Save to store
	if err := c.store.Save(ctx, feedback); err != nil {
		return err
	}

	// Notify handlers
	c.notifyHandlers(feedback)

	return nil
}

// CollectToolUsed collects tool used feedback
func (c *FeedbackCollector) CollectToolUsed(ctx context.Context, taskID, userID, toolName string, score float64) error {
	return c.Collect(ctx, &types.Feedback{
		Type:      types.FeedbackToolUsed,
		TaskID:    taskID,
		UserID:    userID,
		ToolName:  toolName,
		Score:     score,
		Timestamp: time.Now(),
	})
}

// CollectExecutionSuccess collects execution success feedback
func (c *FeedbackCollector) CollectExecutionSuccess(ctx context.Context, taskID, userID, toolName string, score float64) error {
	return c.Collect(ctx, &types.Feedback{
		Type:      types.FeedbackExecSuccess,
		TaskID:    taskID,
		UserID:    userID,
		ToolName:  toolName,
		Score:     score,
		Timestamp: time.Now(),
	})
}

// CollectExecutionFailure collects execution failure feedback
func (c *FeedbackCollector) CollectExecutionFailure(ctx context.Context, taskID, userID, toolName string, score float64, reason string) error {
	return c.Collect(ctx, &types.Feedback{
		Type:     types.FeedbackExecFailure,
		TaskID:   taskID,
		UserID:   userID,
		ToolName: toolName,
		Score:    score,
		Metadata: map[string]interface{}{
			"reason": reason,
		},
		Timestamp: time.Now(),
	})
}

// CollectUserSatisfaction collects user satisfaction feedback
func (c *FeedbackCollector) CollectUserSatisfaction(ctx context.Context, taskID, userID string, rating float64, comment string) error {
	return c.Collect(ctx, &types.Feedback{
		Type:     types.FeedbackUserSatisfied,
		TaskID:   taskID,
		UserID:   userID,
		Score:    rating,
		Metadata: map[string]interface{}{
			"comment": comment,
		},
		Timestamp: time.Now(),
	})
}

// CollectPerformance collects performance feedback
func (c *FeedbackCollector) CollectPerformance(ctx context.Context, taskID, userID string, duration time.Duration, memoryUsage float64) error {
	return c.Collect(ctx, &types.Feedback{
		Type:   types.FeedbackPerformance,
		TaskID: taskID,
		UserID: userID,
		Metadata: map[string]interface{}{
			"duration_ms":  duration.Milliseconds(),
			"memory_usage": memoryUsage,
		},
		Timestamp: time.Now(),
	})
}

// AddHandler adds a feedback handler
func (c *FeedbackCollector) AddHandler(handler FeedbackHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers = append(c.handlers, handler)
}

// RemoveHandler removes a feedback handler
func (c *FeedbackCollector) RemoveHandler(handler FeedbackHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, h := range c.handlers {
		if fmt.Sprintf("%p", h) == fmt.Sprintf("%p", handler) {
			c.handlers = append(c.handlers[:i], c.handlers[i+1:]...)
			break
		}
	}
}

// notifyHandlers notifies all handlers
func (c *FeedbackCollector) notifyHandlers(feedback *types.Feedback) {
	c.mu.RLock()
	handlers := make([]FeedbackHandler, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	for _, handler := range handlers {
		handler(feedback)
	}
}

// GetStore returns the feedback store
func (c *FeedbackCollector) GetStore() FeedbackStore {
	return c.store
}

// AnalyzeFeedback analyzes feedback for a user
func (c *FeedbackCollector) AnalyzeFeedback(ctx context.Context, userID string) (*FeedbackAnalysis, error) {
	feedbacks, err := c.store.GetByUserID(ctx, userID, 1000)
	if err != nil {
		return nil, err
	}

	analysis := &FeedbackAnalysis{
		UserID:          userID,
		TotalFeedbacks:  len(feedbacks),
		ToolPreferences: make(map[string]float64),
		TaskTypeStats:   make(map[string]*TaskTypeStats),
	}

	// Analyze tool preferences
	toolScores := make(map[string][]float64)
	for _, fb := range feedbacks {
		if fb.ToolName != "" {
			toolScores[fb.ToolName] = append(toolScores[fb.ToolName], fb.Score)
		}

		// Count by task type (extract from metadata or task ID)
		taskType := "unknown"
		if fb.Metadata != nil {
			if t, ok := fb.Metadata["task_type"]; ok {
				taskType = t.(string)
			}
		}

		if analysis.TaskTypeStats[taskType] == nil {
			analysis.TaskTypeStats[taskType] = &TaskTypeStats{
				Type: taskType,
			}
		}
		stats := analysis.TaskTypeStats[taskType]
		stats.Count++
		if fb.Score > 0 {
			stats.AvgScore = (stats.AvgScore*float64(stats.Count-1) + fb.Score) / float64(stats.Count)
		}
	}

	// Calculate average scores for tools
	for tool, scores := range toolScores {
		var sum float64
		for _, score := range scores {
			sum += score
		}
		if len(scores) > 0 {
			analysis.ToolPreferences[tool] = sum / float64(len(scores))
		}
	}

	return analysis, nil
}

// FeedbackAnalysis represents feedback analysis results
type FeedbackAnalysis struct {
	UserID          string                     `json:"user_id"`
	TotalFeedbacks  int                        `json:"total_feedbacks"`
	ToolPreferences map[string]float64         `json:"tool_preferences"`
	TaskTypeStats   map[string]*TaskTypeStats  `json:"task_type_stats"`
}

// TaskTypeStats represents statistics for a task type
type TaskTypeStats struct {
	Type     string  `json:"type"`
	Count    int     `json:"count"`
	AvgScore float64 `json:"avg_score"`
}

// GetToolPreferences returns tool preferences for a user
func (c *FeedbackCollector) GetToolPreferences(ctx context.Context, userID string) (map[string]float64, error) {
	feedbacks, err := c.store.GetByUserID(ctx, userID, 1000)
	if err != nil {
		return nil, err
	}

	preferences := make(map[string]float64)
	toolScores := make(map[string][]float64)

	for _, fb := range feedbacks {
		if fb.ToolName != "" {
			toolScores[fb.ToolName] = append(toolScores[fb.ToolName], fb.Score)
		}
	}

	for tool, scores := range toolScores {
		var sum float64
		for _, score := range scores {
			sum += score
		}
		if len(scores) > 0 {
			preferences[tool] = sum / float64(len(scores))
		}
	}

	return preferences, nil
}
