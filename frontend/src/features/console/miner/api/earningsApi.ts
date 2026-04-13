/**
 * Miner AIT Earnings API client
 * Talks to gateway '/api/ai-router' which proxies to AI-ROUTER-SERVICE in cluster.
 */

const BASE = (import.meta.env.VITE_AI_ROUTER_URL as string) || '/api/ai-router';

async function req<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('access_token') || '';
  const res = await fetch(`${BASE}${path.startsWith('/') ? path : `/${path}`}` , {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(init.headers || {}),
    },
    credentials: 'include',
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `HTTP ${res.status}`);
  }
  return res.json();
}

export interface EarningsSummary {
  total_ait: number;
  total_usd?: number;
  period: 'month' | 'week' | 'day';
}

export interface EarningsDailyPoint {
  date: string; // YYYY-MM-DD
  ait: number;
  usd?: number;
  calls?: number;
}

export interface PayoutItem {
  id: string;
  tx_hash?: string;
  amount_ait: number;
  status: 'pending' | 'paid' | 'failed' | 'completed';
  created_at: string;
}

export const earningsApi = {
  async getSummary(period: 'month' | 'week' | 'day' = 'month'): Promise<EarningsSummary> {
    return req(`/earnings/summary?period=${period}`);
  },
  async getDaily(rangeDays = 30): Promise<EarningsDailyPoint[]> {
    return req(`/earnings/daily?days=${rangeDays}`);
  },
  async getPayouts(): Promise<PayoutItem[]> {
    return req('/earnings/payouts');
  }
};
