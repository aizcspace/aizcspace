/**
 * ChannelSidebar - 频道侧边栏
 * 参考 Mattermost 的 channel sidebar
 * 显示当前团队的频道列表，支持分类折叠
 */

import React, { useState } from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Badge } from '@/components/ui/badge';
import {
  Hash,
  Lock,
  ChevronDown,
  ChevronRight,
  Plus,
  MoreHorizontal,
  Settings,
  MessageSquare,
  Users,
  Star,
} from 'lucide-react';
import type { Channel, ChannelCategory } from '../../types';

interface ChannelSidebarProps {
  teamName: string;
  categories: ChannelCategory[];
  channels: Channel[];
  currentChannelId?: string;
  onSelectChannel: (channelId: string) => void;
  onCreateChannel?: () => void;
  isLoading?: boolean;
  className?: string;
}

export function ChannelSidebar({
  teamName,
  categories,
  channels,
  currentChannelId,
  isLoading,
  onSelectChannel,
  onCreateChannel,
  className,
}: ChannelSidebarProps) {
  const [collapsedCategories, setCollapsedCategories] = useState<Set<string>>(new Set());
  const [isHoveringHeader, setIsHoveringHeader] = useState(false);

  const toggleCategory = (categoryId: string) => {
    const newCollapsed = new Set(collapsedCategories);
    if (newCollapsed.has(categoryId)) {
      newCollapsed.delete(categoryId);
    } else {
      newCollapsed.add(categoryId);
    }
    setCollapsedCategories(newCollapsed);
  };

  // 获取分类下的频道
  const getChannelsByCategory = (categoryId: string): Channel[] => {
    const category = categories.find((c) => c.id === categoryId);
    if (!category) return [];
    return channels.filter((ch) => category.channelIds.includes(ch.id));
  };

  return (
    <div className={cn(
      'w-64 flex flex-col bg-slate-900/50 border-r border-white/5',
      className
    )}>
      {/* Team Header */}
      <div
        className="px-4 py-3 border-b border-white/5 flex items-center justify-between cursor-pointer hover:bg-white/5 transition-colors"
        onMouseEnter={() => setIsHoveringHeader(true)}
        onMouseLeave={() => setIsHoveringHeader(false)}
      >
        <h2 className="font-semibold text-white truncate">{teamName}</h2>
        {isHoveringHeader && (
          <Button variant="ghost" size="icon" className="h-6 w-6 text-gray-400">
            <ChevronDown className="w-4 h-4" />
          </Button>
        )}
      </div>

      {/* Channel List */}
      <div className="flex-1 overflow-y-auto">
        <div className="py-2 space-y-1">
          {categories.map((category) => (
            <CategorySection
              key={category.id}
              category={category}
              channels={getChannelsByCategory(category.id)}
              currentChannelId={currentChannelId}
              isCollapsed={collapsedCategories.has(category.id)}
              onToggle={() => toggleCategory(category.id)}
              onSelectChannel={onSelectChannel}
              onCreateChannel={onCreateChannel}
            />
          ))}
        </div>
      </div>

      {/* Bottom Actions */}
      <div className="p-2 border-t border-white/5 space-y-1">
        <Button
          variant="ghost"
          size="sm"
          className="w-full justify-start text-gray-400 hover:text-white hover:bg-white/5"
        >
          <Settings className="w-4 h-4 mr-2" />
          设置
        </Button>
      </div>
    </div>
  );
}

// ==================== Category Section ====================

interface CategorySectionProps {
  category: ChannelCategory;
  channels: Channel[];
  currentChannelId?: string;
  isCollapsed: boolean;
  onToggle: () => void;
  onSelectChannel: (channelId: string) => void;
  onCreateChannel?: () => void;
}

