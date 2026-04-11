# Community Store - 状态管理

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Zustand + Mattermost

## 模块概述

Community Store 是社区模块的全局状态管理，使用 Zustand 实现。

**功能**:
- 🏢 **团队状态** - 当前团队、团队列表
- 📋 **频道状态** - 频道列表、当前频道
- 💬 **消息状态** - 消息列表、线程消息
- 👥 **用户状态** - 用户缓存、当前用户
- 🎨 **UI 状态** - 侧边栏折叠、线程面板开关
- 🌐 **WebSocket** - 连接状态、typing 状态

---

## Store 结构

```typescript
// store/communityStore.ts

interface CommunityState {
  // 数据
  teams: Team[];
  currentTeam: Team | null;
  channels: Channel[];
  currentChannel: Channel | null;
  posts: Post[];
  threadPosts: Post[];
  users: Record<ID, User>;  // 用户缓存 Map
  categories: ChannelCategory[];

  // UI 状态
  ui: {
    teamSidebarCollapsed: boolean;
    channelSidebarCollapsed: boolean;
    threadPanelOpen: boolean;
    activeThreadId: ID | null;
    isLoading: boolean;
    searchQuery: string;
    mobileMenuOpen: boolean;
  };

  // WebSocket 状态
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Record<ID, number>;  // channelId -> timestamp
  };
}
```

---

## Actions

```typescript
interface CommunityActions {
  // 团队
  setTeams: (teams: Team[]) => void;
  setCurrentTeam: (team: Team | null) => void;
  addTeam: (team: Team) => void;
  updateTeam: (team: Team) => void;

  // 频道
  setChannels: (channels: Channel[]) => void;
  setCurrentChannel: (channel: Channel | null) => void;
  addChannel: (channel: Channel) => void;
  updateChannel: (channel: Channel) => void;
  updateChannelUnread: (
    channelId: ID,
    unreadCount: number,
    mentionCount: number
  ) => void;

  // 消息
  setPosts: (posts: Post[]) => void;
  addPost: (post: Post) => void;
  updatePost: (post: Post) => void;
  removePost: (postId: ID) => void;
  prependPosts: (posts: Post[]) => void;  // 加载历史消息

  // 线程消息
  setThreadPosts: (posts: Post[]) => void;
  addThreadPost: (post: Post) => void;
  removeThreadPost: (postId: ID) => void;

  // 用户
  setUser: (user: User) => void;
  setUsers: (users: User[]) => void;
  getUser: (userId: ID) => User | undefined;

  // 分类
  setCategories: (categories: ChannelCategory[]) => void;
  updateCategory: (category: ChannelCategory) => void;

  // UI
  setTeamSidebarCollapsed: (collapsed: boolean) => void;
  setChannelSidebarCollapsed: (collapsed: boolean) => void;
  setThreadPanelOpen: (open: boolean) => void;
  setActiveThread: (rootId: ID | null) => void;
  setIsLoading: (loading: boolean) => void;
  setSearchQuery: (query: string) => void;
  setMobileMenuOpen: (open: boolean) => void;

  // WebSocket
  setWsConnected: (connected: boolean) => void;
  setWsReconnecting: (reconnecting: boolean) => void;
  setLastPingAt: (timestamp: number) => void;
  addTypingUser: (channelId: ID, userId: ID) => void;
  removeTypingUser: (channelId: ID) => void;

  // 批量
  reset: () => void;
}
```

---

## 实现

