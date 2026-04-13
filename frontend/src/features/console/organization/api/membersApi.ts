import { apiClient } from '@/services/api-simple';

export interface ProjectMember {
  id: string;
  userId: string;
  userName: string;
  email: string;
  role: 'owner' | 'admin' | 'contributor' | 'viewer';
  avatar?: string;
  joinedAt: string;
  lastActive: string;
  contributions: {
    commits: number;
    pullRequests: number;
    issues: number;
  };
}

export interface MyProject {
  id: string;
  name: string;
  description: string;
  status: string;
  isOwner: boolean;
  myRole: string;
  memberCount: number;
}

// 获取项目成员列表
export async function getProjectMembers(projectId: string): Promise<ProjectMember[]> {
  const response = await apiClient.get<any>(`/v2/projects/${projectId}/members`);
  return response.data?.data || [];
}

// 邀请成员
export async function inviteMember(projectId: string, data: {
  email: string;
  role: string;
  message?: string;
}) {
  const response = await apiClient.post<any>(`/v2/projects/${projectId}/members/invite`, data);
  return response.data;
}

// 更新成员角色
export async function updateMemberRole(projectId: string, memberId: string, role: string) {
  const response = await apiClient.put<any>(`/v2/projects/${projectId}/members/${memberId}`, { role });
  return response.data;
}

// 移除成员
export async function removeMember(projectId: string, memberId: string) {
  await apiClient.delete(`/v2/projects/${projectId}/members/${memberId}`);
}

// 获取我的项目列表（包括我参与的）
export async function getMyProjects(role?: 'owner' | 'member' | 'all'): Promise<MyProject[]> {
  const response = await apiClient.get<any>('/v2/projects/my-projects', {
    params: { role }
  });
  return response.data?.data || [];
}
