import { apiClient } from '@/services/api';
import type { MarketStats } from '../types';

export async function fetchMarketStats(): Promise<MarketStats> {
  const { data } = await apiClient.get('/v1/ai-models/stats');
  return data;
}
