# DeerFlow 架构集成文档

## 概述

本文档描述了如何将 DeerFlow 的核心优势集成到 GAAS Platform 的多租户架构中。

## DeerFlow 核心特性借鉴

### 1. 分层记忆系统 (Layered Memory System)

DeerFlow 的 6 层记忆结构被适配到 GAAS Platform 的多租户架构：

| DeerFlow Layer | GAAS Layer | 用途 | TTL |
|---------------|-----------|------|-----|
| workContext | LayerWorkContext | 当前会话/工作空间上下文 | 会话期间 |
| topOfMind | LayerTopOfMind | 最近重要记忆（最近10次交互） | 7天 |
| recentMonths | LayerRecentContext | 最近30天记忆 | 30天 |
| earlierContext | LayerLongTermContext | 重要旧记忆 | 1年 |
| longTermBackground | LayerBackground | 用户偏好和设置 | 永久 |
| facts | LayerFacts | 不可变事实 | 永久 |

**关键适配点：**
- 添加 `UserID` 字段实现多租户隔离
- 添加 `Source` 字段区分工作台类型（financial/video/dev）
- 添加 `SourceID` 字段区分具体工作空间实例
- 使用组合索引 `(user_id, source, source_id, layer)` 优化查询

### 2. 自动记忆更新 (MemoryUpdater)

DeerFlow 的自动记忆总结机制：

```go
// 每次交互后自动执行
func (mu *MemoryUpdater) UpdateMemory(ctx context.Context, interaction *Interaction) error {
    1. Store interaction in WorkContext
    2. Extract important memories using LLM
    3. Store extracted memories in appropriate layers
    4. Summarize if layer size exceeds limit
}
```

**关键特性：**
- 自动提取重要信息（使用 LLM 分析）
- 自动确定记忆层级和重要性
- 自动总结旧记忆并迁移到长期存储
- 基于访问频率自动提升记忆重要性

### 3. 中间件链架构 (Middleware Chain)

DeerFlow 的中间件链被适配为 Agent 执行管道：

```
Request → MemoryMiddleware → SummarizationMiddleware → TodoMiddleware →
          SkillLoadingMiddleware → ExecutionMiddleware → ResponseProcessingMiddleware → Response
```

**中间件列表：**

| 中间件 | 功能 |
|-------|------|
| MemoryMiddleware | 加载记忆上下文到 prompt |
| SummarizationMiddleware | 总结过长输入 |
| TodoMiddleware | 提取待办事项 |
| SkillLoadingMiddleware | 加载相关技能 |
| ExecutionMiddleware | 执行 Agent |
| ResponseProcessingMiddleware | 处理响应并更新记忆 |

### 4. 子代理系统 (Sub-Agent System)

DeerFlow 的子代理被实现为工作流子任务：

| Sub-Agent | 功能 | 对应 DeerFlow |
|-----------|------|--------------|
| CodeSubAgent | 代码生成/编辑 | bash/python agent |
| SearchSubAgent | 信息搜索 | search agent |
| AnalysisSubAgent | 数据分析 | analysis agent |
| PlanningSubAgent | 任务规划 | planning agent |
| ReviewSubAgent | 代码审查 | review agent |
| TestSubAgent | 测试生成 | test agent |

**关键适配点：**
- 子代理作为工作流节点执行
- 通过 SubAgentNode 在工作流中调用
- 支持超时和错误处理

## 工作流节点类型

### 原有节点（基础记忆操作）

| 节点 | 类型 | 功能 |
|-----|------|------|
| memory.query | QueryNode | 基础记忆查询 |
| memory.store | StoreNode | 基础记忆存储 |
| memory.injection | InjectionNode | 基础记忆注入 |
| memory.extraction | ExtractionNode | 基础记忆提取 |

### 新增节点（分层记忆系统）

| 节点 | 类型 | 功能 |
|-----|------|------|
| memory.layered_query | LayeredQueryNode | 分层记忆查询，支持按层过滤 |
| memory.layered_store | LayeredStoreNode | 分层记忆存储，指定目标层 |
| memory.context_injection | ContextInjectionNode | 注入完整 DeerFlow 风格上下文 |
| memory.layered_extraction | LayeredExtractionNode | 自动确定层级的记忆提取 |

### Agent 相关节点

| 节点 | 类型 | 功能 |
|-----|------|------|
| agent.invoke | AgentNode | 调用 Agent，支持记忆上下文 |
| agent.subagent | SubAgentNode | 调用子代理执行特定任务 |

## 使用示例

### 1. 基础记忆查询

```yaml
# 查询最近的工作记忆
- id: query_memories
  type: memory.layered_query
  config:
    source: financial
    source_id: "{{workspace.id}}"
    query: "{{input.query}}"
    layers:
      - work_context
      - top_of_mind
    limit: 10
```

### 2. 完整上下文注入

```yaml
# 注入 DeerFlow 风格的完整上下文
- id: inject_context
  type: memory.context_injection
  config:
    source: financial
    source_id: "{{workspace.id}}"
    query: "{{input.message}}"
    output_key: memory_context
    include_layers:
      - facts
      - background
      - top_of_mind
      - work_context
```

