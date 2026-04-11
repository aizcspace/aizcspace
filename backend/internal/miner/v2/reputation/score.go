// Package reputation provides reputation scoring for miner v2
package reputation

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ScoreManager manages reputation scores
type ScoreManager struct {
	db     *gorm.DB
	config *ScoreConfig

	mu     sync.RWMutex
	scores map[string]*ReputationScore // minerID -> score
}

// ScoreConfig holds score configuration
type ScoreConfig struct {
	InitialScore        float64
	MinScore            float64
	MaxScore            float64
	DecayFactor         float64
	UpdateInterval      time.Duration
	UptimeWeight        float64
	SuccessRateWeight   float64
	LatencyWeight       float64
	RatingWeight        float64
}

// DefaultScoreConfig returns default score configuration
func DefaultScoreConfig() *ScoreConfig {
	return &ScoreConfig{
		InitialScore:       50.0,
		MinScore:           0.0,
		MaxScore:           100.0,
		DecayFactor:        0.99,
		UpdateInterval:     time.Hour,
		UptimeWeight:       0.30,
		SuccessRateWeight:  0.30,
		LatencyWeight:      0.20,
		RatingWeight:       0.20,
	}
}

// ReputationScore represents a miner's reputation score
type ReputationScore struct {
	MinerID       string    `json:"miner_id" gorm:"primaryKey"`
	Score         float64   `json:"score"`          // 0-100
	Uptime        float64   `json:"uptime"`         // 0-1 (percentage)
	SuccessRate   float64   `json:"success_rate"`   // 0-1
	AvgLatency    int64     `json:"avg_latency"`    // ms
	TotalCalls    int64     `json:"total_calls"`
	Rating        float64   `json:"rating"`         // 1-5
	ReviewCount   int       `json:"review_count"`
	LastUpdated   time.Time `json:"last_updated"`
	CreatedAt     time.Time `json:"created_at"`
}

// NewScoreManager creates a new score manager
func NewScoreManager(db *gorm.DB, config *ScoreConfig) (*ScoreManager, error) {
	if config == nil {
		config = DefaultScoreConfig()
	}

	sm := &ScoreManager{
		db:     db,
		config: config,
		scores: make(map[string]*ReputationScore),
	}

	// Load existing scores
	if err := sm.loadScores(); err != nil {
		return nil, err
	}

	return sm, nil
}

// GetScore returns the reputation score for a miner
func (sm *ScoreManager) GetScore(minerID string) (*ReputationScore, error) {
	sm.mu.RLock()
	score, ok := sm.scores[minerID]
	sm.mu.RUnlock()

	if !ok {
		// Create new score
		score = &ReputationScore{
			MinerID:     minerID,
			Score:       sm.config.InitialScore,
			Uptime:      1.0,
			SuccessRate: 1.0,
			Rating:      3.0,
			LastUpdated: time.Now(),
			CreatedAt:   time.Now(),
		}

		if err := sm.db.Create(score).Error; err != nil {
			return nil, err
		}

		sm.mu.Lock()
		sm.scores[minerID] = score
		sm.mu.Unlock()
	}

	return score, nil
}

// UpdateScore updates the reputation score
func (sm *ScoreManager) UpdateScore(minerID string, updates map[string]interface{}) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	score, ok := sm.scores[minerID]
	if !ok {
		return errors.New("score not found")
	}

	// Apply updates
	if uptime, ok := updates["uptime"].(float64); ok {
		score.Uptime = uptime
	}
	if successRate, ok := updates["success_rate"].(float64); ok {
		score.SuccessRate = successRate
	}
	if latency, ok := updates["avg_latency"].(int64); ok {
		score.AvgLatency = latency
	}
	if totalCalls, ok := updates["total_calls"].(int64); ok {
		score.TotalCalls = totalCalls
	}
	if rating, ok := updates["rating"].(float64); ok {
		score.Rating = rating
	}
	if reviewCount, ok := updates["review_count"].(int); ok {
		score.ReviewCount = reviewCount
	}

	// Recalculate score
	score.Score = sm.calculateScore(score)
	score.LastUpdated = time.Now()

	// Save to database
	return sm.db.Model(&ReputationScore{}).Where("miner_id = ?", minerID).Updates(map[string]interface{}{
		"score":        score.Score,
		"uptime":       score.Uptime,
		"success_rate": score.SuccessRate,
		"avg_latency":  score.AvgLatency,
		"total_calls":  score.TotalCalls,
		"rating":       score.Rating,
		"review_count": score.ReviewCount,
		"last_updated": score.LastUpdated,
	}).Error
}

// calculateScore calculates the reputation score
func (sm *ScoreManager) calculateScore(score *ReputationScore) float64 {
	// Uptime score (30%)
	uptimeScore := score.Uptime * 100.0

	// Success rate score (30%)
	successScore := score.SuccessRate * 100.0

	// Latency score (20%) - lower is better
	latencyScore := math.Max(0, 100.0*(1.0-float64(score.AvgLatency)/1000.0))

	// Rating score (20%) - convert 1-5 to 0-100
	ratingScore := (score.Rating / 5.0) * 100.0

	// Weighted sum
	finalScore := uptimeScore*sm.config.UptimeWeight +
		successScore*sm.config.SuccessRateWeight +
		latencyScore*sm.config.LatencyWeight +
		ratingScore*sm.config.RatingWeight

	// Clamp to min/max
	if finalScore < sm.config.MinScore {
		finalScore = sm.config.MinScore
	}
	if finalScore > sm.config.MaxScore {
		finalScore = sm.config.MaxScore
	}

	return finalScore
}

