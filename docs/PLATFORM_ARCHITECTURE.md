# GAAS Platform - 智能商业平台架构

> 版本: v2.0 | 更新: 2026-03-28 | 状态: 🚧 开发中

---

## 🎯 平台愿景

```
┌─────────────────────────────────────────────────────────────────────────┐
│                                                                          │
│   GAAS Platform = 去中心化AI商业基础设施                                   │
│                                                                          │
│   让每一个有AI能力的用户都能成为"智能商家"                               │
│   让每一个有需求的用户都能通过AI找到最优解                               │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🏗️ 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              GAAS Platform                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌───────────────────────────────────────────────────────────────────────┐ │
│  │                         用户层 (User Layer)                           │ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                │ │
│  │  │ OpenClaw   │  │ Web/Mobile  │  │   API       │                │ │
│  │  │ 用户        │  │   用户       │  │   第三方    │                │ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘                │ │
│  └───────────────────────────────────────────────────────────────────────┘ │
│                                    ↓                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐ │
│  │                         统一API层 (API Gateway)                       │ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐│ │
│  │  │ 搜索API    │  │ 交易API    │  │ 营销API    │  │ 内容API    ││ │
│  │  │ (Matching) │  │(Marketplace)│  │(Marketing) │  │(AI生成)   ││ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘│ │
│  └───────────────────────────────────────────────────────────────────────┘ │
│                                    ↓                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐ │
│  │                        业务模块层 (Business Modules)                   │ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐│ │
│  │  │ E-commerce │  │ Marketplace │  │ Marketing   │  │   Matching   ││ │
│  │  │ Workbench  │  │             │  │ Workbench   │  │   Engine     ││ │
│  │  │ 电商工作台  │  │   资源市场   │  │  营销工作台  │  │   撮合引擎   ││ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘│ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐│ │
│  │  │   Agent    │  │    DEX      │  │  Governance │  │   Oracle     ││ │
│  │  │ Platform   │  │  去中心化   │  │   DAO治理   │  │   预言机    ││ │
│  │  │  Agent平台  │  │   交易所    │  │             │  │             ││ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘│ │
│  └───────────────────────────────────────────────────────────────────────┘ │
│                                    ↓                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐ │
│  │                        基础设施层 (Infrastructure)                    │ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐│ │
│  │  │ PostgreSQL │  │   Redis    │  │  pgvector   │  │    K8S     ││ │
│  │  │ + pgvector │  │  Cache     │  │  向量索引   │  │  容器编排   ││ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘│ │
│  └───────────────────────────────────────────────────────────────────────┘ │
│                                    ↓                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐ │
│  │                        区块链层 (Blockchain)                           │ │
│  │                                                                        │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐│ │
│  │  │ Aptos Chain │  │   AIZC     │  │    AIT     │  │   DEX      ││ │
│  │  │  本地链     │  │  治理代币   │  │   稳定币   │  │  流动性   ││ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘│ │
│  └───────────────────────────────────────────────────────────────────────┘ │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 🔄 核心数据流

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                            核心数据流                                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                      数据采集层 (Ingestion Layer)                       │  │
│  │                                                                      │  │
│  │   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐           │  │
│  │   │ Shopify │  │ Amazon  │  │ Shopee  │  │ TikTok   │  ...        │  │
│  │   └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘           │  │
│  │        │             │             │             │                   │  │
│  │        └─────────────┴─────────────┴─────────────┘                   │  │
│  │                          ↓                                              │  │
│  │                    ┌──────────┐                                        │  │
│  │                    │ Sync     │ ←── Webhook (实时)                    │  │
│  │                    │ Manager  │ ←── Cron (定时)                       │  │
│  │                    └────┬─────┘                                        │  │
│  └─────────────────────────┼────────────────────────────────────────────┘  │
│                              ↓                                                │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                      数据处理层 (Processing Layer)                      │  │
│  │                                                                      │  │
│  │   ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    │  │
│  │   │Normalizer│ →  │AI Enhancer│ → │Embedder │ →  │ Matcher  │    │  │
│  │   │ 标准化   │    │  AI增强   │    │ 向量化   │    │ 跨平台   │    │  │
│  │   └──────────┘    └──────────┘    └──────────┘    └──────────┘    │  │
│  └─────────────────────────┼────────────────────────────────────────────┘  │
│                              ↓                                                │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                      统一数据层 (Unified Data Layer)                  │  │
│  │                                                                      │  │
│  │   ┌────────────────────────────────────────────────────────────┐    │  │
│  │   │              PostgreSQL + pgvector                          │    │  │
│  │   │                                                             │    │  │
│  │   │  • unified_products      (统一商品)                         │    │  │
│  │   │  • product_vectors      (向量索引)                         │    │  │
│  │   │  • unified_orders        (统一订单)                         │    │  │
│  │   │  • user_profiles        (用户画像)                         │    │  │
│  │   │  • shop_profiles        (店铺画像)                         │    │  │
│  │   │  • user_behaviors       (行为数据)                         │    │  │
│  │   │  • search_logs          (搜索日志)                         │    │  │
│  │   └────────────────────────────────────────────────────────────┘    │  │
│  └─────────────────────────┼────────────────────────────────────────────┘  │
│                              ↓                                                │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                      服务层 (Service Layer)                           │  │
│  │                                                                      │  │
│  │   ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    │  │
│  │   │Matching  │    │Marketplace│   │Marketing │    │  Agent   │    │  │
│  │   │ Engine   │    │   交易   │    │ Workbench│   │ Platform │    │  │
│  │   │ 撮合引擎 │    │   市场   │    │  营销   │    │  运营   │    │  │
│  │   └──────────┘    └──────────┘    └──────────┘    └──────────┘    │  │
│  └─────────────────────────┼────────────────────────────────────────────┘  │
│                              ↓                                                │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                      统一API层 (API Gateway)                        │  │
│  │                                                                      │  │
│  │   ┌──────────────────────────────────────────────────────────┐     │  │
│  │   │                   Matching Gateway                        │     │  │
│  │   │  • 自然语言理解 (LLM)                                      │     │  │
│  │   │  • 向量语义搜索 (pgvector)                                 │     │  │
│  │   │  • 智能推荐排序 (LLM Rerank)                               │     │  │
│  │   └──────────────────────────────────────────────────────────┘     │  │
│  │                              ↓                                        │  │
│  │   ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐   │  │
│  │   │OpenClaw │    │ Marketplace│   │  Admin   │    │  3rd     │   │  │
│  │   │ 用户搜索 │    │   站内   │    │  运营   │    │  Party   │   │  │
│  │   └──────────┘    └──────────┘    └──────────┘    └──────────┘   │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 🛒 电商工作台 (E-commerce Workbench)

> 多平台店铺运营中心 + AI Agent驱动

### 定位
```
┌─────────────────────────────────────────────────────────────────────────┐
│                        电商工作台定位                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  传统电商: 单一平台运营，手工管理                                        │
│                                                                          │
│  GAAS电商工作台:                                                         │
│  • 多个第三方平台 = 一个统一工作台                                       │
│  • 传统运营 + AI Agent自动化                                             │
│  • 商品 → 撮合引擎 → 智能分发                                           │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 目录结构

