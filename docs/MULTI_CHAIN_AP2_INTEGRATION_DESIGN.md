# GAAS Platform - 多链架构 + AP2 整合设计方案

> 版本: v1.0.0
> 日期: 2026-03-25
> 状态: 设计阶段

---

## 📋 执行摘要

本设计文档详细规划 GAAS Platform 从单一 Aptos 链扩展到**本地 Aptos 私有链 + 多外部公链**的混合架构，并整合 **AP2 (Agent Payments Protocol)** 生态（x402、ERC-8004、A2A），实现 AI Agent 之间的自主支付和跨链互操作。

### 核心目标

1. **本地 Aptos 链**: 作为平台核心账本，管理 AIZC/AIT 双代币经济
2. **多外部链支持**: 以太坊、Base、Arbitrum、Solana 等主流公链
3. **AP2 协议整合**: 实现 AI Agent 自主支付能力
4. **跨链互操作**: 资产和信息的无缝跨链流转

---

## 🏗️ 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           GAAS Platform - 多链混合架构                               │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                         应用层 (Frontend/Backend)                            │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐           │   │
│  │  │  Console │ │ Workbench│ │  Market  │ │  Wallet  │ │  Agent   │           │   │
│  │  │ (控制台)  │ │ (工作台)  │ │ (市场)   │ │ (钱包)   │ │ (代理)   │           │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘           │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      链抽象层 (Chain Abstraction Layer)                      │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  Unified Chain SDK                                                  │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │  Aptos   │ │ Ethereum │ │   Base   │ │ Arbitrum │ │  Solana  │  │   │   │
│  │  │  │   SDK    │ │   SDK    │ │   SDK    │ │   SDK    │ │   SDK    │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  Cross-Chain Bridge                                                 │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │ LayerZero│ │  Wormhole│ │  Axelar  │ │  Stargate│ │  Socket  │  │   │   │
│  │  │  │  (消息)   │ │  (资产)   │ │  (通用)   │ │  (流动性) │ │  (聚合)   │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      AP2 协议层 (Agent Payments)                             │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │      AP2         │ │      x402        │ │    ERC-8004      │            │   │
│  │  │  (授权与信任)     │ │  (支付执行)       │ │  (身份与声誉)     │            │   │
│  │  │                  │ │                  │ │                  │            │   │
│  │  │ • Intent Mandate │ │ • HTTP 402       │ │ • Agent Registry │            │   │
│  │  │ • Cart Mandate   │ │ • USDC Settlement│ │ • Reputation     │            │   │
│  │  │ • Payment Mandate│ │ • M2M Payment    │ │ • Trust Score    │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │      A2A (Agent-to-Agent)                                           │   │   │
│  │  │  • Agent Cards      • Task Delegation    • Secure Communication     │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      区块链层 (Blockchain Layer)                              │   │
│  │                                                                               │   │
│  │  ┌────────────────────────────┐    ┌─────────────────────────────────────┐   │   │
│  │  │    本地 Aptos 私有链         │    │         外部公链网络               │   │   │
│  │  │  ┌──────────────────────┐  │    │  ┌─────────┐ ┌─────────┐ ┌────────┐ │   │   │
│  │  │  │  AIZC/AIT 代币合约    │  │    │  │Ethereum │ │  Base   │ │Arbitrum│ │   │   │
│  │  │  │  数据所有权 NFT       │  │◄──►│  │         │ │         │ │        │ │   │   │
│  │  │  │  支付合约 (x402)      │  │    │  │• USDC   │ │• USDC   │ │• USDC  │ │   │   │
│  │  │  │  跨链桥合约           │  │    │  │• ERC-8004│ │• x402   │ │• A2A   │ │   │   │
│  │  │  │  治理合约             │  │    │  │• A2A    │ │• AP2    │ │• AP2   │ │   │   │
│  │  │  └──────────────────────┘  │    │  └─────────┘ └─────────┘ └────────┘ │   │   │
│  │  └────────────────────────────┘    └─────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌────────────────────────────┐    ┌─────────────────────────────────────┐   │   │
│  │  │    边缘计算节点 (Edge-Host)  │    │         其他链支持                  │   │   │
│  │  │  ┌──────────────────────┐  │    │  ┌─────────┐ ┌─────────┐ ┌────────┐ │   │   │
│  │  │  │ ARM 设备              │  │    │  │ Solana  │ │ Polygon │ │  Sui   │ │   │   │
│  │  │  │ OpenClaw 代理         │  │◄──►│  │         │ │         │ │        │ │   │   │
│  │  │  │ 本地 LLM              │  │    │  │• SOL    │ │• MATIC  │ │• SUI   │ │   │   │
│  │  │  │ 联邦学习客户端        │  │    │  │• USDC   │ │• USDC   │ │• USDC  │ │   │   │
│  │  │  └──────────────────────┘  │    │  └─────────┘ └─────────┘ └────────┘ │   │   │
│  │  └────────────────────────────┘    └─────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 🔗 链架构详解

