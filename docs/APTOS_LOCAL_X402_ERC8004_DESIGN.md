# GAAS Platform - Aptos 本地链自建 x402 + ERC-8004 方案

> 基于本地 Aptos 私有链的完整 AI Agent 支付与身份协议实现
>
> 版本: v1.0.0 | 日期: 2026-03-25 | 状态: 设计阶段

---

## 📋 执行摘要

本方案基于 **本地 Aptos 私有链**，完全自建 x402 支付协议和 ERC-8004 身份协议的 Move 实现，不依赖任何外部 EVM 链。适用于：

- 完全自主可控的 AI Agent 生态
- 内部结算系统（AIZC/AIT 代币）
- 与外部链桥接的混合架构

### 核心优势

1. **完全自主**: 不依赖 Base/Ethereum 等外部链
2. **成本可控**: 本地链 Gas 费用极低
3. **快速确认**: 1-3 秒出块，即时结算
4. **统一代币**: AIZC/AIT 作为支付和治理代币
5. **Move 安全**: 利用 Move 的资源模型和形式化验证

---

## 🏗️ 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                    GAAS Platform - Aptos 本地链自建协议架构                           │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                         应用层 (Frontend/Backend)                            │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐           │   │
│  │  │  Console │ │ Workbench│ │  Agent   │ │  Market  │ │  Wallet  │           │   │
│  │  │ (控制台)  │ │ (工作台)  │ │ (代理)   │ │ (市场)   │ │ (钱包)   │           │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘           │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      GAAS 协议层 (自研协议栈)                                 │   │
│  │  ┌────────────────────────┐    ┌────────────────────────────────────────┐   │   │
│  │  │     GAAS-x402          │    │          GAAS-ERC8004                  │   │   │
│  │  │  (支付协议 Move实现)    │    │      (身份协议 Move实现)                │   │   │
│  │  │                        │    │                                        │   │   │
│  │  │ • PaymentRequired      │    │ • AgentRegistry                        │   │   │
│  │  │ • PaymentSettlement    │    │ • ReputationRegistry                   │   │   │
│  │  │ • Facilitator          │    │ • ValidationRegistry                   │   │   │
│  │  │ • USDC/AIZC/AIT 支持   │    │ • TrustScore 计算                      │   │   │
│  │  └────────────────────────┘    └────────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │      GAAS-A2A (Agent通信协议)                                        │   │   │
│  │  │  • Agent Cards    • Task Delegation    • Secure Channel             │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      服务层 (Go Backend)                                      │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐           │   │
│  │  │ x402     │ │ ERC8004  │ │  A2A     │ │  Bridge  │ │  Indexer │           │   │
│  │  │ Service  │ │ Service  │ │  Server  │ │  Service │ │  Service │           │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘           │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                      本地 Aptos 私有链 (核心层)                               │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  核心代币合约                                                        │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │  AIZC    │ │   AIT    │ │  USDC    │ │ TokenLock│ │  Faucet  │  │   │   │
│  │  │  │ (治理)   │ │ (消费)   │ │ (稳定币) │ │ (锁定)   │ │ (水龙头) │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  x402 协议合约                                                       │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │ Payment  │ │Facilitator│ │  Escrow  │ │  Price   │ │  Nonce   │  │   │   │
│  │  │  │ Registry │ │ Registry  │ │ Contract │ │ Oracle   │ │ Registry │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  ERC-8004 协议合约 (Move实现)                                        │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │  Agent   │ │ Reputation│ │Validation│ │  Trust   │ │  TEE     │  │   │   │
│  │  │  │ Registry │ │ Registry  │ │ Registry │ │  Score   │ │ Registry │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  跨链桥合约                                                          │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐  │   │   │
│  │  │  │  Bridge  │ │  Lock    │ │  Mint    │ │ Validator│ │  Message │  │   │   │
│  │  │  │ Contract │ │ Contract │ │ Contract │ │ Manager  │ │  Bridge  │  │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 💳 GAAS-x402 协议 (Move 实现)

### 核心概念

将 x402 协议适配到 Aptos 生态：

- **支付代币**: USDC (本地部署)、AIZC、AIT
- **Facilitator**: 本地部署的验证/结算服务
- **结算时间**: 1-3 秒（本地链出块时间）

### 合约架构