```
backend/internal/ecommerce-workbench/
├── module.go                    # 模块初始化
├── CLAUDE.md                    # 本文档
│
├── api/                        # HTTP接口
│   ├── handler.go              # 核心处理
│   ├── routes.go               # 路由注册
│   └── types.go                # API类型
│
├── shop/                       # 店铺管理
│   ├── storefront.go           # 店铺装修
│   ├── analytics.go            # 店铺分析
│   └── settings.go             # 店铺设置
│
├── product/                     # 商品管理
│   ├── service.go              # 商品服务
│   ├── variant.go              # SKU变体
│   ├── category.go             # 分类管理
│   └── pricing.go              # 定价策略
│
├── order/                      # 订单处理
│   ├── service.go              # 订单服务
│   ├── fulfillment.go          # 发货管理
│   └── refund.go               # 退款处理
│
├── inventory/                  # 库存管理
│   ├── service.go              # 库存服务
│   ├── alert.go                # 预警提醒
│   └── sync.go                 # 跨平台同步
│
├── review/                     # 评价管理
│   ├── service.go              # 评价服务
│   └── response.go             # AI自动回复
│
├── integration/                # 第三方平台集成 ⭐⭐⭐
│   ├── connector.go            # 连接器基类
│   ├── factory.go              # 连接器工厂
│   ├── shopify/                # Shopify
│   │   ├── api.go              # API客户端
│   │   ├── mapper.go           # 数据映射
│   │   └── webhooks.go         # Webhook处理
│   ├── amazon/                  # Amazon Seller
│   │   ├── api.go
│   │   ├── mapper.go
│   │   └── webhooks.go
│   ├── shopee/                 # Shopee
│   ├── tiktok/                 # TikTok Shop
│   └── taobao/                 # 淘宝/天猫
│
├── sync/                        # 同步引擎 ⭐⭐⭐
│   ├── scheduler.go            # 同步调度器
│   ├── product_sync.go         # 商品同步
│   ├── order_sync.go           # 订单同步
│   ├── inventory_sync.go       # 库存同步
│   └── webhook_handler.go       # Webhook处理
│
├── unified/                     # 统一数据层 ⭐⭐⭐
│   ├── unified_product.go      # 统一商品模型
│   ├── unified_order.go         # 统一订单模型
│   ├── unified_inventory.go    # 统一库存模型
│   └── unified_customer.go     # 统一客户模型
│
├── agent/                       # AI Agent ⭐⭐⭐
│   ├── product_agent.go        # 商品运营Agent
│   ├── order_agent.go          # 订单Agent
│   ├── customer_agent.go        # 客服Agent
│   └── insights_agent.go       # 数据洞察Agent
│
└── matching/                    # 对接撮合引擎
    ├── product_index.go         # 提交商品索引
    └── recommendation.go        # 推荐服务
```

