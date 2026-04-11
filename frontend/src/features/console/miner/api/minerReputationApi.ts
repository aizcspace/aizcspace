/**
 * 矿工声誉系统 API
 * 用于获取矿工声誉、排行榜、评价等信息
 */

import { API_CONFIG } from '../../../../services/api-simple';

// 矿工声誉详情接口
export interface MinerReputation {
  minerId: string;
  walletAddress: string;
  reputationScore: number;
  totalRequests: number;
  successfulRequests: number;
  failedRequests: number;
  avgResponseTime: number;
  uptimePercentage: number;
  totalEarnings: number;
  reviewCount: number;
  avgRating: number;
  lastActiveAt: string;
  createdAt: string;
  updatedAt: string;
}

// 排行榜条目接口
export interface LeaderboardEntry {
  rank: number;
  minerId: string;
  walletAddress: string;
  reputationScore: number;
  totalRequests: number;
  successRate: number;
  avgResponseTime: number;
  uptimePercentage: number;
  totalEarnings: number;
  reviewCount: number;
  avgRating: number;
}

// 矿工评价接口
export interface MinerReview {
  id: string;
  minerId: string;
  userId: string;
  userName?: string;
  rating: number;
  comment: string;
  requestId: string;
  modelUsed: string;
  responseTime: number;
  createdAt: string;
}

// 性能日志接口
export interface PerformanceLog {
  id: string;
  minerId: string;
  requestId: string;
  modelId: string;
  responseTime: number;
  statusCode: number;
  errorMessage?: string;
  tokensProcessed: number;
  timestamp: string;
}

// 性能统计接口
export interface PerformanceStats {
  totalRequests: number;
  successfulRequests: number;
  failedRequests: number;
  avgResponseTime: number;
  minResponseTime: number;
  maxResponseTime: number;
  totalTokens: number;
  successRate: number;
  errorRate: number;
  requestsByHour: Array<{
    hour: string;
    count: number;
  }>;
  errorsByType: Array<{
    errorType: string;
    count: number;
  }>;
}

/**
 * 获取矿工声誉详情
 */
export async function getMinerReputation(minerId: string): Promise<MinerReputation | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/miner/reputation/${encodeURIComponent(minerId)}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to fetch reputation:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[Miner Reputation API] Error fetching reputation:', error);
    return null;
  }
}

/**
 * 获取矿工排行榜
 */
export async function getMinerLeaderboard(params?: {
  limit?: number;
  offset?: number;
}): Promise<LeaderboardEntry[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.limit) queryParams.append('limit', params.limit.toString());
    if (params?.offset) queryParams.append('offset', params.offset.toString());

    const url = `${base}/v2/miner/leaderboard${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to fetch leaderboard:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Miner Reputation API] Error fetching leaderboard:', error);
    return [];
  }
}

/**
 * 获取矿工评价列表
 */
export async function getMinerReviews(minerId: string, params?: {
  limit?: number;
  offset?: number;
}): Promise<MinerReview[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.limit) queryParams.append('limit', params.limit.toString());
    if (params?.offset) queryParams.append('offset', params.offset.toString());

    const url = `${base}/v2/miner/reviews/${encodeURIComponent(minerId)}${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to fetch reviews:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Miner Reputation API] Error fetching reviews:', error);
    return [];
  }
}

/**
 * 提交矿工评价
 */
export async function submitMinerReview(params: {
  minerId: string;
  rating: number;
  comment: string;
  requestId: string;
  modelUsed: string;
  responseTime: number;
}): Promise<MinerReview | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/miner/review`;

    const response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify(params),
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to submit review:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[Miner Reputation API] Error submitting review:', error);
    return null;
  }
}

/**
 * 获取矿工性能日志
 */
export async function getMinerPerformanceLogs(minerId: string, params?: {
  limit?: number;
  offset?: number;
  startDate?: string;
  endDate?: string;
}): Promise<PerformanceLog[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.limit) queryParams.append('limit', params.limit.toString());
    if (params?.offset) queryParams.append('offset', params.offset.toString());
    if (params?.startDate) queryParams.append('startDate', params.startDate);
    if (params?.endDate) queryParams.append('endDate', params.endDate);

    const url = `${base}/v2/miner/performance/${encodeURIComponent(minerId)}${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to fetch performance logs:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Miner Reputation API] Error fetching performance logs:', error);
    return [];
  }
}

/**
 * 获取矿工性能统计
 */
export async function getMinerPerformanceStats(minerId: string, params?: {
  startDate?: string;
  endDate?: string;
}): Promise<PerformanceStats | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.startDate) queryParams.append('startDate', params.startDate);
    if (params?.endDate) queryParams.append('endDate', params.endDate);

    const url = `${base}/v2/miner/performance/${encodeURIComponent(minerId)}/stats${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Miner Reputation API] Failed to fetch performance stats:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[Miner Reputation API] Error fetching performance stats:', error);
    return null;
  }
}
