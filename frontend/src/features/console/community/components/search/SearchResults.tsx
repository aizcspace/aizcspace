/**
 * SearchResults - 搜索结果列表
 */

import React from 'react';
import { MessageSquare, Hash, Clock } from 'lucide-react';
import { cn } from '@/lib/utils';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import type { Post } from '../../types';

interface SearchResultsProps {
  posts: Post[];
  query: string;
  total: number;
  highlightText: (text: string, query: string) => React.ReactNode;
  onPostClick: (post: Post) => void;
}

export function SearchResults({
  posts,
  query,
  total,
  highlightText,
  onPostClick,
}: SearchResultsProps) {
  if (posts.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        <MessageSquare className="w-12 h-12 mx-auto mb-3 opacity-50" />
        <p>未找到包含 "{query}" 的消息</p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between text-sm text-gray-500">
        <span>
          找到 {total} 条结果
          {query && (
            <span className="ml-1">
              包含 "<span className="text-primary">{query}</span>"
            </span>
          )}
        </span>
      </div>

      <div className="space-y-2 max-h-[50vh] overflow-y-auto pr-2">
        {posts.map((post) => (
          <SearchResultItem
            key={post.id}
            post={post}
            highlightText={highlightText}
            query={query}
            onClick={() => onPostClick(post)}
          />
        ))}
      </div>
    </div>
  );
}

interface SearchResultItemProps {
  post: Post;
  query: string;
  highlightText: (text: string, query: string) => React.ReactNode;
  onClick: () => void;
}

function SearchResultItem({
  post,
  query,
  highlightText,
  onClick,
}: SearchResultItemProps) {
  // 格式化时间
  const formatTime = (timestamp: number): string => {
    const date = new Date(timestamp);
    const now = new Date();
    const isToday = date.toDateString() === now.toDateString();

    if (isToday) {
      return date.toLocaleTimeString('zh-CN', {
        hour: '2-digit',
        minute: '2-digit',
      });
    }

    return date.toLocaleDateString('zh-CN', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  // 截断消息内容
  const truncateMessage = (message: string, maxLength: number = 150): string => {
    if (message.length <= maxLength) return message;
    return message.substring(0, maxLength) + '...';
  };

  return (
    <div
      onClick={onClick}
      className={cn(
        'flex gap-3 p-3 rounded-lg cursor-pointer transition-colors',
        'bg-slate-800/50 hover:bg-slate-800 border border-white/5',
        'hover:border-white/10'
      )}
    >
      {/* 用户头像 */}
      <Avatar className="w-10 h-10 flex-shrink-0">
        <AvatarImage src={post.author?.avatar} />
        <AvatarFallback className="bg-gradient-to-br from-blue-500 to-indigo-500 text-white text-sm">
          {post.author?.display_name?.[0] || post.author?.username?.[0] || '?'}
        </AvatarFallback>
      </Avatar>

      {/* 内容 */}
      <div className="flex-1 min-w-0">
        {/* 头部信息 */}
        <div className="flex items-center gap-2 mb-1">
          <span className="font-medium text-white text-sm">
            {post.author?.display_name || post.author?.username || 'Unknown'}
          </span>
          <span className="text-xs text-gray-500">{formatTime(post.create_at)}</span>
          {post.reply_count > 0 && (
            <Badge variant="secondary" className="text-[10px] h-4">
              <MessageSquare className="w-2 h-2 mr-1" />
              {post.reply_count}
            </Badge>
          )}
        </div>

        {/* 消息内容 */}
        <p className="text-sm text-gray-300 line-clamp-2">
          {highlightText(truncateMessage(post.message), query)}
        </p>

        {/* 底部信息 */}
        <div className="flex items-center gap-3 mt-2 text-xs text-gray-500">
          <div className="flex items-center gap-1">
            <Hash className="w-3 h-3" />
            <span>{post.channel_id}</span>
          </div>
          {post.reactions && post.reactions.length > 0 && (
            <div className="flex items-center gap-1">
              {post.reactions.slice(0, 3).map((reaction, i) => (
                <span key={i} className="text-xs">
                  {reaction.emoji_name}
                </span>
              ))}
              {post.reactions.length > 3 && (
                <span>+{post.reactions.length - 3}</span>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default SearchResults;
