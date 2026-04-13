/**
 * 统一的数据服务层
 * 提供所有页面需要的数据接口，自动处理 API 调用、缓存、错误处理等
 */

import { apiClient } from '@/services/api';
import { AITContract, AIZCContract } from '@/lib/aptos-contracts';

// ==================== 代币经济数据 ====================

export interface TokenEconomyData {
  aitPrice: number;
  aizcPrice: number;
  aitCirculation: number;
  aizcCirculation: number;
  totalUsers: number;
  totalTransactions: number;
  earningsData: Array<{ day: number; amount: number }>;
  miningStats: {
    totalMiners: number;
    totalHashrate: number;
    dailyRewards: number;
  };
}

export const getTokenEconomyData = async (): Promise<TokenEconomyData> => {
  try {
    // 从后端 API 获取数据
    const response = await apiClient.get('/v2/token-economy/stats');
    
    // 从智能合约获取价格
    const aitPrice = await AITContract.getBasePrice();
    
    return {
      aitPrice,
      aizcPrice: response.data.aizcPrice || 0.1,
      aitCirculation: response.data.aitCirculation || 0,
      aizcCirculation: response.data.aizcCirculation || 0,
      totalUsers: response.data.totalUsers || 0,
      totalTransactions: response.data.totalTransactions || 0,
      earningsData: response.data.earningsData || [],
      miningStats: response.data.miningStats || {
        totalMiners: 0,
        totalHashrate: 0,
        dailyRewards: 0
      }
    };
  } catch (error) {
    console.error('获取代币经济数据失败:', error);
    // 返回默认数据
    return {
      aitPrice: 0,
      aizcPrice: 0.1,
      aitCirculation: 0,
      aizcCirculation: 0,
      totalUsers: 0,
      totalTransactions: 0,
      earningsData: [],
      miningStats: {
        totalMiners: 0,
        totalHashrate: 0,
        dailyRewards: 0
      }
    };
  }
};

// ==================== 钱包数据 ====================

export interface WalletData {
  address: string;
  aitBalance: number;
  aizcBalance: number;
  totalValue: number;
  transactions: Array<{
    id: string;
    type: string;
    amount: number;
    timestamp: number;
    status: string;
  }>;
}

export const getWalletData = async (address: string): Promise<WalletData> => {
  try {
    // 从智能合约获取余额
    const aitBalance = await AITContract.getBalance(address);
    const aizcBalance = await AIZCContract.getBalance(address);
    const aitPrice = await AITContract.getBasePrice();
    
    // 从后端获取交易历史
    const txResponse = await apiClient.get(`/v2/wallet/transactions?address=${address}`);
    
    return {
      address,
      aitBalance,
      aizcBalance,
      totalValue: aitBalance * aitPrice + aizcBalance * 0.1,
      transactions: txResponse.data.transactions || []
    };
  } catch (error) {
    console.error('获取钱包数据失败:', error);
    return {
      address,
      aitBalance: 0,
      aizcBalance: 0,
      totalValue: 0,
      transactions: []
    };
  }
};

// ==================== 人才市场数据 ====================

export interface Job {
  id: string;
  title: string;
  company: string;
  location: string;
  salary: string;
  type: string;
  description: string;
  requirements: string[];
  createdAt: number;
}

export const getTalentMarketJobs = async (params?: {
  page?: number;
  limit?: number;
  keyword?: string;
}): Promise<{ jobs: Job[]; total: number }> => {
  try {
    const { data: response } = await apiClient.get('/v2/talent/jobs', params);
    return {
      jobs: response.jobs || [],
      total: response.total || 0
    };
  } catch (error) {
    console.error('获取职位列表失败:', error);
    return { jobs: [], total: 0 };
  }
};

// ==================== 项目数据 ====================

export interface Project {
  id: string;
  name: string;
  description: string;
  status: string;
  createdAt: number;
  updatedAt: number;
}

export const getProjects = async (params?: {
  page?: number;
  limit?: number;
}): Promise<{ projects: Project[]; total: number }> => {
  try {
    const { data: response } = await apiClient.get('/v2/projects', params);
    return {
      projects: response.projects || [],
      total: response.total || 0
    };
  } catch (error) {
    console.error('获取项目列表失败:', error);
    return { projects: [], total: 0 };
  }
};

// ==================== 首页统计数据 ====================

export interface HomeStats {
  totalProjects: number;
  totalUsers: number;
  totalTransactions: number;
  totalValue: number;
  recentProjects: Project[];
  trendingTopics: Array<{ name: string; count: number }>;
}

export const getHomeStats = async (): Promise<HomeStats> => {
  try {
    const { data: response } = await apiClient.get('/v2/home/stats');
    return response;
  } catch (error) {
    console.error('获取首页统计失败:', error);
    return {
      totalProjects: 0,
      totalUsers: 0,
      totalTransactions: 0,
      totalValue: 0,
      recentProjects: [],
      trendingTopics: []
    };
  }
};

// ==================== 市场数据 ====================

export interface MarketProduct {
  id: string;
  name: string;
  description: string;
  price: number;
  category: string;
  rating: number;
  downloads: number;
}

export const getMarketProducts = async (
  type: 'api' | 'mcp' | 'skill',
  params?: { page?: number; limit?: number; keyword?: string }
): Promise<{ products: MarketProduct[]; total: number }> => {
  try {
    const { data: response } = await apiClient.get(`/v2/market/${type}`, params);
    return {
      products: response.products || [],
      total: response.total || 0
    };
  } catch (error) {
    console.error(`获取${type}市场数据失败:`, error);
    return { products: [], total: 0 };
  }
};

// ==================== 组织数据 ====================

export interface Organization {
  id: string;
  name: string;
  description: string;
  memberCount: number;
  projectCount: number;
  createdAt: number;
}

export const getOrganizations = async (params?: {
  page?: number;
  limit?: number;
}): Promise<{ organizations: Organization[]; total: number }> => {
  try {
    const { data: response } = await apiClient.get('/v2/organizations', params);
    return {
      organizations: response.organizations || [],
      total: response.total || 0
    };
  } catch (error) {
    console.error('获取组织列表失败:', error);
    return { organizations: [], total: 0 };
  }
};

// ==================== 缓存管理 ====================

const cache = new Map<string, { data: any; timestamp: number }>();
const CACHE_TTL = 60 * 1000; // 1 分钟

export const getCachedData = async <T>(
  key: string,
  fetcher: () => Promise<T>
): Promise<T> => {
  const cached = cache.get(key);
  const now = Date.now();
  
  if (cached && now - cached.timestamp < CACHE_TTL) {
    return cached.data as T;
  }
  
  const data = await fetcher();
  cache.set(key, { data, timestamp: now });
  return data;
};

export const clearCache = (key?: string) => {
  if (key) {
    cache.delete(key);
  } else {
    cache.clear();
  }
};
