# Marketing Workbench - 营销工作台

> 版本: v2.0 | 更新: 2026-04-09 | 状态: 🔄 开发中

## 模块定位

营销工作台是GAAS Platform的核心功能模块，实现**AI驱动的C2M（Customer-to-Manufacturer）供需撮合平台**。

### 核心愿景

连接**分布式用户需求**与**AI智能工厂生产**，打造Web3原生的去中心化制造平台。

```
用户设备(OpenClaw) → 联邦学习聚合 → 智能匹配 → AGENT谈判 → X402支付 → 工厂生产
```

## 核心功能

### 1. 供需撮合中心 (Supply-Demand Matching)

**联邦学习需求感知**
- 从OpenClaw设备网络聚合需求信号
- 智能家居、穿戴设备、车载系统、工业IoT
- 原始数据永不离开设备，仅上传模型梯度
- 使用FedAvg算法聚合全局需求模型

**AI智能工厂网络**
- 6G+机器人工厂：精密制造、柔性生产
- 无人机编队：物流配送、农业植保
- 自动化产线：批量生产、质量检测
- 分布式3D打印：个性定制、快速原型

**智能匹配引擎**
- 需求解析器：联邦学习模型分析行为模式
- 产能匹配器：ERC 8004验证工厂身份
- 智能谈判官：AGENT自主谈判价格/交期/质量
- 订单确认器：生成智能合约，双方AGENT签名

### 2. 联邦学习系统

**架构组件**
```
aizc/federated/
├── client.py          # 设备端本地训练
├── aggregator.py      # 云端模型聚合
├── model.py           # 需求预测模型
└── privacy.py         # 差分隐私保护
```

**工作流程**
1. 设备本地训练个性化模型
2. 上传加密梯度到云端
3. FedAvg算法聚合全局模型
4. 分发更新后的模型到设备

**隐私保护机制**
- 本地差分隐私：添加噪声保护个体数据
- 安全聚合：使用MPC防止梯度泄露
- 模型压缩：减少通信开销

### 3. ERC 8004 AGENT身份系统

**AGENT类型**
- Consumer AGENT：个人用户设备代理
- Developer AGENT：开发者/创作者代理
- Factory AGENT：智能工厂代理
- Service AGENT：物流/金融/保险服务代理

**身份属性**
- DID (去中心化标识符)：did:gaas:0x...
- 技能凭证：可验证的能力证明
- 信誉评分：0-10000分，链上透明
- 交易历史：可验证的履约记录

**智能合约**
```move
module gaas::agent_registry {
    struct AgentIdentity has key, store {
        did: String,
        agent_type: u8,
        credentials: vector<Credential>,
        reputation_score: u64,
        transaction_count: u64,
    }
}
```

### 4. 担保交易机制

**核心原则：先质押，后释放**

平台采用**担保交易**模式，确保用户权益：

```
用户付款 → 资金质押(锁定) → 工厂生产 → 物流运输 → 用户收货/评价 → 资金释放 → 可转提
                ↑                                                      ↓
                └────────── 任意环节出问题可申诉退款 ─────────────────────┘
```

**资金状态**
- **质押中**：用户付款后资金锁定在智能合约，双方均无法动用
- **待释放**：用户确认收货，进入7天申诉期
- **可提取**：申诉期结束或仲裁完成，资金释放到工厂账户

**交易流程**
1. 用户下单并付款 → 资金进入质押状态
2. 工厂开始生产 → 资金保持质押
3. 工厂发货 → 资金保持质押
4. 用户收货 → 确认收货并评价
5. 7天申诉期 → 无争议则资金释放
6. 工厂提现 → 已释放资金可随时提取

**申诉机制**
- 生产/发货/收货任何环节可申诉
- 申诉期间资金冻结
- 平台DAO+AI仲裁
- 支持全额/部分退款

**智能合约**
```move
module gaas::escrow_transaction {
    struct TransactionOrder has key {
        state: u8,  // PENDING, STAKED, PRODUCING, SHIPPED, DELIVERED, COMPLETED
        escrow: Balance<GAAS_TOKEN>,  // 托管资金
        stake_status: StakeStatus,
    }
    
    // 用户确认收货后释放资金
    public fun confirm_receipt(order: &mut TransactionOrder, rating: u8) {
        order.state = COMPLETED;
        release_funds(order);  // 关键：只有确认后才释放
    }
}
```

**详细设计**: [担保交易机制设计](../../../../../docs/ESCROW_TRANSACTION_DESIGN.md)

## 技术架构

### 前端组件

```
marketing/
├── components/
│   ├── SupplyDemandMatching.tsx    # 供需撮合面板
│   ├── DemandSignalCard.tsx        # 需求信号卡片
│   ├── FactoryCard.tsx             # 工厂卡片
│   ├── NegotiationPanel.tsx        # 谈判面板
│   └── X402PaymentStream.tsx       # 支付流可视化
├── pages/
│   └── MarketingWorkbenchPage.tsx  # 工作台主页
├── services/
│   ├── federatedLearning.ts        # 联邦学习服务
│   ├── agentIdentity.ts            # AGENT身份服务
│   ├── supplyDemandMatching.ts     # 撮合引擎服务
│   └── x402Payment.ts              # X402支付服务
└── hooks/
    ├── useFederatedStats.ts        # 联邦学习统计
    ├── useAgentIdentity.ts         # AGENT身份
    └── useSupplyDemand.ts          # 供需匹配
```

