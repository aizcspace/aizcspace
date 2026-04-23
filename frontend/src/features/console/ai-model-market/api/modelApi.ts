/**
 * AI模型市场 API - 使用 Phase 1 MVP 实现的 Bifrost 网关 API
 * 端点: /api/v1/ai-models
 */

import { API_CONFIG } from '../../../../services/api-simple';

// 矿工配置数据
export interface MinerConfig {
  id: string;
  name: string;
  address: string;
  reputation: number;
  totalStaked: number;
  uptime: number;
  latency: number;
  stability: number;
  discount: number;
  supportedModels: string[];
  status: 'active' | 'inactive' | 'maintenance';
  region: string;
  apiEndpoint: string;
}

export interface AIModel {
  id: string;
  name: string;
  name_zh?: string;
  description: string;
  description_zh?: string;
  provider: string;
  type: 'online' | 'local';
  category: 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video';
  isOfficial: boolean;
  capabilities?: string[];
  providerCount?: {
    official: number;
    community: number;
    total: number;
  };
  officialPrice: string;
  platformPrice: string;
  priceRatio: string;
  discount?: string;
  status: 'active' | 'inactive' | 'maintenance';
  latency: string;
  accuracy: string;
  color: string;
  icon: string;
  usage: number;
  lastUsed?: Date;
  miners?: MinerConfig[];
  officialPricing?: {
    input: number;
    output: number;
    currency: string;
  };
  // HuggingFace 特有信息
  hfModelId?: string;
  hfDownloads?: number;
  hfLikes?: number;
  hfTags?: string[];
}

export interface ModelDetail {
  id: string;
  name: string;
  provider: string;
  category: 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video';
  capabilities: string[];
  description: string;
  descriptionEn: string;
  pricing: {
    official: {
      input: number;
      output: number;
      currency: string;
      unit: string;
      updatedAt: string;
      source: string;
    };
  };
  providers: ModelProvider[];
  stats?: {
    calls24h: number;
    avgLatency: number;
    successRate: number;
  };
}

export interface ModelProvider {
  id: string;
  type: 'official' | 'community';
  name: string;
  pricing: {
    price: number;
    currency: string;
    unit: string;
  };
  performance: {
    latency: number;
    availability: number;
    successRate: number;
  };
  reputation?: {
    score: number;
    reviews: number;
  };
  staking?: {
    amount: number;
    token: string;
  };
  discount?: string;
}

export interface Brand {
  id: string;
  name: string;
  name_zh?: string;
  description?: string;
  description_zh?: string;
  logo_url?: string;
  website_url?: string;
}

export interface Category {
  id: string;
  code: string;
  name: string;
  name_zh?: string;
  description?: string;
  description_zh?: string;
  icon?: string;
  color?: string;
}

/**
 * 获取所有AI模型列表 - 使用后端 API
 * 不再使用 mock 数据，所有数据来自后端数据库
 */
