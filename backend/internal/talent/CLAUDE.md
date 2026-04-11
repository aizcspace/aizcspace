# Talent - 人才市场

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: AI项目匹配，AI简历推荐

**核心业务**:
1. 项目发布
2. 简历管理
3. AI匹配
4. 工资发放
5. **欠薪标记系统**
6. **项目投资/捐赠**
7. **人才评级系统**
8. **争议处理**
9. **合同模板**

## 📁 目录结构

```
talent/
├── api/                    # HTTP接口
│   ├── handler.go          # 处理
│   └── router.go           # 路由
│
├── service/                # 业务层
│   ├── project.go          # 项目管理
│   ├── resume.go           # 简历
│   ├── matching.go         # AI匹配
│   └── payment.go          # 工资发放
│
├── payment/                # 欠薪标记系统
│   ├── overdue.go          # 欠薪检测与标记
│   └── service.go          # 支付服务
│
├── investment/             # 项目投资/捐赠
│   ├── types.go            # 投资类型定义
│   └── service.go          # 投资业务逻辑
│
├── scoring/                # 人才评级系统
│   ├── types.go            # 评分类型定义
│   └── service.go          # 评分服务
│
├── dispute/                # 争议处理
│   ├── types.go            # 争议类型定义
│   └── service.go          # 争议服务
│
├── contract/               # 合同模板
│   ├── types.go            # 合同类型定义
│   └── service.go          # 合同服务
│
├── recruiter/              # 招聘方
│   ├── project.go          # 项目管理
│   └── settlement.go       # 结算
│
├── worker/                 # 求职者
│   ├── resume.go           # 简历
│   └── application.go      # 申请
│
├── types/                  # 类型定义
│   ├── project.go          # 项目类型
│   ├── resume.go           # 简历类型
│   └── contract.go         # 合同类型
│
├── repository/             # 数据访问层
│   └── gorm.go             # GORM实现
│
└── types.go                # 主类型定义
```

## 🔄 业务流程

### 招聘流程
```
招聘方: 发布项目 → 设置工资(AIZC+代币) → AI推荐 → 手动选择 → 合同签署 → 项目执行
求职者: 发布简历 → 等待匹配 → 收到录用 → 工资发放 → 获得评价
```

### 欠薪处理流程
```
检测: 自动检测逾期付款 → 警告通知 → 欠薪标记 → 信用影响
追讨: 自动追讨 → 手动追讨 → 法律途径
解决: 付款确认 → 标记清除 → 信用恢复
```

### 项目投资流程
```
创建: 项目方发起众筹 → 设置目标金额 → 选择投资类型
投资: 投资者参与 → 资金托管 → 代币/股权分配
执行: 里程碑释放 → 收益分配 → 投资退出
```

### 争议处理流程
```
提交: 发起争议 → 提交证据 → 分配仲裁员
调解: 调解会话 → 达成和解 → 执行协议
仲裁: 证据审查 → 裁决 → 执行裁决
```

## 🗄️ 数据库

### 欠薪记录表
```sql
CREATE TABLE talent_overdue_records (
    id              VARCHAR(64) PRIMARY KEY,
    hire_id         BIGINT NOT NULL,
    employer_id     VARCHAR(64) NOT NULL,
    talent_id       VARCHAR(64) NOT NULL,
    project_id      VARCHAR(64) NOT NULL,
    amount          BIGINT NOT NULL,
    token           VARCHAR(16) DEFAULT 'AIZC',
    due_date        TIMESTAMP NOT NULL,
    status          VARCHAR(16) DEFAULT 'none', -- none, warning, overdue, collecting, resolved, written_off
    warning_sent_at TIMESTAMP,
    marked_overdue_at TIMESTAMP,
    collection_attempts INT DEFAULT 0,
    credit_impact_score FLOAT DEFAULT 0,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

### 项目投资表
```sql
CREATE TABLE talent_project_investments (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) UNIQUE NOT NULL,
    creator_id      VARCHAR(64) NOT NULL,
    title           VARCHAR(256),
    description     TEXT,
    type            VARCHAR(16), -- equity, token, donation, revenue
    target_amount   BIGINT NOT NULL,
    min_investment  BIGINT DEFAULT 0,
    max_investment  BIGINT DEFAULT 0,
    current_amount  BIGINT DEFAULT 0,
    backer_count    INT DEFAULT 0,
    start_date      TIMESTAMP,
    end_date        TIMESTAMP,
    token_symbol    VARCHAR(16),
    token_price     FLOAT,
    total_tokens    BIGINT,
    tokens_allocated BIGINT DEFAULT 0,
    equity_percent  FLOAT,
    revenue_share_percent FLOAT,
    status          VARCHAR(16) DEFAULT 'draft',
    allow_refund    BOOLEAN DEFAULT true,
    refund_deadline TIMESTAMP,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

