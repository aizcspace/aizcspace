import { apiClient } from './api';

export interface VertexMarketData {
  symbol: string;
  price: number;
  change24h: number;
  volume24h: number;
  marketCap: number;
  high24h: number;
  low24h: number;
}

export interface VertexOrderBook {
  bids: Array<{ price: number; size: number }>;
  asks: Array<{ price: number; size: number }>;
  timestamp: number;
}

export interface VertexTrade {
  id: string;
  symbol: string;
  side: 'buy' | 'sell';
  price: number;
  size: number;
  timestamp: number;
  maker: string;
  taker: string;
}

export interface VertexPosition {
  symbol: string;
  side: 'long' | 'short';
  size: number;
  entryPrice: number;
  markPrice: number;
  pnl: number;
  pnlPercentage: number;
  margin: number;
  leverage: number;
}

export interface VertexWalletBalance {
  token: string;
  balance: string;
  availableBalance: string;
  lockedBalance: string;
  usdValue: number;
}

export interface VertexLBAProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  status: 'upcoming' | 'live' | 'ended' | 'cancelled';
  startTime: string;
  endTime: string;
  targetRaise: number;
  currentRaise: number;
  participants: number;
  price: number;
  priceChange: number;
  category: string;
  isVerified: boolean;
  logoUrl?: string;
  websiteUrl?: string;
  whitepaperUrl?: string;
  socialLinks: Record<string, string>;
}

export interface VertexLBAParticipation {
  projectId: string;
  projectName: string;
  projectSymbol: string;
  userAllocation: number;
  userContribution: number;
  participationTime: string;
  status: string;
  expectedReturn?: number;
}

class VertexApiService {
  private baseUrl = '/vertex';

  // 市场数据
  async getMarketData(symbol?: string): Promise<VertexMarketData[]> {
    const url = symbol ? `${this.baseUrl}/market/${symbol}` : `${this.baseUrl}/market`;
    return apiClient.get(url).then(response => response.data);
  }

  // 订单簿
  async getOrderBook(symbol: string): Promise<VertexOrderBook> {
    return apiClient.get(`${this.baseUrl}/orderbook/${symbol}`).then(response => response.data);
  }

  // 交易历史
  async getTrades(symbol: string, limit: number = 100): Promise<VertexTrade[]> {
    return apiClient.get(`${this.baseUrl}/trades/${symbol}`, { limit }).then(response => response.data);
  }

  // 用户持仓
  async getPositions(address: string): Promise<VertexPosition[]> {
    return apiClient.get(`${this.baseUrl}/positions/${address}`).then(response => response.data);
  }

  // 钱包余额
  async getWalletBalances(address: string): Promise<VertexWalletBalance[]> {
    return apiClient.get(`${this.baseUrl}/wallet/balances/${address}`).then(response => response.data);
  }

  // LBA 项目列表
  async getLBAProjects(
    page: number = 1,
    limit: number = 20,
    status?: string,
    category?: string
  ): Promise<{ items: VertexLBAProject[]; total: number; page: number; limit: number }> {
    const params: Record<string, any> = { page, limit };
    if (status) params.status = status;
    if (category) params.category = category;
    
    return apiClient.get(`${this.baseUrl}/lba/projects`, params).then(response => response.data);
  }

  // LBA 项目详情
  async getLBAProject(projectId: string): Promise<VertexLBAProject> {
    return apiClient.get(`${this.baseUrl}/lba/projects/${projectId}`).then(response => response.data);
  }

  // 用户参与的 LBA 项目
  async getUserLBAParticipations(
    address: string,
    page: number = 1,
    limit: number = 20
  ): Promise<{ items: VertexLBAParticipation[]; total: number; page: number; limit: number }> {
    return apiClient.get(`${this.baseUrl}/lba/participations/${address}`, { page, limit }).then(response => response.data);
  }

  // 参与 LBA 项目
  async participateInLBA(
    projectId: string,
    address: string,
    amount: number,
    signature: string
  ): Promise<VertexLBAParticipation> {
    return apiClient.post(`${this.baseUrl}/lba/participate`, {
      projectId,
      address,
      amount,
      signature
    }).then(response => response.data);
  }

  // 创建订单
  async createOrder(
    address: string,
    symbol: string,
    side: 'buy' | 'sell',
    size: number,
    price?: number,
    orderType: 'market' | 'limit' = 'limit'
  ): Promise<any> {
    return apiClient.post(`${this.baseUrl}/orders`, {
      address,
      symbol,
      side,
      size,
      price,
      orderType
    }).then(response => response.data);
  }

  // 取消订单
  async cancelOrder(orderId: string, _address: string): Promise<any> {
    return apiClient.delete(`${this.baseUrl}/orders/${orderId}`).then(response => response.data);
  }

  // 获取用户订单
  async getUserOrders(
    address: string,
    symbol?: string,
    status?: string,
    page: number = 1,
    limit: number = 20
  ): Promise<any> {
    const params: Record<string, any> = { page, limit };
    if (symbol) params.symbol = symbol;
    if (status) params.status = status;
    
    return apiClient.get(`${this.baseUrl}/orders/${address}`, params).then(response => response.data);
  }

  // 获取价格历史
  async getPriceHistory(
    symbol: string,
    timeframe: '1m' | '5m' | '15m' | '1h' | '4h' | '1d' = '1h',
    limit: number = 100
  ): Promise<any[]> {
    return apiClient.get(`${this.baseUrl}/price-history/${symbol}`, {
      timeframe,
      limit
    }).then(response => response.data);
  }

  // 获取交易对信息
  async getTradingPairs(): Promise<any[]> {
    return apiClient.get(`${this.baseUrl}/trading-pairs`).then(response => response.data);
  }

  // 获取交易对详情
  async getTradingPair(symbol: string): Promise<any> {
    return apiClient.get(`${this.baseUrl}/trading-pairs/${symbol}`).then(response => response.data);
  }

  // 获取用户交易历史
  async getUserTrades(
    address: string,
    symbol?: string,
    page: number = 1,
    limit: number = 20
  ): Promise<any> {
    const params: Record<string, any> = { page, limit };
    if (symbol) params.symbol = symbol;
    
    return apiClient.get(`${this.baseUrl}/user-trades/${address}`, params).then(response => response.data);
  }

  // 获取用户 PnL 历史
  async getUserPnLHistory(
    address: string,
    timeframe: '1d' | '7d' | '30d' | '90d' | '1y' = '7d'
  ): Promise<any[]> {
    return apiClient.get(`${this.baseUrl}/pnl-history/${address}`, {
      timeframe
    }).then(response => response.data);
  }

  // 获取资金费率
  async getFundingRates(symbol?: string): Promise<any[]> {
    const url = symbol ? `${this.baseUrl}/funding-rates/${symbol}` : `${this.baseUrl}/funding-rates`;
    return apiClient.get(url).then(response => response.data);
  }

  // 获取保险基金
  async getInsuranceFund(): Promise<any> {
    return apiClient.get(`${this.baseUrl}/insurance-fund`).then(response => response.data);
  }

  // 获取系统状态
  async getSystemStatus(): Promise<any> {
    return apiClient.get(`${this.baseUrl}/system-status`).then(response => response.data);
  }
}

export const vertexApi = new VertexApiService();




