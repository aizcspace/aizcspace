/**
 * Community Store - Zustand 状态管理
 * 仅保留客户端状态（当前选择、UI状态、WebSocket连接状态）
 * 服务端数据（teams, channels, posts, users, categories, bots）请使用 TanStack Query
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type { Team, Channel, ID } from '../types';

// ==================== 状态接口 ====================

interface CommunityState {
  // 当前选择
  currentTeam: Team | null;
  currentChannel: Channel | null;
  channels: Channel[];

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
  // 当前选择
  setCurrentTeam: (team: Team | null) => void;
  setCurrentChannel: (channel: Channel | null) => void;
  setChannels: (channels: Channel[]) => void;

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
  currentTeam: null,
  currentChannel: null,
  channels: [],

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
      (set) => ({
        ...initialState,

        setCurrentTeam: (team) =>
          set({ currentTeam: team }, false, 'setCurrentTeam'),

        setCurrentChannel: (channel) =>
          set({ currentChannel: channel }, false, 'setCurrentChannel'),

        setChannels: (channels) =>
          set({ channels }, false, 'setChannels'),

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
