# Token 模块 - 代币管理

## 模块概述

Token 模块负责平台代币的管理，包括 AIZC 治理代币和 AIT 消费代币的发行、转账、余额查询和锁定机制。集成 Aptos 链上合约实现去中心化代币管理。

**核心特性**:
- 双代币系统 (AIZC + AIT)
- 代币转账和余额查询
- 30 天锁定机制
- 代币兑换
- 交易历史记录

## 核心功能

### 1. 代币转账
处理代币转账操作。

**技术实现**:
```go
type TokenService struct {
    contract *aptos.TokenContract
    repo     repository.TokenRepository
}

func (s *TokenService) Transfer(ctx context.Context, req *TransferRequest) (*Transaction, error) {
    // 验证余额
    balance, err := s.GetBalance(req.From, req.TokenType)
    if err != nil || balance.Cmp(req.Amount) < 0 {
        return nil, ErrInsufficientBalance
    }

    // 调用链上合约
    txHash, err := s.contract.Transfer(req.From, req.To, req.Amount, req.TokenType)
    if err != nil {
        return nil, err
    }

    // 记录交易
    tx := &Transaction{
        From:      req.From,
        To:        req.To,
        Amount:    req.Amount,
        TokenType: req.TokenType,
        TxHash:    txHash,
        Status:    TxStatusPending,
    }

    return s.repo.CreateTransaction(tx)
}
```

### 2. 余额查询
查询用户的代币余额。

### 3. 锁定机制
实现 30 天锁定期。

### 4. 代币兑换
AIZC 和 AIT 之间的兑换。

### 5. 交易历史
记录和查询交易历史。

## 技术架构

### 依赖模块
- contracts/token: 代币合约
- domain: 代币模型
- common: 公共工具

### 被依赖模块
- billing: 计费系统
- marketplace: 市场交易
- dex: DEX 交易
- launchpad: 代币发行

### 数据流
```
转账请求 → 余额验证 → 链上交易 → 交易确认 → 更新余额
```

## API 接口

### HTTP 接口
```
POST   /api/v1/token/transfer            转账
GET    /api/v1/token/balance/:address    查询余额
GET    /api/v1/token/transactions        查询交易历史
POST   /api/v1/token/exchange            代币兑换
GET    /api/v1/token/locked/:address     查询锁定余额
```

### 内部接口
```go
type TokenService interface {
    Transfer(ctx context.Context, req *TransferRequest) (*Transaction, error)
    GetBalance(address string, tokenType TokenType) (*big.Int, error)
    Exchange(ctx context.Context, req *ExchangeRequest) (*Transaction, error)
    GetLockedBalance(address string) (*big.Int, error)
}
```

## 配置说明

```yaml
token:
  # AIZC 配置
  aizc:
    total_supply: "1000000000"  # 10 亿
    decimals: 8
    lock_period: "720h"  # 30 天
  # AIT 配置
  ait:
    decimals: 8
    unlimited_supply: true
  # 兑换配置
  exchange:
    aizc_to_ait_rate: "100"  # 1 AIZC = 100 AIT
    ait_to_aizc_rate: "0.01"  # 100 AIT = 1 AIZC
```

## 部署要求

- 端口: 内部服务
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB
- 数据库: PostgreSQL (transactions 表)
- 缓存: Redis (余额缓存)

## 测试策略

- 单元测试覆盖率: > 90%
- 集成测试: 转账流程、余额查询、锁定机制
- 性能测试: 转账处理 < 100ms
- 安全测试: 双花攻击、余额篡改

## 参考项目

- [Aptos Token Standard](https://aptos.dev/standards/fungible-asset/) - 代币标准参考

## 相关文档

- [代币合约](../../../contracts/sources/token/.claude/CLAUDE.md)
- [前端代币界面](../../../frontend/src/features/console/token-economy/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
