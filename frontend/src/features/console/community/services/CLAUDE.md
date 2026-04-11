# Community API 服务

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost API

## 模块概述

Community API 服务层，负责与后端社区模块 API 通信。

**功能**:
- 🏢 **团队 API** - 团队 CRUD
- 📋 **频道 API** - 频道 CRUD
- 💬 **消息 API** - 消息 CRUD
- 👥 **用户 API** - 用户查询/状态
- 🏷️ **分类 API** - 分类管理

---

## API 服务结构

```typescript
// services/communityApi.ts

export const communityApi = {
  team: teamApi,        // 团队 API
  channel: channelApi,    // 频道 API
  post: postApi,         // 消息 API
  user: userApi,         // 用户 API
  category: categoryApi,  // 分类 API
};

export const teamApi = { ... };
export const channelApi = { ... };
export const postApi = { ... };
export const userApi = { ... };
export const categoryApi = { ... };
```

---

## API 端点规范

### REST API

```typescript
// 基础配置
const API_BASE = '/api/v1/community';

// 通用 Response 类型
interface ApiResponse<T> {
  data: T;
  error?: {
    code: string;
    message: string;
  };
}

interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  perPage: number;
  hasMore: boolean;
  nextCursor?: string;
}

interface PaginationParams {
  page?: number;
  perPage?: number;
  cursor?: string;
  since?: number;  // Timestamp
}
```

---

## 团队 API

### teamApi

```typescript
export const teamApi = {
  /**
   * 获取团队列表
   * GET /api/v1/community/teams
   */
  getTeams: async (): Promise<Team[]> => {
    const response = await apiClient.get<Team[]>('/teams');
    return response.data;
  },

  /**
   * 获取团队详情
   * GET /api/v1/community/teams/:id
   */
  getTeam: async (teamId: string): Promise<Team> => {
    const response = await apiClient.get<Team>(`/teams/${teamId}`);
    return response.data;
  },

  /**
   * 创建团队
   * POST /api/v1/community/teams
   */
  createTeam: async (data: CreateTeamInput): Promise<Team> => {
    const response = await apiClient.post<Team>('/teams', data);
    return response.data;
  },

  /**
   * 更新团队
   * PUT /api/v1/community/teams/:id
   */
  updateTeam: async (teamId: string, data: UpdateTeamInput): Promise<Team> => {
    const response = await apiClient.put<Team>(`/teams/${teamId}`, data);
    return response.data;
  },

  /**
   * 删除团队
   * DELETE /api/v1/community/teams/:id
   */
  deleteTeam: async (teamId: string): Promise<void> => {
    await apiClient.delete(`/teams/${teamId}`);
  },

  /**
   * 获取团队成员
   * GET /api/v1/community/teams/:id/members
   */
  getMembers: async (teamId: string): Promise<TeamMember[]> => {
    const response = await apiClient.get<TeamMember[]>(`/teams/${teamId}/members`);
    return response.data;
  },

  /**
   * 添加团队成员
   * POST /api/v1/community/teams/:id/members
   */
  addMember: async (teamId: string, userId: string, roles?: string[]): Promise<void> => {
    await apiClient.post(`/teams/${teamId}/members`, { user_id: userId, roles });
  },

  /**
   * 移除团队成员
   * DELETE /api/v1/community/teams/:id/members/:userId
   */
  removeMember: async (teamId: string, userId: string): Promise<void> => {
    await apiClient.delete(`/teams/${teamId}/members/${userId}`);
  },
};

// 输入类型
interface CreateTeamInput {
  name: string;           // URL 友好名称
  displayName: string;     // 显示名称
  description?: string;
  type?: 'open' | 'invite';
}

interface UpdateTeamInput {
  displayName?: string;
  description?: string;
  icon?: string;
  type?: 'open' | 'invite';
}
```

---

## 频道 API

### channelApi

