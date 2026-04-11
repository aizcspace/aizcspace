import { apiClient } from './api';

export interface ProjectItem {
  id: string;
  name: string;
  description?: string | null;
  category?: string | null;
  status?: string | null;
  gitlab_project_id?: number | null;
  gitlab_repo_url?: string | null;
  default_branch?: string | null;
  updated_at?: string | null;
}

export async function listMyProjects(params?: { page?: number; limit?: number }) {
  const { data } = await apiClient.get<{ items: ProjectItem[]; page: number; limit: number; total: number }>(
    '/v2/projects',
    params as any
  );
  return data;
}

export async function createProject(body: {
  name: string;
  description?: string;
  gitlabProjectId?: string | number;
  gitlabRepoUrl?: string;
  defaultBranch?: string;
  gitlabRepoName?: string; // 新增：让后端用 PAT 创建仓库
  gitlabNamespaceId?: number | string;
}) {
  const { data } = await apiClient.post<ProjectItem>('/v2/projects', body);
  return data;
}

export async function getGitlabRepos(params?: { page?: number; per_page?: number }) {
  const { data } = await apiClient.get<any[]>('/v2/projects/gitlab/repos', params as any);
  return data;
}

export async function getGitlabBranches(projectId: string | number, params?: { page?: number; per_page?: number }) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/gitlab/repos/${projectId}/branches`, params as any);
  return data;
}

export async function listProjectMembers(projectId: string) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/${projectId}/members`);
  return data;
}

export async function addProjectMember(projectId: string, body: { keycloakId: string; role?: string }) {
  const { data } = await apiClient.post<any>(`/v2/projects/${projectId}/members`, body);
  return data;
}

export async function removeProjectMember(projectId: string, memberKeycloakId: string) {
  const { data } = await apiClient.delete<any>(`/v2/projects/${projectId}/members/${memberKeycloakId}`);
  return data;
}

export async function rotateProjectKeys(projectId: string, services?: string[]) {
  const headers: HeadersInit = { 'Idempotency-Key': crypto.randomUUID() } as any;
  const { data } = await apiClient.request<{ project_id: string; rotated: any[] }>({
    method: 'POST',
    url: `/v2/projects/${projectId}/keys/rotate`,
    data: services && services.length ? { services } : {},
    headers,
  });
  return data;
}

export async function listProjectKeys(projectId: string) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/${projectId}/keys`);
  return data;
}

export async function listGitlabMRs(projectId: string, params?: { state?: string; page?: number; per_page?: number }) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/${projectId}/gitlab/mrs`, params as any);
  return data;
}

export async function listGitlabPipelines(projectId: string, params?: { status?: string; page?: number; per_page?: number }) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/${projectId}/gitlab/pipelines`, params as any);
  return data;
}

export async function listGitlabNamespaces(params?: { page?: number; per_page?: number }) {
  const { data } = await apiClient.get<any[]>(`/v2/projects/gitlab/namespaces`, params as any);
  return data;
}

export async function adminSearchUsers(q: string, limit = 20) {
  const { data } = await apiClient.get<any[]>(`/v2/admin/users/search`, { q, limit } as any);
  return data;
}

export async function getProjectBalance(projectId: string) {
  const { data } = await apiClient.get<any>(`/v2/projects/${projectId}/balance`);
  return data;
}


