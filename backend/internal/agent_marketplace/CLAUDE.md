# Agent Marketplace - Agent市场

> 版本: v1.0 | 更新: 2026-03-28

## 模块定位

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        Agent市场核心定位                                    │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  独立Tab: Agent市场                                                     │
│                                                                          │
│  【分类】                                                              │
│  • 开发类 (Coding Agent, Code Review)                                 │
│  • 金融类 (Quant Agent, Trading Bot)                                  │
│  • 电商类 (Shop Agent, 客服 Agent)                                     │
│  • 视频类 (Video Agent, Subtitle Agent)                               │
│  • 营销类 (Marketing Agent, SEO Agent)                                │
│                                                                          │
│  【计费模式】                                                         │
│  • 免费 (引流型)                                                       │
│  • 订阅制 (月/年)                                                     │
│  • 按次收费                                                            │
│  • Freemium (免费+增值)                                                │
│                                                                          │
│  【内部服务】⭐                                                       │
│  Agent本身可能免费，但内部商品收费                                      │
│  例如: 电商Agent = 免费店铺，但商品收费                                  │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 目录结构

```
backend/internal/agent_marketplace/
├── module.go                    # 模块初始化
├── CLAUDE.md                   # 本文档
│
├── api/                        # HTTP接口
│   ├── handler.go              # 核心处理
│   ├── routes.go               # 路由注册
│   └── types.go                # API类型
│
├── domain/                     # 领域模型
│   ├── agent.go                # Agent定义
│   ├── pricing.go              # 计费模型
│   ├── subscription.go         # 订阅模型
│   └── service.go              # 内部服务模型
│
├── services/                   # 业务服务
│   ├── agent_service.go         # Agent管理
│   ├── subscription_service.go  # 订阅管理
│   ├── billing_service.go      # 计费服务
│   └── discovery_service.go    # 发现/搜索
│
├── repository/                 # 数据访问
│   ├── agent_repo.go           # Agent仓储
│   ├── subscription_repo.go    # 订阅仓储
│   └── service_repo.go         # 服务仓储
│
└── erc8004/                   # ERC8004钱包集成 ⭐
    ├── client.go               # 合约客户端
    └── wallet.go               # 钱包管理
```

## 核心数据模型

```go
// domain/agent.go
type Agent struct {
    ID            string      `json:"id"`
    Name          string      `json:"name"`
    Description   string      `json:"description"`
    Category      AgentCategory `json:"category"`
    PublisherID   string      `json:"publisher_id"`
    
    // ERC8004 钱包
    WalletAddress string      `json:"wallet_address"`
    
    // 计费配置
    PricingModel  PricingModel `json:"pricing_model"`
    
    // 内部服务
    Services      []AgentService `json:"services"`
    
    Status        string      `json:"status"`
    CreatedAt     time.Time   `json:"created_at"`
    UpdatedAt     time.Time   `json:"updated_at"`
}

type AgentCategory string

const (
    AgentCategoryDevelopment AgentCategory = "development"
    AgentCategoryFinance    AgentCategory = "finance"
    AgentCategoryEcommerce  AgentCategory = "ecommerce"
    AgentCategoryVideo      AgentCategory = "video"
    AgentCategoryMarketing   AgentCategory = "marketing"
)
```

## 多层计费模型

```go
// domain/pricing.go
type PricingModel struct {
    // Agent使用费 (Layer 1)
    AccessType    AccessType   `json:"access_type"`
    Price         int64        `json:"price"`
    Currency      string       `json:"currency"` // AIT/USD
    
    // 订阅配置
    Subscription  *SubscriptionConfig `json:"subscription,omitempty"`
    
    // Freemium配置
    FreeQuota     int          `json:"free_quota"`
}

type AccessType string

const (
    AccessTypeFree       AccessType = "free"        // 免费
    AccessTypeSubscription AccessType = "subscription" // 订阅
    AccessTypePerCall   AccessType = "per_call"    // 按次
    AccessTypeFreemium   AccessType = "freemium"    // 免费+增值
)

type SubscriptionConfig struct {
    MonthlyPrice  int64 `json:"monthly_price"`
    YearlyPrice   int64 `json:"yearly_price"`
    FreeDays      int   `json:"free_days"` // 试用
}

// 内部服务 (Agent内部可销售项)
type AgentService struct {
    ID            string   `json:"id"`
    AgentID       string   `json:"agent_id"`
    Name          string   `json:"name"`
    Description   string   `json:"description"`
    ServiceType   ServiceType `json:"service_type"` // product/api/content
    Price         int64    `json:"price"`
    PriceType     PriceType  `json:"price_type"` // per_use/monthly/one_time
}
```

## ERC8004集成

