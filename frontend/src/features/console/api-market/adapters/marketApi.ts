const API_BASE_LOCAL = (import.meta as any).env?.VITE_API_BASE || '';

// ================================================================
// Type Definitions
// ================================================================

export type ApiProduct = {
  id: string;
  name: string;
  provider: string;
  category: string[];
  tags: string[];
  brief: string;
  rating: number;
  sold: number; // mapped from download_count
  pricingSummary: string;
  updatedAt: string;
  isOfficial: boolean;
};

export type ApiPlan = {
  id: string;
  name: 'Free'|'PayAsYouGo'|'Monthly'|'Yearly';
  priceR2R: number;
  currency: 'R2R';
  period?: 'month'|'year';
  quota: { calls?: number; tokens?: number; qps?: number; concurrency?: number };
  overage?: { enabled: boolean; priceR2RPerUnit: number; unit: '1kCalls'|'1kTokens' };
  trial?: { enabled: boolean; dailyFreeCalls: number };
  features: string[];
};

export type ApiDoc = { lang: 'zh'|'en'; markdown: string };

export type ApiProductDetail = ApiProduct & {
  description: string;
  plans: ApiPlan[];
  docs: ApiDoc[];
  changelog: { version: string; date: string; notes: string[] }[];
  sla: { availability: string; compensation?: string; limits: string[] };
};

export type MarketOrder = {
  id: string;
  orderId: string;
  productId: string;
  productName: string;
  planId: string;
  planName: string;
  amountR2R: number;
  status: 'pending'|'paid'|'failed'|'refunded'|'cancelled';
  createdAt: string;
  paidAt?: string;
  txHash?: string;
  payPayload?: {
    to: string;
    valueWei: string;
  };
};

export type MarketKey = {
  id: string;
  productId: string;
  productName: string;
  maskedKey: string; // key_prefix from backend
  status: 'active'|'disabled'|'expired'|'revoked';
  createdAt: string;
  lastUsedAt?: string;
};

export type UsagePoint = { date: string; calls: number; tokens?: number };

export type ListProductsParams = {
  search?: string;
  categories?: string[];
  tags?: string[];
  sort?: 'rating'|'sold'|'updated';
  page?: number;
  limit?: number;
};

// ================================================================
// Helper Functions
// ================================================================

/**
 * Get authentication headers
 */
function getAuthHeaders(): HeadersInit {
  const token = localStorage.getItem('access_token') || sessionStorage.getItem('access_token');
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  return headers;
}

/**
 * Map backend product to frontend format
 */
function mapProductToFrontend(product: any): ApiProduct {
  return {
    id: product.product_id,
    name: product.name,
    provider: product.provider_id?.toString() || 'unknown',
    category: product.category ? [product.category] : [],
    tags: product.tags || [],
    brief: product.brief || '',
    rating: product.rating || 0,
    sold: product.download_count || 0,
    pricingSummary: product.pricing_type === 'free' ? 'Free' : `From R2R ${product.metadata?.starting_price || '0'}`,
    updatedAt: product.updated_at || product.created_at,
    isOfficial: product.metadata?.isOfficial === true,
  };
}

/**
 * Map backend plan to frontend format
 */
function mapPlanToFrontend(plan: any): ApiPlan {
  const periodMap: Record<string, 'month'|'year'> = {
    'monthly': 'month',
    'yearly': 'year'
  };

  const nameMap: Record<string, 'Free'|'PayAsYouGo'|'Monthly'|'Yearly'> = {
    'free': 'Free',
    'payg': 'PayAsYouGo',
    'monthly': 'Monthly',
    'yearly': 'Yearly'
  };

  return {
    id: plan.id.toString(),
    name: nameMap[plan.period] || 'PayAsYouGo',
    priceR2R: parseFloat(plan.price_r2r) || 0,
    currency: 'R2R',
    period: periodMap[plan.period],
    quota: typeof plan.quota === 'object' ? plan.quota : {},
    features: plan.features || [],
  };
}

/**
 * Map backend order to frontend format
 */
function mapOrderToFrontend(order: any): MarketOrder {
  return {
    id: order.order_id,
    orderId: order.order_id,
    productId: order.product_id?.toString() || order.product_name,
    productName: order.product_name,
    planId: order.plan_id?.toString() || '',
    planName: order.plan_name || '',
    amountR2R: parseFloat(order.amount_r2r) || 0,
    status: order.status,
    createdAt: order.created_at,
    paidAt: order.paid_at,
    txHash: order.tx_hash,
    payPayload: order.pay_payload || order.payPayload,
  };
}

/**
 * Map backend key to frontend format
 */
