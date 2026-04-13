// Package evolution provides EvoMap-equivalent agent evolution system
// 实现 EvoMap GEP (Genome Evolution Protocol) 等效的 Agent 自动进化系统
//
// 核心概念（对应 GEP 协议）:
//   - Gene（基因）   — 可复用的进化策略，描述何时以及如何变异
//   - Signal（信号） — 从运行日志、用户反馈、指标中提取的进化触发器
//   - Mutation（变异）— 实际的进化动作：repair / optimize / innovate
//   - Capsule（胶囊）— 固化的成功经验，可共享到 Hub 技能库
//   - MemoryGraph  — 存储历史进化经验，支持相似性检索
//   - Reflection   — 周期性反思，动态调整进化策略
//
// 设计原则:
//   - 不修改源代码，只生成进化提示词，由外部 AI（Claude / AIZC）执行
//   - 每个进化事件都可审计，支持回滚
//   - 每个用户的进化资产严格隔离（UserID 分区）
//   - 成功的 Gene / Capsule 可发布到 Hub 供其他用户复用
//   - 进化结果作为 RL 训练信号反馈到 backend/internal/rl 模块
package evolution

import (
	"time"
)

// AgentSnapshot represents a snapshot of an agent's config at a given point in time
// 对应 EvoMap 的 Ratchet 快照 - 只有更好的版本才会被保留
type AgentSnapshot struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID     string    `json:"agent_id" gorm:"index;not null"`
	Version     int       `json:"version" gorm:"not null"`
	ConfigJSON  string    `json:"config_json" gorm:"type:text"`   // serialized AgentConfig
	Score       float64   `json:"score" gorm:"default:0"`         // 综合评分
	Accepted    bool      `json:"accepted" gorm:"default:false"`  // 是否被 Ratchet 接受
	Reason      string    `json:"reason"`                         // 接受/拒绝原因
	FeedbackIDs string    `json:"feedback_ids" gorm:"type:text"`  // 关联的 feedback ID 列表(逗号分隔)
	CreatedAt   time.Time `json:"created_at"`
}

// TableName sets the GORM table name
func (AgentSnapshot) TableName() string {
	return "agent_snapshots"
}

// EvolutionEvent records each evolution cycle result
// 对应 EvoMap 的进化事件日志
type EvolutionEvent struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID       string    `json:"agent_id" gorm:"index"`
	SkillID       string    `json:"skill_id" gorm:"index"` // 被进化的技能
	EventType     string    `json:"event_type"`            // skill_score_update / skill_promoted / agent_config_update / mutation
	OldScore      float64   `json:"old_score"`
	NewScore      float64   `json:"new_score"`
	Accepted      bool      `json:"accepted"`
	Detail        string    `json:"detail" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at"`
}

// TableName sets the GORM table name
func (EvolutionEvent) TableName() string {
	return "evolution_events"
}

// EvolutionConfig defines parameters for the evolution engine
type EvolutionConfig struct {
	// Ratchet parameters
	MinScoreImprovement float64 `json:"min_score_improvement"` // 最小分数改进阈值, default 0.05
	PromotionStreak     int     `json:"promotion_streak"`      // 连续成功多少次才推广, default 5
	MinFeedbackCount    int     `json:"min_feedback_count"`    // 最少需要多少条 feedback 才触发进化, default 3

	// Evolution loop parameters
	EnableAutoMutation  bool    `json:"enable_auto_mutation"`  // 是否启用自动变异（调整 skill config）
	MutationModel       string  `json:"mutation_model"`        // 调用哪个模型来生成变异建议
	BifrostURL          string  `json:"bifrost_url"`           // Bifrost AI Gateway URL

	// Scoring weights
	SuccessRateWeight   float64 `json:"success_rate_weight"`   // 成功率权重, default 0.6
	AvgScoreWeight      float64 `json:"avg_score_weight"`      // 平均分权重, default 0.4
}

// DefaultEvolutionConfig returns sensible defaults
func DefaultEvolutionConfig() EvolutionConfig {
	return EvolutionConfig{
		MinScoreImprovement: 0.05,
		PromotionStreak:     5,
		MinFeedbackCount:    3,
		EnableAutoMutation:  false,
		MutationModel:       "gpt-4o-mini",
		BifrostURL:          "http://gaas-bifrost:8080",
		SuccessRateWeight:   0.6,
		AvgScoreWeight:      0.4,
	}
}

