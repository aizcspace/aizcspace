/**
 * 协同工作台状态管理
 * 仅保留客户端 UI 状态（选择、侧边栏展开、搜索等）
 * 服务端数据（channels, messages, members, tasks 等）请直接使用 mock/data 或 TanStack Query
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface CollaborationUIState {
  // 当前选中的频道
  currentChannelId: string | null;
  setCurrentChannel: (channelId: string) => void;

  // 侧边栏展开状态
  sidebarExpanded: boolean;
  toggleSidebar: () => void;

  // Agent 面板展开状态
  agentPanelExpanded: boolean;
  toggleAgentPanel: () => void;

  // 搜索关键字
  searchQuery: string;
  setSearchQuery: (query: string) => void;

  // 重置
  reset: () => void;
}

const initialState = {
  currentChannelId: 'channel-1',
  sidebarExpanded: true,
  agentPanelExpanded: true,
  searchQuery: '',
};

export const useCollaborationStore = create<CollaborationUIState>()(
  devtools(
    persist(
      (set) => ({
        ...initialState,

        setCurrentChannel: (channelId) =>
          set({ currentChannelId: channelId }, false, 'setCurrentChannel'),

        toggleSidebar: () =>
          set(
            (state) => ({ sidebarExpanded: !state.sidebarExpanded }),
            false,
            'toggleSidebar'
          ),

        toggleAgentPanel: () =>
          set(
            (state) => ({ agentPanelExpanded: !state.agentPanelExpanded }),
            false,
            'toggleAgentPanel'
          ),

        setSearchQuery: (query) =>
          set({ searchQuery: query }, false, 'setSearchQuery'),

        reset: () => set(initialState, false, 'reset'),
      }),
      {
        name: 'collaboration-ui-store',
        partialize: (state) => ({
          currentChannelId: state.currentChannelId,
          sidebarExpanded: state.sidebarExpanded,
          agentPanelExpanded: state.agentPanelExpanded,
        }),
      }
    ),
    { name: 'CollaborationStore' }
  )
);
