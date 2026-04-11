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
