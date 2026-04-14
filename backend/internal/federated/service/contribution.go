package service

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"gaas-platform/backend/internal/federated/store"
)

// Contribution 贡献记录（从store导入）
type Contribution = store.Contribution

// ContributionRepository 贡献存储接口
type ContributionRepository interface {
	Create(ctx context.Context, contrib *Contribution) error
	GetByUserID(ctx context.Context, userID string) ([]*Contribution, error)
	GetRanking(ctx context.Context, limit int) ([]*Contribution, error)
}

// ContributionService 贡献度服务
type ContributionService struct {
	repo ContributionRepository
}

// NewContributionService 创建贡献度服务
func NewContributionService(repo ContributionRepository) *ContributionService {
	return &ContributionService{repo: repo}
}

// Record 记录贡献度
func (s *ContributionService) Record(ctx context.Context, userID, userAIID, contributionType string, amount, qualityScore float64) error {
	contrib := &Contribution{
		UserID:       userID,
		UserAIID:     userAIID,
		Type:        contributionType,
		Amount:      amount,
		QualityScore: qualityScore,
		CreatedAt:   time.Now(),
	}
	return s.repo.Create(ctx, contrib)
}

// GetByUser 获取用户的贡献记录
func (s *ContributionService) GetByUser(ctx context.Context, userID string) ([]*Contribution, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// GetRanking 获取贡献排行
func (s *ContributionService) GetRanking(ctx context.Context, limit int) ([]*Contribution, error) {
	return s.repo.GetRanking(ctx, limit)
}

// CalculateReward 计算贡献奖励
// 贡献度分数 = 广告费 × 贡献比例 × 质量分
func (s *ContributionService) CalculateReward(adFee float64, contributionRatio float64, qualityScore float64) float64 {
	return adFee * contributionRatio * (qualityScore / 100)
}

// ContributionEvaluation 贡献评估
type ContributionEvaluation struct {
	UserID              string                 `json:"user_id"`
	ShapleyValue        float64                `json:"shapley_value"`
	InfluenceScore      float64                `json:"influence_score"`
	DataQualityScore    float64                `json:"data_quality_score"`
	ParticipationScore  float64                `json:"participation_score"`
	ConsistencyScore    float64                `json:"consistency_score"`
	TimelinessScore     float64                `json:"timeliness_score"`
	TotalScore          float64                `json:"total_score"`
	HistoricalData      []ContributionHistory  `json:"historical_data"`
	EvaluatedAt         time.Time              `json:"evaluated_at"`
}

// ContributionHistory 贡献历史
type ContributionHistory struct {
	Period      string  `json:"period"`
	Score       float64 `json:"score"`
	Amount      float64 `json:"amount"`
	Quality     float64 `json:"quality"`
	Participation int   `json:"participation"`
}

// ContributionEvaluator 贡献评估器
type ContributionEvaluator struct {
	repo        ContributionRepository
	history     map[string][]ContributionHistory
	mu          sync.RWMutex
}

// NewContributionEvaluator 创建贡献评估器
func NewContributionEvaluator(repo ContributionRepository) *ContributionEvaluator {
	return &ContributionEvaluator{
		repo:    repo,
		history: make(map[string][]ContributionHistory),
	}
}

// EvaluateContribution 评估用户贡献
func (e *ContributionEvaluator) EvaluateContribution(ctx context.Context, userID string, round int) (*ContributionEvaluation, error) {
	// 获取用户历史贡献
	contributions, err := e.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 计算Shapley值（简化版）
	shapleyValue := e.calculateShapleyValue(userID, contributions)

	// 计算影响力分数
	influenceScore := e.calculateInfluenceScore(userID, contributions)

	// 计算数据质量分数
	dataQualityScore := e.calculateDataQualityScore(contributions)

	// 计算参与度分数
	participationScore := e.calculateParticipationScore(contributions)

	// 计算一致性分数
	consistencyScore := e.calculateConsistencyScore(contributions)

	// 计算及时性分数
	timelinessScore := e.calculateTimelinessScore(contributions)

	// 计算总分
	totalScore := e.calculateTotalScore(
		shapleyValue,
		influenceScore,
		dataQualityScore,
		participationScore,
		consistencyScore,
		timelinessScore,
	)

	// 构建历史数据
	historicalData := e.buildHistoricalData(contributions)

	evaluation := &ContributionEvaluation{
		UserID:             userID,
		ShapleyValue:       shapleyValue,
		InfluenceScore:     influenceScore,
		DataQualityScore:   dataQualityScore,
		ParticipationScore: participationScore,
		ConsistencyScore:   consistencyScore,
		TimelinessScore:    timelinessScore,
		TotalScore:         totalScore,
		HistoricalData:     historicalData,
		EvaluatedAt:        time.Now(),
	}

	// 缓存历史数据
	e.mu.Lock()
	e.history[userID] = historicalData
	e.mu.Unlock()

	return evaluation, nil
}

// calculateShapleyValue 计算Shapley值（简化版）
// Shapley值衡量用户对模型性能提升的贡献
func (e *ContributionEvaluator) calculateShapleyValue(userID string, contributions []*Contribution) float64 {
	if len(contributions) == 0 {
		return 0
	}

	// 简化的Shapley值计算
	// 基于贡献数量、质量和一致性
	totalAmount := 0.0
	weightedQuality := 0.0

	for _, c := range contributions {
		totalAmount += c.Amount
		weightedQuality += c.Amount * c.QualityScore
	}

	// 归一化质量分数
	avgQuality := weightedQuality / totalAmount
	if totalAmount == 0 {
		avgQuality = 0
	}

	// 简化的Shapley值公式
	// 考虑边际贡献的公平分配
	shapley := (totalAmount * avgQuality) / 100.0

	// 归一化到0-100范围
	shapley = math.Min(shapley, 100)

	return shapley
}

// calculateInfluenceScore 计算影响力分数
// 影响力衡量用户的贡献对其他用户的影响
func (e *ContributionEvaluator) calculateInfluenceScore(userID string, contributions []*Contribution) float64 {
	if len(contributions) == 0 {
		return 0
	}

	// 计算影响力指标
	// 1. 贡献规模
	scale := math.Log1p(float64(len(contributions))) * 10

	// 2. 平均质量
	avgQuality := 0.0
	for _, c := range contributions {
		avgQuality += c.QualityScore
	}
	avgQuality /= float64(len(contributions))

	// 3. 贡献价值
	totalValue := 0.0
	for _, c := range contributions {
		totalValue += c.Amount * c.QualityScore / 100
	}

	// 影响力分数
	influence := (scale * 0.3) + (avgQuality * 0.4) + (math.Log1p(totalValue) * 0.3)

	return math.Min(influence, 100)
}

// calculateDataQualityScore 计算数据质量分数
func (e *ContributionEvaluator) calculateDataQualityScore(contributions []*Contribution) float64 {
	if len(contributions) == 0 {
		return 0
	}

	var totalWeightedQuality float64
	var totalWeight float64

	for _, c := range contributions {
		// 使用Amount作为权重
		weight := c.Amount
		if weight <= 0 {
			weight = 1
		}
		totalWeightedQuality += c.QualityScore * weight
		totalWeight += weight
	}

	if totalWeight == 0 {
		return 0
	}

	avgQuality := totalWeightedQuality / totalWeight

	// 计算质量方差（一致性）
	variance := 0.0
	for _, c := range contributions {
		diff := c.QualityScore - avgQuality
		variance += diff * diff
	}
	variance /= float64(len(contributions))
	stdDev := math.Sqrt(variance)

	// 质量分数 = 平均分 - 方差惩罚
	consistencyBonus := math.Max(0, 20-stdDev)
	qualityScore := avgQuality*0.8 + consistencyBonus*0.2

	return math.Min(qualityScore, 100)
}

// calculateParticipationScore 计算参与度分数
func (e *ContributionEvaluator) calculateParticipationScore(contributions []*Contribution) float64 {
	if len(contributions) == 0 {
		return 0
	}

	// 计算参与频率
	totalContributions := len(contributions)

	// 计算时间跨度
	if totalContributions < 2 {
		return float64(totalContributions) * 10 // 基础分数
	}

	// 按时间排序
	sorted := make([]*Contribution, len(contributions))
	copy(sorted, contributions)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CreatedAt.Before(sorted[j].CreatedAt)
	})

	firstContribution := sorted[0].CreatedAt
	lastContribution := sorted[len(sorted)-1].CreatedAt
	duration := lastContribution.Sub(firstContribution).Hours() / 24 // 天数

	if duration <= 0 {
		duration = 1
	}

	// 参与频率（每天贡献数）
	frequency := float64(totalContributions) / duration

	// 参与分数
	participationScore := math.Min(frequency*10, 50) // 频率部分最高50分
	participationScore += math.Min(float64(totalContributions), 50) // 总量部分最高50分

	return participationScore
}

