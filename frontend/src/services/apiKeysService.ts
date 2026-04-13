/**
 * API 密钥管理服务
 * 统一管理所有 API 密钥相关的后端接口调用
 */

import { apiClient } from './api-simple';

export interface ApiKey {
  key_id: string;
  project_id: string;
  project_name: string;
  key_name: string;
  key_prefix: string;
  key_value: string;
  scopes: string[];
  rate_limit: number;
  expires_at: string | null;
  last_used_at: string | null;
  usage_count: number;
  status: 'active' | 'revoked' | 'expired';
  created_at: string;
}

export interface ApiKeyStats {
  total_keys: number;
  active_keys: number;
  expiring_soon: number;
  monthly_usage: number;
}

export interface ApiKeyListResponse {
  keys: ApiKey[];
  total: number;
  page: number;
  limit: number;
}

export const apiKeysService = {
  list: async (params?: any) => {
    const data = await apiClient.get<any>('/v2/api-keys', params);
    return data;
  },

  getStats: async () => {
    const data = await apiClient.get<any>('/v2/api-keys/stats');
    return data;
  },

  create: async (params: any) => {
    const data = await apiClient.post<any>('/v2/api-keys', params);
    return data;
  },

  getById: async (keyId: string) => {
    const data = await apiClient.get<any>(`/v2/api-keys/${keyId}`);
    return data;
  },

  getUsage: async (keyId: string, params?: any) => {
    const data = await apiClient.get<any>(`/v2/api-keys/${keyId}/usage`, params);
    return data;
  },

  revoke: async (keyId: string) => {
    const data = await apiClient.post<any>(`/v2/api-keys/${keyId}/revoke`, {});
    return data;
  },

  delete: async (keyId: string) => {
    const data = await apiClient.delete<any>(`/v2/api-keys/${keyId}`);
    return data;
  },

  update: async (keyId: string, params: any) => {
    const data = await apiClient.put<any>(`/v2/api-keys/${keyId}`, params);
    return data;
  },

  regenerate: async (keyId: string) => {
    const data = await apiClient.post<any>(`/v2/api-keys/${keyId}/regenerate`, {});
    return data;
  },

  deleteBatch: async (keyIds: string[]) => {
    const data = await apiClient.post<any>('/v2/api-keys/batch-delete', { key_ids: keyIds });
    return data;
  },

  revokeBatch: async (keyIds: string[]) => {
    const data = await apiClient.post<any>('/v2/api-keys/batch-revoke', { key_ids: keyIds });
    return data;
  },
};
