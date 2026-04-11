# AI 模型市场模块 - AIT 代币与投资集成

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **LiteLLM**: `../../references/litellm/`
  - 核心文件: `litellm/router.py` - 模型路由
  - 核心文件: `litellm/proxy/proxy_server.py` - 代理服务器
  - 用途: 统一 LLM API 接口，智能路由和负载均衡

### 架构对比

**LiteLLM 架构**:
```
LiteLLM:
├── Router (路由器)
│   ├── Model Registry (模型注册)
│   ├── Load Balancer (负载均衡)
│   └── Fallback (故障转移)
├── Proxy Server (代理服务器)
└── Cost Tracking (成本追踪)
```

**GAAS 模型市场**:
```
GAAS Model Market:
├── 智能路由 - 参考 LiteLLM Router
│   ├── 优先级路由 (新增)
│   │   ├── 1. 用户自有模型 (免费)
│   │   ├── 2. 用户 API Key (免费)
│   │   ├── 3. 共享模型 (消费 AIT)
│   │   └── 4. 平台模型 (消费 AIT)
│   ├── 负载均衡
│   └── 故障转移
├── 双账户 AIT 系统 (新增)
│   ├── 消费账户 (充值、消费)
│   └── 收益账户 (模型收益、分红、投资)
└── 投资联动 (新增)
    └── 仅收益账户可投资
```

### 代码示例

参考 `litellm/router.py:120-200`:
```go
// 我们的智能路由实现
type ModelRouter struct {
    registry      *ModelRegistry
    loadBalancer  *LoadBalancer
    aitService    *AITService
}

// 路由请求到最优模型
func (r *ModelRouter) Route(ctx context.Context, req *ModelRequest) (*Model, error) {
    // 1. 优先级路由（扩展 LiteLLM）
    // 优先级 1: 用户自有模型
    if model := r.registry.GetUserOwnedModel(req.UserID, req.ModelName); model != nil {
        return model, nil
    }

    // 优先级 2: 用户 API Key
    if model := r.registry.GetUserAPIKeyModel(req.UserID, req.ModelName); model != nil {
        return model, nil
    }

    // 优先级 3: 检查 AIT 余额
    balance := r.aitService.GetSpendableBalance(req.UserID)
    if balance <= 0 {
        return nil, errors.New("insufficient AIT balance")
    }

    // 优先级 4: 共享模型（参考 LiteLLM 负载均衡）
    sharedModels := r.registry.GetSharedModels(req.ModelName)
    if len(sharedModels) > 0 {
        return r.loadBalancer.SelectBest(sharedModels), nil
    }

    // 优先级 5: 平台模型
    return r.registry.GetPlatformModel(req.ModelName)
}

// 计费（扩展 LiteLLM Cost Tracking）
func (r *ModelRouter) BillModelCall(ctx context.Context, req *BillingRequest) error {
    // 如果是自有模型，不计费
    if req.CallerID == req.OwnerID {
        return nil
    }

    // 计算费用
    cost := r.calculateCost(req)

    // 扣除调用者 AIT（消费账户优先）
    err := r.aitService.Spend(req.CallerID, cost, req.ModelID, req.OwnerID)
    if err != nil {
        return err
    }

    // 增加所有者收益（收益账户）
    ownerEarning := cost * 0.9  // 90% 给所有者
    platformFee := cost * 0.1   // 10% 平台费

    return r.aitService.AddModelEarning(req.OwnerID, ownerEarning, req.ModelID, req.CallerID)
}
```

### 核心创新

**相比 LiteLLM 的扩展**:
1. **优先级路由**: 优先使用用户自有资源，降低成本
2. **双账户 AIT**: 消费账户 vs 收益账户，隔离管理
3. **投资联动**: 收益账户可用于投资，形成经济闭环
4. **模型共享**: 用户可共享模型赚取收益
5. **智能定价**: 基于市场供需的动态定价

## 模块职责

AI 模型市场是 GAAS 平台的核心模块，负责：
1. 模型注册和管理（用户上传认证文件获取的模型 + 第三方 API 模型）
2. 智能模型路由（优先自有模型，后备他人共享模型）- **参考 LiteLLM Router**
3. **AIT 代币系统（消费 AIT vs 收益 AIT）**
4. 模型共享和定价
5. **与投资系统联动**

## 核心设计：AIT 双账户体系

