# GAAS Platform 项目文档汇总

> 整理时间: 2026-04-09
> 用途: 开发和修复BUG的基础参考文档

---

## 1. 项目概述

### 1.1 项目名称与定位
- **名称**: GAAS Platform (General AI Application Service)
- **定位**: 多工作台去中心化 AI 生态平台
- **愿景**: 让AI服务像水电一样普惠，同时通过去中心化激励让贡献者获得回报

### 1.2 核心价值
| 价值 | 说明 |
|------|------|
| 🌐 AI普惠 | 市场最低价的AI服务 |
| 💰 代币激励 | AIZC/AIT双代币经济 |
| 🤖 AI Agent | 7×24无人值守自动化 |
| 🔗 去中心化 | 区块链保障公平透明 |

### 1.3 初心回顾
1. **AI TOKEN 套利平台**: 让用户通过矿工中心以市场最低价获取 AI TOKEN
2. **多工作台生态闭环**: 用户设备 + OpenClaw → Hub集中管理 → 各工作台协调
3. **去中心化 AI 金融**: AI代理 7×24小时自动交易

---

## 2. 技术栈

### 2.1 后端技术栈
- **语言**: Go 1.24
- **框架**: Gin 1.11
- **数据库**: PostgreSQL 15 + Redis 7
- **消息队列**: NATS
- **K8S**: client-go 0.29

### 2.2 前端技术栈
- **框架**: React 19.1.1 + TypeScript 5.8.3
- **构建工具**: Vite 7.1.2
- **路由**: React Router 7.9.1
- **状态管理**: Zustand 5.0.3 + TanStack Query 5.74.0
- **UI组件**: shadcn/ui + Radix UI + Tailwind CSS 3.4.17
- **动画**: Framer Motion 11.0.3

### 2.3 区块链
- **平台**: Aptos (Move 语言)
- **代币**: AIZC (治理代币), AIT (实用代币)

---

## 3. 系统架构

### 3.1 整体架构
```
用户层 → 统一API层 → 业务模块层 → 统一数据层 → 基础设施层 → 区块链层
```

### 3.2 核心模块

#### 后端模块 (48个)
```
backend/internal/
├── ⭐ 核心模块
│   ├── token/          # 双代币系统 (AIZC/AIT)
│   ├── marketplace/   # 统一资源市场
│   ├── auth/          # Keycloak认证
│   ├── billing/       # 计费系统
│   └── miner/v2/      # AI账号共享
│
├── 🔗 区块链集成
│   ├── ad/
│   ├── dex/           # 去中心化交易
│   ├── escrow/        # 资金托管
│   ├── launchpad/     # 代币发行
│   └── governance/    # DAO治理
│
├── 🤖 AI能力
│   ├── agent/         # Agent编排
│   ├── gateway/       # DeerFlow桥接
│   ├── modelmarket/   # AI模型市场
│   ├── miner/v2/      # AI账号共享
│   ├── federated/     # 联邦学习
│   └── workflow/      # 工作流引擎
│
└── 💼 商业模块
    ├── financial/     # 金融工作台
    ├── video/         # 视频处理
    ├── ecommerce/     # 电商工作台
    ├── marketing/     # 营销自动化
    └── talent/        # 人才市场
```

#### 智能合约 (Aptos Move)
```
contracts/sources/
├── token/         # AIZC/AIT代币
├── marketplace/   # NFT交易市场
├── escrow/        # 托管合约
├── dex/           # AMM+OrderBook
├── launchpad/     # 众筹合约
├── governance/    # DAO合约
├── payment/       # 支付聚合
├── federated/     # 联邦学习
└── x402/          # HTTP402协议
```

---

## 4. 关键模块详解

### 4.1 Miner v2 - 矿工中心

**定位**: AI官方账号共享挖矿，AIT代币激励

**核心业务**:
1. 矿工账号管理 (Claude/OpenAI/Gemini)
2. 住宅IP代理服务
3. AIT奖励计算与发放
4. 多时段价格策略
5. Harvester VM管理 (K8S/ARM)
6. 订阅费自动扣除
7. AI模型网关集成

**关键API**:
```yaml
POST   /api/v1/miner/register              # 注册矿工
GET    /api/v1/miner/accounts              # 账号列表
POST   /api/v1/miner/accounts              # 添加账号
GET    /api/v1/miner/rewards               # 收益概览
POST   /api/v1/miner/rewards/withdraw      # 申请提现
POST   /api/v1/miner/gateway/forward       # 转发请求
```

