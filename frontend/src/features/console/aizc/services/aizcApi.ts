// AIZC API Service - HTTP客户端
// 提供与AIZC后端服务的完整API对接

import { API_BASE_URL } from '@/config/env';

// 请求选项
interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: any;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

// API响应格式
interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

// AIZC会话
export interface AIZCSession {
  session_id: string;
  user_id: string;
  workbench_type: string;
  selected_model: string;
  available_skills: string[];
  expires_at: number;
}

// 工作台信息
export interface WorkbenchInfo {
  type: string;
  name: string;
  description: string;
  version: string;
  capabilities: string[];
  connected: boolean;
}

// 聊天消息
export interface ChatMessage {
  id?: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp?: number;
  attachments?: Attachment[];
  metadata?: Record<string, any>;
}

// 附件
export interface Attachment {
  type: 'file' | 'image' | 'code';
  name: string;
  content: string;
  language?: string;
}

// 任务
export interface AIZCTask {
  task_id: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  description: string;
  strategy: 'auto' | 'parallel' | 'pipeline' | 'competitive';
  assigned_model?: string;
  created_at: number;
  completed_at?: number;
  result?: TaskResult;
}

// 任务结果
export interface TaskResult {
  content: string;
  model_used: string;
  tokens_used: number;
  confidence: number;
  generated_files: string[];
  output?: string;
}

// 工作台命令
export interface WorkbenchCommand {
  command: string;
  payload: Record<string, any>;
  workbench_type: string;
  timeout_seconds?: number;
}

// 工作台执行结果
export interface WorkbenchResult {
  success: boolean;
  message: string;
  output?: string;
  files_affected?: string[];
  metadata?: Record<string, any>;
}

// 代码生成请求
export interface CodeGenerateRequest {
  filepath?: string;
  description: string;
  language?: string;
  context?: string;
  existing_code?: string;
}

// 代码审查请求
export interface CodeReviewRequest {
  filepath: string;
  code: string;
  language: string;
}

// 代码审查结果
export interface CodeReviewResult {
  file: string;
  line: number;
  severity: 'error' | 'warning' | 'info';
  category: 'security' | 'performance' | 'style' | 'best_practice';
  message: string;
  suggestion?: string;
}

// 代码补全
export interface CodeCompletion {
  text: string;
  confidence: number;
  context_before: string;
  context_after?: string;
}

// 令牌计数
export interface TokenCount {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

/**
 * API请求封装
 */
async function apiRequest<T>(
  endpoint: string,
  options: RequestOptions = {}
): Promise<T> {
  const { method = 'GET', body, headers = {}, signal } = options;

  const url = `${API_BASE_URL}${endpoint}`;

  const response = await fetch(url, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...headers,
    },
    body: body ? JSON.stringify(body) : undefined,
    signal,
  });

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new Error(
      errorData.error || `API Error: ${response.status} ${response.statusText}`
    );
  }

  const data = await response.json();
  return data;
}

/**
 * AIZC API Service
 */
