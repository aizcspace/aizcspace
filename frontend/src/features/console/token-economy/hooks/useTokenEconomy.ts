import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import type { WalletBalance, TradingPair, MarketData, WalletStats, TradeFormData, PriceDataPoint } from '../types';

// TODO: Backend does not provide trading-pair / market-data / price-history endpoints yet.
// Replace these mocks with real queries when APIs are available.
const MOCK_TRADING_PAIRS: TradingPair[] = [
  { symbol: 'AIZC/USDT', base: 'AIZC', quote: 'USDT', price: 2.456, change24h: -1.23, changePercent24h: -1.23, volume24h: 8901234, high: 2.512, low: 2.398, high24h: 2.512, low24h: 2.398 },
  { symbol: 'AIT/USDT', base: 'AIT', quote: 'USDT', price: 0.0523, change24h: 2.45, changePercent24h: 2.45, volume24h: 15234567, high: 0.0535, low: 0.0510, high24h: 0.0535, low24h: 0.0510 },
];

const MOCK_MARKET_DATA: MarketData = {
  'AIZC/USDT': { price: 2.456, change24h: -1.23, volume24h: 8901234, high: 2.512, low: 2.398 },
  'AIT/USDT': { price: 0.0523, change24h: 2.45, volume24h: 15234567, high: 0.0535, low: 0.0510 },
};

const MOCK_WALLET_STATS: WalletStats = {
  totalValue: 12456.78,
  totalPnl: 618.23,
  totalPnlPercent: 5.23,
  availableBalance: 9876.54,
  marginUsed: 1234.56,
  marginAvailable: 8642.22,
};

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

interface ApiResponse<T> {
  code: number;
  data: T;
}

export function useTokenEconomy() {
  const queryClient = useQueryClient();

  // Real API: wallet balances
  const walletBalancesQuery = useQuery({
    queryKey: ['token-economy', 'wallet-balances'],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<BackendBalance[]>>('/api/v1/tokens/balances');
      const items = res.data.data || [];
      return items.map((b): WalletBalance => ({
        symbol: b.token_type,
        balance: b.balance,
        usdValue: 0,
        change24h: 0,
        changePercent24h: 0,
      }));
    },
    staleTime: 0,
    refetchInterval: 5000,
  });

  // Fallback mock: trading pairs (poll every 5s so UI stays reactive)
  const tradingPairsQuery = useQuery({
    queryKey: ['token-economy', 'trading-pairs', 'mock'],
    queryFn: async () => MOCK_TRADING_PAIRS,
    staleTime: 0,
    refetchInterval: 5000,
  });

  // Fallback mock: market data
  const marketDataQuery = useQuery({
    queryKey: ['token-economy', 'market-data', 'mock'],
    queryFn: async () => MOCK_MARKET_DATA,
    staleTime: 0,
    refetchInterval: 5000,
  });

  // Fallback mock: wallet stats
  const walletStatsQuery = useQuery({
    queryKey: ['token-economy', 'wallet-stats', 'mock'],
    queryFn: async () => MOCK_WALLET_STATS,
    staleTime: 0,
    refetchInterval: 5000,
  });

  // Real API: submit trade mapped to transfer endpoint (closest available)
  const tradeMutation = useMutation({
    mutationFn: async (formData: TradeFormData) => {
      // TODO: Replace with real trade-order endpoint when backend adds one.
      const tokenType = formData.pair.split('/')[0];
      return apiClient.post('/api/v1/tokens/transfer', {
        to_user_id: 'market',
        token_type: tokenType,
        amount: Number(formData.amount),
      });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['token-economy', 'wallet-balances'] });
    },
  });

  const submitTradeOrder = async (formData: TradeFormData) => {
    try {
      if (!formData.pair || !formData.amount) {
        throw new Error('Please fill in all required fields');
      }
      if (Number(formData.amount) <= 0) {
        throw new Error('Amount must be greater than 0');
      }

      await tradeMutation.mutateAsync(formData);
      return { success: true, message: 'Trade order submitted successfully' };
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to submit trade order';
      return { success: false, message: errorMessage };
    }
  };

  const getPriceHistory = async (_pair: string, timeframe: string = '24h'): Promise<PriceDataPoint[]> => {
    // TODO: Replace with real price-history endpoint when available.
    const dataPoints: PriceDataPoint[] = [];
    const now = Date.now();
    const interval = timeframe === '24h' ? 3600000 : 86400000;

    for (let i = 0; i < 24; i++) {
      const timestamp = now - (23 - i) * interval;
      const basePrice = 0.25;
      const variation = Math.sin(i * 0.2) * 0.02 + Math.random() * 0.01;
      const price = basePrice + variation;
      dataPoints.push({
        timestamp,
        price,
        volume: Math.random() * 1000000,
      });
    }
    return dataPoints;
  };

  const isLoading =
    walletBalancesQuery.isLoading ||
    tradingPairsQuery.isLoading ||
    marketDataQuery.isLoading ||
    walletStatsQuery.isLoading;

  const error = walletBalancesQuery.error
    ? 'Failed to load wallet balances'
    : null;

  return {
    walletBalances: walletBalancesQuery.data || [],
    tradingPairs: tradingPairsQuery.data || [],
    marketData: marketDataQuery.data || null,
    walletStats: walletStatsQuery.data || null,

    loading: isLoading,
    error,

    loadWalletBalances: walletBalancesQuery.refetch,
    loadTradingPairs: tradingPairsQuery.refetch,
    loadMarketData: marketDataQuery.refetch,
    loadWalletStats: walletStatsQuery.refetch,
    submitTradeOrder,
    getPriceHistory,
  };
}
