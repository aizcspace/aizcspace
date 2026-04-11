import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { routingApi, type RoutingWeights, type RouteTaskRequest } from '../services/routingApi';

/**
 * 路由权重配置Hook
 */
export function useRoutingWeights() {
  const { data: weights, isLoading } = useQuery({
    queryKey: ['routing-weights'],
    queryFn: () => routingApi.getRoutingWeights(),
    refetchInterval: 60000, // 每分钟刷新一次
  });

  const queryClient = useQueryClient();

  const updateMutation = useMutation({
    mutationFn: (newWeights: RoutingWeights) => routingApi.updateRoutingWeights(newWeights),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['routing-weights'] });
    },
  });

  return {
    weights: weights || {
      latency: 30,
      workload: 25,
      reputation: 20,
      staking: 15,
      price: 10,
    },
    isLoading,
    update: updateMutation.mutate,
    isUpdating: updateMutation.isPending,
  };
}

/**
 * 矿工状态Hook
 */
export function useMinerStatuses(enabled: boolean = true) {
  const { data: minerStatuses = [], isLoading } = useQuery({
    queryKey: ['miner-statuses'],
    queryFn: () => routingApi.getAllMinerStatus(),
    enabled,
    refetchInterval: 10000, // 每10秒刷新一次
  });

  return {
    minerStatuses,
    isLoading,
  };
}

/**
 * 单个矿工状态Hook
 */
export function useMinerStatus(minerAddress: string | undefined, enabled: boolean = true) {
  const { data: minerStatus, isLoading } = useQuery({
    queryKey: ['miner-status', minerAddress],
    queryFn: () => routingApi.getMinerStatus(minerAddress!),
    enabled: enabled && !!minerAddress,
    refetchInterval: 5000, // 每5秒刷新一次
  });

  return {
    minerStatus,
    isLoading,
  };
}

/**
 * 路由优先级计算Hook
 */
export function useRoutingPriority(
  minerAddresses: string[],
  weights?: RoutingWeights,
  enabled: boolean = true
) {
  const { data: priorities = [], isLoading } = useQuery({
    queryKey: ['routing-priority', minerAddresses, weights],
    queryFn: () => routingApi.calculatePriority(minerAddresses, weights),
    enabled: enabled && minerAddresses.length > 0,
    refetchInterval: 10000, // 每10秒刷新一次
  });

  return {
    priorities,
    isLoading,
  };
}

/**
 * 最优矿工列表Hook
 */
export function useOptimalMiners(limit: number = 10, weights?: RoutingWeights) {
  const { data: optimalMiners = [], isLoading } = useQuery({
    queryKey: ['optimal-miners', limit, weights],
    queryFn: () => routingApi.getOptimalMiners(limit, weights),
    refetchInterval: 15000, // 每15秒刷新一次
  });

  return {
    optimalMiners,
    isLoading,
  };
}

/**
 * 任务路由Hook
 */
export function useRouteTask() {
  const queryClient = useQueryClient();

  const routeMutation = useMutation({
    mutationFn: (request: RouteTaskRequest) => routingApi.routeTask(request),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['routing-stats'] });
      queryClient.invalidateQueries({ queryKey: ['routing-history'] });
    },
  });

  return {
    routeTask: routeMutation.mutate,
    isRouting: routeMutation.isPending,
    routeResult: routeMutation.data,
    routeError: routeMutation.error,
  };
}

/**
 * 路由统计Hook
 */
export function useRoutingStats() {
  const { data: stats, isLoading } = useQuery({
    queryKey: ['routing-stats'],
    queryFn: () => routingApi.getRoutingStats(),
    refetchInterval: 30000, // 每30秒刷新一次
  });

  return {
    stats,
    isLoading,
  };
}

/**
 * 路由历史记录Hook
 */
export function useRoutingHistory(limit: number = 100, offset: number = 0) {
  const { data: history = [], isLoading } = useQuery({
    queryKey: ['routing-history', limit, offset],
    queryFn: () => routingApi.getRoutingHistory(limit, offset),
    refetchInterval: 60000, // 每分钟刷新一次
  });

  return {
    history,
    isLoading,
  };
}

/**
 * 路由预览Hook
 */
export function useRoutingPreview(
  sampleTask: Partial<RouteTaskRequest>,
  weights?: RoutingWeights,
  enabled: boolean = true
) {
  const { data: preview, isLoading } = useQuery({
    queryKey: ['routing-preview', sampleTask, weights],
    queryFn: () => routingApi.getRoutingPreview(sampleTask, weights),
    enabled: enabled && !!sampleTask,
    refetchInterval: 10000, // 每10秒刷新一次
  });

  return {
    preview,
    isLoading,
  };
}