### 核心流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    商品从导入到上架的完整流程                               │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【Step 1: 第三方平台连接】                                             │
│  用户授权 → 获取API凭证 → 建立连接                                    │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 2: 数据采集】                                                   │
│  • Pull模式: Cron定时拉取 (商品/库存/评价)                              │
│  • Push模式: Webhook实时推送 (新订单/支付/退款)                         │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 3: 标准化处理】                                                 │
│  原始数据 → 统一字段映射 → UnifiedProduct                             │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 4: AI增强处理】⭐                                               │
│  • 生成商品摘要 (一句话描述)                                           │
│  • 提取关键词 (搜索标签)                                               │
│  • 生成营销文案 (推广素材)                                             │
│  • 识别目标用户 (人群定向)                                             │
│  • 生成向量 (语义搜索用)                                               │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 5: 跨平台关联】                                                 │
│  同款商品聚合 → 替代品/互补品推荐                                     │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 6: 提交索引】                                                   │
│  → Matching Engine → 向量索引 + 全文索引                              │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Step 7: 上架完成】                                                   │
│  商品可被搜索 → 用户可发现 → 撮合成交                                 │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🔍 撮合引擎 (Matching Engine)

> 智能需求响应层 = 需求匹配 + 供给推荐 + 营销触发

### 定位
```
┌─────────────────────────────────────────────────────────────────────────┐
│                        撮合引擎定位                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  以前: 人找商品 (搜索/广告)                                             │
│                                                                          │
│  现在: 商品主动找人 (智能撮合 + AI推荐)                                 │
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    Hybrid技术方案                                 │   │
│  │                                                                  │   │
│  │  Tier 1: 向量检索 (pgvector + HNSW)                             │   │
│  │  • 毫秒级召回Top100                                             │   │
│  │  • 语义理解，不只是关键词                                        │   │
│  │                                                                  │   │
│  │  Tier 2: LLM精排 (GPT-4o-mini/Claude-haiku)                    │   │
│  │  • 意图理解                                                      │   │
│  │  • 商品-需求匹配打分                                             │   │
│  │  • 生成推荐理由                                                 │   │
│  │                                                                  │   │
│  │  Tier 3: 业务规则                                               │   │
│  │  • 资质过滤                                                     │   │
│  │  • 平台抽成优先级                                               │   │
│  │                                                                  │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  成本: ~$360/月 (自托管pgvector)                                       │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 目录结构

```
backend/internal/matching/
├── module.go                    # 模块初始化
├── CLAUDE.md                    # 本文档
│
├── engine/                      # 撮合引擎核心
│   ├── engine.go               # 主引擎
│   ├── ranker.go               # 排序服务
│   └── selector.go             # 结果选择
│
├── vector/                      # 向量检索 ⭐
│   ├── indexer.go              # 商品索引
│   ├── searcher.go             # 向量搜索
│   ├── embedder.go             # Embedding生成
│   └── postgres.go              # pgvector实现
│
├── intent/                      # 意图理解 ⭐
│   ├── classifier.go           # 意图分类
│   ├── extractor.go            # 实体提取
│   └── parser.go               # 查询解析
│
├── profile/                     # 画像服务
│   ├── user_profile.go         # 用户画像
│   ├── product_profile.go      # 商品画像
│   └── shop_profile.go        # 店铺画像
│
├── trigger/                     # 营销触发 ⭐
│   ├── new_product.go         # 新品触发
│   ├── hot_product.go         # 爆品触发
│   └── campaign.go             # 活动触发
│
├── ranking/                     # 排序服务
│   ├── relevance.go            # 相关性打分
│   ├── quality.go              # 质量打分
│   ├── popularity.go           # 热度打分
│   └── hybrid.go               # 混合排序
│
├── api/                         # API接口
│   ├── handler.go              # HTTP处理
│   ├── routes.go               # 路由
│   └── types.go                # API类型
│
└── repository/                  # 数据访问
    ├── product_index.go         # 商品索引库
    ├── user_behavior.go         # 用户行为库
    └── cache.go                 # 缓存
```

### 搜索流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    OpenClaw用户搜索全流程                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【用户输入】                                                           │
│  "找一款适合跨境电商的AI客服工具"                                       │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 1: 快速召回】                                                   │
│  • 意图分类: recommend                                                 │
│  • 实体提取: {category: "AI客服", use_case: "跨境电商"}              │
│  • Query → embedding → pgvector → Top100候选                          │
│  • 延迟: <10ms                                                         │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 2: LLM精排】                                                   │
│  • GPT-4o-mini/Claude-haiku                                            │
│  • 候选商品逐一匹配                                                     │
│  • 生成匹配理由                                                         │
│  • 候选: 100 → 20                                                     │
│  • 延迟: 200-500ms                                                    │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 3: 业务规则】                                                   │
│  • 去除资质不全/违规商品                                               │
│  • 平台抽成优先级                                                      │
│  • 最终排序: 20 → Top10                                              │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【返回结果】                                                           │
│  [{                                                                     │
│    product: {name, price, rating, ...},                                │
│    score: 0.95,                                                        │
│    reason: "专为跨境电商设计，支持多语言..."                          │
│  }]                                                                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📣 营销工作台 (Marketing Workbench)

> 全方位AI营销解决方案 = 内容创作 + 社交发布 + 广告投放

### 定位
```
┌─────────────────────────────────────────────────────────────────────────┐
│                        营销工作台定位                                     │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【核心能力】                                                            │
│  • AI驱动的内容创作 (文案/海报/视频)                                   │
│  • 多平台社交媒体管理 (Twitter/Discord/Telegram)                       │
│  • 广告投放和ROI分析                                                  │
│  • 自动化营销工作流                                                    │
│                                                                          │
│  【差异化】                                                             │
│  营销工作台 + 电商工作台 = 商品自动推广                                 │
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │  新品上架                                                         │   │
│  │       ↓                                                           │   │
│  │  AI生成营销内容                                                  │   │
│  │       ↓                                                           │   │
│  │  多平台自动发布                                                  │   │
│  │       ↓                                                           │   │
│  │  数据回收 + ROI分析                                              │   │
│  │       ↓                                                           │   │
│  │  优化调整 (A/B测试)                                              │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 目录结构

