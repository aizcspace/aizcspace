import { apiClient } from '@/services/api-simple';

export interface Integration {
  id: string;
  name: string;
  description: string;
  category: string;
  status: 'configured' | 'active' | 'inactive' | 'error';
  type: string;
  config: Record<string, any>;
  usage: {
    calls: number;
    lastUsed: string | null;
  };
  createdAt: string;
  updatedAt: string;
}

export interface IntegrationUsage {
  integrationId: string;
  totalCalls: number;
  lastUsed: string | null;
  recentLogs: Array<{
    action: string;
    endpoint: string | null;
    statusCode: number | null;
    responseTimeMs: number | null;
    timestamp: string;
  }>;
}

// 获取集成列表
export async function listIntegrations(): Promise<Integration[]> {
  const response = await apiClient.get<any>('/v2/integrations');
  const integrations = response.data?.data || response.data || [];

  // 转换后端数据结构为前端期望的格式
  return integrations.map((item: any) => ({
    id: item.id,
    name: item.name,
    description: item.description || '',
    category: item.category || 'automation',
    status: item.status || 'inactive',
    type: item.integrationType || item.type || 'webhook',
    config: item.config || {},
    usage: {
      calls: item.usage?.calls || 0,
      lastUsed: item.lastSyncedAt || item.usage?.lastUsed || null
    },
    createdAt: item.createdAt || item.created_at || new Date().toISOString(),
    updatedAt: item.updatedAt || item.updated_at || new Date().toISOString()
  }));
}

// 获取集成详情
export async function getIntegrationById(id: string): Promise<Integration> {
  const response = await apiClient.get<any>(`/v2/integrations/${id}`);
  const item = response.data?.data || response.data;

  return {
    id: item.id,
    name: item.name,
    description: item.description || '',
    category: item.category || 'automation',
    status: item.status || 'inactive',
    type: item.integrationType || item.type || 'webhook',
    config: item.config || {},
    usage: {
      calls: item.usage?.calls || 0,
      lastUsed: item.lastSyncedAt || item.usage?.lastUsed || null
    },
    createdAt: item.createdAt || item.created_at || new Date().toISOString(),
    updatedAt: item.updatedAt || item.updated_at || new Date().toISOString()
  };
}

// 创建新集成
export async function createIntegration(integration: {
  name: string;
  description?: string;
  category: string;
  type: string;
  config?: Record<string, any>;
  status?: string;
}): Promise<Integration> {
  const data = await apiClient.post<any>('/v2/integrations', integration);
  return data;
}

// 更新集成配置
export async function updateIntegration(
  id: string,
  updates: Partial<{
    name: string;
    description: string;
    category: string;
    config: Record<string, any>;
    status: string;
  }>
): Promise<Integration> {
  const data = await apiClient.put<any>(`/v2/integrations/${id}`, updates);
  return data;
}

// 删除集成
export async function deleteIntegration(id: string): Promise<void> {
  await apiClient.delete(`/v2/integrations/${id}`);
}

// 测试集成连接
export async function testIntegration(id: string): Promise<{ success: boolean; message: string }> {
  const response = await apiClient.post<any>(`/v2/integrations/${id}/test`, {});
  return response.data?.data || response.data || { success: false, message: 'Test failed' };
}

// 获取使用统计
export async function getIntegrationUsage(id: string): Promise<IntegrationUsage> {
  const data = await apiClient.get<any>(`/v2/integrations/${id}/usage`);
  return data;
}

