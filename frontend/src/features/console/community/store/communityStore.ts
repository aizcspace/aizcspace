/**
 * Community Store - Zustand 状态管理
 * 参考: Mattermost 状态管理架构
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  Team,
  Channel,
  Post,
  User,
  ID,
  ChannelCategory,
} from '../types';

// ==================== 状态接口 ====================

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
    mobileMenuOpen: boolean;
  };

  // WebSocket 状态
  ws: {
    connected: boolean;
    reconnecting: boolean;
    lastPingAt: number;
    typingUsers: Map<ID, number>; // channelId -> timestamp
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
  setSearchQuery: (query: string) => void;
  setMobileMenuOpen: (open: boolean) => void;

  // WebSocket 操作
  setWsConnected: (connected: boolean) => void;
  setWsReconnecting: (reconnecting: boolean) => void;
  setLastPingAt: (timestamp: number) => void;
  addTypingUser: (channelId: ID, userId: ID) => void;
  removeTypingUser: (channelId: ID) => void;

  // 批量更新
  reset: () => void;
}

// ==================== 初始状态 ====================

const initialState: CommunityState = {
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
    mobileMenuOpen: false,
  },

  ws: {
    connected: false,
    reconnecting: false,
    lastPingAt: 0,
    typingUsers: new Map(),
  },
};

// ==================== Store 创建 ====================

export const useCommunityStore = create<CommunityState & CommunityActions>()(
  devtools(
    persist(
      (set, get) => ({
        ...initialState,

        // 团队操作
        setTeams: (teams) => set({ teams }, false, 'setTeams'),

        setCurrentTeam: (team) =>
          set({ currentTeam: team }, false, 'setCurrentTeam'),

        addTeam: (team) =>
          set(
            (state) => ({
              teams: [...state.teams, team],
            }),
            false,
            'addTeam'
          ),

        updateTeam: (team) =>
          set(
            (state) => ({
              teams: state.teams.map((t) => (t.id === team.id ? team : t)),
              currentTeam: state.currentTeam?.id === team.id ? team : state.currentTeam,
            }),
            false,
            'updateTeam'
          ),

        // 频道操作
        setChannels: (channels) => set({ channels }, false, 'setChannels'),

        setCurrentChannel: (channel) =>
          set({ currentChannel: channel }, false, 'setCurrentChannel'),

        addChannel: (channel) =>
          set(
            (state) => ({
              channels: [...state.channels, channel],
            }),
            false,
            'addChannel'
          ),

        updateChannel: (channel) =>
          set(
            (state) => ({
              channels: state.channels.map((c) => (c.id === channel.id ? channel : c)),
              currentChannel: state.currentChannel?.id === channel.id ? channel : state.currentChannel,
            }),
            false,
            'updateChannel'
          ),

        updateChannelUnread: (channelId, unreadCount, mentionCount) =>
          set(
            (state) => ({
              channels: state.channels.map((c) =>
                c.id === channelId ? { ...c, unread_count: unreadCount, mention_count: mentionCount } : c
              ),
            }),
            false,
            'updateChannelUnread'
          ),

        // 消息操作
        setPosts: (posts) => set({ posts }, false, 'setPosts'),

        addPost: (post) =>
          set(
            (state) => ({
              posts: [...state.posts, post],
            }),
            false,
            'addPost'
          ),

        updatePost: (post) =>
          set(
            (state) => ({
              posts: state.posts.map((p) => (p.id === post.id ? post : p)),
            }),
            false,
            'updatePost'
          ),

        removePost: (postId) =>
          set(
            (state) => ({
              posts: state.posts.filter((p) => p.id !== postId),
            }),
            false,
            'removePost'
          ),

        // 分类操作
        setCategories: (categories) =>
          set({ categories }, false, 'setCategories'),

        updateCategory: (category) =>
          set(
            (state) => ({
              categories: state.categories.map((c) =>
                c.id === category.id ? category : c
              ),
            }),
            false,
            'updateCategory'
          ),

        // 用户操作
        setUser: (user) =>
          set(
            (state) => ({
              users: new Map(state.users).set(user.id, user),
            }),
            false,
            'setUser'
          ),

        getUser: (userId) => get().users.get(userId),

        // UI 操作
        setTeamSidebarCollapsed: (collapsed) =>
          set(
            (state) => ({
              ui: { ...state.ui, teamSidebarCollapsed: collapsed },
            }),
            false,
            'setTeamSidebarCollapsed'
          ),

        setChannelSidebarCollapsed: (collapsed) =>
          set(
            (state) => ({
              ui: { ...state.ui, channelSidebarCollapsed: collapsed },
            }),
            false,
            'setChannelSidebarCollapsed'
          ),

        setThreadPanelOpen: (open) =>
          set(
            (state) => ({
              ui: { ...state.ui, threadPanelOpen: open },
            }),
            false,
            'setThreadPanelOpen'
          ),

        setActiveThreadId: (id) =>
          set(
            (state) => ({
              ui: { ...state.ui, activeThreadId: id, threadPanelOpen: !!id },
            }),
            false,
            'setActiveThreadId'
          ),

        setIsLoading: (loading) =>
          set(
            (state) => ({
              ui: { ...state.ui, isLoading: loading },
            }),
            false,
            'setIsLoading'
          ),

        setSearchQuery: (query) =>
          set(
            (state) => ({
              ui: { ...state.ui, searchQuery: query },
            }),
            false,
            'setSearchQuery'
          ),

        setMobileMenuOpen: (open) =>
          set(
            (state) => ({
              ui: { ...state.ui, mobileMenuOpen: open },
            }),
            false,
            'setMobileMenuOpen'
          ),

        // WebSocket 操作
        setWsConnected: (connected) =>
          set(
            (state) => ({
              ws: { ...state.ws, connected },
            }),
            false,
            'setWsConnected'
          ),

        setWsReconnecting: (reconnecting) =>
          set(
            (state) => ({
              ws: { ...state.ws, reconnecting },
            }),
            false,
            'setWsReconnecting'
          ),

        setLastPingAt: (timestamp) =>
          set(
            (state) => ({
              ws: { ...state.ws, lastPingAt: timestamp },
            }),
            false,
            'setLastPingAt'
          ),

        addTypingUser: (channelId, userId) =>
          set(
            (state) => {
              const typingUsers = new Map(state.ws.typingUsers);
              typingUsers.set(channelId, Date.now());
              return {
                ws: { ...state.ws, typingUsers },
              };
            },
            false,
            'addTypingUser'
          ),

        removeTypingUser: (channelId) =>
          set(
            (state) => {
              const typingUsers = new Map(state.ws.typingUsers);
              typingUsers.delete(channelId);
              return {
                ws: { ...state.ws, typingUsers },
              };
            },
            false,
            'removeTypingUser'
          ),

        // 重置
        reset: () => set(initialState, false, 'reset'),
      }),
      {
        name: 'community-storage',
        partialize: (state) => ({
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
