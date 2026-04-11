import { useState, useEffect, useCallback } from 'react';
import * as communityApi from '../api/communityApi';
import type { Post, Category, CommunityStats } from '../api/communityApi';

export function useCommunity() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [stats, setStats] = useState<CommunityStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 加载统计数据
  const loadStats = useCallback(async () => {
    try {
      setLoading(true);
      const statsData = await communityApi.getCommunityStats();
      setStats(statsData);
    } catch (err) {
      console.error('Failed to load stats:', err);
      setError('Failed to load community stats');
    } finally {
      setLoading(false);
    }
  }, []);

  // 加载分类
  const loadCategories = useCallback(async () => {
    try {
      const categoriesData = await communityApi.getCategories();
      setCategories(categoriesData);
    } catch (err) {
      console.error('Failed to load categories:', err);
      setError('Failed to load categories');
    }
  }, []);

  // 加载帖子
  const loadPosts = useCallback(async (filters: { category?: string; sortBy?: 'latest' | 'popular' | 'replies' | 'views'; search?: string } = {}) => {
    try {
      setLoading(true);
      const postsData = await communityApi.getPosts(filters);
      setPosts(postsData);
    } catch (err) {
      console.error('Failed to load posts:', err);
      setError('Failed to load posts');
    } finally {
      setLoading(false);
    }
  }, []);

  // 创建帖子
  const createPost = useCallback(async (postData: {
    title: string;
    content: string;
    category: string;
    tags: string[];
  }) => {
    try {
      setLoading(true);
      await communityApi.createPost(postData);
      await loadPosts();
    } catch (err) {
      console.error('Failed to create post:', err);
      setError('Failed to create post');
      throw err;
    } finally {
      setLoading(false);
    }
  }, [loadPosts]);

  // 点赞帖子
  const likePost = useCallback(async (id: string) => {
    try {
      await communityApi.likePost(id);
      setPosts(prev => prev.map(post =>
        post.id === id ? { ...post, likes: post.likes + 1 } : post
      ));
    } catch (err) {
      console.error('Failed to like post:', err);
      setError('Failed to like post');
    }
  }, []);

  // 取消点赞
  const unlikePost = useCallback(async (id: string) => {
    try {
      await communityApi.unlikePost(id);
      setPosts(prev => prev.map(post =>
        post.id === id ? { ...post, likes: post.likes - 1 } : post
      ));
    } catch (err) {
      console.error('Failed to unlike post:', err);
      setError('Failed to unlike post');
    }
  }, []);

  // 收藏帖子
  const bookmarkPost = useCallback(async (id: string) => {
    try {
      await communityApi.bookmarkPost(id);
    } catch (err) {
      console.error('Failed to bookmark post:', err);
      setError('Failed to bookmark post');
    }
  }, []);

  // 取消收藏
  const unbookmarkPost = useCallback(async (id: string) => {
    try {
      await communityApi.unbookmarkPost(id);
    } catch (err) {
      console.error('Failed to unbookmark post:', err);
      setError('Failed to unbookmark post');
    }
  }, []);

  // 搜索帖子
  const searchPosts = useCallback(async (query: string, filters: { category?: string; sortBy?: 'latest' | 'popular' | 'replies' | 'views' } = {}) => {
    try {
      setLoading(true);
      const searchResults = await communityApi.getPosts({ ...filters, search: query });
      setPosts(searchResults);
    } catch (err) {
      console.error('Failed to search posts:', err);
      setError('Failed to search posts');
    } finally {
      setLoading(false);
    }
  }, []);

  // 初始化加载
  useEffect(() => {
    loadStats();
    loadCategories();
    loadPosts();
  }, [loadStats, loadCategories, loadPosts]);

  return {
    posts,
    categories,
    stats,
    loading,
    error,
    loadPosts,
    createPost,
    likePost,
    unlikePost,
    bookmarkPost,
    unbookmarkPost,
    searchPosts,
  };
}