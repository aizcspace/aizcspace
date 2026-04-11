# Forum Module - 论坛模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Forum 模块负责 GAAS Platform 的社区论坛：
- 📝 帖子发布
- 💬 评论互动
- 🏷️ 话题标签
- 🔥 热门排序

## 目录结构

```
forum/
├── ForumHomePage.tsx
├── PostDetail.tsx
├── CreatePostPage.tsx
├── components/
│   ├── PostCard.tsx
│   ├── CommentList.tsx
│   └── TagFilter.tsx
└── hooks/
    └── useForum.ts
```

## 类型

```typescript
interface ForumPost {
  id: string;
  title: string;
  content: string;
  author: User;
  tags: string[];
  views: number;
  likes: number;
  comments: number;
  createdAt: number;
  updatedAt: number;
}

interface Comment {
  id: string;
  postId: string;
  content: string;
  author: User;
  parentId?: string;
  replies?: Comment[];
}
```

## API

```typescript
GET  /posts         # 帖子列表
POST /posts          # 创建帖子
GET  /posts/:id     # 帖子详情
POST /posts/:id/like # 点赞
GET  /posts/:id/comments # 评论列表
```

**最后更新**: 2026-03-29