### 人才评分表
```sql
CREATE TABLE talent_scores (
    id                  VARCHAR(64) PRIMARY KEY,
    talent_id           VARCHAR(64) UNIQUE NOT NULL,
    skill_score         FLOAT DEFAULT 50,
    delivery_score      FLOAT DEFAULT 50,
    communication_score FLOAT DEFAULT 50,
    quality_score       FLOAT DEFAULT 50,
    professionalism_score FLOAT DEFAULT 50,
    overall_score       FLOAT DEFAULT 50,
    total_reviews       INT DEFAULT 0,
    completed_projects  INT DEFAULT 0,
    current_level       VARCHAR(16) DEFAULT 'bronze',
    level_progress      FLOAT DEFAULT 0,
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
);
```

### 争议表
```sql
CREATE TABLE talent_disputes (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    project_id      VARCHAR(64) NOT NULL,
    initiator_id    VARCHAR(64) NOT NULL,
    responder_id    VARCHAR(64) NOT NULL,
    type            VARCHAR(16), -- payment, quality, scope, timeline, communication, other
    priority        VARCHAR(16), -- low, medium, high, urgent
    title           VARCHAR(256),
    description     TEXT,
    amount          BIGINT,
    status          VARCHAR(16) DEFAULT 'open',
    opened_at       TIMESTAMP,
    review_started_at TIMESTAMP,
    resolved_at     TIMESTAMP,
    closed_at       TIMESTAMP,
    resolution_type VARCHAR(16),
    resolution_notes TEXT,
    resolution_amount BIGINT,
    winner_id       VARCHAR(64),
    arbitrator_id   VARCHAR(64),
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

### 合同模板表
```sql
CREATE TABLE talent_contract_templates (
    id              VARCHAR(64) PRIMARY KEY,
    creator_id      VARCHAR(64) NOT NULL,
    name            VARCHAR(256),
    description     TEXT,
    category        VARCHAR(64),
    title           VARCHAR(256),
    content         TEXT,
    status          VARCHAR(16) DEFAULT 'draft', -- draft, active, archived
    is_public       BOOLEAN DEFAULT false,
    is_default      BOOLEAN DEFAULT false,
    usage_count     INT DEFAULT 0,
    version         INT DEFAULT 1,
    parent_id       VARCHAR(64),
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

## 📡 API

### 欠薪管理
```yaml
# 欠薪检测
POST   /api/v1/talent/payments/detect-overdue    # 手动触发欠薪检测
GET    /api/v1/talent/payments/overdue           # 获取欠薪列表
PUT    /api/v1/talent/payments/overdue/:id       # 解决欠薪

# 欠薪统计
GET    /api/v1/talent/payments/overdue/stats     # 欠薪统计
```

### 项目投资
```yaml
# 投资活动管理
POST   /api/v1/talent/investments                # 创建投资活动
GET    /api/v1/talent/investments                # 获取投资活动列表
GET    /api/v1/talent/investments/:id            # 获取投资活动详情
PUT    /api/v1/talent/investments/:id/activate   # 激活投资活动

# 投资操作
POST   /api/v1/talent/investments/:id/invest     # 投资
POST   /api/v1/talent/investments/:id/donate     # 捐赠
POST   /api/v1/talent/investments/:id/refund     # 退款

# 收益分配
POST   /api/v1/talent/investments/:id/distribute # 分配收益
```

### 人才评级
```yaml
# 评分管理
POST   /api/v1/talent/scores/reviews             # 提交评价
GET    /api/v1/talent/scores/:talent_id          # 获取人才评分
GET    /api/v1/talent/scores/:talent_id/reviews  # 获取评价列表
GET    /api/v1/talent/scores/:talent_id/badges   # 获取徽章

# 排行榜
GET    /api/v1/talent/scores/leaderboard         # 获取排行榜

# 评分响应
POST   /api/v1/talent/scores/reviews/:id/respond # 回复评价
```

### 争议处理
```yaml
# 争议管理
POST   /api/v1/talent/disputes                   # 发起争议
GET    /api/v1/talent/disputes                   # 获取争议列表
GET    /api/v1/talent/disputes/:id               # 获取争议详情

# 证据提交
POST   /api/v1/talent/disputes/:id/evidence      # 提交证据
GET    /api/v1/talent/disputes/:id/evidence      # 获取证据列表

# 调解
POST   /api/v1/talent/disputes/:id/mediate       # 请求调解
POST   /api/v1/talent/mediations/:id/complete    # 完成调解

# 仲裁
POST   /api/v1/talent/disputes/:id/assign        # 分配仲裁员
POST   /api/v1/talent/disputes/:id/resolve       # 裁决争议
```

### 合同模板
```yaml
# 模板管理
POST   /api/v1/talent/contracts/templates        # 创建模板
GET    /api/v1/talent/contracts/templates        # 获取模板列表
GET    /api/v1/talent/contracts/templates/:id    # 获取模板详情
PUT    /api/v1/talent/contracts/templates/:id    # 更新模板
POST   /api/v1/talent/contracts/templates/:id/activate # 激活模板

# 合同实例
POST   /api/v1/talent/contracts                  # 创建合同
GET    /api/v1/talent/contracts                  # 获取合同列表
GET    /api/v1/talent/contracts/:id              # 获取合同详情
POST   /api/v1/talent/contracts/:id/sign         # 签署合同

# 条款管理
GET    /api/v1/talent/contracts/clauses          # 获取标准条款
POST   /api/v1/talent/contracts/clauses          # 创建标准条款
```

## 🔧 核心功能

### 欠薪标记系统
```go
// 自动检测
overdueDetector := payment.NewOverdueDetector(db, logger)
overdueDetector.SetThresholds(
    3*24*time.Hour,  // 提前3天警告
    7*24*time.Hour,  // 逾期7天标记
    7*24*time.Hour,  // 每周追讨
)

// 手动触发检测
err := overdueDetector.DetectOverduePayments(ctx)

// 解决欠薪
err := overdueDetector.ResolveOverdue(ctx, recordID, "payment", amount, "Payment received")
```

### 项目投资
```go
// 创建投资活动
service := investment.NewService(db, logger)
campaign, err := service.CreateInvestmentCampaign(ctx, &CreateCampaignRequest{
    ProjectID: "project-1",
    Type:      InvestmentTypeToken,
    TargetAmount: 100000,
    TokenPrice: 1.0,
    TotalTokens: 100000,
})

// 投资
investment, err := service.Invest(ctx, &InvestRequest{
    CampaignID: campaign.ID,
    Amount: 5000,
})

// 收益分配
err := service.DistributeRevenue(ctx, campaign.ID, revenue, periodStart, periodEnd)
```

### 人才评级
```go
// 提交评价
service := scoring.NewService(db, logger)
review, err := service.SubmitReview(ctx, &SubmitReviewRequest{
    TalentID: "talent-1",
    SkillScore: 4,
    DeliveryScore: 5,
    CommunicationScore: 4,
    QualityScore: 5,
    ProfessionalismScore: 4,
})

// 获取排行榜
leaderboard, err := service.GetLeaderboard(ctx, "", 100)
```

### 争议处理
```go
// 发起争议
service := dispute.NewService(db, logger)
d, err := service.OpenDispute(ctx, &OpenDisputeRequest{
    ContractID: "contract-1",
    Type: DisputeTypePayment,
    Title: "Payment not received",
    Amount: 5000,
})

// 分配仲裁员
err := service.AssignArbitrator(ctx, d.ID, "arbitrator-1")

// 提交证据
evidence, err := service.SubmitEvidence(ctx, &SubmitEvidenceRequest{
    DisputeID: d.ID,
    Type: "document",
    Title: "Contract",
})

// 裁决
err := service.ResolveDispute(ctx, &ResolveDisputeRequest{
    DisputeID: d.ID,
    WinnerID: "talent-1",
    AwardedAmount: 5000,
})
```

### 合同模板
```go
// 创建模板
service := contract.NewService(db, logger)
template, err := service.CreateTemplate(ctx, &CreateTemplateRequest{
    Name: "Software Development Contract",
    Category: "software",
    Content: "Agreement between {{employer}} and {{talent}}...",
    Placeholders: []PlaceholderRequest{
        {Key: "employer", Label: "Employer Name", Required: true},
    },
})

// 创建合同实例
contract, err := service.CreateContractInstance(ctx, &CreateInstanceRequest{
    TemplateID: template.ID,
    ProjectID: "project-1",
    Values: map[string]string{
        "employer": "ACME Corp",
        "talent": "John Doe",
    },
})

// 签署合同
err := service.SignContract(ctx, &SignContractRequest{
    ContractID: contract.ID,
    SignerID: "employer-1",
    SignatureType: "digital",
    SignatureData: "...",
})
```

## 💰 工资发放

### 自动发放流程
```
手动设置发放日期 → 7天前通知 → 自动发放AIZC+代币 → 7天后欠薪标记 → 信用影响
```

### 发放配置
```go
// 配置工资
projectService.ConfigureSalary(ctx, projectID, salaryAIZC, salaryToken, vestingDays)

// 处理发放
paymentService.ProcessPayment(ctx, hireID, amount, token)

// 运行欠薪检测（定时任务）
paymentService.RunOverdueDetection(ctx)
```

## 🏆 评级系统

### 评分维度
| 维度 | 权重 | 说明 |
|------|------|------|
| 技能 | 25% | 技术能力 |
| 交付 | 20% | 按时交付 |
| 沟通 | 20% | 沟通效果 |
| 质量 | 25% | 工作质量 |
| 专业 | 10% | 职业素养 |

### 等级徽章
| 等级 | 分数范围 | 徽章 |
|------|----------|------|
| Bronze | 0-64 | 铜级 |
| Silver | 65-74 | 银级 |
| Gold | 75-84 | 金级 |
| Platinum | 85-94 | 铂金 |
| Diamond | 95-100 | 钻石 |

## ⚖️ 争议仲裁

### 仲裁员费用
```go
arbitrator := &Arbitrator{
    BaseFee: 100,      // 基础费用 100 AIZC
    PercentFee: 5,     // 争议金额的 5%
}
fee := arbitrator.CalculateFee(disputedAmount)
```

### 调解流程
1. 双方同意调解
2. 分配调解员
3. 调解会话
4. 达成和解协议
5. 双方签署协议
6. 执行协议

## 📜 合同条款

### 标准条款类别
- payment - 付款条款
- intellectual_property - 知识产权
- confidentiality - 保密条款
- termination - 终止条款
- liability - 责任限制
- dispute_resolution - 争议解决

### 电子签名
```go
// 生成签名哈希
signatureHash := service.generateSignatureHash(contractID, signerID, signatureData)

// 区块链存证
blockchainTxHash := service.generateBlockchainHash(contractID)
```

## ✅ 开发任务

- [x] 项目管理
- [x] 简历管理
- [x] AI匹配
- [x] 工资发放
- [x] 自动发放
- [x] **欠薪标记** - 自动检测、追讨流程、信用影响
- [x] **项目投资/捐赠** - 众筹、代币分配、收益分配
- [x] **人才评级** - 多维度评分、徽章系统、排行榜
- [x] **争议处理** - 仲裁机制、调解流程、裁决执行
- [x] **合同模板** - 标准模板、自定义条款、电子签名

## 🧪 测试

### 运行测试
```bash
cd backend/internal/talent

# 欠薪系统测试
go test ./payment/... -v

# 投资系统测试
go test ./investment/... -v

# 评分系统测试
go test ./scoring/... -v

# 争议系统测试
go test ./dispute/... -v

# 合同系统测试
go test ./contract/... -v

# 全部测试
go test ./... -v
```

### 测试覆盖率
- payment/overdue: >90%
- investment/service: >85%
- scoring/service: >85%
- dispute/service: >85%
- contract/service: >85%

## 🔗 相关文档

- [launchpad](../launchpad/CLAUDE.md) - 代币发行
- [token](../token/CLAUDE.md) - 代币系统
- [billing](../../billing/CLAUDE.md) - 计费系统

---

**最后更新**: 2026-03-28
**维护者**: GAAS Platform Team
**版本**: v2.1.0