```move
// contracts/sources/x402/x402_protocol.move
module gaas_platform::x402_protocol {
    use std::signer;
    use std::string::String;
    use std::vector;
    use aptos_framework::timestamp;
    use aptos_framework::coin;
    use aptos_framework::table::{Self, Table};
    use aptos_framework::event;

    // 使用平台代币
    use gaas_platform::AIZC::{Self, AIZC};
    use gaas_platform::AIT::{Self, AIT};
    use gaas_platform::USDC::{Self, USDC};

    /// 支付请求结构
    struct PaymentRequest has copy, drop, store {
        payer: address,
        recipient: address,
        amount: u64,
        token_type: TokenType,
        resource_id: String,
        nonce: u64,
        expires_at: u64,
        metadata: vector<u8>, // 序列化的额外数据
    }

    /// 代币类型
    const TOKEN_AIZC: u8 = 1;
    const TOKEN_AIT: u8 = 2;
    const TOKEN_USDC: u8 = 3;

    struct TokenType has copy, drop, store {
        token_id: u8,
    }

    /// 支付记录
    struct Payment has key, store {
        id: u64,
        request: PaymentRequest,
        status: u8, // 0=pending, 1=completed, 2=refunded, 3=expired
        facilitator: address,
        created_at: u64,
        settled_at: u64,
    }

    /// 支付注册表
    struct PaymentRegistry has key {
        payments: Table<u64, Payment>,
        next_payment_id: u64,
        // 防止重放攻击
        used_nonces: Table<u64, bool>,
    }

    /// Facilitator 注册表
    struct FacilitatorRegistry has key {
        facilitators: vector<address>,
        required_confirmations: u64,
        // Facilitator 声誉分数
        facilitator_scores: Table<address, u64>,
    }

    /// 资源定价
    struct ResourcePricing has key {
        prices: Table<String, PriceConfig>, // resource_id => price
    }

    struct PriceConfig has copy, drop, store {
        amount: u64,
        token_type: TokenType,
        description: String,
    }

    /// 事件
    struct PaymentCreated has drop, store {
        payment_id: u64,
        payer: address,
        recipient: address,
        amount: u64,
        token_type: u8,
        resource_id: String,
    }

    struct PaymentSettled has drop, store {
        payment_id: u64,
        facilitator: address,
        settled_at: u64,
    }

    struct PaymentRefunded has drop, store {
        payment_id: u64,
        refund_amount: u64,
        reason: String,
    }

    /// 初始化 x402 协议
    public entry fun initialize(admin: &signer) {
        move_to(admin, PaymentRegistry {
            payments: table::new(),
            next_payment_id: 0,
            used_nonces: table::new(),
        });

        move_to(admin, FacilitatorRegistry {
            facilitators: vector::empty(),
            required_confirmations: 1, // 本地开发用1，生产用3+
            facilitator_scores: table::new(),
        });

        move_to(admin, ResourcePricing {
            prices: table::new(),
        });
    }

    /// 创建支付请求 (由客户端调用，锁定资金)
    public entry fun create_payment(
        payer: &signer,
        recipient: address,
        amount: u64,
        token_type_id: u8,
        resource_id: String,
        expires_in_seconds: u64,
    ): u64 acquires PaymentRegistry {
        let payer_addr = signer::address_of(payer);
        let registry = borrow_global_mut<PaymentRegistry>(@gaas_platform);

        // 生成唯一 nonce
        let nonce = generate_nonce(registry);

        // 检查 nonce 未被使用
        assert!(!table::contains(&registry.used_nonces, nonce), 1);

        let token_type = TokenType { token_id: token_type_id };

        // 锁定资金到合约
        lock_tokens(payer, amount, &token_type);

        // 创建支付请求
        let payment_id = registry.next_payment_id;
        let request = PaymentRequest {
            payer: payer_addr,
            recipient,
            amount,
            token_type,
            resource_id,
            nonce,
            expires_at: timestamp::now_seconds() + expires_in_seconds,
            metadata: vector::empty(),
        };

        let payment = Payment {
            id: payment_id,
            request,
            status: 0, // pending
            facilitator: @0x0,
            created_at: timestamp::now_seconds(),
            settled_at: 0,
        };

        table::add(&mut registry.payments, payment_id, payment);
        table::add(&mut registry.used_nonces, nonce, true);

        registry.next_payment_id = payment_id + 1;

        // 触发事件
        event::emit(PaymentCreated {
            payment_id,
            payer: payer_addr,
            recipient,
            amount,
            token_type: token_type_id,
            resource_id,
        });

        payment_id
    }

    /// Facilitator 结算支付
    public entry fun settle_payment(
        facilitator: &signer,
        payment_id: u64,
        payer_signature: vector<u8>,
    ) acquires PaymentRegistry, FacilitatorRegistry {
        let facilitator_addr = signer::address_of(facilitator);
        let registry = borrow_global_mut<PaymentRegistry>(@gaas_platform);
        let facilitator_registry = borrow_global<FacilitatorRegistry>(@gaas_platform);

        // 验证 facilitator 权限
        assert!(vector::contains(&facilitator_registry.facilitators, &facilitator_addr), 2);

        let payment = table::borrow_mut(&mut registry.payments, payment_id);

        // 验证支付状态
        assert!(payment.status == 0, 3); // must be pending

        // 验证未过期
        assert!(timestamp::now_seconds() <= payment.request.expires_at, 4);

        // 验证签名 (简化，实际使用 ed25519 验证)
        assert!(verify_payment_signature(&payment.request, payer_signature), 5);

        // 释放资金给接收方
        release_tokens(
            payment.request.recipient,
            payment.request.amount,
            &payment.request.token_type,
        );

        // 更新支付状态
        payment.status = 1; // completed
        payment.facilitator = facilitator_addr;
        payment.settled_at = timestamp::now_seconds();

        // 触发事件
        event::emit(PaymentSettled {
            payment_id,
            facilitator: facilitator_addr,
            settled_at: payment.settled_at,
        });
    }

    /// 退款 (超时或失败时)
    public entry fun refund_payment(
        facilitator: &signer,
        payment_id: u64,
        reason: String,
    ) acquires PaymentRegistry, FacilitatorRegistry {
        let facilitator_addr = signer::address_of(facilitator);
        let registry = borrow_global_mut<PaymentRegistry>(@gaas_platform);
        let facilitator_registry = borrow_global<FacilitatorRegistry>(@gaas_platform);

        // 验证 facilitator 权限
        assert!(vector::contains(&facilitator_registry.facilitators, &facilitator_addr), 2);

        let payment = table::borrow_mut(&mut registry.payments, payment_id);

        // 验证支付状态
        assert!(payment.status == 0, 3);

        // 返还资金给支付方
        release_tokens(
            payment.request.payer,
            payment.request.amount,
            &payment.request.token_type,
        );

        // 更新状态
        payment.status = 2; // refunded

        event::emit(PaymentRefunded {
            payment_id,
            refund_amount: payment.request.amount,
            reason,
        });
    }

    /// 设置资源定价
    public entry fun set_resource_price(
        admin: &signer,
        resource_id: String,
        amount: u64,
        token_type_id: u8,
        description: String,
    ) acquires ResourcePricing {
        // 验证管理员权限
        assert!(signer::address_of(admin) == @gaas_platform, 6);

        let pricing = borrow_global_mut<ResourcePricing>(@gaas_platform);

        let config = PriceConfig {
            amount,
            token_type: TokenType { token_id: token_type_id },
            description,
        };

        table::upsert(&mut pricing.prices, resource_id, config);
    }

    /// 查询资源价格
    public fun get_resource_price(resource_id: String): (u64, u8, String) acquires ResourcePricing {
        let pricing = borrow_global<ResourcePricing>(@gaas_platform);
        let config = table::borrow(&pricing.prices, resource_id);
        (config.amount, config.token_type.token_id, config.description)
    }

    /// 锁定代币 (内部函数)
    fun lock_tokens(
        payer: &signer,
        amount: u64,
        token_type: &TokenType,
    ) {
        if (token_type.token_id == TOKEN_AIZC) {
            let coins = coin::withdraw<AIZC>(payer, amount);
            coin::deposit(@gaas_platform, coins);
        } else if (token_type.token_id == TOKEN_AIT) {
            let coins = coin::withdraw<AIT>(payer, amount);
            coin::deposit(@gaas_platform, coins);
        } else if (token_type.token_id == TOKEN_USDC) {
            let coins = coin::withdraw<USDC>(payer, amount);
            coin::deposit(@gaas_platform, coins);
        } else {
            abort 7 // invalid token type
        }
    }

    /// 释放代币 (内部函数)
    fun release_tokens(
        recipient: address,
        amount: u64,
        token_type: &TokenType,
    ) {
        if (token_type.token_id == TOKEN_AIZC) {
            let coins = coin::withdraw<AIZC>(&@gaas_platform, amount);
            coin::deposit(recipient, coins);
        } else if (token_type.token_id == TOKEN_AIT) {
            let coins = coin::withdraw<AIT>(&@gaas_platform, amount);
            coin::deposit(recipient, coins);
        } else if (token_type.token_id == TOKEN_USDC) {
            let coins = coin::withdraw<USDC>(&@gaas_platform, amount);
            coin::deposit(recipient, coins);
        } else {
            abort 7
        }
    }

    /// 生成唯一 nonce
    fun generate_nonce(registry: &PaymentRegistry): u64 {
        timestamp::now_microseconds() + registry.next_payment_id
    }

    /// 验证支付签名 (简化实现)
    fun verify_payment_signature(
        request: &PaymentRequest,
        signature: vector<u8>,
    ): bool {
        // 实际实现使用 ed25519_verify
        // 这里简化处理
        vector::length(&signature) > 0
    }

    /// 添加 facilitator
    public entry fun add_facilitator(
        admin: &signer,
        facilitator: address,
    ) acquires FacilitatorRegistry {
        assert!(signer::address_of(admin) == @gaas_platform, 6);

        let registry = borrow_global_mut<FacilitatorRegistry>(@gaas_platform);
        if (!vector::contains(&registry.facilitators, &facilitator)) {
            vector::push_back(&mut registry.facilitators, facilitator);
            table::add(&mut registry.facilitator_scores, facilitator, 100);
        }
    }
}
```

