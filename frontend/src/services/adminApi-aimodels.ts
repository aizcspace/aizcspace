/**
 * 管理员 AI 模型管理 API
 * 对接 /v2/admin/ai-models 路由
 */

import { apiClient } from './api';

// ==================== 类型定义 ====================

export interface AIModel {
  id: string;
  model_id: string;
  name: string;
  name_zh?: string;
  description?: string;
  description_zh?: string;
  brand_id?: string;
  brand_name?: string;
  brand_name_zh?: string;
  category_id?: string;
  category_name?: string;
  category_name_zh?: string;
  category_code?: string;
  icon?: string;
  color?: string;
  litellm_model_id?: string;
  litellm_provider?: string;
  is_litellm_bound?: boolean;
  capabilities?: string[];
  official_pricing?: any;
  platform_pricing?: any;
  price_ratio?: string;
  discount_percent?: number;
  avg_latency?: number;
  accuracy_rate?: number;
  official_provider_count?: number;
  community_provider_count?: number;
  status?: string;
  visibility?: string;
  is_featured?: boolean;
  sort_order?: number;
  usage_count?: number;
  total_tokens?: number;
  last_used_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface AIModelBrand {
  id: string;
  name: string;
  name_zh?: string;
  description?: string;
  description_zh?: string;
  logo_url?: string;
  website_url?: string;
  pricing_url?: string;
  status?: string;
  sort_order?: number;
  created_at?: string;
  updated_at?: string;
}

export interface AIModelCategory {
  id: string;
  code: string;
  name: string;
  name_zh?: string;
  description?: string;
  description_zh?: string;
  icon?: string;
  color?: string;
  sort_order?: number;
  status?: string;
  created_at?: string;
  updated_at?: string;
}

export interface AIModelListParams {
  page?: number;
  limit?: number;
  brand_id?: string;
  category_id?: string;
  status?: string;
  visibility?: string;
  search?: string;
  is_litellm_bound?: boolean;
}

// ==================== API 函数 ====================

export const adminAIModelsApi = {
  // 模型管理
  models: {
    list: async (params?: AIModelListParams) => {
      const { data } = await apiClient.get('/v2/admin/ai-models', params);
      return data;
    },
    getById: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/ai-models/${id}`);
      return data;
    },
    create: async (model: Partial<AIModel>) => {
      const { data } = await apiClient.post('/v2/admin/ai-models', model);
      return data;
    },
    update: async (id: string, updates: Partial<AIModel>) => {
      const { data } = await apiClient.put(`/v2/admin/ai-models/${id}`, updates);
      return data;
    },
    delete: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/ai-models/${id}`);
      return data;
    },
    syncFromLiteLLM: async () => {
      const { data } = await apiClient.post('/v2/admin/ai-models/sync-from-litellm');
      return data;
    },
  },

  // 品牌管理
  brands: {
    list: async () => {
      const { data } = await apiClient.get('/v2/admin/ai-models/brands');
      return data;
    },
    create: async (brand: Partial<AIModelBrand>) => {
      const { data } = await apiClient.post('/v2/admin/ai-models/brands', brand);
      return data;
    },
    update: async (id: string, updates: Partial<AIModelBrand>) => {
      const { data } = await apiClient.put(`/v2/admin/ai-models/brands/${id}`, updates);
      return data;
    },
    delete: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/ai-models/brands/${id}`);
      return data;
    },
  },

  // 分类管理
  categories: {
    list: async () => {
      const { data } = await apiClient.get('/v2/admin/ai-models/categories');
      return data;
    },
  },
};
