export type CronSchedule = {
  id?: string;
  name?: string;
  cron?: string;
  enabled?: boolean;
};

export type Webhook = {
  id?: string;
  workflowId?: string;
  name?: string;
  eventKeyExpression?: string;
  authType?: string;
  auth?: Record<string, any>;
};

export type WorkflowGraph = {
  nodes: any[];
  edges: any[];
};

export type WorkflowRelease = {
  id: string;
  workflowId: string;
  version?: number | string;
  status?: 'pending_review' | 'published' | 'rejected' | 'archived' | string;
  title?: string;
  titleEn?: string;
  description?: string;
  descriptionEn?: string;
  tags?: string[];
  category?: string;
  priceAIZC?: number;
  visibility?: 'public' | 'private' | 'system' | string;
  graph?: WorkflowGraph;
  createdAt?: string;
  updatedAt?: string;
  author?: any;
};

// 标准化字段名称
function normalizeWorkflowFields(data: any): any {
  return {
    ...data,
    workflowId: data.workflowId || data.workflow_id,
    updatedAt: data.updatedAt || data.updated_at,
    createdAt: data.createdAt || data.created_at,
  };
}
// ...existing code...
// Stub 类型和方法，防止 TS 报错
// 类型定义已由 interface 提供，无需重复 type
// 获取工作流运行列表
export async function listWorkflowRuns(params?: {
  page?: number;
  per_page?: number;
  status?: string;
  workflowIds?: string[];
}): Promise<{ rows: WorkflowRun[]; pagination: any }> {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.get<any>('/v2/workflows/runs', params);
  const normalized = data?.data || data;
  return {
    rows: Array.isArray(normalized?.rows) ? normalized.rows : [],
    pagination: normalized?.pagination || {}
  };
}

// 获取工作流运行统计
export async function getWorkflowRunsStats() {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.get<any>('/v2/workflows/runs/stats');
  return data?.data || {
    total: 0,
    running: 0,
    completed: 0,
    failed: 0,
    pending: 0,
    recentRuns: []
  };
}
export async function setWorkflowRuns() {}
export async function setDocuments() {}
// 注意：listDocuments 已移至 knowledge.ts

// ===== Cron Schedule Management =====

export interface CronScheduleDetail extends CronSchedule {
  id: string;
  workflowId: string;
  createdAt?: string;
  updatedAt?: string;
  lastRunAt?: string;
  nextRunAt?: string;
  runCount?: number;
  createdBy?: string;
}

export interface ListCronSchedulesParams {
  workflowId?: string;
  page?: number;
  limit?: number;
}

export async function listCronSchedules(params?: ListCronSchedulesParams): Promise<CronScheduleDetail[]> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.get<any>('/v2/workflows/schedules', params as Record<string, unknown>);
    return normalizeApiResponse<CronScheduleDetail>(data);
  } catch (error: any) {
    handleApiError(error, 'listCronSchedules');
  }
}

