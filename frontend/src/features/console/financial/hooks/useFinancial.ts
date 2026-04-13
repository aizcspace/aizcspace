/**
 * 金融工作台自定义 Hooks
 * 使用 TanStack Query 进行数据获取和缓存
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  // 策略相关
  listStrategies,
  getStrategy,
  createStrategy,
  updateStrategy,
  deleteStrategy,
  toggleStrategy,
  listStrategyTemplates,
  applyTemplate,

  // 回测相关
  listBacktests,
  getBacktest,
  createBacktest,
  deleteBacktest,

  // 代理相关
  listAgents,
  getAgent,
  createAgent,
  updateAgent,
  deleteAgent,
  startAgent,
  stopAgent,
  pauseAgent,
  getAgentPositions,
  closePosition,

  // 市场数据相关
  getMarketData,
  getPortfolioSummary,
  getTradeHistory,

  // 类型
  type QuantStrategy,
  type CreateStrategyRequest,
  type UpdateStrategyRequest,
  type Backtest,
  type CreateBacktestRequest,
  type TradingAgent,
  type CreateAgentRequest,
  type UpdateAgentRequest,
  type AgentConfig,
  type Position,
  type MarketData,
  type PortfolioSummary,
  type TradeHistory,
  type StrategyTemplate,
} from '@/services/financial';

// ========== 策略相关 Hooks ==========

export function useStrategies(params?: { type?: string; status?: string }) {
  return useQuery({
    queryKey: ['strategies', params],
    queryFn: () => listStrategies(params),
    staleTime: 30 * 1000, // 30秒
  });
}

export function useStrategy(id: string) {
  return useQuery({
    queryKey: ['strategy', id],
    queryFn: () => getStrategy(id),
    enabled: !!id,
  });
}

export function useCreateStrategy() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: createStrategy,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] });
    },
  });
}

export function useUpdateStrategy() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateStrategyRequest }) =>
      updateStrategy(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] });
      queryClient.invalidateQueries({ queryKey: ['strategy', id] });
    },
  });
}

export function useDeleteStrategy() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: deleteStrategy,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] });
    },
  });
}

export function useToggleStrategy() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'active' | 'paused' }) =>
      toggleStrategy(id, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] });
    },
  });
}

export function useStrategyTemplates() {
  return useQuery({
    queryKey: ['strategy-templates'],
    queryFn: listStrategyTemplates,
    staleTime: 5 * 60 * 1000, // 5分钟
  });
}

export function useApplyTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ templateId, overrides }: { templateId: string; overrides?: Partial<QuantStrategy['config']> }) =>
      applyTemplate(templateId, overrides),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] });
    },
  });
}

// ========== 回测相关 Hooks ==========

export function useBacktests(params?: { strategyId?: string; status?: string }) {
  return useQuery({
    queryKey: ['backtests', params],
    queryFn: () => listBacktests(params),
    staleTime: 30 * 1000,
  });
}

export function useBacktest(id: string) {
  return useQuery({
    queryKey: ['backtest', id],
    queryFn: () => getBacktest(id),
    enabled: !!id,
    refetchInterval: (query) => {
      // 如果回测正在运行，每5秒刷新一次
      if ((query as any).state?.data?.status === 'running') {
        return 5000;
      }
      return false;
    },
  });
}

export function useCreateBacktest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: createBacktest,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['backtests'] });
    },
  });
}

export function useDeleteBacktest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: deleteBacktest,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['backtests'] });
    },
  });
}

// ========== 代理相关 Hooks ==========

export function useAgents(params?: { type?: string; status?: string }) {
  return useQuery({
    queryKey: ['agents', params],
    queryFn: () => listAgents(params),
    staleTime: 30 * 1000,
  });
}

export function useAgent(id: string) {
  return useQuery({
    queryKey: ['agent', id],
    queryFn: () => getAgent(id),
    enabled: !!id,
    refetchInterval: (query) => {
      // 如果代理正在运行，每10秒刷新一次
      if ((query as any).state?.data?.status === 'running') {
        return 10000;
      }
      return false;
    },
  });
}

export function useCreateAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: createAgent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

export function useUpdateAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateAgentRequest }) =>
      updateAgent(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
      queryClient.invalidateQueries({ queryKey: ['agent', id] });
    },
  });
}

export function useDeleteAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: deleteAgent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

export function useStartAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: startAgent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

export function useStopAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: stopAgent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

export function usePauseAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: pauseAgent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

export function useAgentPositions(agentId: string) {
  return useQuery({
    queryKey: ['agent-positions', agentId],
    queryFn: () => getAgentPositions(agentId),
    enabled: !!agentId,
    refetchInterval: 10000, // 每10秒刷新一次持仓数据
  });
}

export function useClosePosition() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ agentId, positionId }: { agentId: string; positionId: string }) =>
      closePosition(agentId, positionId),
    onSuccess: (_, { agentId }) => {
      queryClient.invalidateQueries({ queryKey: ['agent-positions', agentId] });
      queryClient.invalidateQueries({ queryKey: ['agents'] });
    },
  });
}

// ========== 市场数据相关 Hooks ==========

export function useMarketData(symbols?: string[]) {
  return useQuery({
    queryKey: ['market-data', symbols],
    queryFn: () => getMarketData(symbols),
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒自动刷新
  });
}

export function usePortfolioSummary() {
  return useQuery({
    queryKey: ['portfolio-summary'],
    queryFn: getPortfolioSummary,
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒刷新
  });
}

export function useTradeHistory(params?: {
  agentId?: string;
  symbol?: string;
  startTime?: string;
  endTime?: string;
}) {
  return useQuery({
    queryKey: ['trade-history', params],
    queryFn: () => getTradeHistory(params),
    staleTime: 30 * 1000,
  });
}

// 导出类型
export type {
  QuantStrategy,
  CreateStrategyRequest,
  UpdateStrategyRequest,
  Backtest,
  CreateBacktestRequest,
  TradingAgent,
  CreateAgentRequest,
  UpdateAgentRequest,
  AgentConfig,
  Position,
  MarketData,
  PortfolioSummary,
  TradeHistory,
  StrategyTemplate,
};