// FeedbackSummary is a lightweight view of feedback used for scoring
type FeedbackSummary struct {
	SkillID      string  `json:"skill_id"`
	TotalCount   int     `json:"total_count"`
	SuccessCount int     `json:"success_count"`
	AvgScore     float64 `json:"avg_score"`
	LastScore    float64 `json:"last_score"`
}

// ComputeCompositeScore computes the composite score from a FeedbackSummary
func (f *FeedbackSummary) ComputeCompositeScore(cfg EvolutionConfig) float64 {
	if f.TotalCount == 0 {
		return 0
	}
	successRate := float64(f.SuccessCount) / float64(f.TotalCount)
	return successRate*cfg.SuccessRateWeight + f.AvgScore*cfg.AvgScoreWeight
}

// SkillEvolutionStatus holds real-time evolution state for a skill
// 对应 EvoMap 的 GeneCapsule 实时状态
type SkillEvolutionStatus struct {
	SkillID       string  `json:"skill_id"`
	SkillName     string  `json:"skill_name"`
	Generation    int     `json:"generation"`
	SuccessCount  int     `json:"success_count"`
	FailureCount  int     `json:"failure_count"`
	AvgScore      float64 `json:"avg_score"`
	SuccessStreak int     `json:"success_streak"`
	Promoted      bool    `json:"promoted"`
	ParentSkillID string  `json:"parent_skill_id,omitempty"`
}

// ---------------------------------------------------------------------------
// GEP 核心类型 — 以下是对 GEP 协议的完整 Go 实现
// ---------------------------------------------------------------------------

// MutationCategory 变异类型，对应 GEP 中 repair / optimize / innovate
type MutationCategory string

const (
	// MutationRepair 修复型：修复已知错误、消除反复出现的故障
	MutationRepair MutationCategory = "repair"
	// MutationOptimize 优化型：在稳定基础上提升性能
	MutationOptimize MutationCategory = "optimize"
	// MutationInnovate 创新型：探索新能力，引入新特性
	MutationInnovate MutationCategory = "innovate"
)

// SignalSource 信号来源
type SignalSource string

const (
	SignalSourceLog      SignalSource = "log"      // 日志文件
	SignalSourceUser     SignalSource = "user"     // 用户反馈
	SignalSourceMetric   SignalSource = "metric"   // 监控指标
	SignalSourceExternal SignalSource = "external" // 外部系统
)

// SignalSeverity 信号严重程度
type SignalSeverity string

const (
	SignalSeverityLow      SignalSeverity = "low"
	SignalSeverityMedium   SignalSeverity = "medium"
	SignalSeverityHigh     SignalSeverity = "high"
	SignalSeverityCritical SignalSeverity = "critical"
)

// EvolveStrategy 进化策略
type EvolveStrategy string

const (
	// StrategyBalanced 平衡策略：均衡 repair/optimize/innovate
	StrategyBalanced EvolveStrategy = "balanced"
	// StrategyInnovate 创新优先：优先探索新能力
	StrategyInnovate EvolveStrategy = "innovate"
	// StrategyHarden 稳定优先：优先强化已有能力
	StrategyHarden EvolveStrategy = "harden"
	// StrategyRepairOnly 仅修复：只处理故障，不引入新变化
	StrategyRepairOnly EvolveStrategy = "repair-only"
)

// EvolveMode 进化运行模式
type EvolveMode string

const (
	// EvolveModeLoop 循环模式：后台守护进程自动执行
	EvolveModeLoop EvolveMode = "loop"
	// EvolveModeReview 审核模式：生成提示词后等待人工确认
	EvolveModeReview EvolveMode = "review"
	// EvolveModeOnce 单次模式：执行一次进化循环后退出
	EvolveModeOnce EvolveMode = "once"
)

// GeneConstraints 基因约束条件
type GeneConstraints struct {
	// MaxTokensPerMutation 单次变异最大 token 消耗
	MaxTokensPerMutation int `json:"max_tokens_per_mutation"`
	// RequireTests 变异后是否必须通过测试
	RequireTests bool `json:"require_tests"`
	// ForbiddenPatterns 禁止出现的代码模式（正则列表）
	ForbiddenPatterns []string `json:"forbidden_patterns"`
	// EnvFingerprint 适用的环境指纹（为空表示通用）
	EnvFingerprint string `json:"env_fingerprint,omitempty"`
	// CooldownSeconds 同一 Agent 重复应用此 Gene 的冷却时间（秒）
	CooldownSeconds int `json:"cooldown_seconds"`
}

