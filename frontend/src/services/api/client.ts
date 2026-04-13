// API Client for GAAS Platform
// Centralized HTTP client with authentication, error handling, and token refresh

import type { ApiError } from '@/types/api';

// @ts-ignore - Vite env
const API_BASE_URL = import.meta.env.VITE_GATEWAY_URL || '/api';
const AUTH_TOKEN_KEY = 'gaas_access_token';
const REFRESH_TOKEN_KEY = 'gaas_refresh_token';

export class ApiClient {
  private baseURL: string;
  private refreshPromise: Promise<string | null> | null = null;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
  }

  // Token management
  setToken(token: string | null) {
    if (token) {
      localStorage.setItem(AUTH_TOKEN_KEY, token);
    } else {
      localStorage.removeItem(AUTH_TOKEN_KEY);
    }
  }

  setRefreshToken(token: string | null) {
    if (token) {
      localStorage.setItem(REFRESH_TOKEN_KEY, token);
    } else {
      localStorage.removeItem(REFRESH_TOKEN_KEY);
    }
  }

  getToken(): string | null {
    // 1. 优先读取 gaas_access_token
    let token = localStorage.getItem(AUTH_TOKEN_KEY);
    if (token) return token;

    // 2. 兼容 r2r_auth 格式（Keycloak 登录后存储）
    try {
      const r2rAuth = localStorage.getItem('r2r_auth');
      if (r2rAuth) {
        const parsed = JSON.parse(r2rAuth);
        token = parsed?.accessToken || parsed?.access_token || null;
        if (token) return token;
      }
    } catch {}

    // 3. 兼容其他旧格式
    return localStorage.getItem('auth_token')
      || localStorage.getItem('access_token')
      || localStorage.getItem('kc_access_token')
      || localStorage.getItem('keycloak_token')
      || localStorage.getItem('token');
  }

  getRefreshToken(): string | null {
    return localStorage.getItem(REFRESH_TOKEN_KEY);
  }

  clearTokens() {
    localStorage.removeItem(AUTH_TOKEN_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
  }

  // Refresh token logic with request deduplication
  private async refreshToken(): Promise<string | null> {
    // If refresh is already in progress, return the existing promise
    if (this.refreshPromise) {
      return this.refreshPromise;
    }

    const refreshToken = this.getRefreshToken();
    if (!refreshToken) {
      return null;
    }

    // Create new refresh promise
    this.refreshPromise = (async () => {
      try {
        const response = await fetch(`${this.baseURL}/auth/refresh`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ refresh_token: refreshToken }),
        });

        if (!response.ok) {
          throw new Error('Token refresh failed');
        }

        const data = await response.json();
        this.setToken(data.access_token);
        this.setRefreshToken(data.refresh_token);
        return data.access_token;
      } catch (error) {
        this.clearTokens();
        window.location.href = '/auth/login';
        return null;
      } finally {
        this.refreshPromise = null;
      }
    })();

    return this.refreshPromise;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {},
    retryCount = 0
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...((options.headers as Record<string, string>) || {}),
    };

    // Add auth token
    const token = this.getToken();
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const config: RequestInit = {
      ...options,
      headers,
    };

    try {
      const response = await fetch(url, config);

      // Handle 401 - Try to refresh token and retry once
      if (response.status === 401 && retryCount === 0) {
        const newToken = await this.refreshToken();
        if (newToken) {
          // Retry with new token
          return this.request<T>(endpoint, options, retryCount + 1);
        }
      }

      if (!response.ok) {
        const error: ApiError = await response.json().catch(() => ({
          error: 'Unknown error',
          code: response.status,
          message: `HTTP ${response.status}`,
        }));
        throw new Error(error.message || error.error || `HTTP ${response.status}`);
      }

      // Handle 204 No Content
      if (response.status === 204) {
        return undefined as T;
      }

      return await response.json();
    } catch (error) {
      if (error instanceof Error) {
        throw error;
      }
      throw new Error('Network error');
    }
  }

  // HTTP method helpers
  get<T>(endpoint: string, params?: Record<string, unknown>, options: RequestInit = {}): Promise<T> {
    // Build URL with query parameters
    let url = endpoint;
    if (params && Object.keys(params).length > 0) {
      const searchParams = new URLSearchParams();
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
      const queryString = searchParams.toString();
      if (queryString) {
        url = `${endpoint}?${queryString}`;
      }
    }
    return this.request<T>(url, { ...options, method: 'GET' });
  }

  post<T>(endpoint: string, data: unknown, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  put<T>(endpoint: string, data: unknown, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  patch<T>(endpoint: string, data: unknown, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, {
      ...options,
      method: 'PATCH',
      body: JSON.stringify(data),
    });
  }

  delete<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    return this.request<T>(endpoint, { ...options, method: 'DELETE' });
  }

  // Login helper method
  async login(email: string, password: string): Promise<{
    access_token: string;
    refresh_token?: string;
    expires_in?: number;
    user?: {
      id: string;
      email: string;
      name?: string;
      is_superuser?: boolean;
      role?: string;
      roles?: string[];
    };
  }> {
    const response = await this.post<{
      access_token: string;
      refresh_token?: string;
      expires_in?: number;
      user?: {
        id: string;
        email: string;
        name?: string;
        is_superuser?: boolean;
        role?: string;
        roles?: string[];
      };
    }>('/v1/auth/login', { email, password });

    // Store tokens if login successful
    if (response.access_token) {
      this.setToken(response.access_token);
      if (response.refresh_token) {
        this.setRefreshToken(response.refresh_token);
      }
    }

    return response;
  }

  // Admin login helper method
  async adminLogin(email: string, password: string): Promise<{
    access_token: string;
    refresh_token?: string;
    expires_in?: number;
    user?: {
      id: string;
      email: string;
      name?: string;
      is_superuser?: boolean;
      role?: string;
      roles?: string[];
    };
  }> {
    const response = await this.post<{
      data: {
        admin: {
          id: string;
          username: string;
          email: string;
          role: string;
          status: string;
          created_at?: string;
          updated_at?: string;
        };
        token: string;
        permissions: string[];
      };
    }>('/v1/admin/auth/login', { username: email, password });

    // Store tokens if login successful
    if (response.data?.token) {
      this.setToken(response.data.token);
    }

    // Map admin response to standard login response format
    const admin = response.data?.admin;
    return {
      access_token: response.data?.token || '',
      user: admin
        ? {
            id: admin.id,
            email: admin.email,
            name: admin.username,
            is_superuser: admin.role === 'super',
            role: 'admin',
            roles: [admin.role],
          }
        : undefined,
    };
  }

  // Wallet authentication methods
  async walletNonce(address: string, chainId?: number): Promise<{ nonce: string; message: string }> {
    return this.get('/v1/auth/wallet/nonce', { address, chainId });
  }

  async walletVerify(data: {
    address: string;
    signature: string;
    nonce: string;
    chainId?: number;
    walletProvider?: string;
    publicKey?: string;
    message?: string;
  }): Promise<{
    access_token?: string;
    refresh_token?: string;
    expires_in?: number;
    user?: {
      id: string;
      email: string;
      name?: string;
      is_superuser?: boolean;
      roles?: string[];
      wallet?: string;
    };
    needsUserInfo?: boolean;
    needsPasswordLogin?: boolean;
    suggestEmail?: string;
    code?: string;
  }> {
    const response = await this.post<any>('/v1/auth/wallet/login', data);

    // Store tokens if login successful
    if (response.access_token) {
      this.setToken(response.access_token);
      if (response.refresh_token) {
        this.setRefreshToken(response.refresh_token);
      }
    }

    return response;
  }
}

export const apiClient = new ApiClient();
export default apiClient;
