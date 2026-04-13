import { apiClient } from './api';

export interface Agent {
  id: string;
  name: string;
  description?: string;
  type: 'chat' | 'code' | 'analysis' | 'automation';
  model?: string;
  status: 'online' | 'offline' | 'busy';
  capabilities: string[];
  last_active?: string;
  avatar?: string;
  color?: string;
  config?: Record<string, any>;
  project_id?: string;
  created_at?: string;
  updated_at?: string;
}

export interface CreateAgentRequest {
  name: string;
  description?: string;
  type: 'chat' | 'code' | 'analysis' | 'automation';
  model?: string;
  config?: Record<string, any>;
  project_id?: string;
  avatar?: string;
  color?: string;
}

export interface UpdateAgentRequest {
  name?: string;
  description?: string;
  type?: 'chat' | 'code' | 'analysis' | 'automation';
  model?: string;
  config?: Record<string, any>;
  status?: 'online' | 'offline' | 'busy';
  capabilities?: string[];
  avatar?: string;
  color?: string;
}

/**
 * 获取AI代理列表
 */
export async function listAgents(projectId?: string): Promise<Agent[]> {
  const params = projectId ? { project_id: projectId } : {};
  const { data } = await apiClient.get<{ agents: Agent[] }>('/v2/agents', params);
  return data.agents || [];
}

/**
 * 创建AI代理
 */
export async function createAgent(agent: CreateAgentRequest): Promise<Agent> {
  const { data } = await apiClient.post<{ agent: Agent }>('/v2/agents', agent);
  return data.agent;
}

/**
 * 获取AI代理详情
 */
export async function getAgent(id: string): Promise<Agent> {
  const { data } = await apiClient.get<{ agent: Agent }>(`/v2/agents/${id}`);
  return data.agent;
}

/**
 * 更新AI代理
 */
export async function updateAgent(id: string, updates: UpdateAgentRequest): Promise<Agent> {
  const { data } = await apiClient.put<{ agent: Agent }>(`/v2/agents/${id}`, updates);
  return data.agent;
}

/**
 * 删除AI代理
 */
export async function deleteAgent(id: string): Promise<void> {
  await apiClient.delete(`/v2/agents/${id}`);
}

/**
 * 更新AI代理状态
 */
export async function updateAgentStatus(id: string, status: 'online' | 'offline' | 'busy'): Promise<Agent> {
  const { data } = await apiClient.post<{ agent: Agent }>(`/v2/agents/${id}/status`, { status });
  return data.agent;
}


