# Billing 模块 - 计费系统

## 模块概述

Billing 模块负责平台的计费和结算功能，支持多种计费模式（按量计费、订阅制、预付费），集成代币支付和法币支付。提供完整的账单管理和财务报表功能。

**核心特性**:
- 多种计费模式
- 代币和法币支付
- 自动账单生成
- 使用量统计
- 财务报表

## 核心功能

### 1. 使用量计量
记录和统计各种资源的使用量。

**技术实现**:
```go
type MeteringService struct {
    repo repository.UsageRepository
}

func (s *MeteringService) RecordUsage(ctx context.Context, req *UsageRecord) error {
    // 记录使用量
    // 更新累计统计
    // 触发计费事件
}
```

### 2. 账单生成
自动生成周期性账单。

**技术实现**:
```go
type BillingService struct {
    meteringService *MeteringService
    pricingService  *PricingService
}

func (s *BillingService) GenerateBill(ctx context.Context, userID string, period time.Time) (*Bill, error) {
    // 获取使用量
    usage := s.meteringService.GetUsage(userID, period)

    // 计算费用
    amount := s.pricingService.Calculate(usage)

    // 创建账单
    bill := &Bill{
        UserID: userID,
        Period: period,
        Amount: amount,
        Status: BillStatusPending,
    }

    return s.repo.Create(bill)
}
```

### 3. 支付处理
处理代币和法币支付。

### 4. 订阅管理
管理用户的订阅计划。

### 5. 财务报表
生成收入和支出报表。

## 技术架构

### 依赖模块
- token: 代币管理
- usage: 使用量统计
- domain: 账单模型
- common: 公共工具

### 被依赖模块
- frontend/billing: 计费界面
- api/gateway: API 网关

### 数据流
```
使用量记录 → 计量统计 → 账单生成 → 支付处理 → 结算完成
```

## API 接口

### HTTP 接口
```
GET    /api/v1/billing/usage           查询使用量
GET    /api/v1/billing/bills           查询账单列表
GET    /api/v1/billing/bills/:id       查询账单详情
POST   /api/v1/billing/bills/:id/pay   支付账单
GET    /api/v1/billing/subscriptions   查询订阅
POST   /api/v1/billing/subscriptions   创建订阅
```

### 内部接口
```go
type BillingService interface {
    RecordUsage(ctx context.Context, req *UsageRecord) error
    GenerateBill(ctx context.Context, userID string, period time.Time) (*Bill, error)
    ProcessPayment(ctx context.Context, billID string, payment *Payment) error
}
```

## 配置说明

```yaml
billing:
  # 计费周期
  billing_cycle: monthly  # daily, weekly, monthly
  # 账单生成时间
  bill_generation_day: 1
  # 支付配置
  payment:
    supported_tokens:
      - AIZC
      - AIT
      - USDT
    supported_fiat:
      - USD
      - CNY
  # 定价配置
  pricing:
    api_call: "0.001"  # AIZC per call
    storage: "0.1"     # AIZC per GB/month
    compute: "1.0"     # AIZC per GPU hour
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB
- 数据库: PostgreSQL (bills, usage, subscriptions 表)
- 定时任务: 账单生成、使用量统计

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 使用量记录、账单生成、支付流程
- 性能测试: 使用量记录 < 50ms
- 准确性测试: 计费金额准确性验证

## 参考项目

- [Stripe](https://stripe.com/) - 支付处理参考
- [AWS Billing](https://aws.amazon.com/billing/) - 计费模式参考

## 相关文档

- [Token 模块](../token/.claude/CLAUDE.md)
- [Usage 模块](../usage/.claude/CLAUDE.md)
- [前端计费界面](../../../frontend/src/features/console/billing/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
