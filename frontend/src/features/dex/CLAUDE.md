# DEX Module - 去中心化交易所模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

DEX 模块负责去中心化交易：
- 💱 交易对
- 📊 深度图
- 💰 流动性池

## 目录结构

```
dex/
├── DexPage.tsx
├── SwapPage.tsx
├── PoolPage.tsx
├── components/
│   ├── SwapForm.tsx
│   ├── LiquidityPanel.tsx
│   └── PriceChart.tsx
└── hooks/
    └── useDex.ts
```

## 核心类型

```typescript
interface Token {
  address: string;
  symbol: string;
  name: string;
  decimals: number;
  logoURI?: string;
}

interface Pool {
  id: string;
  token0: Token;
  token1: Token;
  reserve0: string;
  reserve1: string;
  fee: number;
}
```

## API

```typescript
GET  /dex/tokens        # 代币列表
GET  /dex/pools         # 流动性池
POST /dex/swap          # 兑换
POST /dex/add-liquidity # 添加流动性
```

**最后更新**: 2026-03-29
