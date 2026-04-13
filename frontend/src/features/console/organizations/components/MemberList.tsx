/**
 * 成员列表组件
 * 显示在线成员、离线成员和 AI Agents
 */

import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  ChevronDown,
  ChevronRight,
  Bot,
  User,
  Crown,
  Shield,
  Circle,
  MoreHorizontal,
  Phone,
  Video,
  MessageSquare,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Badge } from '@/components/ui/badge';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import type { User as UserType, Agent } from '../types';
import { useCollaborationStore } from '../store/collaborationStore';
import { MOCK_USERS, MOCK_AGENTS } from '../mock/data';

// 状态指示器颜色
const statusColors = {
  online: 'bg-emerald-500',
  away: 'bg-amber-500',
  offline: 'bg-gray-500',
  busy: 'bg-red-500',
  dnd: 'bg-red-500',
};

// 成员项组件
function MemberItem({
  member,
  showActions = true,
}: {
  member: UserType | Agent;
  showActions?: boolean;
}) {
  const { isZh } = useLanguage();
  const isAgent = member.type === 'agent';
  const agent = isAgent ? (member as Agent) : null;
  const user = !isAgent ? (member as UserType) : null;

  const getRoleIcon = () => {
    if (user?.role === 'owner') return <Crown className="w-3 h-3 text-amber-400" />;
    if (user?.role === 'admin') return <Shield className="w-3 h-3 text-blue-400" />;
    if (isAgent) return <Bot className="w-3 h-3 text-purple-400" />;
    return null;
  };

  const getStatusText = () => {
    switch (member.status) {
      case 'online':
        return isZh ? '在线' : 'Online';
      case 'away':
        return isZh ? '离开' : 'Away';
      case 'offline':
        return isZh ? '离线' : 'Offline';
      case 'busy':
        return isZh ? '忙碌' : 'Busy';
      case 'dnd':
        return isZh ? '请勿打扰' : 'Do Not Disturb';
      default:
        return (member as any).status;
    }
  };

  return (
    <TooltipProvider delayDuration={300}>
      <Tooltip>
        <TooltipTrigger asChild>
          <motion.div
            className="group flex items-center gap-2 px-2 py-1.5 rounded-xl hover:bg-white/5 cursor-pointer transition-colors"
            whileHover={{ x: 2 }}
          >
            {/* 头像 */}
            <div className="relative flex-shrink-0">
              {member.avatar ? (
                <img
                  src={member.avatar}
                  alt={member.displayName}
                  className="w-8 h-8 rounded-full bg-slate-700"
                />
              ) : (
                <div className="w-8 h-8 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white text-xs font-medium">
                  {member.displayName.charAt(0).toUpperCase()}
                </div>
              )}
              {/* 状态指示器 */}
              <span
                className={`absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full border-2 border-slate-900 ${statusColors[member.status]}`}
              />
            </div>

            {/* 信息 */}
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-1.5">
                <span className="text-sm text-gray-200 truncate">
                  {member.displayName}
                </span>
                {getRoleIcon()}
              </div>
              <div className="text-xs text-gray-500 truncate">
                {isAgent ? (
                  <span className="text-purple-400/70">
                    {agent?.capabilities.slice(0, 2).join(', ')}
                    {agent?.capabilities.length && agent.capabilities.length > 2 ? '...' : ''}
                  </span>
                ) : (
                  getStatusText()
                )}
              </div>
            </div>

            {/* 操作按钮 */}
            {showActions && (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6 opacity-0 group-hover:opacity-100 transition-opacity"
                  >
                    <MoreHorizontal className="w-3 h-3" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent
                  align="end"
                  className="w-40 bg-slate-800/95 border-white/10"
                >
                  <DropdownMenuItem className="text-gray-200 focus:bg-white/10">
                    <MessageSquare className="w-4 h-4 mr-2" />
                    {isZh ? '发送消息' : 'Message'}
                  </DropdownMenuItem>
                  <DropdownMenuItem className="text-gray-200 focus:bg-white/10">
                    <Phone className="w-4 h-4 mr-2" />
                    {isZh ? '语音通话' : 'Voice Call'}
                  </DropdownMenuItem>
                  <DropdownMenuItem className="text-gray-200 focus:bg-white/10">
                    <Video className="w-4 h-4 mr-2" />
                    {isZh ? '视频通话' : 'Video Call'}
                  </DropdownMenuItem>
                  {isAgent && (
                    <>
                      <DropdownMenuSeparator className="bg-white/10" />
                      <DropdownMenuItem className="text-gray-200 focus:bg-white/10">
                        {isZh ? '查看任务' : 'View Tasks'}
                      </DropdownMenuItem>
                    </>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </motion.div>
        </TooltipTrigger>
        <TooltipContent
          side="right"
          className="bg-slate-800/95 border-white/10"
        >
          <div className="space-y-1">
            <p className="font-medium text-white">{member.displayName}</p>
            {isAgent && agent && (
              <>
                <p className="text-xs text-gray-400">{agent.description}</p>
                <div className="flex flex-wrap gap-1 pt-1">
                  {agent.capabilities.map((cap) => (
                    <Badge
                      key={cap}
                      variant="secondary"
                      className="bg-purple-500/20 text-purple-300 border-purple-500/30 text-xs"
                    >
                      {cap}
                    </Badge>
                  ))}
                </div>
              </>
            )}
          </div>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
}

// 成员分组组件
function MemberGroup({
  title,
  members,
  defaultExpanded = true,
  icon: Icon,
  badge,
}: {
  title: string;
  members: (UserType | Agent)[];
  defaultExpanded?: boolean;
  icon?: React.ComponentType<{ className?: string }>;
  badge?: string;
}) {
  const [isExpanded, setIsExpanded] = useState(defaultExpanded);

  if (members.length === 0) return null;

  return (
    <div className="mb-2">
      <button
        onClick={() => setIsExpanded(!isExpanded)}
        className="w-full flex items-center gap-2 px-2 py-1.5 text-xs font-semibold text-gray-500 uppercase tracking-wider hover:text-gray-400 transition-colors group"
      >
        {isExpanded ? (
          <ChevronDown className="w-3 h-3 transition-transform" />
        ) : (
          <ChevronRight className="w-3 h-3 transition-transform" />
        )}
        {Icon && <Icon className="w-3 h-3" />}
        <span className="flex-1 text-left">{title}</span>
        {badge && (
          <Badge
            variant="secondary"
            className="bg-gray-700/50 text-gray-400 text-xs"
          >
            {badge}
          </Badge>
        )}
        <span className="text-gray-600 group-hover:text-gray-500">
          {members.length}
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
            {members.map((member) => (
              <MemberItem key={member.id} member={member} />
            ))}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// 主组件
export function MemberList() {
  const { isZh } = useLanguage();
  const members = [...MOCK_USERS, ...MOCK_AGENTS];

  // 分组成员
  const agents = members.filter((m) => m.type === 'agent');
  const onlineUsers = members.filter(
    (m) => m.type === 'user' && (m.status === 'online' || m.status === 'away')
  );
  const offlineUsers = members.filter(
    (m) => m.type === 'user' && m.status === 'offline'
  );

  return (
    <div className="w-56 h-full flex flex-col border-l border-white/5 bg-slate-900/30">
      {/* 标题 */}
      <div className="px-4 py-3 border-b border-white/5">
        <h3 className="text-sm font-semibold text-gray-200">
          {isZh ? '成员' : 'Members'}
        </h3>
        <p className="text-xs text-gray-500 mt-0.5">
          {isZh ? `${members.length} 位成员` : `${members.length} members`}
        </p>
      </div>

      {/* 成员列表 */}
      <ScrollArea className="flex-1 px-2 py-3">
        {/* AI Agents */}
        <MemberGroup
          title={isZh ? 'AI Agents' : 'AI Agents'}
          members={agents}
          defaultExpanded={true}
          icon={Bot}
          badge={isZh ? '智能' : 'AI'}
        />

        {/* 在线用户 */}
        <MemberGroup
          title={isZh ? '在线' : 'Online'}
          members={onlineUsers}
          defaultExpanded={true}
          icon={Circle}
        />

        {/* 离线用户 */}
        <MemberGroup
          title={isZh ? '离线' : 'Offline'}
          members={offlineUsers}
          defaultExpanded={false}
          icon={User}
        />
      </ScrollArea>
    </div>
  );
}