```
backend/internal/marketing/
├── module.go                    # 模块初始化
├── CLAUDE.md                    # 本文档
│
├── api/                         # HTTP接口
│   ├── handler.go              # 核心处理
│   ├── routes.go               # 路由注册
│   └── types.go                # API类型
│
├── content/                     # 内容创作 ⭐
│   ├── generator.go            # AI内容生成器
│   ├── copywriter.go           # 文案生成
│   ├── poster.go               # 海报生成
│   ├── video.go                # 短视频生成
│   └── template.go             # 模板管理
│
├── social/                      # 社交媒体 ⭐
│   ├── twitter.go              # Twitter集成
│   ├── discord.go              # Discord集成
│   ├── telegram.go             # Telegram集成
│   ├── scheduler.go           # 内容排期
│   └── analytics.go            # 社交数据分析
│
├── ads/                         # 广告投放
│   ├── google_ads.go           # Google Ads
│   ├── facebook_ads.go         # Facebook Ads
│   ├── twitter_ads.go           # Twitter Ads
│   ├── campaign.go             # 广告活动管理
│   └── roi.go                  # ROI分析
│
├── analytics/                   # 数据分析
│   ├── user_profile.go         # 用户画像
│   ├── funnel.go               # 转化漏斗
│   ├── cohort.go               # 群组分析
│   ├── attribution.go          # 归因分析
│   └── dashboard.go            # 数据看板
│
├── automation/                  # 自动化 ⭐
│   ├── workflow.go             # 营销工作流
│   ├── trigger.go              # 触发器
│   ├── action.go               # 自动化动作
│   └── ab_test.go              # A/B测试
│
└── crm/                         # 客户关系
    ├── contact.go              # 联系人管理
    ├── segment.go               # 用户分群
    ├── tag.go                  # 标签管理
    └── lifecycle.go            # 生命周期管理
```

### 与电商工作台的联动

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    营销 × 电商 联动流程                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【触发场景】                                                           │
│                                                                          │
│  场景1: 新品上架                                                        │
│  电商工作台商品上架 → 触发营销工作台                                 │
│       ↓                                                                 │
│  AI自动生成: 商品描述 → 推广文案 → 社媒帖子                            │
│       ↓                                                                 │
│  多平台发布: Twitter → Discord → Telegram                              │
│       ↓                                                                 │
│  追踪效果: 曝光/点击/转化                                              │
│                                                                          │
│  场景2: 爆品推广                                                        │
│  销售数据异常 → 识别爆品趋势 → 加大推广预算                            │
│       ↓                                                                 │
│  AI生成: "爆款限时优惠"专题                                            │
│       ↓                                                                 │
│  自动投放: Google Ads + Facebook Ads                                   │
│       ↓                                                                 │
│  实时监控: ROI实时看板                                                  │
│                                                                          │
│  场景3: 清仓促销                                                        │
│  库存预警 → 触发清仓工作流 → AI生成促销素材                           │
│       ↓                                                                 │
│  多渠道分发: 站内 + 社媒 + 广告                                         │
│       ↓                                                                 │
│  效果追踪: 库存消化率/ROI                                              │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📦 资源市场 (Marketplace)

> 5大市场交易闭环

### 市场类型

| 市场 | 资源类型 | 计费方式 |
|------|----------|----------|
| **AI模型** | LLM/VLM/Embedding | 按量/订阅 |
| **API市场** | MCP/Skill/Agent | 按量 |
| **MCP市场** | MCP Servers/Tools | 按量 |
| **Skill市场** | 工作流模板/Prompts | 买断/订阅 |
| **人才市场** | 自由职业者/服务 | 项目/小时 |

---

## 🧠 Agent平台 (Agent Platform)

> 基于DeerFlow的多Agent管理

### Agent类型

| Agent | 职责 | 触发 |
|-------|------|------|
| **客服** | FAQ/工单/转人工 | 用户咨询 |
| **审核** | 广告/内容/KYC | 提交审核 |
| **运维** | 监控/告警/扩容 | 系统事件 |
| **财务** | 对账/退款/结算 | 定时/事件 |
| **调度** | 路由/负载均衡 | 流量分发 |

---

## 🗄️ 统一数据模型

### 商品数据流