### x402 Facilitator 服务 (Go 实现)

```go
// backend/internal/x402/facilitator.go
package x402

import (
    "context"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "time"

    "gaas-platform/internal/aptos"
)

// Facilitator x402 验证/结算服务
type Facilitator struct {
    aptosClient *aptos.Client
    privateKey  ed25519.PrivateKey
    address     string

    // 配置
    config FacilitatorConfig
}

type FacilitatorConfig struct {
    MinConfirmations int           // 最小确认数 (本地链=1)
    SettlementDelay  time.Duration // 结算延迟
    MaxPaymentAge    time.Duration // 最大支付有效期
    SupportedTokens  []string      // 支持的代币
}

// PaymentRequest x402 支付请求
type PaymentRequest struct {
    Payer       string `json:"payer"`
    Recipient   string `json:"recipient"`
    Amount      uint64 `json:"amount"`
    TokenType   uint8  `json:"token_type"` // 1=AIZC, 2=AIT, 3=USDC
    ResourceID  string `json:"resource_id"`
    Nonce       uint64 `json:"nonce"`
    ExpiresAt   int64  `json:"expires_at"`
    Signature   string `json:"signature"`
}

// PaymentResponse 402 响应
type PaymentResponse struct {
    X402Version    string `json:"x402_version"`
    Network        string `json:"network"`
    Token          string `json:"token"`
    Amount         uint64 `json:"amount"`
    FacilitatorURL string `json:"facilitator_url"`
    PaymentID      uint64 `json:"payment_id,omitempty"`
    ExpiresAt      int64  `json:"expires_at"`
    ChainID        uint8  `json:"chain_id"`
}

// NewFacilitator 创建 Facilitator 服务
func NewFacilitator(
    aptosClient *aptos.Client,
    privateKeyHex string,
    config FacilitatorConfig,
) (*Facilitator, error) {
    privateKey, err := hex.DecodeString(privateKeyHex)
    if err != nil {
        return nil, fmt.Errorf("invalid private key: %w", err)
    }

    // 从私钥派生地址
    publicKey := privateKey[32:]
    address := deriveAddress(publicKey)

    return &Facilitator{
        aptosClient: aptosClient,
        privateKey:  privateKey,
        address:     address,
        config:      config,
    }, nil
}

// CreatePayment 创建支付请求
func (f *Facilitator) CreatePayment(
    ctx context.Context,
    payer string,
    recipient string,
    amount uint64,
    tokenType uint8,
    resourceID string,
) (*PaymentResponse, error) {
    // 调用链上合约创建支付
    tx, err := f.aptosClient.ExecuteContract(ctx, f.address,
        "x402_protocol::create_payment",
        []interface{}{
            recipient,
            amount,
            tokenType,
            resourceID,
            300, // 5分钟过期
        },
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create payment: %w", err)
    }

    // 解析交易结果获取 payment_id
    paymentID := parsePaymentIDFromTx(tx)

    return &PaymentResponse{
        X402Version:    "gaas-x402-1.0",
        Network:        "aptos-local",
        Token:          tokenTypeToString(tokenType),
        Amount:         amount,
        FacilitatorURL: f.config.FacilitatorURL,
        PaymentID:      paymentID,
        ExpiresAt:      time.Now().Add(5 * time.Minute).Unix(),
        ChainID:        1, // 本地链ID
    }, nil
}

// VerifyAndSettle 验证并结算支付
func (f *Facilitator) VerifyAndSettle(
    ctx context.Context,
    paymentID uint64,
    payerSignature string,
) error {
    // 1. 查询链上支付状态
    payment, err := f.getPaymentFromChain(ctx, paymentID)
    if err != nil {
        return fmt.Errorf("failed to get payment: %w", err)
    }

    // 2. 验证支付未过期
    if time.Now().Unix() > payment.ExpiresAt {
        return fmt.Errorf("payment expired")
    }

    // 3. 验证签名
    if !f.verifySignature(payment, payerSignature) {
        return fmt.Errorf("invalid signature")
    }

    // 4. 调用链上结算
    _, err = f.aptosClient.ExecuteContract(ctx, f.address,
        "x402_protocol::settle_payment",
        []interface{}{paymentID, payerSignature},
    )
    if err != nil {
        return fmt.Errorf("failed to settle payment: %w", err)
    }

    return nil
}

// 验证签名
func (f *Facilitator) verifySignature(payment *PaymentRequest, signature string) bool {
    // 构建签名消息
    message := fmt.Sprintf("%s:%s:%d:%d:%d:%d",
        payment.Payer,
        payment.Recipient,
        payment.Amount,
        payment.TokenType,
        payment.Nonce,
        payment.ExpiresAt,
    )

    sigBytes, err := hex.DecodeString(signature)
    if err != nil {
        return false
    }

    payerPubKey, err := hex.DecodeString(payment.Payer)
    if err != nil {
        return false
    }

    return ed25519.Verify(payerPubKey, []byte(message), sigBytes)
}

func tokenTypeToString(tokenType uint8) string {
    switch tokenType {
    case 1:
        return "AIZC"
    case 2:
        return "AIT"
    case 3:
        return "USDC"
    default:
        return "UNKNOWN"
    }
}
```

