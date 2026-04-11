package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// EvolutionEventModel mirrors evolution.EvolutionEvent for GORM persistence.
type EvolutionEventModel struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID   string    `json:"agent_id" gorm:"index"`
	SkillID   string    `json:"skill_id" gorm:"index"`
	EventType string    `json:"event_type"`
	OldScore  float64   `json:"old_score"`
	NewScore  float64   `json:"new_score"`
	Accepted  bool      `json:"accepted"`
	Detail    string    `json:"detail" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName sets the GORM table name.
func (EvolutionEventModel) TableName() string { return "evolution_events" }

// EventRepo implements persistence for evolution events.
type EventRepo struct {
	db *gorm.DB
}

// NewEventRepo creates a new EventRepo and runs AutoMigrate.
func NewEventRepo(db *gorm.DB) (*EventRepo, error) {
	if err := db.AutoMigrate(&EvolutionEventModel{}); err != nil {
		return nil, err
	}
	return &EventRepo{db: db}, nil
}

// Save persists a new evolution event.
func (r *EventRepo) Save(ctx context.Context, event *EvolutionEventModel) error {
	return r.db.WithContext(ctx).Create(event).Error
}

// ListByAgentID returns the most recent events for an agent, up to limit.
func (r *EventRepo) ListByAgentID(ctx context.Context, agentID string, limit int) ([]EvolutionEventModel, error) {
	if limit <= 0 {
		limit = 20
	}
	var events []EvolutionEventModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ?", agentID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error
	return events, err
}