```typescript
export const channelApi = {
  /**
   * 获取团队下的频道列表
   * GET /api/v1/community/teams/:teamId/channels
   */
  getChannels: async (teamId: string): Promise<Channel[]> => {
    const response = await apiClient.get<Channel[]>(`/teams/${teamId}/channels`);
    return response.data;
  },

  /**
   * 获取频道详情
   * GET /api/v1/community/channels/:id
   */
  getChannel: async (channelId: string): Promise<Channel> => {
    const response = await apiClient.get<Channel>(`/channels/${channelId}`);
    return response.data;
  },

  /**
   * 创建频道
   * POST /api/v1/community/channels
   */
  createChannel: async (data: CreateChannelInput): Promise<Channel> => {
    const response = await apiClient.post<Channel>('/channels', data);
    return response.data;
  },

  /**
   * 更新频道
   * PUT /api/v1/community/channels/:id
   */
  updateChannel: async (channelId: string, data: UpdateChannelInput): Promise<Channel> => {
    const response = await apiClient.put<Channel>(`/channels/${channelId}`, data);
    return response.data;
  },

  /**
   * 删除频道
   * DELETE /api/v1/community/channels/:id
   */
  deleteChannel: async (channelId: string): Promise<void> => {
    await apiClient.delete(`/channels/${channelId}`);
  },

  /**
   * 加入频道
   * POST /api/v1/community/channels/:id/members
   */
  joinChannel: async (channelId: string): Promise<void> => {
    await apiClient.post(`/channels/${channelId}/members`);
  },

  /**
   * 离开频道
   * DELETE /api/v1/community/channels/:id/members/me
   */
  leaveChannel: async (channelId: string): Promise<void> => {
    await apiClient.delete(`/channels/${channelId}/members/me`);
  },

  /**
   * 获取频道成员
   * GET /api/v1/community/channels/:id/members
   */
  getMembers: async (channelId: string): Promise<ChannelMember[]> => {
    const response = await apiClient.get<ChannelMember[]>(`/channels/${channelId}/members`);
    return response.data;
  },

  /**
   * 标记频道已读
   * POST /api/v1/community/channels/:id/read
   */
  markAsRead: async (channelId: string): Promise<void> => {
    await apiClient.post(`/channels/${channelId}/read`);
  },
};

interface CreateChannelInput {
  teamId: string;
  name: string;
  displayName: string;
  description?: string;
  type: 'public' | 'private';
  categoryId?: string;
}

interface UpdateChannelInput {
  displayName?: string;
  description?: string;
  header?: string;
  purpose?: string;
}
```

---

## 消息 API

### postApi

```typescript
export const postApi = {
  /**
   * 获取频道消息列表
   * GET /api/v1/community/channels/:channelId/posts
   */
  getPosts: async (
    channelId: string,
    params?: PaginationParams & { before?: number; after?: number }
  ): Promise<PaginatedResponse<Post>> => {
    const response = await apiClient.get<PaginatedResponse<Post>>(
      `/channels/${channelId}/posts`,
      { params }
    );
    return response.data;
  },

  /**
   * 获取消息详情
   * GET /api/v1/community/posts/:id
   */
  getPost: async (postId: string): Promise<Post> => {
    const response = await apiClient.get<Post>(`/posts/${postId}`);
    return response.data;
  },

  /**
   * 发送消息
   * POST /api/v1/community/channels/:channelId/posts
   */
  create: async (channelId: string, data: CreatePostInput): Promise<Post> => {
    const response = await apiClient.post<Post>(
      `/channels/${channelId}/posts`,
      data
    );
    return response.data;
  },

  /**
   * 更新消息
   * PUT /api/v1/community/posts/:id
   */
  update: async (postId: string, data: UpdatePostInput): Promise<Post> => {
    const response = await apiClient.put<Post>(`/posts/${postId}`, data);
    return response.data;
  },

  /**
   * 删除消息
   * DELETE /api/v1/community/posts/:id
   */
  delete: async (postId: string): Promise<void> => {
    await apiClient.delete(`/posts/${postId}`);
  },

  /**
   * 获取线程消息
   * GET /api/v1/community/posts/:rootId/thread
   */
  getThread: async (rootId: string): Promise<Thread> => {
    const response = await apiClient.get<Thread>(`/posts/${rootId}/thread`);
    return response.data;
  },

  /**
   * 回复线程
   * POST /api/v1/community/posts/:rootId/replies
   */
  reply: async (rootId: string, data: ReplyPostInput): Promise<Post> => {
    const response = await apiClient.post<Post>(
      `/posts/${rootId}/replies`,
      data
    );
    return response.data;
  },

  /**
   * 添加反应
   * POST /api/v1/community/posts/:id/reactions
   */
  addReaction: async (postId: string, emojiName: string): Promise<void> => {
    await apiClient.post(`/posts/${postId}/reactions`, { emoji_name: emojiName });
  },

  /**
   * 移除反应
   * DELETE /api/v1/community/posts/:id/reactions/:emojiName
   */
  removeReaction: async (postId: string, emojiName: string): Promise<void> => {
    await apiClient.delete(`/posts/${postId}/reactions/${encodeURIComponent(emojiName)}`);
  },

  /**
   * 搜索消息
   * GET /api/v1/community/posts/search
   */
  search: async (params: SearchParams): Promise<SearchResult> => {
    const response = await apiClient.get<SearchResult>('/posts/search', { params });
    return response.data;
  },
};

interface CreatePostInput {
  message: string;
  rootId?: string;      // 回复线程时
  parentId?: string;     // 直接回复
  fileIds?: string[];
  props?: Record<string, unknown>;
}

interface UpdatePostInput {
  message: string;
}

interface ReplyPostInput {
  message: string;
  fileIds?: string[];
}

interface SearchParams {
  terms: string;
  teamId?: string;
  channelId?: string;
  isOrSearch?: boolean;
  page?: number;
  perPage?: number;
}
```

---

## 用户 API

### userApi