export async function createCronSchedule(workflowId: string, schedule: CronSchedule): Promise<CronScheduleDetail> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/${encodeURIComponent(workflowId)}/schedules`, schedule);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'createCronSchedule');
  }
}

export async function updateCronSchedule(scheduleId: string, schedule: Partial<CronSchedule>): Promise<CronScheduleDetail> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.put<any>(`/v2/workflows/schedules/${encodeURIComponent(scheduleId)}`, schedule);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'updateCronSchedule');
  }
}

export async function deleteCronSchedule(scheduleId: string): Promise<void> {
  const { apiClient } = await import('./api-simple');
  try {
    await apiClient.delete<any>(`/v2/workflows/schedules/${encodeURIComponent(scheduleId)}`);
  } catch (error: any) {
    handleApiError(error, 'deleteCronSchedule');
  }
}

export async function toggleCronSchedule(scheduleId: string, enabled: boolean): Promise<CronScheduleDetail> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.patch<any>(`/v2/workflows/schedules/${encodeURIComponent(scheduleId)}`, { enabled });
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'toggleCronSchedule');
  }
}
export async function triggerWorkflow(request: TriggerWorkflowRequest): Promise<WorkflowRun> {
  const { apiClient } = await import('./api-simple');
  // 将header信息合并到请求中
  const requestData = {
      workflowName: request.workflowName,
      input: request.input,
    additionalMetadata: {
      ...request.additionalMetadata,
      workbench: (request as any).workbench || (request as any).context?.workbench || '',
      triggerSource: (request as any).triggerSource || (request as any).context?.triggerSource || 'ui',
      },
    priority: request.priority,
  };
  const data = await apiClient.post<any>('/v2/workflows/runs/trigger', requestData);
  return data?.data || data;
}
// ===== Webhook Management =====

export interface WebhookDetail extends Webhook {
  id: string;
  workflowId: string;
  url?: string;
  secret?: string;
  events?: string[];
  enabled?: boolean;
  createdAt?: string;
  updatedAt?: string;
  lastTriggeredAt?: string;
  triggerCount?: number;
  createdBy?: string;
}

export interface ListWebhooksParams {
  workflowId?: string;
  page?: number;
  limit?: number;
}

export interface WebhookTestResult {
  success: boolean;
  statusCode?: number;
  response?: string;
  error?: string;
  latency?: number;
}

export async function listWebhooks(params?: ListWebhooksParams): Promise<WebhookDetail[]> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.get<any>('/v2/workflows/webhooks', params as Record<string, unknown>);
    return normalizeApiResponse<WebhookDetail>(data);
  } catch (error: any) {
    handleApiError(error, 'listWebhooks');
  }
}

export async function createWebhook(workflowId: string, webhook: Webhook): Promise<WebhookDetail> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/${encodeURIComponent(workflowId)}/webhooks`, webhook);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'createWebhook');
  }
}

export async function updateWebhook(webhookId: string, webhook: Partial<Webhook>): Promise<WebhookDetail> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.put<any>(`/v2/workflows/webhooks/${encodeURIComponent(webhookId)}`, webhook);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'updateWebhook');
  }
}

export async function deleteWebhook(webhookId: string): Promise<void> {
  const { apiClient } = await import('./api-simple');
  try {
    await apiClient.delete<any>(`/v2/workflows/webhooks/${encodeURIComponent(webhookId)}`);
  } catch (error: any) {
    handleApiError(error, 'deleteWebhook');
  }
}

export async function testWebhook(webhookId: string): Promise<WebhookTestResult> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/webhooks/${encodeURIComponent(webhookId)}/test`, {});
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'testWebhook');
  }
}

export async function regenerateWebhookSecret(webhookId: string): Promise<{ secret: string }> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/webhooks/${encodeURIComponent(webhookId)}/regenerate-secret`, {});
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'regenerateWebhookSecret');
  }
}

// ===== Event Trigger Management =====

export interface EventTrigger {
  id: string;
  workflowId: string;
  name: string;
  key: string;
  description?: string;
  enabled: boolean;
  inputMapping?: Record<string, string>;
  createdAt?: string;
  updatedAt?: string;
  triggerCount?: number;
  lastTriggeredAt?: string;
}

export interface CreateEventTriggerRequest {
  name: string;
  key: string;
  description?: string;
  inputMapping?: Record<string, string>;
}

export interface ListEventTriggersParams {
  workflowId?: string;
  page?: number;
  limit?: number;
}

export async function listEventTriggers(params?: ListEventTriggersParams): Promise<EventTrigger[]> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.get<any>('/v2/workflows/events', params as any);
    return normalizeApiResponse<EventTrigger>(data);
  } catch (error: any) {
    handleApiError(error, 'listEventTriggers');
  }
}

