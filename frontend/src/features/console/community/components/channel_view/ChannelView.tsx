/**
 * ChannelView - 频道消息视图
 * 参考 Mattermost 的 channel_view 组件
 * 包含频道头部、消息列表、消息输入框
 */

import React, { useState, useCallback } from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Hash,
  Lock,
  Star,
  Users,
  Pin,
  Search,
  Info,
  MoreHorizontal,
  Send,
  Paperclip,
  Smile,
} from 'lucide-react';
import { PostList } from '../post/PostList';
import type { Channel, Post, User } from '../../types';

interface ChannelViewProps {
  channel: Channel;
  posts: Post[];
  currentUser: User;
  members?: User[];
  isLoading?: boolean;
  onSendMessage: (message: string, files?: File[]) => void;
  onReply: (postId: string) => void;
  onReact: (postId: string, emoji: string) => void;
  onEdit: (post: Post) => void;
  onDelete: (postId: string) => void;
  onThreadClick: (postId: string) => void;
  onToggleFavorite: () => void;
  onOpenChannelInfo: () => void;
  className?: string;
}

export function ChannelView({
  channel,
  posts,
  currentUser,
  members = [],
  isLoading,
  onSendMessage,
  onReply,
  onReact,
  onEdit,
  onDelete,
  onThreadClick,
  onToggleFavorite,
  onOpenChannelInfo,
  className,
}: ChannelViewProps) {
  // 添加 null 检查 - 如果 channel 为 null，显示空状态
  if (!channel) {
    return (
      <div className={cn('flex flex-col h-full bg-slate-900/30 items-center justify-center', className)}>
        <div className="text-center">
          <Hash className="w-12 h-12 text-gray-600 mx-auto mb-4" />
          <h3 className="text-lg font-medium text-gray-400">选择频道</h3>
          <p className="text-sm text-gray-500 mt-2">从左侧选择一个频道开始聊天</p>
        </div>
      </div>
    );
  }

  const [message, setMessage] = useState('');
  const [isTyping, setIsTyping] = useState(false);

  // 发送消息
  const handleSend = useCallback(() => {
    if (!message.trim()) return;
    onSendMessage(message);
    setMessage('');
    setIsTyping(false);
  }, [message, onSendMessage]);

  // 处理输入
  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setMessage(e.target.value);
    setIsTyping(e.target.value.length > 0);
  };

  // 处理键盘事件
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  // 获取频道图标
  const ChannelIcon = channel.type === 'private' ? Lock : Hash;

  return (
    <div className={cn('flex flex-col h-full bg-slate-900/30', className)}>
      {/* Channel Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-white/5 bg-slate-900/50">
        <div className="flex items-center gap-3">
          {/* Channel Icon */}
          <div className={cn(
            'w-8 h-8 rounded-lg flex items-center justify-center',
            channel.type === 'private' ? 'bg-red-500/20 text-red-400' : 'bg-blue-500/20 text-blue-400'
          )}>
            <ChannelIcon className="w-4 h-4" />
          </div>

          {/* Channel Info */}
          <div>
            <div className="flex items-center gap-2">
              <h2 className="font-semibold text-white">{channel.displayName}</h2>
              {channel.isFavorite && <Star className="w-3 h-3 text-yellow-400 fill-yellow-400" />}
            </div>
            {channel.description && (
              <p className="text-xs text-gray-500 truncate max-w-md">{channel.description}</p>
            )}
          </div>
        </div>

        {/* Header Actions */}
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="text-gray-400 hover:text-white hover:bg-white/5"
            onClick={onToggleFavorite}
          >
            <Star className={cn('w-4 h-4', channel.isFavorite && 'fill-yellow-400 text-yellow-400')} />
          </Button>

          <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white hover:bg-white/5">
            <Users className="w-4 h-4" />
          </Button>

          <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white hover:bg-white/5">
            <Pin className="w-4 h-4" />
          </Button>

          <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white hover:bg-white/5">
            <Search className="w-4 h-4" />
          </Button>

          <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white hover:bg-white/5">
            <Info className="w-4 h-4" />
          </Button>

          <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white hover:bg-white/5">
            <MoreHorizontal className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* Message List */}
      <PostList
        posts={posts}
        currentUserId={currentUser.id}
        onReply={onReply}
        onReact={onReact}
        onEdit={onEdit}
        onDelete={onDelete}
        onThreadClick={onThreadClick}
        className="flex-1"
      />

      {/* Message Input */}
      <div className="px-4 py-3 border-t border-white/5 bg-slate-900/50">
        <div className="flex items-end gap-2">
          {/* Attachment Button */}
          <Button
            variant="ghost"
            size="icon"
            className="flex-shrink-0 text-gray-400 hover:text-white hover:bg-white/5"
          >
            <Paperclip className="w-5 h-5" />
          </Button>

          {/* Input Area */}
          <div className="flex-1 relative">
            <Input
              value={message}
              onChange={handleInputChange}
              onKeyDown={handleKeyDown}
              placeholder={`发送消息到 #${channel.displayName}`}
              className="pr-20 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 min-h-[44px]"
            />

            {/* Input Actions */}
            <div className="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1">
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 text-gray-400 hover:text-white hover:bg-white/5"
              >
                <Smile className="w-4 h-4" />
              </Button>
            </div>
          </div>

          {/* Send Button */}
          <Button
            onClick={handleSend}
            disabled={!isTyping}
            className={cn(
              'flex-shrink-0 transition-all',
              isTyping
                ? 'bg-blue-500 hover:bg-blue-600 text-white'
                : 'bg-white/5 text-gray-500 cursor-not-allowed'
            )}
          >
            <Send className="w-4 h-4" />
          </Button>
        </div>

        {/* Typing Indicator */}
        <div className="h-5 mt-1 text-xs text-gray-500">
          {/* 可以显示"某某正在输入" */}
        </div>
      </div>
    </div>
  );
}

export default ChannelView;
