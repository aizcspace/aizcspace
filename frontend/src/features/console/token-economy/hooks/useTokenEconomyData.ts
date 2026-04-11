import { useState } from 'react';
import { useTradingData } from '@/hooks/useTradingData';
import { useTokenEconomyData as useRealTokenEconomyData } from '../api/tokenEconomyApi';

interface WalletBalance {
  [currency: string]: number;
}

interface Position {
  id: number;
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
}

interface TradeHistory {
  id: string;
  pair: string;
  type: 'buy' | 'sell';
  size: number;
  price: number;
  total: number;
  fee: number;
  timestamp: string;
  status: 'completed' | 'pending' | 'cancelled';
}

interface PriceDataPoint {
  timestamp: number;
  price: number;
  volume: number;
}

interface TradeFormData {
  pair: string;
  side: 'buy' | 'sell';
  type: 'market' | 'limit';
  amount: number;
  price?: number;
  stopPrice?: number;
  leverage?: number;
}

export const useTokenEconomyData = () => {
  const [selectedPair, setSelectedPair] = useState('AIZC/USDT');

  // 使用真实 API
  const {
    walletBalances,
    walletStats,
    isLoadingWallet,
    walletError,
    tradingPairs,
    isLoadingPairs,
    pairsError,
    marketData,
    isLoadingMarket,
    marketError,
    positions,
    isLoadingPositions,
    positionsError,
    tradeHistory,
    isLoadingHistory,
    historyError,
    refetchAll,
  } = useRealTokenEconomyData();

  // 使用现有的交易数据Hook（用于订单簿等实时数据）
  const { data: tradingData } = useTradingData();

  // 将钱包余额转换为旧格式（兼容现有组件）
  const walletBalancesCompat: WalletBalance = {};
  walletBalances.forEach((balance) => {
    walletBalancesCompat[balance.symbol] = balance.balance;
  });

  // 生成价格历史数据（临时使用模拟数据，待实现实时K线API）
  const generatePriceHistory = (pair: string): PriceDataPoint[] => {
    const points: PriceDataPoint[] = [];
    const now = Date.now();
    const pairData = tradingPairs.find(p => p.id === pair);
    const basePrice = pairData?.price || 0.25;

    for (let i = 0; i < 100; i++) {
      const timestamp = now - (99 - i) * 60000; // 每分钟一个点
      const price = basePrice + (Math.random() - 0.5) * basePrice * 0.1;
      const volume = Math.random() * 1000;

      points.push({
        timestamp,
        price: Math.max(0.01, price),
        volume
      });
    }

    return points;
  };

  // 处理交易
  const handleTrade = (formData: TradeFormData) => {
    console.log('执行交易:', formData);
    // TODO: 实现实际的交易逻辑
    // POST /v2/token-economy/orders
  };

  // 选择交易对
  const handlePairSelect = (pair: string) => {
    setSelectedPair(pair);
  };

  return {
    // 状态
    selectedPair,
    loading: isLoadingWallet || isLoadingPairs || isLoadingMarket,
    error: walletError || pairsError || marketError,

    // 数据
    walletBalances: walletBalancesCompat,
    totalValue: walletStats?.totalValue || 0,
    marketData: marketData || {},
    orderBook: tradingData?.orderBooks?.[selectedPair] || null,
    tradingPairs: tradingPairs || [],
    positions: positions.map(p => ({
      id: parseInt(p.id),
      pair: p.pair,
      side: p.side,
      size: p.size,
      entryPrice: p.entryPrice,
      currentPrice: p.currentPrice,
      pnl: p.pnl,
      pnlPercent: p.pnlPercent,
      margin: p.margin,
      leverage: p.leverage,
      status: p.status as 'open' | 'closed'
    })) || [],
    history: tradeHistory || [],
    priceHistory: generatePriceHistory(selectedPair),

    // 钱包统计
    walletStats,

    // 方法
    handlePairSelect,
    handleTrade,
    refetch: refetchAll,
  };
};
