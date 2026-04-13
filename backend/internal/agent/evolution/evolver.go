package evolution

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// RLSignalPublisher RL 信号发布接口
// ---------------------------------------------------------------------------

// RLSignalPublisher 将进化结果作为 RL 训练信号发布给 rl 模块
// 由 infrastructure 层实现（NATS 发布 / 直接调用 rl.Service）
type RLSignalPublisher interface {
	// PublishOutcome 发布进化结果作为 RL 奖励信号
	PublishOutcome(ctx context.Context, record OutcomeRecord) error
}

// ---------------------------------------------------------------------------
// Evolver 主进化引擎
// ---------------------------------------------------------------------------

// Evolver 实现完整的 GEP 进化循环
//
// 完整循环（一次 Cycle）：
//  1. SignalExtract  — 从日志/用户反馈/指标中提取信号
//  2. GeneSelect     — 基于信号匹配从基因库中选出最合适的 Gene
//  3. MemoryRetrieve — 从记忆图检索相似历史经验（辅助决策）
//  4. MutationBuild  — 生成结构化的 GEP 进化提示词，创建 Mutation 记录
//  5. PromptDeliver  — 将提示词发给 Bifrost AI Gateway（auto）或等待人工审核（review）
//  6. OutcomeRecord  — 记录进化结果，发布 RL 训练信号
//  7. MemoryUpdate   — 将本次经验写入记忆图，执行衰减
//  8. Solidify       — 评估是否满足固化条件，创建 Capsule
//  9. Reflect        — 若反思到期，执行反思分析，更新人格状态
type Evolver struct {
	cfg EvolveConfig

	// 组件
	extractor  *SignalExtractor
	selector   *GeneSelector
	mutEngine  *MutationEngine
	memory     *MemoryGraph
	reflector  *Reflector
	solidifier *Solidifier

	// 仓储
	outcomeRepo OutcomeRepository
	geneRepo    GeneRepository

	// 外部集成
	rlPublisher RLSignalPublisher

	// 运行时状态
	personality PersonalityState
	mu          sync.RWMutex
	running     bool
	stopCh      chan struct{}

	// OpenHarness 安全机制
	circuitBreaker *CircuitBreaker
	stuckDetector  *StuckDetector

	logger *slog.Logger
}

// EvolverDeps 依赖注入容器（避免构造函数参数过多）
type EvolverDeps struct {
	GeneRepo       GeneRepository
	EventRepo      EvolutionEventRepository
	MutationRepo   MutationRepository
	MemoryRepo     MemoryGraphRepository
	ReflectRepo    ReflectionRepository
	OutcomeRepo    OutcomeRepository
	CapsuleRepo    CapsuleRepository
	RLPublisher    RLSignalPublisher
	HubURL         string
	Logger         *slog.Logger
}

// NewEvolver 创建主进化引擎
func NewEvolver(cfg EvolveConfig, deps EvolverDeps) *Evolver {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	sigCfg := SignalExtractorConfig{
		WindowSec:    cfg.SignalWindowSec,
		MinFrequency: cfg.SignalMinFreq,
		MaxSignals:   20,
	}

	return &Evolver{
		cfg:         cfg,
		extractor:   NewSignalExtractor(sigCfg, logger),
		selector:    NewGeneSelector(deps.GeneRepo, logger),
		mutEngine:   NewMutationEngine(deps.EventRepo, deps.MutationRepo, cfg.BifrostURL, cfg.MutationModel, logger),
		memory:      NewMemoryGraph(deps.MemoryRepo, cfg.MemoryMaxNodes, cfg.MemoryDecayRate, logger),
		reflector:   NewReflector(deps.ReflectRepo, deps.OutcomeRepo, cfg, logger),
		solidifier:  NewSolidifier(deps.CapsuleRepo, deps.GeneRepo, deps.HubURL, cfg, logger),
		outcomeRepo: deps.OutcomeRepo,
		geneRepo:    deps.GeneRepo,
		rlPublisher: deps.RLPublisher,
		personality:    DefaultPersonalityState(),
		stopCh:         make(chan struct{}),
		circuitBreaker: NewCircuitBreaker(cfg.MaxConsecutiveFailures, cfg.MaxCompactionFailures),
		stuckDetector:  NewStuckDetector(),
		logger:         logger,
	}
}

// ---------------------------------------------------------------------------
// 单次进化循环
// ---------------------------------------------------------------------------

// CycleInput 进化循环的输入参数
type CycleInput struct {
	AgentID        string
	UserID         string
	LogContent     string
	UserFeedbacks  []string
	Metrics        map[string]float64
	EnvFingerprint string // 若为空则自动计算
	SkillIDs       []string
	ModelName      string
	// ScoreBefore 进化前的综合评分（由调用方评估）
	ScoreBefore float64
}