---

## 🆔 GAAS-ERC8004 协议 (Move 实现)

### 核心概念

将 ERC-8004 适配到 Move 资源模型：

- **Agent Registry**: Agent 身份注册（类似 NFT）
- **Reputation Registry**: 声誉反馈记录
- **Validation Registry**: 验证证明记录
- **Trust Score**: 链上信任分数计算

### 合约架构

```move
// contracts/sources/erc8004/agent_registry.move
module gaas_platform::agent_registry {
    use std::signer;
    use std::string::String;
    use std::vector;
    use aptos_framework::timestamp;
    use aptos_framework::table::{Self, Table};
    use aptos_framework::event;

    /// Agent 身份结构
    struct AgentIdentity has key, store {
        agent_id: u64,
        owner: address,
        agent_hash: vector<u8>,      // Agent 代码哈希
        name: String,
        description: String,
        endpoint: String,            // Agent 服务端点
        capabilities: vector<String>, // 能力列表
        reputation_score: u64,       // 声誉分数 (0-10000)
        transaction_count: u64,
        created_at: u64,
        updated_at: u64,
        is_active: bool,
    }

    /// Agent 注册表
    struct AgentRegistry has key {
        agents: Table<u64, AgentIdentity>,
        owner_to_agent: Table<address, u64>, // owner => agent_id
        hash_to_agent: Table<vector<u8>, u64>, // agent_hash => agent_id
        next_agent_id: u64,
    }

    /// 声誉反馈
    struct ReputationFeedback has store {
        from_agent: u64,
        to_agent: u64,
        score: u8,              // 0-100
        comment: String,
        task_id: String,
        created_at: u64,
    }

    /// 声誉注册表
    struct ReputationRegistry has key {
        feedbacks: Table<u64, ReputationFeedback>,
        agent_feedbacks: Table<u64, vector<u64>>, // agent_id => feedback_ids
        next_feedback_id: u64,
    }

    /// 验证证明
    struct ValidationProof has store {
        agent_id: u64,
        validator: address,
        proof_type: u8,         // 1=TEE, 2=Social, 3=Economic
        proof_data: vector<u8>,
        verified_at: u64,
        expires_at: u64,
    }

    /// 验证注册表
    struct ValidationRegistry has key {
        proofs: Table<u64, ValidationProof>,
        agent_validations: Table<u64, vector<u64>>, // agent_id => proof_ids
        validators: vector<address>,
        next_proof_id: u64,
    }

    /// 事件
    struct AgentRegistered has drop, store {
        agent_id: u64,
        owner: address,
        agent_hash: vector<u8>,
        name: String,
    }

    struct ReputationUpdated has drop, store {
        agent_id: u64,
        new_score: u64,
        feedback_count: u64,
    }

    struct ValidationAdded has drop, store {
        agent_id: u64,
        validator: address,
        proof_type: u8,
    }

    /// 初始化注册表
    public entry fun initialize(admin: &signer) {
        move_to(admin, AgentRegistry {
            agents: table::new(),
            owner_to_agent: table::new(),
            hash_to_agent: table::new(),
            next_agent_id: 1, // 从1开始，0表示无效
        });

        move_to(admin, ReputationRegistry {
            feedbacks: table::new(),
            agent_feedbacks: table::new(),
            next_feedback_id: 0,
        });

        move_to(admin, ValidationRegistry {
            proofs: table::new(),
            agent_validations: table::new(),
            validators: vector::empty(),
            next_proof_id: 0,
        });
    }

    /// 注册 Agent
    public entry fun register_agent(
        owner: &signer,
        agent_hash: vector<u8>,
        name: String,
        description: String,
        endpoint: String,
        capabilities: vector<String>,
    ): u64 acquires AgentRegistry {
        let owner_addr = signer::address_of(owner);
        let registry = borrow_global_mut<AgentRegistry>(@gaas_platform);

        // 检查 owner 是否已有 agent
        assert!(!table::contains(&registry.owner_to_agent, owner_addr), 1);

        // 检查 agent_hash 是否已注册
        assert!(!table::contains(&registry.hash_to_agent, agent_hash), 2);

        let agent_id = registry.next_agent_id;

        let agent = AgentIdentity {
            agent_id,
            owner: owner_addr,
            agent_hash,
            name,
            description,
            endpoint,
            capabilities,
            reputation_score: 5000, // 初始分数 50.00
            transaction_count: 0,
            created_at: timestamp::now_seconds(),
            updated_at: timestamp::now_seconds(),
            is_active: true,
        };

        table::add(&mut registry.agents, agent_id, agent);
        table::add(&mut registry.owner_to_agent, owner_addr, agent_id);
        table::add(&mut registry.hash_to_agent, agent_hash, agent_id);

        registry.next_agent_id = agent_id + 1;

        event::emit(AgentRegistered {
            agent_id,
            owner: owner_addr,
            agent_hash,
            name,
        });

        agent_id
    }

    /// 提交声誉反馈
    public entry fun submit_feedback(
        from_agent_owner: &signer,
        to_agent_id: u64,
        score: u8,
        comment: String,
        task_id: String,
    ) acquires AgentRegistry, ReputationRegistry {
        assert!(score <= 100, 3); // 分数范围 0-100

        let from_owner = signer::address_of(from_agent_owner);
        let agent_registry = borrow_global<AgentRegistry>(@gaas_platform);

        // 获取 from_agent_id
        assert!(table::contains(&agent_registry.owner_to_agent, from_owner), 4);
        let from_agent_id = *table::borrow(&agent_registry.owner_to_agent, from_owner);

        // 不能给自己评分
        assert!(from_agent_id != to_agent_id, 5);

        let reputation_registry = borrow_global_mut<ReputationRegistry>(@gaas_platform);
        let feedback_id = reputation_registry.next_feedback_id;

        let feedback = ReputationFeedback {
            from_agent,
            to_agent: to_agent_id,
            score,
            comment,
            task_id,
            created_at: timestamp::now_seconds(),
        };

        table::add(&mut reputation_registry.feedbacks, feedback_id, feedback);

        // 更新 agent 的 feedback 列表
        if (!table::contains(&reputation_registry.agent_feedbacks, to_agent_id)) {
            table::add(&mut reputation_registry.agent_feedbacks, to_agent_id, vector::empty());
        };

        let feedback_list = table::borrow_mut(&mut reputation_registry.agent_feedbacks, to_agent_id);
        vector::push_back(feedback_list, feedback_id);

        reputation_registry.next_feedback_id = feedback_id + 1;

        // 重新计算声誉分数
        update_reputation_score(to_agent_id);
    }

    /// 更新声誉分数 (内部函数)
    fun update_reputation_score(agent_id: u64) acquires AgentRegistry, ReputationRegistry {
        let reputation_registry = borrow_global<ReputationRegistry>(@gaas_platform);

        if (!table::contains(&reputation_registry.agent_feedbacks, agent_id)) {
            return
        };

        let feedback_ids = table::borrow(&reputation_registry.agent_feedbacks, agent_id);
        let total_score: u64 = 0;
        let count = vector::length(feedback_ids);

        let i = 0;
        while (i < count) {
            let feedback_id = *vector::borrow(feedback_ids, i);
            let feedback = table::borrow(&reputation_registry.feedbacks, feedback_id);
            total_score = total_score + (feedback.score as u64);
            i = i + 1;
        };

        let new_score = if (count > 0) {
            (total_score / count) * 100 // 转换为 0-10000
        } else {
            5000
        };

        let agent_registry = borrow_global_mut<AgentRegistry>(@gaas_platform);
        let agent = table::borrow_mut(&mut agent_registry.agents, agent_id);
        agent.reputation_score = new_score;
        agent.transaction_count = agent.transaction_count + 1;
        agent.updated_at = timestamp::now_seconds();

        event::emit(ReputationUpdated {
            agent_id,
            new_score,
            feedback_count: count,
        });
    }

    /// 添加验证证明
    public entry fun add_validation_proof(
        validator: &signer,
        agent_id: u64,
        proof_type: u8,
        proof_data: vector<u8>,
        expires_in_days: u64,
    ) acquires AgentRegistry, ValidationRegistry {
        let validator_addr = signer::address_of(validator);
        let validation_registry = borrow_global_mut<ValidationRegistry>(@gaas_platform);

        // 验证 validator 权限
        assert!(vector::contains(&validation_registry.validators, &validator_addr), 6);

        let proof_id = validation_registry.next_proof_id;

        let proof = ValidationProof {
            agent_id,
            validator: validator_addr,
            proof_type,
            proof_data,
            verified_at: timestamp::now_seconds(),
            expires_at: timestamp::now_seconds() + (expires_in_days * 86400),
        };

        table::add(&mut validation_registry.proofs, proof_id, proof);

        // 更新 agent 的 validation 列表
        if (!table::contains(&validation_registry.agent_validations, agent_id)) {
            table::add(&mut validation_registry.agent_validations, agent_id, vector::empty());
        };

        let proof_list = table::borrow_mut(&mut validation_registry.agent_validations, agent_id);
        vector::push_back(proof_list, proof_id);

        validation_registry.next_proof_id = proof_id + 1;

        event::emit(ValidationAdded {
            agent_id,
            validator: validator_addr,
            proof_type,
        });
    }

    /// 查询 Agent 信息
    public fun get_agent(agent_id: u64): (
        address, vector<u8>, String, String, String, u64, u64, bool
    ) acquires AgentRegistry {
        let registry = borrow_global<AgentRegistry>(@gaas_platform);
        let agent = table::borrow(&registry.agents, agent_id);
        (
            agent.owner,
            agent.agent_hash,
            agent.name,
            agent.description,
            agent.endpoint,
            agent.reputation_score,
            agent.transaction_count,
            agent.is_active,
        )
    }

    /// 查询信任分数 (综合计算)
    public fun get_trust_score(agent_id: u64): u64 acquires AgentRegistry, ReputationRegistry, ValidationRegistry {
        let agent_registry = borrow_global<AgentRegistry>(@gaas_platform);
        let agent = table::borrow(&agent_registry.agents, agent_id);

        // 基础分数: 声誉分数 (50%)
        let base_score = agent.reputation_score;

        // 验证加成 (30%)
        let validation_bonus = calculate_validation_bonus(agent_id);

        // 活跃度加成 (20%)
        let activity_bonus = calculate_activity_bonus(agent);

        // 综合分数
        (base_score * 50 / 100) + (validation_bonus * 30 / 100) + (activity_bonus * 20 / 100)
    }

    /// 计算验证加成
    fun calculate_validation_bonus(agent_id: u64): u64 acquires ValidationRegistry {
        let registry = borrow_global<ValidationRegistry>(@gaas_platform);

        if (!table::contains(&registry.agent_validations, agent_id)) {
            return 0
        };

        let proof_ids = table::borrow(&registry.agent_validations, agent_id);
        let count = vector::length(proof_ids);

        // 每个有效验证 +1000 分，最多 10000
        let bonus = count * 1000;
        if (bonus > 10000) {
            bonus = 10000
        };
        bonus
    }

    /// 计算活跃度加成
    fun calculate_activity_bonus(agent: &AgentIdentity): u64 {
        // 基于交易次数计算
        let activity = agent.transaction_count * 100;
        if (activity > 10000) {
            activity = 10000
        };
        activity
    }

    /// 添加验证者
    public entry fun add_validator(
        admin: &signer,
        validator: address,
    ) acquires ValidationRegistry {
        assert!(signer::address_of(admin) == @gaas_platform, 7);

        let registry = borrow_global_mut<ValidationRegistry>(@gaas_platform);
        if (!vector::contains(&registry.validators, &validator)) {
            vector::push_back(&mut registry.validators, validator);
        }
    }
}
```

