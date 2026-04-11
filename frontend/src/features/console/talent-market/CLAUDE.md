# Talent Market Module - 人才市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Talent Market 模块负责人才招聘和自由职业匹配：
- 👤 人才展示
- 💼 项目发布
- 🤝 合作洽谈
- 💰 报价管理

## 目录结构

```
talent-market/
├── TalentMarketPage.tsx         # 人才市场主页
├── TalentDetailPage.tsx          # 人才详情
├── PostProjectPage.tsx           # 发布项目
├── MyProjectsPage.tsx            # 我的项目
├── components/
│   ├── TalentCard.tsx
│   ├── ProjectCard.tsx
│   ├── ProposalForm.tsx
│   └── TalentFilters.tsx
└── hooks/
    └── useTalent.ts
```

## 核心类型

```typescript
interface Talent {
  id: string;
  userId: string;
  title: string;
  skills: string[];
  hourlyRate: number;
  availability: 'available' | 'busy';
  rating: number;
  completedProjects: number;
}

interface Project {
  id: string;
  clientId: string;
  title: string;
  description: string;
  budget: { min: number; max: number };
  skills: string[];
  status: 'open' | 'in_progress' | 'completed';
  proposals: Proposal[];
}
```

## API

```typescript
GET  /talents              # 人才列表
GET  /talents/:id           # 人才详情
GET  /projects             # 项目列表
POST /projects             # 发布项目
POST /projects/:id/proposal # 投递方案
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