### 1. 本地 Aptos 私有链 (核心层)

作为 GAAS Platform 的核心账本，负责：

- **AIZC/AIT 双代币经济**: 平台原生代币的发行和管理
- **数据所有权**: 数据 NFT 的铸造和转移
- **内部结算**: 平台内部的服务计费和收益分配
- **治理投票**: DAO 治理的链上记录

**技术选型**:
- Aptos 私有链部署 (参考 `references/aptos-chain/`)
- 自定义创世配置
- 验证节点: 4-7 个 (高可用)
- 出块时间: 1-3 秒

**合约清单**:
```move
// 核心代币
sources/token/AIZC.move          // 治理代币
sources/token/AIT.move           // 消费代币
sources/token/TokenLock.move     // 30天锁定

// 数据与支付
sources/data/DataNFT.move        // 数据所有权 NFT
sources/data/DataMarket.move     // 数据市场
sources/payment/AP2Payment.move  // AP2 支付适配器
sources/payment/x402Adapter.move // x402 协议适配

// 跨链
sources/bridge/AptosBridge.move  // 跨链桥合约
sources/bridge/MessageBridge.move // 消息桥

// 治理
sources/governance/DAO.move      // DAO 治理
sources/governance/Voting.move   // 投票系统
```

### 2. 外部公链支持 (扩展层)

支持多条主流公链，用于：
- **USDC 支付**: 国际用户的主流支付方式
- **Agent 支付**: AP2/x402 协议的原生支持链
- **资产跨链**: 与 Aptos 私有链的资产双向锚定

**支持的链**:

| 链 | 优先级 | 用途 | AP2 支持 | x402 支持 |
|---|-------|------|---------|----------|
| **Base** | P0 | Agent 支付主链 | ✅ | ✅ (原生) |
| **Ethereum** | P0 | 主网结算、ERC-8004 | ✅ | ✅ |
| **Arbitrum** | P1 | L2 扩容、低成本支付 | ✅ | ✅ |
| **Solana** | P1 | 高性能支付 | ✅ | ✅ |
| **Polygon** | P2 | 印度/东南亚市场 | ✅ | ✅ |
| **Sui** | P2 | Move 生态扩展 | 计划中 | 计划中 |

---

## 💳 AP2 协议整合

### AP2 (Agent Payments Protocol)

由 Google 主导，60+ 合作伙伴（Mastercard、PayPal、Coinbase、MetaMask 等）支持的 Agent 支付授权协议。

**核心概念**:

```typescript
// AP2 Mandate 类型
interface IntentMandate {
  type: 'intent';
  agent: string;           // Agent DID
  scope: string;           // 授权范围
  constraints: {
    maxAmount: bigint;     // 最大金额
    currency: string;      // 币种
    merchantWhitelist?: string[];  // 商家白名单
    categoryWhitelist?: string[];  // 类别白名单
  };
  expiresAt: number;       // 过期时间
  signature: string;       // 用户签名
}

interface CartMandate {
  type: 'cart';
  items: CartItem[];
  totalAmount: bigint;
  currency: string;
  expiresAt: number;
  signature: string;
}

interface PaymentMandate {
  type: 'payment';
  from: string;
  to: string;
  amount: bigint;
  currency: string;
  nonce: string;
  expiresAt: number;
  signature: string;
}
```

