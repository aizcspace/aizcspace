package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gaas-platform/backend/internal/vphone/automation"
	"gorm.io/gorm"
)

// ScriptModel is the database model for automation scripts
type ScriptModel struct {
	ID          string    `gorm:"primaryKey"`
	UserID      string    `gorm:"index"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Actions     []byte    `gorm:"type:jsonb"`
	Variables   []byte    `gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GormAutomationRepository implements automation.Repository with GORM
type GormAutomationRepository struct {
	db *gorm.DB
}

// NewGormAutomationRepository creates a new automation repository
func NewGormAutomationRepository(db *gorm.DB) *GormAutomationRepository {
	return &GormAutomationRepository{db: db}
}

// CreateScript creates a new script
func (r *GormAutomationRepository) CreateScript(ctx context.Context, script *automation.Script) error {
	model, err := toScriptModel(script)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(model).Error
}

// GetScript gets a script by ID
func (r *GormAutomationRepository) GetScript(ctx context.Context, id string) (*automation.Script, error) {
	var model scriptModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return fromScriptModel(&model)
}

// ListScripts lists scripts for a user
func (r *GormAutomationRepository) ListScripts(ctx context.Context, userID string) ([]*automation.Script, error) {
	var models []scriptModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&models).Error; err != nil {
		return nil, err
	}

	scripts := make([]*automation.Script, len(models))
	for i := range models {
		s, err := fromScriptModel(&models[i])
		if err != nil {
			return nil, err
		}
		scripts[i] = s
	}
	return scripts, nil
}

// DeleteScript deletes a script
func (r *GormAutomationRepository) DeleteScript(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&scriptModel{}, "id = ?", id).Error
}

func toScriptModel(script *automation.Script) (*scriptModel, error) {
	actions, err := json.Marshal(script.Actions)
	if err != nil {
		return nil, err
	}
	variables, err := json.Marshal(script.Variables)
	if err != nil {
		return nil, err
	}
	return &scriptModel{
		ID:          script.ID,
		UserID:      script.UserID,
		Name:        script.Name,
		Description: script.Description,
		Actions:     actions,
		Variables:   variables,
		CreatedAt:   script.CreatedAt,
		UpdatedAt:   script.UpdatedAt,
	}, nil
}

func fromScriptModel(model *scriptModel) (*automation.Script, error) {
	var actions []automation.Action
	if len(model.Actions) > 0 {
		if err := json.Unmarshal(model.Actions, &actions); err != nil {
			return nil, err
		}
	}
	var variables []automation.Variable
	if len(model.Variables) > 0 {
		if err := json.Unmarshal(model.Variables, &variables); err != nil {
			return nil, err
		}
	}
	return &automation.Script{
		ID:          model.ID,
		UserID:      model.UserID,
		Name:        model.Name,
		Description: model.Description,
		Actions:     actions,
		Variables:   variables,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}, nil
}
