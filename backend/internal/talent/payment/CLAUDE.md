# Talent Payment - 支付模块

> 版本: v1.0 | 更新: 2026-03-28

## 支付服务

### 职责
- 工资发放
- 链上转账
- 链上记录

### 表结构

```sql
CREATE TABLE talent_payments (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    amount          BIGINT NOT NULL,
    token          VARCHAR(32) DEFAULT 'AIZC',
    status         VARCHAR(16) DEFAULT 'pending',
    tx_hash        VARCHAR(128),
    created_at     TIMESTAMP DEFAULT NOW()
);
```

### 服务

```go
type PaymentService struct {
    chainClient ChainClient
}

// 转账
func (s *PaymentService) Transfer(userID string, amount BIGINT) error
```
