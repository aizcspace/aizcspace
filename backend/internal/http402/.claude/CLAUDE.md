# HTTP 402 / x402 / ERC-8004 协议实现

GAAS Platform 的支付和 Agent 身份协议实现，包含基础 HTTP 402、x402 支付协议和 ERC-8004 Agent 身份协议。

## 核心功能

### 1. HTTP 402 基础协议
- 识别需要付费的 API 请求
- 检查用户余额
- 返回 HTTP 402 响应
- 验证 Aptos 链上交易
- Redis 缓存已验证的支付

### 2. x402 支付协议
- 链上支付注册表（Payment Registry）
- Facilitator 验证/结算服务
- 多代币支持（AIZC/AIT/USDC）
- 支付状态管理（Pending/Completed/Refunded/Expired）
- 资源定价配置

### 3. ERC-8004 Agent 身份协议
- Agent 注册和管理
- 声誉反馈系统
- 验证证明（TEE/Social/Economic/Code）
- 信任分数计算
- Agent 间交互验证

## 目录结构

```
http402/
├── middleware.go           # 基础 HTTP 402 中间件
├── batch.go               # 批量支付处理器
├── x402_middleware.go     # x402 扩展中间件
├── erc8004_service.go     # ERC-8004 Agent 服务
├── facilitator.go         # Facilitator 服务实现
├── a2a_service.go         # A2A Agent 间通信服务
└── .claude/
    └── CLAUDE.md          # 本文档
```

## 智能合约

### x402 Payment Registry
位置: `/contracts/sources/x402/payment_registry.move`

```move
module gaas_platform::x402_payment_registry {
    struct Payment has key, store {
        id: u64,
        payer: address,
        recipient: address,
        amount: u64,
        token_type: u8,      // 1=AIZC, 2=AIT, 3=USDC
        resource_id: String,
        nonce: u64,
        expires_at: u64,
        status: u8,          // 0=pending, 1=completed, 2=refunded, 3=expired
        facilitator: address,
        created_at: u64,
        settled_at: u64,
    }
}
```

核心函数:
- `create_payment` - 创建支付请求（锁定资金）
- `settle_payment` - Facilitator 结算支付
- `refund_payment` - 退款处理
- `expire_payment` - 标记过期支付
- `set_resource_price` - 设置资源定价

### ERC-8004 Agent Identity
位置: `/contracts/sources/x402/agent_identity.move`

```move
module gaas_platform::x402_agent_identity {
    struct AgentIdentity has key, store {
        agent_id: u64,
        owner: address,
        agent_hash: vector<u8>,
        name: String,
        description: String,
        endpoint: String,
        capabilities: vector<String>,
        reputation_score: u64,   // 0-10000
        trust_score: u64,
        transaction_count: u64,
        is_active: bool,
    }
}
```

核心函数:
- `register_agent` - 注册 Agent
- `update_agent` - 更新 Agent 信息
- `submit_feedback` - 提交声誉反馈
- `add_validation_proof` - 添加验证证明
- `add_tee_attestation` - 添加 TEE 证明
- `calculate_trust_score` - 计算信任分数

## HTTP 402 协议

### 1. 返回 402 响应
```http
HTTP/1.1 402 Payment Required
Content-Type: application/json
X-Payment-Required: true
X-Payment-Amount: 0.001
X-Payment-Currency: AIT
X-Payment-Address: 0x...
X-Payment-Chain: aptos

{
  "error": "payment_required",
  "message": "This API requires payment",
  "payment": {
    "amount": "0.001",
    "currency": "AIT",
    "recipient": "0x...",
    "chain": "aptos"
  }
}
```

### 2. 携带支付凭证重试
```http
GET /api/v1/models/gpt-4/call
Authorization: Bearer <token>
X-Payment-Tx: 0x... (Aptos 交易哈希)
```

## x402 协议

