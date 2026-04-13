# GAAS Platform - 完整架构文档

## 项目初衷回顾

GAAS (General AI Application Service) Platform 是一个 **多工作台去中心化 AI 生态平台**，旨在：

### 初心一：AI TOKEN 套利平台
让用户通过矿工中心以 **市场最低价** 获取 AI TOKEN，同时为矿工创造收入。

### 初心二：多工作台生态闭环
```
用户设备 + OpenClaw → Hub集中管理 → 各工作台协调
                          ↓
         ┌──────────────────────────────┐
         │         Hub 集中管理        │
         │  Skills │ Memory │ MCP │ Workflow │
         └──────────────────────────────┘
                      ↓
    ┌──────────┬──────────┬──────────┐
    │ Financial │  Video   │Ecommerce│ Marketing │
    │ Workbench │ Workbench│ Workbench│ Workbench│ Dev Workbench
    └────────────────────────────────┘
```

### 初心三：去中心化 AI 金融
AI代理 7×24小时自动交易，用户无需盯盘。

---

## 架构总览

```
┌─────────────────────────────────────────────────────────────────────────────────────────────┐
│                                    GAAS Platform 完整架构                                   │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                              Frontend (前端层)                              │   │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐  │
│  │  │   Web   │ │ Mobile │ │Desktop │ │Console │ │Workbench│ │ Admin  │  │
│  │  │ React19 │ │   RN   │ │ Tauri2 │ │ React19 │ │ React19 │ │  React │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                        ↓                                      │
│  ┌─────────────────────────────────────────────────────────────────┐  │
│  │                    Hub 集中管理平台 (核心)                         │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │  │
│  │  │  技能库   │ │  记忆库   │ │  MCP库   │ │ 工作流库 │         │  │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘         │  │
│  │                    统一用户隔离 + OpenClaw 插件                    │  │
│  └──────────────────────────────────────────────────────────────┘  │
│                                        ↓                                      │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │                         API Gateway                            │  │
│  │  ┌────────────────────────────────────────────────┐         │  │
│  │  │   Bifrost (AI Gateway)  │  GAAS Core Gateway      │         │  │
│  │  └────────────────────────────────────────────────┘         │  │
│  └──────────────────────────────────────────────────────────────┘  │
│                                        ↓                                      │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                      Core Services (核心服务)                  │   │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ │
│  │  │ Miner  │ │Billing │ │ Token  │ │Knowledge│ │  RAG   │ │ Auth  │ │
│  │  │  v2   │ │        │ │  AIZC  │ │        │ │        │ │Keycloak│ │
│  │  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘ └────────┘ │
│  └──────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

---

## Hub 集中管理平台

### Hub 模块定位
Hub 是 GAAS 的**集中管理核心**，管理所有工作台共享资源。

### 核心功能
```
Hub/
├── skills/       # 技能集中管理
├── memories/     # 记忆集中管理
├── mcp/         # MCP Server 集中管理
├── workflows/    # 工作流模板集中管理
└── plugins/     # OpenClaw 插件管理
```

### 多用户隔离
```go
type HubConfig struct {
    UserID      string    // 用户隔离
    WorkbenchID string   // 工作台隔离
    IsPublic   bool     // 公共资源
}
```

---

## 技术栈

### 后端
- **语言**: Go 1.24
- **框架**: Gin 1.11
- **数据库**: PostgreSQL 15 + Redis 7
- **消息队列**: NATS
- **K8S**: client-go 0.29

### 前端
- **框架**: React 19.1.1 + TypeScript 5.8.3
- **构建**: Vite 7.1.2
- **路由**: React Router 7.9.1
- **状态管理**: Zustand 5.0.3 + TanStack Query 5.74.0
- **UI组件**: shadcn/ui + Radix UI + Tailwind CSS 3.4.17
- **动画**: Framer Motion 11.0.3

### 工作台
- AIZC CLI - 工作台 Agent 协调
- OpenClaw 插件 - 用户设备连接

---

## CLAUDE.md 目录

| 模块 | 路径 | 说明 |
|------|------|------|
| Hub | `backend/internal/hub/CLAUDE.md` | 集中管理 |
| Miner v2 | `backend/internal/miner/v2/CLAUDE.md` | 矿工中心 |
| Agent Evolution | `backend/internal/agent/evolution/CLAUDE.md` | GEP Agent 自进化 |

---

## Agent 自进化架构 (GEP)

> 基于 [EvoMap GEP Protocol](references/evolver/) 实现

### 核心模块位置

| 层级 | 路径 | 说明 |
|------|------|------|
| 进化引擎 | `backend/internal/agent/evolution/` | Go 核心实现 |
| Repository | `backend/internal/agent/evolution/repository/` | 数据持久化 |
| HTTP Handler | `backend/internal/agent/evolution/api/handler.go` | REST API |
| 前端面板 | `frontend/src/features/console/agent-evolution/` | React 监控面板 |
| MCP Server | `mcp-server/gep-evolution/` | MCP 工具暴露 |

### GEP 进化循环

```
信号提取(Signal) → 基因选择(Gene) → 变异构建(Mutation) → GEP提示词
      ↑                                                        ↓
   记忆图(MemoryGraph)              ←──────── 记录结果(Outcome)
      ↑                                                        ↓
   反思(Reflection) ← 固化(Capsule) ←─── Hub共享 ←── RL奖励信号
