# DEX 模块 - 去中心化交易所

## 模块概述

DEX 模块实现了去中心化交易所功能，基于 Vertex Protocol 改造，支持现货交易、永续合约、订单簿撮合和 AMM 做市。提供高性能的链上交易能力。

**核心特性**:
- 订单簿撮合引擎
- AMM 自动做市商
- 永续合约交易
- 流动性挖矿
- 跨链桥接

## 核心功能

### 1. 订单簿撮合
高性能订单簿撮合引擎，支持限价单和市价单。

**技术实现**:
```go
type MatchingEngine struct {
    orderBooks map[string]*OrderBook
    mu         sync.RWMutex
}

func (e *MatchingEngine) PlaceOrder(order *Order) ([]*Trade, error) {
    book := e.getOrderBook(order.Pair)

    // 撮合订单
    trades := book.Match(order)

    // 更新订单簿
    book.Update(order, trades)

    return trades, nil
}
```

### 2. AMM 做市
自动做市商算法，提供流动性。

**技术实现**:
```go
type AMMPool struct {
    TokenA   string
    TokenB   string
    ReserveA *big.Int
    ReserveB *big.Int
}

func (p *AMMPool) Swap(tokenIn string, amountIn *big.Int) (*big.Int, error) {
    // 计算输出金额 (x * y = k)
    amountOut := p.calculateSwapOutput(tokenIn, amountIn)

    // 更新储备量
    p.updateReserves(tokenIn, amountIn, amountOut)

    return amountOut, nil
}
```

### 3. 永续合约
支持杠杆交易和永续合约。

### 4. 流动性管理
流动性提供者的奖励和管理。

### 5. 风险控制
保证金管理、强平机制、风险参数配置。

## 技术架构

### 依赖模块
- token: 代币管理
- billing: 手续费计费
- contracts/dex: 链上合约
- common: 公共工具

### 被依赖模块
- frontend/dex: DEX 交易界面
- api/gateway: API 网关

### 数据流
```
下单请求 → 订单验证 → 撮合引擎 → 链上结算 → 事件通知
```

## API 接口

### HTTP 接口
```
POST   /api/v1/dex/orders              下单
DELETE /api/v1/dex/orders/:id          撤单
GET    /api/v1/dex/orders              查询订单
GET    /api/v1/dex/orderbook/:pair     查询订单簿
GET    /api/v1/dex/trades              查询成交记录
POST   /api/v1/dex/liquidity/add       添加流动性
POST   /api/v1/dex/liquidity/remove    移除流动性
```

### WebSocket 接口
```
订阅订单簿: {"type": "subscribe", "channel": "orderbook", "pair": "AIZC/USDT"}
订阅成交: {"type": "subscribe", "channel": "trades", "pair": "AIZC/USDT"}
```

## 配置说明

```yaml
dex:
  # 撮合引擎配置
  matching:
    tick_size: "0.01"
    min_order_size: "10"
    max_order_size: "1000000"
  # 手续费配置
  fees:
    maker_fee: "0.001"  # 0.1%
    taker_fee: "0.002"  # 0.2%
  # AMM 配置
  amm:
    swap_fee: "0.003"   # 0.3%
    protocol_fee: "0.0005"  # 0.05%
```

## 部署要求

- 端口: 8083 (HTTP), 8084 (WebSocket)
- 副本数: 3 (高可用)
- 资源限制: CPU 2 核, 内存 4GB
- 数据库: PostgreSQL (订单、成交记录)
- 缓存: Redis (订单簿、实时价格)
- 消息队列: NATS (订单事件)

## 测试策略

- 单元测试覆盖率: > 90%
- 集成测试: 订单撮合、AMM 交换、流动性管理
- 性能测试: 撮合延迟 < 10ms, 吞吐量 > 10000 TPS
- 压力测试: 高并发下单、订单簿深度
- 安全测试: 价格操纵、前置交易、重放攻击

## 参考项目

- [references/vertex/](../../../references/vertex/) - Vertex DEX 协议 ⭐
  - vertex-matching-engine/ - 撮合引擎算法
  - vertex-contracts/ - 智能合约实现
  - vertex-gateway-service/ - 网关服务架构

## 相关文档

- [订单簿模块](./orderbook/.claude/CLAUDE.md)
- [撮合引擎模块](./matching/.claude/CLAUDE.md)
- [DEX 合约](../../../contracts/sources/dex/.claude/CLAUDE.md)
- [前端 DEX 界面](../../../frontend/src/features/console/dex/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
