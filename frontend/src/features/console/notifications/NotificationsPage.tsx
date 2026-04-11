/**
 * 通知中心页面
 * 查看所有通知、筛选、标记已读
 */

import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Checkbox } from '@/components/ui/checkbox';
import { useToast } from '@/hooks/use-toast';
import {
  Bell,
  BellOff,
  Check,
  CheckCheck,
  Trash2,
  MoreVertical,
  AlertCircle,
  Info,
  CheckCircle,
  XCircle,
  AlertTriangle,
  Coins,
  Users,
  Calendar,
  Settings,
} from 'lucide-react';
import {
  fetchNotifications,
  fetchNotificationStats,
  markNotificationRead,
  markAllNotificationsRead,
  deleteNotification,
  type Notification,
} from './api';

export function NotificationsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [filterType, setFilterType] = useState('all');
  const [filterRead, setFilterRead] = useState('all');

  // Build query params from filters
  const listParams = {
    page: 1,
    page_size: 50,
    ...(filterType !== 'all' && { category: filterType }),
    ...(filterRead !== 'all' && { read: filterRead === 'true' }),
  };

  // Fetch notification list
  const { data: notificationsData, isLoading } = useQuery({
    queryKey: ['notifications', filterType, filterRead],
    queryFn: () => fetchNotifications(listParams),
  });

  // Fetch stats
  const { data: stats } = useQuery({
    queryKey: ['notifications-stats'],
    queryFn: fetchNotificationStats,
  });

  const notifications: Notification[] = notificationsData?.data ?? [];

  // Mark single as read
  const markAsReadMutation = useMutation({
    mutationFn: async (ids: string[]) => {
      await Promise.all(ids.map((id) => markNotificationRead(id)));
    },
    onSuccess: () => {
      toast({ title: '已标记为已读' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] });
      setSelectedIds([]);
    },
    onError: () => {
      toast({ title: '操作失败', variant: 'destructive' });
    },
  });

  // Mark all as read
  const markAllAsReadMutation = useMutation({
    mutationFn: markAllNotificationsRead,
    onSuccess: () => {
      toast({ title: '所有通知已标记为已读' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] });
    },
    onError: () => {
      toast({ title: '操作失败', variant: 'destructive' });
    },
  });

  // Delete notifications
  const deleteNotificationsMutation = useMutation({
    mutationFn: async (ids: string[]) => {
      await Promise.all(ids.map((id) => deleteNotification(id)));
    },
    onSuccess: () => {
      toast({ title: '通知已删除' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] });
      setSelectedIds([]);
    },
    onError: () => {
      toast({ title: '删除失败', variant: 'destructive' });
    },
  });

  const handleSelectAll = () => {
    if (selectedIds.length === notifications.length) {
      setSelectedIds([]);
    } else {
      setSelectedIds(notifications.map((n) => n.id));
    }
  };

  const handleToggleSelect = (id: string) => {
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((i) => i !== id) : [...prev, id]
    );
  };

  return (
    <div className="w-full py-6 space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between bg-slate-900/50 border border-white/10 backdrop-blur-sm rounded-xl p-6">
        <div className="flex items-center gap-4">
          <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
            <Bell className="h-6 w-6 text-blue-400" />
          </div>
          <div>
            <h1 className="text-2xl font-bold text-white">通知中心</h1>
            <p className="text-gray-400 mt-1">查看所有通知、筛选和管理您的消息</p>
          </div>
        </div>
        <div className="flex gap-3">
          {(stats?.unread_count ?? 0) > 0 && (
            <Button
              variant="outline"
              onClick={() => markAllAsReadMutation.mutate()}
              disabled={markAllAsReadMutation.isPending}
              className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
            >
              <CheckCheck className="h-4 w-4 mr-2" />
              全部已读
            </Button>
          )}
          <Button
            variant="outline"
            className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
            onClick={() => (window.location.href = '/console/personal')}
          >
            <Settings className="h-4 w-4 mr-2" />
            通知设置
          </Button>
        </div>
      </div>

      {/* Stats cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <StatsCard
          title="总通知"
          value={stats?.total_count ?? 0}
          color="blue"
          icon={<Bell className="h-4 w-4 text-blue-400" />}
          sub="累计所有通知"
        />
        <StatsCard
          title="未读"
          value={stats?.unread_count ?? 0}
          color="red"
          icon={<BellOff className="h-4 w-4 text-red-400" />}
          sub="待处理通知"
          valueClass="text-red-400"
        />
        <StatsCard
          title="今日新增"
          value={stats?.today_count ?? 0}
          color="emerald"
          icon={<Calendar className="h-4 w-4 text-emerald-400" />}
          sub="今天收到"
        />
        <StatsCard
          title="紧急通知"
          value={stats?.urgent_count ?? 0}
          color="amber"
          icon={<AlertCircle className="h-4 w-4 text-amber-400" />}
          sub="需要立即处理"
          valueClass="text-amber-400"
        />
      </div>

      {/* Filters and bulk actions */}
      <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
        <CardContent className="pt-6">
          <div className="flex items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <Checkbox
                checked={selectedIds.length === notifications.length && notifications.length > 0}
                onCheckedChange={handleSelectAll}
              />
              <span className="text-sm text-gray-400">
                {selectedIds.length > 0 ? `已选择 ${selectedIds.length} 项` : '全选'}
              </span>

              {selectedIds.length > 0 && (
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => markAsReadMutation.mutate(selectedIds)}
                    disabled={markAsReadMutation.isPending}
                    className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
                  >
                    <Check className="h-4 w-4 mr-1" />
                    标记已读
                  </Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    onClick={() => {
                      if (confirm('确定要删除选中的通知吗？')) {
                        deleteNotificationsMutation.mutate(selectedIds);
                      }
                    }}
                    disabled={deleteNotificationsMutation.isPending}
                  >
                    <Trash2 className="h-4 w-4 mr-1" />
                    删除
                  </Button>
                </div>
              )}
            </div>

            <div className="flex gap-2">
              <Select value={filterType} onValueChange={setFilterType}>
                <SelectTrigger className="w-[150px] bg-slate-900/50 border-white/10 text-white">
                  <SelectValue placeholder="筛选类型" />
                </SelectTrigger>
                <SelectContent className="bg-slate-900 border-white/10">
                  <SelectItem value="all" className="text-white">所有类型</SelectItem>
                  <SelectItem value="system" className="text-white">系统通知</SelectItem>
                  <SelectItem value="project" className="text-white">项目</SelectItem>
                  <SelectItem value="billing" className="text-white">账单</SelectItem>
                  <SelectItem value="security" className="text-white">安全</SelectItem>
                  <SelectItem value="social" className="text-white">社交</SelectItem>
                </SelectContent>
              </Select>

              <Select value={filterRead} onValueChange={setFilterRead}>
                <SelectTrigger className="w-[150px] bg-slate-900/50 border-white/10 text-white">
                  <SelectValue placeholder="筛选状态" />
                </SelectTrigger>
                <SelectContent className="bg-slate-900 border-white/10">
                  <SelectItem value="all" className="text-white">所有状态</SelectItem>
                  <SelectItem value="false" className="text-white">未读</SelectItem>
                  <SelectItem value="true" className="text-white">已读</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Notification list */}
      <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
        <CardHeader>
          <CardTitle className="text-white">通知列表</CardTitle>
          <CardDescription className="text-gray-400">按时间倒序排列，点击查看详情</CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex items-center justify-center py-12">
              <div className="w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full animate-spin mr-3" />
              <span className="text-gray-400">加载中...</span>
            </div>
          ) : notifications.length === 0 ? (
            <div className="text-center py-12">
              <div className="w-16 h-16 rounded-xl bg-slate-950/50 flex items-center justify-center mx-auto mb-4">
                <Bell className="h-8 w-8 text-gray-500" />
              </div>
              <p className="text-gray-400">暂无通知</p>
            </div>
          ) : (
            <div className="space-y-3">
              {notifications.map((notification) => (
                <NotificationItem
                  key={notification.id}
                  notification={notification}
                  selected={selectedIds.includes(notification.id)}
                  onToggleSelect={handleToggleSelect}
                  onMarkRead={(id) => markAsReadMutation.mutate([id])}
                  onDelete={(id) => {
                    if (confirm('确定要删除此通知吗？')) {
                      deleteNotificationsMutation.mutate([id]);
                    }
                  }}
                />
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

// ---- Sub-components ----

interface StatsCardProps {
  title: string;
  value: number;
  color: string;
  icon: React.ReactNode;
  sub: string;
  valueClass?: string;
}

function StatsCard({ title, value, color, icon, sub, valueClass = 'text-white' }: StatsCardProps) {
  const gradients: Record<string, string> = {
    blue: 'from-blue-500/20 to-cyan-500/20',
    red: 'from-red-500/20 to-pink-500/20',
    emerald: 'from-emerald-500/20 to-green-500/20',
    amber: 'from-amber-500/20 to-orange-500/20',
  };
  return (
    <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
        <CardTitle className="text-sm font-medium text-gray-400">{title}</CardTitle>
        <div className={`w-8 h-8 rounded-lg bg-gradient-to-br ${gradients[color] ?? gradients.blue} flex items-center justify-center`}>
          {icon}
        </div>
      </CardHeader>
      <CardContent>
        <div className={`text-2xl font-bold ${valueClass}`}>{value}</div>
        <div className="text-xs text-gray-500 mt-1">{sub}</div>
      </CardContent>
    </Card>
  );
}

interface NotificationItemProps {
  notification: Notification;
  selected: boolean;
  onToggleSelect: (id: string) => void;
  onMarkRead: (id: string) => void;
  onDelete: (id: string) => void;
}

function NotificationItem({
  notification,
  selected,
  onToggleSelect,
  onMarkRead,
  onDelete,
}: NotificationItemProps) {
  const icon = getNotificationIcon(notification.type);
  const priorityColor = getPriorityColor(notification.priority);

  return (
    <div
      className={`flex items-start gap-3 p-4 rounded-xl border transition-all duration-300 ${
        notification.read
          ? 'bg-slate-950/30 border-white/5'
          : 'bg-slate-800/50 border-blue-500/30 hover:bg-slate-700/50'
      } ${selected ? 'ring-2 ring-blue-500' : ''}`}
    >
      <Checkbox
        checked={selected}
        onCheckedChange={() => onToggleSelect(notification.id)}
        className="mt-1 border-white/30 data-[state=checked]:bg-blue-500 data-[state=checked]:border-blue-500"
      />

      <div className={`p-2 rounded-lg ${priorityColor}`}>{icon}</div>

      <div className="flex-1 min-w-0">
        <div className="flex items-start justify-between gap-2">
          <div className="flex-1">
            <div className="flex items-center gap-2">
              <h4 className={`font-semibold ${notification.read ? 'text-gray-400' : 'text-white'}`}>
                {notification.title}
              </h4>
              {!notification.read && (
                <Badge variant="default" className="text-xs bg-blue-500">新</Badge>
              )}
              <PriorityBadge priority={notification.priority} />
            </div>
            <p className="text-sm text-gray-400 mt-1">{notification.content}</p>
            {notification.action_url && (
              <Button variant="link" size="sm" asChild className="px-0 h-auto mt-1 text-blue-400 hover:text-blue-300">
                <a href={notification.action_url}>查看详情 →</a>
              </Button>
            )}
          </div>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="sm" className="text-gray-400 hover:text-white hover:bg-white/10">
                <MoreVertical className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="bg-slate-900 border-white/10">
              {!notification.read && (
                <DropdownMenuItem
                  onClick={() => onMarkRead(notification.id)}
                  className="text-gray-300 focus:text-white focus:bg-white/10"
                >
                  <Check className="h-4 w-4 mr-2" />
                  标记为已读
                </DropdownMenuItem>
              )}
              <DropdownMenuItem
                className="text-red-400 focus:text-red-400 focus:bg-red-500/10"
                onClick={() => onDelete(notification.id)}
              >
                <Trash2 className="h-4 w-4 mr-2" />
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        <div className="text-xs text-gray-500 mt-2">{formatRelativeTime(notification.created_at)}</div>
      </div>
    </div>
  );
}

function getNotificationIcon(type: string): React.ReactNode {
  const icons: Record<string, React.ReactNode> = {
    system: <Settings className="h-4 w-4 text-blue-400" />,
    info: <Info className="h-4 w-4 text-cyan-400" />,
    success: <CheckCircle className="h-4 w-4 text-emerald-400" />,
    warning: <AlertTriangle className="h-4 w-4 text-amber-400" />,
    error: <XCircle className="h-4 w-4 text-red-400" />,
    billing: <Coins className="h-4 w-4 text-purple-400" />,
    project: <Users className="h-4 w-4 text-indigo-400" />,
    security: <AlertCircle className="h-4 w-4 text-orange-400" />,
  };
  return icons[type] ?? <Bell className="h-4 w-4 text-gray-400" />;
}

function getPriorityColor(priority: string): string {
  const colors: Record<string, string> = {
    low: 'bg-slate-700/50 text-slate-400',
    normal: 'bg-blue-500/20 text-blue-400',
    high: 'bg-amber-500/20 text-amber-400',
    urgent: 'bg-red-500/20 text-red-400',
  };
  return colors[priority] ?? colors.normal;
}

function PriorityBadge({ priority }: { priority: string }) {
  if (priority === 'low' || priority === 'normal') return null;
  const variants: Record<string, { className: string; label: string }> = {
    high: { className: 'bg-amber-500/20 text-amber-400 border-amber-500/30', label: '重要' },
    urgent: { className: 'bg-red-500/20 text-red-400 border-red-500/30', label: '紧急' },
  };
  const config = variants[priority];
  if (!config) return null;
  return <Badge variant="outline" className={`text-xs ${config.className}`}>{config.label}</Badge>;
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
