/**
 * BotList - Bot 列表组件
 * 显示和管理团队的 Bot
 */

import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import {
  Bot,
  Plus,
  Settings,
  Trash2,
  RefreshCw,
  Webhook,
  Terminal,
  Cpu,
  MessageSquare,
  Copy,
  Check,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Badge } from '@/components/ui/badge';
import { communityApi, type Bot as BotType } from '../../services/communityApi';
import { useCommunityStore } from '../../store/communityStore';

interface BotListProps {
  className?: string;
}

const botTypeIcons = {
  internal: Bot,
  webhook: Webhook,
  slash_command: Terminal,
  ai_agent: Cpu,
};

const botTypeLabels = {
  internal: '内部 Bot',
  webhook: 'Webhook Bot',
  slash_command: '命令 Bot',
  ai_agent: 'AI Agent',
};

const botTypeColors = {
  internal: 'bg-blue-500/20 text-blue-400',
  webhook: 'bg-green-500/20 text-green-400',
  slash_command: 'bg-yellow-500/20 text-yellow-400',
  ai_agent: 'bg-purple-500/20 text-purple-400',
};

export function BotList({ className }: BotListProps) {
  const queryClient = useQueryClient();
  const { currentTeam } = useCommunityStore();
  const [selectedBot, setSelectedBot] = useState<BotType | null>(null);
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [isTokenDialogOpen, setIsTokenDialogOpen] = useState(false);
  const [newToken, setNewToken] = useState('');
  const [copied, setCopied] = useState(false);

  // 获取 Bot 列表
  const { data: bots = [], isLoading } = useQuery({
    queryKey: ['community', 'teams', currentTeam?.id, 'bots'],
    queryFn: () => communityApi.bot.getBots(currentTeam!.id),
    enabled: !!currentTeam?.id,
  });

  // 删除 Bot
  const deleteMutation = useMutation({
    mutationFn: (botId: string) => communityApi.bot.deleteBot(botId),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'teams', currentTeam?.id, 'bots'],
      });
      toast.success('Bot 已删除');
    },
    onError: () => {
      toast.error('删除 Bot 失败');
    },
  });

  // 重新生成 Token
  const regenerateTokenMutation = useMutation({
    mutationFn: (botId: string) => communityApi.bot.regenerateToken(botId),
    onSuccess: (data) => {
      setNewToken(data.access_token);
      setIsTokenDialogOpen(true);
      toast.success('Token 已重新生成');
    },
    onError: () => {
      toast.error('重新生成 Token 失败');
    },
  });

  // 复制 Token
  const copyToken = () => {
    navigator.clipboard.writeText(newToken);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  if (isLoading) {
    return (
      <div className={cn('p-4 space-y-3', className)}>
        <div className="h-12 bg-slate-800 rounded-lg animate-pulse" />
        <div className="h-12 bg-slate-800 rounded-lg animate-pulse" />
        <div className="h-12 bg-slate-800 rounded-lg animate-pulse" />
      </div>
    );
  }

  return (
    <div className={cn('flex flex-col h-full', className)}>
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-white/5">
        <div className="flex items-center gap-2">
          <Bot className="w-5 h-5 text-gray-400" />
          <h3 className="font-semibold text-white">Bot 管理</h3>
          <Badge variant="secondary" className="text-xs">
            {bots.length}
          </Badge>
        </div>
        <Button
          size="sm"
          onClick={() => setIsCreateOpen(true)}
          className="gap-1"
        >
          <Plus className="w-4 h-4" />
          创建 Bot
        </Button>
      </div>

      {/* Bot 列表 */}
      <div className="flex-1 overflow-y-auto p-2 space-y-1">
        {bots.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-40 text-gray-500">
            <Bot className="w-12 h-12 mb-2 opacity-50" />
            <p className="text-sm">暂无 Bot</p>
            <p className="text-xs mt-1">点击上方按钮创建</p>
          </div>
        ) : (
          bots.map((bot) => {
            const Icon = botTypeIcons[bot.type];
            return (
              <div
                key={bot.id}
                className={cn(
                  'group flex items-center gap-3 p-3 rounded-lg',
                  'hover:bg-white/5 transition-colors cursor-pointer',
                  selectedBot?.id === bot.id && 'bg-white/10'
                )}
                onClick={() => setSelectedBot(bot)}
              >
                {/* Bot 图标 */}
                <div
                  className={cn(
                    'w-10 h-10 rounded-lg flex items-center justify-center',
                    botTypeColors[bot.type]
                  )}
                >
                  <Icon className="w-5 h-5" />
                </div>

                {/* Bot 信息 */}
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-white truncate">
                      {bot.display_name || bot.username}
                    </span>
                    {bot.is_active ? (
                      <span className="w-2 h-2 rounded-full bg-green-500" />
                    ) : (
                      <span className="w-2 h-2 rounded-full bg-gray-500" />
                    )}
                  </div>
                  <div className="flex items-center gap-2 text-xs text-gray-500">
                    <span>@{bot.username}</span>
                    <span>·</span>
                    <span>{botTypeLabels[bot.type]}</span>
                  </div>
                </div>

                {/* 操作菜单 */}
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="opacity-0 group-hover:opacity-100 transition-opacity"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <Settings className="w-4 h-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem
                      onClick={() => {
                        setSelectedBot(bot);
                        // TODO: 打开编辑对话框
                      }}
                    >
                      <Settings className="w-4 h-4 mr-2" />
                      编辑设置
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      onClick={() => regenerateTokenMutation.mutate(bot.id)}
                    >
                      <RefreshCw className="w-4 h-4 mr-2" />
                      重新生成 Token
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                      className="text-red-400"
                      onClick={() => {
                        if (confirm('确定要删除这个 Bot 吗？')) {
                          deleteMutation.mutate(bot.id);
                        }
                      }}
                    >
                      <Trash2 className="w-4 h-4 mr-2" />
                      删除
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            );
          })
        )}
      </div>

      {/* 创建 Bot 对话框 */}
      <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>创建新 Bot</DialogTitle>
            <DialogDescription>
              创建 Bot 来自动化消息发送或集成 AI Agent
            </DialogDescription>
          </DialogHeader>
          {/* TODO: Bot 创建表单 */}
          <div className="space-y-4 py-4">
            <p className="text-sm text-gray-500">Bot 创建表单将在后续实现</p>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCreateOpen(false)}>
              取消
            </Button>
            <Button onClick={() => setIsCreateOpen(false)}>创建</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Token 显示对话框 */}
      <Dialog open={isTokenDialogOpen} onOpenChange={setIsTokenDialogOpen}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Bot className="w-5 h-5" />
              Bot Access Token
            </DialogTitle>
            <DialogDescription>
              请立即复制此 Token，它只会显示一次
            </DialogDescription>
          </DialogHeader>
          <div className="py-4">
            <div className="flex items-center gap-2 p-3 bg-slate-800 rounded-lg">
              <code className="flex-1 text-sm text-gray-300 break-all">
                {newToken}
              </code>
              <Button
                size="icon"
                variant="ghost"
                onClick={copyToken}
                className="shrink-0"
              >
                {copied ? (
                  <Check className="w-4 h-4 text-green-500" />
                ) : (
                  <Copy className="w-4 h-4" />
                )}
              </Button>
            </div>
            <p className="text-xs text-yellow-500 mt-2">
              警告：请安全保存此 Token，不要分享给他人
            </p>
          </div>
          <DialogFooter>
            <Button onClick={() => setIsTokenDialogOpen(false)}>完成</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default BotList;