export const AIZCApi = {
  // ========== 会话管理 ==========

  /**
   * 创建AIZC会话
   */
  async createSession(
    workbenchType: string,
    modelPreference?: string,
    metadata?: Record<string, any>
  ): Promise<AIZCSession> {
    return apiRequest<AIZCSession>('/api/v1/aizc/sessions', {
      method: 'POST',
      body: {
        workbench_type: workbenchType,
        model_preference: modelPreference,
        metadata,
      },
    });
  },

  /**
   * 获取会话信息
   */
  async getSession(sessionId: string): Promise<AIZCSession> {
    return apiRequest<AIZCSession>(`/api/v1/aizc/sessions/${sessionId}`);
  },

  /**
   * 刷新会话
   */
  async refreshSession(sessionId: string): Promise<AIZCSession> {
    return apiRequest<AIZCSession>(`/api/v1/aizc/sessions/${sessionId}/refresh`, {
      method: 'POST',
    });
  },

  /**
   * 删除会话
   */
  async deleteSession(sessionId: string): Promise<void> {
    await apiRequest(`/api/v1/aizc/sessions/${sessionId}`, {
      method: 'DELETE',
    });
  },

  // ========== 工作台管理 ==========

  /**
   * 列出可用工作台
   */
  async listWorkbenches(): Promise<WorkbenchInfo[]> {
    return apiRequest<WorkbenchInfo[]>('/api/v1/aizc/workbenches');
  },

  /**
   * 连接工作台
   */
  async connectWorkbench(
    sessionId: string,
    workbenchType: string,
    config?: Record<string, any>
  ): Promise<{ success: boolean; workbench_type: string; connected: boolean }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/workbenches/${workbenchType}/connect`, {
      method: 'POST',
      body: config,
    });
  },

  /**
   * 断开工作台
   */
  async disconnectWorkbench(
    sessionId: string,
    workbenchType: string
  ): Promise<{ success: boolean; workbench_type: string; connected: boolean }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/workbenches/${workbenchType}/disconnect`, {
      method: 'POST',
    });
  },

  /**
   * 获取工作台能力
   */
  async getWorkbenchCapabilities(
    sessionId: string,
    workbenchType: string
  ): Promise<string[]> {
    return apiRequest<string[]>(
      `/api/v1/aizc/sessions/${sessionId}/workbenches/${workbenchType}/capabilities`
    );
  },

  // ========== 聊天对话 ==========

  /**
   * 发送聊天消息 (非流式)
   */
  async sendMessage(
    sessionId: string,
    message: string,
    attachments?: Attachment[]
  ): Promise<ChatMessage> {
    return apiRequest<ChatMessage>(`/api/v1/aizc/sessions/${sessionId}/chat`, {
      method: 'POST',
      body: {
        role: 'user',
        content: message,
        attachments,
        timestamp: Date.now(),
      },
    });
  },

  /**
   * 获取聊天历史
   */
  async getChatHistory(
    sessionId: string,
    limit: number = 50
  ): Promise<ChatMessage[]> {
    return apiRequest<ChatMessage[]>(
      `/api/v1/aizc/sessions/${sessionId}/chat?limit=${limit}`
    );
  },

  // ========== 任务管理 ==========

  /**
   * 提交任务
   */
  async submitTask(
    sessionId: string,
    description: string,
    strategy: 'auto' | 'parallel' | 'pipeline' | 'competitive' = 'auto',
    params?: Record<string, any>
  ): Promise<AIZCTask> {
    return apiRequest<AIZCTask>(`/api/v1/aizc/sessions/${sessionId}/tasks`, {
      method: 'POST',
      body: {
        description,
        strategy,
        params,
      },
    });
  },

  /**
   * 获取任务状态
   */
  async getTask(sessionId: string, taskId: string): Promise<AIZCTask> {
    return apiRequest<AIZCTask>(`/api/v1/aizc/sessions/${sessionId}/tasks/${taskId}`);
  },

  /**
   * 获取任务结果
   */
  async getTaskResult(sessionId: string, taskId: string): Promise<TaskResult> {
    return apiRequest<TaskResult>(
      `/api/v1/aizc/sessions/${sessionId}/tasks/${taskId}/result`
    );
  },

  /**
   * 列出会话任务
   */
  async listTasks(sessionId: string, status?: string): Promise<AIZCTask[]> {
    const params = status ? `?status=${status}` : '';
    return apiRequest<AIZCTask[]>(`/api/v1/aizc/sessions/${sessionId}/tasks${params}`);
  },

  /**
   * 取消任务
   */
  async cancelTask(sessionId: string, taskId: string): Promise<void> {
    await apiRequest(`/api/v1/aizc/sessions/${sessionId}/tasks/${taskId}/cancel`, {
      method: 'POST',
    });
  },

  // ========== 工作台命令 ==========

  /**
   * 执行工作台命令
   */
  async executeCommand(
    sessionId: string,
    workbenchType: string,
    command: string,
    payload: Record<string, any>
  ): Promise<WorkbenchResult> {
    return apiRequest<WorkbenchResult>(
      `/api/v1/aizc/sessions/${sessionId}/workbenches/${workbenchType}/execute`,
      {
        method: 'POST',
        body: {
          command,
          payload,
          workbench_type: workbenchType,
        },
      }
    );
  },

  // ========== 开发工作台专用 ==========

  /**
   * 代码生成
   */
  async generateCode(
    sessionId: string,
    request: CodeGenerateRequest
  ): Promise<{ code: string; filepath: string; explanation?: string }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/code/generate`, {
      method: 'POST',
      body: request,
    });
  },

  /**
   * 代码审查
   */
  async reviewCode(
    sessionId: string,
    request: CodeReviewRequest
  ): Promise<CodeReviewResult[]> {
    return apiRequest<CodeReviewResult[]>(`/api/v1/aizc/sessions/${sessionId}/code/review`, {
      method: 'POST',
      body: request,
    });
  },

  /**
   * 代码补全
   */
  async getCompletions(
    sessionId: string,
    code: string,
    language: string,
    cursorPosition: number
  ): Promise<CodeCompletion[]> {
    return apiRequest<CodeCompletion[]>(`/api/v1/aizc/sessions/${sessionId}/code/complete`, {
      method: 'POST',
      body: {
        code,
        language,
        cursor_position: cursorPosition,
      },
    });
  },

  /**
   * 解释代码
   */
  async explainCode(
    sessionId: string,
    code: string,
    language: string
  ): Promise<{ explanation: string; key_points: string[] }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/code/explain`, {
      method: 'POST',
      body: { code, language },
    });
  },

  // ========== 量化工作台专用 ==========

  /**
   * 运行回测
   */
  async runBacktest(
    sessionId: string,
    strategy: string,
    params?: Record<string, any>
  ): Promise<{ task_id: string; status: string }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/quant/backtest`, {
      method: 'POST',
      body: { strategy, params },
    });
  },

  /**
   * 获取回测结果
   */
  async getBacktestResult(sessionId: string, taskId: string): Promise<any> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/quant/backtest/${taskId}`);
  },

  // ========== 视频工作台专用 ==========

  /**
   * 提交视频处理任务
   */
  async submitVideoTask(
    sessionId: string,
    operation: string,
    inputFile: string,
    params?: Record<string, any>
  ): Promise<{ task_id: string; status: string }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/video/process`, {
      method: 'POST',
      body: { operation, input_file: inputFile, params },
    });
  },

  // ========== 电商工作台专用 ==========

  /**
   * 分析商品
   */
  async analyzeProduct(
    sessionId: string,
    productId: string
  ): Promise<any> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/ecommerce/products/${productId}/analyze`);
  },

  /**
   * 生成商品描述
   */
  async generateProductDescription(
    sessionId: string,
    productData: Record<string, any>
  ): Promise<{ description: string; keywords: string[]; title_options: string[] }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/ecommerce/generate-description`, {
      method: 'POST',
      body: productData,
    });
  },

  // ========== 模型管理 ==========

  /**
   * 获取可用模型列表
   */
  async listModels(): Promise<
    { id: string; name: string; provider: string; capabilities: string[]; available: boolean }[]
  > {
    return apiRequest('/api/v1/aizc/models');
  },

  /**
   * 获取用户使用统计
   */
  async getUsageStats(sessionId: string): Promise<{
    total_tokens: number;
    total_requests: number;
    tokens_by_model: Record<string, number>;
  }> {
    return apiRequest(`/api/v1/aizc/sessions/${sessionId}/usage`);
  },
};

export default AIZCApi;
