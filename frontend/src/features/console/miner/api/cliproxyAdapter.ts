// CLIPROXYAPI 适配层 - 将 CLIPROXYAPI-MANAGEMENT 的 API 调用适配到矿工控制台
const API_BASE = '/api/cliproxy';

// API Keys 管理
export const apiKeysApi = {
  list: async () => {
    const res = await fetch(`${API_BASE}/api-keys`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch API keys');
    return res.json();
  },
  update: async (index: number, key: string) => {
    const res = await fetch(`${API_BASE}/api-keys/${index}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify({ key }),
    });
    if (!res.ok) throw new Error('Failed to update API key');
    return res.json();
  },
  replace: async (keys: string[]) => {
    const res = await fetch(`${API_BASE}/api-keys`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify({ keys }),
    });
    if (!res.ok) throw new Error('Failed to replace API keys');
    return res.json();
  },
  delete: async (index: number) => {
    const res = await fetch(`${API_BASE}/api-keys/${index}`, {
      method: 'DELETE',
      credentials: 'include',
    });
    if (!res.ok) throw new Error('Failed to delete API key');
    return res.json();
  },
};

// AI Providers 管理
export const providersApi = {
  getAll: async () => {
    const res = await fetch(`${API_BASE}/providers`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch providers');
    return res.json();
  },
  add: async (type: string, config: any) => {
    const res = await fetch(`${API_BASE}/providers/${type}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify(config),
    });
    if (!res.ok) throw new Error('Failed to add provider');
    return res.json();
  },
  update: async (type: string, index: number, config: any) => {
    const res = await fetch(`${API_BASE}/providers/${type}/${index}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify(config),
    });
    if (!res.ok) throw new Error('Failed to update provider');
    return res.json();
  },
  delete: async (type: string, index: number) => {
    const res = await fetch(`${API_BASE}/providers/${type}/${index}`, {
      method: 'DELETE',
      credentials: 'include',
    });
    if (!res.ok) throw new Error('Failed to delete provider');
    return res.json();
  },
};

// Auth Files 管理
export const authFilesApi = {
  list: async () => {
    const res = await fetch(`${API_BASE}/auth-files`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch auth files');
    return res.json();
  },
  upload: async (file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    const res = await fetch(`${API_BASE}/auth-files`, {
      method: 'POST',
      credentials: 'include',
      body: formData,
    });
    if (!res.ok) throw new Error('Failed to upload auth file');
    return res.json();
  },
  delete: async (id: string) => {
    const res = await fetch(`${API_BASE}/auth-files/${id}`, {
      method: 'DELETE',
      credentials: 'include',
    });
    if (!res.ok) throw new Error('Failed to delete auth file');
    return res.json();
  },
};

// Quota 管理
export const quotaApi = {
  get: async () => {
    const res = await fetch(`${API_BASE}/quota`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch quota');
    return res.json();
  },
  getHistory: async (days = 7) => {
    const res = await fetch(`${API_BASE}/quota/history?days=${days}`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch quota history');
    return res.json();
  },
};

// Usage 统计
export const usageApi = {
  get: async () => {
    const res = await fetch(`${API_BASE}/usage`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to fetch usage');
    return res.json();
  },
  export: async () => {
    const res = await fetch(`${API_BASE}/usage/export`, { credentials: 'include' });
    if (!res.ok) throw new Error('Failed to export usage');
    return res.blob();
  },
  import: async (file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    const res = await fetch(`${API_BASE}/usage/import`, {
      method: 'POST',
      credentials: 'include',
      body: formData,
    });
    if (!res.ok) throw new Error('Failed to import usage');
    return res.json();
  },
};

// 工具函数
export const maskApiKey = (key: string) => {
  if (!key || key.length < 8) return '***';
  return `${key.slice(0, 4)}...${key.slice(-4)}`;
};

export const isValidApiKeyCharset = (key: string) => {
  return /^[a-zA-Z0-9_-]+$/.test(key);
};