// Gene 基因 — GEP 协议的核心单元，描述一条可复用的进化策略
// 对应 EvoMap 的 Gene 概念
type Gene struct {
	ID   string `json:"id" gorm:"primaryKey;type:uuid"`
	Type string `json:"type" gorm:"default:Gene"` // 固定为 "Gene"

	// 分类：repair / optimize / innovate
	Category MutationCategory `json:"category" gorm:"not null"`

	// 所属用户（为空表示公共基因库）
	UserID string `json:"user_id" gorm:"index"`

	// 名称和描述
	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`

	// signals_match：触发此 Gene 的信号名称列表
	// 例如: ["recurring_error", "errsig:connection_timeout"]
	SignalsMatch []string `json:"signals_match" gorm:"serializer:json"`

	// strategy：执行步骤的自然语言描述列表
	// 例如: ["analyze root cause", "add retry logic with exponential backoff"]
	Strategy []string `json:"strategy" gorm:"serializer:json"`

	// constraints：执行约束
	Constraints GeneConstraints `json:"constraints" gorm:"serializer:json"`

	// validation：验证检查列表
	// 例如: ["error rate drops below 1%", "unit tests pass"]
	Validation []string `json:"validation" gorm:"serializer:json"`

	// epigenetic_marks：标记此 Gene 的上下文标签
	// 例如: ["production-safe", "requires-review", "high-impact"]
	EpigeneticMarks []string `json:"epigenetic_marks" gorm:"serializer:json"`

	// AssetID：关联的 Hub 技能 / MCP 资产（可选）
	AssetID string `json:"asset_id,omitempty"`

	// 统计信息
	SuccessRate float64 `json:"success_rate" gorm:"default:0"`
	UsageCount  int     `json:"usage_count" gorm:"default:0"`

	// 版本和时间
	Version   int       `json:"version" gorm:"default:1"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName GORM 表名
func (Gene) TableName() string { return "evolution_genes" }

// Signal 进化信号 — 从各种来源提取的触发事件
// 对应 GEP 的 Signal 概念，不持久化，仅在内存中流转
type Signal struct {
	// Name 信号规范名，如 recurring_error / user_feature_request / capability_gap
	Name string `json:"name"`

	// Source 信号来源
	Source SignalSource `json:"source"`

	// Severity 严重程度
	Severity SignalSeverity `json:"severity"`

	// RawTag 原始标签（如 "errsig:connection_timeout"）
	RawTag string `json:"raw_tag,omitempty"`

	// Payload 信号携带的上下文数据
	Payload map[string]interface{} `json:"payload"`

	// Frequency 在观测窗口内出现次数
	Frequency int `json:"frequency"`

	// AgentID 产生此信号的 Agent
	AgentID string `json:"agent_id"`

	// UserID 信号归属用户
	UserID string `json:"user_id"`

	Timestamp time.Time `json:"timestamp"`
}

// Mutation 变异记录 — 记录一次实际发生的进化动作
type Mutation struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid"`

	// 变异类型
	Category MutationCategory `json:"category" gorm:"not null"`

	// 触发此变异的信号列表（序列化为 JSON）
	TriggerSignals []string `json:"trigger_signals" gorm:"serializer:json"`

	// 使用的 Gene
	GeneID   string `json:"gene_id" gorm:"index"`
	GeneName string `json:"gene_name"`

	// 生成的进化提示词（发送给 AI 执行）
	Prompt string `json:"prompt" gorm:"type:text"`

	// 执行状态: pending / approved / executing / succeeded / failed / rolled_back
	Status string `json:"status" gorm:"default:pending"`

	// 关联的 EvolutionEvent ID
	EventID string `json:"event_id" gorm:"index"`

	AgentID string `json:"agent_id" gorm:"index"`
	UserID  string `json:"user_id" gorm:"index"`

	CreatedAt   time.Time  `json:"created_at"`
	ExecutedAt  *time.Time `json:"executed_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TableName GORM 表名
func (Mutation) TableName() string { return "evolution_mutations" }

// Capsule 胶囊 — 固化的成功进化经验，可共享到 Hub 技能库
// 对应 GEP 的 Capsule 概念
type Capsule struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid"`

	// 来源：从哪个 Gene / EvolutionEvent 固化而来
	SourceGeneID  string `json:"source_gene_id"`
	SourceEventID string `json:"source_event_id"`

	// 归属
	UserID  string `json:"user_id" gorm:"index"`
	AgentID string `json:"agent_id" gorm:"index"`

	// 内容
	Name        string           `json:"name" gorm:"not null"`
	Description string           `json:"description"`
	Category    MutationCategory `json:"category"`

	// 完整快照：固化时的 Gene 内容
	GeneSnapshot Gene `json:"gene_snapshot" gorm:"serializer:json"`

	// 验证证据：固化时的指标快照
	ValidationEvidence map[string]interface{} `json:"validation_evidence" gorm:"serializer:json"`

	// 共享状态
	IsPublic   bool   `json:"is_public" gorm:"default:false"`
	HubAssetID string `json:"hub_asset_id,omitempty"` // 发布到 Hub 后的资产 ID

	// 统计
	Downloads   int     `json:"downloads" gorm:"default:0"`
	ApplyCount  int     `json:"apply_count" gorm:"default:0"`
	SuccessRate float64 `json:"success_rate" gorm:"default:0"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName GORM 表名
func (Capsule) TableName() string { return "evolution_capsules" }

// MemoryNode 记忆图节点 — 记忆图中的单个历史经验节点
type MemoryNode struct {
	ID string `json:"id" gorm:"primaryKey;type:uuid"`

	// 归属
	AgentID string `json:"agent_id" gorm:"index;not null"`
	UserID  string `json:"user_id" gorm:"index;not null"`

	// 信号摘要：触发此经验的信号描述
	SignalSummary string `json:"signal_summary"`

	// 应用的 Gene
	GeneID   string           `json:"gene_id"`
	Category MutationCategory `json:"category"`

	// 结果
	Outcome      string  `json:"outcome"` // "success" / "failure" / "partial"
	ScoreDelta   float64 `json:"score_delta"`
	DetailsJSON  string  `json:"details_json" gorm:"type:text"`

	// 环境指纹（用于防止在相同环境重复应用失败的 Gene）
	EnvFingerprint string `json:"env_fingerprint"`

	// 向量嵌入（用于相似性检索，存为 JSON 数组）
	EmbeddingJSON string `json:"embedding_json" gorm:"type:text"`

	// 衰减权重：随时间降低旧经验的影响力，初始为 1.0
	Weight float64 `json:"weight" gorm:"default:1.0"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName GORM 表名
func (MemoryNode) TableName() string { return "evolution_memory_nodes" }

// PersonalityState Agent 人格状态 — 影响进化偏好和决策倾向
// 随进化历史动态调整
type PersonalityState struct {
	// RiskTolerance 风险容忍度 [0.0, 1.0]，高则倾向 innovate，低则倾向 repair
	RiskTolerance float64 `json:"risk_tolerance"`

	// ExplorationRate 探索率 [0.0, 1.0]，类似 RL 的 epsilon
	ExplorationRate float64 `json:"exploration_rate"`

	// PreferredStrategy 当前偏好的进化策略
	PreferredStrategy EvolveStrategy `json:"preferred_strategy"`

	// ConsecutiveSuccesses 连续成功次数（用于动态调整 reflection 间隔）
	ConsecutiveSuccesses int `json:"consecutive_successes"`

	// ConsecutiveFailures 连续失败次数
	ConsecutiveFailures int `json:"consecutive_failures"`

	// DominantSignalType 最近最常出现的信号类型
	DominantSignalType string `json:"dominant_signal_type"`

	UpdatedAt time.Time `json:"updated_at"`
}

// EvolveConfig 主进化引擎配置
type EvolveConfig struct {
	// 基础 Ratchet 参数（保持向后兼容）
	MinScoreImprovement float64 `json:"min_score_improvement"`
	PromotionStreak     int     `json:"promotion_streak"`
	MinFeedbackCount    int     `json:"min_feedback_count"`

	// GEP 进化参数
	Strategy          EvolveStrategy `json:"strategy"`
	Mode              EvolveMode     `json:"mode"`
	LoopIntervalSec   int            `json:"loop_interval_sec"`   // loop 模式的轮询间隔（秒）
	SignalWindowSec   int            `json:"signal_window_sec"`   // 信号提取的时间窗口（秒）
	SignalMinFreq     int            `json:"signal_min_freq"`     // 信号最小出现频次才触发进化
	MaxMutationsPerLoop int          `json:"max_mutations_per_loop"` // 每次循环最多执行的变异数

	// 记忆图参数
	MemoryDecayRate     float64 `json:"memory_decay_rate"`     // 记忆衰减率 [0,1]，每轮乘以此系数
	MemoryMaxNodes      int     `json:"memory_max_nodes"`      // 记忆图最大节点数
	MemorySimilarityK   int     `json:"memory_similarity_k"`   // 检索最相似的 K 个节点

	// 反思参数
	ReflectionIntervalSec    int `json:"reflection_interval_sec"`    // 基础反思间隔（秒）
	ReflectionMaxIntervalSec int `json:"reflection_max_interval_sec"` // 最大反思间隔（连续成功时）
	ReflectionMinIntervalSec int `json:"reflection_min_interval_sec"` // 最小反思间隔（连续失败时）

	// 固化参数
	SolidifyThreshold    float64 `json:"solidify_threshold"`    // 触发固化的成功率阈值
	SolidifyMinApplyCount int    `json:"solidify_min_apply_count"` // 触发固化的最少应用次数

	// AI 模型参数
	EnableAutoMutation bool   `json:"enable_auto_mutation"`
	MutationModel      string `json:"mutation_model"`
	BifrostURL         string `json:"bifrost_url"`

	// Ratchet 评分权重
	SuccessRateWeight float64 `json:"success_rate_weight"`
	AvgScoreWeight    float64 `json:"avg_score_weight"`

	// Circuit breaker 参数 (OpenHarness)
	MaxConsecutiveFailures int `json:"max_consecutive_failures"` // 默认 3
	MaxCompactionFailures  int `json:"max_compaction_failures"`  // 默认 3
}

// DefaultEvolveConfig 返回合理的默认配置
func DefaultEvolveConfig() EvolveConfig {
	return EvolveConfig{
		MinScoreImprovement:      0.05,
		PromotionStreak:          5,
		MinFeedbackCount:         3,
		Strategy:                 StrategyBalanced,
		Mode:                     EvolveModeReview,
		LoopIntervalSec:          300,  // 5 分钟
		SignalWindowSec:          3600, // 1 小时
		SignalMinFreq:            3,
		MaxMutationsPerLoop:      3,
		MemoryDecayRate:          0.95,
		MemoryMaxNodes:           500,
		MemorySimilarityK:        5,
		ReflectionIntervalSec:    3600,  // 1 小时
		ReflectionMaxIntervalSec: 86400, // 24 小时
		ReflectionMinIntervalSec: 600,   // 10 分钟
		SolidifyThreshold:        0.85,
		SolidifyMinApplyCount:    10,
		EnableAutoMutation:       false,
		MutationModel:            "claude-3-5-haiku-20241022",
		BifrostURL:               "http://gaas-bifrost:8080",
		SuccessRateWeight:        0.6,
		AvgScoreWeight:           0.4,
		MaxConsecutiveFailures:   3,
		MaxCompactionFailures:    3,
	}
}

// ReflectionReport 反思报告 — 周期性分析进化效果的输出
type ReflectionReport struct {
	ID      string `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID string `json:"agent_id" gorm:"index"`
	UserID  string `json:"user_id" gorm:"index"`

	// 统计周期
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`

	// 周期内统计
	TotalMutations   int     `json:"total_mutations"`
	SuccessCount     int     `json:"success_count"`
	FailureCount     int     `json:"failure_count"`
	SuccessRate      float64 `json:"success_rate"`
	AvgScoreDelta    float64 `json:"avg_score_delta"`

	// 主导信号类型
	TopSignalTypes []string `json:"top_signal_types" gorm:"serializer:json"`

	// 最有效的 Gene
	TopGeneIDs []string `json:"top_gene_ids" gorm:"serializer:json"`

	// 反思建议（自然语言）
	Suggestions []string `json:"suggestions" gorm:"serializer:json"`

	// 建议调整的进化策略
	RecommendedStrategy EvolveStrategy `json:"recommended_strategy"`

	// 下次反思时间
	NextReflectionAt time.Time `json:"next_reflection_at"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName GORM 表名
func (ReflectionReport) TableName() string { return "evolution_reflection_reports" }

// OutcomeRecord 进化结果记录 — 记录一次完整进化循环的输入输出
// 用于 RL 模块的训练信号
type OutcomeRecord struct {
	ID      string `json:"id" gorm:"primaryKey;type:uuid"`
	AgentID string `json:"agent_id" gorm:"index"`
	UserID  string `json:"user_id" gorm:"index"`

	// 输入
	Signals    []Signal         `json:"signals" gorm:"serializer:json"`
	GeneID     string           `json:"gene_id"`
	Category   MutationCategory `json:"category"`
	MutationID string           `json:"mutation_id" gorm:"index"`

	// 输出
	ScoreBefore float64 `json:"score_before"`
	ScoreAfter  float64 `json:"score_after"`
	ScoreDelta  float64 `json:"score_delta"`
	Accepted    bool    `json:"accepted"`

	// RL 奖励信号（由 rl 模块消费）
	RLReward    float64 `json:"rl_reward"`
	RLPublished bool    `json:"rl_published" gorm:"default:false"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName GORM 表名
func (OutcomeRecord) TableName() string { return "evolution_outcome_records" }