**AIT奖励计算**:
- 平台手续费: 20%
- 矿工获得: 80%
- 30天锁定期

**文件位置**: `backend/internal/miner/v2/CLAUDE.md`

---

### 4.2 Marketplace - 资源市场

**定位**: 5大市场资源交易

**市场类型**:
- AI模型 (ai-model)
- API市场 (api)
- MCP市场 (mcp)
- Skill市场 (skill)
- 人才市场 (talent)
- CLI工具 (cli)
- 工作流模板 (recipe)

**计费方式**:
- 免费 (free)
- 一次性买断 (one_time)
- 订阅制 (subscription)
- 按量计费 (usage)

**关键API**:
```yaml
GET    /api/v1/marketplace/resources       # 资源列表
POST   /api/v1/marketplace/resources       # 创建资源
POST   /api/v1/marketplace/resources/:id/purchase  # 购买
GET    /api/v1/marketplace/ai-models       # AI模型列表
GET    /api/v1/marketplace/search          # 搜索
```

**文件位置**: `backend/internal/marketplace/CLAUDE.md`

---

### 4.3 Billing - 计费系统

**定位**: 统一计费，10%平台抽成

**费率设计**:
| 类型 | 费率 |
|------|------|
| 资源交易 | 10% |
| AI服务 | 按量计费 |
| 工作台订阅 | 配置价 |

**关键API**:
```yaml
GET    /api/v1/billing/invoices       # 账单
GET    /api/v1/billing/transactions   # 交易
POST   /api/v1/billing/withdraw       # 提现
```

**文件位置**: `backend/internal/billing/CLAUDE.md`

---

### 4.4 Auth - 认证模块

**定位**: 统一认证，Keycloak集成

**核心业务**:
1. Token管理
2. 会话追踪
3. 权限控制

**关键API**:
```yaml
POST   /auth/login          # 登录
POST   /auth/logout         # 登出
POST   /auth/refresh        # 刷新
GET    /auth/me             # 当前用户
POST   /auth/wallet/login   # 钱包登录
```

**文件位置**: `backend/internal/auth/CLAUDE.md`

---

### 4.5 Token - 双代币系统

**AIZC (治理代币)**:
- 用途: 治理投票、质押、交易媒介
- 发行: 固定总量

**AIT (实用代币)**:
- 用途: AI服务支付、矿工奖励
- 发行: 根据使用量动态铸造

**文件位置**: `backend/internal/token/CLAUDE.md`

---

## 5. 合约模块

### 5.1 Marketplace 合约

**定位**: 去中心化 NFT/资产交易市场

**核心功能**:
- NFT/数字资产的挂单出售
- 竞价购买机制
- 直接购买（一口价）
- 取消挂单
- 订单结算与资产转移
- 平台手续费收取 (20%)

**关键接口**:
```move
public entry fun publish_listing(...)   # 发布挂单
public entry fun bid(...)               # 竞价
public entry fun buy(...)               # 直接购买
public entry fun cancel_listing(...)    # 取消挂单
public entry fun settle(...)            # 结算
```

**文件位置**: `contracts/sources/marketplace/contract/CLAUDE.md`

---

## 6. 前端架构

### 6.1 项目结构
```
frontend/
├── src/
│   ├── features/          # 功能模块
│   │   └── console/       # 控制台功能
│   ├── pages/             # 页面组件
│   ├── components/        # 通用组件
│   ├── hooks/             # 自定义 Hooks
│   ├── stores/            # 状态管理
│   └── services/          # API 服务
```

### 6.2 导航结构
1. **概览** - 仪表板
2. **市场** - AI模型市场、API市场、MCP市场、SKILL市场、人才市场
3. **工作台** - 开发工作台、量化工作台、视频工作台、金融工作台
4. **工具** - 工作流、知识与数据、外部集成、部署
5. **区块链** - 代币市场、钱包、代币经济、跨链桥
6. **社区** - 社区论坛、组织
7. **设置** - 费用/账单、个人设置、系统设置

**文件位置**: `frontend/README.md`

---

## 7. 开发路线图

### Phase 1: 核心闭环 (Week 1-6) ⭐当前
- [ ] Token合约部署 (AIZC/AIT)
- [ ] Escrow合约
- [ ] Marketplace合约
- [ ] 后端API完善
- [ ] 前端交易界面

### Phase 2: DeFi扩展 (Week 7-12)
- [ ] DEX合约 (AMM + IL保护)
- [ ] Launchpad合约 (强制KYC)
- [ ] Governance合约 (veAIZC投票)
- [ ] 流动性管理 (IDO众筹)