### x402 支付流程

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Client    │────▶│   Server    │────▶│ Facilitator │────▶│   Aptos     │
└─────────────┘     └─────────────┘     └─────────────┘     └─────────────┘
       │                   │                   │                   │
       │ 1. Request        │                   │                   │
       │──────────────────▶│                   │                   │
       │                   │                   │                   │
       │ 2. 402 Response   │                   │                   │
       │◀──────────────────│                   │                   │
       │   (Payment ID)    │                   │                   │
       │                   │                   │                   │
       │ 3. On-chain       │                   │                   │
       │    Payment        │                   │                   │
       │──────────────────────────────────────▶│                   │
       │                   │                   │                   │
       │                   │                   │ 4. Lock Funds     │
       │                   │                   │──────────────────▶│
       │                   │                   │                   │
       │ 5. Request +      │                   │                   │
       │    Payment Proof  │                   │                   │
       │──────────────────▶│                   │                   │
       │                   │                   │                   │
       │                   │ 6. Verify         │                   │
       │                   │──────────────────▶│                   │
       │                   │                   │                   │
       │                   │                   │ 7. Settle         │
       │                   │                   │──────────────────▶│
       │                   │                   │                   │
       │ 8. Response       │                   │                   │
       │◀──────────────────│                   │                   │
```

### x402 402 响应格式
```json
{
  "x402_version": "gaas-x402-1.0",
  "network": "aptos-local",
  "token": "AIT",
  "amount": "100000000",
  "service_address": "0x...",
  "resource_id": "api.model.gpt4",
  "payment_id": 12345,
  "expires_at": 1704067200,
  "facilitator_url": "https://facilitator.gaas.platform",
  "chain_id": 1,
  "message": "Payment required to access this resource"
}
```

### x402 支付证明格式
```json
{
  "payment_id": 12345,
  "tx_hash": "0x...",
  "payer_signature": "0x...",
  "payer": "0x...",
  "recipient": "0x...",
  "amount": "100000000",
  "token_type": "AIT",
  "resource_id": "api.model.gpt4",
  "nonce": 1234567890,
  "timestamp": 1704067200
}
```

## ERC-8004 Agent 身份协议

### Agent 注册
```go
// 注册新 Agent
agentID, err := erc8004Service.RegisterAgent(
    ctx,
    owner,           // Owner 地址
    agentHash,       // Agent 哈希（代码/配置哈希）
    name,            // Agent 名称
    description,     // 描述
    endpoint,        // 服务端点
    capabilities,    // 能力列表 ["nlp", "vision", "trading"]
)
```

### 信任分数计算
```
信任分数 = (声誉分数 × 50 + 验证奖励 × 30 + 活跃度奖励 × 20) / 100

声誉分数: 0-10000 (基于用户反馈)
验证奖励: 每个有效验证 +1000 (上限 10000)
活跃度奖励: 每 100 笔交易 +100 (上限 10000)
```

### Agent 验证流程
```go
// 验证 Agent 身份
result, err := erc8004Service.VerifyAgentIdentity(
    ctx,
    agentID,
    requiredTrustScore,  // 最低信任分数要求
)

// 返回结果
{
    "agent_id": 123,
    "verified": true,
    "trust_score": 8500,
    "endpoint": "https://agent.example.com",
    "capabilities": ["nlp", "trading"]
}
```

## A2A (Agent-to-Agent) 协议

### A2A 消息格式
```json
{
  "message_id": "uuid",
  "from_agent": 123,
  "to_agent": 456,
  "message_type": "task_request",  // task_request, task_response, payment_request, payment_response
  "payload": {
    "task_id": "uuid",
    "description": "Analyze market data",
    "budget": "100000000",  // AIT
    "deadline": 1704067200
  },
  "signature": "0x...",
  "timestamp": 1704067200
}
```

### A2A 交互流程
```
┌─────────────┐           ┌─────────────┐           ┌─────────────┐
│  Agent A    │───────────│  A2A Hub    │───────────│  Agent B    │
└─────────────┘           └─────────────┘           └─────────────┘
       │                         │                         │
       │ 1. Discover             │                         │
       │────────────────────────▶│                         │
       │                         │                         │
       │ 2. Agent List           │                         │
       │◀────────────────────────│                         │
       │                         │                         │
       │ 3. Send Task            │                         │
       │────────────────────────▶│                         │
       │                         │ 4. Forward              │
       │                         │────────────────────────▶│
       │                         │                         │
       │                         │ 5. Accept + Payment     │
       │                         │◀────────────────────────│
       │                         │                         │
       │ 6. Payment Required     │                         │
       │◀────────────────────────│                         │
       │                         │                         │
       │ 7. x402 Payment         │                         │
       │──────────────────────────────────────────────────▶│
       │                         │                         │
       │                         │ 8. Task Result          │
       │                         │◀────────────────────────│
       │                         │                         │
       │ 9. Result + Payment     │                         │
       │◀────────────────────────│                         │
