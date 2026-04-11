package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// CapsuleModel mirrors evolution.Capsule for GORM persistence.
type CapsuleModel struct {
	ID                 string                 `json:"id" gorm:"primaryKey;type:uuid"`
	SourceGeneID       string                 `json:"source_gene_id"`
	SourceEventID      string                 `json:"source_event_id"`
	UserID             string                 `json:"user_id" gorm:"index"`
	AgentID            string                 `json:"agent_id" gorm:"index"`
	Name               string                 `json:"name" gorm:"not null"`
	Description        string                 `json:"description"`
	Category           string                 `json:"category"`
	GeneSnapshot       GeneModel              `json:"gene_snapshot" gorm:"serializer:json"`
	ValidationEvidence map[string]interface{} `json:"validation_evidence" gorm:"serializer:json"`
	IsPublic           bool                   `json:"is_public" gorm:"default:false"`
	HubAssetID         string                 `json:"hub_asset_id,omitempty"`
	Downloads          int                    `json:"downloads" gorm:"default:0"`
	ApplyCount         int                    `json:"apply_count" gorm:"default:0"`
	SuccessRate        float64                `json:"success_rate" gorm:"default:0"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

// TableName sets the GORM table name.
func (CapsuleModel) TableName() string { return "evolution_capsules" }

// CapsuleRepo implements persistence for evolution capsules.
type CapsuleRepo struct {
	db *gorm.DB
}

// NewCapsuleRepo creates a new CapsuleRepo and runs AutoMigrate.
func NewCapsuleRepo(db *gorm.DB) (*CapsuleRepo, error) {
	if err := db.AutoMigrate(&CapsuleModel{}); err != nil {
		return nil, err
	}
	return &CapsuleRepo{db: db}, nil
}

// Save persists a new capsule.
func (r *CapsuleRepo) Save(ctx context.Context, capsule *CapsuleModel) error {
	return r.db.WithContext(ctx).Create(capsule).Error
}

// GetByID returns a capsule by primary key.
func (r *CapsuleRepo) GetByID(ctx context.Context, id string) (*CapsuleModel, error) {
	var capsule CapsuleModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&capsule).Error
	if err != nil {
		return nil, err
	}
	return &capsule, nil
}

// ListByUserID returns all capsules owned by the given user, newest first.
func (r *CapsuleRepo) ListByUserID(ctx context.Context, userID string) ([]CapsuleModel, error) {
	var capsules []CapsuleModel
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&capsules).Error
	return capsules, err
}

// UpdateHubAssetID records the Hub asset ID after publishing and marks the capsule public.
func (r *CapsuleRepo) UpdateHubAssetID(ctx context.Context, id, hubAssetID string) error {
	return r.db.WithContext(ctx).
		Model(&CapsuleModel{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"hub_asset_id": hubAssetID,
			"is_public":    true,
			"updated_at":   time.Now(),
		}).Error
}

// IncrementApply increments apply_count and updates success_rate via EMA.
func (r *CapsuleRepo) IncrementApply(ctx context.Context, id string, success bool) error {
	updates := map[string]interface{}{
		"apply_count": gorm.Expr("apply_count + 1"),
		"updated_at":  time.Now(),
	}
	if success {
		updates["success_rate"] = gorm.Expr("success_rate * 0.9 + 0.1")
	} else {
		updates["success_rate"] = gorm.Expr("success_rate * 0.9")
	}
	return r.db.WithContext(ctx).
		Model(&CapsuleModel{}).
		Where("id = ?", id).
		Updates(updates).Error
}
