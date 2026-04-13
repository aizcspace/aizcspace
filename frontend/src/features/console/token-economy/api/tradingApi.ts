import { apiClient } from '@/services/api-simple';

export interface TradingPair {
  symbol: string;
  price: number;
  change: number;
  volume: number;
  high: number;
  low: number;
}

export interface OrderBookEntry {
  price: number;
  amount: number;
  total: number;
}

export interface OrderBook {
  bids: OrderBookEntry[];
  asks: OrderBookEntry[];
}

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
  createdAt?: string;
}

export interface TradeHistory {
  id: string;
  pair: string;
  type: 'buy' | 'sell';
  size: number;
  price: number;
  total: number;
  fee: number;
  timestamp: string;
  status: string;
}

export interface TradeHistoryResponse {
  items: TradeHistory[];
  pagination: {
    page: number;
    perPage: number;
    total: number;
    totalPages: number;
  };
}

export interface CreateOrderRequest {
  symbol: string;
  side: 'buy' | 'sell';
  type: 'market' | 'limit';
  amount: number;
  price?: number;
}

export interface Order {
  id: string;
  symbol: string;
  side: string;
  type: string;
  amount: number;
  price: number;
  total: number;
  fee: number;
  status: string;
  timestamp: string;
}

// 获取交易对列表
export async function getTradingPairs(): Promise<TradingPair[]> {
  return await apiClient.get<TradingPair[]>('/v2/trading/pairs');
}

// 获取交易对实时价格
export async function getTradingPairPrice(symbol: string): Promise<TradingPair & { timestamp: string }> {
  return await apiClient.get<TradingPair & { timestamp: string }>(`/v2/trading/pairs/${encodeURIComponent(symbol)}/price`);
}

// 获取订单簿
export async function getOrderBook(symbol: string): Promise<OrderBook> {
  return await apiClient.get<OrderBook>(`/v2/trading/pairs/${encodeURIComponent(symbol)}/orderbook`);
}

// 获取持仓
export async function getPositions(): Promise<Position[]> {
  return await apiClient.get<Position[]>('/v2/trading/positions');
}

// 获取交易历史
export async function getTradeHistory(params?: {
  page?: number;
  per_page?: number;
}): Promise<TradeHistoryResponse> {
  return await apiClient.get<TradeHistoryResponse>('/v2/trading/history', params);
}

// 创建订单
export async function createOrder(order: CreateOrderRequest): Promise<Order> {
  return await apiClient.post<Order>('/v2/trading/orders', order);
}

// 取消订单
export async function cancelOrder(orderId: string): Promise<void> {
  await apiClient.delete(`/v2/trading/orders/${encodeURIComponent(orderId)}`);
}

