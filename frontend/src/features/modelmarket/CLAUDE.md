# Marketplace Module - 模型市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Marketplace 模块负责 AI 模型的市场展示：
- 🤖 模型列表
- 💰 价格配置
- 📊 使用统计

## 目录结构

```
marketplace/
├── index.tsx
├── MarketplacePage.tsx
├── ModelDetail.tsx
├── PricingConfig.tsx
└── components/
    ├── ModelCard.tsx
    └── PricingBadge.tsx
```

## 类型

```typescript
interface AIModel {
  id: string;
  name: string;
  provider: string;
  pricing: {
    input: number;
    output: number;
    unit: string;
  };
  contextWindow: number;
  capabilities: string[];
}
```

## API

```typescript
GET  /models           # 模型列表
GET  /models/:id        # 模型详情
GET  /models/:id/stats # 使用统计
```

**最后更新**: 2026-03-29
