// Package learning provides strategy optimization for AIZC
package learning

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StrategyStore stores strategy data
type StrategyStore interface {
	Save(ctx context.Context, strategy *types.Strategy) error
	GetByID(ctx context.Context, id string) (*types.Strategy, error)
	GetByTaskType(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error)
	GetLatestByTaskType(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error)
	GetPreviousVersion(ctx context.Context, taskType types.TaskType, userID string, currentVersion int) (*types.Strategy, error)
	ListByUserID(ctx context.Context, userID string) ([]*types.Strategy, error)
	Delete(ctx context.Context, id string) error
}

// GormStrategyStore implements StrategyStore using GORM
type GormStrategyStore struct {
	db *gorm.DB
}

// StrategyModel represents strategy in the database
type StrategyModel struct {
	ID          string            `gorm:"primaryKey"`
	Name        string
	TaskType    string            `gorm:"index:idx_strategy_task_type"`
	UserID      string            `gorm:"index:idx_strategy_user"`
	Preferences map[string]float64 `gorm:"serializer:json"`
	Rules       []byte            // JSON encoded rules
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName returns the table name
func (StrategyModel) TableName() string {
	return "aizc_strategies"
}

// NewGormStrategyStore creates a new GORM strategy store
func NewGormStrategyStore(db *gorm.DB) (*GormStrategyStore, error) {
	if err := db.AutoMigrate(&StrategyModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate strategy table: %w", err)
	}
	return &GormStrategyStore{db: db}, nil
}

// Save saves a strategy
func (s *GormStrategyStore) Save(ctx context.Context, strategy *types.Strategy) error {
	rulesJSON, err := json.Marshal(strategy.Rules)
	if err != nil {
		return fmt.Errorf("failed to marshal rules: %w", err)
	}

	model := &StrategyModel{
		ID:          strategy.ID,
		Name:        strategy.Name,
		TaskType:    string(strategy.TaskType),
		UserID:      strategy.UserID,
		Preferences: strategy.Preferences,
		Rules:       rulesJSON,
		Version:     strategy.Version,
	}

	return s.db.WithContext(ctx).Save(model).Error
}

// GetByID gets a strategy by ID
func (s *GormStrategyStore) GetByID(ctx context.Context, id string) (*types.Strategy, error) {
	model := &StrategyModel{}
	if err := s.db.WithContext(ctx).First(model, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, types.ErrStrategyNotFound
		}
		return nil, err
	}
	return modelToStrategy(model)
}

// GetByTaskType gets strategy by task type
func (s *GormStrategyStore) GetByTaskType(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error) {
	model := &StrategyModel{}
	if err := s.db.WithContext(ctx).
		Where("task_type = ? AND user_id = ?", string(taskType), userID).
		First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, types.ErrStrategyNotFound
		}
		return nil, err
	}
	return modelToStrategy(model)
}

// GetLatestByTaskType gets the latest strategy by task type
func (s *GormStrategyStore) GetLatestByTaskType(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error) {
	model := &StrategyModel{}
	if err := s.db.WithContext(ctx).
		Where("task_type = ? AND user_id = ?", string(taskType), userID).
		Order("version desc").
		First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, types.ErrStrategyNotFound
		}
		return nil, err
	}
	return modelToStrategy(model)
}

// ListByUserID lists strategies by user ID
func (s *GormStrategyStore) ListByUserID(ctx context.Context, userID string) ([]*types.Strategy, error) {
	var models []StrategyModel
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&models).Error; err != nil {
		return nil, err
	}

	strategies := make([]*types.Strategy, len(models))
	for i, model := range models {
		strategy, err := modelToStrategy(&model)
		if err != nil {
			continue
		}
		strategies[i] = strategy
	}
	return strategies, nil
}

// Delete deletes a strategy
func (s *GormStrategyStore) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&StrategyModel{}, "id = ?", id).Error
}

// GetPreviousVersion gets the strategy version immediately before currentVersion
func (s *GormStrategyStore) GetPreviousVersion(ctx context.Context, taskType types.TaskType, userID string, currentVersion int) (*types.Strategy, error) {
	model := &StrategyModel{}
	if err := s.db.WithContext(ctx).
		Where("task_type = ? AND user_id = ? AND version < ?", string(taskType), userID, currentVersion).
		Order("version desc").
		First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, types.ErrStrategyNotFound
		}
		return nil, err
	}
	return modelToStrategy(model)
}

