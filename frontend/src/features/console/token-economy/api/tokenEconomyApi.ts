// Token Economy API 客户端
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import type { WalletBalance, TradingPair, MarketData, Position, TradeHistory, WalletStats } from '../types';

// API 响应类型
interface WalletBalancesResponse {
  balances: Array<{
    symbol: string;
    balance: number;
    available: number;
    locked: number;
    price: number;
    usdValue: number;
    change24h: number;
    changePercent24h: number;
  }>;
  stats: {
    totalValue: number;
    totalChange24h: number;
    totalChangePercent24h: number;
    topGainer: any;
    topLoser: any;
  };
}

interface TradingPairsResponse {
  pairs: Array<{
    id: string;
    base: string;
    quote: string;
    symbol: string;
    price: number;
    change24h: number;
    changePercent24h: number;
    volume24h: number;
    high24h: number;
    low24h: number;
    makerFeeRate: number;
    takerFeeRate: number;
  }>;
}

interface MarketStatsResponse {
  totalVolume24h: number;
  totalPairs: number;
  avgChange24h: number;
  marketCap: number;
  topGainers: any[];
  topLosers: any[];
}

interface PositionsResponse {
  positions: Array<{
    id: string;
    pair: string;
    side: 'long' | 'short';
    size: number;
    entryPrice: number;
    currentPrice: number;
    pnl: number;
    pnlPercent: number;
    margin: number;
    leverage: number;
    status: 'open' | 'closed';
    openedAt: string;
    closedAt?: string;
  }>;
}

interface TradeHistoryResponse {
  history: Array<{
    id: string;
    pair: string;
    type: 'buy' | 'sell';
    size: number;
    price: number;
    total: number;
    fee: number;
    feeCurrency: string;
    timestamp: string;
    status: 'completed' | 'pending' | 'cancelled';
  }>;
  pagination: {
    limit: number;
    offset: number;
  };
}

interface ApiResponse<T> {
  code: number;
  data: T;
  meta?: any;
}

interface BackendBalance {
  id: string;
  user_id: string;
  token_type: string;
  balance: number;
  frozen: number;
  total_in: number;
  total_out: number;
  updated_at: string;
  created_at: string;
}

interface BackendTransaction {
  id: string;
  user_id: string;
  token_type: string;
  type: 'deposit' | 'withdraw' | 'transfer' | 'purchase' | 'reward' | 'refund' | 'fee';
  amount: number;
  balance_before: number;
  balance_after: number;
  reference_id: string;
  description: string;
  created_at: string;
}

// TODO: Remove when backend provides real trading-pair API.
const MOCK_TRADING_PAIRS: TradingPairsResponse = {
  pairs: [
    { id: 'aizc-usdt', base: 'AIZC', quote: 'USDT', symbol: 'AIZC/USDT', price: 2.456, change24h: -1.23, changePercent24h: -1.23, volume24h: 8901234, high24h: 2.512, low24h: 2.398, makerFeeRate: 0.001, takerFeeRate: 0.001 },
    { id: 'ait-usdt', base: 'AIT', quote: 'USDT', symbol: 'AIT/USDT', price: 0.0523, change24h: 2.45, changePercent24h: 2.45, volume24h: 15234567, high24h: 0.0535, low24h: 0.0510, makerFeeRate: 0.001, takerFeeRate: 0.001 },
  ],
};

// TODO: Remove when backend provides real market-stats API.
const MOCK_MARKET_STATS: MarketStatsResponse = {
  totalVolume24h: 24135801,
  totalPairs: 2,
  avgChange24h: 0.61,
  marketCap: 1111000000,
  topGainers: [{ symbol: 'AIT/USDT', change: 2.45 }],
  topLosers: [{ symbol: 'AIZC/USDT', change: -1.23 }],
};

// TODO: Remove when backend provides real positions API.
const MOCK_POSITIONS: PositionsResponse = {
  positions: [],
};

// Hook: 获取钱包余额（接入真实 /api/v1/tokens/balances）
export function useWalletBalances() {
  return useQuery({
    queryKey: ['token-economy', 'wallet', 'balances'],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<BackendBalance[]>>('/api/v1/tokens/balances');
      const balances = res.data.data || [];
      const adaptedBalances: WalletBalancesResponse['balances'] = balances.map((b) => ({
        symbol: b.token_type,
        balance: b.balance,
        available: b.balance - b.frozen,
        locked: b.frozen,
        price: 0,
        usdValue: 0,
        change24h: 0,
        changePercent24h: 0,
      }));
      const totalValue = adaptedBalances.reduce((sum, b) => sum + b.usdValue, 0);
      return {
        balances: adaptedBalances,
        stats: {
          totalValue,
          totalChange24h: 0,
          totalChangePercent24h: 0,
          topGainer: null,
          topLoser: null,
        },
      } as WalletBalancesResponse;
    },
    staleTime: 0,
    refetchInterval: 5000,
  });
}