```

### API 路由 (已注册)

```
POST   /api/v1/agents/:agent_id/evolution/evolve        触发进化
GET    /api/v1/agents/:agent_id/evolution/status        进化状态
GET    /api/v1/agents/:agent_id/evolution/events        进化历史
GET    /api/v1/agents/:agent_id/evolution/genes         基因库
POST   /api/v1/agents/:agent_id/evolution/genes         安装基因
PUT    /api/v1/agents/:agent_id/evolution/strategy      切换策略
POST   /api/v1/agents/:agent_id/evolution/solidify      固化胶囊
GET    /api/v1/agents/:agent_id/evolution/capsules      胶囊列表
GET    /api/v1/agents/:agent_id/evolution/memory        记忆图
```

### 前端路由

```
/console/agent-evolution          Agent 进化监控面板（使用默认 Agent）
/console/agent-evolution/:agentId 指定 Agent 的进化面板
```

### MCP 工具（Claude Desktop / Cursor）

```json
{
  "mcpServers": {
    "gaas-gep": {
      "command": "node",
      "args": ["mcp-server/gep-evolution/index.js"],
      "env": {
        "GAAS_API_URL": "http://localhost:8051",
        "GAAS_API_TOKEN": "your-token",
        "DEFAULT_AGENT_ID": "your-agent-id"
      }
    }
  }
}
```

### EvoMap 参考项目

| 项目 | 路径 | 说明 |
|------|------|------|
| evolver | `references/evolver/` | GEP 进化引擎（1824⭐）|
| gep-sdk-js | `references/gep-sdk-js/` | GEP JavaScript SDK |
| gep-mcp-server | `references/gep-mcp-server/` | GEP MCP Server 参考 |
| awesome-agent-evolution | `references/awesome-agent-evolution/` | Agent 进化精选资源 |
| global-welfare-monitor | `references/global-welfare-monitor/` | AI Agent 群体协作示例 |

### EvoMap 参考设计详情

**evolver** (`references/evolver/`) — GEP 核心参考
- `src/gep/signals.js` — 信号提取（日志/反馈/指标）
- `src/gep/memoryGraph.js` — 记忆图存储与相似性检索
- `src/gep/selector.js` — 基因选择算法（Wilson 置信区间）
- `src/gep/reflection.js` — 周期反思与策略调整
- **GAAS 实现**: `backend/internal/agent/evolution/` 完整 Go 移植

**gep-sdk-js** (`references/gep-sdk-js/`) — GEP SDK 参考
- `src/gene.js` — Gene 结构定义
- `src/mutation.js` — Mutation 构建
- `src/memoryGraph.js` — 记忆图操作
- **GAAS 实现**: 类型定义整合到 `types.go`，JSON 序列化兼容

**gep-mcp-server** (`references/gep-mcp-server/`) — MCP 协议参考
- **GAAS 实现**: `mcp-server/gep-evolution/index.js` — 8 个 MCP 工具完整实现

**awesome-agent-evolution** — 资源列表
- 用于技术选型参考，确认 GEP 协议设计合理性

**global-welfare-monitor** — AI Swarm 示例
- 多 Agent 协作模式参考，用于未来扩展多 Agent 进化场景

---

## Multica 借鉴: 本地 Daemon + 云端任务队列的闭环架构

> 基于 [Multica](references/multica/) 的 AI-native 任务管理平台架构，优化 GAAS 的前后端跨平台复用、实时通信和 AIZC Coder 运行时模型

### 核心借鉴思路

Multica 是首个将 **本地 Daemon 运行时** 与 **云端任务队列** 深度结合的 AI 任务管理平台：
1. **Internal Packages 模式** — `packages/core/` (headless) + `packages/ui/` (纯 UI) + `packages/views/` (共享页面)，raw `.ts/.tsx` 导出，实现 Web/Desktop 零预编译复用
2. **严格状态管理分层** — TanStack Query 独占服务端状态，Zustand 独占客户端状态，WebSocket 仅用于 query invalidation
3. **Workspace 级 WS Hub** — `gorilla/websocket` 房间隔离，支持 cookie auth (web) + first-message token auth (desktop/CLI)
4. **内存事件总线** — `server/internal/events/bus.go` 提供同步 pub/sub，后端模块间解耦通信
5. **Daemon 运行时模型** — 本地 Daemon 轮询云端 `ClaimTask`，心跳保活，workdir 复用，支持 `PriorSessionID` 会话恢复
6. **Skills 系统** — `SKILL.md` + 附属文件的标准定义，支持从 `clawhub.ai` / `skills.sh` 导入，文件浏览器式编辑器
7. **Task Message Streaming** — Daemon 将 text/thinking/tool_use/tool_result/error 消息流批量上报，云端 WS 推送到前端
8. **sqlc 类型安全数据库** — 从 SQL 生成 Go repository 代码，与 ORM 形成互补参考

### 引入 GAAS 的五大增强

#### 1. 跨平台 Internal Packages 架构

将 GAAS 前端从单一的 `frontend/` 演进为 monorepo 共享包架构：

```
packages/
├── core/          # Headless 业务逻辑 (zero react-dom, zero next/*)
│   ├── platform/  # CoreProvider + NavigationAdapter 平台桥接
│   ├── stores/    # Zustand stores (auth, workspace, filters)
│   ├── queries/   # TanStack Query keys + queryOptions 工厂
│   └── api/       # API client + types
├── ui/            # 纯 UI 组件 (zero business logic)
│   └── components/ui/
└── views/         # 共享业务页面 (zero next/*, zero react-router-dom)
    ├── console/
    ├── skills/
    └── workflow/
