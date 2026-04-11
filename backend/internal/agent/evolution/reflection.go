package evolution

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// ReflectionRepository 接口
// ---------------------------------------------------------------------------

// ReflectionRepository 反思报告的持久化接口
type ReflectionRepository interface {
	Save(ctx context.Context, report *ReflectionReport) error
	GetLatest(ctx context.Context, agentID, userID string) (*ReflectionReport, error)
	ListByAgent(ctx context.Context, agentID, userID string, limit int) ([]ReflectionReport, error)
}

// OutcomeRepository 进化结果记录的持久化接口
type OutcomeRepository interface {
	Save(ctx context.Context, record *OutcomeRecord) error
	ListByAgent(ctx context.Context, agentID, userID string, since time.Time) ([]OutcomeRecord, error)
	MarkRLPublished(ctx context.Context, id string) error
}

// ---------------------------------------------------------------------------
// Reflector 反思模块
// ---------------------------------------------------------------------------

// Reflector 周期性分析进化历史，动态调整反思策略，生成改进建议
//
// 核心逻辑：
//  1. 分析上一个反思周期内的所有 OutcomeRecord
//  2. 计算成功率、平均分变化、主导信号类型、最有效 Gene
//  3. 根据连续成功/失败动态调整下次反思间隔
//  4. 生成改进建议（自然语言），推荐更合适的 EvolveStrategy
//  5. 更新 PersonalityState，影响下一轮进化决策
type Reflector struct {
	reflectRepo ReflectionRepository
	outcomeRepo OutcomeRepository
	logger      *slog.Logger

	minIntervalSec int
	maxIntervalSec int
	baseIntervalSec int
}

// NewReflector 创建反思模块
func NewReflector(
	reflectRepo ReflectionRepository,
	outcomeRepo OutcomeRepository,
	cfg EvolveConfig,
	logger *slog.Logger,
) *Reflector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Reflector{
		reflectRepo:     reflectRepo,
		outcomeRepo:     outcomeRepo,
		logger:          logger,
		minIntervalSec:  cfg.ReflectionMinIntervalSec,
		maxIntervalSec:  cfg.ReflectionMaxIntervalSec,
		baseIntervalSec: cfg.ReflectionIntervalSec,
	}
}

// ---------------------------------------------------------------------------
// 核心方法
// ---------------------------------------------------------------------------

// Reflect 执行一次反思分析，返回报告和更新后的人格状态
//
// isDue 仅在需要执行反思时返回 true，调用者应先调用 IsDue 判断是否到期
func (r *Reflector) Reflect(
	ctx context.Context,
	agentID, userID string,
	personality PersonalityState,
) (*ReflectionReport, PersonalityState, error) {
	// 确定分析周期起点
	periodStart := time.Now().Add(-time.Duration(r.baseIntervalSec) * time.Second)
	latest, err := r.reflectRepo.GetLatest(ctx, agentID, userID)
	if err == nil && latest != nil {
		periodStart = latest.CreatedAt
	}

	outcomes, err := r.outcomeRepo.ListByAgent(ctx, agentID, userID, periodStart)
	if err != nil {
		return nil, personality, fmt.Errorf("reflector: list outcomes: %w", err)
	}

	report := r.buildReport(agentID, userID, periodStart, outcomes, personality)

	if err := r.reflectRepo.Save(ctx, report); err != nil {
		return nil, personality, fmt.Errorf("reflector: save report: %w", err)
	}

	// 更新人格状态
	newPersonality := r.updatePersonality(personality, report)

	r.logger.InfoContext(ctx, "reflector: reflection complete",
		"agent_id", agentID,
		"total_mutations", report.TotalMutations,
		"success_rate", report.SuccessRate,
		"next_reflection_at", report.NextReflectionAt,
		"recommended_strategy", report.RecommendedStrategy,
	)

	return report, newPersonality, nil
}

