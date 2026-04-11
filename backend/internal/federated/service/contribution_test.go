package service

import (
	"context"
	"math"
	"testing"
	"time"

	"gaas-platform/backend/internal/federated/store"
)

// MockContributionRepository 模拟贡献存储
type MockContributionRepository struct {
	contributions []*Contribution
}

func NewMockContributionRepository() *store.ContributionRepository {
	return &store.ContributionRepository{}
}

func (m *MockContributionRepository) Create(ctx context.Context, contrib *Contribution) error {
	m.contributions = append(m.contributions, contrib)
	return nil
}

func (m *MockContributionRepository) GetByUserID(ctx context.Context, userID string) ([]*Contribution, error) {
	var result []*Contribution
	for _, c := range m.contributions {
		if c.UserID == userID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *MockContributionRepository) GetRanking(ctx context.Context, limit int) ([]*Contribution, error) {
	return m.contributions, nil
}

func TestContributionService_CalculateReward(t *testing.T) {
	repo := NewMockContributionRepository()
	svc := NewContributionService(repo)

	// 测试奖励计算
	adFee := 100.0
	contributionRatio := 0.8
	qualityScore := 85.0

	reward := svc.CalculateReward(adFee, contributionRatio, qualityScore)
	expected := adFee * contributionRatio * (qualityScore / 100)

	if math.Abs(reward-expected) > 1e-6 {
		t.Errorf("expected reward %f, got %f", expected, reward)
	}
}

func TestContributionEvaluator_CalculateShapleyValue(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	// 创建贡献记录
	contributions := []*Contribution{
		{Amount: 100, QualityScore: 80},
		{Amount: 150, QualityScore: 90},
		{Amount: 200, QualityScore: 85},
	}

	shapley := evaluator.calculateShapleyValue("user_001", contributions)

	// Shapley值应该在0-100之间
	if shapley < 0 || shapley > 100 {
		t.Errorf("Shapley value %f should be between 0 and 100", shapley)
	}

	// 有更多贡献应该有更高的Shapley值
	if shapley == 0 {
		t.Error("Shapley value should not be zero for non-empty contributions")
	}
}

func TestContributionEvaluator_CalculateInfluenceScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	// 测试有贡献的情况
	contributions := []*Contribution{
		{Amount: 100, QualityScore: 80},
		{Amount: 150, QualityScore: 90},
	}

	influence := evaluator.calculateInfluenceScore("user_001", contributions)

	if influence < 0 || influence > 100 {
		t.Errorf("Influence score %f should be between 0 and 100", influence)
	}

	// 测试空贡献
	emptyInfluence := evaluator.calculateInfluenceScore("user_002", []*Contribution{})
	if emptyInfluence != 0 {
		t.Errorf("Empty contributions should have 0 influence, got %f", emptyInfluence)
	}
}

func TestContributionEvaluator_CalculateDataQualityScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	// 测试高质量贡献
	highQuality := []*Contribution{
		{Amount: 100, QualityScore: 95},
		{Amount: 100, QualityScore: 96},
		{Amount: 100, QualityScore: 94},
	}

	score := evaluator.calculateDataQualityScore(highQuality)
	if score < 90 {
		t.Errorf("High quality contributions should have score > 90, got %f", score)
	}

	// 测试质量波动大的情况
	variableQuality := []*Contribution{
		{Amount: 100, QualityScore: 100},
		{Amount: 100, QualityScore: 50},
		{Amount: 100, QualityScore: 100},
	}

	variableScore := evaluator.calculateDataQualityScore(variableQuality)
	// 方差惩罚应该降低分数
	if variableScore >= 95 {
		t.Error("Variable quality should have lower score due to variance penalty")
	}

	// 测试空贡献
	emptyScore := evaluator.calculateDataQualityScore([]*Contribution{})
	if emptyScore != 0 {
		t.Errorf("Empty contributions should have 0 quality score, got %f", emptyScore)
	}
}

func TestContributionEvaluator_CalculateParticipationScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	// 测试高频参与
	now := time.Now()
	highFreq := []*Contribution{
		{CreatedAt: now.Add(-24 * time.Hour)},
		{CreatedAt: now.Add(-12 * time.Hour)},
		{CreatedAt: now.Add(-6 * time.Hour)},
		{CreatedAt: now.Add(-3 * time.Hour)},
		{CreatedAt: now},
	}

	score := evaluator.calculateParticipationScore(highFreq)
	if score <= 0 {
		t.Error("High frequency participation should have positive score")
	}

	// 测试低频参与
	lowFreq := []*Contribution{
		{CreatedAt: now.Add(-30 * 24 * time.Hour)},
	}

	lowScore := evaluator.calculateParticipationScore(lowFreq)
	if lowScore >= score {
		t.Error("Low frequency participation should have lower score")
	}

	// 测试单条贡献
	single := []*Contribution{
		{CreatedAt: now},
	}
	singleScore := evaluator.calculateParticipationScore(single)
	if singleScore <= 0 {
		t.Error("Single contribution should have positive score")
	}
}

