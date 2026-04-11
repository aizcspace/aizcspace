# Community Module - 社区模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅ 功能完整

## 模块概述

社区模块（从 console 移出独立管理）：
- 💬 团队频道
- 🧵 帖子管理
- 🤖 AI Bot
- 📁 文件上传

## 目录结构

```
community/
├── pages/
│   └── communityPage.tsx
├── components/
│   ├── teamSidebar/
│   ├── channelSidebar/
│   ├── channelView/
│   ├── thread/
│   ├── post/
│   ├── bot/
│   └── file-upload/
├── services/
│   └── communityApi.ts
├── store/
│   └── useCommunityStore.ts
└── types/
    └── community.types.ts
```

## 核心类型

```typescript
interface Team {
  id: string;
  name: string;
  display_name: string;
  description?: string;
  status: string;
}

interface Channel {
  id: string;
  team_id: string;
  name: string;
  display_name: string;
  type: 'O' | 'P'; // public/private
  header: string;
  purpose: string;
  last_post_at: number;
  total_msg_count: number;
}

interface Post {
  id: string;
  channel_id: string;
  user_id: string;
  message: string;
  create_at: number;
  update_at: number;
  props: Record<string, any>;
}
```

## API 服务

```typescript
// Teams
GET    /teams
GET    /teams/:teamId
POST   /teams
PUT    /teams/:teamId
DELETE /teams/:teamId

// Channels  
GET    /teams/:teamId/channels
GET    /teams/:teamId/channels/:channelId
POST   /teams/:teamId/channels
PUT    /teams/:teamId/channels/:channelId
DELETE /teams/:teamId/channels/:channelId

// Posts
GET    /teams/:teamId/channels/:channelId/posts
POST   /teams/:teamId/channels/:channelId/posts
PUT    /posts/:postId
DELETE /posts/:postId
```

## 状态管理

使用 Zustand：`useCommunityStore`

```typescript
interface CommunityState {
  teams: Team[];
  currentTeam: Team | null;
  channels: Channel[];
  currentChannel: Channel | null;
  posts: Post[];
  isLoading: boolean;
  error: string | null;
}
```

## 测试

- 49 个测试全部通过 ✅
- 位置：`frontend/src/features/console/community/__tests__/`

## 开发状态

| 子模块 | 状态 |
|--------|------|
| teamSidebar | ✅ |
| channelSidebar | ✅ |
| channelView | ✅ |
| thread | ✅ |
| post | ✅ |
| bot | 🔄 |
| file-upload | ✅ |

---

**最后更新**: 2026-03-29
**版本**: v1.0.0
