/**
 * ThreadView - 线程视图（右侧边栏）
 * 参考 Mattermost 的 RHS (Right Hand Side) Thread 设计
 * 显示消息的回复链
 */

import React, { useState, useCallback } from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  X,
  MessageSquare,
  Bell,
  BellOff,
  Send,
  Paperclip,
  Smile,
} from 'lucide-react';
import { Post } from '../post/Post';
import type { Post as PostType, User } from '../../types';

interface ThreadViewProps {
  rootPostId: string;
  posts: PostType[];
  currentUser: User;
  onClose: () => void;
  onSendReply: (message: string) => void;
  onReact: (postId: string, emoji: string) => void;
  className?: string;
}

export function ThreadView({
  rootPostId,
  posts,
  currentUser,
  onClose,
  onSendReply,
  onReact,
  className,
}: ThreadViewProps) {
  const [replyMessage, setReplyMessage] = useState('');
  const [isFollowing, setIsFollowing] = useState(true);

  // 获取根消息
  const rootPost = posts.find((p) => p.id === rootPostId);

  // 获取回复消息
  const replyPosts = posts.filter(
    (p) => p.rootId === rootPostId || p.parentId === rootPostId
  );

  // 发送回复
  const handleSendReply = useCallback(() => {
    if (!replyMessage.trim()) return;
    onSendReply(replyMessage);
    setReplyMessage('');
  }, [replyMessage, onSendReply]);

  // 处理键盘事件
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSendReply();
    }
  };

  if (!rootPost) {
    return (
      <div className={cn('flex flex-col h-full', className)}>
        <div className="flex items-center justify-between px-4 py-3 border-b border-white/5">
          <h3 className="font-semibold text-white">线程</h3>
          <Button variant="ghost" size="icon" onClick={onClose}>
            <X className="w-4 h-4" />
          </Button>
        </div>
        <div className="flex-1 flex items-center justify-center text-gray-500">
          消息不存在
        </div>
      </div>
    );
  }

  return (
    <div className={cn('flex flex-col h-full', className)}>
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-white/5 bg-slate-900/50">
        <div className="flex items-center gap-2">
          <MessageSquare className="w-4 h-4 text-gray-400" />
          <h3 className="font-semibold text-white">线程</h3>
          <Badge variant="secondary" className="bg-white/10 text-gray-300">
            {replyPosts.length}
          </Badge>
        </div>

        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="text-gray-400 hover:text-white"
            onClick={() => setIsFollowing(!isFollowing)}
          >
            {isFollowing ? (
              <Bell className="w-4 h-4" />
            ) : (
              <BellOff className="w-4 h-4" />
            )}
          </Button>

          <Button variant="ghost" size="icon" onClick={onClose} className="text-gray-400 hover:text-white">
            <X className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* Thread Content */}
      <div className="flex-1 overflow-y-auto">
        <div className="py-4">
          {/* Root Post */}
          <div className="px-4 pb-4 border-b border-white/5">
            <Post
              post={rootPost}
              currentUserId={currentUser.id}
              onReact={onReact}
            />
          </div>

          {/* Reply Count */}
          <div className="flex items-center gap-2 px-4 py-2">
            <div className="flex-1 h-px bg-white/10" />
            <span className="text-xs text-gray-500">
              {replyPosts.length} 条回复
            </span>
            <div className="flex-1 h-px bg-white/10" />
          </div>

          {/* Reply Posts */}
          <div className="space-y-1">
            {replyPosts.map((post) => (
              <Post
                key={post.id}
                post={post}
                currentUserId={currentUser.id}
                isConsecutive={false}
                onReact={onReact}
              />
            ))}
          </div>
        </div>
      </div>

      {/* Reply Input */}
      <div className="p-4 border-t border-white/5 bg-slate-900/50">
        <div className="flex items-end gap-2">
          <Button
            variant="ghost"
            size="icon"
            className="flex-shrink-0 text-gray-400 hover:text-white"
          >
            <Paperclip className="w-5 h-5" />
          </Button>

          <div className="flex-1 relative">
            <Input
              value={replyMessage}
              onChange={(e) => setReplyMessage(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="回复..."
              className="pr-12 bg-white/5 border-white/10 text-white placeholder:text-gray-500"
            />
            <div className="absolute right-2 top-1/2 -translate-y-1/2">
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 text-gray-400 hover:text-white"
              >
                <Smile className="w-4 h-4" />
              </Button>
            </div>
          </div>

          <Button
            onClick={handleSendReply}
            disabled={!replyMessage.trim()}
            className={cn(
              'flex-shrink-0',
              replyMessage.trim()
                ? 'bg-blue-500 hover:bg-blue-600'
                : 'bg-white/5 text-gray-500 cursor-not-allowed'
            )}
          >
            <Send className="w-4 h-4" />
          </Button>
        </div>
      </div>
    </div>
  );
}

export default ThreadView;