**GAAS 集成方案**:

```go
// backend/internal/ap2/service.go
package ap2

type Service struct {
    mandateStore   *MandateStore
    aptosClient    *aptos.Client
    ethereumClient *ethereum.Client
    baseClient     *base.Client
}

// CreateIntentMandate 创建意图授权
func (s *Service) CreateIntentMandate(
    ctx context.Context,
    userID string,
    agentID string,
    constraints MandateConstraints,
) (*IntentMandate, error) {
    // 1. 验证用户身份
    // 2. 创建 Mandate
    // 3. 存储到链上/数据库
    // 4. 返回 Mandate 给用户签名
}

// VerifyAndExecute 验证并执行支付
func (s *Service) VerifyAndExecute(
    ctx context.Context,
    mandate Mandate,
    paymentRequest PaymentRequest,
) (*PaymentResult, error) {
    // 1. 验证 Mandate 签名
    // 2. 检查约束条件
    // 3. 执行支付 (调用 x402 或链上合约)
    // 4. 记录交易
}
```

### x402 协议

Coinbase 推出的机器对机器支付协议，使用 HTTP 402 Payment Required 状态码。

**工作原理**:

```
┌─────────┐                    ┌─────────┐
│  Agent  │ ──1. HTTP GET────► │ Server  │
│ (Client)│                    │         │
└─────────┘                    │ 402     │
     │                         │ Payment │
     │ 2. Return 402           │ Required│
     │    + Payment Details    │         │
     │ ◄────────────────────── └─────────┘
     │
     │ 3. Sign USDC Payment
     │    on Base (2 seconds)
     │
     │ 4. Retry with
     │    Payment Proof
     │ ──────────────────────►
     │
     │ 5. Return Resource
     │ ◄──────────────────────
```

**GAAS x402 适配器**:

```move
// contracts/sources/payment/x402Adapter.move
module gaas_platform::x402_adapter {
    use std::string::String;
    use aptos_framework::coin;
    use gaas_platform::AIT;

    /// x402 支付请求
    struct X402PaymentRequest has drop, store {
        payer: address,
        recipient: address,
        amount: u64,
        resource_id: String,
        nonce: String,
        expires_at: u64,
    }

    /// 验证 x402 支付
    public fun verify_payment(
        request: &X402PaymentRequest,
        signature: vector<u8>,
    ): bool {
        // 1. 验证签名
        // 2. 检查 nonce 未被使用
        // 3. 检查未过期
        // 4. 验证余额充足
        true
    }

    /// 执行支付
    public entry fun execute_payment(
        payer: &signer,
        request: X402PaymentRequest,
        signature: vector<u8>,
    ) {
        assert!(verify_payment(&request, signature), 1);

        // 转账 AIT
        coin::transfer<AIT::AIT>(
            payer,
            request.recipient,
            request.amount
        );

        // 记录支付
        // emit PaymentExecutedEvent
    }
}
```

**中间件实现**:

```go
// backend/internal/x402/middleware.go
package x402

func PaymentMiddleware(requiredAmount *big.Int) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 检查 X-Payment-Proof 头
        proof := c.GetHeader("X-Payment-Proof")
        if proof == "" {
            // 返回 402 和支付详情
            c.JSON(http.StatusPaymentRequired, PaymentRequiredResponse{
                Version:   "x402-0.1",
                Network:   "base",
                Token:     "USDC",
                Amount:    requiredAmount.String(),
                Address:   getServiceWalletAddress(),
                ExpiresAt: time.Now().Add(5 * time.Minute).Unix(),
            })
            c.Abort()
            return
        }

        // 2. 验证支付证明
        if !verifyPaymentProof(proof) {
            c.JSON(http.StatusForbidden, gin.H{"error": "invalid payment"})
            c.Abort()
            return
        }

        c.Next()
    }
}
```

