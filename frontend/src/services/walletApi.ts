import { apiClient } from './api';

export interface WalletOverview {
  address: string;
  total_value_usd: number;
  change_24h: number;
  change_7d: number;
  token_count: number;
  transaction_count: number;
  last_activity?: string;
  network: string;
  is_connected: boolean;
}

export interface TokenBalance {
  symbol: string;
  name: string;
  balance: string;
  usd_value: number;
  change_24h: number;
  change_7d: number;
  address: string;
  decimals: number;
  logo_url?: string;
  is_verified: boolean;
  is_favorite: boolean;
  category: string;
}

export interface Transaction {
  id: string;
  hash: string;
  type: 'send' | 'receive' | 'swap' | 'stake' | 'unstake' | 'contract';
  from_address: string;
  to_address: string;
  amount: string;
  token: string;
  usd_value: number;
  status: 'pending' | 'confirmed' | 'failed';
  timestamp: string;
  block_number: number;
  gas_used: string;
  gas_price: string;
  fee: string;
  method?: string;
  nonce?: number;
}

export interface LaunchpadProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  status: 'upcoming' | 'live' | 'ended' | 'cancelled';
  start_time: string;
  end_time: string;
  target_raise: number;
  current_raise: number;
  participants: number;
  price: number;
  price_change: number;
  category: string;
  is_verified: boolean;
  is_whitelisted: boolean;
  logo_url?: string;
  website_url?: string;
  whitepaper_url?: string;
  social_links: Record<string, string>;
}

export interface UserParticipation {
  project_id: string;
  project_name: string;
  project_symbol: string;
  user_allocation: number;
  user_contribution: number;
  participation_time: string;
  status: string;
  expected_return?: number;
}

export interface StakingPosition {
  id: string;
  token: string;
  amount: number;
  staked_amount: number;
  reward_amount: number;
  apy: number;
  duration: number;
  start_time: string;
  end_time: string;
  status: string;
  auto_compound: boolean;
}

export interface WalletSyncPayload {
  address: string;
  chain: string;
  network: string;
  wallet_name: string;
}

export interface PortfolioOverview {
  total_value_usd: number;
  total_invested: number;
  total_return: number;
  return_percentage: number;
  active_positions: number;
  completed_projects: number;
  total_allocations: number;
  total_contributions: number;
  best_performer?: string;
  worst_performer?: string;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
  pages: number;
  has_next: boolean;
  has_prev: boolean;
}

class WalletApiService {
  private baseUrl = '/v2/wallet';

  // 钱包概览
  async getWalletOverview(address: string): Promise<WalletOverview> {
    return apiClient as any, await (apiClient as any).request(`${this.baseUrl}/overview/${address}`);
  }

  // 代币余额
  async getTokenBalances(address: string): Promise<TokenBalance[]> {
    return (apiClient as any).request(`${this.baseUrl}/balance/${address}`);
  }

  // 交易历史
  async getTransactions(
    address: string,
    page: number = 1,
    limit: number = 20,
    token?: string,
    type?: string,
    status?: string
  ): Promise<PaginatedResponse<Transaction>> {
    const params = new URLSearchParams({
      page: page.toString(),
      limit: limit.toString(),
    });
    
    if (token) params.append('token', token);
    if (type) params.append('type', type);
    if (status) params.append('status', status);

    return (apiClient as any).request(`${this.baseUrl}/transactions/${address}?${params}`);
  }

  // 创建交易记录
  async createTransaction(transaction: Partial<Transaction>): Promise<Transaction> {
    return (apiClient as any).request(`${this.baseUrl}/transactions`, { method: 'POST', body: JSON.stringify(transaction) });
  }

  // 更新交易状态
  async updateTransaction(txHash: string, updates: Partial<Transaction>): Promise<Transaction> {
    return (apiClient as any).request(`${this.baseUrl}/transactions/${txHash}`, { method: 'PUT', body: JSON.stringify(updates) });
  }

  // 代币价格
  async getTokenPrices(tokens?: string[]): Promise<any[]> {
    const params = tokens ? { tokens: tokens.join(',') } : {};
    const query = new URLSearchParams(params as any).toString();
    return (apiClient as any).request(`${this.baseUrl}/tokens/prices${query ? `?${query}` : ''}`);
  }

  // 24小时价格变化
  async get24hPriceChange(tokens?: string[]): Promise<any[]> {
    const params = tokens ? { tokens: tokens.join(',') } : {};
    const query = new URLSearchParams(params as any).toString();
    return (apiClient as any).request(`${this.baseUrl}/tokens/24h-change${query ? `?${query}` : ''}`);
  }

  // 发射平台项目
  async getLaunchpadProjects(
    page: number = 1,
    limit: number = 20,
    status?: string,
    category?: string
  ): Promise<PaginatedResponse<LaunchpadProject>> {
    const params = new URLSearchParams({
      page: page.toString(),
      limit: limit.toString(),
    });
    
    if (status) params.append('status', status);
    if (category) params.append('category', category);

    return (apiClient as any).request(`${this.baseUrl}/launchpad/projects?${params}`);
  }

  // 发射平台项目详情
  async getLaunchpadProject(projectId: string): Promise<LaunchpadProject> {
    return (apiClient as any).request(`${this.baseUrl}/launchpad/projects/${projectId}`);
  }

  // 用户参与的项目
  async getUserParticipations(
    address: string,
    page: number = 1,
    limit: number = 20
  ): Promise<PaginatedResponse<UserParticipation>> {
    const params = new URLSearchParams({
      page: page.toString(),
      limit: limit.toString(),
    });

    return (apiClient as any).request(`${this.baseUrl}/launchpad/user-participations/${address}?${params}`);
  }

  // 参与发射平台项目
  async participateInProject(
    projectId: string,
    address: string,
    amount: number
  ): Promise<UserParticipation> {
    return (apiClient as any).request(`${this.baseUrl}/launchpad/participate`, { method: 'POST', body: JSON.stringify({ project_id: projectId, address, amount }) });
  }

  // 质押仓位
  async getStakingPositions(address: string): Promise<StakingPosition[]> {
    return (apiClient as any).request(`${this.baseUrl}/staking/positions/${address}`);
  }

  // 质押代币
  async stakeTokens(
    address: string,
    token: string,
    amount: number,
    duration: number
  ): Promise<StakingPosition> {
    return (apiClient as any).request(`${this.baseUrl}/staking/stake`, { method: 'POST', body: JSON.stringify({ address, token, amount, duration }) });
  }

  // 解质押代币
  async unstakeTokens(
    address: string,
    positionId: string,
    amount?: number
  ): Promise<any> {
    return (apiClient as any).request(`${this.baseUrl}/staking/unstake`, { method: 'POST', body: JSON.stringify({ address, position_id: positionId, amount }) });
  }

  // 投资组合概览
  async getPortfolioOverview(address: string): Promise<PortfolioOverview> {
    return (apiClient as any).request(`${this.baseUrl}/portfolio/${address}`);
  }

  // 投资组合表现
  async getPortfolioPerformance(
    address: string,
    period: string = '7d'
  ): Promise<any> {
    return (apiClient as any).request(`${this.baseUrl}/portfolio/performance/${address}?period=${encodeURIComponent(period)}`);
  }

  // 同步钱包地址到后端
  async syncWalletAddress(payload: WalletSyncPayload): Promise<any> {
    return (apiClient as any).request(`${this.baseUrl}/sync-address`, { method: 'POST', body: JSON.stringify(payload) });
  }
}

export const walletApi = new WalletApiService();
