# Agent Market Module - AI Agent 市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Agent Market 模块负责 AI Agent 的展示和交易：
- 🤖 Agent 列表
- ⭐ 评分评论
- 📦 订阅管理

## 目录结构

```
agent-market/
├── AgentMarketPage.tsx
├── AgentDetailPage.tsx
├── components/
│   ├── AgentCard.tsx
│   └── PricingCard.tsx
└── hooks/
    └── useAgentMarket.ts
```

## 类型

```typescript
interface AgentListing {
  id: string;
  name: string;
  description: string;
  pricing: PricingModel;
  rating: number;
  installs: number;
}
```

## API

```typescript
GET /agents              # 列表
GET /agents/:id           # 详情
POST /agents/:id/subscribe # 订阅
```

**最后更新**: 2026-03-29
