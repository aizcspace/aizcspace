import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import React from 'react';
import { usePosts, usePost, useCategories, useTags, useComments } from '../hooks/useForum';

// Mock fetch
global.fetch = vi.fn();

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});

const Wrapper = ({ children }: { children: React.ReactNode }) =>
  React.createElement(QueryClientProvider, { client: queryClient }, children);

describe('useForum hooks', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    queryClient.clear();
  });

  describe('usePosts', () => {
    it('fetches posts successfully', async () => {
      const mockResponse = {
        code: 0,
        data: {
          posts: [
            {
              id: '1',
              title: 'Test Post',
              content: 'Test content',
              authorId: 'user1',
              authorName: 'Test User',
              status: 'published',
              type: 'normal',
              viewCount: 10,
              likeCount: 5,
              commentCount: 2,
              createdAt: '2024-01-01T00:00:00Z',
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
          totalPages: 1,
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => usePosts({ page: 1, pageSize: 20 }), {
        wrapper: Wrapper,
      });

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      expect(result.current.data).toEqual(mockResponse);
    });

    it('handles fetch error', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockRejectedValueOnce(
        new Error('Failed to fetch')
      );

      const { result } = renderHook(() => usePosts({ page: 1, pageSize: 20 }), {
        wrapper: Wrapper,
      });

      await waitFor(() => {
        expect(result.current.isError).toBe(true);
      });
    });
  });

  describe('usePost', () => {
    it('fetches single post successfully', async () => {
      const mockResponse = {
        code: 0,
        data: {
          id: '1',
          title: 'Test Post',
          content: 'Test content',
          authorId: 'user1',
          authorName: 'Test User',
          status: 'published',
          type: 'normal',
          viewCount: 10,
          likeCount: 5,
          commentCount: 2,
          createdAt: '2024-01-01T00:00:00Z',
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => usePost('1'), {
        wrapper: Wrapper,
      });

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      expect(result.current.data).toEqual(mockResponse);
    });

    it('does not fetch when id is empty', () => {
      const { result } = renderHook(() => usePost(''), {
        wrapper: Wrapper,
      });

      expect(result.current.isLoading).toBe(false);
      expect(result.current.fetchStatus).toBe('idle');
    });
  });

  describe('useCategories', () => {
    it('fetches categories successfully', async () => {
      const mockResponse = {
        code: 0,
        data: [
          {
            id: 'cat1',
            name: 'Test Category',
            description: 'Test description',
            icon: '',
            color: '',
            sortOrder: 0,
            postCount: 10,
            parentId: null,
            isVisible: true,
            createdAt: '2024-01-01T00:00:00Z',
          },
        ],
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => useCategories(), {
        wrapper: Wrapper,
      });

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      expect(result.current.data).toEqual(mockResponse);
    });
  });

  describe('useComments', () => {
    it('fetches comments successfully', async () => {
      const mockResponse = {
        code: 0,
        data: {
          comments: [
            {
              id: 'comment1',
              postId: 'post1',
              authorId: 'user1',
              authorName: 'Test User',
              content: 'Test comment',
              status: 'normal',
              likeCount: 2,
              dislikeCount: 0,
              replyCount: 0,
              isAccepted: false,
              createdAt: '2024-01-01T00:00:00Z',
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
          totalPages: 1,
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(
        () => useComments({ postId: 'post1', page: 1, pageSize: 20 }),
        { wrapper: Wrapper }
      );

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      expect(result.current.data).toEqual(mockResponse);
    });

    it('does not fetch when postId is empty', () => {
      const { result } = renderHook(
        () => useComments({ postId: '', page: 1, pageSize: 20 }),
        { wrapper: Wrapper }
      );

      expect(result.current.isLoading).toBe(false);
      expect(result.current.fetchStatus).toBe('idle');
    });
  });
});