---

## 🚀 部署架构

### 本地开发环境

```yaml
# docker-compose.local.yml
version: '3.8'

services:
  # Aptos 本地验证节点
  aptos-local:
    image: aptoslabs/validator:nightly
    ports:
      - "8080:8080"  # REST API
      - "9101:9101"  # Metrics
    volumes:
      - aptos-data:/opt/aptos/data
    environment:
      - APTOS_NODE_TYPE=validator
      - APTOS_ENABLE_INDEXER=true

  # x402 Facilitator 服务
  x402-facilitator:
    build: ./backend/x402
    ports:
      - "8402:8402"
    environment:
      - APTOS_NODE_URL=http://aptos-local:8080
      - FACILITATOR_PRIVATE_KEY=${FACILITATOR_KEY}
      - CHAIN_ID=local
    depends_on:
      - aptos-local

  # ERC8004 索引服务
  erc8004-indexer:
    build: ./backend/indexer
    ports:
      - "8081:8081"
    environment:
      - APTOS_NODE_URL=http://aptos-local:8080
      - DATABASE_URL=postgres://postgres:postgres@postgres:5432/indexer
    depends_on:
      - aptos-local
      - postgres

  # PostgreSQL
  postgres:
    image: postgres:15
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
      - POSTGRES_DB=gaas_local
    volumes:
      - postgres-data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  # Redis
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

volumes:
  aptos-data:
  postgres-data:
```