// calculateConsistencyScore 计算一致性分数
// 一致性衡量用户贡献的稳定性
func (e *ContributionEvaluator) calculateConsistencyScore(contributions []*Contribution) float64 {
	if len(contributions) < 2 {
		return 50 // 默认分数
	}

	// 按时间排序
	sorted := make([]*Contribution, len(contributions))
	copy(sorted, contributions)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CreatedAt.Before(sorted[j].CreatedAt)
	})

	// 计算贡献间隔的一致性
	intervals := make([]float64, len(sorted)-1)
	for i := 1; i < len(sorted); i++ {
		interval := sorted[i].CreatedAt.Sub(sorted[i-1].CreatedAt).Hours()
		intervals[i-1] = interval
	}

	// 计算间隔均值和方差
	mean := 0.0
	for _, interval := range intervals {
		mean += interval
	}
	mean /= float64(len(intervals))

	variance := 0.0
	for _, interval := range intervals {
		diff := interval - mean
		variance += diff * diff
	}
	variance /= float64(len(intervals))
	stdDev := math.Sqrt(variance)

	// 变异系数（标准差/均值）
	cv := stdDev / mean
	if mean == 0 {
		cv = 1
	}

	// 一致性分数（变异系数越小，一致性越高）
	consistencyScore := math.Max(0, 100-cv*20)

	return consistencyScore
}