// RecordUptime records uptime for a miner
func (sm *ScoreManager) RecordUptime(minerID string, uptime float64) error {
	return sm.UpdateScore(minerID, map[string]interface{}{
		"uptime": uptime,
	})
}

// RecordSuccess records a successful request
func (sm *ScoreManager) RecordSuccess(minerID string, latency int64) error {
	score, err := sm.GetScore(minerID)
	if err != nil {
		return err
	}

	totalCalls := score.TotalCalls + 1
	successRate := (score.SuccessRate*float64(score.TotalCalls) + 1.0) / float64(totalCalls)
	avgLatency := (score.AvgLatency*score.TotalCalls + latency) / totalCalls

	return sm.UpdateScore(minerID, map[string]interface{}{
		"success_rate": successRate,
		"avg_latency":  avgLatency,
		"total_calls":  totalCalls,
	})
}

// RecordFailure records a failed request
func (sm *ScoreManager) RecordFailure(minerID string) error {
	score, err := sm.GetScore(minerID)
	if err != nil {
		return err
	}

	totalCalls := score.TotalCalls + 1
	successRate := (score.SuccessRate * float64(score.TotalCalls)) / float64(totalCalls)

	return sm.UpdateScore(minerID, map[string]interface{}{
		"success_rate": successRate,
		"total_calls":  totalCalls,
	})
}

// UpdateRating updates the rating for a miner
func (sm *ScoreManager) UpdateRating(minerID string, newRating float64, reviewCount int) error {
	return sm.UpdateScore(minerID, map[string]interface{}{
		"rating":       newRating,
		"review_count": reviewCount,
	})
}

// GetTopMiners returns top miners by reputation score
func (sm *ScoreManager) GetTopMiners(limit int) ([]*ReputationScore, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var scores []*ReputationScore
	err := sm.db.Order("score DESC").Limit(limit).Find(&scores).Error
	if err != nil {
		return nil, err
	}

	return scores, nil
}

// GetMinersByScoreRange returns miners within a score range
func (sm *ScoreManager) GetMinersByScoreRange(minScore, maxScore float64, limit int) ([]*ReputationScore, error) {
	var scores []*ReputationScore
	err := sm.db.Where("score >= ? AND score <= ?", minScore, maxScore).
		Order("score DESC").
		Limit(limit).
		Find(&scores).Error
	if err != nil {
		return nil, err
	}

	return scores, nil
}

// DecayScores applies decay to all scores
func (sm *ScoreManager) DecayScores() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	for _, score := range sm.scores {
		// Apply decay
		score.Score = score.Score * sm.config.DecayFactor
		if score.Score < sm.config.MinScore {
			score.Score = sm.config.MinScore
		}
		score.LastUpdated = time.Now()

		// Save to database
		sm.db.Model(&ReputationScore{}).Where("miner_id = ?", score.MinerID).Update("score", score.Score)
	}

	return nil
}

// loadScores loads scores from database
func (sm *ScoreManager) loadScores() error {
	var scores []ReputationScore
	if err := sm.db.Find(&scores).Error; err != nil {
		return err
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	for i := range scores {
		sm.scores[scores[i].MinerID] = &scores[i]
	}

	return nil
}

// ScoreStats represents score statistics
type ScoreStats struct {
	TotalMiners     int64   `json:"total_miners"`
	AvgScore        float64 `json:"avg_score"`
	MedianScore     float64 `json:"median_score"`
	MinScore        float64 `json:"min_score"`
	MaxScore        float64 `json:"max_score"`
	HighReputation  int64   `json:"high_reputation"` // Score >= 80
}

// GetScoreStats returns score statistics
func (sm *ScoreManager) GetScoreStats() (*ScoreStats, error) {
	stats := &ScoreStats{}

	// Total miners
	sm.db.Model(&ReputationScore{}).Count(&stats.TotalMiners)

	// Average score
	sm.db.Model(&ReputationScore{}).Select("COALESCE(AVG(score), 0)").Scan(&stats.AvgScore)

	// Min/Max score
	sm.db.Model(&ReputationScore{}).Select("COALESCE(MIN(score), 0)").Scan(&stats.MinScore)
	sm.db.Model(&ReputationScore{}).Select("COALESCE(MAX(score), 0)").Scan(&stats.MaxScore)

	// High reputation count
	sm.db.Model(&ReputationScore{}).Where("score >= ?", 80).Count(&stats.HighReputation)

	return stats, nil
}

// generateScoreID generates a unique score ID
func generateScoreID() string {
	return fmt.Sprintf("score-%d-%s", time.Now().Unix(), randomHex(8))
}


