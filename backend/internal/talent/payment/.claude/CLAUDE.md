# Talent Payment 模块

## 模块概述

人才市场支付服务，处理人才报酬结算、代币支付、跨链转账等功能。支持 AIZC 和 AIT 双代币支付，集成智能合约实现自动化结算。

**核心特性**:
- 双代币支付 (AIZC/AIT)
- 智能合约托管
- 自动化结算
- 跨链支付
- 支付历史记录

## 核心功能

### 1. 支付处理器
处理人才报酬支付请求，调用智能合约完成链上转账。

**技术实现**:
```go
type PaymentProcessor struct {
    aptosClient *aptos.Client
    contractAddr string
}

func (pp *PaymentProcessor) ProcessPayment(ctx context.Context, payment *Payment) error {
    tx := pp.buildPaymentTransaction(payment)
    hash, err := pp.aptosClient.SubmitTransaction(ctx, tx)
    if err != nil {
        return err
    }
    return pp.waitForConfirmation(ctx, hash)
}
```

### 2. 托管服务
使用智能合约托管资金，项目完成后自动释放给人才。

### 3. 结算引擎
根据项目里程碑和工作量自动计算报酬，触发支付流程。

## 技术架构

### 依赖模块
- sdk/aptos-sdk: Aptos SDK
- contracts/sources/marketplace: 市场合约
- backend/internal/talent/project: 项目管理

### 被依赖模块
- frontend/src/features/console/talent: 人才市场前端
- backend/internal/billing: 计费服务

### 数据流
```
支付请求 → 金额计算 → 合约调用 → 链上转账 → 确认回调
```

## API 接口

### HTTP 接口
```
POST /api/v1/talent/payment/create
GET  /api/v1/talent/payment/:payment_id
GET  /api/v1/talent/payment/history/:talent_id
POST /api/v1/talent/payment/release
```

### 内部接口
```go
type PaymentService interface {
    CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*Payment, error)
    GetPayment(ctx context.Context, paymentID string) (*Payment, error)
    ReleaseEscrow(ctx context.Context, projectID string) error
    GetPaymentHistory(ctx context.Context, talentID string) ([]*Payment, error)
}
```

## 配置说明

```yaml
payment:
  contract_address: "0x..."
  escrow_enabled: true
  min_payment_amount: 10
  max_payment_amount: 100000
  confirmation_blocks: 3
```

## 部署要求

- 端口: 8095
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 90%
- 集成测试: 使用测试网进行支付测试
- 性能测试: 支付处理时间 < 5s

## 参考项目

- [vertex](../../../references/vertex/) - 支付结算参考

## 相关文档

- [Marketplace 合约](../../../../contracts/sources/marketplace/.claude/CLAUDE.md)
- [Billing 模块](../../billing/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
