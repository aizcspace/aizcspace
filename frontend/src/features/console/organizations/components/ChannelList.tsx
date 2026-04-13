/**
 * 频道列表组件
 * 左侧边栏显示项目频道、团队频道和私聊
 */

import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Hash,
  Lock,
  Globe,
  ChevronDown,
  ChevronRight,
  MessageSquare,
  Bell,
  Plus,
  Search,
  MoreHorizontal,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Badge } from '@/components/ui/badge';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import type { Channel } from '../types';
import { useCollaborationStore } from '../store/collaborationStore';
import { MOCK_CHANNELS } from '../mock/data';

// 频道项组件
function ChannelItem({
  channel,
  isActive,
  onClick,
}: {
  channel: Channel;
  isActive: boolean;
  onClick: () => void;
}) {
  const getIcon = () => {
    switch (channel.type) {
      case 'project':
        return channel.isPrivate ? (
          <Lock className="w-4 h-4" />
        ) : (
          <Globe className="w-4 h-4" />
        );
      case 'team':
        return <Hash className="w-4 h-4" />;
      case 'direct':
        return <MessageSquare className="w-4 h-4" />;
      case 'system':
        return <Bell className="w-4 h-4" />;
      default:
        return <Hash className="w-4 h-4" />;
    }
  };

  return (
    <TooltipProvider delayDuration={300}>
      <Tooltip>
        <TooltipTrigger asChild>
          <motion.button
            onClick={onClick}
            className={`w-full flex items-center gap-2 px-3 py-2 rounded-xl text-sm transition-all duration-200 group ${
              isActive
                ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-white border border-white/10'
                : 'text-gray-400 hover:bg-white/5 hover:text-gray-200'
            }`}
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
          >
            <span
              className={`flex-shrink-0 ${
                isActive ? 'text-blue-400' : 'text-gray-500'
              }`}
            >
              {getIcon()}
            </span>
            <span className="flex-1 truncate text-left">
              {channel.type === 'direct'
                ? channel.displayName
                : channel.name}
            </span>
            {channel.unreadCount > 0 && (
              <Badge
                variant="secondary"
                className="bg-blue-500/20 text-blue-300 border-blue-500/30 text-xs px-1.5 py-0"
              >
                {channel.unreadCount}
              </Badge>
            )}
            {isActive && (
              <motion.div
                layoutId="active-indicator"
                className="w-1 h-6 bg-gradient-to-b from-blue-500 to-purple-500 rounded-full"
              />
            )}
          </motion.button>
        </TooltipTrigger>
        <TooltipContent
          side="right"
          className="bg-slate-800/95 border-white/10 text-white"
        >
          <p>{channel.displayName}</p>
          {channel.description && (
            <p className="text-xs text-gray-400">{channel.description}</p>
          )}
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
}

// 频道分组组件
function ChannelGroup({
  title,
  channels,
  defaultExpanded = true,
  icon: Icon,
}: {
  title: string;
  channels: Channel[];
  defaultExpanded?: boolean;
  icon?: React.ComponentType<{ className?: string }>;
}) {
  const [isExpanded, setIsExpanded] = useState(defaultExpanded);
  const currentChannelId = useCollaborationStore(
    (state) => state.currentChannelId
  );
  const setCurrentChannel = useCollaborationStore(
    (state) => state.setCurrentChannel
  );

  if (channels.length === 0) return null;

  return (
    <div className="mb-2">
      <button
        onClick={() => setIsExpanded(!isExpanded)}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs font-semibold text-gray-500 uppercase tracking-wider hover:text-gray-400 transition-colors group"
      >
        {isExpanded ? (
          <ChevronDown className="w-3 h-3 transition-transform" />
        ) : (
          <ChevronRight className="w-3 h-3 transition-transform" />
        )}
        {Icon && <Icon className="w-3 h-3" />}
        <span className="flex-1 text-left">{title}</span>
        <span className="text-gray-600 group-hover:text-gray-500">
          {channels.length}
        </span>
      </button>

      <AnimatePresence>
        {isExpanded && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="space-y-0.5"
          >
            {channels.map((channel) => (
              <ChannelItem
                key={channel.id}
                channel={channel}
                isActive={currentChannelId === channel.id}
                onClick={() => setCurrentChannel(channel.id)}
              />
            ))}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// 主组件
export function ChannelList() {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const channels = MOCK_CHANNELS;
  const sidebarExpanded = useCollaborationStore(
    (state) => state.sidebarExpanded
  );

  // 分组频道
  const projectChannels = channels.filter((c) => c.type === 'project');
  const teamChannels = channels.filter((c) => c.type === 'team');
  const directChannels = channels.filter((c) => c.type === 'direct');
  const systemChannels = channels.filter((c) => c.type === 'system');

  // 搜索过滤
  const filterChannels = (channelList: Channel[]) => {
    if (!searchQuery) return channelList;
    return channelList.filter(
      (c) =>
        c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        c.displayName.toLowerCase().includes(searchQuery.toLowerCase())
    );
  };

  if (!sidebarExpanded) {
    return (
      <div className="w-16 h-full flex flex-col items-center py-4 border-r border-white/5 bg-slate-900/30">
        <div className="space-y-2">
          {channels.slice(0, 5).map((channel) => (
            <TooltipProvider key={channel.id} delayDuration={100}>
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    className="w-10 h-10 rounded-xl bg-slate-800/50 border border-white/10 flex items-center justify-center text-gray-400 hover:text-white hover:bg-slate-700/50 transition-all"
                  >
                    {channel.type === 'direct' ? (
                      <MessageSquare className="w-4 h-4" />
                    ) : (
                      <Hash className="w-4 h-4" />
                    )}
                  </button>
                </TooltipTrigger>
                <TooltipContent side="right">
                  {channel.displayName}
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="w-64 h-full flex flex-col border-r border-white/5 bg-slate-900/30">
      {/* 搜索栏 */}
      <div className="p-3 border-b border-white/5">
        <div className="relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
          <Input
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder={isZh ? '搜索频道...' : 'Search channels...'}
            className="pl-9 h-9 bg-slate-800/50 border-white/10 text-gray-200 placeholder:text-gray-500 focus:bg-slate-800 focus:border-blue-500/50 rounded-xl text-sm"
          />
        </div>
      </div>

      {/* 频道列表 */}
      <ScrollArea className="flex-1 px-2 py-3">
        <ChannelGroup
          title={isZh ? '项目频道' : 'Projects'}
          channels={filterChannels(projectChannels)}
          defaultExpanded={true}
          icon={Globe}
        />
        <ChannelGroup
          title={isZh ? '团队频道' : 'Teams'}
          channels={filterChannels(teamChannels)}
          defaultExpanded={true}
          icon={Hash}
        />
        <ChannelGroup
          title={isZh ? '私信' : 'Direct Messages'}
          channels={filterChannels(directChannels)}
          defaultExpanded={true}
          icon={MessageSquare}
        />
        <ChannelGroup
          title={isZh ? '系统' : 'System'}
          channels={filterChannels(systemChannels)}
          defaultExpanded={false}
          icon={Bell}
        />
      </ScrollArea>

      {/* 底部操作栏 */}
      <div className="p-3 border-t border-white/5">
        <Button
          variant="ghost"
          className="w-full justify-start gap-2 text-gray-400 hover:text-white hover:bg-white/5 rounded-xl"
        >
          <Plus className="w-4 h-4" />
          <span className="text-sm">{isZh ? '创建频道' : 'New Channel'}</span>
        </Button>
      </div>
    </div>
  );
}
