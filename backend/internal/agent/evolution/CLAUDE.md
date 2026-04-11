# Agent Evolution Module — GEP 自进化架构规范

> 版本: v1.0 | 更新: 2026-04-03 | 状态: 核心骨架完成，待接入 infrastructure 层

## 模块定位

本模块实现 **GEP（Genome Evolution Protocol）** 等效的 Agent 自动进化系统。
GEP 是 EvoMap 组织提出的协议，核心思想是：Agent 通过观察自身运行日志、用户反馈
和性能指标，主动识别改进机会，生成进化提示词，由 AI（Claude / AIZC）执行代码变更，
最终形成「执行 → 观察 → 反思 → 进化」的闭环。

**与 GAAS 平台的关系：**
```
backend/internal/agent/evolution/   ← 本模块（GEP 核心）
backend/internal/agent/config/      ← Agent 配置管理（AgentConfig）
backend/internal/hub/               ← Hub 技能库（Capsule 发布目标）
backend/internal/rl/                ← 强化学习模块（消费 OutcomeRecord 作为训练信号）
```

---

## 核心概念与文件

| 概念 | 对应文件 | 说明 |
|------|----------|------|
| Gene（基因） | `types.go`, `gene_selector.go` | 可复用的进化策略，描述「什么情况下做什么」 |
| Signal（信号） | `signals.go` | 从日志/反馈/指标提取的触发事件 |
| Mutation（变异） | `mutation_engine.go` | 生成 GEP 提示词，记录变异动作 |
| Capsule（胶囊） | `solidify.go` | 固化成功经验，可发布到 Hub |
| MemoryGraph（记忆图） | `memory_graph.go` | 历史经验存储，支持相似性检索 |
| Reflection（反思） | `reflection.go` | 周期性分析，动态调整进化策略 |
| Evolver（引擎） | `evolver.go` | 完整进化循环的编排者 |

---

## 目录结构

```
agent/evolution/
├── types.go           # 全部核心类型（Gene, Signal, Mutation, Capsule, 等）
├── signals.go         # SignalExtractor：从日志/反馈/指标提取信号
├── gene_selector.go   # GeneSelector：基于信号匹配选择最合适 Gene
├── mutation_engine.go # MutationEngine：生成 GEP 提示词，调用 Bifrost
├── memory_graph.go    # MemoryGraph：历史经验存储、检索、衰减
├── reflection.go      # Reflector：周期反思，动态调整策略
├── solidify.go        # Solidifier：固化 Capsule，发布 Hub
├── evolver.go         # Evolver：主引擎，编排完整进化循环
└── CLAUDE.md          # 本文档
```

**尚需创建（infrastructure 层）：**
```
agent/evolution/repository/
├── gene_repo.go       # GeneRepository 实现（GORM / PostgreSQL）
├── mutation_repo.go   # MutationRepository 实现
├── memory_repo.go     # MemoryGraphRepository 实现
├── reflection_repo.go # ReflectionRepository 实现
├── outcome_repo.go    # OutcomeRepository 实现
└── capsule_repo.go    # CapsuleRepository 实现
```

---

## 数据模型

### 核心表

#### `evolution_genes` — 基因库
```sql
CREATE TABLE evolution_genes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type                TEXT NOT NULL DEFAULT 'Gene',
    category            TEXT NOT NULL CHECK (category IN ('repair', 'optimize', 'innovate')),
    user_id             TEXT,          -- NULL 表示公共基因
    name                TEXT NOT NULL,
    description         TEXT,
    signals_match       JSONB,         -- []string
    strategy            JSONB,         -- []string
    constraints         JSONB,         -- GeneConstraints
    validation          JSONB,         -- []string
    epigenetic_marks    JSONB,         -- []string
    asset_id            TEXT,          -- Hub 资产 ID
    success_rate        FLOAT8 DEFAULT 0,
    usage_count         INTEGER DEFAULT 0,
    version             INTEGER DEFAULT 1,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_evolution_genes_user_id ON evolution_genes (user_id);
CREATE INDEX idx_evolution_genes_category ON evolution_genes (category);
```

