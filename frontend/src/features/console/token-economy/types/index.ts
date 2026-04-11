// 钱包余额类型
export interface WalletBalance {
  [currency: string]: number;
}

// 交易对类型
export interface TradingPair {
  symbol: string;
  base: string;
  quote: string;
  price: number;
  change24h: number;
  volume24h: number;
  high: number;
  low: number;
}

// 市场数据类型
export interface MarketData {
  [pair: string]: {
    price: number;
    change24h: number;
    volume24h: number;
    high: number;
    low: number;
  };
}

// 订单数据类型
export interface Order {
  price: number;
  amount: number;
  total: number;
}

// 订单数据类型
export interface Order {
  price: number;
  amount: number;
  total: number;
}

// 订单簿数据类型
export interface OrderBookData {
  bids: Order[];
  asks: Order[];
}

// 持仓数据类型
export interface Position {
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

// 历史交易数据类型
export interface TradeHistory {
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

// 交易表单数据类型
export interface TradeFormData {
  pair: string;
  side: 'buy' | 'sell';
  type: 'market' | 'limit';
  amount: number;
  price?: number;
  stopPrice?: number;
  leverage?: number;
}

// 价格图表数据类型
export interface PriceDataPoint {
  timestamp: number;
  price: number;
  volume: number;
}

// 图表配置类型
export interface ChartConfig {
  width: number;
  height: number;
  showGrid: boolean;
  showVolume: boolean;
  timeRange: '1h' | '4h' | '1d' | '1w' | '1m';
}

// 钱包统计类型
export interface WalletStats {
  totalValue: number;
  totalPnl: number;
  totalPnlPercent: number;
  availableBalance: number;
  marginUsed: number;
  marginAvailable: number;
}