// calculateTimelinessScore 计算及时性分数
// 及时性衡量用户贡献的及时程度
func (e *ContributionEvaluator) calculateTimelinessScore(contributions []*Contribution) float64 {
	if len(contributions) == 0 {
		return 0
	}

	now := time.Now()
	var totalTimeliness float64

	for _, c := range contributions {
		// 计算距离现在的天数
		daysAgo := now.Sub(c.CreatedAt).Hours() / 24

		// 及时性权重（越近的贡献权重越高）
		timeliness := 1.0 / (1.0 + daysAgo/30.0) // 30天半衰期
		totalTimeliness += timeliness
	}

	avgTimeliness := totalTimeliness / float64(len(contributions))
	timelinessScore := avgTimeliness * 100

	return math.Min(timelinessScore, 100)
}

// calculateTotalScore 计算总分
func (e *ContributionEvaluator) calculateTotalScore(
	shapleyValue,
	influenceScore,
	dataQualityScore,
	participationScore,
	consistencyScore,
	timelinessScore float64,
) float64 {
	// 权重配置
	weights := map[string]float64{
		"shapley":      0.25,
		"influence":    0.20,
		"data_quality": 0.25,
		"participation": 0.15,
		"consistency":  0.10,
		"timeliness":   0.05,
	}

	totalScore :=
		shapleyValue*weights["shapley"] +
		influenceScore*weights["influence"] +
		dataQualityScore*weights["data_quality"] +
		participationScore*weights["participation"] +
		consistencyScore*weights["consistency"] +
		timelinessScore*weights["timeliness"]

	return math.Min(totalScore, 100)
}

// buildHistoricalData 构建历史数据
func (e *ContributionEvaluator) buildHistoricalData(contributions []*Contribution) []ContributionHistory {
	if len(contributions) == 0 {
		return []ContributionHistory{}
	}

	// 按月份分组统计
	monthlyData := make(map[string]*ContributionHistory)

	for _, c := range contributions {
		period := c.CreatedAt.Format("YYYY-MM")

		if _, ok := monthlyData[period]; !ok {
			monthlyData[period] = &ContributionHistory{
				Period: period,
			}
		}

		data := monthlyData[period]
		data.Amount += c.Amount
		data.Quality += c.QualityScore
		data.Participation++
	}

	// 转换为列表并计算平均分
	history := make([]ContributionHistory, 0, len(monthlyData))
	for period, data := range monthlyData {
		if data.Participation > 0 {
			data.Quality /= float64(data.Participation)
			data.Score = data.Amount * data.Quality / 100
		}
		history = append(history, ContributionHistory{
			Period:        period,
			Score:         data.Score,
			Amount:        data.Amount,
			Quality:       data.Quality,
			Participation: data.Participation,
		})
	}

	// 按时间排序
	sort.Slice(history, func(i, j int) bool {
		return history[i].Period < history[j].Period
	})

	return history
}

// BatchEvaluate 批量评估多个用户
func (e *ContributionEvaluator) BatchEvaluate(ctx context.Context, userIDs []string, round int) (map[string]*ContributionEvaluation, error) {
	results := make(map[string]*ContributionEvaluation)

	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, userID := range userIDs {
		wg.Add(1)
		go func(uid string) {
			defer wg.Done()
			evaluation, err := e.EvaluateContribution(ctx, uid, round)
			if err != nil {
				return
			}
			mu.Lock()
			results[uid] = evaluation
			mu.Unlock()
		}(userID)
	}

	wg.Wait()
	return results, nil
}

// GetTopContributors 获取顶级贡献者
func (e *ContributionEvaluator) GetTopContributors(ctx context.Context, limit int) ([]*ContributionEvaluation, error) {
	// 获取所有贡献者（简化实现）
	// 实际应该从数据库获取用户列表
	return []*ContributionEvaluation{}, nil
}

// GetContributionTrend 获取贡献趋势
func (e *ContributionEvaluator) GetContributionTrend(userID string, days int) ([]float64, error) {
	e.mu.RLock()
	history, ok := e.history[userID]
	e.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	// 提取最近几天的趋势
	trend := make([]float64, 0, len(history))
	for _, h := range history {
		trend = append(trend, h.Score)
	}

	return trend, nil
}

// CalculateIncentiveWeight 计算激励权重
// 基于贡献评估结果计算奖励权重
func CalculateIncentiveWeight(evaluation *ContributionEvaluation) float64 {
	if evaluation == nil {
		return 1.0
	}

	// 基础权重
	baseWeight := 1.0

	// 根据总分数调整权重
	scoreBonus := evaluation.TotalScore / 100.0

	// 质量奖励
	qualityBonus := evaluation.DataQualityScore / 100.0 * 0.5

	// 参与度奖励
	participationBonus := evaluation.ParticipationScore / 100.0 * 0.3

	// 最终权重
	weight := baseWeight * (1 + scoreBonus + qualityBonus + participationBonus)

	// 限制最大权重
	if weight > 3.0 {
		weight = 3.0
	}

	return weight
}
