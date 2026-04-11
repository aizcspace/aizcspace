/**
 * 通知中心页面
 * 查看所有通知、筛选、标记已读
 */

import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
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

const API_BASE = '/api/v1/notifications';

interface Notification {
  notification_id: string;
  user_id: string;
  type: string;
  title: string;
  message: string;
  data: any;
  read: boolean;
  priority: 'low' | 'normal' | 'high' | 'urgent';
  category: string;
  action_url: string | null;
  created_at: string;
}

export function NotificationsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [filterType, setFilterType] = useState('all');
  const [filterRead, setFilterRead] = useState('all');

  // 获取通知列表
  const { data: notificationsData, isLoading } = useQuery({
    queryKey: ['notifications', filterType, filterRead],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (filterType !== 'all') params.set('type', filterType);
      if (filterRead !== 'all') params.set('read', filterRead);

      const res = await fetch(`${API_BASE}?${params}`);
      if (!res.ok) throw new Error('Failed to fetch notifications');
      return res.json();
    },
  });

  // 获取统计信息
  const { data: statsData } = useQuery({
    queryKey: ['notifications-stats'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/stats`);
      if (!res.ok) throw new Error('Failed to fetch stats');
      return res.json();
    },
  });

  const notifications = notificationsData?.notifications || [];
  const stats = statsData?.stats || {};

  // 标记为已读
  const markAsReadMutation = useMutation({
    mutationFn: async (notificationIds: string[]) => {
      const res = await fetch(`${API_BASE}/mark-read`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ notification_ids: notificationIds }),
      });
      if (!res.ok) throw new Error('Failed to mark as read');
      return res.json();
    },
    onSuccess: () => {
      toast({ title: '已标记为已读' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      setSelectedIds([]);
    },
  });

  // 标记为未读
  const markAsUnreadMutation = useMutation({
    mutationFn: async (notificationIds: string[]) => {
      const res = await fetch(`${API_BASE}/mark-unread`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ notification_ids: notificationIds }),
      });
      if (!res.ok) throw new Error('Failed to mark as unread');
      return res.json();
    },
    onSuccess: () => {
      toast({ title: '已标记为未读' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      setSelectedIds([]);
    },
  });

  // 删除通知
  const deleteNotificationsMutation = useMutation({
    mutationFn: async (notificationIds: string[]) => {
      const res = await fetch(`${API_BASE}/delete`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ notification_ids: notificationIds }),
      });
      if (!res.ok) throw new Error('Failed to delete notifications');
      return res.json();
    },
    onSuccess: () => {
      toast({ title: '通知已删除' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
      setSelectedIds([]);
    },
  });

  // 全部标记为已读
  const markAllAsReadMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${API_BASE}/mark-all-read`, {
        method: 'POST',
      });
      if (!res.ok) throw new Error('Failed to mark all as read');
      return res.json();
    },
    onSuccess: () => {
      toast({ title: '所有通知已标记为已读' });
      queryClient.invalidateQueries({ queryKey: ['notifications'] });
      queryClient.invalidateQueries({ queryKey: ['notifications-stats'] });
    },
  });

  const handleSelectAll = () => {
    if (selectedIds.length === notifications.length) {
      setSelectedIds([]);
    } else {
      setSelectedIds(notifications.map((n: Notification) => n.notification_id));
    }
  };

  const handleToggleSelect = (id: string) => {
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((i) => i !== id) : [...prev, id]
    );
  };

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="container mx-auto py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold flex items-center gap-2">
            <Bell className="h-8 w-8" />
            通知中心
          </h1>
          <p className="text-muted-foreground mt-2">
            查看所有通知、筛选和管理您的消息
          </p>
        </div>
        <div className="flex gap-2">
          {stats.unread_count > 0 && (
            <Button
              variant="outline"
              onClick={() => markAllAsReadMutation.mutate()}
              disabled={markAllAsReadMutation.isPending}
            >
              <CheckCheck className="h-4 w-4 mr-2" />
              全部已读
            </Button>
          )}
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总通知</CardTitle>
            <Bell className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total_count || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">未读</CardTitle>
            <BellOff className="h-4 w-4 text-red-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-red-600">{stats.unread_count || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">今日新增</CardTitle>
            <Calendar className="h-4 w-4 text-blue-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.today_count || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">紧急通知</CardTitle>
            <AlertCircle className="h-4 w-4 text-orange-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.urgent_count || 0}</div>
          </CardContent>
        </Card>
      </div>

      {/* 筛选和批量操作 */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <Checkbox
                checked={selectedIds.length === notifications.length && notifications.length > 0}
                onCheckedChange={handleSelectAll}
              />
              <span className="text-sm text-muted-foreground">
                {selectedIds.length > 0 ? `已选择 ${selectedIds.length} 项` : '全选'}
              </span>

              {selectedIds.length > 0 && (
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => markAsReadMutation.mutate(selectedIds)}
                    disabled={markAsReadMutation.isPending}
                  >
                    <Check className="h-4 w-4 mr-1" />
                    标记已读
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => markAsUnreadMutation.mutate(selectedIds)}
                    disabled={markAsUnreadMutation.isPending}
                  >
                    <BellOff className="h-4 w-4 mr-1" />
                    标记未读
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
                <SelectTrigger className="w-[150px]">
                  <SelectValue placeholder="筛选类型" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">所有类型</SelectItem>
                  <SelectItem value="system">系统通知</SelectItem>
                  <SelectItem value="project">项目</SelectItem>
                  <SelectItem value="billing">账单</SelectItem>
                  <SelectItem value="security">安全</SelectItem>
                  <SelectItem value="social">社交</SelectItem>
                </SelectContent>
              </Select>

              <Select value={filterRead} onValueChange={setFilterRead}>
                <SelectTrigger className="w-[150px]">
                  <SelectValue placeholder="筛选状态" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">所有状态</SelectItem>
                  <SelectItem value="false">未读</SelectItem>
                  <SelectItem value="true">已读</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 通知列表 */}
      <Card>
        <CardHeader>
          <CardTitle>通知列表</CardTitle>
          <CardDescription>
            按时间倒序排列，点击查看详情
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="text-center py-8">加载中...</div>
          ) : notifications.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              暂无通知
            </div>
          ) : (
            <div className="space-y-2">
              {notifications.map((notification: Notification) => (
                <NotificationItem
                  key={notification.notification_id}
                  notification={notification}
                  selected={selectedIds.includes(notification.notification_id)}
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

// 通知项组件
function NotificationItem({
  notification,
  selected,
  onToggleSelect,
  onMarkRead,
  onDelete,
}: {
  notification: Notification;
  selected: boolean;
  onToggleSelect: (id: string) => void;
  onMarkRead: (id: string) => void;
  onDelete: (id: string) => void;
}) {
  const icon = getNotificationIcon(notification.type);
  const priorityColor = getPriorityColor(notification.priority);

  return (
    <div
      className={`flex items-start gap-3 p-4 rounded-lg border transition-colors ${
        notification.read ? 'bg-muted/30' : 'bg-background'
      } ${selected ? 'ring-2 ring-primary' : ''} hover:bg-muted/50`}
    >
      {/* 复选框 */}
      <Checkbox
        checked={selected}
        onCheckedChange={() => onToggleSelect(notification.notification_id)}
        className="mt-1"
      />

      {/* 图标 */}
      <div className={`p-2 rounded-full ${priorityColor}`}>
        {icon}
      </div>

      {/* 内容 */}
      <div className="flex-1 min-w-0">
        <div className="flex items-start justify-between gap-2">
          <div className="flex-1">
            <div className="flex items-center gap-2">
              <h4 className={`font-semibold ${notification.read ? 'text-muted-foreground' : ''}`}>
                {notification.title}
              </h4>
              {!notification.read && (
                <Badge variant="default" className="text-xs">新</Badge>
              )}
              <PriorityBadge priority={notification.priority} />
            </div>
            <p className="text-sm text-muted-foreground mt-1">{notification.message}</p>
            {notification.action_url && (
              <Button variant="link" size="sm" asChild className="px-0 h-auto mt-1">
                <a href={notification.action_url}>查看详情 →</a>
              </Button>
            )}
          </div>

          {/* 操作菜单 */}
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="sm">
                <MoreVertical className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {!notification.read && (
                <DropdownMenuItem onClick={() => onMarkRead(notification.notification_id)}>
                  <Check className="h-4 w-4 mr-2" />
                  标记为已读
                </DropdownMenuItem>
              )}
              <DropdownMenuItem
                className="text-destructive"
                onClick={() => onDelete(notification.notification_id)}
              >
                <Trash2 className="h-4 w-4 mr-2" />
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        {/* 时间 */}
        <div className="text-xs text-muted-foreground mt-2">
          {formatRelativeTime(notification.created_at)}
        </div>
      </div>
    </div>
  );
}

// 获取通知图标
function getNotificationIcon(type: string) {
  const icons: Record<string, React.ReactNode> = {
    system: <Settings className="h-4 w-4" />,
    info: <Info className="h-4 w-4" />,
    success: <CheckCircle className="h-4 w-4" />,
    warning: <AlertTriangle className="h-4 w-4" />,
    error: <XCircle className="h-4 w-4" />,
    billing: <Coins className="h-4 w-4" />,
    project: <Users className="h-4 w-4" />,
  };
  return icons[type] || <Bell className="h-4 w-4" />;
}

// 获取优先级颜色
function getPriorityColor(priority: string) {
  const colors: Record<string, string> = {
    low: 'bg-gray-100 dark:bg-gray-800',
    normal: 'bg-blue-100 dark:bg-blue-900',
    high: 'bg-orange-100 dark:bg-orange-900',
    urgent: 'bg-red-100 dark:bg-red-900',
  };
  return colors[priority] || colors.normal;
}

// 优先级徽章
function PriorityBadge({ priority }: { priority: string }) {
  if (priority === 'low' || priority === 'normal') return null;

  const variants: Record<string, { variant: any; label: string }> = {
    high: { variant: 'outline', label: '重要' },
    urgent: { variant: 'destructive', label: '紧急' },
  };

  const config = variants[priority];
  if (!config) return null;

  return <Badge variant={config.variant} className="text-xs">{config.label}</Badge>;
}

// 格式化相对时间
function formatRelativeTime(dateString: string) {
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

export default NotificationsPage;
