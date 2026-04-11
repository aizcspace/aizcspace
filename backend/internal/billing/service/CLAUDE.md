# Billing Service - 计费服务层

> 版本: v2.0 | 更新: 2026-03-28

## 服务层

### 核心接口

```go
// BillingService 计费服务
type BillingService interface {
    // 钱包
    GetWallet(ctx context.Context, userID string) (*types.Wallet, error)
    CreateWallet(ctx context.Context, userID string) (*types.Wallet, error)
    
    // 充值/提现
    Deposit(ctx context.Context, userID string, amount float64) error
    Withdraw(ctx context.Context, userID string, amount float64) error
    
    // 计费
    CreateCharge(ctx context.Context, req *CreateChargeRequest) (*types.Charge, error)
    GetCharge(ctx context.Context, chargeID string) (*types.Charge, error)
    ListCharges(ctx context.Context, userID string) ([]*types.Charge, error)
}
```

## 核心类型

### 计费请求

```go
type CreateChargeRequest struct {
    UserID       string
    ResourceType  types.ResourceType
    Amount       float64
    Currency     string
}
```

### 钱包

```go
type Wallet struct {
    ID          string
    UserID       string
    Balance      float64
    Currency     string
    FrozenBalance float64
}
```
