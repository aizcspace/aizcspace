# GAAS Platform 项目分析总结

> 多工作台去中心化 AI 生态平台

---

## 1. 项目定位与愿景

### 1.1 核心定位
**GAAS (General AI Application Service) Platform** 是一个**多工作台去中心化 AI 生态平台**，采用**三端统一架构**（Web + Edge-Host + Desktop）。

### 1.2 三大初心

| 初心 | 描述 | 核心价值 |
|------|------|----------|
| **AI TOKEN 套利平台** | 通过矿工中心以市场最低价获取 AI TOKEN | 降低 AI 使用成本，创造矿工收入 |
| **多工作台生态闭环** | 边缘设备 → OpenClaw → 联邦学习 → 云平台 | 打破平台孤岛，形成协同生态 |
| **去中心化 AI 金融** | AI 代理 7×24 小时自动交易 | 用户无需盯盘，实现自动化收益 |

### 1.3 商业模式闭环

```
用户设备 + OpenClaw
        ↓
    Hub 集中管理 (Skills | Memory | MCP | Workflow)
        ↓
    ┌─────────┬─────────┬─────────┬─────────┐
    │ Financial│  Video  │ Ecommerce│ Marketing│
    │ Workbench│ Workbench│ Workbench│ Workbench│  + Dev Workbench
    └─────────┴─────────┴─────────┴─────────┘
        ↓
    DEX 交易 + 矿工中心 + Token 经济
```

---

## 2. 整体技术架构

### 2.1 分层架构图

```
┌─────────────────────────────────────────────────────────┐
│                    Frontend (前端层)                    │
│  Web(React19) | Mobile(RN) | Desktop(Tauri2) | Console │
├─────────────────────────────────────────────────────────┤
│              Hub 集中管理平台 — 核心大脑                  │
│     技能库 + 记忆库 + MCP库 + 工作流库 + OpenClaw插件    │
├─────────────────────────────────────────────────────────┤
│                    API Gateway                          │
│         Bifrost (AI Gateway) | GAAS Core Gateway        │
├─────────────────────────────────────────────────────────┤
│                  Core Services (核心服务)                │
│  Miner v2 | Billing | Token AIZC | Knowledge RAG | Auth │
└─────────────────────────────────────────────────────────┘
```

### 2.2 三端统一架构

| 端 | 技术栈 | 运行环境 | 核心能力 |
|----|--------|----------|----------|
| **Web** | React 19 + Vite 7 | 浏览器 | 完整云端功能 |
| **Edge-Host** | ARM64 边缘计算 | 本地硬件 | 低延迟 AI 推理 |
| **Desktop** | Tauri 2 | 本地桌面 | 离线能力 + 本地集成 |

---

## 3. 核心技术栈

### 3.1 前端技术栈

| 类别 | 技术选型 | 版本 |
|------|----------|------|
| 框架 | React + TypeScript | 19.1.1 / 5.8.3 |
| 构建工具 | Vite | 7.1.2 |
| 路由 | React Router | 7.9.1 |
| 状态管理 | Zustand + TanStack Query | 5.0.3 / 5.74.0 |
| UI 组件 | shadcn/ui + Radix UI + Tailwind CSS | 3.4.17 |
| 动画 | Framer Motion | 11.0.3 |
| Web3 | Wagmi + Viem + Ethers | 2.17 / 2.37 / 6.13 |
| 工作流 | React Flow | 11.11 |
| 图表 | ECharts + Recharts + D3 | 5.6 / 3.6 / 7.9 |

### 3.2 后端技术栈

| 类别 | 技术选型 | 版本 |
|------|----------|------|
| 语言 | Go | 1.24 |
| Web 框架 | Gin | 1.11 |
| 数据库 | PostgreSQL + Redis | 15 / 7 |
| 消息队列 | NATS | 1.49 |
| K8S | client-go | 0.29 |

### 3.3 区块链/Web3 技术栈

| 类别 | 技术选型 |
|------|----------|
| 主链 | Aptos |
| 语言 | Move |
| SDK | @aptos-labs/ts-sdk 1.22 |
| 钱包适配 | Coinbase, Petra, Martian, Mizuwallet |
| DEX 集成 | Vertex Protocol |

---

## 4. 核心功能模块

### 4.1 Console 控制台 — 33 个子功能

**市场类 (5个)**
- AI 模型市场、API 市场、技能市场、人才市场、MCP 市场

**工作台类 (4个)**
- 开发工作台、视频工作台、量化工作台、AIZC 工作空间

**区块链类 (5个)**
- 多链钱包、跨链桥接、代币经济、投资管理、矿工控制台

**系统管理类 (8个)**
- 计费系统、系统监控、组织管理、个人设置、API 密钥管理等

**核心功能 (5个)**
- 可视化工作流编排 (React Flow)、知识库管理、第三方集成、项目管理、工作空间

