/**
 * Projects API - Phase 1 MVP Implementation
 * Base URL: /api/v1/projects
 */

import { apiClient } from '@/services/api';
import { Project, ProjectBalance, StakingStatus } from '../types';

export async function fetchProjects(params?: { page?: number; limit?: number }) {
  const response = await apiClient.get('/projects', params);
  return response.data.items;
}

export async function fetchProject(projectId: string): Promise<Project> {
  const response = await apiClient.get(`/projects/${projectId}`);
  return response.data;
}

export async function createProject(data: Partial<Project>): Promise<Project> {
  const response = await apiClient.post('/projects', data);
  return response.data;
}

export async function updateProject(projectId: string, data: Partial<Project>): Promise<Project> {
  const response = await apiClient.put(`/projects/${projectId}`, data);
  return response.data;
}

export async function deleteProject(projectId: string): Promise<void> {
  await apiClient.delete(`/projects/${projectId}`);
}

export async function fetchProjectBalance(projectId: string): Promise<ProjectBalance> {
  const response = await apiClient.get(`/projects/${projectId}/balance`);
  return response.data;
}

export async function fetchStakingStatus(projectId: string): Promise<StakingStatus> {
  const response = await apiClient.get(`/projects/${projectId}/staking-status`);
  return response.data;
}
