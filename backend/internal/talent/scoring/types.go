// Package scoring provides talent scoring and rating functionality
package scoring

import (
	"time"
)

// ScoreDimension represents a scoring dimension
type ScoreDimension string

const (
	DimensionSkill      ScoreDimension = "skill"      // Technical skills
	DimensionDelivery   ScoreDimension = "delivery"   // On-time delivery
	DimensionCommunication ScoreDimension = "communication" // Communication
	DimensionQuality    ScoreDimension = "quality"    // Work quality
	DimensionProfessionalism ScoreDimension = "professionalism" // Professionalism
)

// BadgeLevel represents the level of a badge
type BadgeLevel string

const (
	BadgeLevelBronze  BadgeLevel = "bronze"
	BadgeLevelSilver  BadgeLevel = "silver"
	BadgeLevelGold    BadgeLevel = "gold"
	BadgeLevelPlatinum BadgeLevel = "platinum"
	BadgeLevelDiamond BadgeLevel = "diamond"
)

// TalentScore represents a talent's multi-dimensional score
type TalentScore struct {
	ID       string `json:"id" gorm:"primaryKey"`
	TalentID string `json:"talent_id" gorm:"uniqueIndex;not null"`

	// Individual dimension scores (0-100)
	SkillScore           float64 `json:"skill_score" gorm:"default:50"`
	DeliveryScore        float64 `json:"delivery_score" gorm:"default:50"`
	CommunicationScore   float64 `json:"communication_score" gorm:"default:50"`
	QualityScore         float64 `json:"quality_score" gorm:"default:50"`
	ProfessionalismScore float64 `json:"professionalism_score" gorm:"default:50"`

	// Weighted overall score (0-100)
	OverallScore float64 `json:"overall_score" gorm:"default:50"`

	// Statistics
	TotalReviews    int `json:"total_reviews" gorm:"default:0"`
	CompletedProjects int `json:"completed_projects" gorm:"default:0"`

	// Level
	CurrentLevel BadgeLevel `json:"current_level" gorm:"default:'bronze'"`
	LevelProgress float64   `json:"level_progress" gorm:"default:0"` // 0-100 progress to next level

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for TalentScore
func (TalentScore) TableName() string {
	return "talent_scores"
}

// CalculateOverallScore calculates the overall score based on weighted dimensions
func (ts *TalentScore) CalculateOverallScore(weights ScoreWeights) float64 {
	if weights.Total() == 0 {
		weights = DefaultScoreWeights()
	}

	overall := ts.SkillScore*weights.Skill +
		ts.DeliveryScore*weights.Delivery +
		ts.CommunicationScore*weights.Communication +
		ts.QualityScore*weights.Quality +
		ts.ProfessionalismScore*weights.Professionalism

	ts.OverallScore = overall
	return overall
}

// UpdateLevel updates the talent's level based on overall score
func (ts *TalentScore) UpdateLevel() {
	switch {
	case ts.OverallScore >= 95:
		ts.CurrentLevel = BadgeLevelDiamond
		ts.LevelProgress = 100
	case ts.OverallScore >= 85:
		ts.CurrentLevel = BadgeLevelPlatinum
		ts.LevelProgress = (ts.OverallScore - 85) / 10 * 100
	case ts.OverallScore >= 75:
		ts.CurrentLevel = BadgeLevelGold
		ts.LevelProgress = (ts.OverallScore - 75) / 10 * 100
	case ts.OverallScore >= 65:
		ts.CurrentLevel = BadgeLevelSilver
		ts.LevelProgress = (ts.OverallScore - 65) / 10 * 100
	default:
		ts.CurrentLevel = BadgeLevelBronze
		ts.LevelProgress = ts.OverallScore / 65 * 100
	}
}

// ScoreWeights represents the weights for each scoring dimension
type ScoreWeights struct {
	Skill           float64 `json:"skill"`
	Delivery        float64 `json:"delivery"`
	Communication   float64 `json:"communication"`
	Quality         float64 `json:"quality"`
	Professionalism float64 `json:"professionalism"`
}

// DefaultScoreWeights returns the default score weights
func DefaultScoreWeights() ScoreWeights {
	return ScoreWeights{
		Skill:           0.25,
		Delivery:        0.20,
		Communication:   0.20,
		Quality:         0.25,
		Professionalism: 0.10,
	}
}

// Total returns the total weight (should be 1.0)
func (sw ScoreWeights) Total() float64 {
	return sw.Skill + sw.Delivery + sw.Communication + sw.Quality + sw.Professionalism
}

// Review represents a review/rating given to a talent
type Review struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	TalentID    string    `json:"talent_id" gorm:"index;not null"`
	ReviewerID  string    `json:"reviewer_id" gorm:"index;not null"`
	ProjectID   string    `json:"project_id" gorm:"index"`
	ContractID  string    `json:"contract_id" gorm:"index"`

	// Dimension scores (1-5)
	SkillScore           int    `json:"skill_score"`
	DeliveryScore        int    `json:"delivery_score"`
	CommunicationScore   int    `json:"communication_score"`
	QualityScore         int    `json:"quality_score"`
	ProfessionalismScore int    `json:"professionalism_score"`
	OverallScore         int    `json:"overall_score"`

	// Review content
	Title   string `json:"title"`
	Content string `json:"content" gorm:"type:text"`

	// Verification
	IsVerified     bool `json:"is_verified" gorm:"default:false"` // Verified by platform
	IsAnonymous    bool `json:"is_anonymous" gorm:"default:false"`

	// Response from talent
	Response       string     `json:"response,omitempty" gorm:"type:text"`
	RespondedAt    *time.Time `json:"responded_at,omitempty"`

	// Moderation
	Status         string    `json:"status" gorm:"default:'active'"` // active, hidden, flagged
	FlagReason     string    `json:"flag_reason,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Review
func (Review) TableName() string {
	return "talent_reviews"
}

// GetDimensionScores returns all dimension scores as a map
func (r *Review) GetDimensionScores() map[ScoreDimension]int {
	return map[ScoreDimension]int{
		DimensionSkill:           r.SkillScore,
		DimensionDelivery:        r.DeliveryScore,
		DimensionCommunication:   r.CommunicationScore,
		DimensionQuality:         r.QualityScore,
		DimensionProfessionalism: r.ProfessionalismScore,
	}
}

// Badge represents a badge/achievement earned by a talent
type Badge struct {
	ID          string     `json:"id" gorm:"primaryKey"`
	TalentID    string     `json:"talent_id" gorm:"index;not null"`
	Type        string     `json:"type" gorm:"not null"` // skill, delivery, quality, etc.
	Level       BadgeLevel `json:"level" gorm:"not null"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	IconURL     string     `json:"icon_url"`
	EarnedAt    time.Time  `json:"earned_at"`
}