### ERC-8004 标准

以太坊上的 AI Agent 身份和声誉标准。

**核心组件**:

```solidity
// contracts/ethereum/ERC8004Registry.sol
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

interface IERC8004 {
    struct AgentIdentity {
        bytes32 agentHash;      // Agent 代码哈希
        address owner;          // 所有者地址
        uint256 registeredAt;   // 注册时间
        uint256 reputationScore; // 声誉分数 (0-10000)
        uint256 transactionCount; // 交易次数
        bool isActive;          // 是否活跃
    }

    function registerAgent(
        bytes32 agentHash,
        bytes calldata proof
    ) external returns (uint256 agentId);

    function updateReputation(
        uint256 agentId,
        int256 delta
    ) external;

    function verifyAgent(uint256 agentId) external view returns (bool);
}

contract ERC8004Registry is IERC8004 {
    mapping(uint256 => AgentIdentity) public agents;
    mapping(address => uint256[]) public ownerAgents;
    uint256 public nextAgentId;

    event AgentRegistered(uint256 indexed agentId, address indexed owner, bytes32 agentHash);
    event ReputationUpdated(uint256 indexed agentId, uint256 newScore);

    function registerAgent(
        bytes32 agentHash,
        bytes calldata proof
    ) external override returns (uint256) {
        uint256 agentId = nextAgentId++;

        agents[agentId] = AgentIdentity({
            agentHash: agentHash,
            owner: msg.sender,
            registeredAt: block.timestamp,
            reputationScore: 5000, // 初始分数 50.00
            transactionCount: 0,
            isActive: true
        });

        ownerAgents[msg.sender].push(agentId);

        emit AgentRegistered(agentId, msg.sender, agentHash);
        return agentId;
    }

    function updateReputation(
        uint256 agentId,
        int256 delta
    ) external override {
        AgentIdentity storage agent = agents[agentId];
        require(agent.isActive, "Agent not active");

        uint256 newScore = uint256(int256(agent.reputationScore) + delta);
        require(newScore <= 10000, "Score overflow");

        agent.reputationScore = newScore;
        agent.transactionCount++;

        emit ReputationUpdated(agentId, newScore);
    }
}
```

**GAAS Agent 注册流程**:

```go
// backend/internal/agent/identity.go
package agent

type IdentityService struct {
    aptosClient     *aptos.Client
    ethereumClient  *ethclient.Client
    erc8004Contract *ERC8004Contract
}

// RegisterAgent 在多链注册 Agent
func (s *IdentityService) RegisterAgent(
    ctx context.Context,
    ownerID string,
    agentCode []byte,
) (*AgentRegistration, error) {
    // 1. 计算 Agent 代码哈希
    agentHash := crypto.Keccak256Hash(agentCode)

    // 2. 在 Ethereum 注册 ERC-8004
    tx, err := s.erc8004Contract.RegisterAgent(&bind.TransactOpts{
        Context: ctx,
    }, agentHash, []byte{})
    if err != nil {
        return nil, fmt.Errorf("ethereum registration failed: %w", err)
    }

    // 3. 在 Aptos 注册 Agent
    aptosTx, err := s.aptosClient.RegisterAgent(ctx, &aptos.RegisterAgentRequest{
        Owner:     ownerID,
        AgentHash: agentHash.Hex(),
    })
    if err != nil {
        return nil, fmt.Errorf("aptos registration failed: %w", err)
    }

    return &AgentRegistration{
        EthereumID: tx.Hash().Hex(),
        AptosID:    aptosTx.Hash,
        AgentHash:  agentHash.Hex(),
    }, nil
}
```

### A2A (Agent-to-Agent Protocol)

Google 捐赠给 Linux Foundation 的 Agent 间通信协议。

**核心概念**:

