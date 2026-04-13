import { apiClient } from './client';

export interface MinerProfile {
  id: string;
  address: string;
  name: string;
  status: 'active' | 'inactive' | 'suspended';
  reputation: number;
  totalEarnings: string;
  createdAt: string;
}

export interface MinerAccount {
  id: string;
  provider: string;
  status: 'active' | 'inactive';
  health: 'healthy' | 'warning' | 'critical';
  lastPing: string;
}

export interface MinerReward {
  id: string;
  amount: string;
  token: 'AIT' | 'AIZC';
  status: 'pending' | 'locked' | 'withdrawable';
  unlockTime?: string;
  createdAt: string;
}

export interface MinerVM {
  id: string;
  name: string;
  status: 'running' | 'stopped' | 'error';
  cpu: number;
  memory: number;
  storage: number;
  uptime: string;
}

export interface RegisterMinerRequest {
  address: string;
  name: string;
  publicKey: string;
}

export interface MinerSettings {
  autoScale: boolean;
  maxVMs: number;
  minReputation: number;
}

export const minerApi = {
  // 矿工注册
  register: async (data: RegisterMinerRequest): Promise<MinerProfile> => {
    const response = await apiClient.post<{ data: MinerProfile }>('/api/v1/miner/register', data);
    return response.data;
  },

  // 获取矿工信息
  getProfile: async (): Promise<MinerProfile> => {
    const response = await apiClient.get<{ data: MinerProfile }>('/api/v1/miner/profile');
    return response.data;
  },

  // 更新矿工设置
  updateSettings: async (settings: MinerSettings): Promise<void> => {
    await apiClient.put('/api/v1/miner/settings', settings);
  },

  // 账号管理
  getAccounts: async (): Promise<MinerAccount[]> => {
    const response = await apiClient.get<{ data: MinerAccount[] }>('/api/v1/miner/accounts');
    return response.data;
  },

  addAccount: async (account: { provider: string; credentials: Record<string, string> }): Promise<MinerAccount> => {
    const response = await apiClient.post<{ data: MinerAccount }>('/api/v1/miner/accounts', account);
    return response.data;
  },

  getAccountHealth: async (accountId: string): Promise<{ status: string; details: any }> => {
    const response = await apiClient.get<{ data: { status: string; details: any } }>(`/api/v1/miner/accounts/${accountId}/health`);
    return response.data;
  },

  // 收益管理
  getRewards: async (): Promise<MinerReward[]> => {
    const response = await apiClient.get<{ data: MinerReward[] }>('/api/v1/miner/rewards');
    return response.data;
  },

  getLockedRewards: async (): Promise<MinerReward[]> => {
    const response = await apiClient.get<{ data: MinerReward[] }>('/api/v1/miner/rewards/locked');
    return response.data;
  },

  withdrawRewards: async (rewardIds: string[]): Promise<void> => {
    await apiClient.post('/api/v1/miner/rewards/withdraw', { rewardIds });
  },

  // VM 管理
  getVMs: async (): Promise<MinerVM[]> => {
    const response = await apiClient.get<{ data: MinerVM[] }>('/api/v1/miner/vms');
    return response.data;
  },

  createVM: async (config: { name: string; cpu: number; memory: number; storage: number }): Promise<MinerVM> => {
    const response = await apiClient.post<{ data: MinerVM }>('/api/v1/miner/vms', config);
    return response.data;
  },

  scaleVM: async (vmId: string, config: { cpu?: number; memory?: number; storage?: number }): Promise<MinerVM> => {
    const response = await apiClient.post<{ data: MinerVM }>(`/api/v1/miner/vms/${vmId}/scale`, config);
    return response.data;
  },

  deleteVM: async (vmId: string): Promise<void> => {
    await apiClient.delete(`/api/v1/miner/vms/${vmId}`);
  },

  // 网关统计
  getGatewayStats: async (): Promise<{
    totalRequests: number;
    successRate: number;
    avgLatency: number;
    topModels: { modelId: string; requests: number }[];
  }> => {
    const response = await apiClient.get<{ data: { totalRequests: number; successRate: number; avgLatency: number; topModels: { modelId: string; requests: number }[] } }>('/api/v1/miner/gateway/stats');
    return response.data;
  },
};