func TestContributionEvaluator_CalculateConsistencyScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	// 测试一致性高的贡献（均匀分布）
	now := time.Now()
	consistent := []*Contribution{
		{CreatedAt: now.Add(-4 * 24 * time.Hour)},
		{CreatedAt: now.Add(-3 * 24 * time.Hour)},
		{CreatedAt: now.Add(-2 * 24 * time.Hour)},
		{CreatedAt: now.Add(-1 * 24 * time.Hour)},
		{CreatedAt: now},
	}

	score := evaluator.calculateConsistencyScore(consistent)
	if score < 50 {
		t.Errorf("Consistent contributions should have high score, got %f", score)
	}

	// 测试一致性低的贡献（不均匀分布）
	inconsistent := []*Contribution{
		{CreatedAt: now.Add(-30 * 24 * time.Hour)},
		{CreatedAt: now.Add(-1 * 24 * time.Hour)},
		{CreatedAt: now},
	}

	inconsistentScore := evaluator.calculateConsistencyScore(inconsistent)
	if inconsistentScore >= score {
		t.Error("Inconsistent contributions should have lower score")
	}

	// 测试少于2条贡献
	single := []*Contribution{
		{CreatedAt: now},
	}
	singleScore := evaluator.calculateConsistencyScore(single)
	if singleScore != 50 {
		t.Errorf("Single contribution should have default score 50, got %f", singleScore)
	}
}

func TestContributionEvaluator_CalculateTimelinessScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	now := time.Now()

	// 测试近期贡献
	recent := []*Contribution{
		{CreatedAt: now.Add(-1 * time.Hour)},
		{CreatedAt: now.Add(-2 * time.Hour)},
		{CreatedAt: now},
	}

	score := evaluator.calculateTimelinessScore(recent)
	if score < 80 {
		t.Errorf("Recent contributions should have high timeliness score, got %f", score)
	}

	// 测试旧贡献
	old := []*Contribution{
		{CreatedAt: now.Add(-60 * 24 * time.Hour)},
		{CreatedAt: now.Add(-90 * 24 * time.Hour)},
	}

	oldScore := evaluator.calculateTimelinessScore(old)
	if oldScore >= score {
		t.Error("Old contributions should have lower timeliness score")
	}

	// 测试空贡献
	emptyScore := evaluator.calculateTimelinessScore([]*Contribution{})
	if emptyScore != 0 {
		t.Errorf("Empty contributions should have 0 timeliness score, got %f", emptyScore)
	}
}

func TestContributionEvaluator_CalculateTotalScore(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	score := evaluator.calculateTotalScore(
		80, // Shapley
		70, // Influence
		90, // Data quality
		60, // Participation
		75, // Consistency
		85, // Timeliness
	)

	if score < 0 || score > 100 {
		t.Errorf("Total score %f should be between 0 and 100", score)
	}

	// 验证权重影响
	// 数据质量权重最高(0.25)，应该对总分影响最大
	highQualityScore := evaluator.calculateTotalScore(50, 50, 100, 50, 50, 50)
	lowQualityScore := evaluator.calculateTotalScore(50, 50, 50, 50, 50, 50)

	if highQualityScore <= lowQualityScore {
		t.Error("Higher data quality should result in higher total score")
	}
}

func TestCalculateIncentiveWeight(t *testing.T) {
	// 测试空评估
	weight := CalculateIncentiveWeight(nil)
	if weight != 1.0 {
		t.Errorf("Nil evaluation should have weight 1.0, got %f", weight)
	}

	// 测试高贡献评估
	highEval := &ContributionEvaluation{
		TotalScore:       90,
		DataQualityScore: 95,
		ParticipationScore: 80,
	}

	highWeight := CalculateIncentiveWeight(highEval)
	if highWeight <= 1.0 {
		t.Error("High contribution should have weight > 1.0")
	}
	if highWeight > 3.0 {
		t.Error("Weight should be capped at 3.0")
	}

	// 测试低贡献评估
	lowEval := &ContributionEvaluation{
		TotalScore:       30,
		DataQualityScore: 40,
		ParticipationScore: 20,
	}

	lowWeight := CalculateIncentiveWeight(lowEval)
	if lowWeight < 1.0 {
		t.Error("Low contribution should still have base weight >= 1.0")
	}
}

