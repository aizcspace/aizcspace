import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { PostList } from '../components/PostList';

// Mock the hooks
vi.mock('../hooks/useForum', () => ({
  usePosts: () => ({
    data: {
      data: {
        posts: [
          {
            id: '1',
            title: 'Test Post 1',
            content: 'Test content 1',
            summary: 'Summary 1',
            authorId: 'user1',
            authorName: 'Test User',
            authorAvatar: '',
            categoryId: 'cat1',
            categoryName: 'Test Category',
            tags: [{ id: 'tag1', name: 'test', color: '#000', postCount: 1, createdAt: '' }],
            status: 'published',
            type: 'normal',
            isPinned: true,
            isEssence: false,
            isLocked: false,
            viewCount: 100,
            likeCount: 10,
            commentCount: 5,
            favoriteCount: 2,
            isLiked: false,
            isFavorited: false,
            lastCommentAt: null,
            publishedAt: '2024-01-01T00:00:00Z',
            createdAt: '2024-01-01T00:00:00Z',
            updatedAt: '2024-01-01T00:00:00Z',
          },
          {
            id: '2',
            title: 'Test Post 2',
            content: 'Test content 2',
            summary: 'Summary 2',
            authorId: 'user2',
            authorName: 'Another User',
            authorAvatar: '',
            categoryId: 'cat2',
            categoryName: 'Another Category',
            tags: [],
            status: 'published',
            type: 'question',
            isPinned: false,
            isEssence: true,
            isLocked: false,
            viewCount: 50,
            likeCount: 5,
            commentCount: 3,
            favoriteCount: 1,
            isLiked: true,
            isFavorited: false,
            lastCommentAt: null,
            publishedAt: '2024-01-02T00:00:00Z',
            createdAt: '2024-01-02T00:00:00Z',
            updatedAt: '2024-01-02T00:00:00Z',
          },
        ],
        total: 2,
        page: 1,
        pageSize: 20,
        totalPages: 1,
      },
    },
    isLoading: false,
    isFetching: false,
  }),
  useCategories: () => ({
    data: {
      data: [
        { id: 'cat1', name: 'Test Category', description: '', icon: '', color: '', sortOrder: 0, postCount: 10, parentId: null, isVisible: true, createdAt: '' },
        { id: 'cat2', name: 'Another Category', description: '', icon: '', color: '', sortOrder: 1, postCount: 5, parentId: null, isVisible: true, createdAt: '' },
      ],
    },
  }),
}));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});

const Wrapper = ({ children }: { children: React.ReactNode }) => (
  <QueryClientProvider client={queryClient}>
    <BrowserRouter>{children}</BrowserRouter>
  </QueryClientProvider>
);

describe('PostList', () => {
  it('renders post list correctly', () => {
    render(<Wrapper><PostList /></Wrapper>);

    expect(screen.getByText('Test Post 1')).toBeInTheDocument();
    expect(screen.getByText('Test Post 2')).toBeInTheDocument();
    expect(screen.getByText('Test User')).toBeInTheDocument();
    expect(screen.getByText('Another User')).toBeInTheDocument();
  });

  it('displays post metadata correctly', () => {
    render(<Wrapper><PostList /></Wrapper>);

    expect(screen.getByText('100')).toBeInTheDocument(); // view count
    expect(screen.getByText('10')).toBeInTheDocument(); // like count
    expect(screen.getByText('5')).toBeInTheDocument(); // comment count
  });

  it('shows pinned and essence badges', () => {
    render(<Wrapper><PostList /></Wrapper>);

    expect(screen.getByText('置顶')).toBeInTheDocument();
    expect(screen.getByText('精华')).toBeInTheDocument();
  });

  it('shows post type badges', () => {
    render(<Wrapper><PostList /></Wrapper>);

    expect(screen.getByText('普通')).toBeInTheDocument();
    expect(screen.getByText('问答')).toBeInTheDocument();
  });
});
