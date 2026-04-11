/**
 * 协同工作台状态管理
 * 使用 Zustand 管理频道、消息、成员、Agent 任务等状态
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  CollaborationState,
  Channel,
  Message,
  User,
  Agent,
  AgentTask,
  TaskBoard,
  SharedFile,
  SystemNotification,
} from '../types';
import {
  MOCK_CHANNELS,
  MOCK_MESSAGES,
  MOCK_USERS,
  MOCK_AGENTS,
  MOCK_AGENT_TASKS,
  MOCK_TASK_BOARD,
  MOCK_SHARED_FILES,
  MOCK_NOTIFICATIONS,
  MOCK_CURRENT_USER,
} from '../mock/data';

// 创建 Store
export const useCollaborationStore = create<CollaborationState>()(
  devtools(
    (set, get) => ({
      // 初始状态
      currentChannelId: MOCK_CHANNELS[0]?.id || null,
      channels: MOCK_CHANNELS,
      messages: MOCK_MESSAGES[MOCK_CHANNELS[0]?.id || ''] || [],
      members: [...MOCK_USERS, ...MOCK_AGENTS],
      currentUser: MOCK_CURRENT_USER,
      agentTasks: MOCK_AGENT_TASKS,
      taskBoard: MOCK_TASK_BOARD,
      sharedFiles: MOCK_SHARED_FILES,
      notifications: MOCK_NOTIFICATIONS,
      isLoading: false,
      error: null,
      sidebarExpanded: true,
      agentPanelExpanded: true,
      searchQuery: '',

      // Actions
      setCurrentChannel: (channelId: string) => {
        set({
          currentChannelId: channelId,
          messages: MOCK_MESSAGES[channelId] || [],
        });
      },

      sendMessage: (content: string, type: Message['type'] = 'user') => {
        const { currentChannelId, currentUser } = get();
        if (!currentChannelId || !currentUser) return;

        const newMessage: Message = {
          id: `msg-${Date.now()}`,
          channelId: currentChannelId,
          type,
          content,
          sender: currentUser,
          timestamp: new Date().toISOString(),
        };

        set((state) => ({
          messages: [...state.messages, newMessage],
        }));

        // 模拟 Agent 回复
        if (type === 'user' && content.includes('@Claude')) {
          setTimeout(() => {
            const agentReply: Message = {
              id: `msg-${Date.now()}`,
              channelId: currentChannelId,
              type: 'agent',
              content: '收到！我正在处理您的请求...',
              sender: MOCK_AGENTS[0],
              timestamp: new Date().toISOString(),
            };
            set((state) => ({
              messages: [...state.messages, agentReply],
            }));
          }, 1000);
        }
      },

      addReaction: (messageId: string, emoji: string) => {
        set((state) => ({
          messages: state.messages.map((msg) => {
            if (msg.id !== messageId) return msg;

            const reactions = msg.reactions || [];
            const existingReaction = reactions.find((r) => r.emoji === emoji);

            if (existingReaction) {
              if (existingReaction.users.includes(state.currentUser?.id || '')) {
                // Remove reaction
                existingReaction.count--;
                existingReaction.users = existingReaction.users.filter(
                  (u) => u !== state.currentUser?.id
                );
              } else {
                // Add reaction
                existingReaction.count++;
                existingReaction.users.push(state.currentUser?.id || '');
              }
            } else {
              reactions.push({
                emoji,
                count: 1,
                users: [state.currentUser?.id || ''],
              });
            }

            return { ...msg, reactions };
          }),
        }));
      },

      toggleSidebar: () => {
        set((state) => ({ sidebarExpanded: !state.sidebarExpanded }));
      },

      toggleAgentPanel: () => {
        set((state) => ({ agentPanelExpanded: !state.agentPanelExpanded }));
      },

      setSearchQuery: (query: string) => {
        set({ searchQuery: query });
      },

      markNotificationAsRead: (notificationId: string) => {
        set((state) => ({
          notifications: state.notifications.map((n) =>
            n.id === notificationId ? { ...n, read: true } : n
          ),
        }));
      },

      markAllNotificationsAsRead: () => {
        set((state) => ({
          notifications: state.notifications.map((n) => ({ ...n, read: true })),
        }));
      },

      // 获取过滤后的频道
      getFilteredChannels: () => {
        const { channels, searchQuery } = get();
        if (!searchQuery) return channels;

        return channels.filter(
          (c) =>
            c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
            c.displayName.toLowerCase().includes(searchQuery.toLowerCase())
        );
      },

      // 获取当前频道
      getCurrentChannel: () => {
        const { channels, currentChannelId } = get();
        return channels.find((c) => c.id === currentChannelId) || null;
      },

      // 获取在线成员
      getOnlineMembers: () => {
        const { members } = get();
        return members.filter(
          (m) => m.status === 'online' || m.status === 'away'
        );
      },

      // 获取 Agents
      getAgents: () => {
        const { members } = get();
        return members.filter((m) => m.type === 'agent') as Agent[];
      },

      // 获取用户
      getUsers: () => {
        const { members } = get();
        return members.filter((m) => m.type === 'user') as User[];
      },

      // 获取未读通知数
      getUnreadNotificationCount: () => {
        const { notifications } = get();
        return notifications.filter((n) => !n.read).length;
      },
    }),
    { name: 'CollaborationStore' }
  )
);
