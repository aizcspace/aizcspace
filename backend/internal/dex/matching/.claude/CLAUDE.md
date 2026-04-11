# Matching 模块 - 订单撮合引擎

## 模块概述

Matching 模块是 DEX 的核心撮合引擎，负责订单的匹配和成交。采用价格-时间优先算法，支持限价单、市价单等多种订单类型，提供毫秒级撮合性能。

**核心特性**:
- 价格-时间优先撮合
- 多种订单类型支持
- 高性能内存订单簿
- 原子性撮合保证
- 实时撮合事件推送

## 核心功能

### 1. 订单撮合算法
实现价格-时间优先的撮合算法。

**技术实现**:
```go
type MatchingEngine struct {
    orderBooks map[string]*OrderBook
    eventChan  chan *MatchEvent
}

func (e *MatchingEngine) Match(order *Order) []*Trade {
    book := e.orderBooks[order.Pair]
    trades := make([]*Trade, 0)

    // 根据订单方向选择对手盘
    oppositeSide := book.GetOppositeSide(order.Side)

    // 遍历价格层级进行撮合
    for oppositeSide.HasOrders() {
        bestPrice := oppositeSide.BestPrice()

        // 检查价格是否匹配
        if !e.priceMatches(order, bestPrice) {
            break
        }

        // 撮合订单
        trade := e.matchOrders(order, oppositeSide.BestOrder())
        trades = append(trades, trade)

        // 订单完全成交则退出
        if order.IsFilled() {
            break
        }
    }

    return trades
}
```

### 2. 订单簿管理
高性能内存订单簿数据结构。

**技术实现**:
```go
type OrderBook struct {
    Bids *PriceLevelTree  // 买单价格树
    Asks *PriceLevelTree  // 卖单价格树
}

type PriceLevelTree struct {
    levels map[string]*PriceLevel  // 价格层级
    prices []string                 // 排序价格列表
}

type PriceLevel struct {
    Price  string
    Orders []*Order  // 该价格的订单队列
    Volume *big.Int
}
```

### 3. 订单验证
验证订单的合法性和可执行性。

### 4. 成交记录
生成和记录成交信息。

### 5. 事件通知
实时推送撮合事件到订阅者。

## 技术架构

### 依赖模块
- orderbook: 订单簿数据结构
- domain: 订单和成交模型
- common: 公共工具

### 被依赖模块
- dex: DEX 主服务
- api/gateway: API 网关

### 数据流
```
新订单 → 订单验证 → 撮合算法 → 生成成交 → 更新订单簿 → 事件推送
```

## API 接口

### 内部接口
```go
type MatchingEngine interface {
    // 撮合订单
    Match(order *Order) ([]*Trade, error)

    // 取消订单
    CancelOrder(orderID string) error

    // 获取订单簿快照
    GetOrderBookSnapshot(pair string) (*OrderBookSnapshot, error)

    // 订阅撮合事件
    SubscribeEvents() <-chan *MatchEvent
}
```

## 配置说明

```yaml
matching:
  # 撮合配置
  tick_size: "0.01"           # 最小价格变动单位
  min_order_size: "10"        # 最小订单数量
  max_order_size: "1000000"   # 最大订单数量

  # 性能配置
  batch_size: 100             # 批量撮合大小
  match_interval: "10ms"      # 撮合间隔

  # 订单簿配置
  max_price_levels: 1000      # 最大价格层级数
  order_book_depth: 50        # 订单簿深度
```

## 部署要求

- 端口: 内部服务
- 副本数: 1 (单实例，通过主从保证高可用)
- 资源限制: CPU 4 核, 内存 8GB
- 内存: 大内存配置 (订单簿在内存中)
- 持久化: 定期快照到 PostgreSQL

## 测试策略

- 单元测试覆盖率: > 95%
- 集成测试:
  - 限价单撮合
  - 市价单撮合
  - 部分成交
  - 订单取消
- 性能测试:
  - 撮合延迟 < 5ms
  - 吞吐量 > 20000 TPS
- 压力测试:
  - 10万订单订单簿
  - 高频下单撤单
- 正确性测试:
  - 价格优先验证
  - 时间优先验证
  - 成交金额准确性

## 参考项目

- [references/vertex/vertex-matching-engine/](../../../../references/vertex/) - Vertex 撮合引擎 ⭐
  - matching_engine.go - 撮合算法实现
  - order_book.go - 订单簿数据结构
  - price_level.go - 价格层级管理

## 相关文档

- [订单簿模块](../orderbook/.claude/CLAUDE.md)
- [DEX 主模块](../.claude/CLAUDE.md)
- [DEX 合约](../../../../contracts/sources/dex/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
