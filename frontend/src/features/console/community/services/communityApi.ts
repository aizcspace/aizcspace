/**
 * Community API 服务
 * 参考: Mattermost API 设计
 */

import { apiClient } from '../api/client';
import { getAuthToken } from '@/lib/auth';
import type {
  Team,
  Channel,
  Post,
  User,
  ChannelCategory,
  PaginatedResponse,
  PaginationParams,
  Thread,
  FileInfo,
} from '../types';

// ==================== 团队 API ====================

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

  addMember: async (teamId: string, userId: string, role?: string): Promise<void> => {
    return apiClient.post(`/teams/${teamId}/members`, { user_id: userId, role });
  },

  removeMember: async (teamId: string, userId: string): Promise<void> => {
    return apiClient.delete(`/teams/${teamId}/members/${userId}`);
  },

  getStats: async (teamId: string): Promise<{ memberCount: number; channelCount: number }> => {
    return apiClient.get(`/teams/${teamId}/stats`);
  },
};

// ==================== 频道 API ====================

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

  updateChannel: async (channelId: string, data: Partial<Channel>): Promise<Channel> => {
    return apiClient.put<Channel>(`/channels/${channelId}`, data);
  },

  deleteChannel: async (channelId: string): Promise<void> => {
    return apiClient.delete(`/channels/${channelId}`);
  },

  joinChannel: async (channelId: string): Promise<void> => {
    return apiClient.post(`/channels/${channelId}/members`);
  },

  leaveChannel: async (channelId: string): Promise<void> => {
    return apiClient.delete(`/channels/${channelId}/members/me`);
  },

  getMembers: async (channelId: string): Promise<User[]> => {
    const response = await apiClient.get<{ members: User[] }>(`/channels/${channelId}/members`);
    return response.members;
  },

  markAsRead: async (channelId: string): Promise<void> => {
    return apiClient.post(`/channels/${channelId}/read`);
  },

  getUnreadCount: async (channelId: string): Promise<{ unread_count: number; mention_count: number }> => {
    return apiClient.get(`/channels/${channelId}/unread`);
  },
};

// ==================== 消息 API ====================

