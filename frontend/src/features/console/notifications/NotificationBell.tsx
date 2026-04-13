/**
 * NotificationBell - 顶部导航栏铃铛图标组件
 * 显示未读通知数量，点击跳转通知中心
 */

import React from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigationAdapter } from '@/packages/core/platform';
import { usePageVisible } from '@/hooks/usePageVisible';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Bell,
  CheckCheck,
  ExternalLink,
  AlertCircle,
  CheckCircle,
  Info,
  XCircle,
  AlertTriangle,
  Coins,
  Users,
  Settings,
} from 'lucide-react';
import {
  fetchNotifications,
  fetchUnreadCount,
  markNotificationRead,
  markAllNotificationsRead,
  type Notification,
} from './api';

/** Polling interval for unread count (ms) */
const POLL_INTERVAL = 5000;

export function NotificationBell() {
  const navigation = useNavigationAdapter();
  const isVisible = usePageVisible();
  const queryClient = useQueryClient();

  // Poll unread count
  const { data: unreadCount = 0 } = useQuery({
    queryKey: ['notifications-unread-count'],
    queryFn: fetchUnreadCount,
    enabled: isVisible,
    refetchInterval: POLL_INTERVAL,
  });

  // Fetch recent unread notifications for the dropdown preview
  const { data: previewData } = useQuery({
    queryKey: ['notifications-preview'],
    queryFn: () => fetchNotifications({ page: 1, page_size: 5, read: false }),
    enabled: isVisible,
    refetchInterval: POLL_INTERVAL,
  });

  const recentNotifications: Notification[] = previewData?.data ?? [];

  const markReadMutation = useMutation({
    mutationFn: markNotificationRead,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-preview'] });
    },
  });

  const markAllReadMutation = useMutation({
    mutationFn: markAllNotificationsRead,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-preview'] });
    },
  });

  const handleNotificationClick = (n: Notification) => {
    if (!n.read) {
      markReadMutation.mutate(n.id);
    }
    if (n.action_url) {
      navigation.push(n.action_url);
    }
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="relative text-gray-400 hover:text-white hover:bg-white/10"
          aria-label={`通知 ${unreadCount > 0 ? `(${unreadCount}条未读)` : ''}`}
        >
          <Bell className="h-5 w-5" />
          {unreadCount > 0 && (
            <Badge
              className="absolute -top-1 -right-1 min-w-[18px] h-[18px] p-0 flex items-center justify-center text-[10px] bg-red-500 text-white border-0 rounded-full"
            >
              {unreadCount > 99 ? '99+' : unreadCount}
            </Badge>
          )}
        </Button>
      </DropdownMenuTrigger>

      <DropdownMenuContent
        align="end"
        className="w-80 bg-slate-900 border-white/10 shadow-xl"
        sideOffset={8}
      >
        <DropdownMenuLabel className="flex items-center justify-between py-3">
          <span className="text-white font-semibold">通知中心</span>
          {unreadCount > 0 && (
            <Button
              variant="ghost"
              size="sm"
              className="h-6 px-2 text-xs text-blue-400 hover:text-blue-300 hover:bg-transparent"
              onClick={() => markAllReadMutation.mutate()}
              disabled={markAllReadMutation.isPending}
            >
              <CheckCheck className="h-3 w-3 mr-1" />
              全部已读
            </Button>
          )}
        </DropdownMenuLabel>

        <DropdownMenuSeparator className="bg-white/10" />

        {recentNotifications.length === 0 ? (
          <div className="py-8 text-center">
            <Bell className="h-8 w-8 text-gray-600 mx-auto mb-2" />
            <p className="text-sm text-gray-500">暂无未读通知</p>
          </div>
        ) : (
          <div className="max-h-72 overflow-y-auto">
            {recentNotifications.map((n) => (
              <DropdownMenuItem
                key={n.id}
                className="flex items-start gap-3 px-4 py-3 cursor-pointer focus:bg-white/5 rounded-none"
                onClick={() => handleNotificationClick(n)}
              >
                <div className={`mt-0.5 p-1.5 rounded-lg flex-shrink-0 ${getIconBg(n.type)}`}>
                  {getNotificationIcon(n.type)}
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-white truncate">{n.title}</p>
                  <p className="text-xs text-gray-400 mt-0.5 line-clamp-2">{n.content}</p>
                  <p className="text-xs text-gray-600 mt-1">{formatRelativeTime(n.created_at)}</p>
                </div>
                {!n.read && (
                  <div className="w-2 h-2 rounded-full bg-blue-500 flex-shrink-0 mt-1.5" />
                )}
              </DropdownMenuItem>
            ))}
          </div>
        )}

        <DropdownMenuSeparator className="bg-white/10" />

        <DropdownMenuItem
          className="justify-center py-3 text-blue-400 hover:text-blue-300 focus:bg-white/5 cursor-pointer"
          onClick={() => navigation.push('/console/notifications')}
        >
          <ExternalLink className="h-4 w-4 mr-2" />
          查看全部通知
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

// ---- Helpers ----

function getNotificationIcon(type: string): React.ReactNode {
  const size = 'h-3.5 w-3.5';
  const icons: Record<string, React.ReactNode> = {
    system:   <Settings      className={`${size} text-blue-400`} />,
    info:     <Info          className={`${size} text-cyan-400`} />,
    success:  <CheckCircle   className={`${size} text-emerald-400`} />,
    warning:  <AlertTriangle className={`${size} text-amber-400`} />,
    error:    <XCircle       className={`${size} text-red-400`} />,
    billing:  <Coins         className={`${size} text-purple-400`} />,
    project:  <Users         className={`${size} text-indigo-400`} />,
    security: <AlertCircle   className={`${size} text-orange-400`} />,
  };
  return icons[type] ?? <Bell className={`${size} text-gray-400`} />;
}

function getIconBg(type: string): string {
  const bgs: Record<string, string> = {
    system:   'bg-blue-500/20',
    info:     'bg-cyan-500/20',
    success:  'bg-emerald-500/20',
    warning:  'bg-amber-500/20',
    error:    'bg-red-500/20',
    billing:  'bg-purple-500/20',
    project:  'bg-indigo-500/20',
    security: 'bg-orange-500/20',
  };
  return bgs[type] ?? 'bg-slate-700/50';
}

function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);

  if (seconds < 60) return '刚刚';
  if (minutes < 60) return `${minutes} 分钟前`;
  if (hours < 24) return `${hours} 小时前`;
  if (days < 7) return `${days} 天前`;
  return date.toLocaleDateString('zh-CN');
}