// CycleOutput 进化循环的输出结果
type CycleOutput struct {
	Signals          []Signal
	SelectedGene     *GeneMatchResult
	Mutation         *MutationResult
	Outcome          *OutcomeRecord
	Capsule          *Capsule
	ReflectionReport *ReflectionReport
	Skipped          bool   // 若为 true，表示本轮未触发进化（无信号或无匹配 Gene）
	SkipReason       string
}

// Cycle 执行一次完整的进化循环
// scoreBefore 由调用方提供（从 feedback 聚合或 metric 评估），
// scoreAfter 在收到 AI 执行结果后由调用方通过 RecordOutcome 更新。
func (e *Evolver) Cycle(ctx context.Context, input CycleInput) (*CycleOutput, error) {
	out := &CycleOutput{}

	// OpenHarness: circuit breaker check
	if e.circuitBreaker.IsTripped() {
		out.Skipped = true
		out.SkipReason = "circuit breaker tripped"
		e.logger.WarnContext(ctx, "evolver: cycle blocked by circuit breaker",
			"agent_id", input.AgentID,
			"state", e.circuitBreaker.State(),
		)
		return out, nil
	}

	// OpenHarness: checkpoint for stuck detection
	e.stuckDetector.Checkpoint("running", "cycle")

	e.logger.InfoContext(ctx, "evolver: cycle start",
		"agent_id", input.AgentID,
		"strategy", e.currentStrategy(),
	)

	// ── 1. 信号提取 ───────────────────────────────────────────────────────
	signals := e.extractor.Extract(
		ctx,
		input.AgentID, input.UserID,
		input.LogContent,
		input.UserFeedbacks,
		input.Metrics,
	)
	out.Signals = signals

	if len(signals) == 0 {
		out.Skipped = true
		out.SkipReason = "no signals detected"
		e.logger.InfoContext(ctx, "evolver: cycle skipped - no signals", "agent_id", input.AgentID)
		return out, nil
	}

	// ── 2. 基因选择 ───────────────────────────────────────────────────────
	envFP := input.EnvFingerprint
	if envFP == "" {
		envFP = ComputeEnvFingerprint(input.AgentID, input.SkillIDs, input.ModelName)
	}

	match, err := e.selector.Select(ctx, signals, input.AgentID, input.UserID, envFP, e.cfg)
	if err != nil {
		return nil, fmt.Errorf("evolver: gene select: %w", err)
	}
	out.SelectedGene = match

	if match == nil {
		out.Skipped = true
		out.SkipReason = "no matching gene found"
		e.logger.InfoContext(ctx, "evolver: cycle skipped - no matching gene",
			"signals", SignalNames(signals))
		return out, nil
	}

	// ── 3. 记忆检索（辅助）────────────────────────────────────────────────
	similarMemories, memErr := e.memory.FindSimilar(
		ctx, input.AgentID, input.UserID,
		signals, match.Gene,
		e.cfg.MemorySimilarityK,
	)
	if memErr != nil {
		e.logger.WarnContext(ctx, "evolver: memory retrieval failed", "error", memErr)
	}
	if len(similarMemories) > 0 {
		e.logger.InfoContext(ctx, "evolver: similar memories found",
			"count", len(similarMemories),
			"top_outcome", similarMemories[0].Outcome,
		)
	}

	// ── 4. 变异构建 ───────────────────────────────────────────────────────
	mutResult, err := e.mutEngine.Build(ctx, signals, match, input.AgentID, input.UserID, e.cfg)
	if err != nil {
		return nil, fmt.Errorf("evolver: mutation build: %w", err)
	}
	out.Mutation = mutResult

	// ── 5. 结果记录（初始化，等待外部 RecordOutcome 调用填写真实评分） ────
	outcome := &OutcomeRecord{
		ID:          uuid.New().String(),
		AgentID:     input.AgentID,
		UserID:      input.UserID,
		Signals:     signals,
		GeneID:      match.Gene.ID,
		Category:    match.Gene.Category,
		MutationID:  mutResult.Mutation.ID,
		ScoreBefore: input.ScoreBefore,
		ScoreAfter:  input.ScoreBefore, // 暂时与 before 相同，等 RecordOutcome 更新
		RLReward:    0,
	}

	if err := e.outcomeRepo.Save(ctx, outcome); err != nil {
		e.logger.WarnContext(ctx, "evolver: save outcome failed", "error", err)
	}
	out.Outcome = outcome

	// ── 6. 记忆图更新 + 衰减 ─────────────────────────────────────────────
	// 此时结果尚未确定，outcome 状态暂为 "partial"
	// 真实记忆节点将在 RecordOutcome 完成后通过 UpdateMemory 写入
	go func() {
		bgCtx := context.Background()
		if err := e.memory.Decay(bgCtx, input.AgentID, input.UserID); err != nil {
			e.logger.WarnContext(bgCtx, "evolver: memory decay failed", "error", err)
		}
	}()

	// ── 7. 反思（若到期）─────────────────────────────────────────────────
	isDue, _ := e.reflector.IsDue(ctx, input.AgentID, input.UserID, e.currentPersonality())
	if isDue {
		report, newPersonality, reflErr := e.reflector.Reflect(
			ctx, input.AgentID, input.UserID, e.currentPersonality(),
		)
		if reflErr != nil {
			e.logger.WarnContext(ctx, "evolver: reflection failed", "error", reflErr)
		} else {
			out.ReflectionReport = report
			e.setPersonality(newPersonality)
			// 反思可能调整进化策略，更新配置
			e.mu.Lock()
			e.cfg.Strategy = newPersonality.PreferredStrategy
			e.mu.Unlock()
		}
	}

	e.logger.InfoContext(ctx, "evolver: cycle complete",
		"agent_id", input.AgentID,
		"gene_name", match.Gene.Name,
		"mutation_id", mutResult.Mutation.ID,
		"needs_review", mutResult.NeedsReview,
	)

	return out, nil
}