```typescript
import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface CommunityState {
  // 数据
  teams: Team[];
  currentTeam: Team | null;
  channels: Channel[];
  currentChannel: Channel | null;
  posts: Post[];
  threadPosts: Post[];
  users: Record<ID, User>;
  categories: ChannelCategory[];

  // UI 状态
  ui: {
    teamSidebarCollapsed: boolean;
    channelSidebarCollapsed: boolean;
    threadPanelOpen: boolean;
    activeThreadId: ID | null;
    isLoading: boolean;
    searchQuery: string;
    mobileMenuOpen: boolean;
  };

  // WebSocket 状态
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Record<ID, number>;
  };
}

interface CommunityActions {
  setTeams: (teams: Team[]) => void;
  setCurrentTeam: (team: Team | null) => void;
  addTeam: (team: Team) => void;
  updateTeam: (team: Team) => void;
  setChannels: (channels: Channel[]) => void;
  setCurrentChannel: (channel: Channel | null) => void;
  addChannel: (channel: Channel) => void;
  updateChannel: (channel: Channel) => void;
  updateChannelUnread: (
    channelId: ID,
    unreadCount: number,
    mentionCount: number
  ) => void;
  setPosts: (posts: Post[]) => void;
  addPost: (post: Post) => void;
  updatePost: (post: Post) => void;
  removePost: (postId: ID) => void;
  prependPosts: (posts: Post[]) => void;
  setThreadPosts: (posts: Post[]) => void;
  addThreadPost: (post: Post) => void;
  removeThreadPost: (postId: ID) => void;
  setUser: (user: User) => void;
  setUsers: (users: User[]) => void;
  setCategories: (categories: ChannelCategory[]) => void;
  updateCategory: (category: ChannelCategory) => void;
  setTeamSidebarCollapsed: (collapsed: boolean) => void;
  setChannelSidebarCollapsed: (collapsed: boolean) => void;
  setThreadPanelOpen: (open: boolean) => void;
  setActiveThread: (rootId: ID | null) => void;
  setIsLoading: (loading: boolean) => void;
  setSearchQuery: (query: string) => void;
  setMobileMenuOpen: (open: boolean) => void;
  setWsConnected: (connected: boolean) => void;
  setWsReconnecting: (reconnecting: boolean) => void;
  setLastPingAt: (timestamp: number) => void;
  addTypingUser: (channelId: ID, userId: ID) => void;
  removeTypingUser: (channelId: ID) => void;
  reset: () => void;
}

const initialState: CommunityState = {
  teams: [],
  currentTeam: null,
  channels: [],
  currentChannel: null,
  posts: [],
  threadPosts: [],
  users: {},
  categories: [],

  ui: {
    teamSidebarCollapsed: false,
    channelSidebarCollapsed: false,
    threadPanelOpen: false,
    activeThreadId: null,
    isLoading: false,
    searchQuery: '',
    mobileMenuOpen: false,
  },

  ws: {
    connected: false,
    reconnecting: false,
    lastPingAt: 0,
    typingUsers: {},
  },
};

export const useCommunityStore = create<CommunityState & CommunityActions>()(
  devtools(
    persist(
      (set, get) => ({
        // 团队
        setTeams: (teams) => set({ teams }),
        setCurrentTeam: (team) => set({ currentTeam: team }),
        addTeam: (team) =>
          set((state) => ({ teams: [...state.teams, team] })),
        updateTeam: (team) =>
          set((state) => ({
            teams: state.teams.map((t) => (t.id === team.id ? team : t)),
          })),

        // 频道
        setChannels: (channels) => set({ channels }),
        setCurrentChannel: (channel) => set({ currentChannel: channel }),
        addChannel: (channel) =>
          set((state) => ({ channels: [...state.channels, channel] })),
        updateChannel: (channel) =>
          set((state) => ({
            channels: state.channels.map((c) =>
              c.id === channel.id ? channel : c
            ),
          })),
        updateChannelUnread: (channelId, unreadCount, mentionCount) =>
          set((state) => ({
            channels: state.channels.map((c) =>
              c.id === channelId
                ? { ...c, unreadCount, mentionCount }
                : c
            ),
          })),

        // 消息
        setPosts: (posts) => set({ posts }),
        addPost: (post) =>
          set((state) => ({ posts: [...state.posts, post] })),
        updatePost: (post) =>
          set((state) => ({
            posts: state.posts.map((p) => (p.id === post.id ? post : p)),
          })),
        removePost: (postId) =>
          set((state) => ({
            posts: state.posts.filter((p) => p.id !== postId),
          })),
        prependPosts: (newPosts) =>
          set((state) => ({ posts: [...newPosts, ...state.posts] })),

        // 线程消息
        setThreadPosts: (posts) => set({ threadPosts: posts }),
        addThreadPost: (post) =>
          set((state) => ({ threadPosts: [...state.threadPosts, post] })),
        removeThreadPost: (postId) =>
          set((state) => ({
            threadPosts: state.threadPosts.filter((p) => p.id !== postId),
          })),

        // 用户
        setUser: (user) =>
          set((state) => ({
            users: { ...state.users, [user.id]: user },
          })),
        setUsers: (users) =>
          set((state) => ({
            users: {
              ...state.users,
              ...Object.fromEntries(users.map((u) => [u.id, u])),
            },
          })),

        // 分类
        setCategories: (categories) => set({ categories }),
        updateCategory: (category) =>
          set((state) => ({
            categories: state.categories.map((c) =>
              c.id === category.id ? category : c
            ),
          })),

        // UI
        setTeamSidebarCollapsed: (collapsed) =>
          set((state) => ({
            ui: { ...state.ui, teamSidebarCollapsed: collapsed },
          })),
        setChannelSidebarCollapsed: (collapsed) =>
          set((state) => ({
            ui: { ...state.ui, channelSidebarCollapsed: collapsed },
          })),
        setThreadPanelOpen: (open) =>
          set((state) => ({
            ui: { ...state.ui, threadPanelOpen: open },
          })),
        setActiveThread: (rootId) =>
          set((state) => ({
            ui: { ...state.ui, activeThreadId: rootId },
            threadPosts: rootId ? state.threadPosts : [],
          })),
        setIsLoading: (loading) =>
          set((state) => ({ ui: { ...state.ui, isLoading: loading } })),
        setSearchQuery: (query) =>
          set((state) => ({ ui: { ...state.ui, searchQuery: query } })),
        setMobileMenuOpen: (open) =>
          set((state) => ({ ui: { ...state.ui, mobileMenuOpen: open } })),

        // WebSocket
        setWsConnected: (connected) =>
          set((state) => ({
            ws: { ...state.ws, connected },
          })),
        setWsReconnecting: (reconnecting) =>
          set((state) => ({ ws: { ...state.ws, reconnecting } })),
        setLastPingAt: (timestamp) =>
          set((state) => ({ ws: { ...state.ws, lastPingAt: timestamp } })),
        addTypingUser: (channelId, userId) =>
          set((state) => ({
            ws: {
              ...state.ws,
              typingUsers: {
                ...state.ws.typingUsers,
                [channelId]: Date.now(),
              },
            },
          })),
        removeTypingUser: (channelId) =>
          set((state) => {
            const { [channelId]: _, ...rest } = state.ws.typingUsers;
            return { ws: { ...state.ws, typingUsers: rest } };
          }),

        // 重置
        reset: () => set(initialState),
      }),
      {
        name: 'community-store',
        partialize: (state) => ({
          // 只持久化这些
          currentTeam: state.currentTeam,
          currentChannel: state.currentChannel,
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

// 选择器
export const selectCurrentTeam = (state: CommunityState) => state.currentTeam;
export const selectCurrentChannel = (state: CommunityState) =>
  state.currentChannel;
export const selectIsLoading = (state: CommunityState) => state.ui.isLoading;
export const selectWsConnected = (state: CommunityState) => state.ws.connected;
```

