# Console Module - 控制台模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Console 模块是平台主控制台：
- 📊 工作台首页
- ⚙️ 各种管理功能入口

## 目录结构

```
console/
├── ConsolePage.tsx
├── App.tsx
├── consolePage.tsx
├── index.tsx
├── context/
│   └── ConsoleContext.tsx
├── pages/
│   ├── dashboard/
│   ├── workflows/
│   ├── community/
│   ├── miner/
│   ├── billing/
│   ├── settings/
│   ├── launchpad/
│   ├── token-economy/
│   ├── mcp-market/
│   ├── aizc/
│   ├── agent-market/
│   ├── api-market/
│   ├── api-keys/
│   ├── talent-market/
│   ├── edge-host/
│   ├── monitoring/
│   ├── bridge/
│   └── dev-workbench/
└── routes.tsx
```

## 路由配置

```typescript
{
  path: '/console',
  children: [
    { path: '', element: <ConsolePage /> },
    { path: 'dashboard', element: <DashboardPage /> },
    { path: 'workflows/*', element: <WorkflowsPage /> },
    { path: 'community/*', element: <CommunityPage /> },
    // ...
  ]
}
```

**最后更新**: 2026-03-29
