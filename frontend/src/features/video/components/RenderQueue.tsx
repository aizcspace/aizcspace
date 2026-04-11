/**
 * Render Queue Component
 * @module features/video/components/RenderQueue
 * @description 渲染队列组件，展示渲染任务状态和统计信息
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  List,
  Play,
  Pause,
  X,
  Clock,
  Server,
  CheckCircle2,
  AlertCircle,
  Loader2,
  RefreshCw,
  BarChart3,
  MoreVertical,
  Trash2,
  Filter,
} from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { Progress } from '../../../components/ui/progress';
import { ScrollArea } from '../../../components/ui/scroll-area';
import { Skeleton } from '../../../components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '../../../components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../../components/ui/dialog';

import type { RenderTask, RenderQueueStats } from '../types';
import { useQuery } from '@tanstack/react-query';
import { videoApi } from '../services/videoApi';

interface RenderQueueProps {
  tasks?: RenderTask[];
  stats?: RenderQueueStats;
  isLoading?: boolean;
  onCancelTask?: (taskId: string) => void;
  onRefresh?: () => void;
  className?: string;
}

const taskStatusConfig: Record<string, { label: string; color: string; icon: React.ElementType }> = {
  pending: { label: '等待中', color: 'bg-yellow-500', icon: Clock },
  queued: { label: '排队中', color: 'bg-blue-500', icon: List },
  running: { label: '渲染中', color: 'bg-green-500', icon: Loader2 },
  completed: { label: '已完成', color: 'bg-emerald-500', icon: CheckCircle2 },
  failed: { label: '失败', color: 'bg-red-500', icon: AlertCircle },
  cancelled: { label: '已取消', color: 'bg-gray-500', icon: X },
};

/**
 * 渲染任务项组件
 */
interface RenderTaskItemProps {
  task: RenderTask;
  onCancel?: () => void;
}

const RenderTaskItem: React.FC<RenderTaskItemProps> = ({ task, onCancel }) => {
  const config = taskStatusConfig[task.status] || taskStatusConfig.pending;
  const StatusIcon = config.icon;
  const isRunning = task.status === 'running';
  const isPending = task.status === 'pending' || task.status === 'queued';

  return (
    <motion.div
      layout
      initial={{ opacity: 0, x: -20 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 20 }}
      className="p-4 border rounded-lg hover:bg-muted/50 transition-colors"
    >
      <div className="flex items-start justify-between gap-4">
        <div className="flex items-start gap-3 flex-1">
          {/* 状态图标 */}
          <div className={`p-2 rounded-full ${config.color} bg-opacity-10`}>
            <StatusIcon className={`h-4 w-4 ${isRunning ? 'animate-spin' : ''}`} />
          </div>

          {/* 任务信息 */}
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2">
              <h4 className="font-medium truncate">任务 #{task.id.slice(-8)}</h4>
              <Badge variant="secondary" className={`${config.color} text-white text-xs`}>
                {config.label}
              </Badge>
              <Badge variant="outline" className="text-xs">
                优先级: {task.priority}
              </Badge>
            </div>

            <div className="flex items-center gap-4 mt-1 text-xs text-muted-foreground">
              <span>类型: {task.type}</span>
              {task.vmId && <span>VM: {task.vmId.slice(-8)}</span>}
              {task.nodeName && <span>节点: {task.nodeName}</span>}
            </div>

            {/* 进度条 */}
            {(isRunning || task.progress > 0) && (
              <div className="mt-3">
                <div className="flex items-center justify-between text-xs mb-1">
                  <span>进度</span>
                  <span>{task.progress}%</span>
                </div>
                <Progress value={task.progress} className="h-2" />
              </div>
            )}

            {/* 错误信息 */}
            {task.errorMessage && (
              <div className="mt-2 text-xs text-red-500 bg-red-50 p-2 rounded">
                {task.errorMessage}
              </div>
            )}

            {/* 时间信息 */}
            <div className="flex items-center gap-4 mt-2 text-xs text-muted-foreground">
              <span>创建: {new Date(task.createdAt).toLocaleString('zh-CN')}</span>
              {task.startedAt && (
                <span>开始: {new Date(task.startedAt).toLocaleString('zh-CN')}</span>
              )}
              {task.completedAt && (
                <span>完成: {new Date(task.completedAt).toLocaleString('zh-CN')}</span>
              )}
            </div>
          </div>
        </div>

        {/* 操作按钮 */}
        {isPending && (
          <Button
            variant="ghost"
            size="sm"
            onClick={onCancel}
            className="text-destructive hover:text-destructive"
          >
            <X className="h-4 w-4 mr-1" />
            取消
          </Button>
        )}
      </div>
    </motion.div>
  );
};

/**
 * 统计卡片组件
 */
interface StatCardProps {
  title: string;
  value: number;
  color: string;
  icon: React.ElementType;
}

const StatCard: React.FC<StatCardProps> = ({ title, value, color, icon: Icon }) => (
  <Card>
    <CardContent className="p-4">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-muted-foreground">{title}</p>
          <p className="text-2xl font-bold mt-1">{value}</p>
        </div>
        <div className={`p-3 rounded-full ${color} bg-opacity-10`}>
          <Icon className={`h-5 w-5 ${color.replace('bg-', 'text-')}`} />
        </div>
      </div>
    </CardContent>
  </Card>
);

