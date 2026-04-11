/**
 * AI Router / CLIProxyAPI Management API client (via gateway proxy)
 * Frontend uses user login token; backend injects management key.
 */

const MANAGEMENT_BASE = '/ai-router/management';

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('access_token') || '';
  const url = `${MANAGEMENT_BASE}${path.startsWith('/') ? path : `/${path}`}`;

  const res = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(options.headers || {}),
    },
    credentials: 'include',
  });

  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `Request failed: ${res.status}`);
  }

  // Some management endpoints may return empty body
  const contentType = res.headers.get('content-type') || '';
  if (!contentType.includes('application/json')) {
    return undefined as unknown as T;
  }
  return res.json();
}

interface AddProviderRequest {
  provider: 'openai' | 'claude' | 'gemini' | 'azure';
  name: string;
  apiKey: string;
  baseUrl?: string;
  models?: string[];
  priority?: number;
  enabled?: boolean;
}

interface UpdateProviderRequest {
  name?: string;
  apiKey?: string;
  baseUrl?: string;
  models?: string[];
  priority?: number;
  enabled?: boolean;
}

export const aiRouterManagementApi = {
  // Generic request helper
  request,

  // Health check (if supported by backend)
  async ping() {
    return request('/ping');
  },

  // List providers (openai/claude/gemini etc.)
  async listProviders() {
    return request('/providers');
  },

  // List API keys
  async listApiKeys() {
    return request('/api-keys');
  },

  // Add new provider
  async addProvider(data: AddProviderRequest) {
    return request('/providers', {
      method: 'POST',
      body: JSON.stringify(data)
    });
  },

  // Update provider
  async updateProvider(id: string, data: UpdateProviderRequest) {
    return request(`/providers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data)
    });
  },

  // Delete provider
  async deleteProvider(id: string) {
    return request(`/providers/${id}`, {
      method: 'DELETE'
    });
  },

  // Toggle provider enabled status
  async toggleProvider(id: string, enabled: boolean) {
    return request(`/providers/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled })
    });
  },

  // Test provider API key
  async testProvider(id: string) {
    return request(`/providers/${id}/test`, {
      method: 'POST'
    });
  }
};
