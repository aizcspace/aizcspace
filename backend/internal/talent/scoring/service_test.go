package scoring

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var testDBCounter int64

func setupTestDB(t *testing.T) *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:memdb%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Migrate tables
	err = db.AutoMigrate(
		&TalentScore{},
		&Review{},
		&Badge{},
		&ScoreHistory{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func TestTalentScore_CalculateOverallScore(t *testing.T) {
	score := &TalentScore{
		SkillScore:           80,
		DeliveryScore:        70,
		CommunicationScore:   90,
		QualityScore:         85,
		ProfessionalismScore: 75,
	}

	weights := DefaultScoreWeights()
	overall := score.CalculateOverallScore(weights)

	// Expected: 80*0.25 + 70*0.20 + 90*0.20 + 85*0.25 + 75*0.10 = 80.75
	assert.InDelta(t, 80.75, overall, 0.01)
}

func TestTalentScore_UpdateLevel(t *testing.T) {
	tests := []struct {
		name         string
		overallScore float64
		wantLevel    BadgeLevel
	}{
		{"bronze - low", 50, BadgeLevelBronze},
		{"bronze - high", 64, BadgeLevelBronze},
		{"silver - low", 65, BadgeLevelSilver},
		{"silver - high", 74, BadgeLevelSilver},
		{"gold - low", 75, BadgeLevelGold},
		{"gold - high", 84, BadgeLevelGold},
		{"platinum - low", 85, BadgeLevelPlatinum},
		{"platinum - high", 94, BadgeLevelPlatinum},
		{"diamond", 95, BadgeLevelDiamond},
		{"diamond - max", 100, BadgeLevelDiamond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := &TalentScore{OverallScore: tt.overallScore}
			score.UpdateLevel()
			assert.Equal(t, tt.wantLevel, score.CurrentLevel)
		})
	}
}

func TestScoreWeights_Total(t *testing.T) {
	weights := DefaultScoreWeights()
	assert.InDelta(t, 1.0, weights.Total(), 0.001)
}

func TestService_GetOrCreateTalentScore(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Get non-existent score - should create
	score, err := service.GetOrCreateTalentScore(ctx, "talent-1")
	assert.NoError(t, err)
	assert.NotNil(t, score)
	assert.Equal(t, "talent-1", score.TalentID)
	assert.Equal(t, 50.0, score.OverallScore)
	assert.Equal(t, BadgeLevelBronze, score.CurrentLevel)

	// Get existing score
	score2, err := service.GetOrCreateTalentScore(ctx, "talent-1")
	assert.NoError(t, err)
	assert.Equal(t, score.ID, score2.ID)
}

func TestService_SubmitReview(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &SubmitReviewRequest{
		TalentID:             "talent-1",
		ReviewerID:           "reviewer-1",
		ProjectID:            "project-1",
		SkillScore:           4,
		DeliveryScore:        5,
		CommunicationScore:   4,
		QualityScore:         5,
		ProfessionalismScore: 4,
		Title:                "Great work!",
		Content:              "Excellent delivery and quality.",
		IsAnonymous:          false,
	}

	review, err := service.SubmitReview(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, review)
	assert.Equal(t, req.Title, review.Title)
	assert.Equal(t, 89, review.OverallScore) // Calculated weighted score: 4*0.25*20 + 5*0.20*20 + 4*0.20*20 + 5*0.25*20 + 4*0.10*20 = 89

	// Check talent score was updated
	score, err := service.GetTalentScore(ctx, "talent-1")
	assert.NoError(t, err)
	assert.Equal(t, 1, score.TotalReviews)
	assert.True(t, score.OverallScore > 50) // Score should have increased
}

func TestService_SubmitReview_InvalidScores(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	tests := []struct {
		name  string
		score int
	}{
		{"zero score", 0},
		{"negative score", -1},
		{"too high score", 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &SubmitReviewRequest{
				TalentID:   "talent-1",
				ReviewerID: "reviewer-1",
				SkillScore: tt.score,
			}

			review, err := service.SubmitReview(ctx, req)
			assert.Error(t, err)
			assert.Nil(t, review)
		})
	}
}

func TestService_GetTalentReviews(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create reviews
	for i := 0; i < 5; i++ {
		review := &Review{
			ID:         generateID(),
			TalentID:   "talent-1",
			ReviewerID: "reviewer-1",
			Status:     "active",
			CreatedAt:  time.Now(),
		}
		err := db.Create(review).Error
		assert.NoError(t, err)
	}

	// Get reviews
	reviews, total, err := service.GetTalentReviews(ctx, "talent-1", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, reviews, 5)
}

