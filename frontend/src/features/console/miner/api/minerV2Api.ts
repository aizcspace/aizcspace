/**
 * 矿工中心 v2 API 客户端
 * 支持账号管理、VM管理、代理管理、订阅管理、收益管理等功能
 */

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api';
const API_V2_BASE = `${API_BASE_URL}/v2/miner`;

// ============================================
// 类型定义 - 账号管理
// ============================================

export interface MinerAccount {
  id: string;
  miner_id: string;
  provider: 'claude' | 'openai' | 'gemini' | 'doubao' | 'other';
  account_type: 'pro' | 'plus' | 'team' | 'enterprise';
  account_name: string;
  api_endpoint?: string;
  status: 'pending' | 'active' | 'error' | 'disabled' | 'rate_limited';
  is_verified: boolean;
  failed_tests: number;
  max_concurrency: number;
  last_test_at?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateAccountRequest {
  provider: 'claude' | 'openai' | 'gemini' | 'doubao' | 'other';
  account_type: 'pro' | 'plus' | 'team' | 'enterprise';
  account_name: string;
  api_key: string;
  api_endpoint?: string;
  max_concurrency?: number;
}

export interface UpdateAccountRequest {
  account_name?: string;
  api_key?: string;
  api_endpoint?: string;
  max_concurrency?: number;
  status?: 'active' | 'disabled';
}

export interface AccountHealthStatus {
  account_id: string;
  status: 'healthy' | 'degraded' | 'unhealthy';
  latency_ms: number;
  success_rate: number;
  last_check_at: string;
  error_message?: string;
}

// ============================================
// 类型定义 - VM管理
// ============================================

export interface MinerVM {
  id: string;
  miner_id: string;
  name: string;
  status: 'pending' | 'running' | 'stopped' | 'error' | 'scaling';
  model_name: string;
  model_type: 'llm' | 'embedding' | 'image' | 'audio';
  image: string;
  resources: {
    cpu: string;
    memory: string;
    gpu: number;
    gpu_type?: string;
  };
  replicas: number;
  port: number;
  endpoint?: string;
  health_check: {
    path: string;
    interval: number;
  };
  environment: Record<string, string>;
  created_at: string;
  updated_at: string;
  uptime_seconds?: number;
}

export interface CreateVMRequest {
  name: string;
  model_name: string;
  model_type: 'llm' | 'embedding' | 'image' | 'audio';
  image: string;
  resources: {
    cpu: string;
    memory: string;
    gpu?: number;
    gpu_type?: string;
  };
  replicas?: number;
  port?: number;
  environment?: Record<string, string>;
}

export interface VMMetrics {
  vm_id: string;
  timestamp: string;
  cpu_usage: number;
  memory_usage: number;
  gpu_usage?: number;
  gpu_memory_usage?: number;
  network_io: {
    rx_bytes: number;
    tx_bytes: number;
  };
  request_count: number;
  error_count: number;
  avg_latency_ms: number;
}

// ============================================
// 类型定义 - 代理管理
// ============================================

export interface MinerProxy {
  id: string;
  miner_id: string;
  ip_address: string;
  public_ip?: string;
  location?: {
    country: string;
    city: string;
    region: string;
  };
  status: 'active' | 'expired' | 'revoked';
  type: 'residential' | 'datacenter' | 'mobile';
  expires_at: string;
  created_at: string;
  usage_stats?: {
    total_requests: number;
    total_bytes: number;
    avg_latency: number;
  };
}

export interface CreateProxyRequest {
  type: 'residential' | 'datacenter' | 'mobile';
  location_preference?: {
    country?: string;
    city?: string;
  };
  duration_days: number;
}

// ============================================
// 类型定义 - 订阅管理 (Pod资源模型)
// ============================================

// Pod资源配置
export interface PodResources {
  cpu: number;           // CPU核数
  memory: number;        // 内存GB
  storage: number;       // 存储GB
  ip_count: number;      // 住宅IP数量
}

// 前端使用的 camelCase 版本
export interface PodResourcesInput {
  cpu: number;
  memory: number;
  storage: number;
  ipCount: number;
}

// 单价配置
export interface UnitPrices {
  cpu: number;           // $/核/月
  memory: number;        // $/GB/月
  storage: number;       // $/GB/月
  ip: number;            // $/IP/月
}

export interface MinerSubscription {
  id: string;
  miner_id: string;
  plan: 'basic' | 'pro' | 'enterprise' | 'custom';
  status: 'active' | 'cancelled' | 'expired' | 'suspended';
  auto_renew: boolean;
  start_date: string;
  end_date: string;
  price_monthly: number;
  // Pod资源配置
  resources: PodResources;
  // 资源使用情况
  usage: {
    cpu_used: number;        // 已用CPU
    memory_used: number;     // 已用内存GB
    storage_used: number;    // 已用存储GB
    ip_used: number;         // 已用IP数
  };
}

export interface SubscriptionPlan {
  id: string;
  name: string;
  description: string;
  price_monthly: number;
  price_yearly: number;
  // Pod资源配置
  resources: PodResources;
  // 是否为自定义配置
  is_custom?: boolean;
}

// ============================================
// 类型定义 - 收益管理
// ============================================

export interface MinerEarnings {
  total_earnings_ait: number;
  total_earnings_usd: number;
  pending_ait: number;
  locked_ait: number;
  available_ait: number;
  withdrawn_ait: number;
  today_earnings_ait: number;
  today_earnings_usd: number;
  last_updated: string;
}

export interface EarningRecord {
  id: string;
  miner_id: string;
  earning_type: 'gpu' | 'cliproxy' | 'edge_server';
  source_id: string;
  source_name: string;
  amount_usd: number;
  amount_ait: number;
  metric: string;
  metric_value: number;
  rate: number;
  status: 'pending' | 'settled' | 'withdrawn';
  earned_at: string;
  settled_at?: string;
}

export interface WithdrawRequest {
  amount_ait: number;
  wallet_address: string;
}

export interface WithdrawResponse {
  success: boolean;
  transaction_id: string;
  estimated_time: string;
  status: 'pending' | 'processing' | 'completed' | 'failed';
}

// ============================================
// 类型定义 - 网关统计
// ============================================

export interface GatewayUsage {
  total_requests: number;
  total_tokens: number;
  total_input_tokens: number;
  total_output_tokens: number;
  avg_latency_ms: number;
  success_rate: number;
  error_rate: number;
  by_model: {
    model_name: string;
    request_count: number;
    token_count: number;
    avg_latency: number;
  }[];
  by_time: {
    hour: string;
    request_count: number;
    token_count: number;
  }[];
}

export interface GatewayModel {
  model_id: string;
  model_name: string;
  provider: string;
  status: 'available' | 'unavailable' | 'deprecated';
  capabilities: string[];
  pricing: {
    input_price: number;
    output_price: number;
  };
  total_calls: number;
  avg_latency: number;
  success_rate: number;
}

// ============================================
// API函数 - 账号管理
// ============================================

/**
 * 获取账号列表
 */
export async function fetchAccounts(): Promise<MinerAccount[]> {
  const response = await fetch(`${API_V2_BASE}/accounts`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch accounts: ${response.statusText}`);
  }

  const result = await response.json();
  return result.accounts || [];
}

/**
 * 获取单个账号详情
 */
export async function fetchAccount(accountId: string): Promise<MinerAccount> {
  const response = await fetch(`${API_V2_BASE}/accounts/${accountId}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch account: ${response.statusText}`);
  }

  const result = await response.json();
  return result;
}

/**
 * 添加账号
 */
export async function createAccount(data: CreateAccountRequest): Promise<MinerAccount> {
  const response = await fetch(`${API_V2_BASE}/accounts`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to create account: ${response.statusText}`);
  }