**协作与社区 (3个)**
- 社区功能、论坛、通知中心

**其他 (3个)**
- 部署管理、汇率服务、共享组件

### 4.2 AIZC 工作空间

基于 Python (265 文件) 的 AI 工作空间，核心能力：

| 模块 | 能力 |
|------|------|
| execution/ | 多租户 RL 推理服务 |
| planning/ | 任务规划与分解 |
| memory/ | 知识库自动摄取与管理 |
| session/ | Claude CLI 集成与会话管理 |
| plugin/ | Agent 编排系统 |
| platform/ | 多平台集成适配 |

---

## 5. 技术创新亮点

### 5.1 Agent 自进化架构 (GEP)

> 基于 EvoMap GEP Protocol 实现

**GEP 进化循环：**

```
信号提取(Signal) → 基因选择(Gene) → 变异构建(Mutation) → GEP提示词
      ↑                                                        ↓
   记忆图(MemoryGraph)              ←──────── 记录结果(Outcome)
      ↑                                                        ↓
   反思(Reflection) ← 固化(Capsule) ←─── Hub共享 ←── RL奖励信号
```

**已注册能力：**
- 触发进化 / 查询进化状态 / 基因库管理 / 策略切换 / 记忆图检索
- 前端监控面板：`/console/agent-evolution`
- MCP 工具暴露：支持 Claude Desktop / Cursor 直接调用

### 5.2 Multica 架构借鉴 — 本地 Daemon + 云端任务队列

**核心增强：**

| 增强点 | 说明 |
|--------|------|
| **跨平台 Internal Packages** | `packages/core/` + `packages/ui/` + `packages/views/`，Web/Desktop 零预编译复用 |
| **严格状态管理分层** | TanStack Query 独占服务端状态，Zustand 独占客户端状态 |
| **Workspace 级 WS Hub** | 房间隔离 + 双认证模式（Web Cookie / Desktop Token） |
| **Daemon 运行时模型** | 本地 Daemon 轮询云端任务 → 本地执行 → 消息流上报 → WS 推送 |
| **会话恢复** | `PriorSessionID` 机制，Daemon 重启后恢复未完成任务 |

### 5.3 Hermes-Agent 借鉴 — AIZC Coder + 云端学习闭环

**六大增强：**

1. **可插拔上下文压缩引擎 (ContextEngine)** — 结构化 LLM 摘要 + 迭代更新
2. **插件化记忆架构 (MemoryManager)** — 本地文件记忆 + 云端 Hub 同步 + 用户建模
3. **技能系统 v2 (Skill System)** — `SKILL.md` 标准 + 条件激活 + 自改进机制
4. **Insights 使用洞察引擎** — Token 消耗 / 工具使用 / 活跃时段深度分析
5. **智能模型路由增强** — Cheap-vs-Strong 动态路由，降低简单问答成本
6. **Trajectory + RL 训练闭环** — 会话历史 → ReplayBuffer → 模型微调

---

## 6. 项目规模与代码资产

### 6.1 代码规模统计

| 模块 | 规模 | 说明 |
|------|------|------|
| **前端 (frontend-v2)** | 524+ TS/TSX 文件 | 33 个 Console 子功能 |
| **后端 (Go)** | 41 个服务文件 | 微服务架构 |
| **AIZC (Python)** | 265 文件 | AI 工作空间完整实现 |
| **K8s 配置** | 20 文件 | 完整容器化部署 |
| **参考项目** | 33 个项目 / 5.7GB | Hatchet, n8n, Vertex, Qlib, R2R, Dify 等 |

### 6.2 参考项目矩阵

| 领域 | 核心参考项目 | 应用位置 |
|------|-------------|----------|
| 工作流引擎 | Hatchet, n8n | `backend/internal/flowengine/` |
| 区块链 | Vertex, Aptos SDK | `backend/internal/dex/`, `sdk/aptos-sdk/` |
| 金融量化 | Qlib, FinRobot, FinRL | `backend/internal/quant/` |
| AI/ML | R2R, Dify, OpenHands | `backend/internal/workspace/` |
| 基础设施 | Harvester, Harness | K8S 集成、资源管理 |
| 网络代理 | FRP, v2ray | `edge-host/frpc/` |

---

## 7. 开发协作体系

### 7.1 多 Agent 协作模式

**Claude Code + OpenClaw 双工具协作：**

```
Claude Code (主力开发)
    ↓
领域 Agent (10个)
├── 后端: core, ai, market, infra, special
├── 前端: core, console, market
├── 合约: contracts
└── 边缘: edge

专项 Agent (8个)
├── security, performance, testing
├── devops, docs, data, ux, research
```

### 7.2 智能模型路由