// IsDue 判断是否到了反思时间
func (r *Reflector) IsDue(
	ctx context.Context,
	agentID, userID string,
	personality PersonalityState,
) (bool, error) {
	latest, err := r.reflectRepo.GetLatest(ctx, agentID, userID)
	if err != nil || latest == nil {
		// 从未反思过，立即触发
		return true, nil
	}
	return time.Now().After(latest.NextReflectionAt), nil
}

// ---------------------------------------------------------------------------
// 报告构建
// ---------------------------------------------------------------------------

// buildReport 从 outcomes 构建反思报告
func (r *Reflector) buildReport(
	agentID, userID string,
	periodStart time.Time,
	outcomes []OutcomeRecord,
	personality PersonalityState,
) *ReflectionReport {
	now := time.Now()
	report := &ReflectionReport{
		ID:          uuid.New().String(),
		AgentID:     agentID,
		UserID:      userID,
		PeriodStart: periodStart,
		PeriodEnd:   now,
		CreatedAt:   now,
	}

	if len(outcomes) == 0 {
		report.Suggestions = []string{"无进化活动，考虑检查信号提取是否正常工作"}
		report.RecommendedStrategy = personality.PreferredStrategy
		report.NextReflectionAt = now.Add(time.Duration(r.baseIntervalSec) * time.Second)
		return report
	}

	// 统计基本指标
	report.TotalMutations = len(outcomes)
	signalFreq := make(map[string]int)
	geneFreq := make(map[string]int)
	var totalScoreDelta float64

	for _, o := range outcomes {
		if o.Accepted {
			report.SuccessCount++
		} else {
			report.FailureCount++
		}
		totalScoreDelta += o.ScoreDelta

		for _, sig := range o.Signals {
			signalFreq[sig.Name]++
		}
		if o.GeneID != "" {
			geneFreq[o.GeneID]++
		}
	}

	report.SuccessRate = float64(report.SuccessCount) / float64(report.TotalMutations)
	report.AvgScoreDelta = totalScoreDelta / float64(report.TotalMutations)

	// Top 信号
	report.TopSignalTypes = topKeys(signalFreq, 5)
	// Top Gene
	report.TopGeneIDs = topKeys(geneFreq, 3)

	// 生成改进建议 + 推荐策略
	report.Suggestions, report.RecommendedStrategy = r.generateSuggestions(report, personality)

	// 动态调整下次反思间隔
	report.NextReflectionAt = r.computeNextInterval(report, personality, now)

	return report
}

// generateSuggestions 基于统计结果生成自然语言建议
func (r *Reflector) generateSuggestions(
	report *ReflectionReport,
	personality PersonalityState,
) ([]string, EvolveStrategy) {
	var suggestions []string
	strategy := personality.PreferredStrategy

	switch {
	case report.SuccessRate >= 0.85:
		suggestions = append(suggestions,
			"进化成功率优秀（≥85%），可以适度提高探索风险，尝试创新型变异",
			"考虑将最成功的 Gene 固化为 Capsule 发布到 Hub",
		)
		strategy = StrategyInnovate

	case report.SuccessRate >= 0.6:
		suggestions = append(suggestions,
			"进化成功率良好（60-84%），维持当前平衡策略",
			"关注失败的变异原因，优化 Gene 的约束条件",
		)
		strategy = StrategyBalanced

	case report.SuccessRate >= 0.3:
		suggestions = append(suggestions,
			"进化成功率偏低（30-59%），建议切换到稳定优先策略",
			"检查 Gene 的 SignalsMatch 是否过于宽泛导致误触发",
			"缩短信号观测窗口，提高 MinFrequency 阈值",
		)
		strategy = StrategyHarden

	default:
		suggestions = append(suggestions,
			"进化成功率严重不足（<30%），切换到仅修复模式",
			"暂停创新型变异，集中修复现有错误",
			"检查 Bifrost 连接和 AI 模型是否正常",
			"考虑回滚最近的变异（使用 EvolutionEvent 记录）",
		)
		strategy = StrategyRepairOnly
	}

	// 平均分变化分析
	if report.AvgScoreDelta < 0 {
		suggestions = append(suggestions,
			fmt.Sprintf("平均分变化为负（%.3f），部分变异可能引入了退化", report.AvgScoreDelta),
			"建议启用 RequireTests 约束，防止无测试保护的变异",
		)
	}

	// 信号多样性分析
	if len(report.TopSignalTypes) > 0 {
		suggestions = append(suggestions,
			fmt.Sprintf("主导信号类型为: %v", report.TopSignalTypes),
		)
	}

	return suggestions, strategy
}