function CategorySection({
  category,
  channels,
  currentChannelId,
  isCollapsed,
  onToggle,
  onSelectChannel,
  onCreateChannel,
}: CategorySectionProps) {
  const [isHovering, setIsHovering] = useState(false);

  // 计算未读数
  const totalUnread = channels.reduce((sum, ch) => sum + (ch.unread_count || 0), 0);
  const totalMentions = channels.reduce((sum, ch) => sum + (ch.mention_count || 0), 0);

  return (
    <Collapsible open={!isCollapsed}>
      <div
        className="px-3 py-1"
        onMouseEnter={() => setIsHovering(true)}
        onMouseLeave={() => setIsHovering(false)}
      >
        {/* Category Header */}
        <div className="flex items-center justify-between group">
          <CollapsibleTrigger>
            <button
              onClick={onToggle}
              className="flex items-center gap-1 text-xs font-semibold text-gray-400 hover:text-gray-200 transition-colors"
            >
              {isCollapsed ? (
                <ChevronRight className="w-3 h-3" />
              ) : (
                <ChevronDown className="w-3 h-3" />
              )}
              <span>{category.displayName}</span>
              {totalUnread > 0 && !isCollapsed && (
                <Badge variant="secondary" className="ml-1 h-4 px-1 text-[10px] bg-white/10">
                  {totalUnread}
                </Badge>
              )}
            </button>
          </CollapsibleTrigger>

          {/* Actions */}
          {isHovering && (
            <div className="flex items-center gap-0.5">
              <Button
                variant="ghost"
                size="icon"
                className="h-5 w-5 text-gray-500 hover:text-gray-300"
                onClick={onCreateChannel}
              >
                <Plus className="w-3 h-3" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                className="h-5 w-5 text-gray-500 hover:text-gray-300"
              >
                <MoreHorizontal className="w-3 h-3" />
              </Button>
            </div>
          )}
        </div>

        {/* Channel List */}
        <CollapsibleContent>
          <div className="mt-1 space-y-0.5">
            {channels.map((channel) => (
              <ChannelItem
                key={channel.id}
                channel={channel}
                isActive={channel.id === currentChannelId}
                onClick={() => onSelectChannel(channel.id)}
              />
            ))}
          </div>
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
}

// ==================== Channel Item ====================

interface ChannelItemProps {
  channel: Channel;
  isActive: boolean;
  onClick: () => void;
}

function ChannelItem({ channel, isActive, onClick }: ChannelItemProps) {
  const Icon = getChannelIcon(channel);
  const hasUnread = channel.unread_count > 0;
  const hasMentions = channel.mention_count > 0;

  return (
    <button
      onClick={onClick}
      className={cn(
        'w-full flex items-center gap-2 px-2 py-1.5 rounded text-sm transition-colors group',
        isActive
          ? 'bg-blue-500/20 text-white'
          : hasMentions
          ? 'text-white hover:bg-white/5'
          : hasUnread
          ? 'text-gray-200 hover:bg-white/5'
          : 'text-gray-400 hover:bg-white/5 hover:text-gray-200'
      )}
    >
      {/* Icon */}
      <span className={cn(
        'flex-shrink-0',
        isActive && 'text-blue-400',
        hasMentions && 'text-red-400'
      )}>
        <Icon className="w-4 h-4" />
      </span>

      {/* Name */}
      <span className={cn(
        'flex-1 truncate text-left',
        (hasUnread || hasMentions) && 'font-medium'
      )}>
        {channel.displayName}
      </span>

      {/* Unread Badge */}
      {hasMentions && (
        <Badge variant="destructive" className="h-5 min-w-5 px-1.5 text-xs">
          {channel.mention_count}
        </Badge>
      )}
      {hasUnread && !hasMentions && (
        <div className="w-2 h-2 rounded-full bg-white" />
      )}

      {/* Hover Actions */}
      <button
        className="opacity-0 group-hover:opacity-100 p-0.5 rounded hover:bg-white/10 transition-opacity"
      >
        <MoreHorizontal className="w-3 h-3" />
      </button>
    </button>
  );
}

// ==================== Helpers ====================

function getChannelIcon(channel: Channel) {
  if (channel.isFavorite) return Star;
  if (channel.type === 'private') return Lock;
  if (channel.type === 'direct') return MessageSquare;
  if (channel.type === 'group') return Users;
  return Hash;
}
