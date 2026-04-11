# 联邦学习驱动的供需撮合架构

## 核心设计理念

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                        Web3原生供需撮合平台                                       │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │                        隐私保护需求感知层 (OpenClaw)                      │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │   │
│  │  │  智能家居AGENT  │  │  可穿戴AGENT   │  │  车载AGENT    │  │  工业IoTAGENT  │  │   │
│  │  │  • 使用模式    │  │  • 健康数据    │  │  • 驾驶习惯   │  │  • 设备状态   │  │   │
│  │  │  • 能耗分析    │  │  • 运动轨迹    │  │  • 位置信息   │  │  • 产能数据   │  │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  │   │
│  │         └─────────────────┴─────────────────┴─────────────────┘         │   │
│  │                                   │                                      │   │
│  │                    ┌──────────────▼──────────────┐                       │   │
│  │                    │     联邦学习记忆聚合        │                       │   │
│  │                    │  ┌───────────────────────┐  │                       │   │
│  │                    │  │  • 本地模型训练       │  │                       │   │
│  │                    │  │  • 梯度聚合 (FedAvg)  │  │                       │   │
│  │                    │  │  • 全局需求模型更新   │  │                       │   │
│  │                    │  └───────────────────────┘  │                       │   │
│  │                    └──────────────┬──────────────┘                       │   │
│  │                                   │                                      │   │
│  │                    原始数据永不离开设备 ◄── 隐私保证                       │   │
│  └───────────────────────────────────┼──────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────▼──────────────────────────────────────┐   │
│  │                         ERC 8004 AGENT身份层                               │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │   │
│  │  │                          AGENT注册表                                 │  │   │
│  │  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │  │   │
│  │  │  │ AGENT DID   │  │ 技能凭证    │  │ 信誉评分    │  │ 历史交易    │ │  │   │
│  │  │  │ did:gaas:   │  │ Verifiable  │  │ On-chain    │  │ 0x...       │ │  │   │
│  │  │  │    0x123... │  │ Credential  │  │ Reputation  │  │             │ │  │   │
│  │  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │  │   │
│  │  └─────────────────────────────────────────────────────────────────────┘  │   │
│  │                                                                            │   │
│  │  身份类型：                                                                 │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │   │
│  │  │ Consumer AGENT│  │ Developer AGENT│  │ Factory AGENT │  │ Service AGENT │   │   │
│  │  │ (需求方)      │  │ (开发者)      │  │ (生产方)     │  │ (服务方)     │   │   │
│  │  │ 个人用户设备  │  │ 代码/AGENT发布 │  │ AI智能工厂   │  │ 物流/金融    │   │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘   │   │
│  └──────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────▼──────────────────────────────────────┐   │
│  │                         智能供需撮合引擎                                   │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │   │
│  │  │  撮合流程：                                                         │  │   │
│  │  │                                                                     │  │   │
│  │  │  1. 需求解析器 (Demand Parser)                                      │  │   │
│  │  │     └─► 联邦学习模型分析行为模式 ──► 预测需求                       │  │   │
│  │  │                                                                     │  │   │
│  │  │  2. 产能匹配器 (Capacity Matcher)                                   │  │   │
│  │  │     └─► ERC 8004验证工厂身份 ──► 评估产能 ──► 智能推荐              │  │   │
│  │  │                                                                     │  │   │
│  │  │  3. 智能谈判官 (Smart Negotiator)                                   │  │   │
│  │  │     └─► AGENT自主谈判 ──► 价格/交期/质量 ──► 达成共识               │  │   │
│  │  │                                                                     │  │   │
│  │  │  4. 订单确认器 (Order Confirmer)                                    │  │   │
│  │  │     └─► 生成智能合约 ──► 双方AGENT签名 ──► 上链存证               │  │   │
│  │  └─────────────────────────────────────────────────────────────────────┘  │   │
│  └──────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────▼──────────────────────────────────────┐   │
│  │                         X402无感支付层                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │   │
│  │  │  支付模式：                                                         │  │   │
│  │  │                                                                     │  │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │  │   │
│  │  │  │ 预付款托管   │  │ 里程碑支付   │  │ 流式支付     │              │  │   │
│  │  │  │ (Escrow)     │  │ (Milestone)  │  │ (Streaming)  │              │  │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘              │  │   │
│  │  │                                                                     │  │   │
│  │  │  X402 Payment Header:                                               │  │   │
│  │  │  {                                                                  │  │   │
│  │  │    "scheme": "exact",                                               │  │   │
│  │  │    "network": "base",                                               │  │   │
│  │  │    "token": "USDC",                                                 │  │   │
│  │  │    "amount": "1000000",  // 1 USDC                                  │  │   │
│  │  │    "recipient": "0xFactoryAgent...",                                │  │   │
│  │  │    "agentDID": "did:gaas:0xConsumerAgent..."                        │  │   │
│  │  │  }                                                                  │  │   │
│  │  └─────────────────────────────────────────────────────────────────────┘  │   │
│  └──────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────▼──────────────────────────────────────┐   │
│  │                         AI智能工厂执行层                                   │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │   │
│  │  │ 6G+机器人工厂 │  │ 无人机编队   │  │ 自动化产线   │  │ 分布式3D打印 │   │   │
│  │  │              │  │              │  │              │  │             │   │   │
│  │  │ • AGENT控制  │  │ • AGENT调度  │  │ • AGENT监控  │  │ • AGENT协调  │   │   │
│  │  │ • 实时反馈   │  │ • 路径优化   │  │ • 质量检测   │  │ • 任务分发   │   │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘   │   │
│  └──────────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## 联邦学习记忆系统详解