### Phase 3: AI能力 (Week 13-18)
- [ ] miner/v2核心
- [ ] 住宅IP代理
- [ ] 额度计量系统
- [ ] AIT奖励计算
- [ ] Federated联邦学习

### Phase 4: 精准广告 (Week 19-22)
- [ ] 广告合约
- [ ] 用户画像系统
- [ ] X402协议
- [ ] 跨链桥

### Phase 5: 生态完善 (Week 19-24)
- [ ] 视频工作台
- [ ] 电商工作台
- [ ] 营销工作台
- [ ] 国际化 (12语言)
- [ ] 移动端

---

## 8. 关键文档索引

### 8.1 架构文档
- [ARCHITECTURE.md](../ARCHITECTURE.md) - 详细架构
- [ARCHITECTURE_STANDARDIZATION.md](../ARCHITECTURE_STANDARDIZATION.md) - 标准化设计
- [DEVELOPMENT_ROADMAP.md](../DEVELOPMENT_ROADMAP.md) - 开发路线图
- [PROJECT_SYSTEM_DESIGN.md](../PROJECT_SYSTEM_DESIGN.md) - 项目系统与MCP架构

### 8.2 主控文档
- [MASTER_CLAUDE.md](../MASTER_CLAUDE.md) - 超级主控文档
- [CLAUDE.md](../CLAUDE.md) - 项目完整架构

### 8.3 后端模块文档
| 模块 | 路径 |
|------|------|
| 用户系统 | `backend/internal/user/CLAUDE.md` |
| 钱包 | `backend/internal/wallet/CLAUDE.md` |
| KYC | `backend/internal/kyc/CLAUDE.md` |
| 矿工中心 | `backend/internal/miner/v2/CLAUDE.md` |
| 代币 | `backend/internal/token/CLAUDE.md` |
| 市场 | `backend/internal/marketplace/CLAUDE.md` |
| 计费 | `backend/internal/billing/CLAUDE.md` |
| 认证 | `backend/internal/auth/CLAUDE.md` |

### 8.4 合约文档
| 合约 | 路径 |
|------|------|
| Marketplace | `contracts/sources/marketplace/contract/CLAUDE.md` |
| Launchpad | `contracts/sources/launchpad/contract/CLAUDE.md` |
| Governance | `contracts/sources/governance/contract/CLAUDE.md` |
| Agent | `contracts/sources/agent/CLAUDE.md` |
| DEX | `contracts/sources/dex/CLAUDE.md` |

---

## 9. 开发规范

### 9.1 代码规范
- **Go**: Effective Go + golangci-lint
- **TypeScript**: ESLint + Prettier
- **Git**: Conventional Commits

### 9.2 提交规范
```
<type>(<scope>): <subject>

<body>

<footer>
```

**类型**:
- `feat` - 新功能
- `fix` - Bug修复
- `docs` - 文档更新
- `style` - 代码格式
- `refactor` - 重构
- `perf` - 性能优化
- `test` - 测试
- `chore` - 构建/工具
- `contract` - 智能合约

### 9.3 测试要求
- 后端单元测试覆盖率 > 80%
- 前端单元测试覆盖率 > 80%
- 集成测试覆盖核心 API
- E2E 测试覆盖关键用户流程

---

## 10. 常用命令

### 10.1 后端开发
```bash
# 编译
cd backend && go build ./cmd/server

# 测试
cd backend && go test ./... -v -cover

# 运行
cd backend && go run cmd/server/main.go
```

### 10.2 前端开发
```bash
# 安装依赖
cd frontend && npm install

# 开发服务器
cd frontend && npm run dev

# 构建
cd frontend && npm run build

# 类型检查
cd frontend && npm run typecheck
```

### 10.3 合约开发
```bash
# 编译
cd contracts && aptos move compile

# 测试
cd contracts && aptos move test

# 部署
cd contracts && aptos move publish
```

### 10.4 Docker
```bash
# 启动全部服务
docker-compose -f deploy/docker-compose.yml up

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

---

## 11. 重要提示

1. **先跑通闭环**: 不要试图一次性完成所有模块
2. **测试优先**: 每个模块至少80%覆盖率才能合并
3. **文档同步**: 代码更新必须同步更新CLAUDE.md
4. **依赖管理**: 避免循环依赖，使用EventBus解耦

---

*最后更新: 2026-04-09*
*维护者: GAAS Platform Team*
