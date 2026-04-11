/**
 * 工作空间详情和计费信息
 */

import React from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useToast } from '@/hooks/use-toast';
import { usePageVisible } from '@/hooks/usePageVisible';
import {
  Loader2,
  Power,
  PowerOff,
  Trash2,
  Clock,
  Coins,
  TrendingUp,
  AlertCircle,
  Wallet
} from 'lucide-react';

interface WorkspaceDetailProps {
  projectId: string;
}

export function WorkspaceDetail({ projectId }: WorkspaceDetailProps) {
  const { toast } = useToast();
  const isVisible = usePageVisible();
  const queryClient = useQueryClient();

  // 获取工作空间信息
  const { data: workspace, isLoading } = useQuery({
    queryKey: ['workspace', projectId],
    queryFn: async () => {
      const res = await fetch(`/api/v2/projects/${projectId}/aizc/workspace`);
      if (!res.ok) {
        throw new Error('Failed to fetch workspace');
      }
      return res.json();
    },
    enabled: isVisible,
    refetchInterval: 5000, // 每5秒刷新一次，实现实时数据
  });

  // 手动计费
  const billMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/v2/projects/${projectId}/aizc/workspace/bill`, {
        method: 'POST',
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.detail || '计费失败');
      }

      return res.json();
    },
    onSuccess: (data) => {
      if (data.billed) {
        toast({
          title: '计费成功',
          description: `已扣除 ${data.cost.toFixed(2)} AIZC（${data.hours_used.toFixed(2)} 小时）`,
        });
      } else {
        toast({
          title: '无需计费',
          description: data.message || '自上次计费以来没有可计费的使用量',
        });
      }
      queryClient.invalidateQueries({ queryKey: ['workspace', projectId] });
      queryClient.invalidateQueries({ queryKey: ['aizc-balance'] });
    },
    onError: (error: Error) => {
      toast({
        title: '计费失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 删除工作空间
  const deleteMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/v2/projects/${projectId}/aizc/workspace`, {
        method: 'DELETE',
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.detail || '删除失败');
      }

      return res.json();
    },
    onSuccess: (data) => {
      toast({
        title: '工作空间已删除',
        description: `最终费用: ${data.final_cost.toFixed(2)} AIZC`,
      });
      queryClient.invalidateQueries({ queryKey: ['workspace', projectId] });
      queryClient.invalidateQueries({ queryKey: ['aizc-balance'] });
    },
    onError: (error: Error) => {
      toast({
        title: '删除失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  if (isLoading) {
    return (
      <Card>
        <CardContent className="pt-6 flex items-center justify-center">
          <Loader2 className="h-6 w-6 animate-spin" />
        </CardContent>
      </Card>
    );
  }

  if (!workspace || workspace.status === 'not_created') {
    return (
      <Card>
        <CardContent className="pt-6">
          <Alert>
            <AlertCircle className="h-4 w-4" />
            <AlertDescription>
              此项目还没有工作空间。点击上方按钮创建一个。
            </AlertDescription>
          </Alert>
        </CardContent>
      </Card>
    );
  }

  const statusColors: Record<string, string> = {
    running: 'bg-green-500',
    suspended: 'bg-yellow-500',
    stopped: 'bg-gray-500',
    deleted: 'bg-red-500',
  };

  const statusLabels: Record<string, string> = {
    running: '运行中',
    suspended: '已暂停',
    stopped: '已停止',
    deleted: '已删除',
  };

  return (
    <div className="space-y-4">
      {/* 工作空间状态卡片 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle>{workspace.name}</CardTitle>
              <CardDescription>
                {workspace.type.charAt(0).toUpperCase() + workspace.type.slice(1)} 工作空间
              </CardDescription>
            </div>
            <Badge className={statusColors[workspace.status]}>
              {statusLabels[workspace.status]}
            </Badge>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* 工作空间信息 */}
          <div className="grid grid-cols-2 gap-4 text-sm">
            <div>
              <span className="text-muted-foreground">CPU:</span>{' '}
              <span className="font-medium">{workspace.pricing?.cpu_cores} 核</span>
            </div>
            <div>
              <span className="text-muted-foreground">内存:</span>{' '}
              <span className="font-medium">{workspace.pricing?.memory_gb} GB</span>
            </div>
            <div>
              <span className="text-muted-foreground">存储:</span>{' '}
              <span className="font-medium">{workspace.pricing?.storage_gb} GB</span>
            </div>
            <div>
              <span className="text-muted-foreground">每小时:</span>{' '}
              <span className="font-medium">{workspace.hourly_rate} AIZC</span>
            </div>
          </div>

          {/* 访问链接 */}
          {workspace.url && workspace.status === 'running' && (
            <div>
              <Button variant="outline" asChild className="w-full">
                <a href={workspace.url} target="_blank" rel="noopener noreferrer">
                  打开工作空间
                </a>
              </Button>
            </div>
          )}

          {/* 暂停警告 */}
          {workspace.status === 'suspended' && (
            <Alert variant="destructive">
              <AlertCircle className="h-4 w-4" />
              <AlertDescription>
                工作空间已暂停：AIZC 余额不足。请充值后工作空间将自动恢复。
              </AlertDescription>
            </Alert>
          )}
        </CardContent>
      </Card>

      {/* 计费信息卡片 */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg flex items-center gap-2">
            <Coins className="h-5 w-5" />
            计费信息
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="p-4 bg-muted/50 rounded-lg">
              <div className="flex items-center gap-2 text-sm text-muted-foreground mb-1">
                <TrendingUp className="h-4 w-4" />
                总消费
              </div>
              <div className="text-2xl font-bold">
                {workspace.total_cost.toFixed(2)} AIZC
              </div>
            </div>

            <div className="p-4 bg-muted/50 rounded-lg">
              <div className="flex items-center gap-2 text-sm text-muted-foreground mb-1">
                <Wallet className="h-4 w-4" />
                当前余额
              </div>
              <div className="text-2xl font-bold">
                {workspace.user_balance.toFixed(2)} AIZC
              </div>
            </div>

            <div className="p-4 bg-muted/50 rounded-lg">
              <div className="flex items-center gap-2 text-sm text-muted-foreground mb-1">
                <Clock className="h-4 w-4" />
                上次计费
              </div>
              <div className="text-sm font-medium">
                {workspace.last_billed_at
                  ? new Date(workspace.last_billed_at).toLocaleString('zh-CN')
                  : '从未计费'}
              </div>
            </div>
          </div>

          {/* 操作按钮 */}
          <div className="flex gap-2">
            <Button
              variant="outline"
              onClick={() => billMutation.mutate()}
              disabled={billMutation.isPending || workspace.status !== 'running'}
            >
              {billMutation.isPending && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
              立即计费
            </Button>

            <Button
              variant="destructive"
              onClick={() => {
                if (confirm('确定要删除此工作空间吗？将计算最终费用并扣除。')) {
                  deleteMutation.mutate();
                }
              }}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
              <Trash2 className="h-4 w-4 mr-2" />
              删除工作空间
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 使用提示 */}
      <Alert>
        <Clock className="h-4 w-4" />
        <AlertDescription>
          <strong>计费说明：</strong>工作空间按小时计费，每小时扣除 {workspace.hourly_rate} AIZC。
          系统会自动每小时计费一次，您也可以手动触发计费。
          删除工作空间时会计算并扣除最后一段时间的使用费用。
        </AlertDescription>
      </Alert>
    </div>
  );
}