### 本地训练流程

```python
# aizc/federated/learning/client.py

class FederatedClient:
    """OpenClaw设备上的联邦学习客户端"""

    async def local_training(self, raw_data: DeviceData) -> ModelUpdate:
        """
        在设备本地训练模型，原始数据永不离开设备
        """
        # 1. 数据预处理（本地）
        features = self.extract_features(raw_data)

        # 2. 本地模型训练
        local_model = self.load_personalized_model()
        local_model.fit(features)

        # 3. 只上传模型梯度（不是原始数据）
        gradients = local_model.compute_gradients()

        # 4. 差分隐私加密
        encrypted_update = self.apply_dp_noise(gradients)

        return ModelUpdate(
            client_id=self.agent_did,
            gradients=encrypted_update,
            sample_count=len(features),
            timestamp=time.time()
        )

    def extract_features(self, raw_data: DeviceData) -> Features:
        """
        从原始数据提取特征（隐私敏感）
        例如：从智能家居数据提取"周末晚上偏好使用氛围灯"
        """
        features = {}

        # 使用模式（时间序列聚合）
        features['usage_patterns'] = self.aggregate_usage(raw_data.usage_logs)

        # 偏好推断（不暴露具体行为）
        features['preferences'] = self.infer_preferences(raw_data.interactions)

        # 需求信号（模糊化）
        features['demand_signals'] = self.detect_demand_signals(raw_data.events)

        return features
```

### 全局需求模型聚合

```python
# aizc/federated/learning/aggregator.py

class DemandModelAggregator:
    """云端需求模型聚合器"""

    async def aggregate(self, client_updates: List[ModelUpdate]) -> GlobalModel:
        """
        使用FedAvg算法聚合各设备的模型更新
        """
        # 1. 验证更新合法性
        valid_updates = await self.verify_updates(client_updates)

        # 2. FedAvg聚合
        global_weights = self.federated_average(valid_updates)

        # 3. 更新全局需求预测模型
        self.global_model.update_weights(global_weights)

        # 4. 分发新模型给所有设备
        await self.broadcast_model(self.global_model)

        return self.global_model

    def federated_average(self, updates: List[ModelUpdate]) -> Weights:
        """
        FedAvg: 加权平均各客户端的模型参数
        """
        total_samples = sum(u.sample_count for u in updates)

        weighted_weights = []
        for update in updates:
            weight = update.sample_count / total_samples
            weighted_weights.append([
                w * weight for w in update.gradients
            ])

        # 逐元素平均
        aggregated = [sum(w[i] for w in weighted_weights) for i in range(len(weighted_weights[0]))]

        return aggregated

    def predict_demand(self, region: str, category: str) -> DemandPrediction:
        """
        使用全局模型预测某区域某品类的需求
        """
        prediction = self.global_model.predict({
            'region': region,
            'category': category,
            'seasonality': self.get_seasonality(),
            'trend': self.get_trend()
        })

        return DemandPrediction(
            demand_volume=prediction.volume,
            confidence=prediction.confidence,
            price_sensitivity=prediction.price_elasticity,
            preferred_features=prediction.features,
            timeline=prediction.timeline
        )
```

## ERC 8004 AGENT身份系统

### AGENT注册与验证