#### `evolution_mutations` — 变异记录
```sql
CREATE TABLE evolution_mutations (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category         TEXT NOT NULL,
    trigger_signals  JSONB,
    gene_id          UUID,
    gene_name        TEXT,
    prompt           TEXT,        -- GEP 进化提示词（完整内容）
    status           TEXT DEFAULT 'pending',  -- pending/approved/executing/succeeded/failed/rolled_back
    event_id         UUID,
    agent_id         TEXT,
    user_id          TEXT,
    created_at       TIMESTAMPTZ DEFAULT now(),
    executed_at      TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_evolution_mutations_agent_id ON evolution_mutations (agent_id);
CREATE INDEX idx_evolution_mutations_gene_id  ON evolution_mutations (gene_id);
```

#### `evolution_memory_nodes` — 记忆图节点
```sql
CREATE TABLE evolution_memory_nodes (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id         TEXT NOT NULL,
    user_id          TEXT NOT NULL,
    signal_summary   TEXT,
    gene_id          TEXT,
    category         TEXT,
    outcome          TEXT,         -- success / failure / partial
    score_delta      FLOAT8,
    details_json     TEXT,
    env_fingerprint  TEXT,
    embedding_json   TEXT,         -- 词袋向量（待替换为 pgvector）
    weight           FLOAT8 DEFAULT 1.0,
    created_at       TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_evolution_memory_agent ON evolution_memory_nodes (agent_id, user_id);
-- TODO: 引入 pgvector 后替换为 ivfflat 向量索引
```

#### `evolution_outcome_records` — 进化结果记录（RL 训练信号）
```sql
CREATE TABLE evolution_outcome_records (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id      TEXT,
    user_id       TEXT,
    signals       JSONB,
    gene_id       TEXT,
    category      TEXT,
    mutation_id   TEXT,
    score_before  FLOAT8,
    score_after   FLOAT8,
    score_delta   FLOAT8,
    accepted      BOOLEAN,
    rl_reward     FLOAT8,
    rl_published  BOOLEAN DEFAULT false,
    created_at    TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_evolution_outcome_agent ON evolution_outcome_records (agent_id, user_id, created_at);
```

#### `evolution_capsules` — 固化胶囊
```sql
CREATE TABLE evolution_capsules (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_gene_id       TEXT,
    source_event_id      TEXT,
    user_id              TEXT,
    agent_id             TEXT,
    name                 TEXT NOT NULL,
    description          TEXT,
    category             TEXT,
    gene_snapshot        JSONB,        -- Gene 完整快照
    validation_evidence  JSONB,
    is_public            BOOLEAN DEFAULT false,
    hub_asset_id         TEXT,
    downloads            INTEGER DEFAULT 0,
    apply_count          INTEGER DEFAULT 0,
    success_rate         FLOAT8 DEFAULT 0,
    created_at           TIMESTAMPTZ DEFAULT now(),
    updated_at           TIMESTAMPTZ DEFAULT now()
);
```

#### `evolution_reflection_reports` — 反思报告
```sql
CREATE TABLE evolution_reflection_reports (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id             TEXT,
    user_id              TEXT,
    period_start         TIMESTAMPTZ,
    period_end           TIMESTAMPTZ,
    total_mutations      INTEGER,
    success_count        INTEGER,
    failure_count        INTEGER,
    success_rate         FLOAT8,
    avg_score_delta      FLOAT8,
    top_signal_types     JSONB,
    top_gene_ids         JSONB,
    suggestions          JSONB,
    recommended_strategy TEXT,
    next_reflection_at   TIMESTAMPTZ,
    created_at           TIMESTAMPTZ DEFAULT now()
);
```

---

## 进化循环详解

```
外部触发（定时器 / HTTP 接口）
        │
        ▼
┌─────────────────────────────────────────────────────┐
│                    Evolver.Cycle()                   │
│                                                      │
│  1. SignalExtractor.Extract()                        │
│     ├─ extractFromLogs()    → recurring_error        │
│     ├─ extractFromFeedback() → user_feature_request  │
│     └─ extractFromMetrics() → perf_bottleneck        │
│                │ signals                             │
│                ▼                                     │
│  2. GeneSelector.Select()                            │
│     ├─ signalCoverage()    词袋 + 前缀匹配           │
│     ├─ historicalBonus()   Wilson score 置信区间     │
│     └─ envFingerprint 冷却过滤                       │
│                │ *GeneMatchResult                    │
│                ▼                                     │
│  3. MemoryGraph.FindSimilar()  相似历史经验          │
│                │                                    │
│                ▼                                     │
│  4. MutationEngine.Build()                           │
│     ├─ inferCategory()     repair/optimize/innovate  │
│     ├─ renderPrompt()      GEP 标准模板              │
│     ├─ mutationRepo.Save() 持久化变异记录            │
│     └─ BifrostClient.*     auto 模式时调用 AI        │
│                │ *MutationResult                     │
│                ▼                                     │
│  5. OutcomeRecord 初始化（等待 RecordOutcome 更新）  │
│                │                                     │
│                ▼                                     │
│  6. MemoryGraph.Decay()    异步衰减旧节点            │
│                │                                     │
│                ▼                                     │
│  7. Reflector.IsDue() → Reflector.Reflect()         │
│     └─ 更新 PersonalityState, 调整 Strategy         │
└─────────────────────────────────────────────────────┘
        │ CycleOutput（含 Prompt）
        ▼
   (review 模式)  →  等待用户在前端确认
   (auto 模式)    →  AI 已执行，等待结果
        │
        ▼
   Evolver.RecordOutcome()
     ├─ MutationEngine.RecordOutcome()  更新状态
     ├─ RL 奖励计算 + RLSignalPublisher 发布
     ├─ MemoryGraph.AddNode()  写入新经验
     ├─ GeneRepository.UpdateSuccessRate()  更新 Gene 成功率
     └─ Solidifier.TrySolidify()  评估是否固化
```

