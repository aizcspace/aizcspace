import { apiClient } from '@/services/api';
import type { OraclePrice } from '../types';

export async function getOraclePrices(): Promise<OraclePrice[]> {
  const { data } = await apiClient.get('/v1/oracle/prices');
  return data;
}