func TestContributionService_Record(t *testing.T) {
	repo := NewMockContributionRepository()
	svc := NewContributionService(repo)

	ctx := context.Background()

	err := svc.Record(ctx, "user_001", "user_ai_001", "conversation", 100.0, 85.0)
	if err != nil {
		t.Fatalf("failed to record contribution: %v", err)
	}

	// 验证记录
	contributions, err := svc.GetByUser(ctx, "user_001")
	if err != nil {
		t.Fatalf("failed to get contributions: %v", err)
	}

	if len(contributions) != 1 {
		t.Errorf("expected 1 contribution, got %d", len(contributions))
	}

	if contributions[0].UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", contributions[0].UserID)
	}

	if contributions[0].Amount != 100.0 {
		t.Errorf("expected amount 100.0, got %f", contributions[0].Amount)
	}

	if contributions[0].QualityScore != 85.0 {
		t.Errorf("expected quality score 85.0, got %f", contributions[0].QualityScore)
	}
}

func TestContributionEvaluator_EvaluateContribution(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	ctx := context.Background()

	// 先记录一些贡献
	for i := 0; i < 5; i++ {
		contribution := &Contribution{
			UserID:       "user_001",
			UserAIID:     "user_ai_001",
			Type:         "conversation",
			Amount:       float64(100 + i*10),
			QualityScore: float64(80 + i*2),
			CreatedAt:    time.Now().Add(-time.Duration(i) * 24 * time.Hour),
		}
		repo.Create(ctx, contribution)
	}

	// 评估贡献
	evaluation, err := evaluator.EvaluateContribution(ctx, "user_001", 1)
	if err != nil {
		t.Fatalf("failed to evaluate contribution: %v", err)
	}

	if evaluation.UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", evaluation.UserID)
	}

	// 验证各个分数都在合理范围内
	scores := []float64{
		evaluation.ShapleyValue,
		evaluation.InfluenceScore,
		evaluation.DataQualityScore,
		evaluation.ParticipationScore,
		evaluation.ConsistencyScore,
		evaluation.TimelinessScore,
		evaluation.TotalScore,
	}

	for _, score := range scores {
		if score < 0 || score > 100 {
			t.Errorf("Score %f should be between 0 and 100", score)
		}
	}

	// 验证历史数据
	if len(evaluation.HistoricalData) == 0 {
		t.Error("Historical data should not be empty")
	}
}

func TestContributionEvaluator_BatchEvaluate(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	ctx := context.Background()

	// 为多个用户创建贡献
	userIDs := []string{"user_001", "user_002", "user_003"}
	for _, userID := range userIDs {
		for i := 0; i < 3; i++ {
			contribution := &Contribution{
				UserID:       userID,
				UserAIID:     "user_ai_001",
				Type:         "conversation",
				Amount:       100.0,
				QualityScore: 85.0,
				CreatedAt:    time.Now(),
			}
			repo.Create(ctx, contribution)
		}
	}

	// 批量评估
	results, err := evaluator.BatchEvaluate(ctx, userIDs, 1)
	if err != nil {
		t.Fatalf("failed to batch evaluate: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 evaluations, got %d", len(results))
	}

	for _, userID := range userIDs {
		if _, ok := results[userID]; !ok {
			t.Errorf("missing evaluation for user %s", userID)
		}
	}
}

func TestContributionEvaluator_GetContributionTrend(t *testing.T) {
	repo := NewMockContributionRepository()
	evaluator := NewContributionEvaluator(repo)

	ctx := context.Background()

	// 创建历史贡献
	for i := 0; i < 5; i++ {
		contribution := &Contribution{
			UserID:       "user_001",
			Amount:       float64(100 + i*10),
			QualityScore: 85.0,
			CreatedAt:    time.Now().Add(-time.Duration(i) * 24 * time.Hour),
		}
		repo.Create(ctx, contribution)
	}

	// 先评估以填充历史数据
	evaluator.EvaluateContribution(ctx, "user_001", 1)

	// 获取趋势
	trend, err := evaluator.GetContributionTrend("user_001", 30)
	if err != nil {
		t.Fatalf("failed to get contribution trend: %v", err)
	}

	if len(trend) == 0 {
		t.Error("Trend should not be empty")
	}

	// 测试不存在的用户
	emptyTrend, err := evaluator.GetContributionTrend("user_999", 30)
	if err != nil {
		t.Fatalf("should not return error for non-existent user: %v", err)
	}
	if emptyTrend != nil {
		t.Error("Trend should be nil for non-existent user")
	}
}
