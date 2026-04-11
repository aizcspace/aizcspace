# Organization Module - 组织模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Organization 模块负责组织/团队管理：
- 🏢 组织列表
- 👥 成员管理
- ⚙️ 组织设置
- 📊 组织统计

## 目录结构

```
organization/
├── OrganizationPage.tsx
├── OrganizationDetail.tsx
├── MemberManagement.tsx
├── components/
│   ├── OrgCard.tsx
│   ├── MemberList.tsx
│   └── RoleSelector.tsx
└── hooks/
    └── useOrganization.ts
```

## 核心类型

```typescript
interface Organization {
  id: string;
  name: string;
  description?: string;
  logo?: string;
  memberCount: number;
  createdAt: number;
}

interface Member {
  userId: string;
  role: 'owner' | 'admin' | 'member';
  joinedAt: number;
}
```

## API

```typescript
GET  /organizations            # 组织列表
GET  /organizations/:id         # 组织详情
POST /organizations/:id/members # 添加成员
PUT  /members/:userId/role      # 更新角色
DELETE /members/:id              # 移除成员
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
