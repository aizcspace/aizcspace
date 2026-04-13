// 代币经济相关类型定义

// 钱包余额接口
export interface WalletBalance {
  symbol: string;
  balance: number;
  usdValue: number;
  change24h: number;
  changePercent24h: number;
}

// 交易对接口
export interface TradingPair {
  symbol: string;
  base: string;
  quote: string;
  price: number;
  change24h: number;
  changePercent24h: number;
  volume24h: number;
  high24h: number;
  low24h: number;
  high?: number;
  low?: number;
}

// 价格数据点接口
export interface PriceDataPoint {
  timestamp: number;
  price: number;
  volume?: number;
}

// 交易订单接口
export interface TradeOrder {
  id: string;
  type: 'buy' | 'sell';
  pair: string;
  amount: number;
  price: number;
  total: number;
  status: 'pending' | 'filled' | 'cancelled' | 'partial';
  createdAt: string;
  filledAt?: string;
}

// 交易历史接口
export interface TradeHistory {
  id: string;
  pair: string;
  type: 'buy' | 'sell';
  amount: number;
  price: number;
  total: number;
  fee: number;
  timestamp: string;
}

// 图表配置接口
export interface ChartConfig {
  width: number;
  height: number;
  padding: number;
  gridLines: {
    horizontal: number;
    vertical: number;
  };
  colors: {
    background: string;
    grid: string;
    line: string;
    point: string;
    text: string;
    high: string;
    low: string;
  };
}

// 交易表单数据接口
export interface TradeFormData {
  pair: string;
  type: 'buy' | 'sell';
  amount: string;
  price: string;
  total: string;
}

// 持仓接口
export interface Position {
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
}

// 钱包统计接口
export interface WalletStats {
  totalValue: number;
  totalPnl: number;
  totalPnlPercent: number;
  availableBalance: number;
  marginUsed: number;
  marginAvailable: number;
  totalValueChange24h?: number;
  totalValueChangePercent24h?: number;
  topGainer?: WalletBalance;
  topLoser?: WalletBalance;
}

// 市场数据接口
export interface MarketData {
  pairs?: TradingPair[];
  topGainers?: TradingPair[];
  topLosers?: TradingPair[];
  totalVolume24h?: number;
  marketCap?: number;
  [pair: string]: any;
}