```

## 实现示例

### 基础 HTTP 402 中间件
```go
// HTTP 402 中间件
func HTTP402Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 检查是否需要付费
        if !requiresPayment(c.Request.URL.Path) {
            c.Next()
            return
        }

        // 2. 检查支付凭证
        txHash := c.GetHeader("X-Payment-Tx")
        if txHash == "" {
            // 返回 402
            c.JSON(402, Payment402Response{
                Error: "payment_required",
                Payment: PaymentInfo{
                    Amount: "0.001",
                    Currency: "AIT",
                    Recipient: getRecipient(),
                    Chain: "aptos",
                },
            })
            c.Abort()
            return
        }

        // 3. 验证支付
        if !verifyPayment(txHash) {
            c.JSON(400, gin.H{"error": "invalid_payment"})
            c.Abort()
            return
        }

        // 4. 放行请求
        c.Next()
    }
}
```

### x402 中间件使用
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
    ResourceID:     "api.model." + c.Param("model"),
    Price:          big.NewInt(100000000),  // 1 AIT
    TokenType:      "AIT",
    Network:        "aptos-local",
    FacilitatorURL: "https://facilitator.gaas.platform",
    MaxPaymentAge:  5 * time.Minute,
}))
```

### ERC-8004 服务使用
```go
// 创建 ERC-8004 服务
erc8004Service := http402.NewERC8004Service(aptosClient, redisClient)

// 注册 Agent
agentID, err := erc8004Service.RegisterAgent(
    ctx,
    "0x123...",
    "0xabc...",
    "Trading Bot",
    "AI trading agent",
    "https://agent.example.com",
    []string{"trading", "analysis"},
)

// 验证 Agent
result, err := erc8004Service.VerifyAgentIdentity(ctx, agentID, 5000)
if result.Verified {
    // Agent 可信，可以交互
}
```

### A2A 服务使用
```go
// 创建 A2A 服务
a2aService := http402.NewA2AService(erc8004Service, x402Middleware)

// 发现 Agent
agents, err := a2aService.DoverifyAndSelectAgent(ctx, []string{"trading"}, 5000)

// 发送任务
taskResp, err := a2aService.SendTask(ctx, fromAgentID, toAgentID, http402.TaskRequest{
    Description: "Analyze BTC market",
    Budget:      big.NewInt(100000000),
    Deadline:    time.Now().Add(1 * time.Hour),
})
```

## 代币使用

- **AIT（消费代币）**: 用于 API 调用支付和 Agent 间结算
- **AIZC（治理代币）**: 用于质押和治理投票
- **USDC**: 稳定币支付选项

## 收益分配

- **API 调用**: 80% 卖家，20% 平台
- **Agent 任务**: 90% 执行 Agent，10% 平台

## 参考项目

- 边缘主机 HTTP 402 实现：`../../edge-host/.claude/CLAUDE.md`
- 智能合约 x402: `../../contracts/sources/x402/`
- AP2 Lab: https://ap2lab.com/

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-25
**版本**: v2.0 (x402 + ERC-8004)
