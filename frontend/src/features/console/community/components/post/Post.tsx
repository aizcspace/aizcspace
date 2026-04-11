/**
 * Post - 消息组件
 * 参考 Mattermost 的 post 组件设计
 * 支持消息内容、反应、附件、线程回复数等
 */

import React, { useState, useMemo } from 'react';
import { cn } from '@/lib/utils';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import {
  MoreHorizontal,
  Pin,
  Edit,
  Trash2,
  Smile,
  MessageSquare,
} from 'lucide-react';
import type { Post as PostType, User } from '../../types';
import { ReactionBar } from './ReactionBar';
import { EmojiPicker } from './EmojiPicker';

interface PostProps {
  post: PostType;
  currentUserId?: string;
  isFirstInThread?: boolean;
  isLastInThread?: boolean;
  isConsecutive?: boolean;
  onReply?: (postId: string) => void;
  onReact?: (postId: string, emoji: string) => void;
  onEdit?: (post: PostType) => void;
  onDelete?: (postId: string) => void;
  onThreadClick?: (postId: string) => void;
  className?: string;
}

export function Post({
  post,
  currentUserId,
  isConsecutive,
  onReply,
  onReact,
  onEdit,
  onDelete,
  onThreadClick,
  className,
}: PostProps) {
  const [isHovering, setIsHovering] = useState(false);
  const [showEmojiPicker, setShowEmojiPicker] = useState(false);

  const isOwnPost = post.user_id === currentUserId;
  const isEdited = post.edit_at > post.create_at;
  const hasReactions = post.reactions && post.reactions.length > 0;
  const hasThread = post.reply_count > 0;

  // 按 emoji 分组统计反应
  const reactionGroups = useMemo(() => {
    if (!post.reactions) return [];

    const groups = new Map<string, { count: number; hasCurrentUser: boolean }>();

    for (const reaction of post.reactions) {
      const existing = groups.get(reaction.emoji_name);
      if (existing) {
        existing.count++;
        if (reaction.user_id === currentUserId) {
          existing.hasCurrentUser = true;
        }
      } else {
        groups.set(reaction.emoji_name, {
          count: 1,
          hasCurrentUser: reaction.user_id === currentUserId,
        });
      }
    }

    return Array.from(groups.entries());
  }, [post.reactions, currentUserId]);

  // 格式化时间
  const formatTime = (timestamp: number): string => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  // 格式化日期（如果不是今天）
  const formatDate = (timestamp: number): string => {
    const date = new Date(timestamp);
    const now = new Date();
    const isToday = date.toDateString() === now.toDateString();

    if (isToday) return '';
    return date.toLocaleDateString('zh-CN', {
      month: 'short',
      day: 'numeric',
    });
  };

  // 处理反应点击
  const handleReact = (emoji: string) => {
    onReact?.(post.id, emoji);
    setShowEmojiPicker(false);
  };

  return (
    <div
      className={cn(
        'group relative py-1 px-4 hover:bg-white/[0.02] transition-colors',
        isConsecutive && 'pt-0.5',
        className
      )}
      onMouseEnter={() => setIsHovering(true)}
      onMouseLeave={() => setIsHovering(false)}
    >
      {/* Hover Actions */}
      {isHovering && (
        <div className="absolute top-1 right-4 flex items-center gap-0.5 bg-slate-800 border border-white/10 rounded-lg shadow-lg z-10">
          <ActionButton
            icon={Smile}
            onClick={() => setShowEmojiPicker(!showEmojiPicker)}
            isActive={showEmojiPicker}
          />
          <ActionButton icon={MessageSquare} onClick={() => onReply?.(post.id)} />
          {isOwnPost && <ActionButton icon={Edit} onClick={() => onEdit?.(post)} />}
          {isOwnPost && <ActionButton icon={Trash2} onClick={() => onDelete?.(post.id)} />}
          <ActionButton icon={MoreHorizontal} />
        </div>
      )}

      {/* Emoji Picker Popover */}
      {showEmojiPicker && (
        <div className="absolute top-10 right-4 z-20">
          <EmojiPicker
            onSelect={handleReact}
            onClose={() => setShowEmojiPicker(false)}
          />
        </div>
      )}

      <div className="flex gap-3">
        {/* Avatar - 只在非连续消息或第一条显示 */}
        {!isConsecutive ? (
          <Avatar className="w-10 h-10 flex-shrink-0 mt-0.5">
            <AvatarImage src={post.author?.avatar} />
            <AvatarFallback className="bg-gradient-to-br from-blue-500 to-indigo-500 text-white text-sm">
              {post.author?.display_name?.[0] || '?'}
            </AvatarFallback>
          </Avatar>
        ) : (
          <div className="w-10 flex-shrink-0" />
        )}

        {/* Content */}
        <div className="flex-1 min-w-0">
          {/* Header - 只在非连续消息显示 */}
          {!isConsecutive && (
            <div className="flex items-center gap-2 mb-0.5">
              <span className="font-semibold text-white text-sm">
                {post.author?.display_name || 'Unknown'}
              </span>
              <span className="text-xs text-gray-500">
                {formatDate(post.create_at)} {formatTime(post.create_at)}
              </span>
              {isEdited && (
                <span className="text-xs text-gray-500">(已编辑)</span>
              )}
              {post.is_pinned && (
                <Badge variant="secondary" className="h-4 px-1 text-[10px] bg-yellow-500/20 text-yellow-400 border-0">
                  <Pin className="w-2 h-2 mr-0.5" />
                  置顶
                </Badge>
              )}
            </div>
          )}

          {/* Message Body */}
          <div className="text-gray-200 text-sm whitespace-pre-wrap break-words">
            {post.message}
          </div>

          {/* Files Attachments */}
          {post.files && post.files.length > 0 && (
            <div className="flex flex-wrap gap-2 mt-2">
              {post.files.map((file) => (
                <FileAttachment key={file.id} file={file} />
              ))}
            </div>
          )}

          {/* Reactions */}
          {hasReactions && (
            <ReactionBar
              reactions={reactionGroups}
              onReact={(emoji) => onReact?.(post.id, emoji)}
              onOpenPicker={() => setShowEmojiPicker(true)}
            />
          )}

          {/* Thread Info */}
          {hasThread && (
            <button
              onClick={() => onThreadClick?.(post.id)}
              className="flex items-center gap-2 mt-2 text-xs text-blue-400 hover:text-blue-300 transition-colors"
            >
              <MessageSquare className="w-3 h-3" />
              <span>{post.reply_count} 条回复</span>
              {post.last_reply_at && (
                <span className="text-gray-500">
                  最后回复 {formatTime(post.last_reply_at)}
                </span>
              )}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

// ==================== Action Button ====================

interface ActionButtonProps {
  icon: React.ComponentType<{ className?: string }>;
  onClick?: () => void;
  isActive?: boolean;
}

function ActionButton({ icon: Icon, onClick, isActive }: ActionButtonProps) {
  return (
    <button
      onClick={onClick}
      className={cn(
        "p-1.5 rounded transition-colors",
        isActive
          ? "text-white bg-white/20"
          : "text-gray-400 hover:text-white hover:bg-white/10"
      )}
    >
      <Icon className="w-4 h-4" />
    </button>
  );
}

// ==================== File Attachment ====================

interface FileAttachmentProps {
  file: {
    id: string;
    name: string;
    size: number;
    mime_type: string;
    has_preview_image?: boolean;
    mini_preview?: string;
  };
}

function FileAttachment({ file }: FileAttachmentProps) {
  const isImage = file.mime_type?.startsWith('image/');

  // 格式化文件大小
  const formatSize = (bytes: number): string => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  if (isImage && file.mini_preview) {
    return (
      <div className="relative group cursor-pointer">
        <img
          src={file.mini_preview}
          alt={file.name}
          className="max-w-xs max-h-48 rounded-lg border border-white/10"
        />
        <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity rounded-lg flex items-center justify-center">
          <span className="text-white text-sm">{file.name}</span>
        </div>
      </div>
    );
  }

  return (
    <div className="flex items-center gap-2 p-2 rounded-lg bg-white/5 border border-white/10 hover:bg-white/10 transition-colors cursor-pointer max-w-xs">
      <div className="w-10 h-10 rounded bg-gradient-to-br from-blue-500/20 to-indigo-500/20 flex items-center justify-center">
        <span className="text-blue-400 text-xs">FILE</span>
      </div>
      <div className="flex-1 min-w-0">
        <p className="text-sm text-white truncate">{file.name}</p>
        <p className="text-xs text-gray-500">{formatSize(file.size)}</p>
      </div>
    </div>
  );
}

export default Post;
