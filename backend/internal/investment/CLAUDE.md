# Investment - AI 模型投资管理

## 📋 模块职责

Investment 模块负责 AI 模型投资管理，允许用户投资 AI 模型项目并获得收益分红：
1. 项目管理（创建、审核、上架）
2. 投资管理（投资、退出、转让）
3. 分红管理（收益计算、自动分配）
4. 合同管理（投资协议、法律文档）
5. 风险评估（项目评级、风险提示）

## 核心架构

```
┌─────────────────────────────────────────────────────────────┐
│                    投资管理架构                              │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  项目方发起 → 平台审核 → 投资人投资 → 模型运营 → 收益分红  │
│      ↓           ↓          ↓           ↓          ↓        │
│  项目信息   尽职调查   AIZC支付   模型调用   AIT收益        │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         投资流程                                      │  │
│  ├──────────────────────────────────────────────────────┤  │
│  │ 1. 项目方提交项目信息和商业计划                       │  │
│  │ 2. 平台审核团队尽职调查                               │  │
│  │ 3. 项目通过审核后上架投资平台                         │  │
│  │ 4. 投资人使用 AIZC 投资项目                          │  │
│  │ 5. 项目方部署模型并开始运营                           │  │
│  │ 6. 模型产生收益（AIT）自动分红给投资人                │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
investment/
├── project/              # 项目管理
│   ├── project.go       # 项目实体
│   ├── service.go       # 项目服务
│   ├── repository.go    # 项目仓储
│   └── validator.go     # 项目验证
├── investor/             # 投资人管理
│   ├── investor.go      # 投资人实体
│   ├── portfolio.go     # 投资组合
│   └── service.go       # 投资人服务
├── dividend/             # 分红管理
│   ├── calculator.go    # 收益计算
│   ├── distributor.go   # 分红分配
│   └── history.go       # 分红历史
├── contract/             # 合同管理
│   ├── template.go      # 合同模板
│   ├── generator.go     # 合同生成
│   └── storage.go       # 合同存储
└── risk/                 # 风险管理
    ├── rating.go        # 风险评级
    ├── assessment.go    # 风险评估
    └── alert.go         # 风险预警
```

## 核心功能

### 1. 项目管理

```go
// 投资项目
type Project struct {
    ID              string          `json:"id"`
    Name            string          `json:"name"`
    Description     string          `json:"description"`
    Category        string          `json:"category"`        // llm, image, audio, video
    OwnerID         string          `json:"owner_id"`        // 项目方 ID
    Status          ProjectStatus   `json:"status"`          // draft, reviewing, approved, rejected, active, closed

    // 融资信息
    TargetAmount    int64           `json:"target_amount"`   // 目标融资额 (AIZC)
    RaisedAmount    int64           `json:"raised_amount"`   // 已融资额
    MinInvestment   int64           `json:"min_investment"`  // 最小投资额
    MaxInvestment   int64           `json:"max_investment"`  // 最大投资额
    Valuation       int64           `json:"valuation"`       // 项目估值
    EquityRatio     float64         `json:"equity_ratio"`    // 出让股权比例

    // 收益分配
    DividendRatio   float64         `json:"dividend_ratio"`  // 分红比例 (0-1)
    DividendPeriod  string          `json:"dividend_period"` // daily, weekly, monthly

    // 项目信息
    BusinessPlan    string          `json:"business_plan"`   // 商业计划书 URL
    TeamInfo        []TeamMember    `json:"team_info"`       // 团队信息
    Roadmap         []Milestone     `json:"roadmap"`         // 路线图
    RiskFactors     []string        `json:"risk_factors"`    // 风险因素

    CreatedAt       time.Time       `json:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}

// 创建项目
func (s *ProjectService) CreateProject(
    ctx context.Context,
    ownerID string,
    req *CreateProjectRequest,
) (*Project, error) {
    // 验证、创建、保存项目
    // 上传商业计划书
    // 返回项目信息
}
```

### 2. 投资管理

```go
// 投资记录
type Investment struct {
    ID          string    `json:"id"`
    ProjectID   string    `json:"project_id"`
    InvestorID  string    `json:"investor_id"`
    Amount      int64     `json:"amount"`          // 投资金额 (AIZC)
    Shares      float64   `json:"shares"`          // 持股比例
    Status      string    `json:"status"`          // active, exited
    TxHash      string    `json:"tx_hash"`         // 链上交易哈希
    InvestedAt  time.Time `json:"invested_at"`
}

// 投资项目
func (s *InvestmentService) Invest(
    ctx context.Context,
    investorID string,
    projectID string,
    amount int64,
) (*Investment, error) {
    // 验证项目状态和投资金额
    // 扣除 AIZC
    // 计算持股比例
    // 创建投资记录
    // 生成投资合同
}
```

### 3. 分红管理

```go
// 分红计算器
type DividendCalculator struct {
    investmentRepo InvestmentRepository
    usageRepo      usage.UsageRepository
}

// 计算分红
func (c *DividendCalculator) Calculate(
    ctx context.Context,
    projectID string,
    period time.Time,
) ([]*Dividend, error) {
    // 获取项目收益（模型调用产生的 AIT）
    // 计算可分红金额
    // 按持股比例分配
}

// 分配分红
func (d *DividendDistributor) Distribute(
    ctx context.Context,
    dividends []*Dividend,
) error {
    // 转账 AIT 给投资人
    // 更新分红状态
}
```

### 4. 风险评估

```go
// 风险评级
type RiskRating struct {
    ProjectID   string    `json:"project_id"`
    Rating      string    `json:"rating"`      // AAA, AA, A, BBB, BB, B, CCC, CC, C
    Score       int       `json:"score"`       // 0-100
    Factors     []Factor  `json:"factors"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// 评估项目风险
func (s *RiskAssessmentService) Assess(
    ctx context.Context,
    projectID string,
) (*RiskRating, error) {
    // 评估团队、技术、市场、财务、合规
    // 计算总分
    // 确定评级
}
```

## API 端点

```
# 项目管理
POST   /v2/investment/projects              # 创建项目
GET    /v2/investment/projects              # 获取项目列表
GET    /v2/investment/projects/:id          # 获取项目详情
PUT    /v2/investment/projects/:id          # 更新项目
POST   /v2/investment/projects/:id/submit   # 提交审核
POST   /v2/investment/projects/:id/review   # 审核项目

# 投资管理
POST   /v2/investment/invest                # 投资项目
GET    /v2/investment/investments           # 获取投资列表
GET    /v2/investment/investments/:id       # 获取投资详情

# 分红管理
GET    /v2/investment/dividends             # 获取分红记录
GET    /v2/investment/dividends/stats       # 获取分红统计

# 风险评估
GET    /v2/investment/projects/:id/risk     # 获取风险评级
```

## 开发要点

1. **投资安全** - 链上交易、合同生成、资金托管
2. **分红自动化** - 定时计算、自动转账、历史记录
3. **风险管理** - 多维度评估、实时监控、风险预警
4. **合规性** - KYC/AML、投资者适当性、法律文档

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0
