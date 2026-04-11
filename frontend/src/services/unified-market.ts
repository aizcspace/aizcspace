/**
 * 统一市场API适配器
 *
 * 提供MCP/Skill/API/Workflow市场的统一接口
 */

import { apiClient } from './api';

export type MarketType = 'mcp' | 'skill' | 'api' | 'workflow';

export interface MarketItem {
  id: string;
  type: MarketType;
  name: string;
  provider: string;
  brief: string;
  description?: string;
  rating: number;
  downloadCount: number;
  category?: string;
  tags?: string[];
  pricingSummary: string;
  logoUrl?: string;
  createdAt?: string;
  updatedAt?: string;
  // 类型特定字段
  transport?: string; // MCP
  protocolVersion?: string; // MCP
  serverUrl?: string; // MCP
  runtime?: string; // Skill
  permissions?: string[]; // Skill
  graph?: any; // Workflow
}

export interface PricingPlan {
  id: number;
  name: string;
  priceR2R: string;
  currency: string;
  period?: 'monthly' | 'yearly' | 'one_time';
  quota?: {
    calls?: number;
    executions?: number;
    qps?: number;
    concurrent?: number;
  };
  features?: string[];
}

export interface MarketItemDetail extends MarketItem {
  plans: PricingPlan[];
  manifests?: any[]; // Skill
}

export interface MarketOrder {
  orderId: string;
  itemId: string;
  itemName: string;
  planId: number;
  planName: string;
  amountR2R: string;
  status: 'created' | 'awaiting_payment' | 'paid' | 'active' | 'expired' | 'canceled' | 'refunded';
  txHash?: string;
  paidAt?: string;
  createdAt: string;
}

export interface ListItemsParams {
  search?: string;
  category?: string;
  tags?: string[];
  status?: string;
  limit?: number;
  offset?: number;
}

/**
 * 列出市场项目
 */
export async function listMarketItems(
  type: MarketType,
  params: ListItemsParams = {}
): Promise<MarketItem[]> {
  const queryParams: any = { ...params };
  if (params.tags) {
    queryParams.tags = params.tags.join(',');
  }

  const data = await apiClient.get(`/v2/market/${type}/items`, queryParams);
  return data.data || [];
}

/**
 * 获取市场项目详情
 */
export async function getMarketItemDetail(
  type: MarketType,
  id: string
): Promise<MarketItemDetail> {
  const { data } = await apiClient.get(`/v2/market/${type}/items/${id}`);
  return data.data;
}

/**
 * 创建订单
 */
export async function createMarketOrder(
  type: MarketType,
  itemId: string,
  planId: number,
  projectId?: string
): Promise<{ orderId: string; payPayload: any }> {
  const { data } = await apiClient.post(`/v2/market/${type}/orders`, {
    itemId,
    planId,
    projectId
  });
  return data.data;
}

/**
 * 确认订单支付
 */
export async function confirmMarketOrder(
  type: MarketType,
  orderId: string,
  txHash: string
): Promise<{ status: string }> {
  const { data } = await apiClient.post(`/v2/market/${type}/orders/${orderId}/confirm`, {
    txHash
  });
  return data.data;
}

/**
 * 获取我的订单列表
 */
export async function listMarketOrders(
  type: MarketType,
  params: { status?: string; limit?: number; offset?: number } = {}
): Promise<MarketOrder[]> {
  const data = await apiClient.get(`/v2/market/${type}/orders`, params);
  return data.data || [];
}

/**
 * 获取AIZC配置
 */
export async function getAizcConfig(projectId: string): Promise<any> {
  const { data } = await apiClient.get(`/v2/projects/${projectId}/aizc/config`);
  return data.data;
}

/**
 * 保存AIZC配置
 */
export async function saveAizcConfig(projectId: string, config: any): Promise<void> {
  await apiClient.post(`/v2/projects/${projectId}/aizc/config`, config);
}

/**
 * 重启AIZC工作空间
 */
export async function restartAizcWorkspace(projectId: string): Promise<void> {
  await apiClient.post(`/v2/projects/${projectId}/aizc/restart`);
}

/**
 * 安装MCP服务器到AIZC
 */
export async function installMcpToAizc(
  projectId: string,
  serverId: string,
  credentialId: number
): Promise<void> {
  await apiClient.post(`/v2/projects/${projectId}/aizc/install-mcp`, {
    serverId,
    credentialId
  });
}

/**
 * 卸载MCP服务器
 */
export async function uninstallMcpFromAizc(
  projectId: string,
  serverId: string
): Promise<void> {
  await apiClient.post(`/v2/projects/${projectId}/aizc/uninstall-mcp`, {
    serverId
  });
}

/**
 * 获取AIZC已安装项目
 */
export async function getAizcInstalledItems(projectId: string): Promise<{
  mcp: Array<{ serverId: string; serverName: string; status: string; installedAt: string }>;
  skills: Array<{ skillId: string; skillName: string; installedAt: string }>;
}> {
  const { data } = await apiClient.get(`/v2/projects/${projectId}/aizc/installed-items`);
  return data.data;
}

// 兼容旧API的适配函数

