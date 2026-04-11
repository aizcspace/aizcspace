# OrderBook 模块 - 订单簿数据结构

## 模块概述

OrderBook 模块提供高性能的内存订单簿数据结构，支持快速的订单插入、删除和查询操作。采用红黑树和链表的混合数据结构，实现 O(log n) 的操作复杂度。

**核心特性**:
- 高性能内存数据结构
- 价格层级管理
- 订单队列维护
- 快照和恢复
- 实时深度计算

## 核心功能

### 1. 价格层级树
使用红黑树管理价格层级。

**技术实现**:
```go
type PriceLevelTree struct {
    levels map[string]*PriceLevel
    prices []string  // 排序的价格列表
    mu     sync.RWMutex
}

func (t *PriceLevelTree) Insert(price string, order *Order) {
    t.mu.Lock()
    defer t.mu.Unlock()

    level, exists := t.levels[price]
    if !exists {
        level = &PriceLevel{Price: price, Orders: make([]*Order, 0)}
        t.levels[price] = level
        t.insertPrice(price)
    }
    level.AddOrder(order)
}
```

### 2. 订单队列
每个价格层级维护订单队列（FIFO）。

**技术实现**:
```go
type PriceLevel struct {
    Price  string
    Orders []*Order
    Volume *big.Int
    mu     sync.RWMutex
}

func (l *PriceLevel) AddOrder(order *Order) {
    l.mu.Lock()
    defer l.mu.Unlock()
    l.Orders = append(l.Orders, order)
    l.Volume.Add(l.Volume, order.Quantity)
}
```

### 3. 订单簿快照
生成订单簿的快照用于展示和持久化。

### 4. 深度计算
实时计算订单簿深度和流动性。

### 5. 订单查找
快速查找和删除订单。

## 技术架构

### 依赖模块
- domain: 订单模型定义
- common: 公共工具

### 被依赖模块
- matching: 撮合引擎
- dex: DEX 主服务

### 数据流
```
订单插入 → 价格层级查找 → 订单队列追加 → 更新统计信息
```

## API 接口

### 内部接口
```go
type OrderBook interface {
    // 插入订单
    Insert(order *Order) error

    // 删除订单
    Remove(orderID string) error

    // 获取最优价格
    BestBid() string
    BestAsk() string

    // 获取订单簿快照
    Snapshot(depth int) *OrderBookSnapshot

    // 获取深度数据
    GetDepth(levels int) *Depth
}
```

## 配置说明

```yaml
orderbook:
  # 数据结构配置
  max_price_levels: 1000
  max_orders_per_level: 10000

  # 快照配置
  snapshot_interval: "1s"
  snapshot_depth: 50

  # 性能配置
  enable_cache: true
  cache_ttl: "100ms"
```

## 部署要求

- 端口: 内部模块
- 副本数: 1 (与撮合引擎共享)
- 资源限制: CPU 2 核, 内存 4GB
- 内存: 大内存配置（订单簿在内存中）

## 测试策略

- 单元测试覆盖率: > 95%
- 集成测试:
  - 订单插入和删除
  - 价格层级管理
  - 快照生成
  - 并发访问
- 性能测试:
  - 插入延迟 < 1ms
  - 查询延迟 < 0.1ms
  - 支持 100 万订单
- 压力测试:
  - 高频插入删除
  - 大量价格层级

## 参考项目

- [references/vertex/vertex-matching-engine/](../../../../references/vertex/) - Vertex 订单簿实现
  - order_book.go - 订单簿数据结构
  - price_level.go - 价格层级管理

## 相关文档

- [撮合引擎模块](../matching/.claude/CLAUDE.md)
- [DEX 主模块](../.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
