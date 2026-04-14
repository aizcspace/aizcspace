/**
 * Skill 市场 API 适配器
 *
 * 已迁移到统一市场 API (/api/v2/market/skill/*)
 * - listSkills → /api/v2/market/skill/items
 * - getSkillDetail → /api/v2/market/skill/items/:id
 * - createOrder → /api/v2/market/skill/orders
 * - confirmOrder → /api/v2/market/skill/orders/:id/confirm
 * - listOrders → /api/v2/market/skill/orders
 *
 * 保留旧端点 (/v2/market/products?type=skill) 作为 fallback
 */

// import type { components } from '@/types/api-gateway';

const base = import.meta.env.VITE_GATEWAY_BASE_URL || '';

// ===============================================
// 类型定义
// ===============================================

export interface Skill {
  id: string;
  name: string;
  provider: string;
  category: string[];
  tags: string[];
  brief: string;
  description?: string;
  logoUrl?: string;
  rating: number;
  downloadCount: number;
  status: 'pending' | 'approved' | 'published' | 'rejected';
  pricingType: 'free' | 'payg' | 'subscription' | 'one_time';
  pricingSummary?: string;
  runtime: 'python' | 'node' | 'bash';
  permissions: string[];
  version?: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface SkillDetail extends Skill {
  manifests?: SkillManifest[];
  latestManifest?: SkillManifest;
  plans?: PricingPlan[];
  reviewCount?: number;
}

export interface SkillManifest {
  id: number;
  skillCode: string;
  version: string;
  entryPoint: string;
  runtime: 'python' | 'node' | 'bash';
  dependencies: Record<string, string>;
  permissions: string[];
  configSchema?: any;
  isLatest: boolean;
  createdAt: string;
}

export interface PricingPlan {
  id: number;
  name: string;
  priceR2R: string;
  currency: string;
  period: 'monthly' | 'yearly' | 'one_time';
  quota?: {
    executions?: number;
    concurrent?: number;
  };
  features: string[];
  isTrial: boolean;
}

export interface SkillOrder {
  orderId: string;
  skillId: string;
  skillName: string;
  planId: number;
  planName: string;
  amountR2R: string;
  status: 'pending' | 'paid' | 'failed' | 'refunded' | 'cancelled';
  txHash?: string;
  paidAt?: string;
  createdAt: string;
}

export interface SkillExecution {
  id: number;
  skillCode: string;
  skillName: string;
  status: 'running' | 'completed' | 'failed';
  input: any;
  output?: any;
  error?: string;
  durationMs?: number;
  startedAt: string;
  completedAt?: string;
}

export interface SkillReview {
  id: number;
  userId: number;
  username: string;
  avatarUrl?: string;
  rating: number;
  comment: string;
  isVerifiedPurchase: boolean;
  createdAt: string;
}

export interface ListSkillsParams {
  status?: 'pending' | 'approved' | 'published' | 'rejected';
  category?: string;
  tags?: string[];
  search?: string;
  runtime?: 'python' | 'node' | 'bash';
  limit?: number;
  offset?: number;
  sortBy?: 'rating' | 'downloads' | 'created' | 'price';
  order?: 'asc' | 'desc';
}

// ===============================================
// 辅助函数
// ===============================================

function getAuthHeaders(): HeadersInit {
  const token = localStorage.getItem('token');
  return {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };
}

function mapProductToSkill(product: any): Skill {
  return {
    id: product.product_id,
    name: product.name,
    provider: product.provider_id?.toString() || 'unknown',
    category: product.category ? [product.category] : [],
    tags: product.tags || [],
    brief: product.brief || '',
    description: product.description,
    logoUrl: product.logo_url,
    rating: product.rating || 0,
    downloadCount: product.download_count || 0,
    status: product.status || 'pending',
    pricingType: product.pricing_type || 'free',
    runtime: product.metadata?.runtime || 'python',
    permissions: product.metadata?.permissions || [],
    version: product.metadata?.version,
    createdAt: product.created_at,
    updatedAt: product.updated_at,
  };
}

function mapProductToSkillDetail(product: any): SkillDetail {
  const skill = mapProductToSkill(product);

  return {
    ...skill,
    manifests: product.manifests?.map((m: any) => ({
      id: m.id,
      skillCode: m.skill_code,
      version: m.version,
      entryPoint: m.entry_point,
      runtime: m.runtime,
      dependencies: typeof m.dependencies === 'string' ? JSON.parse(m.dependencies) : m.dependencies,
      permissions: m.permissions || [],
      configSchema: typeof m.config_schema === 'string' ? JSON.parse(m.config_schema) : m.config_schema,
      isLatest: m.is_latest,
      createdAt: m.created_at,
    })),
    latestManifest: product.latest_manifest ? {
      id: product.latest_manifest.id,
      skillCode: product.latest_manifest.skill_code,
      version: product.latest_manifest.version,
      entryPoint: product.latest_manifest.entry_point,
      runtime: product.latest_manifest.runtime,
      dependencies: typeof product.latest_manifest.dependencies === 'string'
        ? JSON.parse(product.latest_manifest.dependencies)
        : product.latest_manifest.dependencies,
      permissions: product.latest_manifest.permissions || [],
      configSchema: typeof product.latest_manifest.config_schema === 'string'
        ? JSON.parse(product.latest_manifest.config_schema)
        : product.latest_manifest.config_schema,
      isLatest: product.latest_manifest.is_latest,
      createdAt: product.latest_manifest.created_at,
    } : undefined,
    plans: product.plans?.map((p: any) => ({
      id: p.id,
      name: p.name,
      priceR2R: p.price_r2r,
      currency: p.currency || 'R2R',
      period: p.period,
      quota: typeof p.quota === 'string' ? JSON.parse(p.quota) : p.quota,
      features: p.features || [],
      isTrial: p.is_trial || false,
    })),
    reviewCount: product.review_count || 0,
  };
}

// ===============================================
// API 函数
// ===============================================

/**
 * 列出 Skills
 */
export async function listSkills(_projectId: string, params: ListSkillsParams = {}): Promise<Skill[]> {
  const usp = new URLSearchParams();

  if (params.status) usp.set('status', params.status);
  if (params.category) usp.set('category', params.category);
  if (params.tags) usp.set('tags', params.tags.join(','));
  if (params.search) usp.set('search', params.search);
  if (params.limit) usp.set('limit', params.limit.toString());
  if (params.offset) usp.set('offset', params.offset.toString());
  if (params.sortBy) usp.set('sort', params.sortBy);
  if (params.order) usp.set('order', params.order);

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/skill/items?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: {
        ...getAuthHeaders(),
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      }
    });

    if (!res.ok) {
      throw new Error(`Failed to fetch skills: ${res.statusText}`);
    }

    const json = await res.json();

    // 适配新 API 响应格式
    const items = (json.data || []).map((item: any) => ({
      id: item.id || item.product_id,
      name: item.name,
      provider: item.provider || item.provider_id?.toString() || 'unknown',
      category: item.categories || (item.category ? [item.category] : []),
      tags: item.tags || [],
      brief: item.brief || item.description || '',
      description: item.description,
      logoUrl: item.logoUrl || item.logo_url,
      rating: item.rating || 0,
      downloadCount: item.downloadCount || item.download_count || 0,
      status: item.status || 'published',
      pricingType: item.pricingType || item.pricing_type || 'free',
      pricingSummary: item.pricingSummary || 'Free',
      runtime: item.runtime || item.metadata?.runtime || 'python',
      permissions: item.permissions || item.metadata?.permissions || [],
      version: item.version || item.metadata?.version,
      createdAt: item.createdAt || item.created_at,
      updatedAt: item.updatedAt || item.updated_at,
    }));

    return items;
  } catch (err) {
    console.warn('[Skill Market] Failed to load skills from new API, using fallback:', err);

    // Fallback to old API
    const oldUrl = `${base}/v2/market/products?type=skill&${usp.toString()}`;
    const res = await fetch(oldUrl, { headers: getAuthHeaders() });

    if (!res.ok) {
      throw new Error(`Failed to fetch skills from fallback API: ${res.statusText}`);
    }

    const json = await res.json();
    return json.products.map(mapProductToSkill);
  }
}