// RecordOutcome 记录进化执行结果（在 AI 完成代码修改后调用）
//
// 调用时机：
//   - 用户在 review 模式确认执行结果后
//   - auto 模式下 AI 完成执行后
//
// scoreDelta 为实际的评分变化（正值为改善，负值为退化）
func (e *Evolver) RecordOutcome(
	ctx context.Context,
	outcomeID string,
	agentID, userID string,
	accepted bool,
	scoreAfter float64,
	gene Gene,
	signals []Signal,
	envFingerprint string,
) error {
	// 更新 Mutation 记录
	_ = e.mutEngine.RecordOutcome(ctx, outcomeID, accepted, 0, scoreAfter)

	// 更新 OutcomeRecord（通过仓储直接更新）
	// 此处简化：在实际实现中 OutcomeRepository 应有 Update 方法
	// 计算 RL 奖励
	rlReward := e.computeRLReward(accepted, scoreAfter-gene.SuccessRate, signals)

	record := OutcomeRecord{
		ID:          outcomeID,
		AgentID:     agentID,
		UserID:      userID,
		Signals:     signals,
		GeneID:      gene.ID,
		Category:    gene.Category,
		MutationID:  outcomeID,
		ScoreAfter:  scoreAfter,
		ScoreDelta:  scoreAfter - gene.SuccessRate,
		Accepted:    accepted,
		RLReward:    rlReward,
		RLPublished: false,
	}

	// 发布 RL 训练信号
	if e.rlPublisher != nil {
		if err := e.rlPublisher.PublishOutcome(ctx, record); err != nil {
			e.logger.WarnContext(ctx, "evolver: rl publish failed", "error", err)
		} else {
			_ = e.outcomeRepo.MarkRLPublished(ctx, outcomeID)
		}
	}

	// 写入记忆图
	outcomeStr := "failure"
	if accepted {
		outcomeStr = "success"
	}
	if _, err := e.memory.AddNode(
		ctx, agentID, userID,
		signals, gene, outcomeStr, record.ScoreDelta, envFingerprint,
	); err != nil {
		e.logger.WarnContext(ctx, "evolver: add memory node failed", "error", err)
	}

	// 更新 Gene 成功率
	newRate := e.updateGeneSuccessRate(gene, accepted)
	_ = e.geneRepo.UpdateSuccessRate(ctx, gene.ID, newRate)

	// 尝试固化
	if _, solidErr := e.solidifier.TrySolidify(ctx, gene, record, map[string]interface{}{
		"score_after":  scoreAfter,
		"score_delta":  record.ScoreDelta,
		"accepted":     accepted,
	}); solidErr != nil {
		e.logger.WarnContext(ctx, "evolver: solidify failed", "error", solidErr)
	}

	// OpenHarness: circuit breaker + personality tracking
	if accepted {
		e.circuitBreaker.RecordSuccess()
		e.incrementConsecutiveSuccesses()
	} else {
		e.circuitBreaker.RecordFailure(ctx, e.logger)
		e.incrementConsecutiveFailures()
	}

	e.stuckDetector.Checkpoint("idle", "")

	return nil
}

// ---------------------------------------------------------------------------
// Loop 模式（后台守护进程）
// ---------------------------------------------------------------------------

// LoopInput 用于 loop 模式的输入数据提供函数
// 每次循环前调用，动态获取最新数据
type LoopInput func(ctx context.Context) (*CycleInput, error)