```go
// 原始层 (各平台不同)
ShopifyProduct { title, body_html, variants, images, ... }
AmazonProduct  { item_name, description, parent_asin, ... }
ShopeeProduct  { item_name, description, items, ... }

// 统一层 (相同结构)
UnifiedProduct {
    ID: UUID
    Name: string           // 标准化名称
    Description: string     // Markdown
    Category: string       // 统一分类
    Tags: []string          // AI提取
    Variants: []Variant
    Images: []Image
    
    // AI增强 ⭐
    Summary: string         // AI摘要
    Keywords: []string      // AI关键词
    MarketingCopy: string  // AI营销文案
    TargetUsers: []string  // 目标人群
    Embedding: []float32   // 向量 (1536维)
    
    // 来源追溯
    Sources: []ProductSource
    
    // 聚合
    AggregatedID: string   // 同款商品ID
    RelatedIDs: []string   // 相关商品ID
}
```

---

## 📡 统一API设计

### 搜索API

```yaml
# OpenClaw用户搜索
POST   /api/v1/openclaw/search
Request:
  query: "找AI客服工具跨境电商用"
  user_id: "uuid"
  session_id: "uuid"
Response:
  items:
    - product: {...}
      score: 0.95
      reason: "专为跨境电商设计..."
  total: 1000
  intent: {category: "AI客服", use_case: "跨境电商"}

# 站内搜索
GET    /api/v1/search/products
GET    /api/v1/search/shops
GET    /api/v1/search/recommend

# 分类浏览
GET    /api/v1/categories
GET    /api/v1/categories/:id/products
GET    /api/v1/products/:id
```

### 电商API

```yaml
# 第三方平台连接
POST   /api/v1/ecommerce/integrations/connect
DELETE /api/v1/ecommerce/integrations/:platform
POST   /api/v1/ecommerce/integrations/:platform/sync

# 商品管理
GET    /api/v1/ecommerce/products
POST   /api/v1/ecommerce/products/import
PUT    /api/v1/ecommerce/products/:id
POST   /api/v1/ecommerce/products/:id/index

# 订单管理
GET    /api/v1/ecommerce/orders
PUT    /api/v1/ecommerce/orders/:id/status

# AI能力
POST   /api/v1/ecommerce/ai/generate-desc
POST   /api/v1/ecommerce/ai/suggest-price
```

---

## 💰 代币经济

| 操作 | AIT消耗 |
|------|---------|
| 商品导入 (per item) | 0.001 AIT |
| AI生成描述 | 0.002 AIT |
| AI关键词提取 | 0.001 AIT |
| AI营销文案 | 0.003 AIT |
| 向量搜索 (per query) | 0.0001 AIT |
| LLM精排 (per request) | 0.001 AIT |

---

## ✅ 开发优先级

### Phase 1: 基础设施
- [ ] PostgreSQL + pgvector部署
- [ ] 统一数据模型
- [ ] 基础CRUD API

### Phase 2: 数据采集
- [ ] Shopify连接器
- [ ] 数据同步引擎
- [ ] Webhook处理

### Phase 3: AI增强
- [ ] Embedding服务
- [ ] AI增强流水线
- [ ] 跨平台关联

### Phase 4: 撮合引擎
- [ ] 向量索引
- [ ] 意图理解
- [ ] LLM精排

### Phase 5: 营销联动
- [ ] 营销工作台
- [ ] 自动化触发
- [ ] 效果追踪

---

## 📄 相关文档

- [电商工作台](./backend/internal/ecommerce-workbench/CLAUDE.md)
- [撮合引擎](./backend/internal/matching/CLAUDE.md)
- [营销工作台](./backend/internal/marketing/CLAUDE.md)
- [Marketplace](./backend/internal/marketplace/CLAUDE.md)
- [Agent Platform](./docs/AGENT_PLATFORM.md)

---

## 🛡️ 交易托管(Escrow)机制

> 用户确认收货前，商家货款处于质押状态

### 核心流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        交易托管流程                                          │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【Step 1: 用户下单付款】                                               │
│  用户 → 支付代币 → 平台托管                                            │
│       ↓                                                                 │
│  【Step 2: 商家发货】                                                 │
│  商家发货 → 等待用户确认                                               │
│       ↓                                                                 │
│  【Step 3: 代币进入质押状态】                                         │
│  商家钱包: 代币显示为"质押中" ← 不可提现/转账                      │
│       ↓                                                                 │
│  【Step 4: 用户确认收货】                                             │
│  用户确认收货/超时自动确认                                             │
│       ↓                                                                 │
│  【Step 5: 代币解除质押】                                             │
│  商家钱包: 质押代币 → 自由代币                                        │
│                                                                          │
│  【例外处理】                                                          │
│  • 用户申请退款 → 代币退回用户                                         │
│  • 争议仲裁 → DAO投票决定                                             │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 代币状态模型

