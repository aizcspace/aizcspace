// OpenClaw Plugin API Client for GAAS Platform
// Provides integration with OpenClaw distributed AI task execution system

import { apiClient } from './client';

// Plugin Status
export type PluginStatus = 'connected' | 'disconnected' | 'connecting' | 'error';

// Plugin Role
export type PluginRole = 'worker' | 'master' | 'hybrid';

// Task Types
export type TaskType = 'skill_execution' | 'model_inference' | 'rag_query' | 'data_processing' | 'custom';

// Task Status
export type TaskStatus = 'pending' | 'assigned' | 'running' | 'completed' | 'failed' | 'cancelled' | 'timeout';

// Plugin Capabilities
export interface PluginCapabilities {
  skills: string[];
  models: string[];
  max_parallel_tasks: number;
  supports_memory: boolean;
  supports_rag: boolean;
  supports_tools: boolean;
}

// Plugin Resources
export interface PluginResources {
  cpu: string;
  memory: string;
  gpu?: string;
  storage: string;
  network_speed: string;
}

// Plugin Configuration
export interface PluginConfig {
  auto_accept_tasks: boolean;
  task_timeout_seconds: number;
  heartbeat_interval_seconds: number;
  max_queue_size: number;
  priority: number;
  tags: string[];
  custom_settings?: Record<string, unknown>;
}

// Plugin Statistics
export interface PluginStats {
  total_tasks: number;
  completed_tasks: number;
  failed_tasks: number;
  active_tasks: number;
  queued_tasks: number;
  avg_task_duration_ms: number;
  success_rate: number;
  uptime_seconds: number;
}

// Resource Usage
export interface ResourceUsage {
  cpu_percent: number;
  memory_percent: number;
  gpu_percent?: number;
  disk_percent: number;
}

// OpenClaw Plugin
export interface OpenClawPlugin {
  id: string;
  name: string;
  user_id: string;
  role: PluginRole;
  status: PluginStatus;
  version: string;
  endpoint: string;
  cloud_endpoint: string;
  capabilities: PluginCapabilities;
  resources: PluginResources;
  config: PluginConfig;
  stats: PluginStats;
  last_heartbeat: string;
  connected_at?: string;
  disconnected_at?: string;
  created_at: string;
  updated_at: string;
}

// Task Result
export interface TaskResult {
  success: boolean;
  data?: Record<string, unknown>;
  output?: string;
  metrics: TaskMetrics;
}

// Task Metrics
export interface TaskMetrics {
  duration_ms: number;
  tokens_used?: number;
  memory_peak_mb?: number;
  cpu_time_ms?: number;
}

// Task
export interface Task {
  id: string;
  plugin_id: string;
  user_id: string;
  type: TaskType;
  status: TaskStatus;
  priority: number;
  payload: Record<string, unknown>;
  result?: TaskResult;
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  timeout_at?: string;
  created_at: string;
  updated_at: string;
}

// Task Requirements
export interface TaskRequirements {
  min_memory?: string;
  min_cpu_cores?: number;
  required_gpu?: boolean;
  required_skills?: string[];
  tags?: string[];
}

// Request Types
export interface RegisterPluginRequest {
  name: string;
  role?: PluginRole;
  version?: string;
  endpoint: string;
  capabilities?: PluginCapabilities;
  resources?: PluginResources;
  config?: PluginConfig;
}

export interface SubmitTaskRequest {
  type: TaskType;
  priority?: number;
  payload: Record<string, unknown>;
  timeout_seconds?: number;
  requirements?: TaskRequirements;
}

export interface SubmitTaskResultRequest {
  success: boolean;
  data?: Record<string, unknown>;
  output?: string;
  error_message?: string;
  metrics: TaskMetrics;
}

export interface HeartbeatRequest {
  status: PluginStatus;
  active_tasks: number;
  queued_tasks: number;
  resource_usage: ResourceUsage;
  stats: PluginStats;
}

// Filter Types
export interface PluginFilter {
  status?: PluginStatus;
  role?: PluginRole;
  tags?: string[];
  page?: number;
  page_size?: number;
}

export interface TaskFilter {
  plugin_id?: string;
  status?: TaskStatus;
  type?: TaskType;
  page?: number;
  page_size?: number;
}

// Response Types
export interface ListPluginsResponse {
  plugins: OpenClawPlugin[];
  meta: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

export interface ListTasksResponse {
  tasks: Task[];
  meta: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

export interface DiscoverPluginsResponse {
  plugins: OpenClawPlugin[];
  total_workers: number;
  task_type?: TaskType;
}

// OpenClaw Plugin API
export const openclawApi = {
  // Plugin Management
  registerPlugin: (data: RegisterPluginRequest) =>
    apiClient.post<OpenClawPlugin>('/openclaw/plugins/register', data),

  connectPlugin: (pluginId: string) =>
    apiClient.post<void>(`/openclaw/plugins/${pluginId}/connect`),

  disconnectPlugin: (pluginId: string, reason?: string) =>
    apiClient.post<void>(`/openclaw/plugins/${pluginId}/disconnect`, { reason }),

  unregisterPlugin: (pluginId: string) =>
    apiClient.delete<void>(`/openclaw/plugins/${pluginId}`),

  getPlugin: (pluginId: string) =>
    apiClient.get<OpenClawPlugin>(`/openclaw/plugins/${pluginId}`),

  listPlugins: (filters?: PluginFilter) =>
    apiClient.get<ListPluginsResponse>('/openclaw/plugins', filters as Record<string, unknown>),

  // Heartbeat
  sendHeartbeat: (pluginId: string, data: HeartbeatRequest) =>
    apiClient.post<{ timestamp: number }>(`/openclaw/plugins/${pluginId}/heartbeat`, data),

  // Task Management
  submitTask: (data: SubmitTaskRequest) =>
    apiClient.post<Task>('/openclaw/tasks', data),

  getTask: (taskId: string) =>
    apiClient.get<Task>(`/openclaw/tasks/${taskId}`),

  cancelTask: (taskId: string) =>
    apiClient.post<void>(`/openclaw/tasks/${taskId}/cancel`),

  submitTaskResult: (taskId: string, data: SubmitTaskResultRequest) =>
    apiClient.post<void>(`/openclaw/tasks/${taskId}/result`, data),

  listTasks: (filters?: TaskFilter) =>
    apiClient.get<ListTasksResponse>('/openclaw/tasks', filters as Record<string, unknown>),

  // Discovery
  discoverPlugins: (taskType?: TaskType) =>
    apiClient.get<DiscoverPluginsResponse>('/openclaw/discovery/plugins', { task_type: taskType }),
};

// Type exports
export type {
  OpenClawPlugin,
  PluginCapabilities,
  PluginResources,
  PluginConfig,
  PluginStats,
  Task,
  TaskResult,
  TaskMetrics,
  TaskRequirements,
  ResourceUsage,
  RegisterPluginRequest,
  SubmitTaskRequest,
  SubmitTaskResultRequest,
  HeartbeatRequest,
  PluginFilter,
  TaskFilter,
  ListPluginsResponse,
  ListTasksResponse,
  DiscoverPluginsResponse,
};

export default openclawApi;
