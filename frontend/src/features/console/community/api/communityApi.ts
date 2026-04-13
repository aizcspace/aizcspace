import { apiClient } from '@/services/api-simple';

export interface Post {
  id: string;
  title: string;
  content: string;
  author: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator';
    isVerified: boolean;
  };
  category: string;
  projectId?: string;
  tags: string[];
  createdAt: string;
  updatedAt: string;
  views: number;
  replies: number;
  likes: number;
  isPinned: boolean;
  isLocked: boolean;
  isFeatured: boolean;
  lastReplyAt: string;
  lastReplyBy: string;
}

export interface Category {
  id: string;
  name: string;
  nameEn: string;
  icon: string;
  color: string;
  postCount: number;
}

export interface CommunityStats {
  totalUsers: number;
  totalPosts: number;
  totalReplies: number;
  onlineUsers: number;
  postsToday: number;
  activeProjects: number;
}

export interface ProjectForum {
  id: string;
  projectId: string;
  projectName: string;
  forumName: string;
  description: string;
  tags: string[];
  isPublic: boolean;
  memberCount: number;
  postCount: number;
  lastActivity: string;
  createdAt: string;
}

// 获取社区分类
export async function getCategories(): Promise<Category[]> {
  const response = await apiClient.get<{ data: Category[] }>('/v2/community/categories');
  return response.data || [];
}

// 获取帖子列表
export async function getPosts(params?: {
  category?: string;
  sortBy?: 'latest' | 'popular' | 'replies' | 'views';
  search?: string;
  projectId?: string;
}): Promise<Post[]> {
  const response = await apiClient.get<{ data: Post[] }>('/v2/community/posts', { params });
  return response.data || [];
}

// 创建帖子
export async function createPost(data: {
  title: string;
  content: string;
  category: string;
  tags: string[];
  projectId?: string;
}): Promise<{ id: string }> {
  const response = await apiClient.post<{ data: { id: string } }>('/v2/community/posts', data);
  return response.data!;
}

// 点赞帖子
export async function likePost(postId: string): Promise<void> {
  await apiClient.post(`/v2/community/posts/${postId}/like`, undefined);
}

// 取消点赞
export async function unlikePost(postId: string): Promise<void> {
  await apiClient.delete(`/v2/community/posts/${postId}/like`);
}

// 收藏帖子
export async function bookmarkPost(postId: string): Promise<void> {
  await apiClient.post(`/v2/community/posts/${postId}/bookmark`, undefined);
}

// 取消收藏
export async function unbookmarkPost(postId: string): Promise<void> {
  await apiClient.delete(`/v2/community/posts/${postId}/bookmark`);
}

// 增加浏览量
export async function incrementPostView(postId: string): Promise<void> {
  await apiClient.post(`/v2/community/posts/${postId}/view`, undefined);
}

// 获取项目论坛列表
export async function getProjectForums(): Promise<ProjectForum[]> {
  const response = await apiClient.get<{ data: ProjectForum[] }>('/v2/community/project-forums');
  return response.data || [];
}

// 获取社区统计
export async function getCommunityStats(): Promise<CommunityStats> {
  const response = await apiClient.get<{ data: CommunityStats }>('/v2/community/stats');
  return response.data || {
    totalUsers: 0,
    totalPosts: 0,
    totalReplies: 0,
    onlineUsers: 0,
    postsToday: 0,
    activeProjects: 0
  };
}