```

**平台桥接**:
```typescript
// packages/core/platform/core-provider.tsx
export function CoreProvider({ children, navigationAdapter }) {
  const queryClient = useQueryClient();
  // 初始化 API client、auth store、workspace store、WS 连接
  return <ProviderContext value={{ navigationAdapter, queryClient }}>{children}</ProviderContext>;
}
```

#### 2. 强制状态管理职责分离

**Hard Rules**:
- **TanStack Query 独占服务端状态** — issues, workspaces, skills, 任何 API 数据必须进 Query Cache
- **Zustand 独占客户端状态** — UI 选择、filters、drafts、modal 状态
- **WebSocket 仅用于 query invalidation** — 绝不直接写入 store，保证缓存为唯一数据源
- **Workspace-scoped queries 必须 key on `wsId`** — 切换 workspace 时缓存自动切换

```typescript
// Query Keys 工厂模式
export const skillKeys = {
  all: ['skills'] as const,
  lists: (wsId: string) => [...skillKeys.all, 'list', wsId] as const,
  detail: (wsId: string, id: string) => [...skillKeys.all, 'detail', wsId, id] as const,
};
```

#### 3. Workspace 级 WebSocket Hub

在 backend 引入 workspace 房间隔离的 WS Hub：

```go
// backend/internal/realtime/hub.go
type Hub struct {
    rooms      map[string]map[*Client]bool // workspaceID -> clients
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}
```

**双认证模式**:
- Web 客户端: Cookie JWT 认证，升级前验证
- Desktop/CLI 客户端: 先升级连接，再通过首条 WebSocket 消息携带 token 认证

**应用场景**:
- AIZC Coder 会话流实时推送
- 工作流执行状态实时广播
- 矿工中心任务进度推送

#### 4. Daemon 运行时模型 (AIZC Coder 演进方向)

将 AIZC Coder 从 "云端 K8S Pod 管理" 演进为 **"本地 Daemon + 云端任务队列"**：

```
用户请求 → 云端 Task Queue → Daemon 轮询 ClaimTask → 本地执行 → 消息流上报 → WS 推送前端
```

**关键设计**:
- **心跳保活**: Daemon 周期性 `ReportHeartbeat`，云端标记在线状态
- **workdir 复用**: 同一 workspace 的任务在相同工作目录执行，支持上下文连续性
- **会话恢复**: `PriorSessionID` 机制，Daemon 重启后恢复未完成的任务会话
- **多消息类型**: text / thinking / tool_use / tool_result / error，批量上报减少网络往返

#### 5. sqlc 作为数据库层参考

Multica 使用 `sqlc` 从 SQL 生成类型安全的 Go repository 代码。GAAS backend 当前以 GORM 为主，但在以下场景可引入 sqlc：
- 复杂查询（多表 JOIN、CTE、窗口函数）
- 性能敏感路径（任务队列、实时事件）
- 需要精确 SQL 控制的模块（矿工中心账单、AIZC 会话日志）

```bash
# 生成 sqlc 代码
cd backend && sqlc generate
```

### 新增参考关联

| 参考项目 | 借鉴内容 | 应用位置 |
|---------|---------|---------|
| **Multica Internal Packages** | 跨平台包复用模式 | `frontend/` / `frontend-desktop/` / `packages/*` |
| **Multica WS Hub** | Workspace 房间隔离 + 双认证 | `backend/internal/realtime/` |
| **Multica Event Bus** | 内存同步 pub/sub | `backend/internal/events/` |
| **Multica Daemon** | 本地 Daemon + 云端任务队列 | `aizc/daemon/`, `backend/internal/aizc/` |
| **Multica Skills Editor** | 文件浏览器式技能编辑器 | `frontend/src/features/console/skills/` |
| **Multica sqlc** | 类型安全数据库代码生成 | `backend/sqlc/` |

---

## Hermes-Agent 借鉴: AIZC Coder + 云端 Agent 学习闭环

> 基于 [NousResearch Hermes Agent](references/hermes-agent/) 的闭环学习思路，优化 AIZC Coder 和云端 Agent 架构

### 核心借鉴思路

Hermes Agent 是首个内置**闭环学习系统**的 AI Agent：
1. **Agent-curated memory** — 周期性记忆提示，主动持久化知识
2. **Autonomous skill creation** — 复杂任务后自动创建技能
3. **Skills self-improve during use** — 技能在使用中自我改进
4. **FTS5 session search** — 搜索过往对话实现跨会话召回
5. **Honcho dialectic user modeling** — 建立跨会话的用户深度模型

### 引入 GAAS 的六大增强

#### 1. 可插拔上下文压缩引擎 (ContextEngine)

将 AIZC Coder 现有简单的 `ContextManager` 升级为**可插拔上下文引擎**架构：

```python
# aizc/core/context/engine.py
from abc import ABC, abstractmethod

class ContextEngine(ABC):
    @abstractmethod
    def should_compress(self, prompt_tokens: int) -> bool: ...

    @abstractmethod
    def compress(self, messages: list, focus_topic: str = None) -> list: ...
```

**默认实现 `ContextCompressor`**（移植自 Hermes）：
- 剪枝旧工具结果 → 保护头尾消息 → 结构化 LLM 摘要
- 摘要模板: Goal / Progress / Decisions / Resolved Questions / Pending User Asks / Relevant Files / Remaining Work
- 迭代更新: 多次压缩时基于前次摘要增量更新，而非从头生成
- 工具配对清理: 自动修复因压缩导致的孤立 tool_call / tool_result

#### 2. 插件化记忆架构 (MemoryManager + MemoryProvider)

AIZC Coder 现有短期/长期记忆分层过于简单，引入 **MemoryManager** 统一 orchestration：

```python
# aizc/memory/manager.py
class MemoryManager:
    def __init__(self):
        self._providers: List[MemoryProvider] = []

    def add_provider(self, provider: MemoryProvider):
        self._providers.append(provider)

    def prefetch_all(self, query: str, session_id: str) -> str:
        """每轮 API 调用前预取跨会话记忆"""
        parts = [p.prefetch(query, session_id) for p in self._providers]
        return "\n\n".join(filter(None, parts))

    def sync_all(self, user_msg: str, assistant_msg: str, session_id: str):
        """每轮结束后异步同步到记忆后端"""
        for p in self._providers:
            p.sync_turn(user_msg, assistant_msg, session_id)
```

**提供者层级**:
- **BuiltinMemoryProvider** (always-on): `~/.aizc/memory/` 本地文件记忆 + 会话搜索
- **HubMemoryProvider**: 连接到 GAAS Hub 的云端记忆库 (Weaviate)
- **HonchoMemoryProvider** (可选): 用户建模和辩证分析

#### 3. 技能系统增强 (Skill System v2)

在现有 DeerFlow 技能基础上，引入 Hermes 的 **SKILL.md 标准 + 条件激活**：

```yaml
# SKILL.md 示例
---
name: go-api-design
description: Go API 设计最佳实践
metadata:
  hermes:
    requires_toolsets: ["backend"]
    fallback_for_tools: ["web_search"]
    config:
      - key: style_guide.url
        description: 团队代码规范地址
        default: "https://docs.gaas.platform/style"
---

# Go API 设计规范...
```

**增强特性**:
- `requires_toolsets` / `fallback_for_tools` — 条件激活
- `skills.external_dirs` — 外部技能目录（团队/企业共享）
- 两级缓存 — 内存 LRU + 磁盘快照（.skills_prompt_snapshot.json）
- 自改进机制 — Agent 在使用中发现技能缺陷时自动 `skill_manage(action='patch')`

#### 4. Insights 使用洞察引擎

在 GAAS Backend 新增 **InsightsEngine** Go 移植：

```go
// backend/internal/insights/engine.go
type InsightsEngine struct {
    db *gorm.DB
}

func (e *InsightsEngine) Generate(ctx context.Context, userID string, days int) (*InsightsReport, error) {
    return &InsightsReport{
        Overview:      e.computeOverview(userID, days),
        Models:        e.computeModelBreakdown(userID, days),
        Tools:         e.computeToolBreakdown(userID, days),
        Activity:      e.computeActivityPatterns(userID, days),
        TopSessions:   e.computeTopSessions(userID, days),
    }, nil
}
```

**追踪指标**:
- Token 消耗 / 成本估算（按模型、按平台）
- 工具使用模式与频率
- 活跃时段、连续使用 streak
- 最长会话、最多工具调用、最高 token 会话

#### 5. 智能模型路由增强 (Smart Model Routing)

在现有 `model_router.py` 基础上增加 **Cheap-vs-Strong 动态路由**：

```python
# aizc/core/model_router.py
def resolve_turn_route(user_message: str, primary: dict) -> dict:
    """
    简单消息（<160 chars, <28 words, 无代码/URL/调试关键词）→ 廉价模型
    复杂消息（含 implement/debug/architecture 等关键词）→ 主力模型
    """
    if is_simple_turn(user_message):
        return cheap_model_route
    return primary_model_route
```

**路由策略扩展**:
- `parallel` — 多模型并行投票（已有）
- `pipeline` — 流水线执行（已有）
- `competitive` — 竞速模式（已有）
- **新增 `smart`** — 逐轮动态选择，降低简单问答成本

#### 6. Trajectory + RL 训练闭环

将 Hermes 的 `trajectory.py` 与现有 GEP + RL 模块整合：

```
AIZC Coder 会话
    │
    ▼ trajectories/*.jsonl  (保存完整消息历史)
    │
┌─────────────────────────────────┐
│  backend/internal/rl/          │
│  - 消费 trajectory 作为训练数据  │
│  - OutcomeRecord → ReplayBuffer │
│  - GEP 进化信号 → 基因选择       │
└─────────────────────────────────┘
    │
    ▼
Atropos RL 环境 (hermes-agent/environments/)
    │
    ▼
下一代 tool-calling 模型训练
```

**关键集成点**:
- `backend/internal/agent/evolution/` 的 `OutcomeRecord` 作为 RL 奖励信号
- `backend/internal/rl/` 订阅 `gaas.rl.evolution.outcome` NATS 主题
- Trajectory 压缩（`trajectory_compression.yaml`）用于高效的训练数据生成

### AIZC Coder + 云端 Agent 新架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    AIZC Coder + Cloud Agent 学习闭环                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  本地 AIZC CLI                           云端 GAAS Agent Service             │
│  ┌─────────────────────────┐             ┌─────────────────────────────┐   │
│  │ ContextEngine           │             │ InsightsEngine              │   │
│  │  - ContextCompressor    │             │  - Usage / Cost / Trends    │   │
│  │  - (可插拔 LCM/DAG)     │             │  - Activity Patterns        │   │
│  ├─────────────────────────┤             ├─────────────────────────────┤   │
│  │ MemoryManager           │◄───────────►│ MemoryProvider (Hub)        │   │
│  │  - Builtin (本地文件)   │   gRPC      │  - Weaviate 向量存储         │   │
│  │  - Hub (云端同步)       │             │  - 用户建模 / 跨会话召回     │   │
│  ├─────────────────────────┤             ├─────────────────────────────┤   │
│  │ Skill System v2         │             │ Agent Evolution (GEP)       │   │
│  │  - SKILL.md 缓存        │             │  - SignalExtractor          │   │
│  │  - 条件激活              │             │  - GeneSelector             │   │
│  │  - 自改进 / 外部目录     │             │  - MutationEngine           │   │
│  ├─────────────────────────┤             ├─────────────────────────────┤   │
│  │ PromptBuilder           │             │ RL Training Bridge          │   │
│  │  - 安全扫描              │             │  - Trajectory Collector     │   │
│  │  - 平台/环境提示         │             │  - ReplayBuffer             │   │
│  │  - 模型专属引导          │             │  - Model Fine-tuning        │   │
│  └─────────────────────────┘             └─────────────────────────────┘   │
│                                                                              │
│  闭环: 本地执行 → Trajectory 保存 → RL 训练 → GEP 进化 → Skill/Capsule 更新  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 新增强的 MCP 工具

为 Claude Desktop / Cursor 用户新增以下 MCP 工具：

```json
{
  "mcpServers": {
    "gaas-aizc": {
      "command": "node",
      "args": ["mcp-server/aizc-insights/index.js"],
      "env": {
        "GAAS_API_URL": "http://localhost:8051",
        "GAAS_API_TOKEN": "your-token"
      }
    }
  }
}
```

**新增工具**:
- `get_user_insights(days)` — 获取用户最近使用洞察
- `search_sessions(query)` — 跨会话搜索历史对话
- `list_skills()` — 列出可用的 SKILL.md 技能
- `trigger_skill_patch(skill_name)` — 触发技能自改进
- `get_context_compression_status()` — 查看当前上下文压缩状态