/**
 * MCP市场 - 兼容旧接口
 */
export const mcpMarket = {
  listServers: (projectId: string, params?: ListItemsParams) =>
    listMarketItems('mcp', params),
  getServerDetail: (projectId: string, id: string) =>
    getMarketItemDetail('mcp', id),
  createOrder: (params: { projectId: string; serverId: string; planId: string }) =>
    createMarketOrder('mcp', params.serverId, parseInt(params.planId), params.projectId),
  confirmOrder: (orderId: string, txHash: string) =>
    confirmMarketOrder('mcp', orderId, txHash),
  listOrders: (projectId: string) =>
    listMarketOrders('mcp')
};

/**
 * Skill市场 - 兼容旧接口
 */
export const skillMarket = {
  listSkills: (projectId: string, params?: any) =>
    listMarketItems('skill', params),
  getSkillDetail: (skillId: string) =>
    getMarketItemDetail('skill', skillId),
  createOrder: (skillId: string, planId: number, projectId?: number) =>
    createMarketOrder('skill', skillId, planId, projectId?.toString()),
  confirmPayment: (orderId: string, txHash: string) =>
    confirmMarketOrder('skill', orderId, txHash),
  listOrders: (params?: any) =>
    listMarketOrders('skill', params)
};

/**
 * Workflow市场 - 兼容旧接口
 */
export const workflowMarket = {
  listReleases: (params?: any) =>
    listMarketItems('workflow', params),
  installRelease: async (releaseId: string) => {
    // TODO: 实现workflow安装逻辑
    console.warn('Workflow install not yet implemented');
  }
};

// ==================== API 市场专用接口 ====================

export interface ApiKey {
  keyId: number;
  itemId: string;
  apiName: string;
  vendor: string;
  planName: string;
  quota: {
    calls?: number;
    qps?: number;
    unit?: string;
  };
  apiKey: string; // 脱敏显示
  usageThisMonth: number;
  quotaLimit: number;
  status: 'active' | 'revoked' | 'expired';
  expiresAt?: string;
  createdAt: string;
}

export interface ApiUsage {
  date: string;
  itemId: string;
  apiName: string;
  callCount: number;
  successCount: number;
  avgLatency: number;
}

export interface ApiBilling {
  month: string;
  items: Array<{
    itemId: string;
    apiName: string;
    planName: string;
    period: 'monthly' | 'yearly' | 'one_time';
    totalCalls: number;
    quota: any;
    cost: number;
    currency: string;
  }>;
  totalCost: number;
  currency: string;
}

export interface ApiEndpoint {
  id: number;
  itemId: string;
  method: string;
  path: string;
  description: string;
  parameters: Array<{
    name: string;
    type: string;
    required: boolean;
    description: string;
  }>;
  requestExample: any;
  responseExample: any;
  rateLimit: string;
}

/**
 * 获取我的 API Keys
 */
export async function listApiKeys(): Promise<ApiKey[]> {
  const { data } = await apiClient.get('/v2/market/api/keys');
  return data.data || [];
}

/**
 * 创建 API Key（购买后自动调用）
 */
export async function createApiKey(orderId: string): Promise<{
  keyId: number;
  apiKey: string;
  expiresAt?: string;
}> {
  const { data } = await apiClient.post('/v2/market/api/keys', { orderId });
  return data.data;
}

/**
 * 撤销 API Key
 */
export async function revokeApiKey(keyId: number): Promise<void> {
  await apiClient.delete(`/v2/market/api/keys/${keyId}`);
}

/**
 * 获取 API 使用统计
 */
export async function getApiUsage(params: {
  itemId?: string;
  startDate?: string;
  endDate?: string;
}): Promise<ApiUsage[]> {
  const data = await apiClient.get('/v2/market/api/usage', params);
  return data.data || [];
}

/**
 * 获取 API 计费详情
 */
export async function getApiBilling(month?: string): Promise<ApiBilling> {
  const { data } = await apiClient.get('/v2/market/api/billing', {
    params: month ? { month } : {}
  });
  return data.data;
}

/**
 * 获取 API 端点文档
 */
export async function getApiEndpoints(itemId: string): Promise<ApiEndpoint[]> {
  const { data } = await apiClient.get(`/v2/market/api/items/${itemId}/endpoints`);
  return data.data || [];
}

/**
 * API 市场 - 完整接口
 */
export const apiMarket = {
  // 基础市场功能
  listApis: (params?: ListItemsParams) =>
    listMarketItems('api', params),
  getApiDetail: (apiId: string) =>
    getMarketItemDetail('api', apiId),
  createOrder: (apiId: string, planId: number, projectId?: string) =>
    createMarketOrder('api', apiId, planId, projectId),
  confirmOrder: (orderId: string, txHash: string) =>
    confirmMarketOrder('api', orderId, txHash),
  listOrders: (params?: any) =>
    listMarketOrders('api', params),

  // API Key 管理
  listKeys: listApiKeys,
  createKey: createApiKey,
  revokeKey: revokeApiKey,

  // 使用统计和计费
  getUsage: getApiUsage,
  getBilling: getApiBilling,
  getEndpoints: getApiEndpoints
};
