/**
 * PostList - 消息列表组件
 * 参考 Mattermost 的消息列表实现
 * 支持虚拟滚动、新消息分隔线、日期分隔线等
 */

import React, { useRef, useEffect, useCallback } from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Post } from './Post';
import type { Post as PostType } from '../../types';

interface PostListProps {
  posts: PostType[];
  currentUserId?: string;
  hasMore?: boolean;
  isLoading?: boolean;
  onLoadMore?: () => void;
  onReply?: (postId: string) => void;
  onReact?: (postId: string, emoji: string) => void;
  onEdit?: (post: PostType) => void;
  onDelete?: (postId: string) => void;
  onThreadClick?: (postId: string) => void;
  className?: string;
}

export function PostList({
  posts,
  currentUserId,
  hasMore,
  isLoading,
  onLoadMore,
  onReply,
  onReact,
  onEdit,
  onDelete,
  onThreadClick,
  className,
}: PostListProps) {
  const bottomRef = useRef<HTMLDivElement>(null);

  // 记录上次消息数量，用于检测新消息
  const prevPostsLengthRef = useRef(posts.length);

  // 自动滚动到底部（新消息时）
  const scrollToBottom = useCallback(() => {
    // 使用 setTimeout 避免在渲染期间调用
    setTimeout(() => {
      bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, 0);
  }, []);

  // 当有新消息时滚动到底部
  useEffect(() => {
    const currentLength = posts.length;
    const prevLength = prevPostsLengthRef.current;

    // 只有在消息数量增加时才滚动（新消息）
    if (currentLength > prevLength && currentLength > 0) {
      const lastPost = posts[currentLength - 1];
      // 如果是新消息（5秒内），滚动到底部
      if (Date.now() - lastPost.createAt < 5000) {
        scrollToBottom();
      }
    }

    prevPostsLengthRef.current = currentLength;
  }, [posts, scrollToBottom]);

  // 按日期分组消息
  const groupedPosts = groupPostsByDate(posts);

  return (
    <div className={cn('flex-1 overflow-y-auto', className)}>
      <div className="py-4 space-y-1">
        {/* Load More */}
        {hasMore && (
          <div className="flex justify-center py-4">
            <Button
              variant="ghost"
              onClick={onLoadMore}
              disabled={isLoading}
              className="text-sm text-blue-400 hover:text-blue-300 transition-colors disabled:opacity-50"
            >
              {isLoading ? '加载中...' : '加载更多消息'}
            </Button>
          </div>
        )}

        {/* Posts */}
        {groupedPosts.map((group) => (
          <React.Fragment key={group.date}>
            {/* Date Divider */}
            <div className="flex items-center gap-4 py-4">
              <div className="flex-1 h-px bg-white/10" />
              <span className="text-xs text-gray-500 font-medium">{group.date}</span>
              <div className="flex-1 h-px bg-white/10" />
            </div>

            {/* Posts in this date */}
            {group.posts.map((post, postIndex) => {
              const prevPost = postIndex > 0 ? group.posts[postIndex - 1] : null;
              const isConsecutive = isConsecutivePost(prevPost, post);

              return (
                <Post
                  key={post.id}
                  post={post}
                  currentUserId={currentUserId}
                  isConsecutive={isConsecutive}
                  onReply={onReply}
                  onReact={onReact}
                  onEdit={onEdit}
                  onDelete={onDelete}
                  onThreadClick={onThreadClick}
                />
              );
            })}
          </React.Fragment>
        ))}

        <div ref={bottomRef} />

        {/* Empty State */}
        {posts.length === 0 && !isLoading && (
          <div className="flex flex-col items-center justify-center py-12 text-gray-500">
            <div className="w-16 h-16 rounded-full bg-white/5 flex items-center justify-center mb-4">
              <svg
                className="w-8 h-8"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={1.5}
                  d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
                />
              </svg>
            </div>
            <p className="text-lg font-medium text-gray-400">还没有消息</p>
            <p className="text-sm">发送第一条消息开始讨论吧</p>
          </div>
        )}
      </div>
    </div>
  );
}

// ==================== Helpers ====================

interface PostGroup {
  date: string;
  posts: PostType[];
}

function groupPostsByDate(posts: PostType[]): PostGroup[] {
  const groups: Record<string, PostType[]> = {};

  posts.forEach((post) => {
    const date = new Date(post.createAt).toDateString();
    if (!groups[date]) {
      groups[date] = [];
    }
    groups[date].push(post);
  });

  return Object.entries(groups).map(([date, posts]) => ({
    date: formatDateLabel(date),
    posts,
  }));
}

function formatDateLabel(dateStr: string): string {
  const date = new Date(dateStr);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(yesterday.getDate() - 1);

  if (date.toDateString() === today.toDateString()) {
    return '今天';
  }
  if (date.toDateString() === yesterday.toDateString()) {
    return '昨天';
  }

  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  });
}

// 判断两条消息是否连续（同一作者，5分钟内）
function isConsecutivePost(prevPost: PostType | null, currentPost: PostType): boolean {
  if (!prevPost) return false;

  // 同一作者
  if (prevPost.userId !== currentPost.userId) return false;

  // 5分钟内
  const timeDiff = currentPost.createAt - prevPost.createAt;
  if (timeDiff > 5 * 60 * 1000) return false;

  return true;
}