// Hook: 获取交易对（暂无后端 endpoint，fallback mock 轮询）
export function useTradingPairs() {
  return useQuery({
    queryKey: ['token-economy', 'trading', 'pairs', 'mock'],
    queryFn: async () => MOCK_TRADING_PAIRS,
    staleTime: 0,
    refetchInterval: 5000,
  });
}

// Hook: 获取市场统计（暂无后端 endpoint，fallback mock 轮询）
export function useMarketStats() {
  return useQuery({
    queryKey: ['token-economy', 'market', 'stats', 'mock'],
    queryFn: async () => MOCK_MARKET_STATS,
    staleTime: 0,
    refetchInterval: 5000,
  });
}

// Hook: 获取持仓（暂无后端 endpoint，fallback mock 轮询）
export function usePositions() {
  return useQuery({
    queryKey: ['token-economy', 'positions', 'mock'],
    queryFn: async () => MOCK_POSITIONS,
    staleTime: 0,
    refetchInterval: 5000,
  });
}

// Hook: 获取交易历史（接入真实 /api/v1/tokens/transactions）
export function useTradeHistory(limit = 50, offset = 0) {
  return useQuery({
    queryKey: ['token-economy', 'history', limit, offset],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<BackendTransaction[]>>(`/api/v1/tokens/transactions`, { page: String(Math.floor(offset / limit) + 1), page_size: String(limit) });
      const txs = res.data.data || [];
      const adaptedHistory: TradeHistoryResponse['history'] = txs.map((tx) => ({
        id: tx.id,
        pair: `${tx.token_type}/USDT`,
        type: tx.type === 'purchase' ? 'buy' : (tx.type === 'withdraw' || tx.type === 'transfer') ? 'sell' : 'buy',
        size: tx.amount,
        price: 0,
        total: tx.amount,
        fee: 0,
        feeCurrency: tx.token_type,
        timestamp: tx.created_at,
        status: 'completed',
      }));
      return {
        history: adaptedHistory,
        pagination: { limit, offset },
      } as TradeHistoryResponse;
    },
    staleTime: 0,
    refetchInterval: 5000,
  });
}

// Hook: 初始化钱包
export async function initializeWallet(): Promise<void> {
  await apiClient.post('/api/v1/tokens/deposit', { token_type: 'AIZC', amount: 0 });
}

// 组合 Hook：获取所有 Token Economy 数据
export function useTokenEconomyData() {
  const walletQuery = useWalletBalances();
  const tradingQuery = useTradingPairs();
  const marketQuery = useMarketStats();
  const positionsQuery = usePositions();
  const historyQuery = useTradeHistory(50, 0);

  return {
    walletBalances: walletQuery.data?.balances || [],
    walletStats: walletQuery.data?.stats || {
      totalValue: 0,
      totalChange24h: 0,
      totalChangePercent24h: 0,
      topGainer: null,
      topLoser: null,
    },
    isLoadingWallet: walletQuery.isLoading,
    walletError: walletQuery.error,

    tradingPairs: tradingQuery.data?.pairs || [],
    isLoadingPairs: tradingQuery.isLoading,
    pairsError: tradingQuery.error,

    marketData: marketQuery.data || {
      totalVolume24h: 0,
      totalPairs: 0,
      avgChange24h: 0,
      marketCap: 0,
      topGainers: [],
      topLosers: [],
    },
    isLoadingMarket: marketQuery.isLoading,
    marketError: marketQuery.error,

    positions: positionsQuery.data?.positions || [],
    isLoadingPositions: positionsQuery.isLoading,
    positionsError: positionsQuery.error,

    tradeHistory: historyQuery.data?.history || [],
    isLoadingHistory: historyQuery.isLoading,
    historyError: historyQuery.error,

    refetchWallet: walletQuery.refetch,
    refetchPairs: tradingQuery.refetch,
    refetchMarket: marketQuery.refetch,
    refetchPositions: positionsQuery.refetch,
    refetchHistory: historyQuery.refetch,

    refetchAll: () => {
      walletQuery.refetch();
      tradingQuery.refetch();
      marketQuery.refetch();
      positionsQuery.refetch();
      historyQuery.refetch();
    },

    isLoading: walletQuery.isLoading || tradingQuery.isLoading || marketQuery.isLoading,
    hasError: Boolean(walletQuery.error || tradingQuery.error || marketQuery.error),
  };
}