```
┌─────────────────────────────────────────────────────────────┐
│                    AIT 双账户体系                            │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌─────────────────────┐    ┌─────────────────────┐        │
│  │    消费账户          │    │    收益账户          │        │
│  │  (Spending Balance) │    │  (Earnings Balance) │        │
│  ├─────────────────────┤    ├─────────────────────┤        │
│  │ 来源:               │    │ 来源:               │        │
│  │ • 充值 AIT          │    │ • 模型被调用收益    │        │
│  │ • 系统赠送          │    │ • 投资分红          │        │
│  │                     │    │                     │        │
│  │ 用途:               │    │ 用途:               │        │
│  │ • 调用他人模型      │    │ • 调用他人模型      │        │
│  │ • 购买服务          │    │ • 投资项目 ✓        │        │
│  │ • 投资项目 ✗        │    │ • 提现 (未来)       │        │
│  └─────────────────────┘    └─────────────────────┘        │
│                                                              │
│  总余额 = 消费账户 + 收益账户                                │
│  可投资 = 收益账户                                           │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
modelmarket/
├── registry/           # 模型注册中心
│   ├── registry.go    # 模型注册表
│   ├── source.go      # 模型来源管理
│   ├── capability.go  # 模型能力检测
│   └── sync.go        # 模型同步
├── router/             # 智能路由
│   ├── router.go      # 路由引擎
│   ├── strategy.go    # 路由策略
│   ├── fallback.go    # 后备路由
│   ├── loadbalancer.go # 负载均衡
│   └── health.go      # 健康检查
├── ait/                # AIT 代币系统 (双账户)
│   ├── account.go     # AIT 账户 (消费+收益)
│   ├── spending.go    # 消费账户操作
│   ├── earnings.go    # 收益账户操作
│   ├── transaction.go # AIT 交易
│   ├── billing.go     # 计费逻辑
│   └── settlement.go  # 结算系统
├── sharing/            # 模型共享
│   ├── share.go       # 共享管理
│   ├── permission.go  # 权限控制
│   └── quota.go       # 配额管理
└── pricing/            # 定价系统
    ├── pricing.go     # 定价策略
    ├── calculator.go  # 费用计算
    └── discount.go    # 折扣规则
```

## 核心数据结构

### 1. AIT 账户 (双账户)
```go
// AIT 账户
type AITAccount struct {
    ID              string    `json:"id"`
    UserID          string    `json:"user_id"`

    // === 消费账户 ===
    SpendingBalance float64   `json:"spending_balance"`  // 消费余额 (AIT)
    TotalRecharged  float64   `json:"total_recharged"`   // 累计充值 (AIT)
    TotalSpent      float64   `json:"total_spent"`       // 累计消费 (AIT)

    // === 收益账户 ===
    EarningsBalance float64   `json:"earnings_balance"`  // 收益余额 (AIT)
    TotalEarned     float64   `json:"total_earned"`      // 累计收益 (模型共享)
    TotalDividend   float64   `json:"total_dividend"`    // 累计分红 (投资)
    TotalInvested   float64   `json:"total_invested"`    // 累计投资 (AIT)

    // === 汇总 ===
    TotalBalance    float64   `json:"total_balance"`     // 总余额 (AIT)
    Frozen          float64   `json:"frozen"`            // 冻结金额 (AIT)

    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// 计算总余额
func (a *AITAccount) CalculateTotalBalance() float64 {
    return a.SpendingBalance + a.EarningsBalance - a.Frozen
}

// 获取可投资金额 (仅收益账户)
func (a *AITAccount) GetInvestableBalance() float64 {
    return a.EarningsBalance
}

// 获取可消费金额 (两个账户都可以)
func (a *AITAccount) GetSpendableBalance() float64 {
    return a.SpendingBalance + a.EarningsBalance - a.Frozen
}
```

### 2. 交易类型
```go
// 交易类型
type TransactionType string
const (
    // 消费账户相关
    TxTypeRecharge      TransactionType = "recharge"       // 充值 AIT
    TxTypeSpend         TransactionType = "spend"          // 消费 (调用模型)
    TxTypeRefund        TransactionType = "refund"         // 退款

    // 收益账户相关
    TxTypeModelEarning  TransactionType = "model_earning"  // 模型收益 (AIT)
    TxTypeDividend      TransactionType = "dividend"       // 投资分红 (AIT)
    TxTypeInvestment    TransactionType = "investment"     // 投资支出 (AIT)
    TxTypeWithdraw      TransactionType = "withdraw"       // 撤资返还 (AIT)
)

// 交易记录
type Transaction struct {
    ID            string          `json:"id"`
    UserID        string          `json:"user_id"`
    Type          TransactionType `json:"type"`
    Amount        float64         `json:"amount"`         // AIT 数量，正数增加，负数减少
    AccountType   string          `json:"account_type"`   // spending 或 earnings
    BalanceAfter  float64         `json:"balance_after"`  // 交易后余额 (AIT)
    Reason        string          `json:"reason"`
    RelatedID     string          `json:"related_id"`     // 关联的模型/项目 ID
    RelatedUserID string          `json:"related_user_id"` // 关联的用户 ID
    CreatedAt     time.Time       `json:"created_at"`
}
```

