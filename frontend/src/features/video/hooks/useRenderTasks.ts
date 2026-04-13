/**
 * Render Tasks Hook
 * @module features/video/hooks/useRenderTasks
 * @description 渲染任务管理Hook
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState, useCallback, useEffect } from 'react';
import { videoApi } from '../services/videoApi';
import type { RenderTask, RenderQueueStats, RenderTaskStatus } from '../types';

const RENDER_TASKS_KEY = 'render-tasks';
const RENDER_TASK_KEY = 'render-task';
const RENDER_STATS_KEY = 'render-queue-stats';

// ============================================
// 渲染任务列表 Hook
// ============================================

interface UseRenderTasksOptions {
  page?: number;
  pageSize?: number;
  status?: RenderTaskStatus;
}

export function useRenderTasks(options: UseRenderTasksOptions = {}) {
  const { page = 1, pageSize = 20, status } = options;

  const query = useQuery({
    queryKey: [RENDER_TASKS_KEY, page, pageSize, status],
    queryFn: () => videoApi.getRenderTasks(page, pageSize),
    staleTime: 5000, // 5 seconds
    refetchInterval: 5000, // 自动刷新
  });

  return {
    ...query,
    tasks: query.data?.items ?? [],
    total: query.data?.total ?? 0,
    totalPages: query.data?.totalPages ?? 0,
  };
}

// ============================================
// 单个渲染任务 Hook
// ============================================

export function useRenderTask(taskId: string | null) {
  return useQuery({
    queryKey: [RENDER_TASK_KEY, taskId],
    queryFn: () => {
      if (!taskId) throw new Error('Task ID is required');
      return videoApi.getRenderTask(taskId);
    },
    enabled: !!taskId,
    staleTime: 2000,
    refetchInterval: (query) => {
      // 如果任务还在运行中，每2秒刷新一次
      if (query.state.data?.status === 'running' || query.state.data?.status === 'queued' || query.state.data?.status === 'pending') {
        return 2000;
      }
      return false;
    },
  });
}

// ============================================
// 渲染队列统计 Hook
// ============================================

export function useRenderQueueStats() {
  return useQuery({
    queryKey: [RENDER_STATS_KEY],
    queryFn: () => videoApi.getRenderQueueStats(),
    staleTime: 5000,
    refetchInterval: 5000,
  });
}

// ============================================
// 取消渲染任务 Hook
// ============================================

export function useCancelRenderTask() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (taskId: string) => videoApi.cancelRenderTask(taskId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [RENDER_TASKS_KEY] });
      queryClient.invalidateQueries({ queryKey: [RENDER_STATS_KEY] });
    },
  });
}

// ============================================
// 渲染进度 Hook（WebSocket模拟）
// ============================================

export function useRenderProgress(taskId: string | null) {
  const [progress, setProgress] = useState(0);
  const [status, setStatus] = useState<RenderTaskStatus>('pending');
  const [message, setMessage] = useState<string>('');

  const { data: task } = useRenderTask(taskId);

  useEffect(() => {
    if (task) {
      setProgress(task.progress);
      setStatus(task.status);
    }
  }, [task]);

  // 实际项目中这里应该使用WebSocket连接
  useEffect(() => {
    if (!taskId || !task) return;

    // 模拟WebSocket进度更新
    const interval = setInterval(() => {
      if (status === 'running' && progress < 100) {
        setProgress((prev) => {
          const next = Math.min(prev + Math.random() * 5, 100);
          if (next >= 100) {
            setStatus('completed');
            setMessage('渲染完成');
          } else {
            setMessage(`正在渲染... ${Math.round(next)}%`);
          }
          return next;
        });
      }
    }, 1000);

    return () => clearInterval(interval);
  }, [taskId, task, status, progress]);

  return {
    progress,
    status,
    message,
    task,
  };
}

// ============================================
// 渲染队列管理 Hook
// ============================================

export function useRenderQueue() {
  const [filterStatus, setFilterStatus] = useState<RenderTaskStatus | null>(null);
  const [selectedTaskId, setSelectedTaskId] = useState<string | null>(null);

  const { tasks, isLoading: tasksLoading, total } = useRenderTasks({
    status: filterStatus || undefined,
  });

  const { data: stats, isLoading: statsLoading } = useRenderQueueStats();

  const cancelMutation = useCancelRenderTask();

  const isLoading = tasksLoading || statsLoading;

  return {
    tasks,
    total,
    stats,
    isLoading,
    filterStatus,
    setFilterStatus,
    selectedTaskId,
    setSelectedTaskId,
    cancelTask: cancelMutation.mutate,
    isCancelling: cancelMutation.isPending,
  };
}

// ============================================
// 渲染任务状态配置
// ============================================

export const renderTaskStatusConfig: Record<RenderTaskStatus, { label: string; color: string; bgColor: string }> = {
  pending: { label: '等待中', color: 'text-yellow-500', bgColor: 'bg-yellow-500' },
  queued: { label: '排队中', color: 'text-blue-500', bgColor: 'bg-blue-500' },
  running: { label: '渲染中', color: 'text-green-500', bgColor: 'bg-green-500' },
  completed: { label: '已完成', color: 'text-emerald-500', bgColor: 'bg-emerald-500' },
  failed: { label: '失败', color: 'text-red-500', bgColor: 'bg-red-500' },
  cancelled: { label: '已取消', color: 'text-gray-500', bgColor: 'bg-gray-500' },
};

// ============================================
// 格式化预估时间
// ============================================

export function formatEstimatedTime(seconds: number): string {
  if (seconds < 60) {
    return `${Math.ceil(seconds)}秒`;
  }
  if (seconds < 3600) {
    return `${Math.ceil(seconds / 60)}分钟`;
  }
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.ceil((seconds % 3600) / 60);
  return `${hours}小时${minutes > 0 ? ` ${minutes}分钟` : ''}`;
}

// ============================================
// 队列位置计算
// ============================================

export function calculateQueuePosition(tasks: RenderTask[], taskId: string): number {
  const pendingTasks = tasks.filter(
    (t) => t.status === 'pending' || t.status === 'queued'
  );
  const index = pendingTasks.findIndex((t) => t.id === taskId);
  return index + 1;
}

export default useRenderTasks;
