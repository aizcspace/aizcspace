package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// ReflectionReportModel mirrors evolution.ReflectionReport for GORM persistence.
type ReflectionReportModel struct {
	ID                  string    `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID             string    `json:"agent_id" gorm:"index"`
	UserID              string    `json:"user_id" gorm:"index"`
	PeriodStart         time.Time `json:"period_start"`
	PeriodEnd           time.Time `json:"period_end"`
	TotalMutations      int       `json:"total_mutations"`
	SuccessCount        int       `json:"success_count"`
	FailureCount        int       `json:"failure_count"`
	SuccessRate         float64   `json:"success_rate"`
	AvgScoreDelta       float64   `json:"avg_score_delta"`
	TopSignalTypes      []string  `json:"top_signal_types" gorm:"serializer:json"`
	TopGeneIDs          []string  `json:"top_gene_ids" gorm:"serializer:json"`
	Suggestions         []string  `json:"suggestions" gorm:"serializer:json"`
	RecommendedStrategy string    `json:"recommended_strategy"`
	NextReflectionAt    time.Time `json:"next_reflection_at"`
	CreatedAt           time.Time `json:"created_at"`
}

// TableName sets the GORM table name.
func (ReflectionReportModel) TableName() string { return "evolution_reflection_reports" }

// ReflectionRepo implements persistence for reflection reports.
type ReflectionRepo struct {
	db *gorm.DB
}

// NewReflectionRepo creates a new ReflectionRepo and runs AutoMigrate.
func NewReflectionRepo(db *gorm.DB) (*ReflectionRepo, error) {
	if err := db.AutoMigrate(&ReflectionReportModel{}); err != nil {
		return nil, err
	}
	return &ReflectionRepo{db: db}, nil
}

// Save persists a new reflection report.
func (r *ReflectionRepo) Save(ctx context.Context, report *ReflectionReportModel) error {
	return r.db.WithContext(ctx).Create(report).Error
}

// GetLatest returns the most recent reflection report for an agent.
func (r *ReflectionRepo) GetLatest(ctx context.Context, agentID, userID string) (*ReflectionReportModel, error) {
	var report ReflectionReportModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ? AND user_id = ?", agentID, userID).
		Order("created_at DESC").
		First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

// ListByAgent returns reflection reports for an agent, newest first, up to limit.
func (r *ReflectionRepo) ListByAgent(ctx context.Context, agentID, userID string, limit int) ([]ReflectionReportModel, error) {
	if limit <= 0 {
		limit = 10
	}
	var reports []ReflectionReportModel
	err := r.db.WithContext(ctx).
		Where("agent_id = ? AND user_id = ?", agentID, userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&reports).Error
	return reports, err
}
