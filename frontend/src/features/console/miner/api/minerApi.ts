/**
 * 矿工API配置客户端
 * 用于矿工上传API Key、扫描模型、设置价格、发布到路由系统
 */

// 使用环境变量配置API地址
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api';
const API_BASE = `${API_BASE_URL}/v2/miner/api-configs`;

// ============================================
// 类型定义
// ============================================

export interface MinerAPIConfig {
  id: string;
  miner_id: string;
  user_id: string;
  provider: string;
  api_key?: string;
  enabled: boolean;
  status: 'active' | 'error' | 'disabled' | 'validating' | 'syncing';
  error_message?: string;
  models_count: number;
  last_sync_at?: string;
  auto_sync: boolean;
  sync_interval_minutes: number;
  pricing_multiplier: number;
  created_at: string;
  updated_at: string;
}

export interface ModelWithPricing {
  model_id: string;
  model_name: string;
  capabilities: string[];
  default_pricing: {
    input: number;
    output: number;
  };
  current_pricing: {
    price_input_usd: number;
    price_output_usd: number;
    price_input_ait: number;
    price_output_ait: number;
    enabled: boolean;
    max_qps: number;
    stake_ait: number;
  } | null;
  is_configured: boolean;
  verification_status?: 'verified' | 'failed' | 'pending' | null;
}

export interface ModelPricing {
  id: string;
  model_id: string;
  price_input_usd: number;
  price_output_usd: number;
  price_input_ait: number;
  price_output_ait: number;
  enabled: boolean;
  max_qps: number;
  stake_ait: number;
  created_at: string;
  updated_at: string;
}

// ============================================
// API配置管理
// ============================================

/**
 * 获取所有API配置
 */
export async function fetchAPIConfigs(): Promise<MinerAPIConfig[]> {
  try {
    const response = await fetch(API_BASE, {
      method: 'GET',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch API configs: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[Miner API] Error fetching API configs:', error);
    throw error;
  }
}

/**
 * 添加新的API配置
 */
export async function addAPIConfig(params: {
  provider: string;
  api_key: string;
  api_base_url?: string;
  api_endpoint?: string;
  auto_sync?: boolean;
  pricing_multiplier?: number;
}): Promise<MinerAPIConfig> {
  try {
    const response = await fetch(API_BASE, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || `Failed to add API config: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error adding API config:', error);
    throw error;
  }
}

/**
 * 删除API配置
 */
export async function deleteAPIConfig(configId: string): Promise<void> {
  try {
    const response = await fetch(`${API_BASE}/${configId}`, {
      method: 'DELETE',
      credentials: 'include',
    });

    if (!response.ok) {
      throw new Error(`Failed to delete API config: ${response.statusText}`);
    }
  } catch (error) {
    console.error('[Miner API] Error deleting API config:', error);
    throw error;
  }
}

/**
 * 启用/禁用API配置
 */
export async function toggleAPIConfig(configId: string, enabled: boolean): Promise<MinerAPIConfig> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/toggle`, {
      method: 'PATCH',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled }),
    });

    if (!response.ok) {
      throw new Error(`Failed to toggle API config: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error toggling API config:', error);
    throw error;
  }
}

/**
 * 手动触发同步
 */
export async function syncAPIConfig(configId: string): Promise<any> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/sync`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });

    if (!response.ok) {
      throw new Error(`Failed to sync API config: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error syncing API config:', error);
    throw error;
  }
}

// ============================================
// 模型扫描和定价
// ============================================

/**
 * 扫描API配置下的所有模型
 */
export async function scanModels(configId: string): Promise<ModelWithPricing[]> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/models/scan`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || `Failed to scan models: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data.models || [];
  } catch (error) {
    console.error('[Miner API] Error scanning models:', error);
    throw error;
  }
}

/**
 * 获取API配置下的所有模型定价
 */
export async function fetchModelPricing(configId: string): Promise<{
  config: {
    id: string;
    provider: string;
    models_count: number;
    last_sync_at?: string;
  };
  models: ModelPricing[];
}> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/models`, {
      method: 'GET',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch model pricing: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error fetching model pricing:', error);
    throw error;
  }
}

/**
 * 设置或更新模型定价
 */
export async function updateModelPricing(
  configId: string,
  modelId: string,
  params: {
    price_input_usd: number;
    price_output_usd: number;
    enabled?: boolean;
    max_qps?: number;
    stake_ait?: number;
  }
): Promise<ModelPricing> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/models/${encodeURIComponent(modelId)}/pricing`, {
      method: 'PUT',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || `Failed to update pricing: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error updating model pricing:', error);
    throw error;
  }
}

/**
 * 发布模型到miners表
 */
export async function publishModels(
  configId: string,
  modelIds?: string[]
): Promise<{
  published_count: number;
  wallet_address: string;
}> {
  try {
    const response = await fetch(`${API_BASE}/${configId}/models/publish`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ model_ids: modelIds }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || `Failed to publish models: ${response.statusText}`);
    }

    const result = await response.json();
    return result.data;
  } catch (error) {
    console.error('[Miner API] Error publishing models:', error);
    throw error;
  }
}
