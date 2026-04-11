import { apiClient } from '@/services/api';
import type { Job, Talent, JobApplication, TalentContact, JobFilters, TalentFilters } from '../types';

// Backend is ready - using real API
const USE_MOCK_DATA = false;

// Talent API endpoints - using /api/v1/talent/* (real backend routes)
const TALENT_API_BASE = '/api/v1/talent';

// 职位相关API
export async function getJobs(filters?: JobFilters): Promise<Job[]> {
  const response = await apiClient.get(`${TALENT_API_BASE}/projects`, { params: filters });
  return response.data?.data || [];
}

export async function getJobById(id: string): Promise<Job> {
  const response = await apiClient.get(`${TALENT_API_BASE}/projects/${id}`);
  return response.data?.data;
}

export async function createJob(jobData: Partial<Job>): Promise<{ id: string }> {
  const response = await apiClient.post(`${TALENT_API_BASE}/projects`, jobData);
  return response.data?.data;
}

export async function updateJob(id: string, jobData: Partial<Job>): Promise<Job> {
  const response = await apiClient.put(`${TALENT_API_BASE}/projects/${id}`, jobData);
  return response.data?.data;
}

export async function deleteJob(id: string): Promise<void> {
  await apiClient.delete(`${TALENT_API_BASE}/projects/${id}`);
}

// 人才相关API
export async function getTalents(filters?: TalentFilters): Promise<Talent[]> {
  const response = await apiClient.get(`${TALENT_API_BASE}/resumes`, { params: filters });
  return response.data?.data || [];
}

export async function getTalentById(id: string): Promise<Talent> {
  const response = await apiClient.get(`${TALENT_API_BASE}/resumes/${id}`);
  return response.data?.data;
}

export async function updateTalentProfile(id: string, profileData: Partial<Talent>): Promise<Talent> {
  const response = await apiClient.put(`${TALENT_API_BASE}/resumes/${id}`, profileData);
  return response.data?.data;
}

// 申请相关API
export async function applyToJob(jobId: string, applicationData: Partial<JobApplication>): Promise<JobApplication> {
  const response = await apiClient.post(`${TALENT_API_BASE}/matches`, {
    jobId,
    ...applicationData
  });
  return response.data?.data;
}

export async function getMyApplications(): Promise<JobApplication[]> {
  const response = await apiClient.get(`${TALENT_API_BASE}/matches`);
  return response.data?.data || [];
}

export async function updateApplicationStatus(applicationId: string, status: string): Promise<JobApplication> {
  const response = await apiClient.post(`${TALENT_API_BASE}/matches/${applicationId}/accept`, { status });
  return response.data?.data;
}

// 联系相关API
export async function contactTalent(talentId: string, message: string): Promise<TalentContact> {
  const response = await apiClient.post(`${TALENT_API_BASE}/contacts`, {
    talentId,
    message
  });
  return response.data?.data;
}

export async function getMyContacts(): Promise<TalentContact[]> {
  const response = await apiClient.get(`${TALENT_API_BASE}/contacts`);
  return response.data?.data || [];
}

export interface TalentMarketStats {
  activeTalents: number;
  openJobs: number;
  successRate: number;
}

// 统计数据API
export async function getMarketStats(): Promise<TalentMarketStats> {
  const response = await apiClient.get(`${TALENT_API_BASE}/payments/stats`);
  return response.data?.data || { activeTalents: 0, openJobs: 0, successRate: 0 };
}

// 收藏职位API
export async function saveJob(jobId: string): Promise<void> {
  await apiClient.post(`${TALENT_API_BASE}/projects/${jobId}/save`);
}

export async function unsaveJob(jobId: string): Promise<void> {
  await apiClient.delete(`${TALENT_API_BASE}/projects/${jobId}/save`);
}

export async function getSavedJobs(): Promise<Job[]> {
  const response = await apiClient.get(`${TALENT_API_BASE}/projects/saved`);
  return response.data?.data || [];
}
