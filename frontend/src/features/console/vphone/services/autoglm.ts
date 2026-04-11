// AutoGLM Service - 虚拟手机自动化服务
// 通过 AutoGLM Agent 驱动虚拟手机执行各种操作

import { AutoGLMCommand, AutoGLMStep, VPhoneTask } from '../types';

// API 基础配置
const API_BASE_URL = import.meta.env.VITE_GATEWAY_URL || 'http://localhost:8051';

// 请求选项
interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: any;
  headers?: Record<string, string>;
}

// API 请求封装
async function apiRequest<T>(endpoint: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, headers = {} } = options;

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...headers,
    },
    body: body ? JSON.stringify(body) : undefined,
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`API Error: ${response.status} - ${error}`);
  }

  return response.json();
}

/**
 * AutoGLM Service - 虚拟手机自动化服务
 */
export const AutoGLMService = {
  /**
   * 执行自然语言命令
   * @param phoneId 虚拟手机ID
   * @param command 自然语言命令
   */
  async executeCommand(phoneId: string, command: string): Promise<AutoGLMCommand> {
    return apiRequest<AutoGLMCommand>(`/api/v1/vphones/${phoneId}/autoglm/execute`, {
      method: 'POST',
      body: { command },
    });
  },

  /**
   * 获取命令执行状态
   * @param phoneId 虚拟手机ID
   * @param commandId 命令ID
   */
  async getCommandStatus(phoneId: string, commandId: string): Promise<AutoGLMCommand> {
    return apiRequest<AutoGLMCommand>(`/api/v1/vphones/${phoneId}/autoglm/commands/${commandId}`);
  },

  /**
   * 获取命令执行步骤
   * @param phoneId 虚拟手机ID
   * @param commandId 命令ID
   */
  async getCommandSteps(phoneId: string, commandId: string): Promise<AutoGLMStep[]> {
    return apiRequest<AutoGLMStep[]>(`/api/v1/vphones/${phoneId}/autoglm/commands/${commandId}/steps`);
  },

  /**
   * 取消正在执行的命令
   * @param phoneId 虚拟手机ID
   * @param commandId 命令ID
   */
  async cancelCommand(phoneId: string, commandId: string): Promise<void> {
    await apiRequest(`/api/v1/vphones/${phoneId}/autoglm/commands/${commandId}/cancel`, {
      method: 'POST',
    });
  },

  /**
   * 获取命令历史
   * @param phoneId 虚拟手机ID
   * @param limit 限制数量
   */
  async getCommandHistory(phoneId: string, limit: number = 20): Promise<AutoGLMCommand[]> {
    return apiRequest<AutoGLMCommand[]>(`/api/v1/vphones/${phoneId}/autoglm/commands?limit=${limit}`);
  },

  /**
   * 创建任务
   * @param phoneId 虚拟手机ID
   * @param type 任务类型
   * @param params 任务参数
   */
  async createTask(
    phoneId: string,
    type: VPhoneTask['type'],
    params: Record<string, any>
  ): Promise<VPhoneTask> {
    return apiRequest<VPhoneTask>(`/api/v1/vphones/${phoneId}/tasks`, {
      method: 'POST',
      body: { type, params },
    });
  },

  /**
   * 获取任务状态
   * @param phoneId 虚拟手机ID
   * @param taskId 任务ID
   */
  async getTaskStatus(phoneId: string, taskId: string): Promise<VPhoneTask> {
    return apiRequest<VPhoneTask>(`/api/v1/vphones/${phoneId}/tasks/${taskId}`);
  },

  /**
   * 批量执行任务
   * @param phoneIds 虚拟手机ID列表
   * @param command 命令
   */
  async batchExecute(phoneIds: string[], command: string): Promise<AutoGLMCommand[]> {
    return apiRequest<AutoGLMCommand[]>('/api/v1/vphones/autoglm/batch', {
      method: 'POST',
      body: { phone_ids: phoneIds, command },
    });
  },

  /**
   * 截图
   * @param phoneId 虚拟手机ID
   */
  async screenshot(phoneId: string): Promise<string> {
    const result = await apiRequest<{ screenshot: string }>(`/api/v1/vphones/${phoneId}/screenshot`, {
      method: 'POST',
    });
    return result.screenshot;
  },

  /**
   * 点击屏幕
   * @param phoneId 虚拟手机ID
   * @param x X坐标
   * @param y Y坐标
   */
  async tap(phoneId: string, x: number, y: number): Promise<void> {
    await apiRequest(`/api/v1/vphones/${phoneId}/tap`, {
      method: 'POST',
      body: { x, y },
    });
  },

  /**
   * 滑动屏幕
   * @param phoneId 虚拟手机ID
   * @param startX 起始X坐标
   * @param startY 起始Y坐标
   * @param endX 结束X坐标
   * @param endY 结束Y坐标
   * @param duration 持续时间(ms)
   */
  async swipe(
    phoneId: string,
    startX: number,
    startY: number,
    endX: number,
    endY: number,
    duration: number = 300
  ): Promise<void> {
    await apiRequest(`/api/v1/vphones/${phoneId}/swipe`, {
      method: 'POST',
      body: { start_x: startX, start_y: startY, end_x: endX, end_y: endY, duration },
    });
  },

  /**
   * 输入文本
   * @param phoneId 虚拟手机ID
   * @param text 文本内容
   */
  async input(phoneId: string, text: string): Promise<void> {
    await apiRequest(`/api/v1/vphones/${phoneId}/input`, {
      method: 'POST',
      body: { text },
    });
  },

  /**
   * 启动应用
   * @param phoneId 虚拟手机ID
   * @param packageName 应用包名
   */
  async launchApp(phoneId: string, packageName: string): Promise<void> {
    await apiRequest(`/api/v1/vphones/${phoneId}/launch`, {
      method: 'POST',
      body: { package_name: packageName },
    });
  },

  /**
   * 执行 OCR 识别
   * @param phoneId 虚拟手机ID
   * @param region 识别区域 {x, y, width, height}
   */
  async ocr(
    phoneId: string,
    region?: { x: number; y: number; width: number; height: number }
  ): Promise<{ text: string; confidence: number }> {
    return apiRequest(`/api/v1/vphones/${phoneId}/ocr`, {
      method: 'POST',
      body: region ? { region } : undefined,
    });
  },

  /**
   * 等待元素出现
   * @param phoneId 虚拟手机ID
   * @param description 元素描述
   * @param timeout 超时时间(ms)
   */
  async waitForElement(phoneId: string, description: string, timeout: number = 10000): Promise<boolean> {
    const result = await apiRequest<{ found: boolean }>(`/api/v1/vphones/${phoneId}/wait`, {
      method: 'POST',
      body: { description, timeout },
    });
    return result.found;
  },
};

// 默认导出
export default AutoGLMService;