### 3. 模型共享收益
```go
// 共享配置
type ShareConfig struct {
    Enabled       bool           `json:"enabled"`
    Visibility    Visibility     `json:"visibility"`
    PricePerToken float64        `json:"price_per_token"` // 每 Token 的 AIT 价格
    PricePerCall  float64        `json:"price_per_call"`  // 每次调用的 AIT 价格
    DailyQuota    int            `json:"daily_quota"`
    TotalQuota    int            `json:"total_quota"`
    AllowedUsers  []string       `json:"allowed_users"`
    MinAIT        float64        `json:"min_ait"`         // 调用者最低 AIT 余额

    // 收益分成
    OwnerShare    float64        `json:"owner_share"`     // 所有者分成比例 (默认 90%)
    PlatformShare float64        `json:"platform_share"`  // 平台分成比例 (默认 10%)
}
```

## AIT 服务

### 1. 消费账户操作
```go
// 消费账户服务
type SpendingService struct {
    accountStore AccountStore
    txStore      TransactionStore
}

// 充值 AIT
func (s *SpendingService) Recharge(userID string, amount float64, orderID string) error {
    account := s.accountStore.Get(userID)

    tx := &Transaction{
        ID:           uuid.New().String(),
        UserID:       userID,
        Type:         TxTypeRecharge,
        Amount:       amount,
        AccountType:  "spending",
        BalanceAfter: account.SpendingBalance + amount,
        Reason:       fmt.Sprintf("充值订单: %s", orderID),
        RelatedID:    orderID,
        CreatedAt:    time.Now(),
    }

    account.SpendingBalance += amount
    account.TotalRecharged += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.save(account, tx)
}

// 消费 AIT (调用他人模型)
func (s *SpendingService) Spend(userID string, amount float64, modelID, ownerID string) error {
    account := s.accountStore.Get(userID)

    // 优先从消费账户扣除，不足则从收益账户扣除
    spendFromSpending := math.Min(amount, account.SpendingBalance)
    spendFromEarnings := amount - spendFromSpending

    if spendFromSpending + spendFromEarnings > account.GetSpendableBalance() {
        return ErrInsufficientBalance
    }

    // 创建交易记录
    if spendFromSpending > 0 {
        tx := &Transaction{
            ID:            uuid.New().String(),
            UserID:        userID,
            Type:          TxTypeSpend,
            Amount:        -spendFromSpending,
            AccountType:   "spending",
            BalanceAfter:  account.SpendingBalance - spendFromSpending,
            Reason:        fmt.Sprintf("调用模型: %s", modelID),
            RelatedID:     modelID,
            RelatedUserID: ownerID,
            CreatedAt:     time.Now(),
        }
        s.txStore.Create(tx)
        account.SpendingBalance -= spendFromSpending
    }

    if spendFromEarnings > 0 {
        tx := &Transaction{
            ID:            uuid.New().String(),
            UserID:        userID,
            Type:          TxTypeSpend,
            Amount:        -spendFromEarnings,
            AccountType:   "earnings",
            BalanceAfter:  account.EarningsBalance - spendFromEarnings,
            Reason:        fmt.Sprintf("调用模型: %s", modelID),
            RelatedID:     modelID,
            RelatedUserID: ownerID,
            CreatedAt:     time.Now(),
        }
        s.txStore.Create(tx)
        account.EarningsBalance -= spendFromEarnings
    }

    account.TotalSpent += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.accountStore.Update(account)
}
```

