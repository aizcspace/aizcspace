/**
 * Workflow Types
 */

// 基础类型
export interface Position {
  x: number;
  y: number;
}

export interface Port {
  id: string;
  name: string;
  type: string;
  required?: boolean;
}

// 节点类型
export interface WorkflowNode {
  id: string;
  type: string;
  name: string;
  position: Position;
  config?: Record<string, unknown>;
  inputs?: Port[];
  outputs?: Port[];
  metadata?: Record<string, unknown>;
}

// 边类型
export interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  condition?: string;
  label?: string;
}

// 变量类型
export interface WorkflowVariable {
  name: string;
  type: string;
  default?: unknown;
  description?: string;
  required?: boolean;
}

// 工作流设置
export interface WorkflowSettings {
  maxConcurrentRuns?: number;
  defaultTimeout?: number;
  retryPolicy?: {
    maxAttempts: number;
    backoff: 'fixed' | 'expo';
    delay: number;
  };
  autoRetry?: boolean;
}

// 工作流
export interface Workflow {
  id: string;
  name: string;
  description?: string;
  version: number;
  status: 'draft' | 'active' | 'archived';
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
  variables?: Record<string, WorkflowVariable>;
  tags?: string[];
  settings?: WorkflowSettings;
  createdAt: string;
  updatedAt: string;
  createdBy: string;
}

// 工作流执行记录
export interface WorkflowRun {
  id: string;
  workflowId: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
  variables?: Record<string, unknown>;
  nodeStates?: Record<string, NodeState>;
  outputs?: Record<string, unknown>;
  error?: ErrorInfo;
  startedAt: string;
  completedAt?: string;
  duration?: number;
  triggeredBy: string;
}

// 节点状态
export interface NodeState {
  nodeId: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'skipped';
  input?: Record<string, unknown>;
  output?: Record<string, unknown>;
  error?: ErrorInfo;
  startedAt?: string;
  completedAt?: string;
  duration?: number;
  retryCount?: number;
}

// 错误信息
export interface ErrorInfo {
  code: string;
  message: string;
  details?: Record<string, unknown>;
}

// 日志
export interface WorkflowLog {
  id: string;
  runId: string;
  nodeId?: string;
  level: 'debug' | 'info' | 'warn' | 'error';
  message: string;
  timestamp: string;
  metadata?: Record<string, unknown>;
}

// 节点类型分类
export interface NodeTypeInfo {
  type: string;
  name: string;
  description: string;
  icon?: string;
  color?: string;
}

export interface NodeTypeCategory {
  category: string;
  icon?: string;
  nodes: NodeTypeInfo[];
}

// API 请求类型
export interface CreateWorkflowRequest {
  name: string;
  description?: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
  variables?: Record<string, WorkflowVariable>;
  tags?: string[];
  settings?: WorkflowSettings;
}

export interface UpdateWorkflowRequest {
  name?: string;
  description?: string;
  nodes?: WorkflowNode[];
  edges?: WorkflowEdge[];
  variables?: Record<string, WorkflowVariable>;
  tags?: string[];
  settings?: WorkflowSettings;
}

export interface ExecuteWorkflowRequest {
  variables?: Record<string, unknown>;
  mode?: 'sync' | 'async' | 'stream';
  callbackUrl?: string;
  timeout?: number;
}

export interface GenerateWorkflowRequest {
  prompt: string;
  name?: string;
  description?: string;
}

export interface ValidateWorkflowRequest {
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

// 过滤类型
export interface WorkflowFilter {
  page?: number;
  limit?: number;
  name?: string;
  status?: string;
  tags?: string[];
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
}

export interface RunFilter {
  page?: number;
  limit?: number;
  status?: string;
  startDate?: string;
  endDate?: string;
}