### 后端服务

```
backend/internal/marketing/
├── matching/
│   ├── engine.go                   # 撮合引擎
│   ├── demand_parser.go            # 需求解析
│   ├── capacity_matcher.go         # 产能匹配
│   └── negotiator.go               # 谈判模块
├── federated/
│   ├── aggregator.go               # 模型聚合
│   ├── coordinator.go              # 协调器
│   └── privacy.go                  # 隐私保护
└── blockchain/
    ├── agent_registry.go           # AGENT注册表
    └── x402_handler.go             # X402处理器
```

### 智能合约

```
contracts/sources/
├── agent_registry.move             # AGENT身份注册
├── escrow.move                     # 资金托管
├── milestone_payment.move          # 里程碑支付
└── order_contract.move             # 订单合约
```

## 用户场景

### 场景1：C2M家具定制

1. **需求感知**：用户智能家居系统检测到客厅灯光偏好变化
2. **联邦学习**：本地模型推断用户可能需要新沙发
3. **AGENT匹配**：Consumer AGENT发布需求到撮合平台
4. **工厂筛选**：系统匹配3家信誉分>80的家具工厂
5. **自主谈判**：Factory AGENT提交报价、交期、设计
6. **智能选择**：Consumer AGENT评估选择最优报价
7. **X402支付**：30%设计确认 + 40%生产完成 + 30%交付验收
8. **生产执行**：机器人工厂接收订单，开始生产
9. **履约完成**：交付后双方AGENT评价，更新信誉分

### 场景2：工业备件采购

1. **需求预测**：车载系统预测某零件将在30天内需要更换
2. **早期匹配**：提前匹配供应商，锁定产能
3. **批量议价**：多个相似需求聚合，获得批发价
4. **质量溯源**：备件全程上链，可追溯生产批次

### 场景3：开发者发布AGENT

1. **创建AGENT**：开发者在平台注册Developer AGENT
2. **技能认证**：通过测试获得技能凭证
3. **发布服务**：将AGENT发布到技能市场
4. **接受任务**：Consumer AGENT雇佣Developer AGENT
5. **X402结算**：按任务完成情况自动支付AIT代币

## 数据流

```
┌─────────────────────────────────────────────────────────────────┐
│                         数据流向图                               │
└─────────────────────────────────────────────────────────────────┘

OpenClaw设备 → 本地特征提取 → 加密梯度 → 联邦聚合 → 需求预测
     │              │              │           │          │
     │              │              │           │          ▼
     │              │              │           │    ┌──────────┐
     │              │              │           │    │ 撮合引擎  │
     │              │              │           │    └────┬─────┘
     │              │              │           │         │
     │              │              │           ▼         ▼
     │              │              │    ┌──────────┐  ┌──────────┐
     │              │              └───►│ 全局模型  │  │ AGENT谈判 │
     │              │                   └──────────┘  └────┬─────┘
     │              │                                     │
     ▼              ▼                                     ▼
┌──────────┐  ┌──────────┐                        ┌──────────┐
│ 原始数据  │  │ 本地模型  │                        │ 智能合约  │
│ (不出设备)│  │ 个性化   │                        │ 订单确认  │
└──────────┘  └──────────┘                        └────┬─────┘
                                                       │
                                                       ▼
                                                ┌──────────┐
                                                │ X402支付  │
                                                │ 自动结算  │
                                                └──────────┘
```

## 关键指标

| 指标 | 目标值 | 说明 |
|------|--------|------|
| 活跃设备数 | 100K+ | 参与联邦学习的OpenClaw设备 |
| 认证工厂数 | 200+ | ERC 8004验证的AI工厂 |
| 日撮合量 | 5,000+ | 成功匹配的供需对 |
| 日交易额 | $5M+ | X402支付流水 |
| 匹配准确率 | >85% | 联邦学习需求预测准确率 |
| 平均履约率 | >95% | AGENT订单按时完成率 |

## 与AIZC集成

营销工作台通过AIZC实现：

1. **需求解析**：AIZC Agent分析联邦学习输出，提取结构化需求
2. **智能推荐**：使用AIZC RAG检索相似历史案例
3. **内容生成**：自动生成产品描述、营销文案
4. **代码辅助**：生成智能合约、数据分析脚本

## 参考文档

- [AI智能工厂集成架构](../../../../../docs/AI_FACTORY_INTEGRATION.md)
- [联邦学习供需撮合架构](../../../../../docs/FEDERATED_SUPPLY_DEMAND_ARCHITECTURE.md)
- [ERC 8004协议规范](../../../../../docs/ERC8004_SPEC.md)
- [X402支付协议](../../../../../docs/X402_SPEC.md)

## 开发计划

### 阶段1：基础架构 (已完成)
- [x] 供需撮合面板UI
- [x] 联邦学习概念集成
- [x] ERC 8004身份展示
- [x] X402支付流可视化

### 阶段2：功能实现 (进行中)
- [ ] 联邦学习客户端SDK
- [ ] AGENT身份注册合约
- [ ] X402支付网关
- [ ] 撮合引擎API

### 阶段3：生态扩展 (计划中)
- [ ] 多链支持（Aptos、Ethereum、Base）
- [ ] 开发者AGENT市场
- [ ] 跨境支付与物流
- [ ] DAO治理

**最后更新**: 2026-04-09
**版本**: v2.0.0
