// Package reputation provides rating functionality for miner v2
package reputation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// RatingManager manages ratings
type RatingManager struct {
	db *gorm.DB
}

// NewRatingManager creates a new rating manager
func NewRatingManager(db *gorm.DB) *RatingManager {
	return &RatingManager{db: db}
}

// Rating represents a rating given by a user
type Rating struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	MinerID     string    `json:"miner_id" gorm:"index;not null"`
	UserID      string    `json:"user_id" gorm:"index;not null"`
	Score       float64   `json:"score" gorm:"not null"` // 1-5
	Comment     string    `json:"comment"`
	Tags        []string  `json:"tags" gorm:"type:jsonb"`
	Helpful     int       `json:"helpful" gorm:"default:0"`
	Reported    bool      `json:"reported" gorm:"default:false"`
	ReportReason string   `json:"report_reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RatingSummary represents a summary of ratings for a miner
type RatingSummary struct {
	MinerID        string `json:"miner_id"`
	AverageScore   float64 `json:"average_score"`
	TotalRatings   int64   `json:"total_ratings"`
	FiveStarCount  int64   `json:"five_star_count"`
	FourStarCount  int64   `json:"four_star_count"`
	ThreeStarCount int64   `json:"three_star_count"`
	TwoStarCount   int64   `json:"two_star_count"`
	OneStarCount   int64   `json:"one_star_count"`
}

// CreateRating creates a new rating
func (rm *RatingManager) CreateRating(minerID, userID string, score float64, comment string, tags []string) (*Rating, error) {
	// Validate score
	if score < 1 || score > 5 {
		return nil, errors.New("score must be between 1 and 5")
	}

	// Check if user has already rated this miner
	var existing Rating
	err := rm.db.Where("miner_id = ? AND user_id = ?", minerID, userID).First(&existing).Error
	if err == nil {
		return nil, errors.New("user has already rated this miner")
	}

	rating := &Rating{
		ID:        generateRatingID(),
		MinerID:   minerID,
		UserID:    userID,
		Score:     score,
		Comment:   comment,
		Tags:      tags,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := rm.db.Create(rating).Error; err != nil {
		return nil, err
	}

	return rating, nil
}

// UpdateRating updates an existing rating
func (rm *RatingManager) UpdateRating(ratingID string, score float64, comment string, tags []string) error {
	if score < 1 || score > 5 {
		return errors.New("score must be between 1 and 5")
	}

	updates := map[string]interface{}{
		"score":      score,
		"comment":    comment,
		"tags":       tags,
		"updated_at": time.Now(),
	}

	return rm.db.Model(&Rating{}).Where("id = ?", ratingID).Updates(updates).Error
}

// DeleteRating deletes a rating
func (rm *RatingManager) DeleteRating(ratingID string) error {
	return rm.db.Delete(&Rating{}, "id = ?", ratingID).Error
}

// GetRating returns a rating by ID
func (rm *RatingManager) GetRating(ratingID string) (*Rating, error) {
	var rating Rating
	if err := rm.db.Where("id = ?", ratingID).First(&rating).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("rating not found")
		}
		return nil, err
	}
	return &rating, nil
}

// GetRatingsByMiner returns all ratings for a miner
func (rm *RatingManager) GetRatingsByMiner(minerID string, limit, offset int) ([]Rating, error) {
	var ratings []Rating
	err := rm.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&ratings).Error
	if err != nil {
		return nil, err
	}
	return ratings, nil
}

// GetRatingsByUser returns all ratings by a user
func (rm *RatingManager) GetRatingsByUser(userID string, limit int) ([]Rating, error) {
	var ratings []Rating
	err := rm.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&ratings).Error
	if err != nil {
		return nil, err
	}
	return ratings, nil
}

// GetRatingSummary returns a summary of ratings for a miner
func (rm *RatingManager) GetRatingSummary(minerID string) (*RatingSummary, error) {
	summary := &RatingSummary{MinerID: minerID}

	// Get average score and total count
	var result struct {
		AvgScore float64
		Count    int
	}
	err := rm.db.Model(&Rating{}).
		Where("miner_id = ?", minerID).
		Select("COALESCE(AVG(score), 0) as avg_score, COUNT(*) as count").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	summary.AverageScore = result.AvgScore
	summary.TotalRatings = int64(result.Count)

	// Get star distribution
	rm.db.Model(&Rating{}).
		Where("miner_id = ? AND score >= 4.5", minerID).
		Count(&summary.FiveStarCount)

	rm.db.Model(&Rating{}).
		Where("miner_id = ? AND score >= 3.5 AND score < 4.5", minerID).
		Count(&summary.FourStarCount)

	rm.db.Model(&Rating{}).
		Where("miner_id = ? AND score >= 2.5 AND score < 3.5", minerID).
		Count(&summary.ThreeStarCount)

	rm.db.Model(&Rating{}).
		Where("miner_id = ? AND score >= 1.5 AND score < 2.5", minerID).
		Count(&summary.TwoStarCount)

	rm.db.Model(&Rating{}).
		Where("miner_id = ? AND score < 1.5", minerID).
		Count(&summary.OneStarCount)

	return summary, nil
}

// MarkHelpful marks a rating as helpful
func (rm *RatingManager) MarkHelpful(ratingID string) error {
	return rm.db.Model(&Rating{}).Where("id = ?", ratingID).
		Update("helpful", gorm.Expr("helpful + 1")).Error
}

// ReportRating reports a rating
func (rm *RatingManager) ReportRating(ratingID, reason string) error {
	return rm.db.Model(&Rating{}).Where("id = ?", ratingID).Updates(map[string]interface{}{
		"reported":      true,
		"report_reason": reason,
	}).Error
}

// GetReportedRatings returns reported ratings
func (rm *RatingManager) GetReportedRatings(limit int) ([]Rating, error) {
	var ratings []Rating
	err := rm.db.Where("reported = ?", true).
		Order("created_at DESC").
		Limit(limit).
		Find(&ratings).Error
	if err != nil {
		return nil, err
	}
	return ratings, nil
}

// ClearReport clears the report status of a rating
func (rm *RatingManager) ClearReport(ratingID string) error {
	return rm.db.Model(&Rating{}).Where("id = ?", ratingID).Updates(map[string]interface{}{
		"reported":       false,
		"report_reason":  "",
	}).Error
}

// RatingFilter represents filters for ratings
type RatingFilter struct {
	MinScore    float64
	MaxScore    float64
	HasComment  bool
	Tags        []string
	StartDate   time.Time
	EndDate     time.Time
}

// FilterRatings filters ratings based on criteria
func (rm *RatingManager) FilterRatings(minerID string, filter *RatingFilter, limit, offset int) ([]Rating, error) {
	query := rm.db.Where("miner_id = ?", minerID)

	if filter.MinScore > 0 {
		query = query.Where("score >= ?", filter.MinScore)
	}
	if filter.MaxScore > 0 {
		query = query.Where("score <= ?", filter.MaxScore)
	}
	if filter.HasComment {
		query = query.Where("comment != ?", "")
	}
	if !filter.StartDate.IsZero() {
		query = query.Where("created_at >= ?", filter.StartDate)
	}
	if !filter.EndDate.IsZero() {
		query = query.Where("created_at <= ?", filter.EndDate)
	}

	var ratings []Rating
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&ratings).Error
	if err != nil {
		return nil, err
	}

	return ratings, nil
}

// generateRatingID generates a unique rating ID
func generateRatingID() string {
	return fmt.Sprintf("rating-%d-%s", time.Now().Unix(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