---

## 接口定义清单

本模块定义以下接口，需要 `evolution/repository/` 包实现：

| 接口 | 实现位置（待创建） | 说明 |
|------|--------------------|------|
| `GeneRepository` | `repository/gene_repo.go` | 基因库 CRUD |
| `EvolutionEventRepository` | `repository/event_repo.go` | 进化事件记录 |
| `MutationRepository` | `repository/mutation_repo.go` | 变异记录 CRUD |
| `MemoryGraphRepository` | `repository/memory_repo.go` | 记忆图节点 CRUD |
| `ReflectionRepository` | `repository/reflection_repo.go` | 反思报告 CRUD |
| `OutcomeRepository` | `repository/outcome_repo.go` | 进化结果记录 |
| `CapsuleRepository` | `repository/capsule_repo.go` | Capsule CRUD |
| `RLSignalPublisher` | `../../../rl/evolution_bridge.go` | 发布到 rl 模块 |

---

## API 接口规划

```
# Gene 管理
POST   /api/v1/agents/:id/evolution/genes           创建 Gene
GET    /api/v1/agents/:id/evolution/genes           列出 Gene（含公共库）
PUT    /api/v1/agents/:id/evolution/genes/:gene_id  更新 Gene
DELETE /api/v1/agents/:id/evolution/genes/:gene_id  删除 Gene

# 进化控制
POST   /api/v1/agents/:id/evolution/cycle           手动触发一次进化循环
POST   /api/v1/agents/:id/evolution/start           启动 loop 模式
POST   /api/v1/agents/:id/evolution/stop            停止 loop 模式
PUT    /api/v1/agents/:id/evolution/strategy        切换进化策略
GET    /api/v1/agents/:id/evolution/status          查询进化引擎状态

# 变异管理（review 模式）
GET    /api/v1/agents/:id/evolution/mutations       列出待审核变异
POST   /api/v1/agents/:id/evolution/mutations/:mid/approve  批准执行
POST   /api/v1/agents/:id/evolution/mutations/:mid/reject   拒绝
POST   /api/v1/agents/:id/evolution/mutations/:mid/outcome  记录结果

# 记忆图
GET    /api/v1/agents/:id/evolution/memory          查看记忆图摘要
DELETE /api/v1/agents/:id/evolution/memory          清空记忆图

# 反思报告
GET    /api/v1/agents/:id/evolution/reflections     列出反思报告
POST   /api/v1/agents/:id/evolution/reflect         立即触发反思

# Capsule 管理
GET    /api/v1/agents/:id/evolution/capsules        列出 Capsule
POST   /api/v1/agents/:id/evolution/capsules/:cid/publish  发布到 Hub
POST   /api/v1/hub/capsules/:cid/apply              从 Hub 应用 Capsule
```

---

## 与 RL 模块的集成

`OutcomeRecord.RLReward` 是 `rl` 模块的训练信号：

```
rl 模块 ReplayBuffer:
  Experience {
      State:     Agent 信号向量（SignalNames → one-hot）
      Action:    选择的 Gene 类别（repair=0, optimize=1, innovate=2）
      Reward:    OutcomeRecord.RLReward   ← 来自本模块
      NextState: 进化后的信号向量
      Done:      false
  }
```

`RLSignalPublisher` 通过 NATS 主题 `gaas.rl.evolution.outcome` 发布事件，
`rl` 模块的 `feedback/collector.go` 订阅此主题并写入 ReplayBuffer。

