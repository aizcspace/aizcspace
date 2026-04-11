# DEX Module - 去中心化交易所模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

DEX 模块负责 GAAS Platform 的去中心化交易功能：
- 🔄 币币交易
- 📊 订单簿
- 💱 交易对管理
- 📈 价格图表

## 目录结构

```
dex/
├── pages/
│   └── DexPage.tsx
├── components/
│   ├── TradingChart.tsx      # K线图
│   ├── OrderBook.tsx         # 订单簿
│   ├── TradePanel.tsx        # 交易面板
│   └── WalletBalance.tsx     # 钱包余额
├── hooks/
│   └── useDex.ts
└── CLAUDE.md
```

## 核心组件

### TradingChart - K线图表

**功能**：
- 实时价格图表
- 时间周期切换
- 技术指标
- 缩放平移

### OrderBook - 订单簿

**功能**：
- 买入/卖出盘口
- 深度可视化
- 实时更新

### TradePanel - 交易面板

**功能**：
- 市价/限价订单
- 杠杆设置
- 交易确认

## 类型定义

```typescript
interface TradingPair {
  base: string;      // 基础货币
  quote: string;     // 报价货币
  price: string;
  change24h: number;
  volume24h: string;
}

interface Order {
  id: string;
  type: 'limit' | 'market';
  side: 'buy' | 'sell';
  price: string;
  amount: string;
  filled: string;
  status: 'open' | 'filled' | 'cancelled';
}
```

## API

```typescript
// /api/dex
GET  /pairs              // 交易对列表
GET  /pairs/:symbol     // 交易对详情
GET  /orderbook/:symbol  // 订单簿
POST /orders            // 下单
DELETE /orders/:id     // 取消订单
GET  /orders            # 历史订单
```

## 状态管理

```typescript
interface DexState {
  pairs: TradingPair[];
  currentPair: TradingPair | null;
  orderBook: OrderBook;
  openOrders: Order[];
}
```

## 开发进度

| 组件 | 状态 |
|------|------|
| TradingChart | 🔄 |
| OrderBook | 🔄 |
| TradePanel | 🔄 |

**最后更新**: 2026-03-29
**版本**: v1.0.0