/**
 * 渲染队列主组件
 */
export const RenderQueue: React.FC<RenderQueueProps> = ({
  tasks: propTasks,
  stats: propStats,
  isLoading: propLoading,
  onCancelTask,
  onRefresh,
  className,
}) => {
  const [activeTab, setActiveTab] = useState('all');
  const [selectedTask, setSelectedTask] = useState<RenderTask | null>(null);

  // 如果没有提供props，使用query获取数据
  const { data: fetchedTasks, isLoading: tasksLoading } = useQuery({
    queryKey: ['render-tasks'],
    queryFn: () => videoApi.getRenderTasks(1, 50),
    enabled: !propTasks,
    refetchInterval: 5000, // 每5秒刷新
  });

  const { data: fetchedStats, isLoading: statsLoading } = useQuery({
    queryKey: ['render-queue-stats'],
    queryFn: () => videoApi.getRenderQueueStats(),
    enabled: !propStats,
    refetchInterval: 5000,
  });

  const tasks = propTasks || fetchedTasks?.items || [];
  const stats = propStats || fetchedStats;
  const isLoading = propLoading || tasksLoading || statsLoading;

  // 过滤任务
  const filteredTasks = tasks.filter((task) => {
    switch (activeTab) {
      case 'running':
        return task.status === 'running';
      case 'pending':
        return task.status === 'pending' || task.status === 'queued';
      case 'completed':
        return task.status === 'completed';
      case 'failed':
        return task.status === 'failed' || task.status === 'cancelled';
      default:
        return true;
    }
  });

  return (
    <Card className={className}>
      <CardHeader>
        <div className="flex items-center justify-between">
          <div>
            <CardTitle className="flex items-center gap-2">
              <Server className="h-5 w-5 text-primary" />
              渲染队列
            </CardTitle>
            <CardDescription>
              查看和管理视频渲染任务
            </CardDescription>
          </div>
          <Button variant="outline" size="sm" onClick={onRefresh}>
            <RefreshCw className="h-4 w-4 mr-2" />
            刷新
          </Button>
        </div>
      </CardHeader>

      <CardContent className="space-y-6">
        {/* 统计卡片 */}
        {isLoading ? (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-24" />
            ))}
          </div>
        ) : stats ? (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            <StatCard
              title="等待中"
              value={stats.pending + stats.queued}
              color="bg-yellow-500"
              icon={Clock}
            />
            <StatCard
              title="渲染中"
              value={stats.running}
              color="bg-green-500"
              icon={Loader2}
            />
            <StatCard
              title="已完成"
              value={stats.completed}
              color="bg-emerald-500"
              icon={CheckCircle2}
            />
            <StatCard
              title="失败"
              value={stats.failed + stats.cancelled}
              color="bg-red-500"
              icon={AlertCircle}
            />
          </div>
        ) : null}

        {/* 预计等待时间 */}
        {stats && stats.estimatedWaitTime > 0 && (
          <div className="flex items-center gap-2 p-3 bg-muted rounded-lg">
            <Clock className="h-4 w-4 text-muted-foreground" />
            <span className="text-sm">
              预计等待时间: <span className="font-medium">{Math.ceil(stats.estimatedWaitTime / 60)} 分钟</span>
            </span>
          </div>
        )}

        {/* 任务列表 */}
        <Tabs value={activeTab} onValueChange={setActiveTab}>
          <TabsList className="grid w-full grid-cols-5">
            <TabsTrigger value="all">全部</TabsTrigger>
            <TabsTrigger value="running">渲染中</TabsTrigger>
            <TabsTrigger value="pending">等待中</TabsTrigger>
            <TabsTrigger value="completed">已完成</TabsTrigger>
            <TabsTrigger value="failed">失败</TabsTrigger>
          </TabsList>

          <TabsContent value={activeTab} className="mt-4">
            <ScrollArea className="h-[400px]">
              {isLoading ? (
                <div className="space-y-3">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <Skeleton key={i} className="h-24" />
                  ))}
                </div>
              ) : filteredTasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center h-64 text-center">
                  <List className="h-12 w-12 text-muted-foreground/50 mb-4" />
                  <p className="text-muted-foreground">暂无任务</p>
                </div>
              ) : (
                <div className="space-y-3 pr-4">
                  <AnimatePresence mode="popLayout">
                    {filteredTasks.map((task) => (
                      <RenderTaskItem
                        key={task.id}
                        task={task}
                        onCancel={() => setSelectedTask(task)}
                      />
                    ))}
                  </AnimatePresence>
                </div>
              )}
            </ScrollArea>
          </TabsContent>
        </Tabs>
      </CardContent>

      {/* 取消任务确认对话框 */}
      <Dialog open={!!selectedTask} onOpenChange={() => setSelectedTask(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认取消任务</DialogTitle>
            <DialogDescription>
              确定要取消渲染任务 #{selectedTask?.id.slice(-8)} 吗？
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setSelectedTask(null)}>
              取消
            </Button>
            <Button
              variant="destructive"
              onClick={() => {
                if (selectedTask) {
                  onCancelTask?.(selectedTask.id);
                  setSelectedTask(null);
                }
              }}
            >
              确认取消
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </Card>
  );
};

export default RenderQueue;
