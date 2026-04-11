# GAAS Platform - x402 + ERC-8004 + A2A 协议实现

## 概述

本模块实现了 GAAS Platform 的支付和 Agent 身份协议栈，包括：

1. **HTTP 402** - 基础支付协议
2. **x402** - 链上支付注册表协议
3. **ERC-8004** - Agent 身份和声誉协议
4. **A2A** - Agent 间通信协议

## 架构图

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              API Layer (Gin)                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│  /x402/*        /agents/*        /a2a/*        /api/* (protected)           │
│     │               │               │               │                       │
│     ▼               ▼               ▼               ▼                       │
├─────────────────────────────────────────────────────────────────────────────┤
│                           Service Layer                                      │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │ Facilitator │  │  ERC-8004   │  │    A2A      │  │    x402     │        │
│  │   Service   │  │   Service   │  │   Service   │  │ Middleware  │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
│         │               │               │               │                   │
│         └───────────────┴───────────────┴───────────────┘                   │
│                                 │                                           │
├─────────────────────────────────┼───────────────────────────────────────────┤
│                         Aptos Client (SDK)                                   │
├─────────────────────────────────┼───────────────────────────────────────────┤
│                                 ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    Aptos Local Private Chain                         │    │
│  │  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  │    │
│  │  │ x402_payment_    │  │ x402_agent_      │  │   AIZC/AIT       │  │    │
│  │  │   registry       │  │   identity       │  │   Tokens         │  │    │
│  │  └──────────────────┘  └──────────────────┘  └──────────────────┘  │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 文件结构

```
http402/
├── middleware.go           # 基础 HTTP 402 中间件
├── batch.go               # 批量支付处理器
├── x402_middleware.go     # x402 扩展中间件
├── erc8004_service.go     # ERC-8004 Agent 服务
├── facilitator.go         # Facilitator 服务实现
├── a2a_service.go         # A2A Agent 间通信服务
├── routes.go              # API 路由定义
└── .claude/
    └── CLAUDE.md          # 详细文档
```

## 快速开始

### 1. 部署智能合约

```bash
cd /home/anzhe/gaas-platform/contracts
./scripts/deploy-x402.sh local
```

### 2. 初始化服务

```go
import "gaas-platform/backend/internal/http402"

// 初始化所有服务
handler, err := http402.SetupServices(
    redisClient,
    aptosClient,
    facilitatorPrivateKey,
)
if err != nil {
    log.Fatal(err)
}

// 注册路由
handler.RegisterRoutes(router.Group("/v1"))
```

### 3. 使用 x402 保护 API

```go
// 创建 x402 中间件
x402Middleware := http402.NewX402Middleware(
    redisClient,
    aptosClient,
    facilitatorService,
    "aptos-local",
)

// 应用到路由
router.GET("/api/ai/:model", x402Middleware.Handler(http402.X402Config{
    ResourceID:     "api.model." + model,
    Price:          big.NewInt(100000000),  // 1 AIT
    TokenType:      "AIT",
    Network:        "aptos-local",
    FacilitatorURL: "https://facilitator.gaas.platform",
    MaxPaymentAge:  5 * time.Minute,
}))
```

### 4. 注册 Agent

```go
agentID, err := erc8004Service.RegisterAgent(
    ctx,
    "0x123...",                           // Owner
    "0xabc...",                           // Agent Hash
    "Trading Bot Alpha",                  // Name
    "AI trading agent for crypto",        // Description
    "https://agent.gaas.platform",        // Endpoint
    []string{"trading", "analysis"},      // Capabilities
)
```

### 5. Agent 间任务分配

```go
// 发现 Agent
agents, err := a2aService.DiscoverAgents(ctx, http402.AgentDiscoveryRequest{
    Capabilities:   []string{"trading"},
    MinTrustScore:  5000,
})

// 发送任务
resp, err := a2aService.SendTask(ctx, fromID, toID, http402.TaskRequest{
    Description: "Analyze BTC market",
    Budget:      big.NewInt(100000000),
    Deadline:    time.Now().Add(1 * time.Hour),
})
```

## API 端点

### x402 支付

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /x402/payments | 创建支付请求 |
| GET | /x402/payments/:id | 获取支付信息 |
| POST | /x402/payments/:id/settle | 结算支付 |
| POST | /x402/payments/:id/refund | 退款 |
| GET | /x402/prices/:resource_id | 获取资源价格 |
| POST | /x402/prices | 设置资源价格 |
| GET | /x402/stats | 获取统计 |

### ERC-8004 Agent

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /agents | 注册 Agent |
| GET | /agents/:id | 获取 Agent |
| GET | /agents/owner/:owner | 通过 Owner 获取 |
| PUT | /agents/:id | 更新 Agent |
| DELETE | /agents/:id | 停用 Agent |
| POST | /agents/:id/feedback | 提交反馈 |
| GET | /agents/:id/feedback | 获取反馈 |
| POST | /agents/:id/validations | 添加验证 |
| GET | /agents/:id/validations | 获取验证 |
| POST | /agents/:id/tee | 添加 TEE 证明 |
| GET | /agents/:id/tee | 获取 TEE 证明 |
| GET | /agents/:id/trust | 获取信任分数 |
| GET | /agents/:id/verify | 验证 Agent |
| GET | /agents/stats/global | 获取统计 |

### A2A 通信

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /a2a/discover | 发现 Agent |
| POST | /a2a/select | 选择 Agent |
| POST | /a2a/tasks | 发送任务 |
| POST | /a2a/tasks/:id/accept | 接受任务 |
| POST | /a2a/tasks/:id/reject | 拒绝任务 |
| POST | /a2a/tasks/:id/result | 提交结果 |
| POST | /a2a/payments/request | 请求支付 |
| POST | /a2a/payments/confirm | 确认支付 |
| GET | /a2a/stats | 获取统计 |

## 信任分数计算

```
信任分数 = (声誉分数 × 50 + 验证奖励 × 30 + 活跃度奖励 × 20) / 100

声誉分数: 0-10000 (基于用户反馈)
验证奖励: 每个有效验证 +1000 (上限 10000)
活跃度奖励: 每 100 笔交易 +100 (上限 10000)
```

## 代币支持

- **AIT** (token_type: 2) - 消费代币，用于 API 调用和 Agent 结算
- **AIZC** (token_type: 1) - 治理代币，用于质押和治理
- **USDC** (token_type: 3) - 稳定币支付选项

## 收益分配

- **API 调用**: 80% 卖家，20% 平台
- **Agent 任务**: 90% 执行 Agent，10% 平台

## 测试

```bash
# 运行合约测试
cd /home/anzhe/gaas-platform/contracts
aptos move test --filter x402

# 运行后端测试
cd /home/anzhe/gaas-platform/backend
go test ./internal/http402/...
```

## 参考

- [AP2 Lab](https://ap2lab.com/) - Agent Payments Protocol
- [x402 Protocol](https://github.com/coinbase/x402)
- [ERC-8004](https://eips.ethereum.org/EIPS/eip-8004) - Agent Identity Standard

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-25