```go
// 代币状态
type TokenStatus string

const (
    TokenStatusFrozen   TokenStatus = "frozen"   // 质押中 (不可用)
    TokenStatusAvailable TokenStatus = "available" // 自由 (可用)
    TokenStatusLocked   TokenStatus = "locked"   // 锁定 (争议中)
)

// 交易托管记录
type EscrowRecord struct {
    ID            string      `json:"id"`
    OrderID      string      `json:"order_id"`
    BuyerID      string      `json:"buyer_id"`
    SellerID     string      `json:"seller_id"`
    Amount       int64       `json:"amount"`        // 代币数量
    Token        string      `json:"token"`        // AIT/AIZC
    
    // 状态
    Status       string      `json:"status"`       // pending/frozen/released/refunded
    FrozenAt     *time.Time  `json:"frozen_at,omitempty"`
    ReleasedAt    *time.Time  `json:"released_at,omitempty"`
    
    // 超时设置
    ConfirmDeadline time.Time `json:"confirm_deadline"` // 14天后自动确认
}

// 商家钱包扩展
type SellerWallet struct {
    UserID        string            `json:"user_id"`
    AvailableBalance int64           `json:"available_balance"` // 自由代币
    FrozenBalance   int64           `json:"frozen_balance"`   // 质押代币
    LockedBalance   int64           `json:"locked_balance"`   // 锁定代币
    
    // 质押记录
    FrozenRecords   []EscrowRecord  `json:"frozen_records"` // 质押中的订单
}
```

### 数据库设计

```sql
-- 交易托管表
CREATE TABLE escrow_records (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL,
    buyer_id UUID NOT NULL,
    seller_id UUID NOT NULL,
    amount BIGINT NOT NULL,
    token VARCHAR(20) DEFAULT 'AIT',
    status VARCHAR(20) DEFAULT 'pending', -- pending/frozen/released/refunded/disputed
    frozen_at TIMESTAMP,
    released_at TIMESTAMP,
    confirm_deadline TIMESTAMP, -- 默认14天
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_escrow_order ON escrow_records(order_id);
CREATE INDEX idx_escrow_seller ON escrow_records(seller_id);
CREATE INDEX idx_escrow_status ON escrow_records(status);

-- 用户钱包表扩展
ALTER TABLE wallets ADD COLUMN frozen_balance BIGINT DEFAULT 0;
ALTER TABLE wallets ADD COLUMN locked_balance BIGINT DEFAULT 0;
```

### 关键逻辑

```go
// 1. 下单时冻结代币
func (s *EscrowService) FreezeForOrder(ctx context.Context, order *Order) error {
    // 从买家扣除代币
    err := s.walletService.Deduct(ctx, order.BuyerID, order.Amount, "pay")
    if err != nil {
        return err
    }
    
    // 创建托管记录
    escrow := &EscrowRecord{
        ID: uuid.New(),
        OrderID: order.ID,
        BuyerID: order.BuyerID,
        SellerID: order.SellerID,
        Amount: order.Amount,
        Token: "AIT",
        Status: "frozen",
        FrozenAt: time.Now(),
        ConfirmDeadline: time.Now().Add(14 * 24 * time.Hour), // 14天
    }
    
    // 增加卖家冻结余额
    err = s.walletService.IncreaseFrozen(ctx, order.SellerID, order.Amount)
    
    return s.repo.CreateEscrow(ctx, escrow)
}

// 2. 确认收货时解除质押
func (s *EscrowService) ReleaseForConfirm(ctx context.Context, orderID string) error {
    escrow, err := s.repo.GetByOrderID(ctx, orderID)
    if err != nil {
        return err
    }
    
    // 卖家余额调整: 冻结减少, 自由增加
    err = s.walletService.FreezeToAvailable(ctx, escrow.SellerID, escrow.Amount)
    if err != nil {
        return err
    }
    
    // 更新托管状态
    escrow.Status = "released"
    escrow.ReleasedAt = time.Now()
    return s.repo.UpdateEscrow(ctx, escrow)
}

// 3. 退款时返还用户
func (s *EscrowService) RefundForDispute(ctx context.Context, orderID string) error {
    escrow, err := s.repo.GetByOrderID(ctx, orderID)
    if err != nil {
        return err
    }
    
    // 减少卖家冻结余额
    err = s.walletService.DecreaseFrozen(ctx, escrow.SellerID, escrow.Amount)
    if err != nil {
        return err
    }
    
    // 代币返还买家
    err = s.walletService.Refund(ctx, escrow.BuyerID, escrow.Amount)
    if err != nil {
        return err
    }
    
    escrow.Status = "refunded"
    return s.repo.UpdateEscrow(ctx, escrow)
}

// 4. 超时自动确认 (定时任务)
func (s *EscrowService) AutoConfirmExpired(ctx context.Context) error {
    // 找出超时的托管记录
    expireds, err := s.repo.GetExpiredEscrows(ctx, time.Now())
    if err != nil {
        return err
    }
    
    for _, escrow := range expireds {
        s.ReleaseForConfirm(ctx, escrow.OrderID)
    }
    
    return nil
}
```

### 费率模型

| 阶段 | 商家收到 | 说明 |
|------|---------|------|
| 用户付款后 | 90% (冻结中) | 平台暂扣10% |
| 确认收货 | 90% (自由) | 解除质押 |
| 提现 | 90% - 提现手续费 | 最终到账 |

### 用户权益保障

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        消费者保护机制                                      │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【资金安全】                                                           │
│  • 付款后代币由平台托管                                                │
│  • 商家无法立即使用                                                    │
│                                                                          │
│  【14天确认期】                                                        │
│  • 超时自动确认 (防止商家一直等待)                                      │
│  • 用户可申请延期 (特殊情况下)                                         │
│                                                                          │
│  【退款保障】                                                          │
│  • 争议时可申请退款                                                    │
│  • DAO仲裁决定资金归属                                                 │
│                                                                          │
│  【商家约束】                                                          │
│  • 质押期间商家需提供好服务                                            │
│  • 否则面临退款风险                                                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🤖 Agent市场 (Agent Marketplace)

