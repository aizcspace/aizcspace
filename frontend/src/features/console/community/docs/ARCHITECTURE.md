# Community 模块架构设计文档

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost 架构 + GAAS Platform

---

## 目录

1. [系统架构概览](#1-系统架构概览)
2. [数据模型设计](#2-数据模型设计)
3. [组件层次结构](#3-组件层次结构)
4. [状态管理策略](#4-状态管理策略)
5. [API 设计规范](#5-api-设计规范)
6. [WebSocket 实时通信](#6-websocket-实时通信)
7. [性能优化策略](#7-性能优化策略)
8. [与 Mattermost 架构对比](#8-与-mattermost-架构对比)

---

## 1. 系统架构概览

### 1.1 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              Community Module 架构                               │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │                           Frontend Layer                                │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌────────────────┐  │   │
│  │  │ TeamSidebar │  │ChannelSidebar│  │ ChannelView │  │  ThreadPanel   │  │   │
│  │  │  (56px)     │  │   (256px)   │  │  (flex-1)   │  │  (400px可选)   │  │   │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └────────────────┘  │   │
│  │                                                                           │   │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │   │
│  │  │                        Component Layer                               │  │   │
│  │  │  PostList, Post, MessageInput, EmojiPicker, FileUpload, Search...    │  │   │
│  │  └─────────────────────────────────────────────────────────────────────┘  │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────┴─────────────────────────────────────┐   │
│  │                           State Management Layer                         │   │
│  │                                                                          │   │
│  │   ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐     │   │
│  │   │  Zustand Store  │    │   TanStack Query │    │  WebSocket Hook │     │   │
│  │   │  (Client State) │    │  (Server State)  │    │  (Real-time)    │     │   │
│  │   │                 │    │                  │    │                 │     │   │
│  │   │ • teams         │    │ • useTeams()     │    │ • useWebSocket  │     │   │
│  │   │ • channels      │    │ • useChannels()  │    │ • wsClient      │     │   │
│  │   │ • posts         │    │ • usePosts()     │    │ • Event handlers│     │   │
│  │   │ • users         │    │ • useSendPost()  │    │                 │     │   │
│  │   │ • ui state      │    │ • Optimistic UI  │    │                 │     │   │
│  │   └─────────────────┘    └─────────────────┘    └─────────────────┘     │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────┴─────────────────────────────────────┐   │
│  │                              API Layer                                   │   │
│  │                                                                          │   │
│  │   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐    │   │
│  │   │  teamApi    │  │ channelApi  │  │  postApi    │  │  userApi    │    │   │
│  │   │             │  │             │  │             │  │             │    │   │
│  │   │ getTeams()  │  │ getChannels │  │ getPosts()  │  │ getMe()     │    │   │
│  │   │ createTeam()│  │ joinChannel │  │ createPost()│  │ updateStatus│    │   │
│  │   └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘    │   │
│  │                                                                          │   │
│  │   ┌─────────────────────────────────────────────────────────────────┐   │   │
│  │   │                     apiClient (axios wrapper)                  │   │   │
│  │   │  Base URL: /api/v1/community                                    │   │   │
│  │   │  Auth: Bearer Token                                            │   │   │
│  │   │  Interceptors: Error handling, Retry logic                     │   │   │
│  │   └─────────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                      │                                          │
│  ┌───────────────────────────────────┴─────────────────────────────────────┐   │
│  │                          Backend API (Go)                                │   │
│  │                                                                          │   │
│  │   POST /api/v1/community/teams         GET /api/v1/community/teams/:id  │   │
│  │   POST /api/v1/community/channels      GET /api/v1/community/channels   │   │
│  │   POST /api/v1/community/posts         GET /api/v1/community/posts      │   │
│  │   WS  /api/v1/community/ws             (WebSocket for real-time)        │   │
│  │                                                                          │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 模块边界

```typescript
// 模块入口: src/features/console/community/index.ts

// 类型定义
export * from './types';

// 状态管理
export { useCommunityStore } from './store/communityStore';

// Hooks
export { useWebSocket } from './hooks/useWebSocket';

// 服务
export { communityApi } from './services/communityApi';

// 页面
export { CommunityPage } from './pages/CommunityPage';
export { UserProfilePage } from './pages/UserProfilePage';

// 组件
export {
  TeamSidebar,
  ChannelSidebar,
  ChannelView,
  Post,
  PostList,
  ReactionBar,
  EmojiPicker,
  ThreadView,
  // ...
} from './components';
```

---

## 2. 数据模型设计

### 2.1 核心实体关系

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              Entity Relationship                                 │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌──────────────┐         1:N         ┌──────────────┐                         │
│  │     Team     │─────────────────────│   Channel    │                         │
│  │              │                     │              │                         │
│  │ - id: ID     │                     │ - id: ID     │                         │
│  │ - name       │                     │ - team_id    │                         │
│  │ - display_name│                    │ - name       │                         │
│  │ - type       │                     │ - type       │                         │
│  │ - project_id │                     │ - purpose    │                         │
│  └──────────────┘                     └──────┬───────┘                         │
│         │                                    │                                  │
│         │ 1:N                                │ 1:N                              │
│         │                                    │                                  │
│         ▼                                    ▼                                  │
│  ┌──────────────┐                     ┌──────────────┐                         │
│  │  TeamMember  │                     │     Post     │                         │
│  │              │                     │              │                         │
│  │ - user_id    │                     │ - id: ID     │                         │
│  │ - role       │                     │ - channel_id │                         │
│  │ - notify_props│                    │ - user_id    │                         │
│  └──────────────┘                     │ - message    │                         │
│         │                             │ - type       │                         │
│         │                             │ - root_id    │ ──────┐                 │
│         └─────────────────────────────│ - parent_id  │       │                 │
│                  N:1                  │ - reply_count│       │ 1:N             │
│                                       └──────┬───────┘       │                 │
│                                              │               │                 │
│                                              │ N:1           ▼                 │
│                                              │         ┌──────────────┐        │
│                                              │         │    Thread    │        │
│                                              │         │              │        │
│                                              │         │ - reply_count│        │
│                                              │         │ - participants│       │
│                                              │         │ - is_following│       │
│                                              │         └──────────────┘        │
│                                              │                                  │
│                                              ▼                                  │
│                                       ┌──────────────┐                         │
│                                       │   Reaction   │                         │
│                                       │              │                         │
│                                       │ - post_id    │                         │
│                                       │ - user_id    │                         │
│                                       │ - emoji_name │                         │
│                                       └──────────────┘                         │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 类型定义

```typescript
// types/index.ts

// 基础类型
export type ID = string;
export type Timestamp = number;

// ==================== Team ====================
export interface Team {
  id: ID;
  name: string;              // URL slug
  display_name: string;      // 显示名称
  description?: string;
  type: 'open' | 'invite';
  project_id?: string;
  organization_id: string;
  member_count: number;
  channel_count: number;
  channels?: Channel[];
  created_at: Timestamp;
  updated_at: Timestamp;
}

// ==================== Channel ====================
export interface Channel {
  id: ID;
  team_id: ID;
  name: string;
  display_name: string;
  description?: string;
  type: 'public' | 'private' | 'direct' | 'group';
  purpose?: string;
  category_id?: ID;
  member_count: number;
  total_msg_count: number;
  last_post_at?: Timestamp;
  // 前端计算字段
  unread_count: number;
  mention_count: number;
  is_favorite: boolean;
  created_at: Timestamp;
  updated_at: Timestamp;
}

// ==================== Post ====================
export interface Post {
  id: ID;
  channel_id: ID;
  team_id: ID;
  message: string;
  type: 'default' | 'system' | 'bot' | 'command';
  // 线程关系
  root_id?: ID;
  parent_id?: ID;
  // 作者
  user_id: ID;
  author?: User;             // 前端填充
  // Bot 特有
  bot_id?: ID;
  // 扩展
  props?: Record<string, unknown>;
  // 统计
  reply_count: number;
  // 关联
  reactions?: Reaction[];
  files?: FileInfo[];
  // 时间戳
  create_at: Timestamp;
  update_at: Timestamp;
  edit_at: Timestamp;
}

// ==================== User ====================
export interface User {
  id: ID;
  username: string;
  email: string;
  nickname?: string;
  display_name?: string;
  avatar?: string;
  bio?: string;
  status: 'online' | 'away' | 'dnd' | 'offline';
  is_bot: boolean;
  role?: 'user' | 'admin' | 'system';
  create_at: Timestamp;
  update_at: Timestamp;
  last_activity_at?: Timestamp;
}

// ==================== Thread ====================
export interface Thread {
  id: ID;                    // 与 root post id 相同
  channel_id: ID;
  reply_count: number;
  last_reply_at: Timestamp;
  participants: string[];
  is_following: boolean;
  unread_replies: number;
  last_viewed_at?: Timestamp;
  posts?: Post[];
}

// ==================== Reaction ====================
export interface Reaction {
  id?: number;
  post_id: ID;
  user_id: ID;
  emoji_name: string;        // :thumbsup: :heart:
  create_at: Timestamp;
}
```

### 2.3 状态树设计

```typescript
// 完整的状态树结构

interface CommunityState {
  // ===== 数据层 =====
  teams: Team[];
  currentTeam: Team | null;

  channels: Channel[];
  currentChannel: Channel | null;

  posts: Post[];
  threadPosts: Post[];       // 当前线程的消息

  users: Map<ID, User>;      // 用户缓存
  categories: ChannelCategory[];

  // ===== UI 状态层 =====
  ui: {
    teamSidebarCollapsed: boolean;
    channelSidebarCollapsed: boolean;
    threadPanelOpen: boolean;
    activeThreadId: ID | null;
    isLoading: boolean;
    searchQuery: string;
    mobileMenuOpen: boolean;
  };

  // ===== WebSocket 状态层 =====
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Map<ID, number>;  // channelId -> timestamp
  };
}
```

---

## 3. 组件层次结构

### 3.1 组件树

```
CommunityPage (主页面容器)
│
├── TeamSidebar (左侧团队栏 - 56px固定宽度)
│   ├── TeamButton[] (团队图标按钮)
│   │   ├── Avatar
│   │   └── UnreadBadge
│   └── AddTeamButton
│
├── ChannelSidebar (频道栏 - 256px可变宽度)
│   ├── SidebarHeader (团队名称)
│   ├── CategorySection[] (分类分组)
│   │   ├── CategoryHeader (分类标题 + 展开/折叠)
│   │   └── ChannelButton[] (频道按钮)
│   │       ├── ChannelIcon (# / 🔒)
│   │       ├── ChannelName
│   │       └── UnreadBadge
│   └── CreateChannelButton
│
├── ChannelView (消息视图 - 自适应宽度)
│   ├── ChannelHeader (频道头部)
│   │   ├── ChannelTitle (图标 + 名称 + 描述)
│   │   └── HeaderActions (搜索/成员/设置)
│   │
│   ├── PostList (消息列表 - 虚拟滚动)
│   │   ├── DateSeparator (日期分隔线)
│   │   └── Post[] (单条消息)
│   │       ├── PostHeader (头像/用户名/时间)
│   │       ├── PostContent (消息内容)
│   │       ├── AttachmentList (附件)
│   │       ├── ReactionBar (表情反应)
│   │       ├── ThreadPreview (线程预览)
│   │       └── PostActions (操作菜单)
│   │
│   └── MessageInput (输入框)
│       ├── FileUpload (文件上传)
│       ├── Textarea (输入区域)
│       ├── EmojiPicker (表情选择)
│       └── SendButton
│
└── ThreadView (线程面板 - 右侧抽屉 400px)
    ├── ThreadHeader (线程头部 + 关闭按钮)
    ├── ThreadPostList (线程消息列表)
    └── ThreadReplyInput (回复输入框)
```

### 3.2 组件 Props 接口

```typescript
// TeamSidebar
interface TeamSidebarProps {
  teams: Team[];
  currentTeam: Team | null;
  onTeamSelect: (team: Team) => void;
  onCreateTeam: () => void;
}

// ChannelSidebar
interface ChannelSidebarProps {
  team: Team;
  channels: Channel[];
  categories: ChannelCategory[];
  currentChannel: Channel | null;
  onChannelSelect: (channel: Channel) => void;
  onCreateChannel: () => void;
}

// ChannelView
interface ChannelViewProps {
  channel: Channel;
  posts: Post[];
  currentUser: User;
  isLoading?: boolean;
  hasMore?: boolean;
  onLoadMore?: () => void;
  onSendMessage: (message: string, files?: File[]) => void;
  onReply: (postId: string) => void;
  onReact: (postId: string, emoji: string) => void;
  onEdit: (post: Post) => void;
  onDelete: (postId: string) => void;
  onThreadClick: (postId: string) => void;
}

// Post
interface PostProps {
  post: Post;
  currentUserId: string;
  isReply?: boolean;
  onReply: () => void;
  onReact: (emoji: string) => void;
  onEdit: () => void;
  onDelete: () => void;
  onThreadClick: () => void;
}

// ThreadView
interface ThreadViewProps {
  rootPost: Post;
  replies: Post[];
  isOpen: boolean;
  onClose: () => void;
  onReply: (message: string) => void;
}
```

---

## 4. 状态管理策略

### 4.1 双状态管理方案

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                          State Management Strategy                               │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────┐    ┌─────────────────────────────┐            │
│  │    TanStack Query           │    │       Zustand Store         │            │
│  │    (Server State)           │    │      (Client State)         │            │
│  │                             │    │                             │            │
│  │  • 服务端数据缓存            │    │  • UI 状态                  │            │
│  │  • 自动重验证               │    │  • 临时数据                 │            │
│  │  • 乐观更新                 │    │  • WebSocket 连接状态        │            │
│  │  • 分页/无限滚动            │    │  • 用户输入草稿              │            │
│  │                             │    │                             │            │
│  │  Hooks:                     │    │  Hooks:                     │            │
│  │  • useTeams()               │    │  • useCommunityStore()      │            │
│  │  • useChannels()            │    │  • 直接访问/修改状态         │            │
│  │  • usePosts()               │    │                             │            │
│  │  • useCreatePost()          │    │  持久化: localStorage        │            │
│  │  • useUpdatePost()          │    │  DevTools: Redux DevTools    │            │
│  │                             │    │                             │            │
│  └─────────────────────────────┘    └─────────────────────────────┘            │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 4.2 Zustand Store 实现

```typescript
// store/communityStore.ts

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface CommunityState {
  // 数据
  teams: Team[];
  currentTeam: Team | null;
  channels: Channel[];
  currentChannel: Channel | null;
  posts: Post[];
  users: Map<ID, User>;
  categories: ChannelCategory[];

  // UI 状态
  ui: {
    teamSidebarCollapsed: boolean;
    channelSidebarCollapsed: boolean;
    threadPanelOpen: boolean;
    activeThreadId: ID | null;
    isLoading: boolean;
    searchQuery: string;
  };

  // WebSocket 状态
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Map<ID, number>;
  };
}

interface CommunityActions {
  // 团队操作
  setTeams: (teams: Team[]) => void;
  setCurrentTeam: (team: Team | null) => void;
  addTeam: (team: Team) => void;
  updateTeam: (team: Team) => void;

  // 频道操作
  setChannels: (channels: Channel[]) => void;
  setCurrentChannel: (channel: Channel | null) => void;
  addChannel: (channel: Channel) => void;
  updateChannel: (channel: Channel) => void;
  updateChannelUnread: (channelId: ID, unreadCount: number, mentionCount: number) => void;

  // 消息操作
  setPosts: (posts: Post[]) => void;
  addPost: (post: Post) => void;
  updatePost: (post: Post) => void;
  removePost: (postId: ID) => void;

  // 分类操作
  setCategories: (categories: ChannelCategory[]) => void;
  updateCategory: (category: ChannelCategory) => void;

  // 用户操作
  setUser: (user: User) => void;
  getUser: (userId: ID) => User | undefined;

  // UI 操作
  setTeamSidebarCollapsed: (collapsed: boolean) => void;
  setChannelSidebarCollapsed: (collapsed: boolean) => void;
  setThreadPanelOpen: (open: boolean) => void;
  setActiveThreadId: (id: ID | null) => void;
  setIsLoading: (loading: boolean) => void;

  // WebSocket 操作
  setWsConnected: (connected: boolean) => void;
  addTypingUser: (channelId: ID, userId: ID) => void;
  removeTypingUser: (channelId: ID) => void;

  // 重置
  reset: () => void;
}

export const useCommunityStore = create<CommunityState & CommunityActions>()(
  devtools(
    persist(
      (set, get) => ({
        // 初始状态
        teams: [],
        currentTeam: null,
        channels: [],
        currentChannel: null,
        posts: [],
        users: new Map(),
        categories: [],
        ui: {
          teamSidebarCollapsed: false,
          channelSidebarCollapsed: false,
          threadPanelOpen: false,
          activeThreadId: null,
          isLoading: false,
          searchQuery: '',
        },
        ws: {
          connected: false,
          reconnecting: false,
          lastPingAt: 0,
          typingUsers: new Map(),
        },

        // Actions 实现...
        setTeams: (teams) => set({ teams }, false, 'setTeams'),
        setCurrentTeam: (team) => set({ currentTeam: team }, false, 'setCurrentTeam'),
        // ... 其他 actions

        reset: () => set({
          teams: [],
          currentTeam: null,
          channels: [],
          currentChannel: null,
          posts: [],
          // 保留 UI 设置
          ui: { ...get().ui, isLoading: false },
        }, false, 'reset'),
      }),
      {
        name: 'community-storage',
        partialize: (state) => ({
          // 只持久化 UI 设置
          ui: {
            teamSidebarCollapsed: state.ui.teamSidebarCollapsed,
            channelSidebarCollapsed: state.ui.channelSidebarCollapsed,
          },
        }),
      }
    ),
    { name: 'CommunityStore' }
  )
);
```

### 4.3 TanStack Query Hooks

```typescript
// hooks/useCommunityQueries.ts

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { communityApi } from '../services/communityApi';

// ===== 查询 Hooks =====

export function useTeams() {
  return useQuery({
    queryKey: ['community', 'teams'],
    queryFn: () => communityApi.team.getTeams(),
    staleTime: 5 * 60 * 1000, // 5分钟
  });
}

export function useChannels(teamId: string | undefined) {
  return useQuery({
    queryKey: ['community', 'channels', teamId],
    queryFn: () => communityApi.channel.getChannels(teamId!),
    enabled: !!teamId,
    staleTime: 60 * 1000, // 1分钟
  });
}

export function usePosts(channelId: string | undefined) {
  return useQuery({
    queryKey: ['community', 'posts', channelId],
    queryFn: () => communityApi.post.getPosts(channelId!, { perPage: 60 }),
    enabled: !!channelId,
    staleTime: 30 * 1000, // 30秒
  });
}

// ===== 变更 Hooks =====

export function useCreatePost() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ channelId, message }: { channelId: string; message: string }) =>
      communityApi.post.createPost(channelId, { message }),

    // 乐观更新
    onMutate: async ({ channelId, message }) => {
      await queryClient.cancelQueries({ queryKey: ['community', 'posts', channelId] });

      const previousPosts = queryClient.getQueryData<Post[]>(
        ['community', 'posts', channelId]
      );

      const optimisticPost: Post = {
        id: `temp-${Date.now()}`,
        channel_id: channelId,
        message,
        type: 'default',
        user_id: 'current-user',
        reply_count: 0,
        create_at: Date.now(),
        update_at: Date.now(),
        edit_at: 0,
      };

      queryClient.setQueryData(
        ['community', 'posts', channelId],
        (old: Post[] = []) => [...old, optimisticPost]
      );

      return { previousPosts, optimisticPost };
    },

    onError: (err, { channelId }, context) => {
      if (context?.previousPosts) {
        queryClient.setQueryData(
          ['community', 'posts', channelId],
          context.previousPosts
        );
      }
    },

    onSettled: (data, error, { channelId }) => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'posts', channelId],
      });
    },
  });
}

export function useAddReaction() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ postId, emojiName }: { postId: string; emojiName: string }) =>
      communityApi.post.addReaction(postId, emojiName),

    onMutate: async ({ postId, emojiName }) => {
      // 乐观更新反应
      const channelId = getChannelIdFromPostId(postId);
      await queryClient.cancelQueries({ queryKey: ['community', 'posts', channelId] });

      const previousPosts = queryClient.getQueryData<Post[]>(
        ['community', 'posts', channelId]
      );

      queryClient.setQueryData(
        ['community', 'posts', channelId],
        (old: Post[] = []) =>
          old.map((post) =>
            post.id === postId
              ? {
                  ...post,
                  reactions: [
                    ...(post.reactions || []),
                    {
                      post_id: postId,
                      user_id: 'current-user',
                      emoji_name: emojiName,
                      create_at: Date.now(),
                    },
                  ],
                }
              : post
          )
      );

      return { previousPosts };
    },

    onError: (err, { postId }, context) => {
      const channelId = getChannelIdFromPostId(postId);
      if (context?.previousPosts) {
        queryClient.setQueryData(
          ['community', 'posts', channelId],
          context.previousPosts
        );
      }
    },
  });
}
```

---

## 5. API 设计规范

### 5.1 REST API 端点

```typescript
// API 端点规范

const API_BASE = '/api/v1/community';

// ==================== Team API ====================
GET    /teams                          // 团队列表
POST   /teams                          // 创建团队
GET    /teams/:id                      // 团队详情
PUT    /teams/:id                      // 更新团队
DELETE /teams/:id                      // 删除团队
GET    /teams/:id/members              // 团队成员
POST   /teams/:id/members              // 添加成员
DELETE /teams/:id/members/:userId      // 移除成员
GET    /teams/:id/channels             // 团队频道列表
GET    /teams/:id/categories           // 团队分类列表
GET    /teams/:id/stats                // 团队统计

// ==================== Channel API ====================
GET    /channels/:id                   // 频道详情
PUT    /channels/:id                   // 更新频道
DELETE /channels/:id                   // 删除频道
POST   /channels/:id/members           // 加入频道
DELETE /channels/:id/members/me        // 离开频道
GET    /channels/:id/members           // 频道成员
POST   /channels/:id/read              // 标记已读
GET    /channels/:id/unread            // 未读数
GET    /channels/:id/posts             // 频道消息列表

// ==================== Post API ====================
GET    /posts/:id                      // 消息详情
PUT    /posts/:id                      // 编辑消息
DELETE /posts/:id                      // 删除消息
GET    /posts/:id/thread               // 获取线程
POST   /posts/:id/reply                // 回复消息
POST   /posts/:id/reactions            // 添加反应
DELETE /posts/:id/reactions/:emojiName // 移除反应

// ==================== User API ====================
GET    /users/me                       // 当前用户
PUT    /users/me                       // 更新用户
PUT    /users/me/status                // 更新状态
GET    /users/me/channels              // 我的频道
GET    /users/me/teams                 // 我的团队
GET    /users/:id                      // 用户详情
GET    /users/:id/posts                // 用户消息
GET    /users/:id/threads              // 用户线程

// ==================== Search API ====================
GET    /search?q=...&team_id=...       // 搜索消息
```

### 5.2 API 响应格式

```typescript
// 标准响应格式

interface ApiResponse<T> {
  success: boolean;
  data: T;
  error?: {
    code: string;
    message: string;
  };
  meta?: {
    timestamp: number;
    requestId: string;
  };
}

// 分页响应
interface PaginatedResponse<T> {
  success: boolean;
  data: T[];
  pagination: {
    total: number;
    page: number;
    perPage: number;
    hasMore: boolean;
    nextCursor?: string;
    prevCursor?: string;
  };
}

// 错误响应
interface ErrorResponse {
  success: false;
  error: {
    code: string;
    message: string;
    details?: Record<string, string[]>;
  };
}
```

### 5.3 API 服务实现

```typescript
// services/communityApi.ts

import { apiClient } from './api/client';

export const teamApi = {
  getTeams: async (): Promise<Team[]> => {
    const response = await apiClient.get<{ teams: Team[] }>('/teams');
    return response.teams;
  },

  getTeam: async (teamId: string): Promise<Team> => {
    return apiClient.get<Team>(`/teams/${teamId}`);
  },

  createTeam: async (data: Partial<Team>): Promise<Team> => {
    return apiClient.post<Team>('/teams', data);
  },

  updateTeam: async (teamId: string, data: Partial<Team>): Promise<Team> => {
    return apiClient.put<Team>(`/teams/${teamId}`, data);
  },

  deleteTeam: async (teamId: string): Promise<void> => {
    return apiClient.delete(`/teams/${teamId}`);
  },

  getMembers: async (teamId: string): Promise<User[]> => {
    const response = await apiClient.get<{ members: User[] }>(`/teams/${teamId}/members`);
    return response.members;
  },
};

export const channelApi = {
  getChannels: async (teamId: string): Promise<Channel[]> => {
    const response = await apiClient.get<{ channels: Channel[] }>(`/teams/${teamId}/channels`);
    return response.channels;
  },

  getChannel: async (channelId: string): Promise<Channel> => {
    return apiClient.get<Channel>(`/channels/${channelId}`);
  },

  createChannel: async (data: Partial<Channel>): Promise<Channel> => {
    return apiClient.post<Channel>('/channels', data);
  },

  markAsRead: async (channelId: string): Promise<void> => {
    return apiClient.post(`/channels/${channelId}/read`);
  },
};

export const postApi = {
  getPosts: async (
    channelId: string,
    params?: PaginationParams
  ): Promise<PaginatedResponse<Post>> => {
    const response = await apiClient.get<{
      posts: Post[];
      has_more: boolean;
    }>(`/channels/${channelId}/posts`, { params });

    return {
      data: response.posts,
      total: response.posts.length,
      page: params?.page || 1,
      perPage: params?.perPage || 60,
      hasMore: response.has_more,
    };
  },

  createPost: async (channelId: string, data: Partial<Post>): Promise<Post> => {
    return apiClient.post<Post>(`/channels/${channelId}/posts`, data);
  },

  updatePost: async (postId: string, data: Partial<Post>): Promise<Post> => {
    return apiClient.put<Post>(`/posts/${postId}`, data);
  },

  deletePost: async (postId: string): Promise<void> => {
    return apiClient.delete(`/posts/${postId}`);
  },

  addReaction: async (postId: string, emojiName: string): Promise<void> => {
    return apiClient.post(`/posts/${postId}/reactions`, { emoji_name: emojiName });
  },

  removeReaction: async (postId: string, emojiName: string): Promise<void> => {
    return apiClient.delete(`/posts/${postId}/reactions/${encodeURIComponent(emojiName)}`);
  },
};

export const communityApi = {
  team: teamApi,
  channel: channelApi,
  post: postApi,
  user: userApi,
  category: categoryApi,
  search: searchApi,
  bot: botApi,
  file: fileApi,
};
```

---

## 6. WebSocket 实时通信

### 6.1 WebSocket 架构

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         WebSocket Architecture                                   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────┐              ┌─────────────────────┐                  │
│  │    Frontend         │              │    Backend (Go)     │                  │
│  │                     │              │                     │                  │
│  │  ┌───────────────┐  │   WebSocket   │  ┌───────────────┐  │                  │
│  │  │  useWebSocket │◄─┼──────────────►│  │   WebSocket   │  │                  │
│  │  │    Hook       │  │   /ws?token   │  │   Handler     │  │                  │
│  │  └───────┬───────┘  │              │  └───────┬───────┘  │                  │
│  │          │          │              │          │          │                  │
│  │  ┌───────▼───────┐  │              │  ┌───────▼───────┐  │                  │
│  │  │   wsClient    │  │              │  │   Hub/Router  │  │                  │
│  │  │               │  │              │  │               │  │                  │
│  │  │ • connect()   │  │              │  │ • Register    │  │                  │
│  │  │ • disconnect()│  │              │  │ • Broadcast   │  │                  │
│  │  │ • on()        │  │              │  │ • Room管理    │  │                  │
│  │  │ • emit()      │  │              │  │               │  │                  │
│  │  └───────────────┘  │              │  └───────────────┘  │                  │
│  │                     │              │                     │                  │
│  └─────────────────────┘              └─────────────────────┘                  │
│                                                                                 │
│  Events:                                                                        │
│  ├── Client -> Server: subscribe, unsubscribe, typing, status_update           │
│  └── Server -> Client: posted, post_edited, post_deleted, status_change, ...   │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 6.2 WebSocket 事件类型

```typescript
// WebSocket 事件类型定义

type WebSocketEventType =
  // 消息相关
  | 'posted'              // 新消息
  | 'post_edited'         // 消息编辑
  | 'post_deleted'        // 消息删除

  // 频道相关
  | 'channel_viewed'      // 频道已读
  | 'channel_updated'     // 频道更新
  | 'channel_deleted'     // 频道删除

  // 用户相关
  | 'new_user'            // 新用户
  | 'user_added'          // 用户加入
  | 'user_removed'        // 用户离开
  | 'user_updated'        // 用户更新
  | 'status_change'       // 状态变化

  // 交互相关
  | 'typing'              // 正在输入
  | 'reaction_added'      // 表情添加
  | 'reaction_removed'    // 表情移除

  // 线程相关
  | 'thread_updated'      // 线程更新
  | 'thread_follow_changed' // 关注状态变化

  // 系统相关
  | 'hello'               // 连接成功
  | 'pong';               // 心跳响应

interface WebSocketEvent {
  event: WebSocketEventType;
  data: Record<string, unknown>;
  broadcast: {
    omit_users?: Record<string, boolean>;  // 不发送给这些用户
    user_id?: string;
    channel_id?: string;
    team_id?: string;
  };
  seq: number;              // 序列号用于确认
  timestamp: number;
}
```

### 6.3 WebSocket Hook 实现

```typescript
// hooks/useWebSocket.ts

import { useEffect, useCallback, useRef } from 'react';
import { wsClient } from '../api/websocket';
import { useCommunityStore } from '../store/communityStore';

interface UseWebSocketOptions {
  token: string;
  onConnect?: () => void;
  onDisconnect?: () => void;
  onError?: (error: Event) => void;
}

export function useWebSocket({ token, onConnect, onDisconnect }: UseWebSocketOptions) {
  const {
    setWsConnected,
    setWsReconnecting,
    addPost,
    updatePost,
    removePost,
    updateChannel,
    addTypingUser,
    removeTypingUser,
    setUser,
    currentChannel,
  } = useCommunityStore();

  const unsubscribeRef = useRef<(() => void)[]>([]);

  const connect = useCallback(() => {
    if (!token) return;

    wsClient.connect(token);

    // 订阅事件
    const unsubPosted = wsClient.on('posted', (data) => {
      const post = data.post as Post;
      if (post && post.channel_id === currentChannel?.id) {
        addPost(post);
      }
    });

    const unsubPostEdited = wsClient.on('post_edited', (data) => {
      const post = data.post as Post;
      if (post) updatePost(post);
    });

    const unsubPostDeleted = wsClient.on('post_deleted', (data) => {
      const postId = data.post_id as string;
      if (postId) removePost(postId);
    });

    const unsubTyping = wsClient.on('typing', (data) => {
      const channelId = data.channel_id as string;
      const userId = data.user_id as string;
      if (channelId && userId) {
        addTypingUser(channelId, userId);
        setTimeout(() => removeTypingUser(channelId), 3000);
      }
    });

    const unsubStatusChange = wsClient.on('status_change', (data) => {
      const user = data.user as User;
      if (user) setUser(user);
    });

    const unsubHello = wsClient.on('hello', () => {
      setWsConnected(true);
      onConnect?.();
      if (currentChannel) {
        wsClient.subscribeChannel(currentChannel.id);
      }
    });

    const unsubDisconnect = wsClient.on('disconnect', () => {
      setWsConnected(false);
      onDisconnect?.();
    });

    unsubscribeRef.current = [
      unsubPosted,
      unsubPostEdited,
      unsubPostDeleted,
      unsubTyping,
      unsubStatusChange,
      unsubHello,
      unsubDisconnect,
    ];
  }, [token, currentChannel?.id]);

  const disconnect = useCallback(() => {
    unsubscribeRef.current.forEach((unsub) => unsub());
    unsubscribeRef.current = [];
    wsClient.disconnect();
  }, []);

  useEffect(() => {
    connect();
    return () => disconnect();
  }, [connect, disconnect]);

  // 频道切换时重新订阅
  useEffect(() => {
    if (currentChannel && wsClient.connected) {
      wsClient.subscribeChannel(currentChannel.id);
    }
  }, [currentChannel?.id]);

  return {
    connected: wsClient.connected,
    sendTyping: wsClient.sendTyping.bind(wsClient),
    updateStatus: wsClient.updateStatus.bind(wsClient),
  };
}
```

### 6.4 WebSocket 客户端实现

```typescript
// api/websocket.ts

import type { WebSocketEvent, WebSocketEventType } from '../types';

type EventHandler = (data: Record<string, unknown>) => void;

class WebSocketClient {
  private ws: WebSocket | null = null;
  private handlers: Map<WebSocketEventType, EventHandler[]> = new Map();
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 3000;
  private token: string = '';
  public connected = false;

  connect(token: string) {
    this.token = token;
    const wsUrl = `${import.meta.env.VITE_WS_URL}/community/ws?token=${token}`;

    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      this.connected = true;
      this.reconnectAttempts = 0;
      console.log('[WebSocket] Connected');
    };

    this.ws.onmessage = (event) => {
      try {
        const wsEvent: WebSocketEvent = JSON.parse(event.data);
        this.handleEvent(wsEvent);
      } catch (err) {
        console.error('[WebSocket] Failed to parse message:', err);
      }
    };

    this.ws.onclose = () => {
      this.connected = false;
      this.attemptReconnect();
    };

    this.ws.onerror = (error) => {
      console.error('[WebSocket] Error:', error);
    };
  }

  private attemptReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('[WebSocket] Max reconnect attempts reached');
      return;
    }

    this.reconnectAttempts++;
    setTimeout(() => {
      console.log(`[WebSocket] Reconnecting... (${this.reconnectAttempts})`);
      this.connect(this.token);
    }, this.reconnectDelay * this.reconnectAttempts);
  }

  private handleEvent(event: WebSocketEvent) {
    const handlers = this.handlers.get(event.event);
    if (handlers) {
      handlers.forEach((handler) => handler(event.data));
    }
  }

  on(event: WebSocketEventType, handler: EventHandler): () => void {
    if (!this.handlers.has(event)) {
      this.handlers.set(event, []);
    }
    this.handlers.get(event)!.push(handler);

    return () => {
      const handlers = this.handlers.get(event);
      if (handlers) {
        const index = handlers.indexOf(handler);
        if (index > -1) handlers.splice(index, 1);
      }
    };
  }

  emit(event: WebSocketEventType, data: Record<string, unknown>) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ event, data }));
    }
  }

  subscribeChannel(channelId: string) {
    this.emit('subscribe', { channel_id: channelId });
  }

  unsubscribeChannel(channelId: string) {
    this.emit('unsubscribe', { channel_id: channelId });
  }

  sendTyping(channelId: string) {
    this.emit('typing', { channel_id: channelId });
  }

  updateStatus(status: string) {
    this.emit('status_update', { status });
  }

  disconnect() {
    this.ws?.close();
    this.ws = null;
    this.connected = false;
  }
}

export const wsClient = new WebSocketClient();
```

---

## 7. 性能优化策略

### 7.1 虚拟滚动

```typescript
// 使用 @tanstack/react-virtual 实现虚拟列表

import { useVirtualizer } from '@tanstack/react-virtual';

function PostList({ posts }: { posts: Post[] }) {
  const parentRef = useRef<HTMLDivElement>(null);

  const virtualizer = useVirtualizer({
    count: posts.length,
    getScrollElement: () => parentRef.current,
    estimateSize: (index) => estimatePostHeight(posts[index]),
    overscan: 5,  // 预渲染 5 条
  });

  return (
    <div ref={parentRef} className="flex-1 overflow-y-auto">
      <div style={{ height: `${virtualizer.getTotalSize()}px`, position: 'relative' }}>
        {virtualizer.getVirtualItems().map((virtualRow) => {
          const post = posts[virtualRow.index];
          return (
            <div
              key={post.id}
              style={{
                position: 'absolute',
                top: 0,
                left: 0,
                width: '100%',
                transform: `translateY(${virtualRow.start}px)`,
              }}
            >
              <PostItem post={post} />
            </div>
          );
        })}
      </div>
    </div>
  );
}

function estimatePostHeight(post: Post): number {
  const baseHeight = 60; // 基础行高
  const messageLength = post.message.length;
  const lines = Math.ceil(messageLength / 80);
  const lineHeight = 24;
  const attachmentHeight = (post.files?.length || 0) * 100;
  return baseHeight + lines * lineHeight + attachmentHeight;
}
```

### 7.2 组件记忆化

```typescript
// 使用 React.memo 优化渲染

import { memo } from 'react';

// Post 组件记忆化
export const Post = memo(PostComponent, (prev, next) => {
  return (
    prev.post.id === next.post.id &&
    prev.post.message === next.post.message &&
    prev.post.update_at === next.post.update_at &&
    JSON.stringify(prev.post.reactions) === JSON.stringify(next.post.reactions)
  );
});

// ChannelButton 组件记忆化
export const ChannelButton = memo(ChannelButtonComponent, (prev, next) => {
  return (
    prev.channel.id === next.channel.id &&
    prev.channel.unread_count === next.channel.unread_count &&
    prev.channel.mention_count === next.channel.mention_count &&
    prev.isActive === next.isActive
  );
});

// 使用 useMemo 缓存计算结果
function ChannelView({ posts }: { posts: Post[] }) {
  const groupedPosts = useMemo(() => {
    return groupPostsByDate(posts);
  }, [posts]);

  return <PostList groups={groupedPosts} />;
}

// 使用 useCallback 缓存回调函数
function MessageInput({ onSend }: { onSend: (msg: string) => void }) {
  const [message, setMessage] = useState('');

  const handleSend = useCallback(() => {
    if (message.trim()) {
      onSend(message.trim());
      setMessage('');
    }
  }, [message, onSend]);

  return <Input onSend={handleSend} />;
}
```

### 7.3 代码分割

```typescript
// 路由级别的代码分割

import { lazy, Suspense } from 'react';

const CommunityPage = lazy(() => import('./features/community/pages/CommunityPage'));
const UserProfilePage = lazy(() => import('./features/community/pages/UserProfilePage'));

function App() {
  return (
    <Suspense fallback={<Loading />}>
      <Routes>
        <Route path="/community" element={<CommunityPage />} />
        <Route path="/community/user/:id" element={<UserProfilePage />} />
      </Routes>
    </Suspense>
  );
}
```

### 7.4 防抖和节流

```typescript
// hooks/useDebounce.ts

export function useDebounce<T extends (...args: unknown[]) => unknown>(
  fn: T,
  delay: number
): (...args: Parameters<T>) => void {
  const timeoutRef = useRef<NodeJS.Timeout>();

  return useCallback(
    (...args: Parameters<T>) => {
      clearTimeout(timeoutRef.current);
      timeoutRef.current = setTimeout(() => fn(...args), delay);
    },
    [fn, delay]
  );
}

// hooks/useThrottle.ts

export function useThrottle<T extends (...args: unknown[]) => unknown>(
  fn: T,
  limit: number
): (...args: Parameters<T>) => void {
  const inThrottle = useRef(false);

  return useCallback(
    (...args: Parameters<T>) => {
      if (!inThrottle.current) {
        fn(...args);
        inThrottle.current = true;
        setTimeout(() => (inThrottle.current = false), limit);
      }
    },
    [fn, limit]
  );
}

// 使用示例
function SearchInput() {
  const [query, setQuery] = useState('');

  const debouncedSearch = useDebounce((value: string) => {
    searchApi.searchPosts(value);
  }, 300);

  const throttledTyping = useThrottle(() => {
    wsClient.sendTyping(currentChannelId);
  }, 3000);

  return (
    <input
      value={query}
      onChange={(e) => {
        setQuery(e.target.value);
        debouncedSearch(e.target.value);
        throttledTyping();
      }}
    />
  );
}
```

### 7.5 数据缓存策略

```typescript
// TanStack Query 缓存配置

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 60 * 1000,      // 1分钟后数据变为 stale
      cacheTime: 5 * 60 * 1000,  // 5分钟后从缓存移除
      retry: 3,                  // 失败重试3次
      refetchOnWindowFocus: false, // 窗口聚焦时不自动刷新
    },
  },
});

// 具体查询的缓存策略
function useTeams() {
  return useQuery({
    queryKey: ['community', 'teams'],
    queryFn: fetchTeams,
    staleTime: 5 * 60 * 1000,  // 团队列表5分钟内有效
  });
}

function usePosts(channelId: string) {
  return useQuery({
    queryKey: ['community', 'posts', channelId],
    queryFn: () => fetchPosts(channelId),
    staleTime: 30 * 1000,      // 消息30秒内有效
    refetchInterval: 60 * 1000, // 每分钟自动刷新
  });
}
```

---

## 8. 与 Mattermost 架构对比

### 8.1 架构相似点

| 特性 | Mattermost | GAAS Community | 说明 |
|------|------------|----------------|------|
| **层级结构** | Team → Channel → Post | Team → Channel → Post | 相同的三级结构 |
| **线程系统** | Thread (root_id/parent_id) | Thread (root_id/parent_id) | 完全相同的实现 |
| **反应系统** | Reaction (emoji_name) | Reaction (emoji_name) | 完全相同的实现 |
| **分类系统** | ChannelCategory | ChannelCategory | 用户自定义分组 |
| **WebSocket** | 事件驱动实时通信 | 事件驱动实时通信 | 相同的事件类型 |
| **消息类型** | default/system/ephemeral | default/system/bot/command | 扩展了类型 |

### 8.2 GAAS 特有的扩展

| 特性 | Mattermost | GAAS Community | 说明 |
|------|------------|----------------|------ |
| **与项目关联** | 独立系统 | team.project_id | 团队直接关联 GAAS 项目 |
| **组织隔离** | 单组织 | organization_id | 支持多组织隔离 |
| **AI Bot 集成** | 基础 Bot | AI Agent Bot | 深度集成 AIZC AI 代理 |
| **状态管理** | Redux | Zustand + TanStack Query | 更现代的状态管理方案 |
| **前端框架** | React 16 | React 19 | 使用最新 React 特性 |
| **类型安全** | 部分 Flow | 完整 TypeScript | 全面的类型覆盖 |

### 8.3 数据模型对比

```typescript
// ===== Mattermost Post =====
interface MattermostPost {
  id: string;
  create_at: number;
  update_at: number;
  edit_at: number;
  delete_at: number;
  user_id: string;
  channel_id: string;
  root_id: string;
  parent_id: string;
  original_id: string;
  message: string;
  type: string;
  props: Record<string, unknown>;
  hashtags: string;
  pending_post_id: string;
  reply_count: number;
  metadata: PostMetadata;
}

// ===== GAAS Community Post =====
interface GAASPost {
  // 完全兼容 Mattermost 字段
  id: string;
  create_at: number;
  update_at: number;
  edit_at: number;
  delete_at: number;
  user_id: string;
  channel_id: string;
  root_id: string;
  parent_id: string;
  message: string;
  type: 'default' | 'system' | 'bot' | 'command';  // 更具体的类型
  props: Record<string, unknown>;
  reply_count: number;

  // GAAS 扩展字段
  team_id: string;           // 冗余存储便于查询
  bot_id?: string;           // Bot 标识
  author?: User;             // 前端填充的作者信息
  reactions?: Reaction[];    // 内联反应
  files?: FileInfo[];        // 内联文件
}
```

### 8.4 API 对比

```
Mattermost API                    GAAS Community API
────────────────────────────────────────────────────────────
GET /api/v4/teams                 GET /api/v1/community/teams
GET /api/v4/channels              GET /api/v1/community/teams/:id/channels
GET /api/v4/posts/:channel_id     GET /api/v1/community/channels/:id/posts
WS /api/v4/websocket              WS /api/v1/community/ws
────────────────────────────────────────────────────────────
```

### 8.5 前端架构对比

```
Mattermost Frontend               GAAS Community Frontend
────────────────────────────────────────────────────────────────
Redux (flux架构)                  Zustand (原子化状态)
React 16 + Class组件              React 19 + Hooks
React Router v5                   React Router v7
自定义组件库                      shadcn/ui + Radix UI
纯 CSS                            Tailwind CSS
Mattermost-specific               通用 React 最佳实践
────────────────────────────────────────────────────────────────
```

---

## 附录

### A. 目录结构

```
src/features/console/community/
├── CLAUDE.md                      # 模块总览
├── README.md                      # 功能说明
├── index.ts                       # 模块入口
│
├── docs/
│   └── ARCHITECTURE.md            # 架构设计文档 (本文件)
│
├── types/
│   ├── index.ts                   # 所有类型定义
│   └── CLAUDE.md                  # 类型开发文档
│
├── store/
│   ├── communityStore.ts          # Zustand Store
│   └── CLAUDE.md                  # Store 开发文档
│
├── services/
│   ├── communityApi.ts            # API 服务
│   └── CLAUDE.md                  # API 开发文档
│
├── api/
│   ├── client.ts                  # API 客户端
│   └── websocket.ts               # WebSocket 客户端
│
├── hooks/
│   ├── useWebSocket.ts            # WebSocket Hook
│   └── useCommunityQueries.ts     # TanStack Query Hooks
│
├── pages/
│   ├── CommunityPage.tsx          # 主页面
│   ├── UserProfilePage.tsx        # 用户资料页
│   └── CLAUDE.md                  # 页面开发文档
│
├── components/
│   ├── index.ts                   # 组件统一导出
│   │
│   ├── team_sidebar/
│   │   ├── TeamSidebar.tsx
│   │   └── index.ts
│   │
│   ├── channel_sidebar/
│   │   ├── ChannelSidebar.tsx
│   │   └── index.ts
│   │
│   ├── channel_view/
│   │   ├── ChannelView.tsx
│   │   └── index.ts
│   │
│   ├── thread/
│   │   ├── ThreadView.tsx
│   │   └── index.ts
│   │
│   └── post/
│       ├── Post.tsx
│       ├── PostList.tsx
│       ├── ReactionBar.tsx
│       └── index.ts
│
└── __tests__/                     # 测试文件
    ├── setup.ts
    ├── useWebSocket.test.ts
    └── FileUpload.test.tsx
```

### B. 参考资料

1. [Mattermost Architecture](https://docs.mattermost.com/overview/architecture.html)
2. [Mattermost WebSocket](https://api.mattermost.com/#tag/WebSocket)
3. [TanStack Query Docs](https://tanstack.com/query/latest)
4. [Zustand Docs](https://docs.pmnd.rs/zustand)
5. [React 19 Docs](https://react.dev)

---

**文档版本**: v1.0
**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**状态**: 已完成