```typescript
export const userApi = {
  /**
   * 获取用户详情
   * GET /api/v1/community/users/:id
   */
  getUser: async (userId: string): Promise<User> => {
    const response = await apiClient.get<User>(`/users/${userId}`);
    return response.data;
  },

  /**
   * 获取当前用户
   * GET /api/v1/community/users/me
   */
  getMe: async (): Promise<User> => {
    const response = await apiClient.get<User>('/users/me');
    return response.data;
  },

  /**
   * 更新用户状态
   * PUT /api/v1/community/users/me/status
   */
  updateStatus: async (status: User['status']): Promise<void> => {
    await apiClient.put('/users/me/status', { status });
  },

  /**
   * 获取用户帖子
   * GET /api/v1/community/users/:id/posts
   */
  getPosts: async (
    userId: string,
    params?: PaginationParams
  ): Promise<PaginatedResponse<Post>> => {
    const response = await apiClient.get<PaginatedResponse<Post>>(
      `/users/${userId}/posts`,
      { params }
    );
    return response.data;
  },

  /**
   * 获取用户线程
   * GET /api/v1/community/users/:id/threads
   */
  getThreads: async (
    userId: string,
    params?: PaginationParams
  ): Promise<PaginatedResponse<Thread>> => {
    const response = await apiClient.get<PaginatedResponse<Thread>>(
      `/users/${userId}/threads`,
      { params }
    );
    return response.data;
  },
};
```

---

## 分类 API

### categoryApi

```typescript
export const categoryApi = {
  /**
   * 获取团队分类列表
   * GET /api/v1/community/teams/:teamId/categories
   */
  getCategories: async (teamId: string): Promise<ChannelCategory[]> => {
    const response = await apiClient.get<ChannelCategory[]>(
      `/teams/${teamId}/categories`
    );
    return response.data;
  },

  /**
   * 更新分类
   * PUT /api/v1/community/categories/:id
   */
  updateCategory: async (
    categoryId: string,
    data: UpdateCategoryInput
  ): Promise<ChannelCategory> => {
    const response = await apiClient.put<ChannelCategory>(
      `/categories/${categoryId}`,
      data
    );
    return response.data;
  },

  /**
   * 重新排序分类
   * PUT /api/v1/community/teams/:teamId/categories/order
   */
  reorderCategories: async (teamId: string, categoryIds: string[]): Promise<void> => {
    await apiClient.put(`/teams/${teamId}/categories/order`, {
      category_ids: categoryIds,
    });
  },

  /**
   * 重新排序分类下的频道
   * PUT /api/v1/community/categories/:id/channels
   */
  reorderChannels: async (
    categoryId: string,
    channelIds: string[]
  ): Promise<void> => {
    await apiClient.put(`/categories/${categoryId}/channels`, {
      channel_ids: channelIds,
    });
  },
};

interface UpdateCategoryInput {
  name?: string;
  displayName?: string;
  type?: ChannelCategory['type'];
  sorting?: 'alpha' | 'manual' | 'recent';
  collapsed?: boolean;
  muted?: boolean;
}
```

---

## API 客户端封装

```typescript
// lib/api-client.ts

class ApiClient {
  private baseUrl: string;
  private headers: HeadersInit;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
    this.headers = {
      'Content-Type': 'application/json',
    };
  }

  private async request<T>(
    method: string,
    path: string,
    options?: { body?: unknown; params?: Record<string, unknown> }
  ): Promise<T> {
    const url = new URL(path, this.baseUrl);

    if (options?.params) {
      Object.entries(options.params).forEach(([key, value]) => {
        if (value !== undefined) {
          url.searchParams.set(key, String(value));
        }
      });
    }

    const response = await fetch(url.toString(), {
      method,
      headers: {
        ...this.headers,
        Authorization: `Bearer ${getAuthToken()}`,
      },
      body: options?.body ? JSON.stringify(options.body) : undefined,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(error.message || `API Error: ${response.status}`);
    }

    return response.json();
  }

  get<T>(path: string, options?: { params?: Record<string, unknown> }): Promise<T> {
    return this.request<T>('GET', path, options);
  }

  post<T>(path: string, data?: unknown): Promise<T> {
    return this.request<T>('POST', path, { body: data });
  }

  put<T>(path: string, data?: unknown): Promise<T> {
    return this.request<T>('PUT', path, { body: data });
  }

  delete(path: string): Promise<void> {
    return this.request<void>('DELETE', path);
  }
}

export const apiClient = new ApiClient(API_BASE);
```

---

## 错误处理

```typescript
// 统一错误处理
class ApiError extends Error {
  constructor(
    message: string,
    public code: string,
    public status: number
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

const handleApiError = (error: unknown): never => {
  if (error instanceof ApiError) {
    switch (error.status) {
      case 401:
        // 未登录，跳转登录页
        redirectToLogin();
        break;
      case 403:
        toast.error('没有权限');
        break;
      case 404:
        toast.error('资源不存在');
        break;
      case 500:
        toast.error('服务器错误，请稍后重试');
        break;
    }
  }
  throw error;
};

// 使用
const getTeams = async () => {
  try {
    return await teamApi.getTeams();
  } catch (error) {
    handleApiError(error);
  }
};
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `communityApi.ts` | API 服务入口 |
| `../types/index.ts` | 类型定义 |
| `../store/communityStore.ts` | 状态管理 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