输出将包含格式化的上下文：
```
## Memory Context

### FACTS (Important things I know about you)
- [fact] User prefers conservative trading strategy
- [fact] User has 5 years trading experience

### BACKGROUND (Your preferences and settings)
- [preference] Default chart type: candlestick
- [preference] Risk tolerance: medium

### TOP OF MIND (Recent important things)
- [decision] Decided to focus on BTC/ETH pairs

### CURRENT CONTEXT (Current session)
- [conversation] Analyzing market trends for Q1 2026
```

### 3. 存储重要决策

```yaml
# 存储重要决策到 TopOfMind
- id: store_decision
  type: memory.layered_store
  config:
    source: financial
    source_id: "{{workspace.id}}"
    layer: top_of_mind
    type: decision
    key: "strategy_decision_{{timestamp}}"
    content: "{{analysis.decision}}"
    importance: 9
```

### 4. Agent 调用 with 记忆上下文

```yaml
# Agent 节点自动加载记忆上下文
- id: trading_agent
  type: agent.invoke
  config:
    agent_id: trading_assistant
    memory_sync: true
    input_mapping:
      message: "{{input.message}}"
      market_data: "{{input.market_data}}"
    output_mapping:
      recommendation: "output.recommendation"
      confidence: "output.confidence"
```

## 架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                    GAAS Platform + DeerFlow                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                  Frontend (React 19)                     │   │
│  └─────────────────────────────────────────────────────────┘   │
│                            │                                    │
│  ┌─────────────────────────┴───────────────────────────────┐   │
│  │                    API Gateway                           │   │
│  └─────────────────────────────────────────────────────────┘   │
│                            │                                    │
│  ┌─────────────────────────┴───────────────────────────────┐   │
│  │              Hub 集中管理平台                             │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐   │   │
│  │  │  Skills  │ │ Memories │ │  MCPs    │ │ Workflows│   │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘   │   │
│  └─────────────────────────────────────────────────────────┘   │
│                            │                                    │
│  ┌─────────────────────────┴───────────────────────────────┐   │
│  │              Layered Memory Service (DeerFlow)           │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │  LayerWorkContext  │ LayerTopOfMind              │   │   │
│  │  │  LayerRecentContext│ LayerLongTermContext        │   │   │
│  │  │  LayerBackground   │ LayerFacts                  │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │  MemoryUpdater (Auto summarization)              │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────┘   │
│                            │                                    │
│  ┌─────────────────────────┴───────────────────────────────┐   │
│  │              Agent Execution Engine                      │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │  Middleware Chain:                               │   │   │
│  │  │  - MemoryMiddleware                              │   │   │
│  │  │  - SummarizationMiddleware                       │   │   │
│  │  │  - TodoMiddleware                                │   │   │
│  │  │  - SkillLoadingMiddleware                        │   │   │
│  │  │  - ExecutionMiddleware                           │   │   │
│  │  │  - ResponseProcessingMiddleware                  │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │  Sub-Agent Registry:                             │   │   │
│  │  │  - CodeSubAgent                                  │   │   │
│  │  │  - SearchSubAgent                                │   │   │
│  │  │  - AnalysisSubAgent                              │   │   │
│  │  │  - PlanningSubAgent                              │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────┘   │
│                            │                                    │
│  ┌─────────────────────────┴───────────────────────────────┐   │
│  │              Workflow Engine                             │   │
│  │  - LayeredQueryNode                                      │   │
│  │  - ContextInjectionNode                                  │   │
│  │  - AgentNode (with memory context)                       │   │
│  │  - SubAgentNode                                          │   │
│  └─────────────────────────────────────────────────────────┘   │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 数据隔离策略

```
Memory Isolation:
├── UserID (用户隔离)
│   └── 每个用户只能访问自己的记忆
├── Source (工作台类型隔离)
│   ├── financial (金融工作台)
│   ├── video (视频工作台)
│   ├── dev (开发工作台)
│   └── ...
└── SourceID (工作空间实例隔离)
    └── 每个工作空间有独立的记忆空间
```

## 性能优化

1. **索引策略**
   ```sql
   CREATE INDEX idx_memory_user_layer ON layered_memories
   (user_id, source, source_id, layer);
   ```

2. **自动清理**
   - WorkContext: 会话结束后清理
   - TopOfMind: 7天后自动降级
   - RecentContext: 30天后自动总结并迁移

3. **缓存策略**
   - MemoryContext 可缓存短时间（5分钟）
   - Facts 和 Background 可长期缓存

## 后续优化方向

1. **向量搜索**: 使用 embedding 实现语义相似度搜索
2. **LLM 集成**: 实现真正的 LLM 驱动的记忆提取和总结
3. **跨工作空间记忆**: 支持跨工作台的记忆共享（用户授权后）
4. **记忆可视化**: 前端展示记忆层级和关联
5. **记忆编辑**: 用户可手动编辑和管理记忆

## 文件清单

| 文件 | 说明 |
|-----|------|
| `layered_memory.go` | 分层记忆系统核心实现 |
| `updater.go` | 自动记忆更新服务 |
| `layered_nodes.go` | 分层记忆工作流节点 |
| `chain.go` | 中间件链架构 |
| `types.go` | 子代理类型定义 |
| `agents.go` | 内置子代理实现 |
| `executor_adapter.go` | 节点执行器适配器 |