| 场景 | 自动选择模型 |
|------|-------------|
| `.go`, `.proto` | DeepSeek V3.2 (后端专家) |
| `.tsx`, `.ts` | GLM-4.7 (前端专家) |
| `.move` | Devstral-2 (合约专家) |
| 架构设计 | Kimi K2.5 |
| 大文件 (>1000行) | Qwen 3.5-122B |
| 快速问答 | Step-3.5-Flash |

### 7.3 三层自愈内存架构

```
L1: MEMORY.md / heartbeat.md    (< 2KB)      紧凑指针索引
L2: .claude/memory/*.md          (按需加载)    主题化知识文件
L3: logs/*.log                   (仅 grep)     追加式原始执行日志
```

---

## 8. 安全与性能设计

### 8.1 安全规范

- **认证**：Keycloak 多域认证 + JWT Token 自动刷新
- **敏感信息**：全量环境变量管理，禁止硬编码
- **区块链安全**：钱包签名验证、交易用户确认、Gas 限制
- **API 安全**：HTTPS Only、CORS 严格配置、输入验证 (Zod)

### 8.2 性能指标

| 指标 | 目标 |
|------|------|
| LCP | < 2.5s |
| FID | < 100ms |
| CLS | < 0.1 |
| 首屏加载 | < 3s |
| API P95 | < 200ms |
| API P99 | < 500ms |

### 8.3 性能优化策略

- **代码分割**：Vite 自动分割 vendor / charts / blockchain 模块
- **懒加载**：React.lazy + Suspense
- **缓存策略**：Redis 热点数据 + 浏览器缓存 + Service Worker
- **Bundle 分析**：定期运行 `vite-bundle-visualizer`

---

## 9. 部署与运维

### 9.1 Kubernetes 部署配置

- **副本数**：3 个 Pod（高可用）
- **反向代理**：Nginx with gzip 压缩
- **安全头**：CSP, X-Frame-Options, HSTS
- **健康检查**：Liveness + Readiness 探针
- **TLS**：Let's Encrypt 自动证书
- **Ingress**：Traefik (aizcspace.com)

### 9.2 CI/CD 流程

```
代码推送 main
    ↓
自动构建 → 运行测试（单元 + E2E）→ 构建 Docker 镜像
    ↓
推送镜像仓库 → 更新 K8s Deployment → 滚动更新（零停机）
    ↓
健康检查验证
```

---

## 10. 项目优势与差异化竞争力

### 10.1 核心优势

1. **全栈自研**：从边缘设备到云端控制台，从智能合约到 AI 工作流，完整闭环
2. **AI-Native 设计**：不是"AI + 平台"，而是"以 AI 为核心驱动"的平台架构
3. **去中心化金融融合**：AI TOKEN 套利 + DEX 交易 + 量化工作台，三位一体的 DeFAI 生态
4. **Agent 自进化**：GEP 协议实现 Agent 的自主学习和能力提升
5. **Harness Engineering 深度实践**：生产级 Agent 开发体系，支持 7×24 自治运行

### 10.2 差异化定位

| 维度 | 传统 AI 平台 | GAAS Platform |
|------|-------------|---------------|
| 架构 | 单一云端 | 云端 + 边缘 + 桌面 三端统一 |
| AI 集成 | API 调用 | Agent 编排 + 自进化 |
| 工作台 | 孤立应用 | Hub 集中管理的生态闭环 |
| 经济模型 | 订阅制 | Token 经济 + 矿工套利 + DEX |
| 学习方式 | 人工训练 | RL 闭环 + GEP 进化 |

---

## 11. PPT 制作建议

### 建议结构（12-15 页）

1. **封面**：GAAS Platform — 多工作台去中心化 AI 生态平台
2. **项目愿景**：三大初心 + 商业模式闭环图
3. **整体架构**：分层架构图 + 三端统一
4. **技术栈**：前端 / 后端 / 区块链 三张技术卡片
5. **核心产品**：Console 33 功能 + AIZC 工作空间
6. **创新亮点 1**：GEP Agent 自进化架构
7. **创新亮点 2**：AIZC Coder + Daemon 运行时
8. **创新亮点 3**：Multica + Hermes 架构融合
9. **项目规模**：代码量 + 参考项目 + 团队配置
10. **开发体系**：多 Agent 协作 + 智能模型路由
11. **安全与性能**：关键指标 + 优化策略
12. **部署运维**：K8s + CI/CD 流程图
13. **竞争优势**：差异化对比矩阵
14. **未来规划**：Roadmap / 里程碑
15. **结语**：愿景重申 + 联系方式

### 设计建议

- **主色调**：科技蓝 + 深空黑（契合 Web3 + AI 主题）
- **图标风格**：线条图标，统一粗细
- **关键数字放大展示**：33 个功能模块、265 个 AIZC 文件、33 个参考项目
- **架构图使用深色背景 + 亮色线条**，增强科技感
- **多用对比表格**，信息密度高且易读