export const postApi = {
  getPosts: async (
    channelId: string,
    params?: PaginationParams & { before?: string; after?: string }
  ): Promise<PaginatedResponse<Post>> => {
    const response = await apiClient.get<{
      posts: Post[];
      has_more: boolean;
    }>(`/channels/${channelId}/posts`, { params });

    return {
      data: response.posts,
      total: response.posts.length,
      page: params?.page || 1,
      per_page: params?.per_page || 60,
      has_more: response.has_more,
    };
  },

  getPost: async (postId: string): Promise<Post> => {
    return apiClient.get<Post>(`/posts/${postId}`);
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

  getThread: async (rootId: string): Promise<Thread> => {
    return apiClient.get<Thread>(`/posts/${rootId}/thread`);
  },

  reply: async (parentId: string, data: Partial<Post>): Promise<Post> => {
    return apiClient.post<Post>(`/posts/${parentId}/reply`, data);
  },

  addReaction: async (postId: string, emojiName: string): Promise<void> => {
    return apiClient.post(`/posts/${postId}/reactions`, { emoji_name: emojiName });
  },

  removeReaction: async (postId: string, emojiName: string): Promise<void> => {
    return apiClient.delete(`/posts/${postId}/reactions/${encodeURIComponent(emojiName)}`);
  },
};

// ==================== 用户 API ====================

export const userApi = {
  getUsers: async (): Promise<User[]> => {
    const response = await apiClient.get<{ users: User[] }>('/users');
    return response.users;
  },

  getUser: async (userId: string): Promise<User> => {
    return apiClient.get<User>(`/users/${userId}`);
  },

  getMe: async (): Promise<User> => {
    return apiClient.get<User>('/users/me');
  },

  updateStatus: async (status: User['status']): Promise<void> => {
    return apiClient.put('/users/me/status', { status });
  },

  getMyChannels: async (): Promise<Channel[]> => {
    const response = await apiClient.get<{ channels: Channel[] }>('/users/me/channels');
    return response.channels;
  },

  getMyTeams: async (): Promise<Team[]> => {
    const response = await apiClient.get<{ teams: Team[] }>('/users/me/teams');
    return response.teams;
  },

  getPosts: async (userId: string, params?: PaginationParams): Promise<PaginatedResponse<Post>> => {
    return apiClient.get(`/users/${userId}/posts`, { params });
  },

  getThreads: async (userId: string, params?: PaginationParams): Promise<PaginatedResponse<Post>> => {
    return apiClient.get(`/users/${userId}/threads`, { params });
  },

  updateMe: async (data: Partial<User>): Promise<User> => {
    return apiClient.put<User>('/users/me', data);
  },
};

// ==================== 分类 API ====================

export const categoryApi = {
  getCategories: async (teamId: string): Promise<ChannelCategory[]> => {
    const response = await apiClient.get<{ categories: ChannelCategory[] }>(`/teams/${teamId}/categories`);
    return response.categories;
  },

  updateCategory: async (categoryId: string, data: Partial<ChannelCategory>): Promise<ChannelCategory> => {
    return apiClient.put<ChannelCategory>(`/categories/${categoryId}`, data);
  },

  reorderChannels: async (categoryId: string, channelIds: string[]): Promise<void> => {
    return apiClient.put(`/categories/${categoryId}/channels`, { channel_ids: channelIds });
  },
};

// ==================== 搜索 API ====================

export const searchApi = {
  searchPosts: async (
    query: string,
    options?: { teamId?: string; channelId?: string; page?: number; pageSize?: number }
  ): Promise<{ posts: Post[]; total: number }> => {
    return apiClient.get('/search', {
      params: {
        q: query,
        team_id: options?.teamId,
        channel_id: options?.channelId,
        page: options?.page || 1,
        page_size: options?.pageSize || 20,
      },
    });
  },
};

// ==================== Bot API ====================

export interface Bot {
  id: string;
  owner_id: string;
  username: string;
  display_name?: string;
  description?: string;
  icon_url?: string;
  team_id?: string;
  default_channel_id?: string;
  type: 'internal' | 'webhook' | 'slash_command' | 'ai_agent';
  ai_agent_id?: string;
  skills?: string[];
  permissions?: string[];
  post_count: number;
  last_post_at?: number;
  is_active: boolean;
  create_at: number;
  update_at: number;
}

export const botApi = {
  getBots: async (teamId: string): Promise<Bot[]> => {
    const response = await apiClient.get<{ bots: Bot[] }>('/bots', {
      params: { team_id: teamId },
    });
    return response.bots;
  },

  getBot: async (botId: string): Promise<Bot> => {
    return apiClient.get<Bot>(`/bots/${botId}`);
  },

  createBot: async (data: Partial<Bot>): Promise<Bot> => {
    return apiClient.post<Bot>('/bots', data);
  },

  updateBot: async (botId: string, data: Partial<Bot>): Promise<Bot> => {
    return apiClient.put<Bot>(`/bots/${botId}`, data);
  },

  deleteBot: async (botId: string): Promise<void> => {
    return apiClient.delete(`/bots/${botId}`);
  },

  regenerateToken: async (botId: string): Promise<{ access_token: string }> => {
    return apiClient.post(`/bots/${botId}/regenerate-token`);
  },

  postAsBot: async (botId: string, channelId: string, message: string, props?: Record<string, unknown>): Promise<Post> => {
    return apiClient.post<Post>(`/bots/${botId}/post`, {
      channel_id: channelId,
      message,
      props,
    });
  },
};

// ==================== 文件上传 API ====================

export const fileApi = {
  /**
   * 上传文件
   * @param channelId - 频道 ID
   * @param file - 文件对象
   * @param onProgress - 进度回调
   */
  uploadFile: async (
    channelId: string,
    file: File,
    onProgress?: (progress: number) => void
  ): Promise<FileInfo> => {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('channel_id', channelId);

    const token = getAuthToken();
    const headers: HeadersInit = {};
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();

      xhr.upload.onprogress = (event) => {
        if (event.lengthComputable && onProgress) {
          const progress = Math.round((event.loaded * 100) / event.total);
          onProgress(progress);
        }
      };

      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          try {
            resolve(JSON.parse(xhr.responseText));
          } catch {
            resolve(xhr.responseText as unknown as FileInfo);
          }
        } else {
          reject(new Error(`Upload failed: ${xhr.status}`));
        }
      };

      xhr.onerror = () => reject(new Error('Network error'));
      xhr.ontimeout = () => reject(new Error('Upload timeout'));

      xhr.open('POST', `${apiClient.getBaseUrl()}/files`);
      if (token) {
        xhr.setRequestHeader('Authorization', `Bearer ${token}`);
      }
      xhr.send(formData);
    });
  },

  /**
   * 获取文件信息
   */
  getFile: async (fileId: string): Promise<FileInfo> => {
    return apiClient.get<FileInfo>(`/files/${fileId}`);
  },

  /**
   * 获取文件访问 URL
   */
  getFileUrl: (fileId: string): string => {
    return `${apiClient.getBaseUrl()}/files/${fileId}`;
  },

  /**
   * 删除文件
   */
  deleteFile: async (fileId: string): Promise<void> => {
    return apiClient.delete(`/files/${fileId}`);
  },
};

// ==================== 统一导出 ====================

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

export default communityApi;
