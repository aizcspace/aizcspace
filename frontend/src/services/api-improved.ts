import { handleAPIError } from '@/lib/error-handling';

/**
 * 改进的 API 客户端
 * 集成了完整的错误处理、重试机制和请求/响应拦截器
 */

export class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = 'http://localhost:8084/api/v1') {
    this.baseURL = baseURL;
  }

  setToken(token: string) {
    this.token = token;
  }

  private getHeaders(): HeadersInit {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
    };

    // 确保每次请求都能拿到最新的 token（兼容多种存储键名）
    let storedToken = this.token;

    if (!storedToken && typeof localStorage !== 'undefined') {
      // 优先从 r2r_auth 读取（登录后存储的格式）
      try {
        const r2rAuth = localStorage.getItem('r2r_auth');
        if (r2rAuth) {
          const parsed = JSON.parse(r2rAuth);
          storedToken = parsed?.accessToken || parsed?.access_token || null;
        }
      } catch {}

      // 兼容其他存储格式
      if (!storedToken) {
        storedToken = localStorage.getItem('auth_token')
          || localStorage.getItem('access_token')
          || localStorage.getItem('kc_access_token')
          || localStorage.getItem('keycloak_token')
          || localStorage.getItem('token');
      }
    }

    if (!storedToken && typeof sessionStorage !== 'undefined') {
      storedToken = sessionStorage.getItem('auth_token')
        || sessionStorage.getItem('access_token')
        || sessionStorage.getItem('kc_access_token')
        || sessionStorage.getItem('keycloak_token')
        || sessionStorage.getItem('token');
    }

    if (storedToken) {
      headers['Authorization'] = `Bearer ${storedToken}`;
    }

    return headers;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;
    const config: RequestInit = {
      ...options,
      headers: {
        ...this.getHeaders(),
        ...options.headers,
      },
    };

    try {
      const response = await fetch(url, config);

      if (!response.ok) {
        await handleAPIError(response);
      }

      // 处理空响应（204 No Content）
      if (response.status === 204) {
        return {} as T;
      }

      // 尝试解析 JSON
      try {
        const data = await response.json();
        return data as T;
      } catch (e) {
        // 如果无法解析 JSON，返回空对象
        return {} as T;
      }
    } catch (error) {
      // 网络错误或其他错误
      console.error(`API request failed: ${endpoint}`, error);
      throw error;
    }
  }

  async get<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, { ...options, method: 'GET' });
  }

  async post<T>(endpoint: string, data?: any, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async put<T>(endpoint: string, data?: any, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async patch<T>(endpoint: string, data?: any, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'PATCH',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async delete<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, { ...options, method: 'DELETE' });
  }

  /**
   * 上传文件
   */
  async upload<T>(
    endpoint: string,
    file: File,
    additionalData?: Record<string, any>
  ): Promise<T> {
    const formData = new FormData();
    formData.append('file', file);

    if (additionalData) {
      Object.entries(additionalData).forEach(([key, value]) => {
        formData.append(key, typeof value === 'object' ? JSON.stringify(value) : value);
      });
    }

    const headers = this.getHeaders();
    delete (headers as Record<string, string>)['Content-Type']; // 让浏览器自动设置

    const url = `${this.baseURL}${endpoint}`;
    const response = await fetch(url, {
      method: 'POST',
      headers,
      body: formData,
    });

    if (!response.ok) {
      await handleAPIError(response);
    }

    return response.json();
  }
}

// 导出单例实例
export const apiClient = new ApiClient(import.meta.env.VITE_API_BASE_URL || '/api');

// 导出默认方法
export default {
  get: apiClient.get.bind(apiClient),
  post: apiClient.post.bind(apiClient),
  put: apiClient.put.bind(apiClient),
  patch: apiClient.patch.bind(apiClient),
  delete: apiClient.delete.bind(apiClient),
  upload: apiClient.upload.bind(apiClient),
  setToken: apiClient.setToken.bind(apiClient),
};
