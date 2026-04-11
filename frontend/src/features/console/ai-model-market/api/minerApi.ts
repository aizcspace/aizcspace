/**
 * 矿工（提供商）API - 直接对接后端 ai-router-service
 * 对应后端: /api/v1/miners
 */

import { API_CONFIG } from '../../../../services/api-simple';

export interface MinerProvider {
  id: string;
  wallet_address: string;
  model_name: string;
  endpoint_url: string;
  price_usd_per_1m: number;
  price_ait_per_1m: number;
  stake_ait: number;
  max_qps: number;
  region: string;
  status: 'active' | 'suspended' | 'offline';
  reputation: number;
  total_requests: number;
  total_revenue_ait: number;
  total_revenue_usd: number;
  available_balance_ait: number;
  invested_ait: number;
  created_at: string;
  updated_at: string;
  last_heartbeat?: string;
}

export interface MinerStats {
  total_requests: number;
  total_revenue_usd: number;
  total_revenue_ait: number;
  available_balance_ait: number;
  invested_ait: number;
  reputation: number;
  avg_latency_ms: number;
  success_rate: number;
  is_online: boolean;
}

/**
 * 获取活跃矿工列表
 */
export async function fetchActiveMiners(params?: {
  model_name?: string;
  region?: string;
  min_reputation?: number;
}): Promise<MinerProvider[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams({ status: 'active' });

    if (params?.model_name) queryParams.append('model_name', params.model_name);
    if (params?.region) queryParams.append('region', params.region);
    if (params?.min_reputation) queryParams.append('min_reputation', params.min_reputation.toString());

    const url = `${base}/api/v1/miners?${queryParams.toString()}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch miners: ${response.status}`);
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Miners] Error fetching miners:', error);
    throw error;
  }
}

/**
 * 获取矿工统计数据
 */
export async function fetchMinerStats(walletAddress: string): Promise<MinerStats | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/api/v1/miners/${encodeURIComponent(walletAddress)}/stats`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch miner stats: ${response.status}`);
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[Miners] Error fetching miner stats:', error);
    throw error;
  }
}
