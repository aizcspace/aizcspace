import { apiClient } from './api';

export interface Project {
  id: string;
  name: string;
  description?: string;
  status: string;
  created_at?: string;
  updated_at?: string;
  gitlab_repo_url?: string;
  openhands_runtime_id?: string;
  openhands_runtime_url?: string;
}

export interface ProjectsListResponse {
  items: Project[];
  page?: number;
  limit?: number;
  total?: number;
}

/**
 * 获取工作台概览
 */
export async function getWorkspaceOverview() {
  const { data } = await apiClient.get<any>('/v2/workspace/overview');
  return data;
}

/**
 * 获取项目列表（支持分页）
 */
export async function listProjects(page: number = 1, limit: number = 20): Promise<ProjectsListResponse> {
  const { data } = await apiClient.get<ProjectsListResponse>('/v2/projects', {
    params: { page, limit },
  });
  return data;
}