// Start 启动后台进化循环（loop 模式）
// 每隔 cfg.LoopIntervalSec 秒执行一次 Cycle
func (e *Evolver) Start(ctx context.Context, loopInput LoopInput) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("evolver: already running")
	}
	e.running = true
	e.stopCh = make(chan struct{})
	e.mu.Unlock()

	go func() {
		ticker := time.NewTicker(time.Duration(e.cfg.LoopIntervalSec) * time.Second)
		defer ticker.Stop()

		// OpenHarness: stuck detection recovery
		if stuck, lastStep := e.stuckDetector.Detect(); stuck {
			e.logger.WarnContext(ctx, "evolver: stuck detected from previous execution",
				"last_step", lastStep,
			)
			prevStatus, prevStep := e.stuckDetector.Recover()
			e.circuitBreaker.RecordFailure(ctx, e.logger)
			e.incrementConsecutiveFailures()
			e.logger.InfoContext(ctx, "evolver: recovered from stuck state",
				"prev_status", prevStatus,
				"prev_step", prevStep,
			)
		}

		e.logger.InfoContext(ctx, "evolver: loop started",
			"interval_sec", e.cfg.LoopIntervalSec,
			"strategy", e.cfg.Strategy,
		)

		for {
			select {
			case <-e.stopCh:
				e.stuckDetector.Checkpoint("idle", "")
				e.logger.InfoContext(ctx, "evolver: loop stopped")
				return
			case <-ctx.Done():
				e.stuckDetector.Checkpoint("idle", "")
				e.logger.InfoContext(ctx, "evolver: loop context cancelled")
				return
			case <-ticker.C:
				input, err := loopInput(ctx)
				if err != nil {
					e.logger.ErrorContext(ctx, "evolver: loop input error", "error", err)
					e.circuitBreaker.RecordFailure(ctx, e.logger)
					continue
				}
				if input == nil {
					continue
				}

				if _, err := e.Cycle(ctx, *input); err != nil {
					e.logger.ErrorContext(ctx, "evolver: cycle error", "error", err)
					e.circuitBreaker.RecordFailure(ctx, e.logger)
					e.incrementConsecutiveFailures()
				}
			}
		}
	}()

	return nil
}

// Stop 停止后台进化循环
func (e *Evolver) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running {
		close(e.stopCh)
		e.running = false
	}
}

// IsRunning 返回当前是否在后台运行
func (e *Evolver) IsRunning() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.running
}

// SetStrategy 动态切换进化策略（线程安全）
func (e *Evolver) SetStrategy(strategy EvolveStrategy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.Strategy = strategy
	e.logger.Info("evolver: strategy updated", "new_strategy", strategy)
}

// SetMode 动态切换进化模式
func (e *Evolver) SetMode(mode EvolveMode) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.Mode = mode
}

// ---------------------------------------------------------------------------
// 辅助方法
// ---------------------------------------------------------------------------

// computeRLReward 根据进化结果计算 RL 奖励信号
// 奖励函数设计参考 rl 模块的 CompositeReward
func (e *Evolver) computeRLReward(accepted bool, scoreDelta float64, signals []Signal) float64 {
	reward := 0.0

	// 基础奖励：是否被接受
	if accepted {
		reward += 1.0
	} else {
		reward -= 0.5
	}

	// 分数变化奖励
	reward += scoreDelta * 2.0

	// 修复关键问题额外加分
	for _, sig := range signals {
		if sig.Severity == SignalSeverityCritical && accepted {
			reward += 0.5
		}
	}

	// 裁剪到 [-2, 2]
	return clamp(reward, -2, 2)
}

// updateGeneSuccessRate 指数移动平均更新 Gene 成功率
func (e *Evolver) updateGeneSuccessRate(gene Gene, accepted bool) float64 {
	alpha := 0.1 // 学习率
	newObs := 0.0
	if accepted {
		newObs = 1.0
	}
	return gene.SuccessRate*(1-alpha) + newObs*alpha
}

// currentStrategy 线程安全地读取当前策略
func (e *Evolver) currentStrategy() EvolveStrategy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg.Strategy
}

// currentPersonality 线程安全地读取人格状态
func (e *Evolver) currentPersonality() PersonalityState {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.personality
}

// setPersonality 线程安全地更新人格状态
func (e *Evolver) setPersonality(p PersonalityState) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.personality = p
}

// incrementConsecutiveSuccesses 增加连续成功次数并重置失败次数
func (e *Evolver) incrementConsecutiveSuccesses() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.personality.ConsecutiveSuccesses++
	e.personality.ConsecutiveFailures = 0
	e.personality.UpdatedAt = time.Now()
}

// incrementConsecutiveFailures 增加连续失败次数并重置成功次数
func (e *Evolver) incrementConsecutiveFailures() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.personality.ConsecutiveFailures++
	e.personality.ConsecutiveSuccesses = 0
	e.personality.UpdatedAt = time.Now()
}