func TestService_RespondToReview(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create review
	review := &Review{
		ID:       generateID(),
		TalentID: "talent-1",
		Status:   "active",
		CreatedAt: time.Now(),
	}
	err := db.Create(review).Error
	assert.NoError(t, err)

	// Respond to review
	err = service.RespondToReview(ctx, review.ID, "talent-1", "Thank you for your feedback!")
	assert.NoError(t, err)

	// Check response was saved
	var updated Review
	err = db.First(&updated, "id = ?", review.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Thank you for your feedback!", updated.Response)
	assert.NotNil(t, updated.RespondedAt)
}

func TestService_RespondToReview_Unauthorized(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create review
	review := &Review{
		ID:       generateID(),
		TalentID: "talent-1",
		CreatedAt: time.Now(),
	}
	err := db.Create(review).Error
	assert.NoError(t, err)

	// Try to respond as different talent
	err = service.RespondToReview(ctx, review.ID, "talent-2", "Thank you!")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not authorized")
}

func TestService_FlagReview(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create review
	review := &Review{
		ID:        generateID(),
		TalentID:  "talent-1",
		Status:    "active",
		CreatedAt: time.Now(),
	}
	err := db.Create(review).Error
	assert.NoError(t, err)

	// Flag review
	err = service.FlagReview(ctx, review.ID, "Inappropriate content")
	assert.NoError(t, err)

	// Check status was updated
	var updated Review
	err = db.First(&updated, "id = ?", review.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "flagged", updated.Status)
	assert.Equal(t, "Inappropriate content", updated.FlagReason)
}

func TestService_ModerateReview(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create flagged review
	review := &Review{
		ID:         generateID(),
		TalentID:   "talent-1",
		Status:     "flagged",
		FlagReason: "Spam",
		CreatedAt:  time.Now(),
	}
	err := db.Create(review).Error
	assert.NoError(t, err)

	// Approve review
	err = service.ModerateReview(ctx, review.ID, "approve")
	assert.NoError(t, err)

	// Check status was updated
	var updated Review
	err = db.First(&updated, "id = ?", review.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "active", updated.Status)

	// Hide review
	err = service.ModerateReview(ctx, review.ID, "hide")
	assert.NoError(t, err)

	err = db.First(&updated, "id = ?", review.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "hidden", updated.Status)
}

func TestService_GetLeaderboard(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create talent scores
	scores := []TalentScore{
		{ID: generateID(), TalentID: "talent-1", OverallScore: 95},
		{ID: generateID(), TalentID: "talent-2", OverallScore: 85},
		{ID: generateID(), TalentID: "talent-3", OverallScore: 75},
	}

	for _, s := range scores {
		s.UpdateLevel()
		s.CreatedAt = time.Now()
		s.UpdatedAt = time.Now()
		err := db.Create(&s).Error
		assert.NoError(t, err)
	}

	// Get leaderboard
	leaderboard, err := service.GetLeaderboard(ctx, "", 10)
	assert.NoError(t, err)
	assert.Len(t, leaderboard, 3)
	assert.Equal(t, "talent-1", leaderboard[0].TalentID) // Highest score first
	assert.Equal(t, "talent-3", leaderboard[2].TalentID) // Lowest score last
}

func TestService_SetWeights(t *testing.T) {
	db := setupTestDB(t)
	service := NewService(db, nil)

	// Test with unnormalized weights
	weights := ScoreWeights{
		Skill:           2.0,
		Delivery:        2.0,
		Communication:   2.0,
		Quality:         2.0,
		Professionalism: 2.0,
	}

	service.SetWeights(weights)

	// Should be normalized to 1.0 total
	assert.InDelta(t, 0.2, service.weights.Skill, 0.001)
	assert.InDelta(t, 0.2, service.weights.Delivery, 0.001)
	assert.InDelta(t, 1.0, service.weights.Total(), 0.001)
}

func TestReview_GetDimensionScores(t *testing.T) {
	review := &Review{
		SkillScore:           4,
		DeliveryScore:        5,
		CommunicationScore:   3,
		QualityScore:         4,
		ProfessionalismScore: 5,
	}

	scores := review.GetDimensionScores()
	assert.Equal(t, 4, scores[DimensionSkill])
	assert.Equal(t, 5, scores[DimensionDelivery])
	assert.Equal(t, 3, scores[DimensionCommunication])
	assert.Equal(t, 4, scores[DimensionQuality])
	assert.Equal(t, 5, scores[DimensionProfessionalism])
}