```typescript
// A2A Agent Card
interface AgentCard {
  name: string;
  description: string;
  url: string;              // Agent 端点
  provider: {
    name: string;
    url: string;
  };
  version: string;
  authentication: {
    schemes: string[];      // ["oauth2", "apiKey", "none"]
  };
  defaultInputModes: string[];  // ["text", "file"]
  defaultOutputModes: string[]; // ["text", "image"]
  skills: Skill[];
}

interface Skill {
  id: string;
  name: string;
  description: string;
  tags: string[];
  examples?: string[];
  inputModes?: string[];
  outputModes?: string[];
}

// A2A Task
interface Task {
  id: string;
  sessionId: string;
  status: 'pending' | 'in-progress' | 'completed' | 'failed';
  createdAt: string;
  updatedAt: string;
  messages: Message[];
  artifacts?: Artifact[];
}
```

**GAAS A2A 实现**:

```go
// backend/internal/a2a/server.go
package a2a

type Server struct {
    agentCard   *AgentCard
    taskHandler TaskHandler
    ap2Service  *ap2.Service
}

// AgentCard 返回 Agent 信息
func (s *Server) AgentCard(c *gin.Context) {
    c.JSON(200, s.agentCard)
}

// SendTask 处理任务请求
func (s *Server) SendTask(c *gin.Context) {
    var req SendTaskRequest
    if err := c.BindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // 1. 验证 AP2 Payment Mandate (如果任务需要支付)
    if req.PaymentMandate != nil {
        if err := s.ap2Service.VerifyMandate(req.PaymentMandate); err != nil {
            c.JSON(402, gin.H{"error": "payment required"})
            return
        }
    }

    // 2. 创建任务
    task := s.taskHandler.CreateTask(req)

    // 3. 异步执行
    go s.taskHandler.Execute(task)

    c.JSON(202, task)
}

// GetTask 获取任务状态
func (s *Server) GetTask(c *gin.Context) {
    taskID := c.Param("taskId")
    task := s.taskHandler.GetTask(taskID)
    c.JSON(200, task)
}
```

---

## 🌉 跨链桥设计

### 架构概览

```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│  Aptos 私有链  │ ◄────► │  跨链桥服务   │ ◄────► │  外部公链    │
└──────────────┘         └──────────────┘         └──────────────┘
                              │
                    ┌─────────┼─────────┐
                    ▼         ▼         ▼
               ┌────────┐ ┌────────┐ ┌────────┐
               │LayerZero│ │Wormhole│ │ 自研桥  │
               │ (消息)  │ │ (资产)  │ │ (专用)  │
               └────────┘ └────────┘ └────────┘
```

### 资产跨链流程

**Aptos → Ethereum (AIZC 代币)**:

```move
// contracts/sources/bridge/AptosBridge.move
module gaas_platform::bridge {
    use std::signer;
    use aptos_framework::coin;
    use gaas_platform::AIZC;

    struct BridgeLock has key, store {
        amount: u64,
        recipient: vector<u8>,  // Ethereum address
        nonce: u64,
        timestamp: u64,
    }

    /// 锁定代币并发起跨链请求
    public entry fun lock_and_bridge(
        sender: &signer,
        amount: u64,
        recipient: vector<u8>,  // 目标链地址
        target_chain: u64,      // 1 = Ethereum, 2 = Base, etc.
    ) {
        // 1. 锁定代币
        let coins = coin::withdraw<AIZC::AIZC>(sender, amount);

        // 2. 创建锁定记录
        let lock = BridgeLock {
            amount,
            recipient,
            nonce: get_next_nonce(),
            timestamp: timestamp::now_seconds(),
        };

        move_to(sender, lock);

        // 3. 触发跨链事件
        event::emit(BridgeInitiatedEvent {
            sender: signer::address_of(sender),
            recipient,
            amount,
            target_chain,
            nonce: lock.nonce,
        });
    }
}
```

