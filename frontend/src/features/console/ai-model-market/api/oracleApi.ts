import { apiClient } from '@/services/api-simple';

export interface OraclePrice {
  modelId: string;
  officialPrice: number;
  platformPrice: number;
  exchangeRate: number;
  lastUpdate: string;
  source: string;
}

export interface OracleConfig {
  updateInterval: number;
  maxRetries: number;
  timeout: number;
  blockchainNetwork: string;
  contractAddress: string;
}

export interface OracleDataSource {
  id: string;
  name: string;
  url: string;
  status: 'online' | 'offline' | 'error';
  lastUpdate: string;
  responseTime: number;
  accuracy: number;
  priceData?: Record<string, number>;
}

export interface OracleSyncRecord {
  id: string;
  timestamp: string;
  status: 'success' | 'error' | 'partial';
  recordsUpdated: number;
  duration: number;
  error?: string;
}

// 获取所有模型的预言机价格
export async function getOraclePrices(): Promise<OraclePrice[]> {
  try {
    const data = await apiClient.get<OraclePrice[]>('/v2/oracle/prices');
    return data || [];
  } catch (error) {
    console.error('[Oracle API] Error fetching prices:', error);
    return [];
  }
}

// 获取指定模型的预言机价格
export async function getOraclePriceByModelId(modelId: string): Promise<OraclePrice | null> {
  try {
    const data = await apiClient.get<OraclePrice>(`/v2/oracle/prices/${encodeURIComponent(modelId)}`);
    return data || null;
  } catch (error) {
    console.error('[Oracle API] Error fetching price by model ID:', error);
    return null;
  }
}

// 获取预言机配置
export async function getOracleConfig(): Promise<OracleConfig | null> {
  try {
    const data = await apiClient.get<OracleConfig>('/v2/oracle/config');
    return data || null;
  } catch (error) {
    console.error('[Oracle API] Error fetching config:', error);
    return null;
  }
}

// 获取预言机数据源状态
export async function getOracleDataSources(): Promise<OracleDataSource[]> {
  try {
    const data = await apiClient.get<OracleDataSource[]>('/v2/oracle/sources');
    return data || [];
  } catch (error) {
    console.error('[Oracle API] Error fetching data sources:', error);
    return [];
  }
}

// 获取预言机同步历史
export async function getOracleSyncHistory(params?: {
  limit?: number;
  offset?: number;
}): Promise<OracleSyncRecord[]> {
  try {
    const queryParams = new URLSearchParams();
    if (params?.limit) queryParams.append('limit', params.limit.toString());
    if (params?.offset) queryParams.append('offset', params.offset.toString());

    const url = `/v2/oracle/sync-history${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;
    const data = await apiClient.get<OracleSyncRecord[]>(url);
    return data || [];
  } catch (error) {
    console.error('[Oracle API] Error fetching sync history:', error);
    return [];
  }
}

