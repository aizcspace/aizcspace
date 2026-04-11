/**
 * Workflows API - Phase 1 MVP Implementation
 * Base URL: /api/v1/workflows
 */

import { apiClient } from '@/services/api';
import {
  Workflow,
  WorkflowRun,
  NodeTypeCategory,
  CreateWorkflowRequest,
  UpdateWorkflowRequest,
  ExecuteWorkflowRequest,
  GenerateWorkflowRequest,
  ValidateWorkflowRequest,
  WorkflowLog,
  WorkflowFilter
} from '../types';

// 分页响应类型
interface PaginatedResponse<T> {
  items: T[];
  page: number;
  limit: number;
  total: number;
}

// 工作流管理
export async function fetchWorkflows(filter?: WorkflowFilter): Promise<{
  items: Workflow[];
  page: number;
  limit: number;
  total: number;
}> {
  const response = await apiClient.get<PaginatedResponse<Workflow>>('/workflows', filter);
  return response.data;
}

export async function fetchWorkflow(workflowId: string): Promise<Workflow> {
  const response = await apiClient.get<Workflow>(`/workflows/${workflowId}`);
  return response.data;
}

export async function createWorkflow(data: CreateWorkflowRequest): Promise<Workflow> {
  const response = await apiClient.post<Workflow>('/workflows', data);
  return response.data;
}

export async function updateWorkflow(
  workflowId: string,
  data: UpdateWorkflowRequest
): Promise<Workflow> {
  const response = await apiClient.put<Workflow>(`/workflows/${workflowId}`, data);
  return response.data;
}

export async function deleteWorkflow(workflowId: string): Promise<void> {
  await apiClient.delete<void>(`/workflows/${workflowId}`);
}

// 工作流执行
export async function executeWorkflow(
  workflowId: string,
  data: ExecuteWorkflowRequest
): Promise<{ runId: string; status: string; startedAt: string }> {
  const response = await apiClient.post<{ runId: string; status: string; startedAt: string }>(`/workflows/${workflowId}/execute`, data);
  return response.data;
}

export async function fetchWorkflowRuns(workflowId: string): Promise<{
  items: WorkflowRun[];
  page: number;
  limit: number;
  total: number;
}> {
  const response = await apiClient.get<PaginatedResponse<WorkflowRun>>(`/workflows/${workflowId}/runs`);
  return response.data;
}

export async function fetchRun(runId: string): Promise<WorkflowRun> {
  const response = await apiClient.get<WorkflowRun>(`/runs/${runId}`);
  return response.data;
}

export async function cancelRun(runId: string, reason?: string): Promise<void> {
  await apiClient.post<void>(`/runs/${runId}/cancel`, { reason });
}

export async function fetchRunLogs(
  runId: string,
  options?: { nodeId?: string; level?: string; limit?: number }
): Promise<WorkflowLog[]> {
  const response = await apiClient.get<WorkflowLog[]>(`/runs/${runId}/logs`, options);
  return response.data;
}

// AI 生成和验证
export async function generateWorkflow(data: GenerateWorkflowRequest): Promise<{
  workflow: Workflow;
}> {
  const response = await apiClient.post<{ workflow: Workflow }>('/workflows/generate', data);
  return response.data;
}

export async function validateWorkflow(
  data: ValidateWorkflowRequest
): Promise<{ valid: boolean; message: string }> {
  const response = await apiClient.post<{ valid: boolean; message: string }>('/workflows/validate', data);
  return response.data;
}

// 节点类型
export async function fetchNodeTypes(): Promise<NodeTypeCategory[]> {
  const response = await apiClient.get<NodeTypeCategory[]>('/nodes/types');
  return response.data;
}

export async function fetchNodeTypeSchema(nodeType: string): Promise<Record<string, unknown>> {
  const response = await apiClient.get<Record<string, unknown>>(`/nodes/${nodeType}/schema`);
  return response.data;
}

// 流式执行 (WebSocket 或 SSE)
export function streamRunLogs(
  runId: string,
  onMessage: (log: WorkflowLog) => void,
  onError?: (error: Error) => void
): () => void {
  // @ts-ignore - Vite env
  const baseURL = import.meta.env.VITE_API_URL || 'http://localhost:8085/api/v1';
  const eventSource = new EventSource(
    `${baseURL}/runs/${runId}/stream`
  );

  eventSource.onmessage = (event) => {
    try {
      const log = JSON.parse(event.data);
      onMessage(log);
    } catch (error) {
      console.error('Failed to parse log:', error);
    }
  };

  eventSource.onerror = (error) => {
    console.error('EventSource error:', error);
    onError?.(new Error('Stream connection failed'));
    eventSource.close();
  };

  // 返回清理函数
  return () => {
    eventSource.close();
  };
}