### 2. 收益账户操作
```go
// 收益账户服务
type EarningsService struct {
    accountStore AccountStore
    txStore      TransactionStore
}

// 增加模型收益 (他人调用自己的模型)
func (s *EarningsService) AddModelEarning(userID string, amount float64, modelID, callerID string) error {
    account := s.accountStore.Get(userID)

    tx := &Transaction{
        ID:            uuid.New().String(),
        UserID:        userID,
        Type:          TxTypeModelEarning,
        Amount:        amount,
        AccountType:   "earnings",
        BalanceAfter:  account.EarningsBalance + amount,
        Reason:        fmt.Sprintf("模型 %s 被调用", modelID),
        RelatedID:     modelID,
        RelatedUserID: callerID,
        CreatedAt:     time.Now(),
    }

    account.EarningsBalance += amount
    account.TotalEarned += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.save(account, tx)
}

// 增加投资分红 (AIT)
func (s *EarningsService) AddDividend(userID string, amount float64, projectID string) error {
    account := s.accountStore.Get(userID)

    tx := &Transaction{
        ID:           uuid.New().String(),
        UserID:       userID,
        Type:         TxTypeDividend,
        Amount:       amount,
        AccountType:  "earnings",
        BalanceAfter: account.EarningsBalance + amount,
        Reason:       fmt.Sprintf("项目 %s 分红", projectID),
        RelatedID:    projectID,
        CreatedAt:    time.Now(),
    }

    account.EarningsBalance += amount
    account.TotalDividend += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.save(account, tx)
}

// 投资扣除 (仅从收益账户)
func (s *EarningsService) DeductForInvestment(userID string, amount float64, projectID string) error {
    account := s.accountStore.Get(userID)

    if account.EarningsBalance < amount {
        return ErrInsufficientEarnings
    }

    tx := &Transaction{
        ID:           uuid.New().String(),
        UserID:       userID,
        Type:         TxTypeInvestment,
        Amount:       -amount,
        AccountType:  "earnings",
        BalanceAfter: account.EarningsBalance - amount,
        Reason:       fmt.Sprintf("投资项目: %s", projectID),
        RelatedID:    projectID,
        CreatedAt:    time.Now(),
    }

    account.EarningsBalance -= amount
    account.TotalInvested += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.save(account, tx)
}

// 撤资返还 (AIT)
func (s *EarningsService) RefundFromInvestment(userID string, amount float64, projectID string) error {
    account := s.accountStore.Get(userID)

    tx := &Transaction{
        ID:           uuid.New().String(),
        UserID:       userID,
        Type:         TxTypeWithdraw,
        Amount:       amount,
        AccountType:  "earnings",
        BalanceAfter: account.EarningsBalance + amount,
        Reason:       fmt.Sprintf("撤资项目: %s", projectID),
        RelatedID:    projectID,
        CreatedAt:    time.Now(),
    }

    account.EarningsBalance += amount
    account.TotalBalance = account.CalculateTotalBalance()

    return s.save(account, tx)
}
```

### 3. 计费服务
```go
// 计费服务
type BillingService struct {
    spendingService *SpendingService
    earningsService *EarningsService
    pricingEngine   *PricingEngine
}

// 处理模型调用计费
func (b *BillingService) ProcessModelCall(req *BillingRequest) error {
    // 1. 如果是自有模型，不计费
    if req.CallerID == req.OwnerID {
        return nil
    }

    // 2. 计算费用 (AIT)
    cost := b.pricingEngine.Calculate(req)

    // 3. 获取共享配置
    shareConfig := b.getShareConfig(req.ModelID)

    // 4. 扣除调用者 AIT
    err := b.spendingService.Spend(req.CallerID, cost, req.ModelID, req.OwnerID)
    if err != nil {
        return err
    }

    // 5. 计算分成 (AIT)
    platformFee := cost * shareConfig.PlatformShare  // 平台抽成
    ownerEarning := cost * shareConfig.OwnerShare    // 所有者收益

    // 6. 增加模型所有者收益 (到收益账户)
    err = b.earningsService.AddModelEarning(req.OwnerID, ownerEarning, req.ModelID, req.CallerID)
    if err != nil {
        return err
    }

    // 7. 记录平台收益
    b.recordPlatformFee(platformFee, req)

    return nil
}
```

## 与投资系统联动

```go
// 投资时检查可投资余额
func (s *InvestmentService) Invest(ctx context.Context, req *InvestRequest) (*Investment, error) {
    // 获取用户收益账户余额
    account := s.aitService.GetAccount(req.UserID)
    investable := account.GetInvestableBalance()

    if investable < req.Amount {
        return nil, fmt.Errorf("可投资 AIT 不足，当前可投资: %.2f AIT，需要: %.2f AIT", investable, req.Amount)
    }

    // 从收益账户扣除 AIT
    err := s.earningsService.DeductForInvestment(req.UserID, req.Amount, req.ProjectID)
    if err != nil {
        return nil, err
    }

    // ... 创建投资记录
}
```

## API 端点

```go
// AIT API
// GET  /api/v1/ait/account           - 获取 AIT 账户详情
// GET  /api/v1/ait/spending          - 消费账户详情
// GET  /api/v1/ait/earnings          - 收益账户详情
// GET  /api/v1/ait/investable        - 可投资 AIT
// GET  /api/v1/ait/transactions      - 交易记录
// POST /api/v1/ait/recharge          - 充值 AIT

// 收益 API
// GET  /api/v1/earnings/summary          - 收益汇总
// GET  /api/v1/earnings/models           - 模型收益明细
// GET  /api/v1/earnings/dividends        - 分红收益明细
```

## 开发要点

1. **双账户隔离**
   - 消费账户：充值、消费
   - 收益账户：模型收益、分红、投资

2. **投资限制**
   - 只有收益账户可用于投资
   - 充值 AIT 不能投资

3. **消费优先级**
   - 优先消费消费账户
   - 不足时再消费收益账户

4. **收益闭环**
   - 模型收益 → 投资 → 分红 → 再投资
