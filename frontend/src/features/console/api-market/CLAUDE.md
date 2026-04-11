# API Market Module - API市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

API Market 模块负责第三方 API 的展示和集成：
- 🔌 API 列表
- 📊 使用统计
- 💰 订阅管理

## 目录结构

```
api-market/
├── APIMarketPage.tsx
├── APIDetailPage.tsx
├── components/
│   ├── APICard.tsx
│   └── PricingTable.tsx
└── hooks/
    └── useAPIMarket.ts
```

## 类型

```typescript
interface APIListing {
  id: string;
  name: string;
  provider: string;
  pricing: { perCall: number };
  rating: number;
  calls: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