```solidity
// contracts/sources/agent_registry.move

module gaas::agent_registry {
    use std::string::{String, utf8};
    use sui::object::{Self, UID};
    use sui::tx_context::{Self, TxContext};
    use sui::clock::{Self, Clock};

    /// AGENT类型枚举
    const AGENT_TYPE_CONSUMER: u8 = 1;
    const AGENT_TYPE_DEVELOPER: u8 = 2;
    const AGENT_TYPE_FACTORY: u8 = 3;
    const AGENT_TYPE_SERVICE: u8 = 4;

    /// ERC 8004 兼容的AGENT身份对象
    struct AgentIdentity has key, store {
        id: UID,
        /// DID (去中心化标识符)
        did: String,
        /// AGENT类型
        agent_type: u8,
        /// 拥有者地址
        owner: address,
        /// 技能凭证列表
        credentials: vector<Credential>,
        /// 信誉评分 (0-10000, 表示0-100.00)
        reputation_score: u64,
        /// 交易历史数量
        transaction_count: u64,
        /// 注册时间
        registered_at: u64,
        /// 元数据URI
        metadata_uri: String,
    }

    /// 技能凭证
    struct Credential has store, copy, drop {
        skill_type: String,
        issuer: address,
        issued_at: u64,
        expires_at: u64,
        verified: bool,
    }

    /// 创建AGENT身份
    entry fun create_agent_identity(
        agent_type: u8,
        metadata_uri: String,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        let sender = tx_context::sender(ctx);
        let timestamp = clock::timestamp_ms(clock);

        // 生成DID: did:gaas:<address>:<timestamp>
        let did = generate_did(sender, timestamp);

        let identity = AgentIdentity {
            id: object::new(ctx),
            did,
            agent_type,
            owner: sender,
            credentials: vector::empty(),
            reputation_score: 5000, // 初始50分
            transaction_count: 0,
            registered_at: timestamp,
            metadata_uri,
        };

        transfer::transfer(identity, sender);
    }

    /// 添加技能凭证
    public fun add_credential(
        identity: &mut AgentIdentity,
        skill_type: String,
        issuer: address,
        expires_at: u64,
        clock: &Clock
    ) {
        let credential = Credential {
            skill_type,
            issuer,
            issued_at: clock::timestamp_ms(clock),
            expires_at,
            verified: false, // 需要issuer验证
        };

        vector::push_back(&mut identity.credentials, credential);
    }

    /// 验证凭证（由issuer调用）
    entry fun verify_credential(
        identity: &mut AgentIdentity,
        credential_index: u64,
        ctx: &TxContext
    ) {
        let sender = tx_context::sender(ctx);
        let credential = vector::borrow_mut(&mut identity.credentials, credential_index);

        assert!(credential.issuer == sender, ENotAuthorized);
        credential.verified = true;

        // 验证成功增加信誉分
        identity.reputation_score = min(identity.reputation_score + 100, 10000);
    }

    /// 更新信誉评分
    public fun update_reputation(
        identity: &mut AgentIdentity,
        delta: i64, // 可正可负
    ) {
        let new_score = if (delta > 0) {
            min(identity.reputation_score + (delta as u64), 10000)
        } else {
            let decrease = (-delta as u64);
            if (decrease > identity.reputation_score) {
                0
            } else {
                identity.reputation_score - decrease
            }
        };

        identity.reputation_score = new_score;
        identity.transaction_count = identity.transaction_count + 1;
    }

    /// 验证AGENT是否有特定技能
    public fun has_skill(
        identity: &AgentIdentity,
        skill_type: String
    ): bool {
        let i = 0;
        let len = vector::length(&identity.credentials);

        while (i < len) {
            let cred = vector::borrow(&identity.credentials, i);
            if (cred.skill_type == skill_type && cred.verified) {
                return true
            };
            i = i + 1;
        };

        false
    }

    /// 获取AGENT信誉等级
    public fun get_reputation_tier(score: u64): String {
        if (score >= 9000) { utf8(b"Legendary") }
        else if (score >= 8000) { utf8(b"Epic") }
        else if (score >= 7000) { utf8(b"Rare") }
        else if (score >= 5000) { utf8(b"Common") }
        else { utf8(b"Uncommon") }
    }
}
```

### AGENT身份验证流程

```typescript
// frontend/src/features/console/marketing/services/agentIdentity.ts

interface AgentIdentity {
  did: string;                    // did:gaas:0x...
  agentType: 'consumer' | 'developer' | 'factory' | 'service';
  owner: string;                  // 钱包地址
  credentials: SkillCredential[];
  reputationScore: number;        // 0-10000
  reputationTier: string;
  transactionCount: number;
  registeredAt: number;
}

interface SkillCredential {
  skillType: string;
  issuer: string;
  issuedAt: number;
  expiresAt: number;
  verified: boolean;
}

class AgentIdentityService {
  /**
   * 验证AGENT身份
   */
  async verifyAgent(did: string): Promise<AgentIdentity | null> {
    // 1. 从区块链查询AGENT注册表
    const identity = await aptosClient.view({
      function: `${CONTRACT_ADDRESS}::agent_registry::get_agent_by_did`,
      arguments: [did],
    });

    if (!identity) return null;

    // 2. 验证凭证有效性
    const validCredentials = identity.credentials.filter(
      (cred: SkillCredential) =>
        cred.verified && cred.expiresAt > Date.now()
    );

    // 3. 检查信誉等级
    const reputationTier = await this.calculateReputationTier(
      identity.reputationScore
    );

    return {
      ...identity,
      credentials: validCredentials,
      reputationTier,
    };
  }

  /**
   * 检查AGENT是否有权限参与特定交易
   */
  async checkTransactionPermission(
    did: string,
    requiredSkills: string[],
    minReputation: number
  ): Promise<{ allowed: boolean; reason?: string }> {
    const agent = await this.verifyAgent(did);

    if (!agent) {
      return { allowed: false, reason: 'AGENT身份未注册' };
    }

    if (agent.reputationScore < minReputation) {
      return { allowed: false, reason: `信誉分不足 (${agent.reputationScore}/${minReputation})` };
    }

    const hasRequiredSkills = requiredSkills.every(skill =>
      agent.credentials.some(cred =>
        cred.skillType === skill && cred.verified
      )
    );

    if (!hasRequiredSkills) {
      return { allowed: false, reason: '缺少必要的技能凭证' };
    }

    return { allowed: true };
  }

  /**
   * 注册新AGENT（用户首次使用平台时）
   */
  async registerAgent(
    agentType: 'consumer' | 'developer' | 'factory' | 'service',
    metadata: AgentMetadata
  ): Promise<string> {
    const metadataUri = await this.uploadMetadataToIPFS(metadata);

    const transaction = await aptosClient.transaction.build.simple({
      sender: wallet.account.address,
      data: {
        function: `${CONTRACT_ADDRESS}::agent_registry::create_agent_identity`,
        functionArguments: [
          AGENT_TYPE_MAP[agentType],
          metadataUri,
        ],
      },
    });

    const response = await wallet.signAndSubmitTransaction({ transaction });
    return response.hash;
  }
}
```