export async function createEventTrigger(workflowId: string, trigger: CreateEventTriggerRequest): Promise<EventTrigger> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/${encodeURIComponent(workflowId)}/events`, trigger);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'createEventTrigger');
  }
}

export async function updateEventTrigger(triggerId: string, trigger: Partial<CreateEventTriggerRequest>): Promise<EventTrigger> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.put<any>(`/v2/workflows/events/${encodeURIComponent(triggerId)}`, trigger);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'updateEventTrigger');
  }
}

export async function deleteEventTrigger(triggerId: string): Promise<void> {
  const { apiClient } = await import('./api-simple');
  try {
    await apiClient.delete<any>(`/v2/workflows/events/${encodeURIComponent(triggerId)}`);
  } catch (error: any) {
    handleApiError(error, 'deleteEventTrigger');
  }
}

export async function toggleEventTrigger(triggerId: string, enabled: boolean): Promise<EventTrigger> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.patch<any>(`/v2/workflows/events/${encodeURIComponent(triggerId)}`, { enabled });
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'toggleEventTrigger');
  }
}

export async function sendEvent(key: string, eventData: CreateEventRequest): Promise<{ eventId: string; workflowRunId?: string }> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/events/${encodeURIComponent(key)}/send`, eventData);
    return data?.data || data;
  } catch (error: any) {
    handleApiError(error, 'sendEvent');
  }
}

// ===== Releases (Publish / Market / Install) =====
// 标准化API响应数据结构
function normalizeApiResponse<T>(data: any): T[] {
  return data?.items || data?.data?.items || data?.data || (Array.isArray(data) ? data : []);
}

// 统一错误处理
class WorkflowApiError extends Error {
  constructor(
    message: string,
    public code?: string,
    public statusCode?: number,
    public details?: any
  ) {
    super(message);
    this.name = 'WorkflowApiError';
  }
}

function handleApiError(error: any, context: string): never {
  const errorMsg = error?.response?.data?.message || error?.message || '未知错误';
  const statusCode = error?.response?.status;
  const errorCode = error?.response?.data?.code || error?.code;

  console.error(`[workflows.ts] ${context}:`, {
    message: errorMsg,
    statusCode,
    errorCode,
    details: error?.response?.data,
    stack: error?.stack
  });

  throw new WorkflowApiError(errorMsg, errorCode, statusCode, error?.response?.data);
}

export async function listWorkflowReleases(params?: {
  page?: number;
  limit?: number;
  status?: string;
  category?: string;
  search?: string;
}): Promise<WorkflowRelease[]> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.get<any>('/v2/workflows/releases', params);
    return normalizeApiResponse<WorkflowRelease>(data);
  } catch (e1: any) {
    try {
      const data = await apiClient.get<any>('/v2/admin/workflows/releases', params);
      return normalizeApiResponse<WorkflowRelease>(data);
    } catch (e2: any) {
      handleApiError(e2, 'listWorkflowReleases');
    }
  }
}

export async function createWorkflowRelease(workflowId: string, payload?: Record<string, any>) {
  const { apiClient } = await import('./api-simple');
  // 用户侧发布
  try {
    const data = await apiClient.post<any>(`/v2/workflows/${encodeURIComponent(workflowId)}/release`, payload || {});
    return data?.data || data;
  } catch (e1) {
    // fallback：admin侧发布
    const data = await apiClient.post<any>('/v2/admin/workflows/releases', {
      workflowId,
      ...(payload || {}),
    });
    return data?.data || data;
  }
}

export async function installWorkflowRelease(releaseId: string): Promise<{ workflowId: string; workflow_id?: string; id?: string }> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.post<any>(`/v2/workflows/releases/${encodeURIComponent(releaseId)}/install`, {});
    const result = data?.data || data;
    return {
      workflowId: result?.workflowId || result?.workflow_id || result?.id || '',
      workflow_id: result?.workflow_id,
      id: result?.id
    };
  } catch (e1: any) {
    try {
      const data = await apiClient.post<any>(`/v2/workflows/releases/${encodeURIComponent(releaseId)}/clone`, {});
      const result = data?.data || data;
      return {
        workflowId: result?.workflowId || result?.workflow_id || result?.id || '',
        workflow_id: result?.workflow_id,
        id: result?.id
      };
    } catch (e2: any) {
      handleApiError(e2, `installWorkflowRelease(${releaseId})`);
    }
  }
}