> 版本: v1.0 | 更新: 2026-03-28

### 市场定位

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        Agent市场架构                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    Agent市场 (独立Tab)                            │   │
│  │                                                              │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐│   │
│  │  │开发类  │ │金融类  │ │电商类  │ │视频类  │ │营销类  ││   │
│  │  │Agent   │ │Agent   │ │Agent   │ │Agent   │ │Agent   ││   │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘│   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                      │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    ERC8004 钱包协议层                              │   │
│  │                                                              │   │
│  │  Agent发布 → 获取钱包地址 → 收益自动归集                        │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### Agent分类

| 类别 | 说明 | 示例 |
|------|------|------|
| **开发类** | 代码生成/调试/测试 | Coding Agent, Code Review Agent |
| **金融类** | 量化策略/风控/分析 | Quant Agent, Trading Bot |
| **电商类** | 店铺运营/客服/推荐 | Shop Agent,客服 Agent |
| **视频类** | 剪辑/生成/字幕 | Video Agent, Subtitle Agent |
| **营销类** | 内容创作/投放/分析 | Marketing Agent, SEO Agent |

### 多层计费模型

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        多层计费模型                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【Layer 1: Agent使用费】                                              │
│  ├── 免费 (引流型)                                                     │
│  ├── 订阅制 (月/年)                                                   │
│  ├── 按次收费 (每次调用)                                               │
│  └── 免费+增值 (Freemium)                                              │
│                                                                          │
│  【Layer 2: Agent内部服务费】⭐                                       │
│  ├── 电商Agent: 商品销售                                              │
│  ├── 视频Agent: 视频制作                                              │
│  ├── 开发Agent: API调用                                               │
│  └── 这些费用归Agent发布者                                             │
│                                                                          │
│  【Layer 3: 平台抽成】                                                │
│  ├── Agent使用费: 10%                                                 │
│  └── 内部服务费: 5%                                                   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 数据模型

```go
// Agent定义
type Agent struct {
    ID            string      `json:"id"`
    Name          string      `json:"name"`
    Description   string      `json:"description"`
    Category      AgentCategory `json:"category"` // development/finance/ecommerce/video/marketing
    PublisherID   string      `json:"publisher_id"`
    
    // ERC8004 钱包
    WalletAddress string      `json:"wallet_address"` // 来自ERC8004
    
    // 计费模式
    PricingModel  PricingModel `json:"pricing_model"`
    
    // 内部服务配置
    InternalServices []Service `json:"internal_services"` // Agent内部的可销售服务
    
    Status        string      `json:"status"`
    CreatedAt     time.Time  `json:"created_at"`
}

type AgentCategory string

const (
    AgentCategoryDevelopment AgentCategory = "development"
    AgentCategoryFinance    AgentCategory = "finance"
    AgentCategoryEcommerce  AgentCategory = "ecommerce"
    AgentCategoryVideo      AgentCategory = "video"
    AgentCategoryMarketing   AgentCategory = "marketing"
)

type PricingModel struct {
    // Agent使用费 (Layer 1)
    AccessType    string  `json:"access_type"` // free/subscription/per_call/freemium
    Price        int64   `json:"price"`        // 价格(分)
    Currency     string  `json:"currency"`     // AIT/USD
    
    // 订阅配置
    Subscription *SubscriptionConfig `json:"subscription,omitempty"`
    
    // Freemium配置
    FreeQuota    int     `json:"free_quota"` // 免费调用次数
    
    // 内部服务费 (Layer 2)
    InternalServices []ServicePricing `json:"internal_services,omitempty"`
}

type SubscriptionConfig struct {
    MonthlyPrice  int64 `json:"monthly_price"`
    YearlyPrice   int64 `json:"yearly_price"`
    FreeDays      int   `json:"free_days"` // 试用天数
}

type ServicePricing struct {
    ServiceID   string `json:"service_id"`
    ServiceName string `json:"service_name"`
    Price      int64  `json:"price"`
    PriceType  string `json:"price_type"` // per_use/monthly/one_time
}

// 内部服务 (Agent内部可销售项)
type Service struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Type        string `json:"type"` // product/api/content/subscription
    DefaultPrice int64 `json:"default_price"`
}
```

### ERC8004集成

```go
// Agent发布时获取钱包
type ERC8004Client struct {
    contractAddress string
    ethClient      *ethclient.Client
}

// 发布Agent时调用ERC8004注册
func (c *ERC8004Client) RegisterAgent(agentID, publisherAddress string) (string, error) {
    // 调用合约的 registerAgent(address agent, uint256 tier) 
    // 返回该Agent专属的钱包地址
    txHash, err := c.contract.RegisterAgent(agentID, publisherAddress, 1)
    if err != nil {
        return "", err
    }
    
    // 从事件中获取分配的钱包地址
    receipt, err := c.ethClient.TransactionReceipt(txHash)
    walletAddress := parseWalletFromEvent(receipt)
    
    return walletAddress, nil
}

// 收益自动归集到钱包
func (c *ERC8004Client) ClaimRevenue(agentID string) error {
    // 调用合约提取收益
    _, err := c.contract.ClaimRevenue(agentID)
    return err
}
```