```solidity
// contracts/ethereum/GaasBridge.sol
contract GaasBridge {
    mapping(bytes32 => bool) public processedNonces;

    event TokensMinted(
        address indexed recipient,
        uint256 amount,
        uint256 nonce,
        bytes32 aptosTxHash
    );

    function mintTokens(
        address recipient,
        uint256 amount,
        uint256 nonce,
        bytes32 aptosTxHash,
        bytes calldata signatures
    ) external {
        bytes32 messageHash = keccak256(abi.encodePacked(
            recipient,
            amount,
            nonce,
            aptosTxHash
        ));

        require(!processedNonces[messageHash], "Already processed");
        require(verifySignatures(messageHash, signatures), "Invalid signatures");

        processedNonces[messageHash] = true;

        // 铸造 wrapped AIZC
        wrappedAIZC.mint(recipient, amount);

        emit TokensMinted(recipient, amount, nonce, aptosTxHash);
    }
}
```

### 消息跨链 (LayerZero)

```go
// backend/internal/bridge/layerzero/client.go
package layerzero

type Client struct {
    endpoint   *lz.Endpoint
    aptosClient *aptos.Client
    ethClient   *ethclient.Client
}

// SendMessage 发送跨链消息
func (c *Client) SendMessage(
    ctx context.Context,
    targetChain uint16,
    payload []byte,
) (*types.Transaction, error) {
    // 1. 估算费用
    fee, err := c.endpoint.QuoteLayerZeroFee(
        targetChain,
        1, // 消息类型
        payload,
        false, // 不需要 ZRO 代币
        lz.AdapterParams{},
    )
    if err != nil {
        return nil, err
    }

    // 2. 发送消息
    tx, err := c.endpoint.Send{
        Value: fee.NativeFee,
    }(
        targetChain,
        payload,
    )

    return tx, err
}
```

---

## 📦 数据模型

### 统一账户模型

```go
// backend/internal/chain/account.go
package chain

// UnifiedAccount 跨链统一账户
type UnifiedAccount struct {
    UserID      string    `json:"user_id"`

    // 各链地址
    Addresses   struct {
        Aptos     string `json:"aptos"`
        Ethereum  string `json:"ethereum"`
        Base      string `json:"base"`
        Arbitrum  string `json:"arbitrum"`
        Solana    string `json:"solana"`
    } `json:"addresses"`

    // AP2 身份
    AgentDID    string    `json:"agent_did,omitempty"`
    ERC8004ID   uint64    `json:"erc8004_id,omitempty"`

    // 状态
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### 跨链交易记录

```go
// backend/internal/bridge/transaction.go
package bridge

type CrossChainTx struct {
    ID          string    `json:"id"`
    Type        string    `json:"type"` // "asset" | "message"
    Direction   string    `json:"direction"` // "aptos_to_eth" | "eth_to_aptos"

    // 源链
    SourceChain string    `json:"source_chain"`
    SourceTx    string    `json:"source_tx"`
    SourceAddr  string    `json:"source_addr"`

    // 目标链
    TargetChain string    `json:"target_chain"`
    TargetTx    string    `json:"target_tx,omitempty"`
    TargetAddr  string    `json:"target_addr"`

    // 资产信息
    Token       string    `json:"token"`
    Amount      string    `json:"amount"`

    // 状态
    Status      string    `json:"status"` // "pending" | "confirmed" | "completed" | "failed"

    // 时间戳
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
}
```

---

## 🔐 安全设计

### 多重签名验证

```go
// backend/internal/bridge/multisig.go
package bridge

type MultiSigValidator struct {
    requiredSignatures int
    validators         []common.Address
}

func (v *MultiSigValidator) Verify(
    message []byte,
    signatures [][]byte,
) error {
    if len(signatures) < v.requiredSignatures {
        return fmt.Errorf("insufficient signatures: got %d, need %d",
            len(signatures), v.requiredSignatures)
    }

    messageHash := crypto.Keccak256Hash(message)
    signedValidators := make(map[common.Address]bool)

    for _, sig := range signatures {
        // 恢复签名者地址
        pubKey, err := crypto.SigToPub(messageHash.Bytes(), sig)
        if err != nil {
            continue
        }

        signer := crypto.PubkeyToAddress(*pubKey)

        // 验证是否为合法验证者
        if !v.isValidator(signer) {
            continue
        }

        signedValidators[signer] = true
    }

    if len(signedValidators) < v.requiredSignatures {
        return fmt.Errorf("insufficient valid signatures")
    }

    return nil
}
```

### 速率限制与风控

```go
// backend/internal/bridge/security.go
package bridge

