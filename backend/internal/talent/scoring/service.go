package scoring

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"gorm.io/gorm"
)

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

// randomString generates a random string
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

// Service provides talent scoring and rating business logic
type Service struct {
	db     *gorm.DB
	logger *slog.Logger
	weights ScoreWeights
}

// NewService creates a new scoring service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:      db,
		logger:  logger,
		weights: DefaultScoreWeights(),
	}
}

// SetWeights sets custom score weights
func (s *Service) SetWeights(weights ScoreWeights) {
	if weights.Total() != 1.0 {
		// Normalize weights
		total := weights.Total()
		weights.Skill /= total
		weights.Delivery /= total
		weights.Communication /= total
		weights.Quality /= total
		weights.Professionalism /= total
	}
	s.weights = weights
}

// GetOrCreateTalentScore gets or creates a talent score record
func (s *Service) GetOrCreateTalentScore(ctx context.Context, talentID string) (*TalentScore, error) {
	var score TalentScore
	err := s.db.WithContext(ctx).First(&score, "talent_id = ?", talentID).Error

	if err == gorm.ErrRecordNotFound {
		// Create new score record
		now := time.Now()
		score = TalentScore{
			ID:              generateID(),
			TalentID:        talentID,
			SkillScore:      50,
			DeliveryScore:   50,
			CommunicationScore: 50,
			QualityScore:    50,
			ProfessionalismScore: 50,
			OverallScore:    50,
			TotalReviews:    0,
			CompletedProjects: 0,
			CurrentLevel:    BadgeLevelBronze,
			LevelProgress:   0,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		if err := s.db.WithContext(ctx).Create(&score).Error; err != nil {
			return nil, fmt.Errorf("failed to create talent score: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to get talent score: %w", err)
	}

	return &score, nil
}

// SubmitReview submits a new review for a talent
func (s *Service) SubmitReview(ctx context.Context, req *SubmitReviewRequest) (*Review, error) {
	// Validate scores
	if err := s.validateScores(req); err != nil {
		return nil, err
	}

	// Calculate overall score
	overall := s.calculateReviewOverall(req)

	review := &Review{
		ID:                   generateID(),
		TalentID:             req.TalentID,
		ReviewerID:           req.ReviewerID,
		ProjectID:            req.ProjectID,
		ContractID:           req.ContractID,
		SkillScore:           req.SkillScore,
		DeliveryScore:        req.DeliveryScore,
		CommunicationScore:   req.CommunicationScore,
		QualityScore:         req.QualityScore,
		ProfessionalismScore: req.ProfessionalismScore,
		OverallScore:         overall,
		Title:                req.Title,
		Content:              req.Content,
		IsAnonymous:          req.IsAnonymous,
		Status:               "active",
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(review).Error; err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	// Update talent score
	if err := s.updateTalentScore(ctx, req.TalentID, review); err != nil {
		s.logger.Error("failed to update talent score", "error", err)
	}

	s.logger.Info("review submitted", "review_id", review.ID, "talent_id", req.TalentID)
	return review, nil
}

// validateScores validates review scores
func (s *Service) validateScores(req *SubmitReviewRequest) error {
	scores := []int{req.SkillScore, req.DeliveryScore, req.CommunicationScore, req.QualityScore, req.ProfessionalismScore}
	for _, score := range scores {
		if score < 1 || score > 5 {
			return fmt.Errorf("scores must be between 1 and 5")
		}
	}
	return nil
}

// calculateReviewOverall calculates the overall score for a review
func (s *Service) calculateReviewOverall(req *SubmitReviewRequest) int {
	weighted := float64(req.SkillScore)*s.weights.Skill*20 +
		float64(req.DeliveryScore)*s.weights.Delivery*20 +
		float64(req.CommunicationScore)*s.weights.Communication*20 +
		float64(req.QualityScore)*s.weights.Quality*20 +
		float64(req.ProfessionalismScore)*s.weights.Professionalism*20

	return int(math.Round(weighted))
}

// updateTalentScore updates a talent's score based on a new review
func (s *Service) updateTalentScore(ctx context.Context, talentID string, review *Review) error {
	// Get current score
	score, err := s.GetOrCreateTalentScore(ctx, talentID)
	if err != nil {
		return err
	}

	// Calculate previous overall score
	prevOverall := score.OverallScore

	// Update using exponential moving average with decay
	// New score = old_score * (1 - alpha) + new_score * alpha
	// Alpha decreases as more reviews are received
	alpha := s.calculateAlpha(score.TotalReviews)

	// Convert 1-5 scores to 0-100 scale
	newSkill := float64(review.SkillScore) * 20
	newDelivery := float64(review.DeliveryScore) * 20
	newCommunication := float64(review.CommunicationScore) * 20
	newQuality := float64(review.QualityScore) * 20
	newProfessionalism := float64(review.ProfessionalismScore) * 20

	// Update scores
	score.SkillScore = score.SkillScore*(1-alpha) + newSkill*alpha
	score.DeliveryScore = score.DeliveryScore*(1-alpha) + newDelivery*alpha
	score.CommunicationScore = score.CommunicationScore*(1-alpha) + newCommunication*alpha
	score.QualityScore = score.QualityScore*(1-alpha) + newQuality*alpha
	score.ProfessionalismScore = score.ProfessionalismScore*(1-alpha) + newProfessionalism*alpha

	// Recalculate overall score
	score.CalculateOverallScore(s.weights)

	// Update stats
	score.TotalReviews++
	score.UpdatedAt = time.Now()

	// Update level
	score.UpdateLevel()

	// Save score
	if err := s.db.WithContext(ctx).Save(score).Error; err != nil {
		return fmt.Errorf("failed to save talent score: %w", err)
	}

	// Record score history
	history := &ScoreHistory{
		ID:                    generateID(),
		TalentID:              talentID,
		ReviewID:              review.ID,
		PrevOverallScore:      prevOverall,
		NewOverallScore:       score.OverallScore,
		SkillChange:           score.SkillScore - (score.SkillScore-newSkill*alpha)/(1-alpha),
		DeliveryChange:        score.DeliveryScore - (score.DeliveryScore-newDelivery*alpha)/(1-alpha),
		CommunicationChange:   score.CommunicationScore - (score.CommunicationScore-newCommunication*alpha)/(1-alpha),
		QualityChange:         score.QualityScore - (score.QualityScore-newQuality*alpha)/(1-alpha),
		ProfessionalismChange: score.ProfessionalismScore - (score.ProfessionalismScore-newProfessionalism*alpha)/(1-alpha),
		Reason:                "New review submitted",
		CreatedAt:             time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(history).Error; err != nil {
		s.logger.Error("failed to create score history", "error", err)
	}

	// Check and award badges
	if err := s.checkAndAwardBadges(ctx, score); err != nil {
		s.logger.Error("failed to check badges", "error", err)
	}

	return nil
}

// calculateAlpha calculates the alpha factor for EMA
// More reviews = lower alpha (more stable scores)
func (s *Service) calculateAlpha(reviewCount int) float64 {
	// Start with 0.3 for first review, decrease towards 0.05
	if reviewCount == 0 {
		return 0.5
	}
	alpha := 0.3 / math.Sqrt(float64(reviewCount)+1)
	if alpha < 0.05 {
		alpha = 0.05
	}
	return alpha
}

// checkAndAwardBadges checks and awards badges based on score thresholds
func (s *Service) checkAndAwardBadges(ctx context.Context, score *TalentScore) error {
	// Define badge thresholds
	badgeThresholds := []struct {
		Type        string
		Score       float64
		Level       BadgeLevel
		Name        string
		Description string
	}{
		{"skill", 90, BadgeLevelGold, "Master Craftsman", "Exceptional technical skills"},
		{"skill", 80, BadgeLevelSilver, "Skilled Professional", "Strong technical abilities"},
		{"delivery", 90, BadgeLevelGold, "On-Time Champion", "Consistently delivers on time"},
		{"delivery", 80, BadgeLevelSilver, "Reliable Deliverer", "Usually delivers on time"},
		{"communication", 90, BadgeLevelGold, "Communication Expert", "Excellent communication"},
		{"communication", 80, BadgeLevelSilver, "Clear Communicator", "Good communication skills"},
		{"quality", 90, BadgeLevelGold, "Quality Master", "Exceptional work quality"},
		{"quality", 80, BadgeLevelSilver, "Quality Professional", "High quality work"},
		{"overall", 95, BadgeLevelPlatinum, "Elite Talent", "Top-tier overall performance"},
		{"overall", 85, BadgeLevelGold, "Top Performer", "Outstanding performance"},
	}

	scores := map[string]float64{
		"skill":           score.SkillScore,
		"delivery":        score.DeliveryScore,
		"communication":   score.CommunicationScore,
		"quality":         score.QualityScore,
		"overall":         score.OverallScore,
	}

	for _, threshold := range badgeThresholds {
		if scores[threshold.Type] >= threshold.Score {
			// Check if badge already exists
			var existing Badge
			err := s.db.WithContext(ctx).
				Where("talent_id = ? AND type = ? AND level = ?", score.TalentID, threshold.Type, threshold.Level).
				First(&existing).Error

			if err == gorm.ErrRecordNotFound {
				// Award new badge
				badge := &Badge{
					ID:          generateID(),
					TalentID:    score.TalentID,
					Type:        threshold.Type,
					Level:       threshold.Level,
					Name:        threshold.Name,
					Description: threshold.Description,
					EarnedAt:    time.Now(),
				}

				if err := s.db.WithContext(ctx).Create(badge).Error; err != nil {
					s.logger.Error("failed to create badge", "error", err)
				} else {
					s.logger.Info("badge awarded", "talent_id", score.TalentID, "badge", badge.Name)
				}
			}
		}
	}

	return nil
}

// GetTalentScore gets a talent's score
func (s *Service) GetTalentScore(ctx context.Context, talentID string) (*TalentScore, error) {
	return s.GetOrCreateTalentScore(ctx, talentID)
}

// GetTalentReviews gets all reviews for a talent
func (s *Service) GetTalentReviews(ctx context.Context, talentID string, offset, limit int) ([]*Review, int64, error) {
	var reviews []*Review
	var total int64

	query := s.db.WithContext(ctx).Model(&Review{}).Where("talent_id = ? AND status = ?", talentID, "active")
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// GetTalentBadges gets all badges for a talent
func (s *Service) GetTalentBadges(ctx context.Context, talentID string) ([]*Badge, error) {
	var badges []*Badge
	if err := s.db.WithContext(ctx).
		Where("talent_id = ?", talentID).
		Order("earned_at DESC").
		Find(&badges).Error; err != nil {
		return nil, err
	}
	return badges, nil
}

// GetScoreHistory gets score history for a talent
func (s *Service) GetScoreHistory(ctx context.Context, talentID string, period string) ([]*ScoreHistory, error) {
	var history []*ScoreHistory

	// Calculate time range based on period
	var startTime time.Time
	switch period {
	case "week":
		startTime = time.Now().AddDate(0, 0, -7)
	case "month":
		startTime = time.Now().AddDate(0, -1, 0)
	case "quarter":
		startTime = time.Now().AddDate(0, -3, 0)
	case "year":
		startTime = time.Now().AddDate(-1, 0, 0)
	default:
		startTime = time.Now().AddDate(0, -3, 0)
	}

	if err := s.db.WithContext(ctx).
		Where("talent_id = ? AND created_at >= ?", talentID, startTime).
		Order("created_at DESC").
		Find(&history).Error; err != nil {
		return nil, err
	}

	return history, nil
}

// GetScoreTrends calculates score trends over time
func (s *Service) GetScoreTrends(ctx context.Context, talentID string) ([]*ScoreTrend, error) {
	// Get score history
	history, err := s.GetScoreHistory(ctx, talentID, "year")
	if err != nil {
		return nil, err
	}

	// Group by month
	monthlyData := make(map[string][]*ScoreHistory)
	for _, h := range history {
		month := h.CreatedAt.Format("YYYY-MM")
		monthlyData[month] = append(monthlyData[month], h)
	}

	var trends []*ScoreTrend
	var prevAvg float64

	for month, data := range monthlyData {
		var sum float64
		for _, h := range data {
			sum += h.NewOverallScore
		}
		avg := sum / float64(len(data))

		change := 0.0
		if prevAvg > 0 {
			change = avg - prevAvg
		}

		trends = append(trends, &ScoreTrend{
			Period:   "monthly",
			EndDate:  month + "-01",
			AvgScore: avg,
			Reviews:  len(data),
			Change:   change,
		})

		prevAvg = avg
	}

	return trends, nil
}

// GetLeaderboard gets the top ranked talents
func (s *Service) GetLeaderboard(ctx context.Context, category string, limit int) ([]*TalentScore, error) {
	var scores []*TalentScore

	query := s.db.WithContext(ctx).Model(&TalentScore{})

	switch category {
	case "skill":
		query = query.Order("skill_score DESC")
	case "delivery":
		query = query.Order("delivery_score DESC")
	case "communication":
		query = query.Order("communication_score DESC")
	case "quality":
		query = query.Order("quality_score DESC")
	default:
		query = query.Order("overall_score DESC")
	}

	if err := query.Limit(limit).Find(&scores).Error; err != nil {
		return nil, err
	}

	return scores, nil
}

// RespondToReview allows a talent to respond to a review
func (s *Service) RespondToReview(ctx context.Context, reviewID string, talentID string, response string) error {
	var review Review
	if err := s.db.WithContext(ctx).First(&review, "id = ?", reviewID).Error; err != nil {
		return fmt.Errorf("failed to find review: %w", err)
	}

	if review.TalentID != talentID {
		return fmt.Errorf("not authorized to respond to this review")
	}

	if review.Response != "" {
		return fmt.Errorf("already responded to this review")
	}

	now := time.Now()
	review.Response = response
	review.RespondedAt = &now
	review.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&review).Error; err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}

	return nil
}

// FlagReview flags a review for moderation
func (s *Service) FlagReview(ctx context.Context, reviewID string, reason string) error {
	var review Review
	if err := s.db.WithContext(ctx).First(&review, "id = ?", reviewID).Error; err != nil {
		return fmt.Errorf("failed to find review: %w", err)
	}

	review.Status = "flagged"
	review.FlagReason = reason
	review.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&review).Error; err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}

	return nil
}

// ModerateReview moderates a flagged review
func (s *Service) ModerateReview(ctx context.Context, reviewID string, action string) error {
	var review Review
	if err := s.db.WithContext(ctx).First(&review, "id = ?", reviewID).Error; err != nil {
		return fmt.Errorf("failed to find review: %w", err)
	}

	switch action {
	case "approve":
		review.Status = "active"
	case "hide":
		review.Status = "hidden"
	default:
		return fmt.Errorf("invalid action: %s", action)
	}

	review.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&review).Error; err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}

	return nil
}

// Request types

// SubmitReviewRequest represents a request to submit a review
type SubmitReviewRequest struct {
	TalentID             string
	ReviewerID           string
	ProjectID            string
	ContractID           string
	SkillScore           int
	DeliveryScore        int
	CommunicationScore   int
	QualityScore         int
	ProfessionalismScore int
	Title                string
	Content              string
	IsAnonymous          bool
}
