# Community 模块根目录

> 版本: v2.1 | 更新: 2026-03-29 | 参考: Mattermost + GAAS Platform

## 模块概述

Community 模块是 GAAS Platform 的社区中心，参考 Mattermost 架构设计，提供类似 Slack/Mattermost 的团队协作体验。

**核心功能**:
- 🏢 **团队/项目系统** - Team → Channel → Post 三级结构
- 💬 **实时消息** - 支持 WebSocket 实时推送
- 🔗 **线程式讨论** - 嵌套回复和 Thread 视图
- 🏷️ **频道分类** - 自定义频道分组和组织
- 👥 **用户状态** - 在线/离线/忙碌状态展示
- 🔔 **通知系统** - 未读数、提及计数
- 🤖 **Bot 系统** - AI Agent、Webhook、Slash Command
- 📁 **文件上传** - 拖拽上传、多文件支持
- 🔍 **搜索** - 消息搜索和过滤
- 🖼️ **文件预览** - 图片/视频预览

---

## 目录结构

```
community/
├── CLAUDE.md                    # 本文档 - 模块总览
├── README.md                    # 功能说明文档
├── index.ts                     # 模块入口导出
│
├── api/                        # API 客户端
│   ├── client.ts               # HTTP 客户端
│   └── websocket.ts             # WebSocket 客户端
│
├── components/                  # UI 组件
│   │
│   ├── team_sidebar/          # 团队侧边栏
│   │   ├── CLAUDE.md
│   │   └── TeamSidebar.tsx
│   │
│   ├── channel_sidebar/        # 频道侧边栏
│   │   ├── CLAUDE.md
│   │   └── ChannelSidebar.tsx
│   │
│   ├── channel_view/           # 频道消息视图
│   │   ├── CLAUDE.md
│   │   └── ChannelView.tsx
│   │
│   ├── thread/                # 线程面板
│   │   ├── CLAUDE.md
│   │   └── ThreadView.tsx
│   │
│   ├── post/                  # 消息组件
│   │   ├── CLAUDE.md
│   │   ├── Post.tsx
│   │   ├── PostList.tsx
│   │   ├── ReactionBar.tsx
│   │   └── EmojiPicker.tsx
│   │
│   ├── bot/                   # Bot 管理
│   │   ├── CLAUDE.md
│   │   ├── BotList.tsx
│   │   └── BotCreateForm.tsx
│   │
│   ├── file-upload/           # 文件上传
│   │   ├── CLAUDE.md
│   │   ├── FileUpload.tsx
│   │   └── FilePreview.tsx
│   │
│   └── search/                # 搜索
│       ├── CLAUDE.md
│       ├── SearchModal.tsx
│       └── SearchResults.tsx
│
├── pages/                      # 页面组件
│   └── CommunityPage.tsx     # 三栏主布局
│
├── services/                   # API 服务
│   └── communityApi.ts        # API 服务 (统一封装)
│
├── store/                      # 状态管理
│   └── communityStore.ts      # Zustand Store
│
├── hooks/                      # 自定义 Hooks
│
├── types/                      # 类型定义
│   └── index.ts              # 所有类型定义 (snake_case)
│
├── docs/                       # 模块文档
│
└── __tests__/                 # 测试
```

---

## 数据模型 (snake_case 风格 - 与后端一致)

```typescript
// types/index.ts 中定义

// Team
interface Team {
  id: string;
  name: string;              // URL 友好名称 (slug)
  display_name: string;       // 显示名称
  type: 'open' | 'invite';
  project_id?: string;
  organization_id: string;
  member_count: number;
  channel_count: number;
  created_at: number;
  updated_at: number;
}

// Channel
interface Channel {
  id: string;
  team_id: string;
  name: string;
  display_name: string;
  type: 'public' | 'private' | 'direct' | 'group';
  purpose?: string;
  category_id?: string;
  unread_count: number;
  mention_count: number;
  is_favorite: boolean;
  created_at: number;
  updated_at: number;
}

// Post
interface Post {
  id: string;
  channel_id: string;
  team_id: string;
  root_id?: string;          // 线程根消息
  parent_id?: string;         // 直接父消息
  message: string;            // Markdown 内容
  type: 'default' | 'system' | 'bot' | 'command';
  user_id: string;
  reply_count: number;
  reactions?: Reaction[];
  files?: FileInfo[];
  created_at: number;
  updated_at: number;
  edit_at: number;
}

// Bot
interface Bot {
  id: string;
  username: string;
  display_name: string;
  type: 'internal' | 'webhook' | 'slash_command' | 'ai_agent';
  description?: string;
  status: 'active' | 'disabled';
  skills?: string[];
  created_at: number;
  updated_at: number;
}
```

---

## 布局结构 (三栏式)

```
┌──────────┬──────────────┬────────────────────────────┐
│ Team     │ Channel     │ Channel View              │
│ Sidebar │ Sidebar     │                          │
│ (56px)  │ (256px)     │ ┌────────────────────────┐ │
│          │             │ │ Channel Header         │ │
│ [G]     │ ▼ 收藏     ├────────────────────────┤ │
│ [A]     │   # ch-1   │ │                      │ │
│ [Q]     │             │ │ PostList              │ │
│          │ ▼ 频道     │ │ (Virtual Scrolling)   │ │
│          │   # general │ │                      │ │
│          │   # dev    │ │                      │ │
│          │             │ ├────────────────────────┤ │
│  + ─    │             │ │ MessageInput          │ │
└──────────┴─────────────┴─┴────────────────────────┘─┘
         56px        256px         剩余宽度
```