type SecurityMonitor struct {
    dailyLimits   map[string]*big.Int  // 链 -> 日限额
    hourlyLimits  map[string]*big.Int  // 链 -> 小时限额

    // 统计
    dailyVolume   map[string]*big.Int
    hourlyVolume  map[string]*big.Int
}

func (m *SecurityMonitor) CheckTransfer(
    chain string,
    amount *big.Int,
) error {
    // 检查单笔限额
    if new(big.Int).Add(m.hourlyVolume[chain], amount).Cmp(m.hourlyLimits[chain]) > 0 {
        return fmt.Errorf("hourly limit exceeded for %s", chain)
    }

    if new(big.Int).Add(m.dailyVolume[chain], amount).Cmp(m.dailyLimits[chain]) > 0 {
        return fmt.Errorf("daily limit exceeded for %s", chain)
    }

    return nil
}
```

---

## 🚀 实施路线图

### Phase 1: 基础设施 (4-6 周)

- [ ] 部署 Aptos 私有链 (4 个验证节点)
- [ ] 部署跨链桥基础架构
- [ ] 实现统一链 SDK
- [ ] 建立多签验证者网络

### Phase 2: AP2 核心整合 (6-8 周)

- [ ] 实现 AP2 Mandate 系统
- [ ] 集成 x402 支付协议
- [ ] 部署 ERC-8004 注册合约
- [ ] 开发 A2A 通信服务

### Phase 3: 多链扩展 (4-6 周)

- [ ] 集成 Base 链 (x402 原生支持)
- [ ] 集成 Ethereum (ERC-8004)
- [ ] 集成 Arbitrum (L2 扩容)
- [ ] 实现资产跨链桥

### Phase 4: 生态完善 (4-6 周)

- [ ] Solana 支持
- [ ] Polygon 支持
- [ ] 跨链消息传递
- [ ] 完整测试网验证

### Phase 5: 生产部署 (2-4 周)

- [ ] 安全审计
- [ ] 主网部署
- [ ] 监控告警
- [ ] 文档完善

---

## 📊 性能指标

| 指标 | 目标 | 说明 |
|-----|-----|-----|
| 跨链确认时间 | < 5 分钟 | Aptos ↔ Ethereum |
| x402 支付延迟 | < 3 秒 | Base 链 USDC 转账 |
| AP2 Mandate 验证 | < 100ms | 本地验证 |
| A2A 任务响应 | < 200ms | Agent Card 查询 |
| 跨链日交易量 | > 1000 笔 | 主网上线后 3 个月 |

---

## 🔗 参考资源

### 协议文档
- [AP2 Protocol Specification](https://ap2-protocol.net)
- [x402 Protocol](https://x402.org)
- [ERC-8004 Standard](https://eips.ethereum.org/EIPS/eip-8004)
- [A2A Protocol](https://github.com/google/A2A)

### 跨链桥
- [LayerZero Documentation](https://layerzero.network)
- [Wormhole Docs](https://wormhole.com)
- [Axelar Network](https://axelar.network)

### 相关实现
- [GAAS Aptos 混合架构](./APTOS-HYBRID-ARCHITECTURE.md)
- [智能合约文档](../contracts/CLAUDE.md)
- [后端架构](./ARCHITECTURE.md)

---

## 🤝 协作与反馈

如有问题或建议，请联系：
- **架构团队**: architecture@aizcspace.com
- **区块链团队**: blockchain@aizcspace.com
- **Agent 团队**: agent@aizcspace.com

---

*最后更新: 2026-03-25*
*版本: v1.0.0*
*状态: 设计评审中*