/**
 * 获取 Skill 详情
 */
export async function getSkillDetail(skillId: string): Promise<SkillDetail> {
  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/skill/items/${encodeURIComponent(skillId)}`;

  try {
    const res = await fetch(url, {
      headers: {
        ...getAuthHeaders(),
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      }
    });

    if (!res.ok) {
      throw new Error(`Failed to fetch skill detail: ${res.statusText}`);
    }

    const json = await res.json();
    const item = json.data;

    // 适配新 API 响应格式
    const skill: SkillDetail = {
      id: item.id || skillId,
      name: item.name,
      provider: item.provider || 'unknown',
      category: item.categories || [],
      tags: item.tags || [],
      brief: item.brief || '',
      description: item.description,
      logoUrl: item.logoUrl,
      rating: item.rating || 0,
      downloadCount: item.downloadCount || 0,
      status: item.status || 'published',
      pricingType: item.pricingType || 'free',
      pricingSummary: item.pricingSummary || 'Free',
      runtime: item.runtime || 'python',
      permissions: item.permissions || [],
      version: item.version,
      createdAt: item.createdAt,
      updatedAt: item.updatedAt,
      manifests: item.manifests?.map((m: any) => ({
        id: m.id,
        skillCode: m.skill_code || m.skillCode,
        version: m.version,
        entryPoint: m.entry_point || m.entryPoint,
        runtime: m.runtime,
        dependencies: typeof m.dependencies === 'string' ? JSON.parse(m.dependencies) : m.dependencies,
        permissions: m.permissions || [],
        configSchema: typeof m.config_schema === 'string' ? JSON.parse(m.config_schema) : m.configSchema,
        isLatest: m.is_latest || m.isLatest,
        createdAt: m.created_at || m.createdAt,
      })),
      latestManifest: item.latestManifest || item.latest_manifest,
      plans: (item.plans || []).map((p: any) => ({
        id: p.id,
        name: p.name,
        priceR2R: p.priceR2R || p.price_r2r || '0',
        currency: p.currency || 'R2R',
        period: p.period || 'one_time',
        quota: typeof p.quota === 'string' ? JSON.parse(p.quota) : p.quota,
        features: p.features || [],
        isTrial: p.isTrial || p.is_trial || false,
      })),
      reviewCount: item.reviewCount || item.review_count || 0,
    };

    return skill;
  } catch (err) {
    console.warn('[Skill Market] Failed to load skill detail from new API, using fallback:', err);

    // Fallback to old API
    const oldUrl = `${base}/v2/market/products/${skillId}?includeDetails=true`;
    const res = await fetch(oldUrl, { headers: getAuthHeaders() });

    if (!res.ok) {
      throw new Error(`Failed to fetch skill detail from fallback API: ${res.statusText}`);
    }

    const product = await res.json();
    return mapProductToSkillDetail(product);
  }
}

/**
 * 创建 Skill
 */
export async function createSkill(data: {
  name: string;
  category: string;
  tags: string[];
  brief: string;
  description: string;
  logoUrl?: string;
  pricingType: string;
  skillManifest: {
    skillCode: string;
    version: string;
    entryPoint: string;
    runtime: string;
    dependencies: Record<string, string>;
    permissions: string[];
    configSchema?: any;
  };
}): Promise<SkillDetail> {
  const url = `${base}/v2/market/products`;
  const res = await fetch(url, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({
      type: 'skill',
      ...data,
    }),
  });

  if (!res.ok) {
    throw new Error(`Failed to create skill: ${res.statusText}`);
  }

  const product = await res.json();
  return mapProductToSkillDetail(product);
}

/**
 * 更新 Skill
 */
export async function updateSkill(skillId: string, data: Partial<Skill>): Promise<SkillDetail> {
  const url = `${base}/v2/market/products/${skillId}`;
  const res = await fetch(url, {
    method: 'PUT',
    headers: getAuthHeaders(),
    body: JSON.stringify(data),
  });

  if (!res.ok) {
    throw new Error(`Failed to update skill: ${res.statusText}`);
  }

  const product = await res.json();
  return mapProductToSkillDetail(product);
}

/**
 * 创建订单
 */
export async function createOrder(skillId: string, planId: number, projectId?: number): Promise<SkillOrder> {
  const url = `${base}/v2/market/orders`;
  const res = await fetch(url, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({
      productId: skillId,
      planId,
      projectId,
    }),
  });

  if (!res.ok) {
    throw new Error(`Failed to create order: ${res.statusText}`);
  }

  const order = await res.json();
  return {
    orderId: order.order_id,
    skillId: order.product_id,
    skillName: order.product_name || '',
    planId: order.plan_id,
    planName: order.plan_name || '',
    amountR2R: order.amount_r2r,
    status: order.status,
    txHash: order.tx_hash,
    paidAt: order.paid_at,
    createdAt: order.created_at,
  };
}

/**
 * 确认支付
 */
export async function confirmPayment(orderId: string, txHash: string): Promise<any> {
  const url = `${base}/v2/market/orders/${orderId}/confirm`;
  const res = await fetch(url, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({ txHash }),
  });

  if (!res.ok) {
    throw new Error(`Failed to confirm payment: ${res.statusText}`);
  }

  return await res.json();
}

/**
 * 获取我的 Skills（已购买）
 */
export async function getMySkills(params: { limit?: number; offset?: number } = {}): Promise<Skill[]> {
  const usp = new URLSearchParams();
  usp.set('type', 'skill');
  if (params.limit) usp.set('limit', params.limit.toString());
  if (params.offset) usp.set('offset', params.offset.toString());

  const url = `${base}/api/v2/market/skill/my-items?${usp.toString()}`;
  const res = await fetch(url, {
    headers: {
      ...getAuthHeaders(),
      'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
    }
  });

  if (!res.ok) {
    throw new Error(`Failed to fetch my skills: ${res.statusText}`);
  }

  const json = await res.json();

  // 适配 API 响应格式
  const items = (json.data || []).map((item: any) => ({
    id: item.id || item.product_id,
    name: item.name,
    provider: item.provider || item.provider_id?.toString() || 'unknown',
    category: item.categories || (item.category ? [item.category] : []),
    tags: item.tags || [],
    brief: item.brief || item.description || '',
    description: item.description,
    logoUrl: item.logoUrl || item.logo_url,
    rating: item.rating || 0,
    downloadCount: item.downloadCount || item.download_count || 0,
    status: item.status || 'published',
    pricingType: item.pricingType || item.pricing_type || 'free',
    pricingSummary: item.pricingSummary || 'Free',
    runtime: item.runtime || item.metadata?.runtime || 'python',
    permissions: item.permissions || item.metadata?.permissions || [],
    version: item.version || item.metadata?.version,
    createdAt: item.createdAt || item.created_at,
    updatedAt: item.updatedAt || item.updated_at,
  }));

  return items;
}

/**
 * 获取订单列表
 */
export async function listOrders(params: { status?: string; limit?: number; offset?: number } = {}): Promise<SkillOrder[]> {
  const usp = new URLSearchParams();
  if (params.status) usp.set('status', params.status);
  if (params.limit) usp.set('limit', params.limit.toString());
  if (params.offset) usp.set('offset', params.offset.toString());

  const url = `${base}/v2/market/orders?${usp.toString()}`;
  const res = await fetch(url, { headers: getAuthHeaders() });

  if (!res.ok) {
    throw new Error(`Failed to fetch orders: ${res.statusText}`);
  }

  const orders = await res.json();
  return orders.map((o: any) => ({
    orderId: o.order_id,
    skillId: o.product_id,
    skillName: o.product_name || '',
    planId: o.plan_id,
    planName: o.plan_name || '',
    amountR2R: o.amount_r2r,
    status: o.status,
    txHash: o.tx_hash,
    paidAt: o.paid_at,
    createdAt: o.created_at,
  }));
}

/**
 * 执行 Skill
 */
export async function executeSkill(skillCode: string, params: any): Promise<SkillExecution> {
  const url = `${base}/v2/skills/execute`;
  const res = await fetch(url, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({ skillCode, params }),
  });

  if (!res.ok) {
    throw new Error(`Failed to execute skill: ${res.statusText}`);
  }

  return await res.json();
}

/**
 * 获取执行历史
 */
export async function listExecutions(params: { limit?: number; offset?: number } = {}): Promise<SkillExecution[]> {
  const usp = new URLSearchParams();
  if (params.limit) usp.set('limit', params.limit.toString());
  if (params.offset) usp.set('offset', params.offset.toString());

  const url = `${base}/v2/skills/executions?${usp.toString()}`;
  const res = await fetch(url, { headers: getAuthHeaders() });

  if (!res.ok) {
    throw new Error(`Failed to fetch executions: ${res.statusText}`);
  }

  return await res.json();
}

/**
 * 评分 Skill
 */
export async function rateSkill(skillId: string, rating: number, comment?: string): Promise<void> {
  const url = `${base}/v2/market/rating`;
  const res = await fetch(url, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({
      productId: skillId,
      rating,
      comment: comment || '',
    }),
  });

  if (!res.ok) {
    throw new Error(`Failed to rate skill: ${res.statusText}`);
  }
}

/**
 * 获取评论列表
 */
export async function listReviews(skillId: string, params: { limit?: number; offset?: number } = {}): Promise<SkillReview[]> {
  const usp = new URLSearchParams();
  if (params.limit) usp.set('limit', params.limit.toString());
  if (params.offset) usp.set('offset', params.offset.toString());

  const url = `${base}/v2/market/reviews/${skillId}?${usp.toString()}`;
  const res = await fetch(url, { headers: getAuthHeaders() });

  if (!res.ok) {
    throw new Error(`Failed to fetch reviews: ${res.statusText}`);
  }

  return await res.json();
}
