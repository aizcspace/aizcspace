import { useState, useCallback } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Post,
  Comment,
  Category,
  Tag,
  UserStats,
  Notification,
  PrivateMessage,
  CreatePostRequest,
  UpdatePostRequest,
  CreateCommentRequest,
  UpdateCommentRequest,
  ListPostsRequest,
  ListCommentsRequest,
  SearchRequest,
} from '../types';

const API_BASE = '/api/v1/forum';

// Fetch functions
const fetchPosts = async (params: ListPostsRequest) => {
  const queryParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      queryParams.append(key, String(value));
    }
  });
  const res = await fetch(`${API_BASE}/posts?${queryParams}`);
  if (!res.ok) throw new Error('Failed to fetch posts');
  return res.json();
};

const fetchPost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}`);
  if (!res.ok) throw new Error('Failed to fetch post');
  return res.json();
};

const fetchCategories = async () => {
  const res = await fetch(`${API_BASE}/categories`);
  if (!res.ok) throw new Error('Failed to fetch categories');
  return res.json();
};

const fetchTags = async (limit = 20) => {
  const res = await fetch(`${API_BASE}/tags?limit=${limit}`);
  if (!res.ok) throw new Error('Failed to fetch tags');
  return res.json();
};

const fetchComments = async (params: ListCommentsRequest) => {
  const queryParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      queryParams.append(key, String(value));
    }
  });
  const res = await fetch(`${API_BASE}/comments?${queryParams}`);
  if (!res.ok) throw new Error('Failed to fetch comments');
  return res.json();
};

const fetchNotifications = async (page = 1, pageSize = 20) => {
  const res = await fetch(`${API_BASE}/notifications?page=${page}&page_size=${pageSize}`);
  if (!res.ok) throw new Error('Failed to fetch notifications');
  return res.json();
};

const fetchUnreadCount = async () => {
  const res = await fetch(`${API_BASE}/notifications/unread/count`);
  if (!res.ok) throw new Error('Failed to fetch unread count');
  return res.json();
};

const fetchUserStats = async (userId: string) => {
  const res = await fetch(`${API_BASE}/users/${userId}/stats`);
  if (!res.ok) throw new Error('Failed to fetch user stats');
  return res.json();
};

const searchContent = async (params: SearchRequest) => {
  const queryParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      queryParams.append(key, String(value));
    }
  });
  const res = await fetch(`${API_BASE}/search?${queryParams}`);
  if (!res.ok) throw new Error('Failed to search');
  return res.json();
};

// Mutations
const createPost = async (data: CreatePostRequest) => {
  const res = await fetch(`${API_BASE}/posts`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error('Failed to create post');
  return res.json();
};

const updatePost = async ({ id, data }: { id: string; data: UpdatePostRequest }) => {
  const res = await fetch(`${API_BASE}/posts/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error('Failed to update post');
  return res.json();
};

const deletePost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to delete post');
  return res.json();
};

const likePost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}/like`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to like post');
  return res.json();
};

const unlikePost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}/like`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to unlike post');
  return res.json();
};

const favoritePost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}/favorite`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to favorite post');
  return res.json();
};

const unfavoritePost = async (id: string) => {
  const res = await fetch(`${API_BASE}/posts/${id}/favorite`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to unfavorite post');
  return res.json();
};

const createComment = async (data: CreateCommentRequest) => {
  const res = await fetch(`${API_BASE}/comments`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error('Failed to create comment');
  return res.json();
};

const updateComment = async ({ id, data }: { id: string; data: UpdateCommentRequest }) => {
  const res = await fetch(`${API_BASE}/comments/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error('Failed to update comment');
  return res.json();
};