  const result = await response.json();
  return result;
}

/**
 * 更新账号
 */
export async function updateAccount(accountId: string, data: UpdateAccountRequest): Promise<MinerAccount> {
  const response = await fetch(`${API_V2_BASE}/accounts/${accountId}`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to update account: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerAccount;
}

/**
 * 删除账号
 */
export async function deleteAccount(accountId: string): Promise<void> {
  const response = await fetch(`${API_V2_BASE}/accounts/${accountId}`, {
    method: 'DELETE',
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(`Failed to delete account: ${response.statusText}`);
  }
}

/**
 * 手动测试账号
 */
export async function testAccount(accountId: string): Promise<AccountHealthStatus> {
  const response = await fetch(`${API_V2_BASE}/accounts/${accountId}/test`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to test account: ${response.statusText}`);
  }

  const result = await response.json();
  return result.result;
}

/**
 * 获取账号健康状态
 */
export async function fetchAccountHealth(accountId: string): Promise<AccountHealthStatus> {
  const response = await fetch(`${API_V2_BASE}/accounts/${accountId}/health`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch account health: ${response.statusText}`);
  }

  const result = await response.json();
  return result;
}

// ============================================
// API函数 - VM管理
// ============================================

/**
 * 获取VM列表
 */
export async function fetchVMs(): Promise<MinerVM[]> {
  const response = await fetch(`${API_V2_BASE}/vms`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch VMs: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data || [];
}

/**
 * 创建VM
 */
export async function createVM(data: CreateVMRequest): Promise<MinerVM> {
  const response = await fetch(`${API_V2_BASE}/vms`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to create VM: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data;
}

/**
 * 获取VM详情
 */
export async function fetchVM(vmId: string): Promise<MinerVM> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch VM: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data;
}

/**
 * 启动VM
 */
export async function startVM(vmId: string): Promise<MinerVM> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}/start`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to start VM: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data;
}

/**
 * 停止VM
 */
export async function stopVM(vmId: string): Promise<MinerVM> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}/stop`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to stop VM: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data;
}