export async function fetchAIModels(params?: {
  page?: number;
  limit?: number;
  brand_id?: string;
  category?: string;
  search?: string;
  is_featured?: boolean;
}): Promise<AIModel[]> {
  try {
    // 调用后端模型市场 API
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.page) queryParams.append('page', params.page.toString());
    if (params?.limit) queryParams.append('page_size', params.limit.toString());
    if (params?.category) queryParams.append('category', params.category);
    if (params?.search) queryParams.append('search', params.search);

    const url = `${base}/api/v1/models?${queryParams.toString()}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch models from backend:', response.statusText);
      // 抛出错误，让调用方处理
      throw new Error(`Failed to fetch models: ${response.statusText}`);
    }

    const result = await response.json();
    const backendModels = result.data || [];

    // 转换后端模型数据为前端格式
    const models: AIModel[] = backendModels.map((model: any) => {
      const metadata = model.shared_config || {};
      const isOfficial = model.ownership === 'platform' || model.provider_type === 'official';

      return {
        id: model.id,
        name: model.display_name || model.name,
        description: model.description || '',
        provider: model.provider,
        type: 'online' as const,
        category: metadata.category || inferCategory(model.name),
        isOfficial: isOfficial,
        capabilities: metadata.capabilities || [],
        officialPrice: metadata.official_price || 'N/A',
        platformPrice: metadata.platform_price || 'N/A',
        priceRatio: '1.0',
        status: model.status === 'online' ? 'active' : 'inactive',
        latency: metadata.latency ? `${metadata.latency}ms` : '~100ms',
        accuracy: '98%',
        color: metadata.color || 'from-blue-500 to-purple-500',
        icon: metadata.icon || '🤖',
        usage: model.total_calls || 0,
        providerCount: {
          official: isOfficial ? 1 : 0,
          community: isOfficial ? 0 : 1,
          total: 1,
        },
        miners: [], // 矿工数据从单独的 API 获取
        // 后端特有信息
        ownership: model.ownership,
        visibility: model.visibility,
        contextWindow: model.context_window,
        pricePerToken: model.price_per_token,
      };
    });

    return models;
  } catch (error) {
    console.error('[AI Models] Error fetching models from backend:', error);
    // 抛出错误，让调用方处理
    throw error;
  }
}

/**
 * 获取模型官方价格（每1M tokens）
 * 从后端模型详情 API 获取真实定价数据
 */
export async function getOfficialPricing(modelId: string): Promise<{ input: number; output: number; currency: string } | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/api/v1/models/${encodeURIComponent(modelId)}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch model pricing:', response.statusText);
      return null;
    }

    const result = await response.json();
    const model = result.data;

    if (!model) {
      return null;
    }

    // 从 shared_config 中提取定价信息
    const sharedConfig = model.shared_config || {};
    const priceInput = sharedConfig.price_input || model.price_per_token || 0;
    const priceOutput = sharedConfig.price_output || model.price_per_token || 0;

    // 如果定价信息存在，返回（价格已经是每1M tokens）
    if (priceInput > 0 || priceOutput > 0) {
      return {
        input: priceInput,
        output: priceOutput,
        currency: 'AIT',
      };
    }

    return null;
  } catch (error) {
    console.error('[AI Models] Error fetching model pricing:', error);
    return null;
  }
}

/**
 * 获取支持特定模型的矿工列表
 * 从后端 miner v2 API 获取真实数据
 */
export async function fetchModelMiners(modelId: string): Promise<MinerConfig[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    // 调用后端矿工 API - 获取支持特定模型的矿工
    const url = `${base}/api/v1/models/${encodeURIComponent(modelId)}/miners`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch miners:', response.statusText);
      // 如果后端还没有这个 API，返回空数组
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[AI Models] Error fetching miners:', error);
    // 返回空数组，不显示 mock 数据
    return [];
  }
}

// 辅助函数：从模型 ID 推断分类
function inferCategory(modelId: string): 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video' {
  const id = modelId.toLowerCase();
  // 嵌入模型
  if (id.includes('embedding') || id.includes('embed')) return 'embedding';
  // 图像生成
  if (id.includes('dall') || id.includes('stable-diffusion') || id.includes('midjourney') || id.includes('flux') || id.includes('ideogram')) return 'image-gen';
  // 视频生成
  if (id.includes('runway') || id.includes('pika') || id.includes('luma') || id.includes('video') || id.includes('svd')) return 'video';
  // 图像理解
  if (id.includes('vision') || id.includes('vl') || id.includes('4o') || (id.includes('llama') && id.includes('90b'))) return 'image-understanding';
  // 语音/音频
  if (id.includes('whisper') || id.includes('tts') || id.includes('speech') || id.includes('audio')) return 'speech';
  // 默认为 LLM
  return 'llm';
}

/**
 * 获取单个模型详情
 */
export async function fetchModelDetail(modelId: string): Promise<ModelDetail | null> {
  try {
    // 使用网关 URL 而不是 Bifrost 直接
    const base = API_CONFIG.K8S_GATEWAY_URL || API_CONFIG.BASE_URL;
    const url = `${base}/api/v1/ai-models/${encodeURIComponent(modelId)}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch model detail:', response.statusText);
      // 返回 null，让调用方使用列表数据作为 fallback
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[AI Models] Error fetching model detail:', error);
    // 返回 null，让调用方使用列表数据作为 fallback
    return null;
  }
}

/**
 * 获取所有品牌列表
 */
export async function fetchBrands(): Promise<Brand[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/ai-models/meta/brands`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch brands:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[AI Models] Error fetching brands:', error);
    return [];
  }
}

/**
 * 获取所有分类列表
 */
export async function fetchCategories(): Promise<Category[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/ai-models/meta/categories`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to fetch categories:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[AI Models] Error fetching categories:', error);
    return [];
  }
}

/**
 * 用户模型偏好设置相关接口
 */

export interface UserModelPreference {
  id: string;
  user_id: string;
  model_id: string;
  preference_type: string;
  workspace_type?: string;
  last_used_at: string;
  use_count: number;
  model_name?: string;
  model_name_zh?: string;
  brand_name?: string;
  icon?: string;
  color?: string;
}

/**
 * 保存用户的模型偏好设置
 * 当用户选择模型后调用，将选择保存到数据库
 */
export async function saveModelPreference(params: {
  model_id: string;
  preference_type?: string;
  workspace_type?: string;
}): Promise<UserModelPreference | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/ai-models/preferences`;

    const response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify({
        model_id: params.model_id,
        preference_type: params.preference_type || 'default',
        workspace_type: params.workspace_type,
      }),
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to save model preference:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[AI Models] Error saving model preference:', error);
    return null;
  }
}

/**
 * 获取用户的模型偏好设置
 * 用于工作空间初始化时获取用户上次选择的模型
 */
export async function getModelPreference(params?: {
  preference_type?: string;
  workspace_type?: string;
}): Promise<UserModelPreference | null> {
  try {
    const base = API_CONFIG.BASE_URL;
    const queryParams = new URLSearchParams();

    if (params?.preference_type) queryParams.append('preference_type', params.preference_type);
    if (params?.workspace_type) queryParams.append('workspace_type', params.workspace_type);

    const url = `${base}/v2/ai-models/preferences${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to get model preference:', response.statusText);
      return null;
    }

    const result = await response.json();
    return result.data || null;
  } catch (error) {
    console.error('[AI Models] Error getting model preference:', error);
    return null;
  }
}

/**
 * 获取用户的模型使用历史
 */
export async function getModelPreferenceHistory(limit: number = 10): Promise<UserModelPreference[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/ai-models/preferences/history?limit=${limit}`;

    const response = await fetch(url, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[AI Models] Failed to get preference history:', response.statusText);
      return [];
    }

    const result = await response.json();
    return result.data || [];
  } catch (error) {
    console.error('[AI Models] Error getting preference history:', error);
    return [];
  }
}
