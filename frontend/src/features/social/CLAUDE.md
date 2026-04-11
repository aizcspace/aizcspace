# Social Module - 社交模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Social 模块负责社交功能：
- 👥 好友管理
- 💬 动态发布
- 🔔 通知

## 目录结构

```
social/
├── SocialPage.tsx
├── ProfilePage.tsx
├── components/
│   ├── PostCard.tsx
│   └── FriendList.tsx
└── hooks/
    └── useSocial.ts
```

## 类型

```typescript
interface Post {
  id: string;
  content: string;
  likes: number;
  comments: number;
  shares: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