## X402无感支付系统

### 支付协议实现

```typescript
// frontend/src/services/x402/payment.ts

interface X402PaymentHeader {
  scheme: 'exact' | 'stream' | 'escrow';
  network: 'base' | 'ethereum' | 'aptos';
  token: 'USDC' | 'USDT' | 'AIT';
  amount: string;           // 最小单位
  recipient: string;        // 接收方地址/DID
  agentDID: string;         // 支付方AGENT DID
  expiresAt: number;        // 过期时间戳
  nonce: string;            // 防重放攻击
  metadata?: {
    orderId?: string;
    milestone?: number;
    streamingInterval?: number;
  };
}

interface X402Receipt {
  paymentHash: string;
  blockNumber: number;
  timestamp: number;
  status: 'pending' | 'confirmed' | 'failed';
}

class X402PaymentService {
  private provider: ethers.Provider;
  private usdcContract: ethers.Contract;

  /**
   * 创建预付款托管
   */
  async createEscrow(
    consumerDID: string,
    factoryDID: string,
    amount: bigint,
    orderDetails: OrderDetails
  ): Promise<string> {
    // 1. 验证双方AGENT身份
    const [consumer, factory] = await Promise.all([
      agentIdentityService.verifyAgent(consumerDID),
      agentIdentityService.verifyAgent(factoryDID),
    ]);

    if (!consumer || !factory) {
      throw new Error('AGENT身份验证失败');
    }

    // 2. 创建托管合约
    const escrowTx = await this.escrowContract.createEscrow(
      consumer.owner,
      factory.owner,
      amount,
      orderDetails.milestones.map(m => m.amount),
      orderDetails.deadline
    );

    const receipt = await escrowTx.wait();

    // 3. 记录到撮合引擎
    await matchingEngine.recordPaymentSetup({
      orderId: orderDetails.id,
      escrowAddress: receipt.events[0].args.escrowAddress,
      totalAmount: amount,
      milestones: orderDetails.milestones,
    });

    return receipt.events[0].args.escrowAddress;
  }

  /**
   * 里程碑支付
   */
  async releaseMilestone(
    escrowAddress: string,
    milestoneIndex: number,
    consumerDID: string
  ): Promise<X402Receipt> {
    // 验证消费者AGENT身份
    const consumer = await agentIdentityService.verifyAgent(consumerDID);
    if (!consumer) throw new Error('消费者AGENT验证失败');

    // 调用托管合约释放资金
    const tx = await this.escrowContract.releaseMilestone(
      escrowAddress,
      milestoneIndex
    );

    const receipt = await tx.wait();

    // 更新工厂AGENT信誉
    await this.updateReputationAfterPayment(escrowAddress, milestoneIndex);

    return {
      paymentHash: receipt.hash,
      blockNumber: receipt.blockNumber,
      timestamp: Date.now(),
      status: 'confirmed',
    };
  }

  /**
   * 流式支付（用于长期服务）
   */
  async startStreamingPayment(
    consumerDID: string,
    serviceDID: string,
    ratePerSecond: bigint,
    maxTotal: bigint
  ): Promise<string> {
    const streamId = `stream_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;

    // 创建Superfluid流
    const createFlowOperation = this.superToken.createFlow({
      sender: consumer.owner,
      receiver: service.owner,
      flowRate: ratePerSecond.toString(),
    });

    await createFlowOperation.exec(wallet);

    // 设置自动停止
    this.scheduleStreamStop(streamId, maxTotal, ratePerSecond);

    return streamId;
  }

  /**
   * 无感支付 - 自动处理小额支付
   */
  async seamlessPayment(
    consumerDID: string,
    recipientDID: string,
    amount: bigint,
    purpose: string
  ): Promise<X402Receipt> {
    // 1. 检查是否开启无感支付
    const preferences = await this.getPaymentPreferences(consumerDID);

    if (!preferences.seamlessEnabled) {
      throw new Error('用户未开启无感支付');
    }

    if (amount > preferences.seamlessLimit) {
      throw new Error('超出无感支付限额，需要手动确认');
    }

    // 2. 检查当日累计
    const dailyTotal = await this.getDailyPaymentTotal(consumerDID);
    if (dailyTotal + amount > preferences.dailyLimit) {
      throw new Error('超出每日支付限额');
    }

    // 3. 执行支付
    const tx = await this.usdcContract.transfer(recipient, amount);
    const receipt = await tx.wait();

    // 4. 记录交易
    await this.recordPayment({
      consumerDID,
      recipientDID,
      amount,
      purpose,
      timestamp: Date.now(),
      txHash: receipt.hash,
    });

    return {
      paymentHash: receipt.hash,
      blockNumber: receipt.blockNumber,
      timestamp: Date.now(),
      status: 'confirmed',
    };
  }
}
```

## 完整供需撮合流程

### C2M家具定制场景

```typescript
// frontend/src/features/console/marketing/services/supplyDemandMatching.ts

