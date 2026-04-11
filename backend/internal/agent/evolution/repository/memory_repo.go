package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// MemoryNodeModel mirrors evolution.MemoryNode for GORM persistence.
type MemoryNodeModel struct {
	ID             string    `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID        string    `json:"agent_id" gorm:"index;not null"`
	UserID         string    `json:"user_id" gorm:"index;not null"`
	SignalSummary  string    `json:"signal_summary"`
	GeneID         string    `json:"gene_id"`
	Category       string    `json:"category"`
	Outcome        string    `json:"outcome"`
	ScoreDelta     float64   `json:"score_delta"`
	DetailsJSON    string    `json:"details_json" gorm:"type:text"`
	EnvFingerprint string    `json:"env_fingerprint"`
	EmbeddingJSON  string    `json:"embedding_json" gorm:"type:text"`
	Weight         float64   `json:"weight" gorm:"default:1.0"`
	CreatedAt      time.Time `json:"created_at"`
}

// TableName sets the GORM table name.
func (MemoryNodeModel) TableName() string { return "evolution_memory_nodes" }

// MemoryRepo implements persistence for memory graph nodes.
type MemoryRepo struct {
	db *gorm.DB
}

// NewMemoryRepo creates a new MemoryRepo and runs AutoMigrate.
func NewMemoryRepo(db *gorm.DB) (*MemoryRepo, error) {
	if err := db.AutoMigrate(&MemoryNodeModel{}); err != nil {
		return nil, err
	}
	return &MemoryRepo{db: db}, nil
}

// Save persists a new memory node.
func (r *MemoryRepo) Save(ctx context.Context, node *MemoryNodeModel) error {
	return r.db.WithContext(ctx).Create(node).Error
}

// ListByAgent returns all memory nodes for an agent ordered by weight desc.
func (r *MemoryRepo) ListByAgent(ctx context.Context, agentID, userID string) ([]MemoryNodeModel, error) {
	var nodes []MemoryNodeModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ? AND user_id = ?", agentID, userID).
		Order("weight DESC, created_at DESC").
		Find(&nodes).Error
	return nodes, err
}

// DeleteByID deletes a single memory node by primary key.
func (r *MemoryRepo) DeleteByID(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Delete(&MemoryNodeModel{}, "id = ?", id).Error
}

// UpdateWeight updates the weight of a memory node.
func (r *MemoryRepo) UpdateWeight(ctx context.Context, id string, weight float64) error {
	return r.db.WithContext(ctx).
		Model(&MemoryNodeModel{}).
		Where("id = ?", id).
		Update("weight", weight).Error
}
