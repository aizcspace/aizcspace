// API 客户端配置
export class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = '/api') {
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
        storedToken = localStorage.getItem('gaas_access_token')
          || localStorage.getItem('auth_token')
          || localStorage.getItem('access_token')
          || localStorage.getItem('kc_access_token')
          || localStorage.getItem('keycloak_token')
          || localStorage.getItem('token');
      }
    }

    if (!storedToken && typeof sessionStorage !== 'undefined') {
      storedToken = sessionStorage.getItem('gaas_access_token')
        || sessionStorage.getItem('auth_token')
        || sessionStorage.getItem('access_token')
        || sessionStorage.getItem('kc_access_token')
        || sessionStorage.getItem('keycloak_token')
        || sessionStorage.getItem('token');
    }
    
    if (storedToken) {
      headers['Authorization'] = `Bearer ${storedToken}`;
      // 缓存到实例，减少后续读取
      if (!this.token) this.token = storedToken;
    }

    return headers;
  }

  async request<T = any>(config: {
    method: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH';
    url: string;
    data?: any;
    params?: Record<string, any>;
    headers?: HeadersInit;
  }): Promise<{ data: T }> {
    const { method, url, data, params, headers: customHeaders } = config;
    
    // 构建完整URL
    let fullUrl = `${this.baseURL}${url}`;
    
    // 添加查询参数
    if (params) {
      const searchParams = new URLSearchParams();
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
      const queryString = searchParams.toString();
      if (queryString) {
        fullUrl += `?${queryString}`;
      }
    }

    // 合并请求头
    const requestHeaders = {
      ...this.getHeaders(),
      ...customHeaders,
    };

    // 构建请求配置
    const requestConfig: RequestInit = {
      method,
      headers: requestHeaders,
    };

    // 添加请求体
    if (data && method !== 'GET') {
      if (data instanceof FormData) {
        requestConfig.body = data;
        // 删除 Content-Type 让浏览器自动设置
        delete (requestHeaders as any)['Content-Type'];
      } else {
        requestConfig.body = JSON.stringify(data);
      }
    }

    try {
      const response = await fetch(fullUrl, requestConfig);
      
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const responseData = await response.json();
      return { data: responseData };
    } catch (error) {
      console.error('API request failed:', error);
      throw error;
    }
  }

  // 便捷方法
  async get<T = any>(url: string, params?: Record<string, any>, options?: { headers?: HeadersInit }): Promise<{ data: T }> {
    return this.request<T>({ method: 'GET', url, params, headers: options?.headers });
  }

  async post<T = any>(url: string, data?: any, options?: { headers?: HeadersInit }): Promise<{ data: T }> {
    return this.request<T>({ method: 'POST', url, data, headers: options?.headers });
  }

  async put<T = any>(url: string, data?: any, options?: { headers?: HeadersInit }): Promise<{ data: T }> {
    return this.request<T>({ method: 'PUT', url, data, headers: options?.headers });
  }

  async delete<T = any>(url: string, options?: { headers?: HeadersInit }): Promise<{ data: T }> {
    return this.request<T>({ method: 'DELETE', url, headers: options?.headers });
  }

  async patch<T = any>(url: string, data?: any, options?: { headers?: HeadersInit }): Promise<{ data: T }> {
    return this.request<T>({ method: 'PATCH', url, data, headers: options?.headers });
  }

  // 管理员相关方法
  async adminListPendingProjects(params?: { page?: number; limit?: number; tenantId?: string; domain?: string }): Promise<any> {
    return this.get('/admin/projects/pending', params);
  }

  async getProjectDetail(id: string): Promise<any> {
    return this.get(`/projects/${id}`);
  }

  async adminApproveProject(id: string): Promise<any> {
    return this.post(`/admin/projects/${id}/approve`);
  }

  async adminForceApproveProject(id: string): Promise<any> {
    return this.post(`/admin/projects/${id}/force-approve`);
  }

  async adminProvisionProject(id: string): Promise<any> {
    return this.post(`/admin/projects/${id}/provision`);
  }

  async adminRejectProject(id: string, reason: string): Promise<any> {
    return this.post(`/admin/projects/${id}/reject`, { reason });
  }

  async adminGetUserStaking(userId: string): Promise<any> {
    return this.get(`/admin/users/${userId}/staking`);
  }

  // 钱包相关方法
  async walletNonce(address: string): Promise<any> {
    return this.get(`/v1/auth/wallet/nonce?address=${address}`);
  }

  async walletVerify(data: { address: string; signature: string; nonce: string }): Promise<any> {
    return this.post('/v1/auth/wallet/login', data);
  }
}

// 创建默认实例
export const apiClient = new ApiClient();

// 从 localStorage 恢复 token（兼容多种格式）
function initializeToken() {
  // 优先从 r2r_auth 读取（登录后存储的格式）
  try {
    const r2rAuth = localStorage.getItem('r2r_auth');
    if (r2rAuth) {
      const parsed = JSON.parse(r2rAuth);
      const token = parsed?.accessToken || parsed?.access_token;
      if (token) {
        apiClient.setToken(token);
        return; // 已找到 token，不再尝试其他格式
      }
    }
  } catch {}

  // 兼容旧格式
  const savedToken = localStorage.getItem('auth_token')
    || localStorage.getItem('access_token')
    || localStorage.getItem('kc_access_token')
    || localStorage.getItem('keycloak_token')
    || localStorage.getItem('token');
  if (savedToken) {
    apiClient.setToken(savedToken);
  }
}

initializeToken();

// Re-export new API modules
export { aiModelsApi } from './api/aiModels';
export { authApi } from './api/auth';
export { walletAuthApi } from './api/walletAuth';
export { apiClient as newApiClient } from './api/client';
export { marketplaceApi } from './api/marketplace';
export type {
  Resource,
  ResourceType,
  ResourceStatus,
  PriceModel,
  PaymentType,
  Review,
  ResourceVersion,
  SearchFilters,
  SearchResult,
  ReviewSummary,
  PurchaseResult,
  CreateResourceRequest,
  UpdateResourceRequest,
  SubmitReviewRequest,
  CreateVersionRequest,
} from './api/marketplace';