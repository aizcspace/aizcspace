# GAAS Platform - 代币使用规范

## 双代币经济模型

GAAS Platform 使用双代币经济模型：**AIT（消费代币）** + **AIZC（治理代币）**

## AIT (消费代币)

### 用途
- AI API 调用支付
- 模型调用计费
- **用户共享 API 的销售收益**

### 使用场景

#### 1. API 销售收益
```
边缘主机用户共享 API → 云端用户调用 → 支付 AIT → 边缘主机用户获得 AIT
```

#### 2. 调用云端模型
```
边缘主机调用云端模型 → 支付 AIT → 云平台收取
```

#### 3. 云端调用边缘 API
```
云端用户调用边缘 API → 支付 AIT → 边缘主机用户获得 AIT
```

### 收益分配
- **API 销售**: 80% 卖家，20% 平台
- **模型调用**: 100% 模型提供者（可配置平台手续费）

## AIZC (治理代币)

### 用途
- 平台治理投票
- 质押挖矿
- 统一资源市场支付
- **联邦学习数据贡献奖励** ⭐

### 使用场景

#### 1. 联邦学习数据贡献
```
用户参与联邦学习 → 上传梯度 → 云平台评估贡献度 → 用户获得 AIZC
```

**奖励机制**：
- **基础奖励**: 参与联邦学习即可获得
- **质量奖励**: 高质量数据额外奖励
- **排行榜奖励**: Top 贡献者额外奖励

#### 2. 平台治理
```
持有 AIZC → 参与 DAO 投票 → 影响平台决策
```

#### 3. 质押挖矿
```
质押 AIZC → 获得质押收益 → 增加平台权益
```

#### 4. 资源市场支付
```
购买 Recipe/MCP/Skill → 支付 AIZC → 开发者获得收益
```

## 代币流转图

```
┌─────────────────────────────────────────────────────────────┐
│                    代币流转生态                              │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  用户 A (边缘主机)                                           │
│    ↓ 共享 API                                               │
│  云平台 API 市场                                             │
│    ↓ 其他用户调用                                           │
│  支付 AIT (HTTP 402)                                        │
│    ↓ 80% 收益                                               │
│  用户 A 获得 AIT ✅                                          │
│                                                              │
│  ─────────────────────────────────────────                  │
│                                                              │
│  用户 B (边缘主机)                                           │
│    ↓ 参与联邦学习                                           │
│  上传加密梯度                                                │
│    ↓ 云平台评估                                             │
│  计算贡献度                                                  │
│    ↓ 分配奖励                                               │
│  用户 B 获得 AIZC ✅                                         │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## HTTP 402 计费流程

### 1. 请求拦截
```http
GET /api/v1/models/gpt-4/call
Authorization: Bearer <token>
```

### 2. 返回 402
```http
HTTP/1.1 402 Payment Required
X-Payment-Amount: 0.001 AIT
X-Payment-Address: 0x...
X-Payment-Chain: aptos
```

### 3. 发起支付
```typescript
const tx = await aptosClient.transfer({
  to: paymentAddress,
  amount: paymentAmount,
  token: 'AIT'
});
await tx.wait();
```

### 4. 重试请求
```http
GET /api/v1/models/gpt-4/call
Authorization: Bearer <token>
X-Payment-Tx: 0x... (交易哈希)
```

### 5. 验证并放行
```
云平台验证交易 → 确认支付 → 放行请求 → 返回结果
```

## 智能合约自动结算

所有代币交易通过 Aptos 智能合约自动执行：

```move
// AIT 支付合约
public entry fun pay_for_api_call(
    sender: &signer,
    recipient: address,
    amount: u64,
    api_id: String
) {
    // 1. 扣除用户 AIT
    // 2. 80% 转给 API 提供者
    // 3. 20% 转给平台
    // 4. 记录交易
}

// AIZC 奖励合约
public entry fun reward_federated_learning(
    admin: &signer,
    user: address,
    contribution_score: u64
) {
    // 1. 计算奖励金额
    // 2. 从奖励池转账
    // 3. 记录贡献度
}
```

## 代币获取方式

### AIT
1. 购买（使用 USDT/USDC/APT）
2. 共享 API 获得收益
3. 提供算力挖矿

### AIZC
1. 购买（使用 USDT/USDC/APT）
2. 参与联邦学习获得奖励
3. 质押挖矿
4. 平台空投

## 代币提现

### 提现到 Aptos 钱包
```typescript
// 提现 AIT
await withdraw({
  token: 'AIT',
  amount: 100,
  to: userWalletAddress
});

// 提现 AIZC
await withdraw({
  token: 'AIZC',
  amount: 50,
  to: userWalletAddress
});
```

### 提现限制
- **最小提现额**: AIT 10, AIZC 5
- **提现手续费**: 1%
- **到账时间**: 链上确认后即时到账

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-02-12
**版本**: v1.0.0
