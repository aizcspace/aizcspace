# Launchpad Module - 发射台模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Launchpad 模块负责 GAAS Platform 的项目发射台：
- 🚀 项目展示
- 📋 参与白名单
- 💰 私募/公募
- 📊 代币分发

## 目录结构

```
launchpad/
├── LaunchpadPage.tsx
├── ProjectDetail.tsx
├── AllocationPage.tsx
├── ClaimPage.tsx
└── CLAUDE.md
```

## 核心功能

### LaunchpadPage - 发射台主页

- 项目列表
- 状态筛选
- 时间倒计时

### ProjectDetail - 项目详情

- 项目介绍
- 代币经济学
- 白名单状态

### AllocationPage - 分配页面

- 用户份额
- 解锁计划

### ClaimPage - 认领页面

- 代币认领
- 历史记录

## 类型

```typescript
interface LaunchProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  tokenPrice: string;
  hardCap: string;
  startTime: number;
  endTime: number;
  status: 'upcoming' | 'active' | 'completed';
  participants: number;
  totalRaised: string;
}

interface Allocation {
  userId: string;
  projectId: string;
  allocated: string;
  claimed: string;
  claimable: string;
  unlockSchedule: UnlockEvent[];
}
```

## API

```typescript
// /api/launchpad
GET  /projects           # 项目列表
GET  /projects/:id       # 项目详情
POST /whitelist/apply     # 申请白名单
GET  /allocation/:projectId # 用户份额
POST /claim/:projectId    # 认领代币
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