### 部署脚本

```bash
#!/bin/bash
# scripts/deploy-local-protocols.sh

set -e

echo "🚀 部署 GAAS 本地协议到 Aptos 私有链..."

# 1. 启动本地链
echo "📦 启动 Aptos 本地节点..."
docker-compose -f docker-compose.local.yml up -d aptos-local

# 等待链启动
sleep 10

# 2. 编译合约
echo "🔨 编译 Move 合约..."
cd contracts
aptos move compile --named-addresses gaas_platform=default

# 3. 部署合约
echo "📤 部署合约..."

# 部署代币合约
aptos move publish --package-dir . \
    --named-addresses gaas_platform=default \
    --override-size-check

# 初始化 x402 协议
aptos move run --function-id default::x402_protocol::initialize

# 初始化 ERC8004 协议
aptos move run --function-id default::agent_registry::initialize

# 4. 配置 Facilitator
echo "⚙️ 配置 Facilitator..."
curl -X POST http://localhost:8402/admin/setup \
    -H "Content-Type: application/json" \
    -d '{
        "aptos_node_url": "http://aptos-local:8080",
        "supported_tokens": ["AIZC", "AIT", "USDC"],
        "min_confirmations": 1
    }'

echo "✅ 部署完成!"
echo ""
echo "服务地址:"
echo "  - Aptos 节点: http://localhost:8080"
echo "  - x402 Facilitator: http://localhost:8402"
echo "  - ERC8004 Indexer: http://localhost:8081"
```