class SupplyDemandMatchingEngine {
  /**
   * 完整撮合流程：从需求感知到支付结算
   */
  async executeMatchingFlow(demandSignal: DemandSignal): Promise<MatchingResult> {
    // ========== Stage 1: 需求解析 ==========
    const parsedDemand = await this.demandParser.parse(demandSignal);
    /*
    {
      consumerDID: "did:gaas:0xConsumer123...",
      inferredNeeds: {
        category: "furniture",
        subCategory: "sofa",
        style: "minimalist",
        material: "leather",
        size: "3-person",
        budgetRange: [5000, 8000],
        timeline: "within_30_days"
      },
      confidence: 0.89,
      urgency: "medium"
    }
    */

    // ========== Stage 2: AGENT身份验证 ==========
    const consumerAgent = await agentIdentityService.verifyAgent(
      parsedDemand.consumerDID
    );

    if (!consumerAgent) {
      // 自动注册Consumer AGENT
      await agentIdentityService.registerAgent('consumer', {
        name: 'Personal Consumer Agent',
        deviceTypes: ['smart_home', 'wearable'],
      });
    }

    // ========== Stage 3: 产能匹配 ==========
    const matchedFactories = await this.capacityMatcher.findMatches({
      category: parsedDemand.inferredNeeds.category,
      capabilities: [
        parsedDemand.inferredNeeds.subCategory,
        parsedDemand.inferredNeeds.style,
        `${parsedDemand.inferredNeeds.material}_processing`,
      ],
      reputationThreshold: 7000, // 只匹配信誉分70以上的工厂
      region: await this.getPreferredRegion(parsedDemand.consumerDID),
    });

    // 验证工厂AGENT身份
    const verifiedFactories = await Promise.all(
      matchedFactories.map(async factory => {
        const factoryAgent = await agentIdentityService.verifyAgent(factory.did);
        return { ...factory, agent: factoryAgent };
      })
    ).then(results => results.filter(f => f.agent !== null));

    // ========== Stage 4: 智能谈判 ==========
    const negotiationResults = await this.smartNegotiator.negotiate({
      consumerDID: parsedDemand.consumerDID,
      factoryDIDs: verifiedFactories.map(f => f.did),
      requirements: parsedDemand.inferredNeeds,
      constraints: {
        maxBudget: parsedDemand.inferredNeeds.budgetRange[1],
        deadline: parsedDemand.inferredNeeds.timeline,
        qualityThreshold: 85,
      },
    });

    // AGENT自主谈判，选择最优报价
    const bestOffer = negotiationResults.offers
      .filter(o => o.meetsRequirements)
      .sort((a, b) => b.score - a.score)[0];

    // ========== Stage 5: X402支付设置 ==========
    const escrowAddress = await x402PaymentService.createEscrow(
      parsedDemand.consumerDID,
      bestOffer.factoryDID,
      BigInt(bestOffer.price * 1e6), // USDC单位
      {
        id: `order_${Date.now()}`,
        milestones: [
          { percent: 30, description: '设计确认', trigger: 'design_approved' },
          { percent: 40, description: '生产完成', trigger: 'production_done' },
          { percent: 30, description: '交付验收', trigger: 'delivery_confirmed' },
        ],
        deadline: Date.now() + 30 * 24 * 60 * 60 * 1000,
      }
    );

    // ========== Stage 6: 生成智能合约订单 ==========
    const orderContract = await this.deployOrderContract({
      consumerDID: parsedDemand.consumerDID,
      factoryDID: bestOffer.factoryDID,
      productSpec: bestOffer.specifications,
      price: bestOffer.price,
      escrowAddress,
      milestones: bestOffer.milestones,
    });

    // ========== Stage 7: 双方AGENT签名确认 ==========
    const consumerSignature = await this.signByAgent(
      parsedDemand.consumerDID,
      orderContract.hash
    );

    const factorySignature = await this.signByAgent(
      bestOffer.factoryDID,
      orderContract.hash
    );

    // 上链存证
    const confirmedOrder = await this.confirmOrderOnChain({
      ...orderContract,
      consumerSignature,
      factorySignature,
    });

    // ========== Stage 8: 触发生产 ==========
    await this.triggerProduction(confirmedOrder);

    return {
      orderId: confirmedOrder.id,
      consumerDID: parsedDemand.consumerDID,
      factoryDID: bestOffer.factoryDID,
      status: 'confirmed',
      escrowAddress,
      milestones: bestOffer.milestones,
      estimatedDelivery: bestOffer.estimatedDelivery,
    };
  }

  /**
   * AGENT自动签名
   */
  private async signByAgent(did: string, dataHash: string): Promise<string> {
    // 查询AGENT的授权私钥（存储在硬件安全模块或MPC网络中）
    const agentKey = await this.keyManagementService.getAgentKey(did);

    // 使用AGENT私钥签名
    const signature = await ethers.signMessage(
      ethers.getBytes(dataHash),
      agentKey
    );

    return signature;
  }
}
```

## 营销工作台前端组件

```typescript
// frontend/src/features/console/marketing/components/SupplyDemandMatching.tsx

import React, { useState, useEffect } from 'react';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Brain,
  Factory,
  Wallet,
  CheckCircle,
  Activity,
  TrendingUp,
  Shield,
  Zap,
} from 'lucide-react';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';

