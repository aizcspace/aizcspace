import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { CommentEditor } from '../components/CommentEditor';
import { useToast } from '@/hooks/use-toast';

// Mock the hooks
vi.mock('../hooks/useForum', () => ({
  useCreateComment: () => ({
    mutateAsync: vi.fn().mockResolvedValue({}),
  }),
  useUpdatePost: () => ({
    mutateAsync: vi.fn().mockResolvedValue({}),
  }),
}));

vi.mock('@/hooks/use-toast', () => ({
  useToast: () => ({
    toast: vi.fn(),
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
  <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
);

describe('CommentEditor', () => {
  it('renders comment editor correctly', () => {
    render(
      <Wrapper>
        <CommentEditor postId="post1" />
      </Wrapper>
    );

    expect(screen.getByPlaceholderText('写下你的评论...')).toBeInTheDocument();
    expect(screen.getByText('评论')).toBeInTheDocument();
  });

  it('renders reply editor when parentId is provided', () => {
    render(
      <Wrapper>
        <CommentEditor postId="post1" parentId="comment1" />
      </Wrapper>
    );

    expect(screen.getByPlaceholderText('回复评论...')).toBeInTheDocument();
    expect(screen.getByText('回复')).toBeInTheDocument();
  });

  it('shows character count', () => {
    render(
      <Wrapper>
        <CommentEditor postId="post1" />
      </Wrapper>
    );

    const textarea = screen.getByPlaceholderText('写下你的评论...');
    fireEvent.change(textarea, { target: { value: 'Test comment' } });

    expect(screen.getByText('12/5000')).toBeInTheDocument();
  });

  it('calls onSuccess when comment is submitted', async () => {
    const onSuccess = vi.fn();

    render(
      <Wrapper>
        <CommentEditor postId="post1" onSuccess={onSuccess} />
      </Wrapper>
    );

    const textarea = screen.getByPlaceholderText('写下你的评论...');
    fireEvent.change(textarea, { target: { value: 'Test comment content' } });

    const submitButton = screen.getByText('评论');
    fireEvent.click(submitButton);

    await waitFor(() => {
      expect(onSuccess).toHaveBeenCalled();
    });
  });
});