export async function getWorkflowRun(runId: string): Promise<WorkflowRunDetails> {
  const { apiClient } = await import('./api-simple');
  // 优先走用户侧接口；如果没有再尝试 admin 接口（不同环境可能只暴露其中一个）
  try {
    const data = await apiClient.get<any>(`/v2/workflows/runs/${encodeURIComponent(runId)}`);
    return (data?.data || data) as WorkflowRunDetails;
  } catch (e1: any) {
    try {
      const data = await apiClient.get<any>(`/v2/admin/workflows/runs/${encodeURIComponent(runId)}`);
      return (data?.data || data) as WorkflowRunDetails;
    } catch (e2) {
      // 最低可用：返回 run 基本信息，避免 UI 直接崩溃
      return {
        run: { id: runId, workflowId: '', status: 'QUEUED' },
        tasks: [],
        taskEvents: [],
        shape: [],
        workflowConfig: {},
      };
    }
  }
}
export async function getWorkflowRunTaskEvents(runId: string): Promise<{ rows: any[] }> {
  const { apiClient } = await import('./api-simple');
  try {
    const data = await apiClient.get<any>(`/v2/workflows/runs/${encodeURIComponent(runId)}/events`);
    const rows = data?.data?.rows || data?.rows || data?.data || data || [];
    return { rows: Array.isArray(rows) ? rows : [] };
  } catch (e1: any) {
    // fallback：有些环境只提供 admin logs
    try {
      const data = await apiClient.get<any>(`/v2/admin/workflows/runs/${encodeURIComponent(runId)}/logs`);
      const rows = data?.data?.rows || data?.rows || data?.data || data || [];
      return { rows: Array.isArray(rows) ? rows : [] };
    } catch {
      return { rows: [] };
    }
  }
}

export interface WorkflowRun {
  id: string;
  workflowId: string;
  status: 'QUEUED' | 'RUNNING' | 'COMPLETED' | 'CANCELLED' | 'FAILED';
  displayName?: string;
  workflowName?: string;
  input?: Record<string, any>;
  output?: Record<string, any>;
  startedAt?: string;
  finishedAt?: string;
  createdAt?: string;
  tenantId?: string;
}

export interface WorkflowRunDetails {
  run: WorkflowRun;
  tasks?: any[];
  taskEvents?: any[];
  shape?: any[];
  workflowConfig?: any;
}

export interface TriggerWorkflowRequest {
  workflowName: string;
  input: Record<string, any>;
  additionalMetadata?: Record<string, any>;
  priority?: number;
}

export interface CreateEventRequest {
  key: string;
  data: Record<string, any>;
  additionalMetadata?: Record<string, any>;
  priority?: number;
  scope?: string;
}

// ===== AI Workflow Assistant (DSL + Tests) =====

export interface AiWorkflowDsl {
  nodes: any[];
  edges: any[];
  test_cases?: any[];
  [key: string]: any;
}

export interface AiWorkflowResponse {
  data: AiWorkflowDsl;
  usage?: Record<string, any>;
  model?: string;
}

export async function aiDraftWorkflow(payload: {
  message: string;
  current_graph?: WorkflowGraph;
  capabilities?: any[];
  templates?: any[];
  project_id?: string;
}) {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.post<any>('/v2/ai/workflows/draft', {
    ...payload,
  });
  return (data?.data || data) as AiWorkflowDsl;
}

export async function aiRefineWorkflow(payload: {
  message: string;
  current_graph: WorkflowGraph;
  current_dsl?: any;
  capabilities?: any[];
  templates?: any[];
  project_id?: string;
}) {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.post<any>('/v2/ai/workflows/refine', {
    ...payload,
  });
  return (data?.data || data) as AiWorkflowDsl;
}

export async function aiFixWorkflow(payload: {
  message: string;
  current_dsl?: any;
  current_graph?: WorkflowGraph;
  error_log: string;
  recent_runs_summary?: any[];
  project_id?: string;
}) {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.post<any>('/v2/ai/workflows/fix', {
    ...payload,
  });
  return (data?.data || data) as AiWorkflowDsl;
}

export async function aiGenerateWorkflowTests(payload: {
  current_dsl: any;
  project_id?: string;
}) {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.post<any>('/v2/ai/workflows/generate-tests', {
    ...payload,
  });
  return (data?.data || data) as AiWorkflowDsl;
}