### 订单流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        完整订单流程                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【用户使用免费Agent】                                                 │
│  用户 → 调用Agent → 免费使用 → 无交易                                  │
│                                                                          │
│  【用户使用付费Agent】                                                 │
│  用户 → 支付订阅费 → 平台抽10% → 钱包收款                            │
│                                                                          │
│  【用户在免费Agent内购买商品】⭐                                        │
│  1. 用户在Agent内看到商品                                              │
│  2. 用户点击购买 → 创建订单                                            │
│  3. 订单金额: 直接给Agent钱包 (通过ERC8004)                           │
│  4. 平台后台记录，内部服务费5%从钱包余额扣除                           │
│                                                                          │
│  【示例: 电商Agent】                                                   │
│  Agent本身: 免费                                                       │
│  用户进入 → 看到店铺 → 购买商品                                       │
│  商品金额 → 直接进入Agent钱包 → 平台扣5%服务费                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### API设计

```yaml
# Agent管理
POST   /api/v1/agents                    # 发布Agent
GET    /api/v1/agents                    # 列表
GET    /api/v1/agents/:id              # 详情
PUT    /api/v1/agents/:id              # 更新
DELETE /api/v1/agents/:id             # 下架

# Agent分类
GET    /api/v1/agents/categories        # 分类列表

# Agent内部服务
POST   /api/v1/agents/:id/services     # 添加内部服务
GET    /api/v1/agents/:id/services    # 服务列表

# 购买/订阅
POST   /api/v1/agents/:id/subscribe    # 订阅
POST   /api/v1/agents/:id/call         # 调用(按次收费)
POST   /api/v1/agents/:id/services/:sid/purchase # 购买内部服务

# 钱包
GET    /api/v1/agents/:id/wallet       # Agent钱包余额
POST   /api/v1/agents/:id/wallet/claim # 提取收益
```

### 数据库设计

```sql
-- Agent表
CREATE TABLE agents (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL, -- development/finance/ecommerce/video/marketing
    publisher_id UUID NOT NULL,
    wallet_address VARCHAR(255), -- ERC8004分配的钱包
    pricing_model JSONB NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agents_category ON agents(category);
CREATE INDEX idx_agents_publisher ON agents(publisher_id);

-- Agent内部服务表
CREATE TABLE agent_services (
    id UUID PRIMARY KEY,
    agent_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    service_type VARCHAR(50), -- product/api/content/subscription
    default_price BIGINT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_services_agent ON agent_services(agent_id);

-- 订阅表
CREATE TABLE agent_subscriptions (
    id UUID PRIMARY KEY,
    agent_id UUID NOT NULL,
    user_id UUID NOT NULL,
    plan_type VARCHAR(20), -- monthly/yearly
    started_at TIMESTAMP,
    expires_at TIMESTAMP,
    status VARCHAR(20),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_subscriptions_user ON agent_subscriptions(user_id);
CREATE INDEX idx_agent_subscriptions_agent ON agent_subscriptions(agent_id);

-- Agent内部服务订单表
CREATE TABLE agent_service_orders (
    id UUID PRIMARY KEY,
    agent_id UUID NOT NULL,
    service_id UUID NOT NULL,
    buyer_id UUID NOT NULL,
    amount BIGINT NOT NULL,
    platform_fee BIGINT, -- 5%平台服务费
    status VARCHAR(20), -- pending/paid/refunded
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_service_orders_agent ON agent_service_orders(agent_id);
CREATE INDEX idx_agent_service_orders_buyer ON agent_service_orders(buyer_id);
```

### 收益分配

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        收益分配模型                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【Layer 1: Agent使用费】                                               │
│  总金额: 100%                                                          │
│  ├── Agent钱包: 90%                                                    │
│  └── 平台抽成: 10%                                                     │
│                                                                          │
│  【Layer 2: Agent内部服务费】⭐                                         │
│  总金额: 100%                                                          │
│  ├── Agent钱包: 95%                                                    │
│  └── 平台服务费: 5% (不上链，平台收取)                                 │
│                                                                          │
│  【示例计算】                                                          │
│  商品售价: 100 AIT                                                     │
│  平台收5%: 5 AIT (作为服务费)                                          │
│  Agent钱包收95%: 95 AIT                                                │
│                                                                          │
│  提现时再扣 Gas费                                                      │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 实施要点

| 场景 | 处理方式 |
|------|----------|
| 免费Agent | 无订阅费，直接进入市场列表 |
| 订阅Agent | 创建订阅关系，到期自动失效 |
| 按次Agent | 每次调用扣费，余额不足拒绝 |
| 免费+内部收费 | Agent免费，商品走独立订单 |
| ERC8004钱包 | 发布时注册，收益自动归集 |

### 与现有模块关系

```
Agent市场
    ├── Agent Platform (底层能力)
    ├── Marketplace (交易基础设施)
    ├── ERC8004 (钱包/收益)
    └── 电商工作台 (电商Agent来源)
```
