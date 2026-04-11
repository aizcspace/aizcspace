# Token Economy Module - 代币经济模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Token Economy 模块负责代币经济模型：
- 💎 Token 分配
- 📊 激励机制
- 🗳️ 治理权益

## 目录结构

```
token-economy/
├── TokenEconomyPage.tsx
├── components/
│   ├── TokenChart.tsx
│   ├── VestingSchedule.tsx
│   └── IncentivePanel.tsx
└── hooks/
    └── useTokenEconomy.ts
```

## 核心类型

```typescript
interface TokenAllocation {
  category: string;
  percentage: number;
  amount: string;
  vesting: VestingSchedule;
}

interface VestingSchedule {
  cliff: number;
  duration: number;
  startDate: number;
}
```

**最后更新**: 2026-03-29