// modelToStrategy converts a model to strategy
func modelToStrategy(model *StrategyModel) (*types.Strategy, error) {
	var rules []types.StrategyRule
	if len(model.Rules) > 0 {
		if err := json.Unmarshal(model.Rules, &rules); err != nil {
			return nil, fmt.Errorf("failed to unmarshal rules: %w", err)
		}
	}

	return &types.Strategy{
		ID:          model.ID,
		Name:        model.Name,
		TaskType:    types.TaskType(model.TaskType),
		UserID:      model.UserID,
		Preferences: model.Preferences,
		Rules:       rules,
		Version:     model.Version,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}, nil
}

// StrategyEngine optimizes execution strategies based on feedback
type StrategyEngine struct {
	store           StrategyStore
	feedbackStore   FeedbackStore
	defaultStrategy *types.Strategy
	mu              sync.RWMutex
}

// NewStrategyEngine creates a new strategy engine
func NewStrategyEngine(store StrategyStore, feedbackStore FeedbackStore) *StrategyEngine {
	return &StrategyEngine{
		store:         store,
		feedbackStore: feedbackStore,
		defaultStrategy: &types.Strategy{
			ID:   "default",
			Name: "Default Strategy",
			Preferences: map[string]float64{
				"claude":   1.0,
				"gemini":   0.9,
				"openai":   0.85,
				"kimi":     0.8,
				"opencoder": 0.75,
			},
		},
	}
}

// NewStrategyEngineWithDB creates a strategy engine with database
func NewStrategyEngineWithDB(db *gorm.DB) (*StrategyEngine, error) {
	strategyStore, err := NewGormStrategyStore(db)
	if err != nil {
		return nil, err
	}

	feedbackStore, err := NewGormFeedbackStore(db)
	if err != nil {
		return nil, err
	}

	return NewStrategyEngine(strategyStore, feedbackStore), nil
}

// GetStrategy gets the strategy for a task type and user
func (e *StrategyEngine) GetStrategy(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error) {
	// Try to get user-specific strategy
	strategy, err := e.store.GetLatestByTaskType(ctx, taskType, userID)
	if err == nil {
		return strategy, nil
	}

	// Return default strategy if no user-specific strategy exists
	return e.getDefaultStrategy(taskType), nil
}

// getDefaultStrategy returns the default strategy for a task type
func (e *StrategyEngine) getDefaultStrategy(taskType types.TaskType) *types.Strategy {
	e.mu.RLock()
	defer e.mu.RUnlock()

	strategy := *e.defaultStrategy
	strategy.TaskType = taskType
	strategy.Name = fmt.Sprintf("Default %s Strategy", taskType)
	return &strategy
}

