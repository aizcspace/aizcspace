import { apiClient } from './api-simple';

// 路由相关类型定义
export interface MinerStatus {
  miner_address: string;
  latency_ms: number;
  workload_percent: number;
  online: boolean;
  gpu_utilization: number;
  available_memory_gb: number;
  last_heartbeat: number;
}

export interface RoutingPriority {
  miner_address: string;
  priority_score: number;
  breakdown: {
    latency_score: number;
    workload_score: number;
    reputation_score: number;
    staking_score: number;
    price_score: number;
  };
}

export interface RoutingWeights {
  latency: number;
  workload: number;
  reputation: number;
  staking: number;
  price: number;
}

export interface RouteTaskRequest {
  task_id: string;
  user_address: string;
  task_params: Record<string, any>;
  routing_strategy?: 'auto' | 'manual';
  selected_miner?: string;
  priority_weights?: RoutingWeights;
}

export interface RouteTaskResponse {
  task_id: string;
  assigned_miner: string;
  priority_score: number;
  estimated_completion_time: number;
}

export interface RoutingStats {
  total_miners: number;
  online_miners: number;
  avg_latency_ms: number;
  avg_workload_percent: number;
  total_tasks_routed: number;
  success_rate: number;
}

// 路由API服务
export const routingApi = {
  // ========== 矿工状态相关 ==========
  
  /**
   * 获取所有矿工状态
   */
  getAllMinerStatus: async (): Promise<MinerStatus[]> => {
    const response = await apiClient.get<any>('/api/v1/aptos/power/routing/miner-status');
    return response.data.miners || [];
  },

  /**
   * 获取单个矿工状态
   */
  getMinerStatus: async (minerAddress: string): Promise<MinerStatus> => {
    const response = await apiClient.get<any>(
      `/api/v1/aptos/power/routing/miner-status/${encodeURIComponent(minerAddress)}`
    );
    return response.data;
  },

  // ========== 路由优先级计算 ==========

  /**
   * 计算路由优先级
   */
  calculatePriority: async (
    minerAddresses: string[],
    weights?: RoutingWeights
  ): Promise<RoutingPriority[]> => {
    const response = await apiClient.post<any>('/api/v1/aptos/power/routing/calculate-priority', {
      miner_addresses: minerAddresses,
      priority_weights: weights,
    });
    return response.data.priorities || [];
  },

  /**
   * 获取最优矿工列表（按优先级排序）
   */
  getOptimalMiners: async (
    limit: number = 10,
    weights?: RoutingWeights
  ): Promise<RoutingPriority[]> => {
    const response = await apiClient.post<any>('/api/v1/aptos/power/routing/optimal-miners', {
      limit,
      priority_weights: weights,
    });
    return response.data.miners || [];
  },

  // ========== 任务路由 ==========

  /**
   * 路由任务到最优矿工
   */
  routeTask: async (request: RouteTaskRequest): Promise<RouteTaskResponse> => {
    const response = await apiClient.post<any>('/api/v1/aptos/power/routing/route-task', request);
    return response.data;
  },

  /**
   * 批量路由任务
   */
  routeTasksBatch: async (requests: RouteTaskRequest[]): Promise<RouteTaskResponse[]> => {
    const response = await apiClient.post<any>('/api/v1/aptos/power/routing/route-tasks-batch', {
      tasks: requests,
    });
    return response.data.results || [];
  },

  // ========== 路由统计 ==========

  /**
   * 获取路由统计信息
   */
  getRoutingStats: async (): Promise<RoutingStats> => {
    const response = await apiClient.get<any>('/api/v1/aptos/power/routing/stats');
    return response.data;
  },

  /**
   * 获取路由历史记录
   */
  getRoutingHistory: async (
    limit: number = 100,
    offset: number = 0
  ): Promise<RouteTaskResponse[]> => {
    const response = await apiClient.get<any>('/api/v1/aptos/power/routing/history', {
      params: { limit, offset },
    });
    return response.data.history || [];
  },

  // ========== 路由配置 ==========

  /**
   * 获取路由权重配置
   */
  getRoutingWeights: async (): Promise<RoutingWeights> => {
    const response = await apiClient.get<any>('/api/v1/aptos/power/routing/weights');
    return response.data.weights || {
      latency: 30,
      workload: 25,
      reputation: 20,
      staking: 15,
      price: 10,
    };
  },

  /**
   * 更新路由权重配置
   */
  updateRoutingWeights: async (weights: RoutingWeights): Promise<void> => {
    await apiClient.post<any>('/api/v1/aptos/power/routing/weights', { weights });
  },

  // ========== 实时监控 ==========

  /**
   * 获取实时路由预览
   */
  getRoutingPreview: async (
    sampleTask: Partial<RouteTaskRequest>,
    weights?: RoutingWeights
  ): Promise<{
    top_miners: RoutingPriority[];
    estimated_time: number;
    estimated_cost: string;
  }> => {
    const response = await apiClient.post<any>('/api/v1/aptos/power/routing/preview', {
      sample_task: sampleTask,
      priority_weights: weights,
    });
    return response.data;
  },
};


