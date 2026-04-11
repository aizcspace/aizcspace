# Launchpad Sale 模块

## 模块概述

Launchpad 代币销售服务，处理代币销售的业务逻辑。支持多种销售模式（公开销售、白名单销售、荷兰拍卖等）。

**核心特性**:
- 多种销售模式
- 购买限额管理
- 自动分发
- 退款处理
- 销售数据统计

## 核心功能

### 1. 销售管理器
管理代币销售流程。

**技术实现**:
```go
type SaleManager struct {
    contract *LaunchpadContract
}

func (sm *SaleManager) Purchase(ctx context.Context, userID, projectID string, amount float64) error {
    if err := sm.checkLimit(userID, projectID, amount); err != nil {
        return err
    }
    return sm.contract.Purchase(ctx, userID, projectID, amount)
}
```

### 2. 限额管理
管理用户购买限额。

### 3. 自动分发
销售结束后自动分发代币。

## 技术架构

### 依赖模块
- contracts/sources/launchpad: Launchpad 合约
- backend/internal/launchpad/project: 项目管理

### 被依赖模块
- frontend/src/features/console/launchpad: Launchpad 前端

### 数据流
```
购买请求 → 限额检查 → 合约调用 → 代币锁定 → 分发
```

## API 接口

### HTTP 接口
```
POST /api/v1/launchpad/sale/purchase
GET  /api/v1/launchpad/sale/:project_id/stats
POST /api/v1/launchpad/sale/:project_id/claim
```

## 配置说明

```yaml
sale:
  min_purchase: 100
  max_purchase: 10000
  distribution_delay: 24h
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