```go
// erc8004/client.go
type ERC8004Client struct {
    contractAddress string
    ethClient     *ethclient.Client
}

// RegisterAgent 发布Agent时注册钱包
func (c *ERC8004Client) RegisterAgent(agentID, publisherAddress string) (string, error) {
    // 调用合约: registerAgent(address agent, uint256 tier)
    tx, err := c.contract.RegisterAgent(agentID, publisherAddress, 1)
    if err != nil {
        return "", err
    }
    
    // 等待确认
    receipt, err := c.ethClient.TransactionReceipt(tx.Hash())
    if err != nil {
        return "", err
    }
    
    // 解析事件获取钱包地址
    walletAddress := parseWalletFromEvent(receipt.Logs[0])
    return walletAddress, nil
}

// ClaimRevenue 提取收益
func (c *ERC8004Client) ClaimRevenue(agentID string) (int64, error) {
    // 调用合约提取收益到钱包
    tx, err := c.contract.ClaimRevenue(agentID)
    if err != nil {
        return 0, err
    }
    
    // 获取收益金额(从事件)
    receipt, _ := c.ethClient.TransactionReceipt(tx.Hash())
    amount := parseAmountFromEvent(receipt.Logs[0])
    
    return amount, nil
}
```

## API接口

```yaml
# Agent管理
POST   /api/v1/agents                    # 发布Agent
GET    /api/v1/agents                    # 列表 (支持分类筛选)
GET    /api/v1/agents/:id              # 详情
PUT    /api/v1/agents/:id              # 更新
DELETE /api/v1/agents/:id             # 下架

# 分类
GET    /api/v1/agents/categories        # 分类列表

# Agent内部服务
POST   /api/v1/agents/:id/services     # 添加内部服务
GET    /api/v1/agents/:id/services    # 服务列表
PUT    /api/v1/agents/:id/services/:sid # 更新服务
DELETE /api/v1/agents/:id/services/:sid # 删除服务

# 购买/订阅
POST   /api/v1/agents/:id/subscribe    # 订阅
GET    /api/v1/agents/:id/subscription # 我的订阅
POST   /api/v1/agents/:id/call         # 调用(按次收费)

# Agent内部服务购买
POST   /api/v1/agents/:id/services/:sid/purchase # 购买内部服务

# 钱包/收益
GET    /api/v1/agents/:id/wallet       # Agent钱包余额
GET    /api/v1/agents/:id/earnings    # 收益记录
POST   /api/v1/agents/:id/wallet/claim # 提取收益
```

## 订单流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        完整订单流程                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【免费Agent】                                                          │
│  用户 → 调用Agent → 免费 → 无交易                                       │
│                                                                          │
│  【订阅Agent】                                                          │
│  用户 → 支付订阅费 → 90%到钱包 → 10%平台抽成                         │
│                                                                          │
│  【按次Agent】                                                          │
│  用户 → 支付调用费 → 90%到钱包 → 10%平台抽成                         │
│                                                                          │
│  【免费Agent + 内部收费商品】⭐                                        │
│  1. 用户进入Agent                                                       │
│  2. 看到内部服务(如商品)                                              │
│  3. 购买内部服务                                                       │
│  4. 金额 → 95%到钱包 → 5%平台服务费                                │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 收益分配

| 交易类型 | Agent钱包 | 平台抽成 |
|----------|-----------|----------|
| Agent订阅/按次 | 90% | 10% |
| 内部服务 | 95% | 5% |

## 数据库表

```sql
-- Agent表
CREATE TABLE agents (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,
    publisher_id UUID NOT NULL,
    wallet_address VARCHAR(255),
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
    service_type VARCHAR(50),
    price BIGINT DEFAULT 0,
    price_type VARCHAR(20),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_services_agent ON agent_services(agent_id);

-- 订阅表
CREATE TABLE agent_subscriptions (
    id UUID PRIMARY KEY,
    agent_id UUID NOT NULL,
    user_id UUID NOT NULL,
    plan_type VARCHAR(20),
    started_at TIMESTAMP,
    expires_at TIMESTAMP,
    status VARCHAR(20),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_subscriptions_user ON agent_subscriptions(user_id);
CREATE INDEX idx_agent_subscriptions_agent ON agent_subscriptions(agent_id);

-- 内部服务订单表
CREATE TABLE agent_service_orders (
    id UUID PRIMARY KEY,
    agent_id UUID NOT NULL,
    service_id UUID NOT NULL,
    buyer_id UUID NOT NULL,
    amount BIGINT NOT NULL,
    platform_fee BIGINT,
    status VARCHAR(20),
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_agent_service_orders_buyer ON agent_service_orders(buyer_id);
```

## 开发任务

- [ ] Agent CRUD API
- [ ] 分类浏览
- [ ] ERC8004钱包集成
- [ ] 订阅管理
- [ ] 按次计费
- [ ] 内部服务管理
- [ ] 内部服务订单
- [ ] 收益提取

## 相关模块

- [Agent Platform](./docs/AGENT_PLATFORM.md) - Agent底层能力
- [Marketplace](./backend/internal/marketplace/CLAUDE.md) - 交易基础设施
- [ERC8004合约](./contracts/sources/erc8004/) - 钱包协议