function mapKeyToFrontend(key: any): MarketKey {
  return {
    id: key.key_id,
    productId: key.product_id?.toString() || '',
    productName: key.product_name,
    maskedKey: key.key_prefix,
    status: key.status,
    createdAt: key.created_at,
    lastUsedAt: key.last_used_at,
  };
}

// ================================================================
// API Functions
// ================================================================

/**
 * List products
 */
export async function listProducts(_projectId: string, params: ListProductsParams = {}): Promise<ApiProduct[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams();

  // Add type parameter to filter for API products
  usp.set('type', 'api');
  usp.set('status', 'published');

  if (params.search) usp.set('search', params.search);
  if (params.categories && params.categories.length) usp.set('category', params.categories[0]); // Backend supports single category
  if (params.tags && params.tags.length) usp.set('tags', params.tags.join(','));

  // Map sort parameters
  if (params.sort === 'rating') usp.set('sortBy', 'rating');
  else if (params.sort === 'sold') usp.set('sortBy', 'downloads');
  else if (params.sort === 'updated') usp.set('sortBy', 'created');

  if (typeof params.limit === 'number') usp.set('limit', String(params.limit));
  if (typeof params.page === 'number' && typeof params.limit === 'number') {
    usp.set('offset', String(params.page * params.limit));
  }

  const url = `${base}/v2/market/products?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch products:', errorText);
      throw new Error(errorText);
    }

    const json = await res.json();

    // Backend returns { products: [], total: number, limit: number, offset: number }
    if (json.products && Array.isArray(json.products)) {
      return json.products.map(mapProductToFrontend);
    }

    throw new Error('Invalid response format');
  } catch (error) {
    console.error('Error fetching products:', error);
    throw error;
  }
}

/**
 * Get product detail
 */
export async function getProductDetail(_projectId: string, id: string): Promise<ApiProductDetail> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/products/${encodeURIComponent(id)}?includeDetails=true`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch product detail:', errorText);
      throw new Error(errorText);
    }

    const product = await res.json();

    // Map basic product info
    const mapped = mapProductToFrontend(product);

    // Map plans
    const plans = product.plans ? product.plans.map(mapPlanToFrontend) : [];

    // Build docs from description
    const docs: ApiDoc[] = [
      { lang: 'zh', markdown: product.description || product.brief || '' }
    ];

    // Parse metadata for additional info
    const metadata = typeof product.metadata === 'object' ? product.metadata : {};

    return {
      ...mapped,
      description: product.description || product.brief || '',
      plans,
      docs,
      changelog: metadata.changelog || [],
      sla: metadata.sla || { availability: '99%', limits: [] },
    };
  } catch (error) {
    console.error('Error fetching product detail:', error);
    throw error;
  }
}

/**
 * List orders
 */
export async function listOrders(_projectId: string): Promise<MarketOrder[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/orders`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch orders:', errorText);
      throw new Error(errorText);
    }

    const orders = await res.json();

    if (Array.isArray(orders)) {
      return orders.map(mapOrderToFrontend);
    }

    throw new Error('Invalid response format');
  } catch (error) {
    console.error('Error fetching orders:', error);
    throw error;
  }
}

/**
 * Create order
 */
export async function createOrder(projectId: string, productId: string, planId: string): Promise<MarketOrder> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/orders`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({
        productId,
        planId: parseInt(planId),
        projectId: projectId ? parseInt(projectId) : undefined,
      }),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to create order:', errorText);
      throw new Error(errorText);
    }

    const order = await res.json();
    return mapOrderToFrontend(order);
  } catch (error) {
    console.error('Error creating order:', error);
    throw error;
  }
}

/**
 * Confirm payment
 */
export async function confirmPayment(orderId: string, txHash: string): Promise<any> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/orders/${encodeURIComponent(orderId)}/confirm`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ txHash }),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to confirm payment:', errorText);
      throw new Error(errorText);
    }

    return await res.json();
  } catch (error) {
    console.error('Error confirming payment:', error);
    throw error;
  }
}

/**
 * List keys
 */
export async function listKeys(projectId: string): Promise<MarketKey[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams();
  if (projectId) usp.set('projectId', projectId);
  const url = `${base}/v2/market/keys?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch keys:', errorText);
      throw new Error(errorText);
    }

    const keys = await res.json();

    if (Array.isArray(keys)) {
      return keys.map(mapKeyToFrontend);
    }

    throw new Error('Invalid response format');
  } catch (error) {
    console.error('Error fetching keys:', error);
    throw error;
  }
}

/**
 * Rotate key
 */