// TableName returns the table name for Badge
func (Badge) TableName() string {
	return "talent_badges"
}

// ScoreHistory represents the history of score changes
type ScoreHistory struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	TalentID   string    `json:"talent_id" gorm:"index;not null"`
	ReviewID   string    `json:"review_id" gorm:"index"`

	// Previous scores
	PrevOverallScore float64 `json:"prev_overall_score"`
	NewOverallScore  float64 `json:"new_overall_score"`

	// Dimension changes
	SkillChange           float64 `json:"skill_change"`
	DeliveryChange        float64 `json:"delivery_change"`
	CommunicationChange   float64 `json:"communication_change"`
	QualityChange         float64 `json:"quality_change"`
	ProfessionalismChange float64 `json:"professionalism_change"`

	// Reason
	Reason string `json:"reason"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for ScoreHistory
func (ScoreHistory) TableName() string {
	return "talent_score_history"
}

// ScoreTrend represents a trend in scoring over time
type ScoreTrend struct {
	Period    string  `json:"period"` // weekly, monthly, quarterly
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	AvgScore  float64 `json:"avg_score"`
	Reviews   int     `json:"reviews"`
	Change    float64 `json:"change"` // Change from previous period
}

// TalentRanking represents a talent's ranking in different categories
type TalentRanking struct {
	TalentID string `json:"talent_id"`

	// Overall rankings
	GlobalRank      int `json:"global_rank"`
	CategoryRank    int `json:"category_rank"`
	SkillRank       int `json:"skill_rank"`

	// Percentiles
	GlobalPercentile      float64 `json:"global_percentile"`
	CategoryPercentile    float64 `json:"category_percentile"`
}