---

## 与 Hub 的集成

Capsule 发布到 Hub 后，在 Hub 技能库中的表现形式：

```
Hub Skill:
  name:        "Capsule: 修复反复出现的错误"
  category:    repair
  tags:        ["evolution-capsule", "auto-generated", "production-safe"]
  content:
    gene_snapshot:        Gene 完整快照
    validation_evidence:  验证证据
    success_rate:         0.87
```

其他用户可通过 `POST /api/v1/hub/capsules/:id/apply` 将 Capsule 安装到
自己的 Agent Gene 库，开箱即用已验证的进化策略。

---

## MCP 集成（待实现）

通过 MCP Server 将进化工具暴露给外部 AI 客户端（如 Claude Desktop）：

```python
# MCP Tool 示例（Python MCP Server 实现）
@mcp.tool()
async def trigger_evolution_cycle(agent_id: str, strategy: str = "balanced"):
    """触发 Agent 进化循环。strategy: balanced/innovate/harden/repair-only"""
    ...

@mcp.tool()
async def list_pending_mutations(agent_id: str):
    """列出待审核的进化变异提示词"""
    ...

@mcp.tool()
async def approve_mutation(mutation_id: str):
    """批准执行某个进化变异"""
    ...
```

---

## 性能指标

| 指标 | 目标 | 说明 |
|------|------|------|
| Signal 提取耗时 | < 100ms | 基于正则扫描，与日志大小线性相关 |
| Gene 选择耗时 | < 50ms | 内存计算，O(n × m)，n=基因数，m=信号数 |
| Mutation 构建耗时 | < 200ms | 模板渲染 + DB 写入 |
| Bifrost 补全（auto 模式） | < 30s | AI 响应时间，P95 目标 |
| 记忆图检索 | < 100ms | 余弦相似度全量扫描，节点数 < 500 |
| 反思报告生成 | < 500ms | 统计计算 + DB 写入 |

**扩展性：**
- 记忆图向量检索：当节点数 > 1000 时，引入 pgvector 替换全量扫描
- 基因语义匹配：当基因库 > 100 条时，引入 Bifrost embedding API 替换词袋模型

---

## 安全与隔离

- **用户隔离**：所有查询均以 `user_id` 为分区条件，防止跨用户数据泄漏
- **Gene 冷却**：`envFingerprint` + `cooldown_seconds` 防止在同一环境重复触发失败 Gene
- **提示词审计**：所有 Mutation 记录包含完整 Prompt，支持回溯
- **回滚支持**：Mutation 状态机支持 `rolled_back` 状态，前端可触发回滚
- **最小权限**：Bifrost 调用使用独立 Virtual Key，仅有 chat completion 权限

---

## 开发路线

- [x] 核心类型定义（types.go）
- [x] 信号提取器（signals.go）
- [x] 基因选择器（gene_selector.go）
- [x] 变异引擎（mutation_engine.go）
- [x] 记忆图（memory_graph.go）
- [x] 反思模块（reflection.go）
- [x] 固化模块（solidify.go）
- [x] 主进化引擎（evolver.go）
- [x] Repository 实现（evolution/repository/）— gene/event/mutation/memory/reflection/outcome/capsule 全部完成
- [x] HTTP Handler（evolution/api/handler.go）— 12 个接口，本地接口定义避免循环导入
- [x] module.go 接线层（infra/domain/api 三层 adapter）— JSON round-trip 类型桥接，`go build ./...` 编译通过
- [x] MCP Server 工具暴露（mcp-server/gep-evolution/）— 8 个 MCP 工具，支持 Claude Desktop/Cursor
- [x] 前端进化监控面板（frontend/src/features/console/agent-evolution/）— EvolutionDashboard + 5 子面板 + TanStack Query + Zustand
- [x] main.go 注册（backend/cmd/server/main.go）— BIFROST_URL 环境变量，错误容忍启动
- [ ] NATS RLSignalPublisher 实现（rl/evolution_bridge.go）
- [ ] pgvector 向量检索迁移（节点数 > 1000 时）
- [x] 前端路由挂载到 Console 侧边栏 — `/console/agent-evolution/:agentId?`

---

**最后更新**: 2026-04-03
**维护者**: GAAS Platform Backend Team
**参考来源**: EvoMap GEP Protocol (references/evomap/ — evolver, gep-sdk-js, gep-mcp-server)