// LearnToolPreferences learns tool preferences from feedback
func (e *StrategyEngine) LearnToolPreferences(ctx context.Context, taskType types.TaskType, userID string) (map[string]float64, error) {
	// Get feedback for this task type and user
	feedbacks, err := e.feedbackStore.GetByTaskType(ctx, taskType, userID)
	if err != nil {
		return nil, err
	}

	// Calculate tool scores
	toolScores := make(map[string][]float64)
	for _, fb := range feedbacks {
		if fb.ToolName != "" {
			toolScores[fb.ToolName] = append(toolScores[fb.ToolName], fb.Score)
		}
	}

	// Calculate average scores
	preferences := make(map[string]float64)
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

// OptimizeStrategy optimizes the strategy for a task type
func (e *StrategyEngine) OptimizeStrategy(ctx context.Context, taskType types.TaskType, userID string) (*types.Strategy, error) {
	// Get existing strategy or create new one
	existingStrategy, err := e.store.GetLatestByTaskType(ctx, taskType, userID)
	if err != nil && err != types.ErrStrategyNotFound {
		return nil, err
	}

	// Learn preferences from feedback
	preferences, err := e.LearnToolPreferences(ctx, taskType, userID)
	if err != nil {
		return nil, err
	}

	// If no preferences learned, use defaults
	if len(preferences) == 0 {
		preferences = e.getDefaultStrategy(taskType).Preferences
	}

	// Generate rules from patterns
	rules, err := e.generateRules(ctx, taskType, userID)
	if err != nil {
		return nil, err
	}

	// Create or update strategy
	strategy := &types.Strategy{
		ID:          uuid.New().String(),
		Name:        fmt.Sprintf("%s Strategy v%d", taskType, 1),
		TaskType:    taskType,
		UserID:      userID,
		Preferences: preferences,
		Rules:       rules,
		Version:     1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if existingStrategy != nil {
		strategy.Version = existingStrategy.Version + 1
		strategy.Name = fmt.Sprintf("%s Strategy v%d", taskType, strategy.Version)
	}

	// Save strategy
	if err := e.store.Save(ctx, strategy); err != nil {
		return nil, err
	}

	return strategy, nil
}

// generateRules generates strategy rules from patterns
func (e *StrategyEngine) generateRules(ctx context.Context, taskType types.TaskType, userID string) ([]types.StrategyRule, error) {
	var rules []types.StrategyRule

	// Analyze success patterns
	feedbacks, err := e.feedbackStore.GetByTaskType(ctx, taskType, userID)
	if err != nil {
		return rules, nil
	}

	// Group feedback by tool
	toolFeedback := make(map[string][]*types.Feedback)
	for _, fb := range feedbacks {
		if fb.ToolName != "" {
			toolFeedback[fb.ToolName] = append(toolFeedback[fb.ToolName], fb)
		}
	}

	// Generate rules for each tool
	for tool, feedbacks := range toolFeedback {
		successCount := 0
		totalScore := 0.0

		for _, fb := range feedbacks {
			if fb.Type == types.FeedbackExecSuccess {
				successCount++
			}
			totalScore += fb.Score
		}

		avgScore := totalScore / float64(len(feedbacks))

		// Add rule if success rate is high
		if successCount > len(feedbacks)/2 && avgScore > 0.7 {
			rules = append(rules, types.StrategyRule{
				Condition: fmt.Sprintf("task_type == '%s'", taskType),
				Action:    fmt.Sprintf("prefer_tool('%s')", tool),
				Weight:    avgScore,
			})
		}
	}

	return rules, nil
}

// SelectTool selects the best tool for a task based on strategy
func (e *StrategyEngine) SelectTool(ctx context.Context, taskType types.TaskType, userID string, availableTools []string) (string, error) {
	// Get strategy
	strategy, err := e.GetStrategy(ctx, taskType, userID)
	if err != nil {
		return "", err
	}

	// Score each available tool
	scores := make(map[string]float64)
	for _, tool := range availableTools {
		if score, ok := strategy.Preferences[tool]; ok {
			scores[tool] = score
		} else {
			scores[tool] = 0.5 // Default score
		}
	}

	// Apply rules
	for _, rule := range strategy.Rules {
		// Simple rule matching - in a real implementation, this would be more sophisticated
		if rule.Condition == fmt.Sprintf("task_type == '%s'", taskType) {
			for tool := range scores {
				if rule.Action == fmt.Sprintf("prefer_tool('%s')", tool) {
					scores[tool] += rule.Weight
				}
			}
		}
	}

	// Select tool with highest score
	var bestTool string
	var bestScore float64
	for tool, score := range scores {
		if score > bestScore {
			bestScore = score
			bestTool = tool
		}
	}

	if bestTool == "" && len(availableTools) > 0 {
		bestTool = availableTools[0] // Fallback to first available
	}

	return bestTool, nil
}

// GetTopTools returns the top N tools for a task type
func (e *StrategyEngine) GetTopTools(ctx context.Context, taskType types.TaskType, userID string, n int) ([]ToolScore, error) {
	strategy, err := e.GetStrategy(ctx, taskType, userID)
	if err != nil {
		return nil, err
	}

	// Convert preferences to slice
	var scores []ToolScore
	for tool, score := range strategy.Preferences {
		scores = append(scores, ToolScore{
			Tool:  tool,
			Score: score,
		})
	}

	// Sort by score
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	// Return top N
	if n > 0 && len(scores) > n {
		scores = scores[:n]
	}

	return scores, nil
}

// ToolScore represents a tool and its score
type ToolScore struct {
	Tool  string  `json:"tool"`
	Score float64 `json:"score"`
}

// CompareStrategies compares two strategies
func (e *StrategyEngine) CompareStrategies(oldStrategy, newStrategy *types.Strategy) *StrategyComparison {
	comparison := &StrategyComparison{
		OldStrategy: oldStrategy.ID,
		NewStrategy: newStrategy.ID,
		Changes:     make(map[string]*PreferenceChange),
	}

	// Compare preferences
	for tool, oldScore := range oldStrategy.Preferences {
		if newScore, ok := newStrategy.Preferences[tool]; ok {
			if oldScore != newScore {
				comparison.Changes[tool] = &PreferenceChange{
					Tool:      tool,
					OldScore:  oldScore,
					NewScore:  newScore,
					Change:    newScore - oldScore,
					ChangePct: (newScore - oldScore) / oldScore * 100,
				}
			}
		}
	}

	// Check for new tools in new strategy
	for tool, newScore := range newStrategy.Preferences {
		if _, ok := oldStrategy.Preferences[tool]; !ok {
			comparison.Changes[tool] = &PreferenceChange{
				Tool:      tool,
				OldScore:  0,
				NewScore:  newScore,
				Change:    newScore,
				ChangePct: 100,
				IsNew:     true,
			}
		}
	}

	return comparison
}

// StrategyComparison represents a comparison between strategies
type StrategyComparison struct {
	OldStrategy string                          `json:"old_strategy"`
	NewStrategy string                          `json:"new_strategy"`
	Changes     map[string]*PreferenceChange    `json:"changes"`
}

// PreferenceChange represents a change in preference
type PreferenceChange struct {
	Tool      string  `json:"tool"`
	OldScore  float64 `json:"old_score"`
	NewScore  float64 `json:"new_score"`
	Change    float64 `json:"change"`
	ChangePct float64 `json:"change_pct"`
	IsNew     bool    `json:"is_new"`
}

// RollbackStrategy rolls back to a previous version
func (e *StrategyEngine) RollbackStrategy(ctx context.Context, strategyID string) (*types.Strategy, error) {
	// Get the strategy to rollback
	strategy, err := e.store.GetByID(ctx, strategyID)
	if err != nil {
		return nil, err
	}

	if strategy.Version <= 1 {
		return nil, fmt.Errorf("cannot rollback first version")
	}

	// Retrieve the previous version
	previous, err := e.store.GetPreviousVersion(ctx, strategy.TaskType, strategy.UserID, strategy.Version)
	if err != nil {
		return nil, fmt.Errorf("no previous version found: %w", err)
	}

	// Create a new version based on the previous settings
	rolledBack := *previous
	rolledBack.ID = uuid.New().String()
	rolledBack.Version = strategy.Version + 1
	rolledBack.Name = fmt.Sprintf("%s Strategy v%d (rollback)", strategy.TaskType, rolledBack.Version)
	rolledBack.CreatedAt = time.Now()
	rolledBack.UpdatedAt = time.Now()

	if err := e.store.Save(ctx, &rolledBack); err != nil {
		return nil, fmt.Errorf("failed to save rollback strategy: %w", err)
	}

	return &rolledBack, nil
}

// ExportStrategy exports a strategy to JSON
func (e *StrategyEngine) ExportStrategy(strategy *types.Strategy) ([]byte, error) {
	return json.Marshal(strategy)
}

// ImportStrategy imports a strategy from JSON
func (e *StrategyEngine) ImportStrategy(data []byte) (*types.Strategy, error) {
	var strategy types.Strategy
	if err := json.Unmarshal(data, &strategy); err != nil {
		return nil, err
	}
	return &strategy, nil
}

// SetDefaultStrategy sets the default strategy
func (e *StrategyEngine) SetDefaultStrategy(strategy *types.Strategy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.defaultStrategy = strategy
}

// GetStore returns the strategy store
func (e *StrategyEngine) GetStore() StrategyStore {
	return e.store
}
