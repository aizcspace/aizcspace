// Package repository provides GORM-backed persistence for the evolution module.
// Repository types mirror the evolution domain models using identical JSON tags
// so they can be bridged via JSON marshaling in the wiring layer (module.go).
package repository

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ─── local model (mirrors evolution.Gene) ────────────────────────────────────

// GeneConstraintsModel mirrors evolution.GeneConstraints for GORM serialization.
type GeneConstraintsModel struct {
	MaxTokensPerMutation int      `json:"max_tokens_per_mutation"`
	RequireTests         bool     `json:"require_tests"`
	ForbiddenPatterns    []string `json:"forbidden_patterns"`
	EnvFingerprint       string   `json:"env_fingerprint,omitempty"`
	CooldownSeconds      int      `json:"cooldown_seconds"`
}

// GeneModel is the GORM model for the evolution_genes table.
// It intentionally does not import the parent evolution package to avoid import cycles.
type GeneModel struct {
	ID              string               `json:"id" gorm:"primaryKey;type:uuid"`
	Type            string               `json:"type" gorm:"default:Gene"`
	Category        string               `json:"category" gorm:"not null"`
	UserID          string               `json:"user_id" gorm:"index"`
	Name            string               `json:"name" gorm:"not null"`
	Description     string               `json:"description"`
	SignalsMatch    []string             `json:"signals_match" gorm:"serializer:json"`
	Strategy        []string             `json:"strategy" gorm:"serializer:json"`
	Constraints     GeneConstraintsModel `json:"constraints" gorm:"serializer:json"`
	Validation      []string             `json:"validation" gorm:"serializer:json"`
	EpigeneticMarks []string             `json:"epigenetic_marks" gorm:"serializer:json"`
	AssetID         string               `json:"asset_id,omitempty"`
	SuccessRate     float64              `json:"success_rate" gorm:"default:0"`
	UsageCount      int                  `json:"usage_count" gorm:"default:0"`
	Version         int                  `json:"version" gorm:"default:1"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// TableName sets the GORM table name.
func (GeneModel) TableName() string { return "evolution_genes" }

// ─── GeneRepository interface (domain, re-declared locally) ──────────────────

// GeneRepo implements a gene repository backed by PostgreSQL via GORM.
// It exposes methods that accept/return GeneModel (no import of parent package).
type GeneRepo struct {
	db *gorm.DB
}

// NewGeneRepo creates a new GeneRepo and runs AutoMigrate.
func NewGeneRepo(db *gorm.DB) (*GeneRepo, error) {
	if err := db.AutoMigrate(&GeneModel{}); err != nil {
		return nil, err
	}
	return &GeneRepo{db: db}, nil
}

// ListByUserID returns user-private genes union public genes.
func (r *GeneRepo) ListByUserID(ctx context.Context, userID string) ([]GeneModel, error) {
	var genes []GeneModel
	err := r.db.WithContext(ctx).
		Where("user_id = ? OR user_id = '' OR user_id IS NULL", userID).
		Order("created_at DESC").
		Find(&genes).Error
	return genes, err
}

// GetByID returns a single gene by primary key.
func (r *GeneRepo) GetByID(ctx context.Context, id string) (*GeneModel, error) {
	var gene GeneModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&gene).Error
	if err != nil {
		return nil, err
	}
	return &gene, nil
}

// Save upserts a gene record.
func (r *GeneRepo) Save(ctx context.Context, gene *GeneModel) error {
	gene.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(gene).Error
}

// IncrementUsage atomically increments the usage_count for a gene.
func (r *GeneRepo) IncrementUsage(ctx context.Context, geneID string) error {
	return r.db.WithContext(ctx).
		Model(&GeneModel{}).
		Where("id = ?", geneID).
		Updates(map[string]interface{}{
			"usage_count": gorm.Expr("usage_count + 1"),
			"updated_at":  time.Now(),
		}).Error
}

// UpdateSuccessRate updates the success_rate field for a gene.
func (r *GeneRepo) UpdateSuccessRate(ctx context.Context, geneID string, rate float64) error {
	return r.db.WithContext(ctx).
		Model(&GeneModel{}).
		Where("id = ?", geneID).
		Updates(map[string]interface{}{
			"success_rate": rate,
			"updated_at":   time.Now(),
		}).Error
}

// ListAppliedRecently returns gene IDs that were applied for agentID within withinSec seconds.
func (r *GeneRepo) ListAppliedRecently(ctx context.Context, agentID, _ string, withinSec int) ([]string, error) {
	since := time.Now().Add(-time.Duration(withinSec) * time.Second)
	var geneIDs []string
	err := r.db.WithContext(ctx).
		Table("evolution_mutations").
		Select("DISTINCT gene_id").
		Where("agent_id = ? AND created_at >= ?", agentID, since).
		Pluck("gene_id", &geneIDs).Error
	return geneIDs, err
}

// Convert marshals src to JSON then unmarshals into dst.
// Useful for bridging GeneModel ↔ evolution.Gene in the wiring layer.
func Convert(src, dst interface{}) error {
	b, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}