const deleteComment = async (id: string) => {
  const res = await fetch(`${API_BASE}/comments/${id}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to delete comment');
  return res.json();
};

const likeComment = async (id: string) => {
  const res = await fetch(`${API_BASE}/comments/${id}/like`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to like comment');
  return res.json();
};

const unlikeComment = async (id: string) => {
  const res = await fetch(`${API_BASE}/comments/${id}/like`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to unlike comment');
  return res.json();
};

const followUser = async (userId: string) => {
  const res = await fetch(`${API_BASE}/users/${userId}/follow`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to follow user');
  return res.json();
};

const unfollowUser = async (userId: string) => {
  const res = await fetch(`${API_BASE}/users/${userId}/follow`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to unfollow user');
  return res.json();
};

const markNotificationAsRead = async (id: string) => {
  const res = await fetch(`${API_BASE}/notifications/${id}/read`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to mark notification as read');
  return res.json();
};

const markAllNotificationsAsRead = async () => {
  const res = await fetch(`${API_BASE}/notifications/read-all`, { method: 'POST' });
  if (!res.ok) throw new Error('Failed to mark all notifications as read');
  return res.json();
};

// Hooks
export const usePosts = (params: ListPostsRequest) => {
  return useQuery({
    queryKey: ['forum', 'posts', params],
    queryFn: () => fetchPosts(params),
  });
};

export const usePost = (id: string) => {
  return useQuery({
    queryKey: ['forum', 'post', id],
    queryFn: () => fetchPost(id),
    enabled: !!id,
  });
};

export const useCategories = () => {
  return useQuery({
    queryKey: ['forum', 'categories'],
    queryFn: fetchCategories,
  });
};

export const useTags = (limit = 20) => {
  return useQuery({
    queryKey: ['forum', 'tags', limit],
    queryFn: () => fetchTags(limit),
  });
};

export const useComments = (params: ListCommentsRequest) => {
  return useQuery({
    queryKey: ['forum', 'comments', params],
    queryFn: () => fetchComments(params),
    enabled: !!params.postId,
  });
};

export const useNotifications = (page = 1, pageSize = 20) => {
  return useQuery({
    queryKey: ['forum', 'notifications', page, pageSize],
    queryFn: () => fetchNotifications(page, pageSize),
  });
};

export const useUnreadCount = () => {
  return useQuery({
    queryKey: ['forum', 'unreadCount'],
    queryFn: fetchUnreadCount,
    refetchInterval: 5000, // Refetch every 5 seconds for real-time data
  });
};

export const useUserStats = (userId: string) => {
  return useQuery({
    queryKey: ['forum', 'userStats', userId],
    queryFn: () => fetchUserStats(userId),
    enabled: !!userId,
  });
};

export const useSearch = (params: SearchRequest) => {
  return useQuery({
    queryKey: ['forum', 'search', params],
    queryFn: () => searchContent(params),
    enabled: !!params.keyword && params.keyword.length >= 2,
  });
};

// Mutation hooks
export const useCreatePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createPost,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useUpdatePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: updatePost,
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', variables.id] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useDeletePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deletePost,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useLikePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: likePost,
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', id] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useUnlikePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: unlikePost,
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', id] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useFavoritePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: favoritePost,
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', id] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useUnfavoritePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: unfavoritePost,
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', id] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'posts'] });
    },
  });
};

export const useCreateComment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createComment,
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'comments', { postId: variables.postId }] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'post', variables.postId] });
    },
  });
};

export const useUpdateComment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: updateComment,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'comments'] });
    },
  });
};

export const useDeleteComment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deleteComment,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'comments'] });
    },
  });
};

export const useLikeComment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: likeComment,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'comments'] });
    },
  });
};

export const useUnlikeComment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: unlikeComment,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'comments'] });
    },
  });
};

export const useFollowUser = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: followUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'userStats'] });
    },
  });
};

export const useUnfollowUser = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: unfollowUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'userStats'] });
    },
  });
};

export const useMarkNotificationAsRead = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: markNotificationAsRead,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'notifications'] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'unreadCount'] });
    },
  });
};

export const useMarkAllNotificationsAsRead = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: markAllNotificationsAsRead,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['forum', 'notifications'] });
      queryClient.invalidateQueries({ queryKey: ['forum', 'unreadCount'] });
    },
  });
};
