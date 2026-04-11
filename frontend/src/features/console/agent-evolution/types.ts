/**
 * Agent 自进化监控面板 — 类型定义
 * 与后端 backend/internal/agent/evolution/types.go 保持一致
 */

// ============================================================
// 枚举 / 联合类型
// ============================================================

export type MutationCategory = 'repair' | 'optimize' | 'innovate';

export type SignalSource = 'log' | 'user' | 'metric' | 'external';

export type SignalSeverity = 'low' | 'medium' | 'high' | 'critical';

export type EvolveStrategy = 'balanced' | 'innovate' | 'harden' | 'repair-only';

export type EvolveMode = 'loop' | 'review' | 'once';

export type MutationStatus =
  | 'pending'
  | 'approved'
  | 'executing'
  | 'succeeded'
  | 'failed'
  | 'rolled_back';

export type MemoryOutcome = 'success' | 'failure' | 'partial';

// ============================================================
// 核心实体
// ============================================================

/** Gene — 可复用的进化策略 */
export interface Gene {
  id: string;
  type: 'Gene';
  category: MutationCategory;
  user_id?: string;
  name: string;
  description?: string;
  signals_match: string[];
  strategy: string[];
  constraints: GeneConstraints;
  validation: string[];
  epigenetic_marks: string[];
  asset_id?: string;
  success_rate: number;
  usage_count: number;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface GeneConstraints {
  max_tokens_per_mutation: number;
  require_tests: boolean;
  forbidden_patterns: string[];
  env_fingerprint?: string;
  cooldown_seconds: number;
}

/** Signal — 进化触发信号 */
export interface Signal {
  name: string;
  source: SignalSource;
  severity: SignalSeverity;
  raw_tag?: string;
  payload: Record<string, unknown>;
  frequency: number;
  agent_id: string;
  user_id: string;
  timestamp: string;
}

/** Mutation — 变异记录 */
export interface Mutation {
  id: string;
  category: MutationCategory;
  trigger_signals: string[];
  gene_id: string;
  gene_name: string;
  prompt: string;
  status: MutationStatus;
  event_id: string;
  agent_id: string;
  user_id: string;
  created_at: string;
  executed_at?: string;
  completed_at?: string;
}

/** EvolutionEvent — 完整进化事件记录 */
export interface EvolutionEvent {
  id: string;
  agent_id: string;
  skill_id?: string;
  event_type?: string;
  old_score?: number;
  new_score?: number;
  accepted?: boolean;
  detail?: string;
  signals?: Signal[];
  selected_gene?: Gene;
  mutation?: Mutation;
  gep_prompt?: string;
  outcome?: OutcomeRecord;
  intent?: MutationCategory;
  created_at: string;
}

/** Capsule — 固化的成功经验 */
export interface Capsule {
  id: string;
  source_gene_id: string;
  source_event_id: string;
  user_id: string;
  agent_id: string;
  name: string;
  description: string;
  category: MutationCategory;
  gene_snapshot: Gene;
  validation_evidence: Record<string, unknown>;
  is_public: boolean;
  hub_asset_id?: string;
  downloads: number;
  apply_count: number;
  success_rate: number;
  created_at: string;
  updated_at: string;
}

/** MemoryNode — 记忆图节点 */
export interface MemoryNode {
  id: string;
  agent_id: string;
  user_id: string;
  signal_summary: string;
  gene_id: string;
  category: MutationCategory;
  outcome: MemoryOutcome;
  score_delta: number;
  details_json: string;
  env_fingerprint: string;
  embedding_json: string;
  weight: number;
  created_at: string;
}

/** PersonalityState — Agent 人格状态 */
export interface PersonalityState {
  risk_tolerance: number;
  exploration_rate: number;
  preferred_strategy: EvolveStrategy;
  consecutive_successes: number;
  consecutive_failures: number;
  dominant_signal_type: string;
  updated_at: string;
}

/** ReflectionReport — 反思报告 */
export interface ReflectionReport {
  id: string;
  agent_id: string;
  user_id: string;
  period_start: string;
  period_end: string;
  total_mutations: number;
  success_count: number;
  failure_count: number;
  success_rate: number;
  avg_score_delta: number;
  top_signal_types: string[];
  top_gene_ids: string[];
  suggestions: string[];
  recommended_strategy: EvolveStrategy;
  next_reflection_at: string;
  created_at: string;
}

/** OutcomeRecord — 进化结果，也用于 RL 训练 */
export interface OutcomeRecord {
  id: string;
  agent_id: string;
  user_id: string;
  signals: Signal[];
  gene_id: string;
  category: MutationCategory;
  mutation_id: string;
  score_before: number;
  score_after: number;
  score_delta: number;
  accepted: boolean;
  rl_reward: number;
  rl_published: boolean;
  created_at: string;
}

// ============================================================
// API 请求 / 响应
// ============================================================

export interface EvolutionStatus {
  agent_id: string;
  mode: EvolveMode;
  strategy: EvolveStrategy;
  is_running: boolean;
  cycle_count: number;
  last_cycle_at?: string;
  personality: PersonalityState;
  total_mutations: number;
  success_rate: number;
  active_gene_count: number;
  next_reflection_at?: string;
}

export interface TriggerEvolveRequest {
  strategy?: EvolveStrategy;
  mode?: EvolveMode;
}

export interface TriggerEvolveResponse {
  event_id: string;
  mutation_id?: string;
  prompt?: string;
  message: string;
}

export interface RecordOutcomeRequest {
  score_before: number;
  score_after: number;
  accepted: boolean;
}

export interface SolidifyRequest {
  event_id: string;
  name: string;
  description?: string;
  is_public?: boolean;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

// ============================================================
// UI 专用类型
// ============================================================

/** 策略描述（仅前端） */
export interface StrategyOption {
  value: EvolveStrategy;
  label: string;
  description: string;
  risk: 'low' | 'medium' | 'high';
}

export const STRATEGY_OPTIONS: StrategyOption[] = [
  {
    value: 'balanced',
    label: '平衡策略',
    description: '均衡处理修复、优化和创新，适合大多数场景',
    risk: 'medium',
  },
  {
    value: 'innovate',
    label: '创新优先',
    description: '积极探索新能力，适合功能扩展阶段',
    risk: 'high',
  },
  {
    value: 'harden',
    label: '稳定优先',
    description: '强化已有能力，减少风险，适合生产环境',
    risk: 'low',
  },
  {
    value: 'repair-only',
    label: '仅修复',
    description: '只处理已知故障，不引入任何新变化',
    risk: 'low',
  },
];

export const MUTATION_CATEGORY_LABELS: Record<MutationCategory, string> = {
  repair: '修复',
  optimize: '优化',
  innovate: '创新',
};

export const SEVERITY_LABELS: Record<SignalSeverity, string> = {
  low: '低',
  medium: '中',
  high: '高',
  critical: '严重',
};
