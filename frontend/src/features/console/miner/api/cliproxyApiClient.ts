/**
 * CLIProxyAPI 客户端
 * 用于与 CLIProxyAPI 后端集成，管理用户 token、配额、日志、配置等
 */

const API_BASE = '/api/cliproxy';

// ============================================
// 类型定义
// ============================================

export interface UserToken {
  success: boolean;
  apiKey: string;
  userId: string;
  username: string;
  quota: number;
  usedQuota: number;
}

export interface UserInfo {
  success: boolean;
  user: {
    id: string;
    username: string;
    displayName: string;
    quota: number;
    usedQuota: number;
    requestCount: number;
    status: string;
    role: string;
  };
}

export interface UsageStats {
  success: boolean;
  usage: Array<{
    date: string;
    requests: number;
    tokens: number;
    cost: number;
  }>;
}

export interface LogEntry {
  timestamp: string;
  level: 'trace' | 'debug' | 'info' | 'warn' | 'error' | 'fatal';
  message: string;
  source?: string;
  requestId?: string;
}

export interface LogsResponse {
  success: boolean;
  logs: LogEntry[];
}

export interface ConfigResponse {
  success: boolean;
  config: string;
}

export interface CredentialsPayload {
  provider: string;
  credentials: {
    access_token?: string;
    refresh_token?: string;
    expires_at?: number;
    account_id?: string;
    [key: string]: any;
  };
}

export interface CredentialsResponse {
  success: boolean;
  channel: {
    id: string;
    label: string;
    type: string;
    key: string;
    extra_attrs: {
      user_id: string;
      provider: string;
    };
  };
  label: string;
}

// ============================================
// API 客户端函数
// ============================================

/**
 * 获取或创建用户的 CLI Proxy API token
 */
export async function getUserToken(): Promise<UserToken> {
  try {
    const response = await fetch(`${API_BASE}/user-token`, {
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to get user token: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error getting user token:', error);
    throw error;
  }
}

/**
 * 获取用户信息（配额、使用量等）
 */
export async function getUserInfo(): Promise<UserInfo> {
  try {
    const response = await fetch(`${API_BASE}/user-info`, {
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to get user info: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error getting user info:', error);
    throw error;
  }
}

/**
 * 获取用户使用统计
 */
export async function getUsageStats(): Promise<UsageStats> {
  try {
    const response = await fetch(`${API_BASE}/usage`, {
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to get usage stats: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error getting usage stats:', error);
    throw error;
  }
}

/**
 * 获取用户日志
 */
export async function getLogs(): Promise<LogsResponse> {
  try {
    const response = await fetch(`${API_BASE}/logs`, {
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to get logs: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error getting logs:', error);
    throw error;
  }
}

/**
 * 获取用户配置文件
 */
export async function getConfig(): Promise<ConfigResponse> {
  try {
    const response = await fetch(`${API_BASE}/config`, {
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to get config: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error getting config:', error);
    throw error;
  }
}

/**
 * 更新用户配置文件
 */
export async function updateConfig(config: string): Promise<ConfigResponse> {
  try {
    const response = await fetch(`${API_BASE}/config`, {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ config }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || `Failed to update config: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error updating config:', error);
    throw error;
  }
}

/**
 * 保存或更新提供商凭证
 */
export async function saveCredentials(payload: CredentialsPayload): Promise<CredentialsResponse> {
  try {
    const response = await fetch(`${API_BASE}/credentials`, {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || `Failed to save credentials: ${response.statusText}`);
    }

    return await response.json();
  } catch (error) {
    console.error('[CLIProxy API] Error saving credentials:', error);
    throw error;
  }
}
