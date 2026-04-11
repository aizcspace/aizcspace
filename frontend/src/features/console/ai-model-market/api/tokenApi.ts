/**
 * AIT代币价格 API
 * 用于获取K线数据和实时价格
 */

import { API_CONFIG } from '../../../../services/api-simple';

// K线数据接口
export interface KlineData {
  timestamp: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

// 实时价格接口
export interface TokenPrice {
  price: number;
  change24h: number;
  volume24h: number;
  marketCap: number;
  lastUpdate: string;
}

/**
 * 获取AIT代币K线数据
 * @param params 查询参数
 * @returns K线数据数组
 */
export async function getAITKlineData(params: {
  timeframe: '1h' | '4h' | '1d' | '1w';
  limit?: number;
}): Promise<KlineData[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    queryParams.append('timeframe', params.timeframe);
    if (params.limit) queryParams.append('limit', params.limit.toString());

    const url = `${base}/v2/tokens/ait/kline?${queryParams.toString()}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Token API] Failed to fetch kline data:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Token API] Error fetching kline data:', error);
    return [];
  }
}

/**
 * 获取AIT代币实时价格
 * @returns 实时价格数据
 */
export async function getAITPrice(): Promise<TokenPrice | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/tokens/ait/price`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[Token API] Failed to fetch AIT price:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[Token API] Error fetching AIT price:', error);
    return null;
  }
}