// computeNextInterval 根据成功率动态调整下次反思间隔
//
// 逻辑：
//   - 连续成功 → 延长间隔（最多 maxIntervalSec）
//   - 连续失败 → 缩短间隔（最少 minIntervalSec）
//   - 其余 → 使用 baseIntervalSec
func (r *Reflector) computeNextInterval(
	report *ReflectionReport,
	personality PersonalityState,
	now time.Time,
) time.Time {
	var intervalSec int

	switch {
	case personality.ConsecutiveSuccesses >= 5:
		// 连续多次成功，放慢反思频率
		intervalSec = r.maxIntervalSec
	case personality.ConsecutiveSuccesses >= 3:
		intervalSec = (r.baseIntervalSec + r.maxIntervalSec) / 2
	case personality.ConsecutiveFailures >= 5:
		// 连续多次失败，加速反思
		intervalSec = r.minIntervalSec
	case personality.ConsecutiveFailures >= 3:
		intervalSec = (r.baseIntervalSec + r.minIntervalSec) / 2
	default:
		intervalSec = r.baseIntervalSec
	}

	return now.Add(time.Duration(intervalSec) * time.Second)
}

// ---------------------------------------------------------------------------
// 人格状态更新
// ---------------------------------------------------------------------------

// updatePersonality 根据反思报告更新 Agent 人格状态
func (r *Reflector) updatePersonality(
	current PersonalityState,
	report *ReflectionReport,
) PersonalityState {
	updated := current
	updated.PreferredStrategy = report.RecommendedStrategy
	updated.UpdatedAt = time.Now()

	// 更新连续成功/失败计数
	if report.SuccessRate >= 0.7 {
		updated.ConsecutiveSuccesses++
		updated.ConsecutiveFailures = 0
	} else if report.SuccessRate < 0.4 {
		updated.ConsecutiveFailures++
		updated.ConsecutiveSuccesses = 0
	} else {
		// 中间状态：重置连续计数
		updated.ConsecutiveSuccesses = 0
		updated.ConsecutiveFailures = 0
	}

	// 动态调整风险容忍度
	switch report.RecommendedStrategy {
	case StrategyInnovate:
		updated.RiskTolerance = clamp(current.RiskTolerance+0.05, 0, 1)
	case StrategyRepairOnly, StrategyHarden:
		updated.RiskTolerance = clamp(current.RiskTolerance-0.05, 0, 1)
	}

	// 探索率随成功率提升
	updated.ExplorationRate = clamp(report.SuccessRate*0.3, 0.05, 0.5)

	if len(report.TopSignalTypes) > 0 {
		updated.DominantSignalType = report.TopSignalTypes[0]
	}

	return updated
}

// ---------------------------------------------------------------------------
// 工具函数
// ---------------------------------------------------------------------------

// topKeys 返回 map 中出现频次最高的前 n 个 key
func topKeys(freq map[string]int, n int) []string {
	type kv struct {
		key   string
		count int
	}
	var list []kv
	for k, c := range freq {
		list = append(list, kv{k, c})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].count > list[j].count })

	result := make([]string, 0, n)
	for i, item := range list {
		if i >= n {
			break
		}
		result = append(result, item.key)
	}
	return result
}

// clamp 将 v 限制在 [lo, hi] 区间
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// DefaultPersonalityState 返回初始人格状态
func DefaultPersonalityState() PersonalityState {
	return PersonalityState{
		RiskTolerance:     0.3,
		ExplorationRate:   0.2,
		PreferredStrategy: StrategyBalanced,
		UpdatedAt:         time.Now(),
	}
}
