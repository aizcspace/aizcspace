import { apiClient } from './api';

export interface AizcWorkspace {
  project_id: string;
  status: 'inactive' | 'creating' | 'running' | 'stopped' | 'error' | string;
  url?: string | null;
  pvc_name?: string | null;
  updated_at?: string;
  ready?: boolean;
}

/**
 * 启动或确保存在 AIZC 工作区
 */
export async function startAizcWorkspace(projectId: string): Promise<AizcWorkspace> {
  const { data } = await apiClient.post<AizcWorkspace>(`/v2/projects/${projectId}/aizc/workspace`);
  return data;
}

/**
 * 获取指定项目的 AIZC 工作区信息
 */
export async function getAizcWorkspace(projectId: string): Promise<AizcWorkspace | null> {
  const { data } = await apiClient.get<AizcWorkspace | null>(`/v2/projects/${projectId}/aizc/workspace`);
  return data;
}


