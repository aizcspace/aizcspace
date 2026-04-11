import { toast } from 'sonner';

/**
 * API 错误类型定义
 */
export class APIError extends Error {
  constructor(
    message: string,
    public statusCode?: number,
    public code?: string,
    public details?: unknown
  ) {
    super(message);
    this.name = 'APIError';
  }
}

/**
 * 错误消息映射
 */
const ERROR_MESSAGES: Record<number, string> = {
  400: '请求参数错误',
  401: '未授权，请先登录',
  403: '没有权限访问此资源',
  404: '请求的资源不存在',
  408: '请求超时，请重试',
  429: '请求过于频繁，请稍后再试',
  500: '服务器内部错误',
  502: '网关错误',
  503: '服务暂时不可用',
  504: '网关超时',
};

/**
 * 获取友好的错误消息
 */
export function getFriendlyErrorMessage(error: unknown): string {
  if (error instanceof APIError) {
    return error.message;
  }

  if (error instanceof Error) {
    return error.message;
  }

  if (typeof error === 'string') {
    return error;
  }

  return '发生了未知错误';
}

/**
 * 处理 API 错误响应
 */
export async function handleAPIError(response: Response): Promise<never> {
  const statusCode = response.status;
  let message = ERROR_MESSAGES[statusCode] || '请求失败';
  let code: string | undefined;
  let details: unknown;

  try {
    const data = await response.json();
    if (data.message) {
      message = data.message;
    }
    if (data.error) {
      message = typeof data.error === 'string' ? data.error : data.error.message;
    }
    code = data.code;
    details = data.details;
  } catch (e) {
    // 无法解析 JSON，使用状态码默认消息
  }

  throw new APIError(message, statusCode, code, details);
}

/**
 * 通用错误处理器
 * 自动显示 Toast 提示
 */
export function handleError(
  error: unknown,
  options?: {
    silent?: boolean; // 是否静默（不显示 Toast）
    customMessage?: string; // 自定义错误消息
    onError?: (error: unknown) => void; // 错误回调
  }
) {
  const message = options?.customMessage || getFriendlyErrorMessage(error);

  console.error('Error occurred:', error);

  // 显示错误提示
  if (!options?.silent) {
    toast.error(message);
  }

  // 调用错误回调
  if (options?.onError) {
    options.onError(error);
  }

  // 特殊处理：401 未授权，跳转登录
  if (error instanceof APIError && error.statusCode === 401) {
    // 清除本地存储的认证信息
    localStorage.removeItem('auth');
    localStorage.removeItem('token');

    // 跳转到登录页
    if (!window.location.pathname.includes('/login')) {
      setTimeout(() => {
        window.location.href = `/login?redirect=${encodeURIComponent(window.location.pathname)}`;
      }, 1000);
    }
  }

  // TODO: 发送错误到监控服务
  // logErrorToMonitoring(error);
}

/**
 * 包装异步函数，自动处理错误
 */
export function withErrorHandling<T extends (...args: any[]) => Promise<any>>(
  fn: T,
  options?: {
    silent?: boolean;
    customMessage?: string;
    onError?: (error: unknown) => void;
  }
): T {
  return (async (...args: Parameters<T>) => {
    try {
      return await fn(...args);
    } catch (error) {
      handleError(error, options);
      throw error;
    }
  }) as T;
}

/**
 * React Query 错误处理配置
 */
export const queryErrorHandler = (error: unknown) => {
  handleError(error, { silent: false });
};

/**
 * 验证错误格式化（用于表单）
 */
export function formatValidationErrors(errors: Record<string, string[]>): string {
  return Object.entries(errors)
    .map(([field, messages]) => `${field}: ${messages.join(', ')}`)
    .join('\n');
}

/**
 * 网络错误检测
 */
export function isNetworkError(error: unknown): boolean {
  if (error instanceof TypeError && error.message.includes('fetch')) {
    return true;
  }
  if (error instanceof APIError && !error.statusCode) {
    return true;
  }
  return false;
}

/**
 * 重试配置（用于 React Query）
 */
export function shouldRetry(failureCount: number, error: unknown): boolean {
  // 网络错误最多重试 3 次
  if (isNetworkError(error)) {
    return failureCount < 3;
  }

  // 4xx 错误不重试
  if (error instanceof APIError && error.statusCode && error.statusCode >= 400 && error.statusCode < 500) {
    return false;
  }

  // 5xx 错误最多重试 2 次
  if (error instanceof APIError && error.statusCode && error.statusCode >= 500) {
    return failureCount < 2;
  }

  return false;
}

/**
 * 延迟重试（指数退避）
 */
export function getRetryDelay(attemptIndex: number): number {
  return Math.min(1000 * 2 ** attemptIndex, 30000);
}