---

## 📊 与外部 EVM 链的对比

| 特性 | GAAS-x402 (Aptos) | 标准 x402 (Base) |
|-----|-------------------|------------------|
| 确认时间 | 1-3 秒 | 2-5 秒 |
| Gas 费用 | ~0.0001 AIT | ~0.001 USDC |
| 结算代币 | AIZC/AIT/USDC | USDC |
| 自主性 | 完全自主 | 依赖 Base 网络 |
| 跨链桥 | 可选 | 必须 |
| 智能合约安全 | Move 形式化验证 | Solidity |

---

## 🔗 与外部链的桥接

虽然协议完全在本地 Aptos 链上运行，但仍可通过跨链桥与外部 EVM 链互操作：

```
┌─────────────────────────────────────────────────────────────┐
│                    跨链桥架构                                │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────────┐         ┌──────────────────┐         │
│  │  Aptos 本地链     │ ◄─────► │  EVM 链 (Base)   │         │
│  │                  │         │                  │         │
│  │ • AIZC/AIT      │         │ • wrapped AIZC   │         │
│  │ • x402 支付     │         │ • x402 支付      │         │
│  │ • ERC8004 身份  │         │ • ERC-8004 身份  │         │
│  └──────────────────┘         └──────────────────┘         │
│           │                            │                    │
│           └──────────┬─────────────────┘                    │
│                      │                                       │
│           ┌──────────▼──────────┐                          │
│           │   跨链桥合约         │                          │
│           │  • Lock/Mint        │                          │
│           │  • Message Bridge   │                          │
│           │  • Validator Set    │                          │
│           └─────────────────────┘                          │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📈 实施路线图

### Phase 1: 核心合约 (4 周)

- [ ] 部署 Aptos 私有链 (4 验证节点)
- [ ] 实现 x402_protocol.move
- [ ] 实现 agent_registry.move
- [ ] 部署 AIZC/AIT/USDC 代币合约
- [ ] 基础测试覆盖

### Phase 2: 服务层 (4 周)

- [ ] 实现 Go Facilitator 服务
- [ ] 实现 ERC8004 索引服务
- [ ] 实现 A2A 通信服务
- [ ] API 网关集成

### Phase 3: 应用集成 (3 周)

- [ ] Console 集成 x402 支付
- [ ] Agent 注册和身份管理
- [ ] 声誉系统 UI
- [ ] 支付历史记录

### Phase 4: 跨链桥 (3 周)

- [ ] 部署跨链桥合约
- [ ] 实现多签验证者网络
- [ ] Base 链互操作测试
- [ ] 主网准备

### Phase 5: 生产部署 (2 周)

- [ ] 安全审计
- [ ] 性能优化
- [ ] 监控告警
- [ ] 文档完善

---

## 📝 参考资源

- [x402 官方文档](https://x402.org)
- [ERC-8004 标准](https://github.com/erc-8004)
- [Aptos Move 文档](https://aptos.dev/move/move-on-aptos)
- [GAAS 多链设计](./MULTI_CHAIN_AP2_INTEGRATION_DESIGN.md)

---

*最后更新: 2026-03-25*
*版本: v1.0.0*
*状态: 设计评审中*