---

## 组件层级

```
CommunityPage (主页面容器)
├── TeamSidebar (团队切换)
├── ChannelSidebar (频道列表)
│   └── CategorySection (分类分组)
│       └── ChannelItem (频道项)
├── ChannelView (消息视图)
│   ├── ChannelHeader (频道头部)
│   ├── PostList (消息列表)
│   │   └── Post (单条消息)
│   │       ├── ReactionBar (表情反应)
│   │       └── EmojiPicker (表情选择)
│   └── MessageInput (输入框)
│       └── FileUpload (文件上传)
├── ThreadView (线程面板 - 右侧抽屉)
├── SearchModal (搜索弹窗)
│   └── SearchResults (搜索结果)
└── BotList (Bot 管理)
    └── BotCreateForm (创建表单)
```

---

## API 设计

### HTTP 客户端

```typescript
// api/client.ts
class ApiClient {
  get<T>(path: string, params?: Record<string, unknown>): Promise<T>
  post<T>(path: string, data?: unknown): Promise<T>
  put<T>(path: string, data?: unknown): Promise<T>
  delete(path: string): Promise<void>
}
```

### API 服务

```typescript
// services/communityApi.ts
export const communityApi = {
  team: teamApi,        // 团队 CRUD
  channel: channelApi,   // 频道 CRUD
  post: postApi,        // 消息 CRUD
  search: searchApi,    // 搜索
  bot: botApi,          // Bot 管理
};
```

### WebSocket

```typescript
// api/websocket.ts
class WebSocketClient {
  connect(token: string): void;
  disconnect(): void;
  on(event: string, handler: (data: unknown) => void): void;
  off(event: string): void;
  send(data: unknown): void;
}

// 事件类型
'posted'           // 新消息
'post_edited'      // 消息编辑
'post_deleted'      // 消息删除
'typing'           // 正在输入
'channel_updated'  // 频道更新
'status_change'    // 用户状态变化
```

---

## 状态管理 (Zustand)

```typescript
// store/communityStore.ts
interface CommunityState {
  // 数据
  teams: Team[];
  currentTeam: Team | null;
  channels: Channel[];
  currentChannel: Channel | null;
  posts: Post[];
  users: Map<string, User>;
  categories: ChannelCategory[];

  // UI 状态
  ui: {
    teamSidebarCollapsed: boolean;
    channelSidebarCollapsed: boolean;
    threadPanelOpen: boolean;
    activeThreadId: string | null;
    isLoading: boolean;
    searchQuery: string;
    mobileMenuOpen: boolean;
  };

  // WebSocket 状态
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Map<string, number>;
  };
}
```

---

## 命名规范

| 规范 | 说明 |
|------|------|
| types/ | snake_case (与后端一致) |
| API 服务 | camelCase |
| 组件 Props | camelCase |
| Zustand Store | camelCase |

---

## 开发进度

| 模块 | 文件 | 状态 |
|------|------|------|
| TeamSidebar | team_sidebar/TeamSidebar.tsx | ✅ 完成 |
| ChannelSidebar | channel_sidebar/ChannelSidebar.tsx | ✅ 完成 |
| ChannelView | channel_view/ChannelView.tsx | ✅ 完成 |
| ThreadView | thread/ThreadView.tsx | ✅ 完成 |
| Post/PostList | post/*.tsx | ✅ 完成 |
| ReactionBar | post/ReactionBar.tsx | ✅ 完成 |
| EmojiPicker | post/EmojiPicker.tsx | ✅ 完成 |
| BotList | bot/BotList.tsx | ✅ 完成 |
| BotCreateForm | bot/BotCreateForm.tsx | ✅ 完成 |
| FileUpload | file-upload/FileUpload.tsx | ✅ 完成 |
| FilePreview | file-upload/FilePreview.tsx | ✅ 完成 |
| SearchModal | search/SearchModal.tsx | ✅ 完成 |
| SearchResults | search/SearchResults.tsx | ✅ 完成 |
| HTTP Client | api/client.ts | ✅ 完成 |
| WebSocket | api/websocket.ts | ✅ 完成 |
| API Services | services/communityApi.ts | ✅ 完成 |
| Zustand Store | store/communityStore.ts | ⚠️ 基础完成 |
| 所有组件 CLAUDE.md | components/*/CLAUDE.md | ✅ 完成 |

---

## 相关文档

- [Backend Forum 模块](../../../../backend/internal/forum/CLAUDE.md)
- [Mattermost 参考文档](../../../references/analysis_mattermost_docs.md)
- [ARCHITECTURE_COMMUNITY.md](../../ARCHITECTURE_COMMUNITY.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v2.1.0


## 测试

| 测试文件 | 覆盖范围 |
|----------|----------|
| communityApi.test.ts | API 服务 |
| Post.test.tsx | Post 组件 |
| ReactionBar.test.tsx | ReactionBar 组件 |
| FileUpload.test.tsx | FileUpload 组件 |
| useWebSocket.test.ts | WebSocket Hook |