export async function rotateKey(keyId: string): Promise<MarketKey & { key: string }> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/keys/${encodeURIComponent(keyId)}/rotate`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to rotate key:', errorText);
      throw new Error(errorText);
    }

    const newKey = await res.json();
    return {
      ...mapKeyToFrontend(newKey),
      key: newKey.key, // Full key only returned once
    };
  } catch (error) {
    console.error('Error rotating key:', error);
    throw error;
  }
}

/**
 * Disable key
 */
export async function disableKey(keyId: string): Promise<boolean> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/keys/${encodeURIComponent(keyId)}/disable`;

  try {
    const res = await fetch(url, {
      method: 'PUT',
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to disable key:', errorText);
      throw new Error(errorText);
    }

    const result = await res.json();
    return result.success === true;
  } catch (error) {
    console.error('Error disabling key:', error);
    throw error;
  }
}

/**
 * Get usage statistics
 */
export async function getUsage(_projectId: string, productId?: string, startDate?: string, endDate?: string): Promise<UsagePoint[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams();
  if (productId) usp.set('productId', productId);
  if (startDate) usp.set('startDate', startDate);
  if (endDate) usp.set('endDate', endDate);
  const url = `${base}/v2/market/usage?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch usage:', errorText);
      throw new Error(errorText);
    }

    const usage = await res.json();

    if (Array.isArray(usage)) {
      return usage.map((u: any) => ({
        date: u.usage_date,
        calls: u.call_count || 0,
        tokens: u.token_count || undefined,
      }));
    }

    throw new Error('Invalid response format');
  } catch (error) {
    console.error('Error fetching usage:', error);
    throw error;
  }
}

/**
 * Rate product
 */
export async function rateProduct(productId: string, rating: number, comment?: string): Promise<any> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/rating`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({
        productId,
        rating,
        comment: comment || '',
      }),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to rate product:', errorText);
      throw new Error(errorText);
    }

    return await res.json();
  } catch (error) {
    console.error('Error rating product:', error);
    throw error;
  }
}

/**
 * Get product reviews
 */
export async function getReviews(productId: string, limit = 20, offset = 0): Promise<any[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams();
  usp.set('limit', String(limit));
  usp.set('offset', String(offset));
  const url = `${base}/v2/market/reviews/${encodeURIComponent(productId)}?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to fetch reviews:', errorText);
      throw new Error(errorText);
    }

    return await res.json();
  } catch (error) {
    console.error('Error fetching reviews:', error);
    throw error;
  }
}

/**
 * Confirm order payment
 */
export async function confirmOrder(orderId: string, txHash: string): Promise<any> {
  return confirmPayment(orderId, txHash);
}

/**
 * Create trial access
 */
export async function createTrial(projectId: string, productId: string): Promise<{ apiKey: string; expiredAt: string }> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/trial`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({
        projectId,
        productId,
      }),
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error('Failed to create trial:', errorText);
      throw new Error(errorText);
    }

    const result = await res.json();
    return {
      apiKey: result.api_key || result.apiKey,
      expiredAt: result.expired_at || result.expiredAt,
    };
  } catch (error) {
    console.error('Error creating trial:', error);
    throw error;
  }
}

/**
 * MyApi type for subscribed APIs
 */
export type MyApi = {
  id: string;
  name: string;
  provider: string;
  category: string;
  subscriptionDate: string;
  plan: string;
  status: 'active' | 'suspended';
  monthlyQuota: number;
  usedQuota: number;
  apiKey: string;
  lastUsed: string;
};

/**
 * Get user's subscribed APIs
 */
export async function listMySubscriptions(projectId: string): Promise<MyApi[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/v2/market/subscriptions?projectId=${projectId}`;

  try {
    const res = await fetch(url, {
      method: 'GET',
      headers: getAuthHeaders(),
    });

    if (!res.ok) {
      console.warn('Failed to fetch subscriptions, returning empty array');
      return []; // Fallback to empty array if API fails
    }

    const data = await res.json();
    return (data.subscriptions || []).map(mapSubscriptionToMyApi);
  } catch (error) {
    console.error('Error fetching subscriptions:', error);
    return []; // Fallback to empty array on error
  }
}

/**
 * Map backend subscription to frontend MyApi format
 */
function mapSubscriptionToMyApi(sub: any): MyApi {
  return {
    id: sub.subscription_id || sub.id,
    name: sub.product_name || sub.name,
    provider: sub.provider_name || sub.provider || 'Unknown',
    category: sub.category || 'api',
    subscriptionDate: sub.created_at || sub.subscriptionDate,
    plan: sub.plan_name || sub.plan || 'Free',
    status: sub.status === 'active' ? 'active' : 'suspended',
    monthlyQuota: sub.quota_limit || 10000,
    usedQuota: sub.quota_used || 0,
    apiKey: sub.api_key || sub.apiKey || '••••••••',
    lastUsed: sub.last_used_at || sub.lastUsed || sub.created_at,
  };
}
