# Launchpad Module - 发射台模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Launchpad 模块负责项目发射台：
- 🚀 项目展示
- 📊 募资管理
- 🎯 Token 分配

## 目录结构

```
launchpad/
├── LaunchpadPage.tsx
├── ProjectDetail.tsx
├── components/
│   ├── ProjectCard.tsx
│   ├── AllocationChart.tsx
│   └── PurchaseModal.tsx
└── hooks/
    └── useLaunchpad.ts
```

## 核心类型

```typescript
interface Project {
  id: string;
  name: string;
  description: string;
  token: TokenInfo;
  price: string;
  hardCap: string;
  softCap: string;
  startTime: number;
  endTime: number;
  status: 'upcoming' | 'active' | 'ended';
}
```

## API

```typescript
GET  /launchpad/projects
GET  /launchpad/projects/:id
POST /launchpad/projects/:id/purchase
```

**最后更新**: 2026-03-29