---

## 选择器 (Selectors)

```typescript
// 团队选择器
export const useCurrentTeam = () =>
  useCommunityStore((state) => state.currentTeam);
export const useTeams = () => useCommunityStore((state) => state.teams);

// 频道选择器
export const useCurrentChannel = () =>
  useCommunityStore((state) => state.currentChannel);
export const useChannels = () => useCommunityStore((state) => state.channels);

// 消息选择器
export const usePosts = () => useCommunityStore((state) => state.posts);
export const useThreadPosts = () =>
  useCommunityStore((state) => state.threadPosts);

// 用户选择器
export const useUser = (userId: string) =>
  useCommunityStore((state) => state.users[userId]);
export const useCurrentUser = () =>
  useCommunityStore((state) => state.users['me']); // 需要结合 auth store

// UI 选择器
export const useIsThreadPanelOpen = () =>
  useCommunityStore((state) => state.ui.threadPanelOpen);

// 组合选择器
export const useCurrentTeamChannels = () =>
  useCommunityStore((state) => {
    const currentTeam = state.currentTeam;
    if (!currentTeam) return [];
    return state.channels.filter((c) => c.teamId === currentTeam.id);
  });

export const useUnreadChannels = () =>
  useCommunityStore((state) =>
    state.channels.filter((c) => c.unreadCount > 0 || c.mentionCount > 0)
  );
```

---

## 中间件

### DevTools

```typescript
import { devtools } from 'zustand/middleware';

// 开发环境开启 Redux DevTools 支持
export const useCommunityStore = create(
  devtools(
    (set) => ({ /* ... */ }),
    { name: 'CommunityStore' }
  )
);
```

### Persist

```typescript
import { persist } from 'zustand/middleware';

// 本地存储持久化
export const useCommunityStore = create(
  persist(
    (set) => ({ /* ... */ }),
    {
      name: 'community-storage',
      partialize: (state) => ({
        // 只持久化这些字段
        currentTeamId: state.currentTeam?.id,
        currentChannelId: state.currentChannel?.id,
        sidebarCollapsed: state.ui.teamSidebarCollapsed,
      }),
    }
  )
);
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `communityStore.ts` | Store 实现 |
| `index.ts` | 导出入口 |
| `../types/index.ts` | 类型定义 |
| `../services/communityApi.ts` | API 服务 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