interface DemandSignal {
  id: string;
  source: string;
  category: string;
  confidence: number;
  timestamp: number;
  status: 'new' | 'matching' | 'negotiating' | 'confirmed';
}

interface FactoryMatch {
  did: string;
  name: string;
  reputationScore: number;
  capabilities: string[];
  capacity: number;
  location: string;
  matchScore: number;
}

export function SupplyDemandMatchingPanel() {
  const [activeTab, setActiveTab] = useState('demands');
  const [demandSignals, setDemandSignals] = useState<DemandSignal[]>([]);
  const [factoryMatches, setFactoryMatches] = useState<FactoryMatch[]>([]);
  const [federatedStats, setFederatedStats] = useState({
    activeDevices: 0,
    privacyPreserved: true,
    globalModelVersion: '',
  });

  // 联邦学习统计
  useEffect(() => {
    fetchFederatedStats();
  }, []);

  return (
    <div className="space-y-6">
      {/* 联邦学习状态卡片 */}
      <div className="grid grid-cols-4 gap-4">
        <Card className="bg-gradient-to-br from-purple-900/50 to-blue-900/50 border-purple-500/30">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">联邦设备</p>
                <p className="text-2xl font-bold text-white">
                  {federatedStats.activeDevices.toLocaleString()}
                </p>
              </div>
              <Brain className="w-8 h-8 text-purple-400" />
            </div>
            <p className="text-xs text-slate-500 mt-2">
              原始数据永不离开设备
            </p>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-green-900/50 to-emerald-900/50 border-green-500/30">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">活跃工厂</p>
                <p className="text-2xl font-bold text-white">156</p>
              </div>
              <Factory className="w-8 h-8 text-green-400" />
            </div>
            <p className="text-xs text-slate-500 mt-2">
              ERC 8004身份验证通过
            </p>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-blue-900/50 to-cyan-900/50 border-blue-500/30">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">今日撮合</p>
                <p className="text-2xl font-bold text-white">1,284</p>
              </div>
              <Zap className="w-8 h-8 text-blue-400" />
            </div>
            <p className="text-xs text-slate-500 mt-2">
              X402自动结算
            </p>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-amber-900/50 to-orange-900/50 border-amber-500/30">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">交易总额</p>
                <p className="text-2xl font-bold text-white">$2.4M</p>
              </div>
              <Wallet className="w-8 h-8 text-amber-400" />
            </div>
            <p className="text-xs text-slate-500 mt-2">
              USDC/USDT/AIT
            </p>
          </CardContent>
        </Card>
      </div>

      {/* 主内容区 */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="bg-slate-800/50">
          <TabsTrigger value="demands">
            <Activity className="w-4 h-4 mr-2" />
            实时需求流
            <Badge variant="secondary" className="ml-2 bg-red-500/20 text-red-400">
              Live
            </Badge>
          </TabsTrigger>
          <TabsTrigger value="matching">
            <Brain className="w-4 h-4 mr-2" />
            智能匹配中
          </TabsTrigger>
          <TabsTrigger value="factories">
            <Factory className="w-4 h-4 mr-2" />
            工厂产能
          </TabsTrigger>
          <TabsTrigger value="payments">
            <Wallet className="w-4 h-4 mr-2" />
            X402支付流
          </TabsTrigger>
        </TabsList>

        <TabsContent value="demands" className="space-y-4">
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <CardTitle className="flex items-center text-slate-200">
                <Shield className="w-5 h-5 mr-2 text-green-400" />
                联邦学习需求感知
                <Badge className="ml-3 bg-green-500/20 text-green-400">
                  隐私保护已启用
                </Badge>
              </CardTitle>
              <CardDescription>
                从 {federatedStats.activeDevices.toLocaleString()} 台设备聚合的需求信号，原始数据永不离开设备
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {demandSignals.map((signal) => (
                  <DemandSignalCard key={signal.id} signal={signal} />
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="matching">
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <CardTitle className="text-slate-200">AGENT自主谈判中</CardTitle>
            </CardHeader>
            <CardContent>
              <MatchingProcessVisualization />
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="factories">
          <div className="grid grid-cols-2 gap-4">
            {factoryMatches.map((factory) => (
              <FactoryCard key={factory.did} factory={factory} />
            ))}
          </div>
        </TabsContent>

        <TabsContent value="payments">
          <X402PaymentStream />
        </TabsContent>
      </Tabs>
    </div>
  );
}

// 需求信号卡片
function DemandSignalCard({ signal }: { signal: DemandSignal }) {
  const statusColors = {
    new: 'bg-blue-500/20 text-blue-400',
    matching: 'bg-yellow-500/20 text-yellow-400',
    negotiating: 'bg-purple-500/20 text-purple-400',
    confirmed: 'bg-green-500/20 text-green-400',
  };

  return (
    <div className="flex items-center justify-between p-4 rounded-lg bg-slate-800/50 border border-slate-700">
      <div className="flex items-center gap-4">
        <div className="w-10 h-10 rounded-full bg-gradient-to-br from-purple-500/30 to-blue-500/30 flex items-center justify-center">
          <Brain className="w-5 h-5 text-purple-400" />
        </div>
        <div>
          <p className="font-medium text-slate-200">
            {signal.category} 需求信号
          </p>
          <p className="text-sm text-slate-500">
            来源: {signal.source} • 置信度: {(signal.confidence * 100).toFixed(1)}%
          </p>
        </div>
      </div>
      <div className="flex items-center gap-3">
        <Badge className={statusColors[signal.status]}>
          {signal.status === 'new' && '新需求'}
          {signal.status === 'matching' && '匹配中'}
          {signal.status === 'negotiating' && '谈判中'}
          {signal.status === 'confirmed' && '已确认'}
        </Badge>
        <Button size="sm" variant="outline">
          查看详情
        </Button>
      </div>
    </div>
  );
}

// 工厂卡片
function FactoryCard({ factory }: { factory: FactoryMatch }) {
  const reputationTier =
    factory.reputationScore >= 9000 ? 'legendary' :
    factory.reputationScore >= 8000 ? 'epic' :
    factory.reputationScore >= 7000 ? 'rare' : 'common';

  const tierColors = {
    legendary: 'from-yellow-500/30 to-amber-500/30 border-yellow-500/50',
    epic: 'from-purple-500/30 to-pink-500/30 border-purple-500/50',
    rare: 'from-blue-500/30 to-cyan-500/30 border-blue-500/50',
    common: 'from-slate-500/30 to-gray-500/30 border-slate-500/50',
  };

  return (
    <Card className={`bg-gradient-to-br ${tierColors[reputationTier]} border`}>
      <CardContent className="p-4">
        <div className="flex items-start justify-between">
          <div>
            <h4 className="font-semibold text-slate-200">{factory.name}</h4>
            <p className="text-sm text-slate-400">{factory.location}</p>
          </div>
          <Badge className="bg-slate-800 text-slate-300">
            {(factory.reputationScore / 100).toFixed(0)} 分
          </Badge>
        </div>

        <div className="mt-3 flex flex-wrap gap-2">
          {factory.capabilities.slice(0, 3).map((cap) => (
            <Badge key={cap} variant="outline" className="text-xs">
              {cap}
            </Badge>
          ))}
        </div>

        <div className="mt-4 flex items-center justify-between">
          <div className="text-sm text-slate-400">
            产能: <span className="text-slate-200">{factory.capacity}/月</span>
          </div>
          <div className="flex items-center gap-1">
            <TrendingUp className="w-4 h-4 text-green-400" />
            <span className="text-green-400">{factory.matchScore}%</span>
            <span className="text-slate-500">匹配度</span>
          </div>
        </div>

        <div className="mt-3 pt-3 border-t border-slate-700/50 flex items-center gap-2 text-xs text-slate-500">
          <CheckCircle className="w-3 h-3 text-green-400" />
          ERC 8004身份已验证
        </div>
      </CardContent>
    </Card>
  );
}

// X402支付流可视化
function X402PaymentStream() {
  const paymentData = [
    { time: '10:00', amount: 1200, type: 'escrow' },
    { time: '10:05', amount: 800, type: 'milestone' },
    { time: '10:10', amount: 1500, type: 'streaming' },
    { time: '10:15', amount: 600, type: 'escrow' },
    { time: '10:20', amount: 2000, type: 'milestone' },
  ];

  return (
    <Card className="bg-slate-900/50 border-slate-700">
      <CardHeader>
        <CardTitle className="text-slate-200 flex items-center">
          <Wallet className="w-5 h-5 mr-2 text-amber-400" />
          X402无感支付流
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="h-64">
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={paymentData}>
              <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
              <XAxis dataKey="time" stroke="#64748b" />
              <YAxis stroke="#64748b" />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#1e293b',
                  border: '1px solid #334155',
                }}
              />
              <Line
                type="monotone"
                dataKey="amount"
                stroke="#f59e0b"
                strokeWidth={2}
                dot={{ fill: '#f59e0b' }}
              />
            </LineChart>
          </ResponsiveContainer>
        </div>

        <div className="mt-4 grid grid-cols-3 gap-4 text-center">
          <div className="p-3 rounded-lg bg-slate-800/50">
            <p className="text-2xl font-bold text-amber-400">$45.2K</p>
            <p className="text-xs text-slate-500">预付款托管</p>
          </div>
          <div className="p-3 rounded-lg bg-slate-800/50">
            <p className="text-2xl font-bold text-blue-400">$28.6K</p>
            <p className="text-xs text-slate-500">里程碑支付</p>
          </div>
          <div className="p-3 rounded-lg bg-slate-800/50">
            <p className="text-2xl font-bold text-purple-400">$12.3K</p>
            <p className="text-xs text-slate-500">流式支付</p>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// 匹配过程可视化
function MatchingProcessVisualization() {
  return (
    <div className="space-y-4">
      {[
        { stage: '需求解析', status: 'completed', icon: Brain },
        { stage: '身份验证', status: 'completed', icon: Shield },
        { stage: '产能匹配', status: 'in_progress', icon: Factory },
        { stage: 'AGENT谈判', status: 'pending', icon: Activity },
        { stage: 'X402支付', status: 'pending', icon: Wallet },
      ].map((step, index) => (
        <div
          key={step.stage}
          className={`flex items-center gap-4 p-4 rounded-lg ${
            step.status === 'completed'
              ? 'bg-green-900/20 border border-green-500/30'
              : step.status === 'in_progress'
              ? 'bg-blue-900/20 border border-blue-500/30'
              : 'bg-slate-800/30 border border-slate-700'
          }`}
        >
          <div
            className={`w-10 h-10 rounded-full flex items-center justify-center ${
              step.status === 'completed'
                ? 'bg-green-500/30'
                : step.status === 'in_progress'
                ? 'bg-blue-500/30 animate-pulse'
                : 'bg-slate-700/30'
            }`}
          >
            <step.icon
              className={`w-5 h-5 ${
                step.status === 'completed'
                  ? 'text-green-400'
                  : step.status === 'in_progress'
                  ? 'text-blue-400'
                  : 'text-slate-500'
              }`}
            />
          </div>
          <div className="flex-1">
            <p
              className={`font-medium ${
                step.status === 'pending' ? 'text-slate-500' : 'text-slate-200'
              }`}
            >
              {step.stage}
            </p>
            <p className="text-sm text-slate-500">
              {step.status === 'completed'
                ? '已完成'
                : step.status === 'in_progress'
                ? '进行中...'
                : '等待中'}
            </p>
          </div>
          {step.status === 'completed' && (
            <CheckCircle className="w-5 h-5 text-green-400" />
          )}
        </div>
      ))}
    </div>
  );
}
```

## 系统优势总结

1. **隐私保护**: 联邦学习确保原始数据永不离开用户设备，仅上传模型梯度
2. **身份可信**: ERC 8004协议为每个AGENT提供链上可验证身份和信誉
3. **支付无感**: X402协议实现自动结算，支持托管、里程碑、流式多种模式
4. **AGENT自主**: 供需双方AGENT可自主谈判、签约、执行，减少人工干预
5. **生态闭环**: 开发者可发布AGENT、创建项目、招募人才、融资对接

## 担保交易机制

### 核心原则：先质押，后释放

平台采用**担保交易**模式，确保用户权益：

```
用户付款 → 资金质押(锁定) → 工厂生产 → 物流运输 → 用户收货/评价 → 资金释放 → 可转提
                ↑                                                      ↓
                └────────── 任意环节出问题可申诉退款 ─────────────────────┘
```

### 交易状态流转

| 状态 | 说明 | 资金状态 |
|------|------|----------|
| 待付款 | 订单已创建，等待付款 | - |
| 已质押 | 用户付款，资金锁定在智能合约 | 质押中，不可提取 |
| 生产中 | 工厂确认订单，开始生产 | 质押中 |
| 已发货 | 工厂发货，提供物流单号 | 质押中 |
| 已送达 | 货物送达，等待用户确认 | 质押中 |
| 已完成 | 用户确认收货并评价 | **已释放，可提取** |
| 申诉中 | 发生争议，平台介入仲裁 | 冻结中 |
| 已退款 | 仲裁结果为用户胜诉 | 已退款给用户 |

### 资金释放条件

**必须满足以下任一条件才能释放资金：**

1. **用户确认收货** + 评价（1-5星）
2. **自动确认**：送达后7天用户未操作，自动释放
3. **申诉胜诉**：仲裁裁定工厂胜诉，释放资金给工厂

**用户权益保障：**

- 确认收货前资金始终处于质押状态
- 生产/发货/收货任何环节出问题可申诉
- 申诉期间资金冻结，等待仲裁结果
- 支持部分退款（仲裁裁定）

### 工厂资金视图

```
质押资金 → 工厂生产 → 用户确认 → 7天申诉期 → 资金释放 → 工厂账户 → 可提现
   ↑                                              ↑
   └────────── 申诉期冻结保护用户权益 ────────────┘
```

### 智能合约关键函数

```solidity
// 用户付款 - 资金进入质押状态
function stakePayment(orderId, amount) {
    require(order.state == PENDING_PAYMENT);
    escrow.lock(amount);  // 资金锁定
    order.state = STAKED;
}

// 用户确认收货 - 触发资金释放
function confirmReceipt(orderId, rating) {
    require(msg.sender == order.consumer);
    require(order.state == DELIVERED);
    
    order.state = COMPLETED;
    order.rating = rating;
    
    // 关键：释放资金到工厂可提取账户
    escrow.release(order.factory, order.amount);
    order.stakeStatus.canWithdraw = true;
}

// 申诉订单
function disputeOrder(orderId, reason, evidence) {
    require(order.state == PRODUCING || order.state == SHIPPED || order.state == DELIVERED);
    order.state = DISPUTE;
    order.disputeReason = reason;
    // 资金保持锁定，等待仲裁
}

// 仲裁解决
function resolveDispute(orderId, winner, refundAmount) {
    require(isArbitrator(msg.sender));
    
    if (winner == consumer) {
        // 退款给用户
        escrow.transfer(consumer, refundAmount);
        // 剩余给工厂
        escrow.transfer(factory, order.amount - refundAmount);
    } else {
        // 全部给工厂
        escrow.transfer(factory, order.amount);
    }
}
```

### 用户资金面板

用户可以看到三类资金：

1. **可提取余额** - 已完成交易的释放资金，可随时提现
2. **质押中余额** - 正在进行中的交易资金，需等待确认收货
3. **待释放余额** - 已确认收货，链上确认中的资金

**详细设计请参考**: [担保交易机制设计](./ESCROW_TRANSACTION_DESIGN.md)
