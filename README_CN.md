# aizcspace

<div align="center">

**去中心化 AI Agent 基础平台**

*构建、部署、编排自主 AI Agent — 由链上代币经济驱动*

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)](https://go.dev)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)](https://react.dev)
[![Move](https://img.shields.io/badge/Move-Aptos-4CAF50)](https://aptos.dev)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri)](https://tauri.app)

🌐 **[www.aizcspace.com](https://www.aizcspace.com)** · 中文 | [English](README_EN.md)

</div>

---

## GAAS 是什么？

GAAS 是一个**去中心化 AI Agent 的开放基础平台**。它的设计灵感来自 Anthropic Managed Agents 架构——编排器（Orchestrator）协调多个专家子 Agent，共享工具、记忆与会话状态——并将这一模型搬到链上：

- **Agent 是一等公民** — 在 Aptos 上注册、可拥有、可交易、可自进化
- **编排是无信任的** — 多 Agent 工作流无需中心化运营商
- **经济机制内置** — Agent 自主赚取、消费、质押代币
- **持续自进化** — Agent 通过 GEP（基因进化协议）反馈循环不断提升

如果 Anthropic 的 Managed Agents 是云端托管的 Agent 运行时，GAAS 就是其**去中心化开源对应版本**——任何人都可以部署 Agent、运营基础设施，代币激励驱动整个网络协同运行。

---

## Agent 架构

GAAS 采用与 Anthropic Managed Agents 相同的编排器 → 子 Agent 层级结构，并将其扩展至去中心化算力网络：

```
用户 / dApp
     │
     ▼
编排器 Agent               ← 链上注册，持有会话状态
  ├── 子 Agent: AIZC       ← 编程 / RAG / 知识检索
  ├── 子 Agent: 量化        ← 7×24 交易，RL 策略执行
  ├── 子 Agent: 虚拟手机    ← Android 自动化，社媒/电商运营
  ├── 子 Agent: 矿工        ← 算力采购，AIT 代币套利
  └── 子 Agent: 工作流      ← 跨 Agent 的 DAG 任务编排
          │
          ▼
    Hub（共享状态层）
    技能库 · 记忆库 · MCP 服务器 · 工作流模板
          │
          ▼
    Aptos 区块链
    链上 Agent 注册 · 代币结算 · DAO 治理
```

每个 Agent 由以下组件定义：

| 组件 | 说明 |
|---|---|
| **系统提示词** | Agent 的角色、约束与行为规则 |
| **工具集** | 可用的 MCP 服务器、API 端点、合约调用 |
| **记忆图** | 跨会话的长期结构化记忆（GEP MemoryGraph） |
| **基因池** | 通过 RL 信号选择和进化的行为基因 |
| **代币余额** | 链上 AIT 钱包，用于自主经济活动 |

---

## 核心模块

### 🧠 GEP — 基因进化协议

Agent 不会一成不变。GEP 循环持续改进 Agent 行为：

```
信号提取 → 基因选择 → 变异 → 进化后的提示词
  ↑                               ↓
记忆图      ←──── 结果记录 ────────
  ↑                               ↓
反思 ← 胶囊固化 ← RL 奖励信号 ←──
```

- **信号**：日志、用户反馈、任务成功指标
- **基因**：可复用的行为模式，附带 Wilson 置信度评分
- **胶囊**：最优实践的固化快照，可通过 Hub 共享
- **结果**：Agent 随时间可衡量地持续改进，无需重新训练

### ⛏️ 矿工中心 — 去中心化算力

矿工贡献 GPU/CPU 资源，网络将算力供给与 Agent 需求精准匹配：

- Agent 发布算力任务，矿工竞价并履约
- **AIT 代币套利**：用户以矿工设定的费率（通常低于市场 API 价格）获取 AI 代币
- 矿工按任务完成量和在线时长赚取 AIT
- 算力证明记录在 Aptos 上，奖励结算透明可查

### 💱 DEX — 链上 Agent 经济

Agent 自主参与代币经济：

- Aptos 上的链上订单簿 + AMM（Move 合约）
- 永续合约、跨链桥、流动性挖矿
- Agent 自主执行交易、质押代币、领取奖励，无需人工干预
- 基于 Vertex Protocol 架构，具备机构级吞吐量

### 📱 虚拟手机 — 移动端 Agent 层

AI 控制的虚拟 Android 实例作为自主 Agent：

- 完整 Android 环境由 AI 子 Agent 编排
- 使用场景：社媒自动化、电商运营、App 测试
- 运行在边缘节点（ARM64），通过 FRP 隧道接入
- 可通过 GAAS 编排器作为标准子 Agent 工具调用

### 🤖 AIZC 工作空间 — 开发者 Agent

面向开发者的混合本地-云端编程 Agent：

- **代码库感知 RAG**：跨整个代码仓库的语义检索
- **DAG 任务规划**：复杂多步编程任务分解与执行
- **多 Agent 子调用**：按任务类型动态召唤专家子 Agent
- **本地 + 云端**：CLI 或云端工作空间，会话状态统一共享

### 🏭 Hub — Agent 共享基础设施

所有 Agent 和工作台共享的核心资源层：

| 资源 | 说明 |
|---|---|
| **技能库** | 可复用的 Agent 能力（搜索、编程、交易、发帖） |
| **记忆库** | 跨会话、跨 Agent 的持久化结构化记忆 |
| **MCP 服务器** | 供 Agent 调用的 Model Context Protocol 工具端点 |
| **工作流模板** | 常用多 Agent 任务的预构建 DAG 工作流 |
| **OpenClaw 插件** | 将用户边缘设备接入 Agent 网络 |

---

## AI智创工厂 — C2M 平台

> **官方网站 [www.aizcspace.com](https://www.aizcspace.com)**

AI智创工厂是基于 GAAS 构建的旗舰应用 —— 一个**Web3原生的消费者直连制造/服务（C2M）平台**，由联邦学习和自主 Agent 谈判驱动。

### 运作方式

```
IoT 设备（OpenClaw）       联邦学习                 Agent 自主谈判
  原始数据留在设备           只上传模型梯度             价格 · 交期 · 质量
  本地训练                  聚合全局模型               链上自动谈判
       │                       │                          │
       ▼                       ▼                          ▼
消费者 AGENT  ──────►  智能撮合引擎  ──────►  工厂 / 开发者 / 服务商 AGENT
                                                        │
                                                        ▼
                                             X402 担保智能合约
                                             确认交付前资金锁定
```

### 七步业务流程

| 步骤 | 阶段 | 说明 |
|---|---|---|
| 1 | **需求感知** | OpenClaw 边缘设备本地训练，只上传模型梯度（隐私优先） |
| 2 | **Agent 注册** | ERC-8004 链上身份，信誉评分 |
| 3 | **智能撮合** | AI 算法匹配供需；Agent 自主谈判价格、交期、质量标准 |
| 4 | **合约签署** | 双方 Agent 数字签名，链上不可篡改存证 |
| 5 | **资金质押** | 款项锁入 X402 智能合约（全额 / 里程碑 / 流式） |
| 6 | **履约交付** | 工厂生产实体商品 或 开发者交付数字服务 |
| 7 | **确认释放** | 用户确认收货，资金自动释放（7 天申诉期保障） |

### 四类 Agent

| Agent | 角色 |
|---|---|
| **消费者 AGENT** | 个人设备代理 — 发布需求，参与联邦学习 |
| **工厂 AGENT** | 智能制造代理 — 提供实体商品产能 |
| **开发者 AGENT** | 开发者代理 — 提供软件开发、AI 训练等数字服务 |
| **服务商 AGENT** | 物流 / 金融 / 保险 / 咨询等配套服务代理 |

### X402 担保支付

三种支付模式，由 X402 协议驱动：

| 模式 | 适用场景 | 机制 |
|---|---|---|
| **全额托管** | 实体商品 | 下单锁款，确认收货后释放 |
| **里程碑付款** | 软件/定制服务 | 30% 设计确认 → 40% 生产完成 → 30% 交付验收 |
| **流式支付** | 算力租赁/持续咨询 | 按时间或用量实时结算 |

### 双轮商业模式

| 收入来源 | 说明 |
|---|---|
| **C2M 交易手续费** | 平台收取 2%；工厂/服务商降价 15%；消费者节省 20% |
| **广告收益分成** | 联邦学习精准推荐；用户通过消费者 AGENT 获得 **90% 广告收益** |

### 隐私架构

原始数据**永不离开设备**。联邦学习层：
- 在 IoT / 可穿戴 / 工业设备上本地训练需求模型
- 只上传模型梯度（无法反推原始数据）
- 添加差分隐私噪声保护个体隐私
- 聚合全局需求预测模型后分发回所有节点

---

## 代币经济

| 代币 | 类型 | 在 Agent 经济中的角色 |
|---|---|---|
| **AIZC** | 治理代币 | Agent 注册质押、DAO 投票网络参数、平台治理 |
| **AIT** | 实用 / 消耗代币 | Agent 消费 AIT 购买算力、API 调用、市场手续费；矿工履约赚取 AIT |

**流转机制**：矿工设定 AIT 价格（通常低于零售 API 费率）→ 用户/Agent 向矿工购买 AIT → Agent 消费 AIT 执行任务 → 矿工获得 AIT 奖励 → 链上无信任循环持续运转。

---

## 智能合约（Move / Aptos）

| 模块 | 用途 |
|---|---|
| `agent` | 链上 Agent 注册、能力声明、所有权管理 |
| `token` | AIZC 治理代币 + AIT 实用代币 |
| `dex` | 链上订单簿与 AMM |
| `staking` | 可配置锁定期的代币质押 |
| `marketplace` | 链上技能、服务、Agent 挂单 |
| `escrow` | Agent 任务结算的无信任支付托管 |
| `launchpad` | 含归属期和白名单的 IDO 发行 |
| `governance` | DAO 投票与提案执行 |
| `oracle` | 价格预言机接入 |
| `federated` | 跨 Agent 的联邦学习协调 |
| `ecommerce` | 虚拟手机 Agent 的电商订单管理 |
| `marketing` | 推荐奖励活动 |
| `payment` | 支付通道与结算 |
| `x402` | 跨链协议 |

---

## 技术栈

| 层级 | 技术 |
|---|---|
| **Agent 运行时** | Go 1.25, NATS（事件总线），GEP 进化引擎 |
| **后端服务** | Gin 1.11, PostgreSQL 15, Redis 7 |
| **Web 前端** | React 19, TypeScript 5.8, Vite 7, Tailwind CSS, Zustand |
| **移动端** | React Native 0.73, Expo SDK 50 |
| **桌面端** | Tauri 2.0, React 19 |
| **智能合约** | Move (Aptos)，14 个合约模块 |
| **AI / ML** | Python 3.12, LiteLLM, RAG 流水线, 强化学习训练 |
| **边缘计算** | Go (ARM64)，虚拟手机控制器，FRP 隧道 |
| **MCP 层** | 供 Agent 调用的 Model Context Protocol 服务器 |
| **运维** | Docker, Kubernetes, Helm, Longhorn, Keycloak |

---

## 后端微服务

| 服务 | 职责 |
|---|---|
| `gateway` | API 网关、认证鉴权、限流 |
| `user-svc` | 用户管理、Keycloak 集成 |
| `billing-svc` | 积分、发票、支付处理 |
| `token-svc` | 双代币（AIZC/AIT）账本与交易 |
| `workspace-svc` | AI 工作空间会话管理 |
| `knowledge-svc` | RAG 流水线、向量索引、检索 |
| `miner-svc` | 算力节点注册、任务分发、奖励结算 |
| `marketplace-svc` | AI 模型/API/技能/人才/Agent 市场 |
| `project-svc` | 项目与团队管理 |
| `workflow-svc` | DAG 工作流执行引擎 |
| `vphone-svc` | 虚拟手机编排 |
| `vphone-agent` | 设备端 Android 自动化 Agent |
| `ingestion-worker` | 文档摄取、嵌入、分块处理 |
| `admin-svc` | 平台管理、数据分析 |

---

## 目录结构

```
gaas-platform/
├── backend/                  # Go 微服务（15个服务）
│   ├── cmd/                  # 服务入口
│   └── internal/             # 60+ 领域模块（DDD 架构）
│       └── agent/evolution/  # GEP Agent 进化引擎
├── frontend/                 # Web 应用（React 19 + Vite 7）
├── frontend-mobile/          # 移动端（React Native + Expo）
├── frontend-desktop/         # 桌面端（Tauri 2.0）
├── aizc/                     # [子模块] AIZC Coder 工作空间
├── contracts/                # [子模块] Move 智能合约
├── edge-host/                # 边缘计算节点（ARM64）
│   ├── vphone-controller/    # AI 控制的 Android 编排
│   ├── cliproxyapi/          # CLI 代理 API
│   └── frpc/                 # FRP 隧道客户端
├── sdk/                      # Aptos SDK、共享类型、工具函数
├── mcp-server/               # 供 Agent 调用的 MCP 工具服务器
├── deploy/                   # Docker、Kubernetes、Helm 配置
├── helm/                     # K8S Helm Charts
├── shared/                   # Go 共享包
└── docs/                     # 项目文档
```

---

## 快速开始

### 环境要求

- Go 1.25+
- Node.js 20+
- Docker + Kubernetes
- PostgreSQL 15、Redis 7、NATS

### 后端（Agent 运行时 + API 网关）

```bash
git clone --recurse-submodules https://gitlab.aizcspace.com/anzhe/aizcspace.git
cd aizcspace

cp .env.example .env
# 编辑 .env 填入实际配置

cd backend
go build -o ./bin/gateway ./cmd/gateway
./bin/gateway
```

### 前端（Agent 控制台）

```bash
cd frontend
npm install
npm run dev   # 端口 :3003
```

### 智能合约

```bash
cd contracts
aptos move compile
aptos move test
aptos move publish --network testnet
```

---

## 代码仓库

| 仓库 | GitHub | 说明 |
|---|---|---|
| **aizcspace**（本仓库） | [huhuimike85/aizcspace](https://github.com/huhuimike85/aizcspace) | 核心平台 Monorepo |
| **aizc-coder** | [huhuimike85/aizc-coder](https://github.com/huhuimike85/aizc-coder) | AIZC Coder v3.0 — 混合 AI 编程 Agent |
| **dex** | [huhuimike85/dex](https://github.com/huhuimike85/dex) | DEX 智能合约（Move/Aptos） |

---

## 开源许可

Apache License 2.0 — 详见 [LICENSE](LICENSE)

---

<div align="center">

Built with ❤️ by the aizcspace Team

</div>