/**
 * 删除VM
 */
export async function deleteVM(vmId: string): Promise<void> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}`, {
    method: 'DELETE',
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(`Failed to delete VM: ${response.statusText}`);
  }
}

/**
 * 扩缩容VM
 */
export async function scaleVM(vmId: string, replicas: number): Promise<MinerVM> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}/scale`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ replicas }),
  });

  if (!response.ok) {
    throw new Error(`Failed to scale VM: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data;
}

/**
 * 获取VM监控指标
 */
export async function fetchVMMetrics(vmId: string, hours: number = 24): Promise<VMMetrics[]> {
  const response = await fetch(`${API_V2_BASE}/vms/${vmId}/metrics?hours=${hours}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch VM metrics: ${response.statusText}`);
  }

  const result = await response.json();
  return result.data || [];
}

// ============================================
// API函数 - 代理管理
// ============================================

/**
 * 获取代理列表
 */
export async function fetchProxies(): Promise<MinerProxy[]> {
  const response = await fetch(`${API_V2_BASE}/proxies`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch proxies: ${response.statusText}`);
  }

  const result = await response.json();
  return result.proxies || [];
}

/**
 * 申请代理
 */
export async function createProxy(data: CreateProxyRequest): Promise<MinerProxy> {
  const response = await fetch(`${API_V2_BASE}/proxies`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to create proxy: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerProxy;
}

/**
 * 释放代理
 */
export async function deleteProxy(proxyId: string): Promise<void> {
  const response = await fetch(`${API_V2_BASE}/proxies/${proxyId}`, {
    method: 'DELETE',
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(`Failed to delete proxy: ${response.statusText}`);
  }
}

// ============================================
// API函数 - 订阅管理
// ============================================

/**
 * 获取当前订阅
 */
export async function fetchSubscription(): Promise<MinerSubscription> {
  const response = await fetch(`${API_V2_BASE}/subscription`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch subscription: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerSubscription;
}

/**
 * 获取订阅套餐列表
 */
export async function fetchSubscriptionPlans(): Promise<SubscriptionPlan[]> {
  const response = await fetch(`${API_V2_BASE}/subscription/plans`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch subscription plans: ${response.statusText}`);
  }

  const result = await response.json();
  return result.plans || [];
}

/**
 * 开通/升级订阅 (支持Pod资源配置)
 */
export async function subscribe(
  planId: string,
  autoRenew: boolean = true,
  resources?: PodResourcesInput
): Promise<MinerSubscription> {
  const body: Record<string, unknown> = { plan_id: planId, auto_renew: autoRenew };
  if (resources) {
    body.resources = {
      cpu: resources.cpu,
      memory: resources.memory,
      storage: resources.storage,
      ip_count: resources.ipCount,
    };
  }

  const response = await fetch(`${API_V2_BASE}/subscription`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to subscribe: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerSubscription;
}

/**
 * 取消订阅
 */
export async function cancelSubscription(): Promise<void> {
  const response = await fetch(`${API_V2_BASE}/subscription/cancel`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to cancel subscription: ${response.statusText}`);
  }
}

// ============================================
// API函数 - 收益管理
// ============================================

interface RewardOverviewBackend {
  total_rewards: number;
  locked_rewards: number;
  available_rewards: number;
  pending_rewards: number;
}

interface RewardRecordBackend {
  id: string;
  miner_id: string;
  amount: number;
  type: string;
  status: string;
  model?: string;
  tokens_used?: number;
  platform_fee?: number;
  created_at: string;
}

function mapRewardOverviewToEarnings(data: RewardOverviewBackend): MinerEarnings {
  return {
    total_earnings_ait: data.total_rewards || 0,
    total_earnings_usd: 0,
    pending_ait: data.pending_rewards || 0,
    locked_ait: data.locked_rewards || 0,
    available_ait: data.available_rewards || 0,
    withdrawn_ait: 0,
    today_earnings_ait: 0,
    today_earnings_usd: 0,
    last_updated: new Date().toISOString(),
  };
}

function mapRewardRecordToEarningRecord(r: RewardRecordBackend): EarningRecord {
  const statusMap: Record<string, EarningRecord['status']> = {
    pending: 'pending',
    locked: 'settled',
    unlocked: 'settled',
    withdrawn: 'withdrawn',
  };
  return {
    id: r.id,
    miner_id: r.miner_id,
    earning_type: (['gpu', 'cliproxy', 'edge_server'].includes(r.type) ? r.type : 'gpu') as EarningRecord['earning_type'],
    source_id: r.id,
    source_name: r.model || r.type,
    amount_usd: 0,
    amount_ait: r.amount || 0,
    metric: (r.tokens_used || 0) > 0 ? 'tokens' : 'amount',
    metric_value: r.tokens_used || 0,
    rate: r.amount > 0 && (r.platform_fee || 0) >= 0 ? 1 - (r.platform_fee / r.amount) : 0.8,
    status: statusMap[r.status] || 'pending',
    earned_at: r.created_at,
  };
}

/**
 * 获取收益概览
 */
export async function fetchEarnings(): Promise<MinerEarnings> {
  const response = await fetch(`${API_V2_BASE}/rewards`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch earnings: ${response.statusText}`);
  }

  const result = await response.json();
  return mapRewardOverviewToEarnings(result as unknown as RewardOverviewBackend);
}

/**
 * 获取收益历史
 */
export async function fetchEarningsHistory(
  page: number = 1,
  pageSize: number = 20,
  startDate?: string,
  endDate?: string
): Promise<{ records: EarningRecord[]; total: number }> {
  const params = new URLSearchParams();
  params.append('page', String(page));
  params.append('pageSize', String(pageSize));
  if (startDate) params.append('startDate', startDate);
  if (endDate) params.append('endDate', endDate);

  const response = await fetch(`${API_V2_BASE}/rewards/history?${params}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch earnings history: ${response.statusText}`);
  }

  const result = await response.json();
  const history = (result.history || []) as RewardRecordBackend[];
  return {
    records: history.map(mapRewardRecordToEarningRecord),
    total: history.length,
  };
}

/**
 * 申请提现
 */
export async function withdrawEarnings(data: WithdrawRequest): Promise<WithdrawResponse> {
  const response = await fetch(`${API_V2_BASE}/rewards/withdraw`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to withdraw: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as WithdrawResponse;
}

// ============================================
// API函数 - 网关统计
// ============================================

interface BackendModelPricing {
  model_id: string;
  provider: string;
  input_price: number;
  output_price: number;
  miner_discount: number;
  status: string;
  is_default: boolean;
}

function mapBackendModelToGatewayModel(m: BackendModelPricing): GatewayModel {
  return {
    model_id: m.model_id,
    model_name: m.model_id,
    provider: m.provider,
    status: m.status === 'active' ? 'available' : 'unavailable',
    capabilities: ['chat', 'completion'],
    pricing: {
      input_price: m.input_price,
      output_price: m.output_price,
    },
    total_calls: 0,
    avg_latency: 0,
    success_rate: 0,
  };
}

/**
 * 获取网关使用量统计
 */
export async function fetchGatewayUsage(days: number = 7): Promise<GatewayUsage> {
  const response = await fetch(`${API_V2_BASE}/gateway/usage?days=${days}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch gateway usage: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as GatewayUsage;
}

/**
 * 获取网关模型列表 (对接后端的模型定价可用模型接口)
 */
export async function fetchGatewayModels(): Promise<GatewayModel[]> {
  const response = await fetch(`${API_V2_BASE}/model-pricing/available/models`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch gateway models: ${response.statusText}`);
  }

  const result = await response.json();
  const models = (result.models || []) as BackendModelPricing[];
  return models.map(mapBackendModelToGatewayModel);
}

// ============================================
// API函数 - POD管理 (新版VM管理)
// ============================================

import type {
  MinerPod,
  CreatePodRequest,
  PodStatusInfo,
  PodCostInfo,
} from '../types/pod';

/**
 * 获取POD列表
 */
export async function fetchPods(minerId: string): Promise<MinerPod[]> {
  const response = await fetch(`${API_V2_BASE}/${minerId}/pods`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch pods: ${response.statusText}`);
  }

  const result = await response.json();
  return (result.pods || []) as MinerPod[];
}

/**
 * 创建POD
 */
export async function createPod(minerId: string, data: CreatePodRequest): Promise<MinerPod> {
  const response = await fetch(`${API_V2_BASE}/${minerId}/pods`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to create pod: ${response.statusText}`);
  }

  const result = await response.json();
  return result.pod as MinerPod;
}

/**
 * 获取POD详情
 */
export async function fetchPod(podId: string): Promise<MinerPod> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch pod: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerPod;
}

/**
 * 获取POD状态
 */
export async function fetchPodStatus(podId: string): Promise<PodStatusInfo> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}/status`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch pod status: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as PodStatusInfo;
}

/**
 * 获取POD费用
 */
export async function fetchPodCost(podId: string): Promise<PodCostInfo> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}/cost`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch pod cost: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as PodCostInfo;
}

/**
 * 启动POD
 */
export async function startPod(podId: string): Promise<MinerPod> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}/start`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to start pod: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerPod;
}

/**
 * 停止POD
 */
export async function stopPod(podId: string): Promise<MinerPod> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}/stop`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to stop pod: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as MinerPod;
}

/**
 * 删除POD
 */
export async function deletePod(podId: string): Promise<void> {
  const response = await fetch(`${API_V2_BASE}/pods/${podId}`, {
    method: 'DELETE',
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(`Failed to delete pod: ${response.statusText}`);
  }
}

/**
 * 获取POD日志
 */
export async function fetchPodLogs(
  podId: string,
  tailLines: number = 100
): Promise<string[]> {
  const response = await fetch(
    `${API_V2_BASE}/pods/${podId}/logs?tail_lines=${tailLines}`,
    {
      method: 'GET',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to fetch pod logs: ${response.statusText}`);
  }

  const result = await response.json();
  return (result.logs || []) as string[];
}

