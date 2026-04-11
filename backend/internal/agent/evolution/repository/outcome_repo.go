package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// SignalModel is a lightweight signal representation for JSON storage.
type SignalModel struct {
	Name      string                 `json:"name"`
	Source    string                 `json:"source"`
	Severity  string                 `json:"severity"`
	RawTag    string                 `json:"raw_tag,omitempty"`
	Payload   map[string]interface{} `json:"payload"`
	Frequency int                    `json:"frequency"`
	AgentID   string                 `json:"agent_id"`
	UserID    string                 `json:"user_id"`
	Timestamp time.Time              `json:"timestamp"`
}

// OutcomeRecordModel mirrors evolution.OutcomeRecord for GORM persistence.
type OutcomeRecordModel struct {
	ID          string        `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID     string        `json:"agent_id" gorm:"index"`
	UserID      string        `json:"user_id" gorm:"index"`
	Signals     []SignalModel `json:"signals" gorm:"serializer:json"`
	GeneID      string        `json:"gene_id"`
	Category    string        `json:"category"`
	MutationID  string        `json:"mutation_id" gorm:"index"`
	ScoreBefore float64       `json:"score_before"`
	ScoreAfter  float64       `json:"score_after"`
	ScoreDelta  float64       `json:"score_delta"`
	Accepted    bool          `json:"accepted"`
	RLReward    float64       `json:"rl_reward"`
	RLPublished bool          `json:"rl_published" gorm:"default:false"`
	CreatedAt   time.Time     `json:"created_at"`
}

// TableName sets the GORM table name.
func (OutcomeRecordModel) TableName() string { return "evolution_outcome_records" }

// OutcomeRepo implements persistence for evolution outcome records.
type OutcomeRepo struct {
	db *gorm.DB
}

// NewOutcomeRepo creates a new OutcomeRepo and runs AutoMigrate.
func NewOutcomeRepo(db *gorm.DB) (*OutcomeRepo, error) {
	if err := db.AutoMigrate(&OutcomeRecordModel{}); err != nil {
		return nil, err
	}
	return &OutcomeRepo{db: db}, nil
}

// Save persists a new outcome record.
func (r *OutcomeRepo) Save(ctx context.Context, record *OutcomeRecordModel) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// ListByAgent returns outcome records for an agent created after since, newest first.
func (r *OutcomeRepo) ListByAgent(ctx context.Context, agentID, userID string, since time.Time) ([]OutcomeRecordModel, error) {
	var records []OutcomeRecordModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ? AND user_id = ? AND created_at >= ?", agentID, userID, since).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}

// MarkRLPublished sets rl_published = true for the given outcome record.
func (r *OutcomeRepo) MarkRLPublished(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&OutcomeRecordModel{}).
		Where("id = ?", id).
		Update("rl_published", true).Error
}
