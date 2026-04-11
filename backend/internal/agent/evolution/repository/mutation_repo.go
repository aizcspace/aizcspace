package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// MutationModel mirrors evolution.Mutation for GORM persistence.
type MutationModel struct {
	ID             string     `json:"id" gorm:"primaryKey;type:uuid"`
	Category       string     `json:"category" gorm:"not null"`
	TriggerSignals []string   `json:"trigger_signals" gorm:"serializer:json"`
	GeneID         string     `json:"gene_id" gorm:"index"`
	GeneName       string     `json:"gene_name"`
	Prompt         string     `json:"prompt" gorm:"type:text"`
	Status         string     `json:"status" gorm:"default:pending"`
	EventID        string     `json:"event_id" gorm:"index"`
	AgentID        string     `json:"agent_id" gorm:"index"`
	UserID         string     `json:"user_id" gorm:"index"`
	CreatedAt      time.Time  `json:"created_at"`
	ExecutedAt     *time.Time `json:"executed_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

// TableName sets the GORM table name.
func (MutationModel) TableName() string { return "evolution_mutations" }

// MutationRepo implements persistence for evolution mutations.
type MutationRepo struct {
	db *gorm.DB
}

// NewMutationRepo creates a new MutationRepo and runs AutoMigrate.
func NewMutationRepo(db *gorm.DB) (*MutationRepo, error) {
	if err := db.AutoMigrate(&MutationModel{}); err != nil {
		return nil, err
	}
	return &MutationRepo{db: db}, nil
}

// Save persists a new mutation record.
func (r *MutationRepo) Save(ctx context.Context, mutation *MutationModel) error {
	return r.db.WithContext(ctx).Create(mutation).Error
}

// GetByID retrieves a mutation by primary key.
func (r *MutationRepo) GetByID(ctx context.Context, id string) (*MutationModel, error) {
	var mutation MutationModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&mutation).Error
	if err != nil {
		return nil, err
	}
	return &mutation, nil
}

// UpdateStatus sets the status field of a mutation.
func (r *MutationRepo) UpdateStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).
		Model(&MutationModel{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// ListByAgentID returns the most recent mutations for an agent, up to limit.
func (r *MutationRepo) ListByAgentID(ctx context.Context, agentID string, limit int) ([]MutationModel, error) {
	if limit <= 0 {
		limit = 20
	}
	var mutations []MutationModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ?", agentID).
		Order("created_at DESC").
		Limit(limit).
		Find(&mutations).Error
	return mutations, err
}
