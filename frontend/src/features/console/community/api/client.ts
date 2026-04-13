/**
 * Community API 客户端
 * 统一封装 HTTP 请求，支持文件上传
 */

import { getAuthToken } from '@/lib/auth';

const API_BASE = import.meta.env.VITE_API_URL || '/api/v1';

class ApiClient {
  private baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  getBaseUrl(): string {
    return this.baseUrl;
  }

  private async request<T>(
    method: string,
    path: string,
    options?: {
      body?: unknown;
      params?: Record<string, unknown>;
      headers?: HeadersInit;
    }
  ): Promise<T> {
    const url = new URL(path, window.location.origin);

    if (options?.params) {
      Object.entries(options.params).forEach(([key, value]) => {
        if (value !== undefined) {
          url.searchParams.set(key, String(value));
        }
      });
    }

    const headers: HeadersInit = {
      ...options?.headers,
    };

    const token = getAuthToken();
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    // 如果 body 是 FormData，不设置 Content-Type（让浏览器自动处理）
    const isFormData = options?.body instanceof FormData;
    if (!isFormData && options?.body !== undefined) {
      headers['Content-Type'] = 'application/json';
      options.body = JSON.stringify(options.body);
    }

    const response = await fetch(`${this.baseUrl}${path}${url.search}`, {
      method,
      headers,
      body: options?.body as BodyInit | null | undefined,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(error.error || error.message || `API Error: ${response.status}`);
    }

    // Handle 204 No Content
    if (response.status === 204) {
      return undefined as T;
    }

    return response.json();
  }

  get<T>(
    path: string,
    options?: { params?: Record<string, unknown> }
  ): Promise<T> {
    return this.request<T>('GET', path, options);
  }

  post<T>(
    path: string,
    body?: unknown,
    options?: { params?: Record<string, unknown> }
  ): Promise<T> {
    return this.request<T>('POST', path, { body, ...options });
  }

  put<T>(
    path: string,
    body?: unknown,
    options?: { params?: Record<string, unknown> }
  ): Promise<T> {
    return this.request<T>('PUT', path, { body, ...options });
  }

  delete<T>(path: string): Promise<T> {
    return this.request<T>('DELETE', path);
  }
}

export const apiClient = new ApiClient(`${API_BASE}/community`);
export default apiClient;
