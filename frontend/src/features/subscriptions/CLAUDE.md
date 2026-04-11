# Subscriptions Module - 订阅模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Subscriptions 模块负责订阅管理：
- 💳 订阅列表
- 📅 续费管理
- 📊 使用统计

## 目录结构

```
subscriptions/
├── SubscriptionsPage.tsx
├── components/
│   ├── PlanCard.tsx
│   └── UsageMeter.tsx
└── hooks/
    └── useSubscriptions.ts
```

## 类型

```typescript
interface Subscription {
  id: string;
  plan: string;
  status: 'active' | 'cancelled' | 'past_due';
  currentPeriodEnd: number;
  usage: number;
  limit: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
