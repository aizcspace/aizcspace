/**
 * AI 模型市场统计数据 API
 */

import { API_CONFIG } from '../../../../services/api-simple';

export interface MarketStats {
  calls_24h: number;
  ait_consumption: number;
  official_models_count: number;
  community_models_count: number;
  total_active_models: number;
}

/**
 * 获取 AI 模型市场统计摘要
 */
export async function fetchMarketStats(): Promise<MarketStats | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/ai-models/stats/summary`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models Stats] Failed to fetch stats:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[AI Models Stats] Error fetching stats:', error);
    return null;
  }
}
