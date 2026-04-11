# AD Module - 广告模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

AD 模块负责广告投放管理：
- 📢 广告列表
- 🎯 广告配置
- 📊 投放统计

## 目录结构

```
ad/
├── AdDashboard.tsx
├── AdCreate.tsx
├── AdList.tsx
├── components/
│   ├── AdCard.tsx
│   └── PerformanceChart.tsx
└── hooks/
    └── useAd.ts
```

## 类型

```typescript
interface AdCampaign {
  id: string;
  name: string;
  budget: number;
  spent: number;
  impressions: number;
  clicks: number;
  status: 'active' | 'paused' | 'completed';
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