// ============================================
// API函数 - 入口检查
// ============================================

import type {
  EntryStatusResponse,
  CheckEntryResponse,
  CheckEntryRequest,
  CreateOnboardingResponse,
  SubscribeResponse,
} from '../types/entry';

/**
 * 获取入口状态
 */
export async function fetchEntryStatus(): Promise<EntryStatusResponse> {
  const response = await fetch(`${API_V2_BASE}/entry-status`, {
    method: 'GET',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch entry status: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as EntryStatusResponse;
}

/**
 * 检查入口权限
 */
export async function checkEntry(
  data: CheckEntryRequest
): Promise<CheckEntryResponse> {
  const response = await fetch(`${API_V2_BASE}/check-entry`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    throw new Error(`Failed to check entry: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as CheckEntryResponse;
}

/**
 * 注册矿工
 */
export async function createOnboarding(
  mode: 'arm' | 'k8s'
): Promise<CreateOnboardingResponse> {
  const response = await fetch(`${API_V2_BASE}/onboarding`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ mode }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to create onboarding: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as CreateOnboardingResponse;
}

/**
 * 订阅套餐
 */
export async function subscribePlan(
  planId: string,
  billingCycle: 'monthly' | 'yearly',
  walletAddress: string
): Promise<SubscribeResponse> {
  const response = await fetch(`${API_V2_BASE}/subscribe`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      plan_id: planId,
      billing_cycle: billingCycle,
      wallet_address: walletAddress,
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || `Failed to subscribe: ${response.statusText}`);
  }

  const result = await response.json();
  return result as unknown as SubscribeResponse;
}
