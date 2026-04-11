# CLIProxyAPI 集成详细说明

## 📡 API 架构

### 整体架构

```
┌─────────────────┐
│  前端组件       │
│  (React)        │
└────────┬────────┘
         │
         ↓
┌─────────────────────────────┐
│  cliproxyApiClient.ts       │
│  (统一 API 客户端)          │
└────────┬────────────────────┘
         │
         ↓
┌─────────────────────────────┐
│  backend/gateway/routes/    │
│  miner/index.js             │
│  (Node.js 代理层)           │
└────────┬────────────────────┘
         │
         ↓
┌─────────────────────────────┐
│  CLIProxyAPI                │
│  (Python FastAPI)           │
│  外部项目                   │
└─────────────────────────────┘
```

---

## 🔑 认证机制

### JWT Token 流程

```typescript
// 1. 从 Keycloak 获取 Token
const keycloakToken = localStorage.getItem('keycloak_token');

// 2. 所有请求自动携带 Token
axios.defaults.headers.common['Authorization'] = `Bearer ${keycloakToken}`;

// 3. Gateway 验证 Token 并提取 user_id
// backend/gateway/routes/miner/index.js
const userId = req.user.sub; // 从 JWT 解析

// 4. 转发到 CLIProxyAPI 时携带 user_id
const response = await axios.get(`${CLIPROXY_API_URL}/api/user/info`, {
  headers: {
    'X-User-ID': userId
  }
});
```

### Token 刷新

```typescript
// 自动刷新 Token（在 axios interceptor 中）
axios.interceptors.response.use(
  response => response,
  async error => {
    if (error.response?.status === 401) {
      // Token 过期，尝试刷新
      const newToken = await refreshKeycloakToken();
      if (newToken) {
        // 重试原请求
        error.config.headers['Authorization'] = `Bearer ${newToken}`;
        return axios.request(error.config);
      }
    }
    return Promise.reject(error);
  }
);
```

---

## 📋 API 端点详解

### 1. 用户管理 API

#### 获取/创建用户 Token

```typescript
/**
 * 获取或创建用户的 CLIProxyAPI Token
 * 首次调用会在 CLIProxyAPI 中创建用户
 */
export async function getUserToken(): Promise<string> {
  const response = await apiClient.get('/api/miner/user/token');
  return response.data.token;
}
```

**Gateway 路由**: `GET /api/miner/user/token`

**CLIProxyAPI 端点**: `GET /api/user/token`

**响应示例**:
```json
{
  "token": "sk-cliproxy-abc123...",
  "user_id": "123e4567-e89b-12d3-a456-426614174000",
  "created_at": "2026-01-18T10:00:00Z"
}
```

---

#### 获取用户信息

```typescript
/**
 * 获取用户信息（配额、使用量、状态）
 */
export async function getUserInfo(): Promise<UserInfo> {
  const response = await apiClient.get('/api/miner/user/info');
  return response.data;
}
```

**Gateway 路由**: `GET /api/miner/user/info`

**CLIProxyAPI 端点**: `GET /api/user/info`

**响应示例**:
```json
{
  "user_id": "123e4567-e89b-12d3-a456-426614174000",
  "username": "user@example.com",
  "quota": {
    "total": 1000000,
    "used": 250000,
    "remaining": 750000,
    "percentage": 25.0
  },
  "status": "active",
  "created_at": "2026-01-01T00:00:00Z",
  "last_active": "2026-01-18T10:00:00Z"
}
```

**TypeScript 类型**:
```typescript
interface UserInfo {
  user_id: string;
  username: string;
  quota: {
    total: number;
    used: number;
    remaining: number;
    percentage: number;
  };
  status: 'active' | 'inactive' | 'suspended';
  created_at: string;
  last_active: string;
}
```

---

### 2. 使用统计 API

#### 获取使用统计

```typescript
/**
 * 获取使用统计数据
 * @param params.start_date - 开始日期 (YYYY-MM-DD)
 * @param params.end_date - 结束日期 (YYYY-MM-DD)
 * @param params.group_by - 分组方式: 'day' | 'hour' | 'model'
 */
export async function getUsageStats(params: {
  start_date?: string;
  end_date?: string;
  group_by?: 'day' | 'hour' | 'model';
}): Promise<UsageStats[]> {
  const response = await apiClient.get('/api/miner/usage/stats', { params });
  return response.data;
}
```

**Gateway 路由**: `GET /api/miner/usage/stats`

**CLIProxyAPI 端点**: `GET /api/user/usage/stats`

**请求参数**:
```typescript
{
  start_date: '2026-01-01',
  end_date: '2026-01-31',
  group_by: 'day'
}
```

**响应示例**:
```json
[
  {
    "date": "2026-01-18",
    "requests": 1250,
    "tokens": 125000,
    "cost": 2.50,
    "models": {
      "gpt-4": {
        "requests": 500,
        "tokens": 50000,
        "cost": 1.50
      },
      "claude-3-sonnet": {
        "requests": 750,
        "tokens": 75000,
        "cost": 1.00
      }
    }
  }
]
```

**TypeScript 类型**:
```typescript
interface UsageStats {
  date: string;
  requests: number;
  tokens: number;
  cost: number;
  models: Record<string, {
    requests: number;
    tokens: number;
    cost: number;
  }>;
}
```

---

### 3. 日志查询 API

#### 获取日志

```typescript
/**
 * 获取 API 调用日志
 * @param params.page - 页码（从 1 开始）
 * @param params.page_size - 每页数量
 * @param params.level - 日志级别: 'info' | 'warning' | 'error'
 * @param params.start_date - 开始日期
 * @param params.end_date - 结束日期
 * @param params.model - 模型名称过滤
 */
export async function getLogs(params: {
  page?: number;
  page_size?: number;
  level?: 'info' | 'warning' | 'error';
  start_date?: string;
  end_date?: string;
  model?: string;
}): Promise<LogsResponse> {
  const response = await apiClient.get('/api/miner/logs', { params });
  return response.data;
}
```

**Gateway 路由**: `GET /api/miner/logs`

**CLIProxyAPI 端点**: `GET /api/user/logs`

**请求参数**:
```typescript
{
  page: 1,
  page_size: 50,
  level: 'error',
  start_date: '2026-01-18',
  model: 'gpt-4'
}
```

**响应示例**:
```json
{
  "total": 1250,
  "page": 1,
  "page_size": 50,
  "logs": [
    {
      "id": "log_123",
      "timestamp": "2026-01-18T10:30:00Z",
      "level": "error",
      "model": "gpt-4",
      "endpoint": "/v1/chat/completions",
      "status_code": 500,
      "error_message": "Rate limit exceeded",
      "request_id": "req_abc123",
      "tokens": 1000,
      "latency_ms": 250
    }
  ]
}
```

**TypeScript 类型**:
```typescript
interface LogEntry {
  id: string;
  timestamp: string;
  level: 'info' | 'warning' | 'error';
  model: string;
  endpoint: string;
  status_code: number;
  error_message?: string;
  request_id: string;
  tokens: number;
  latency_ms: number;
}

interface LogsResponse {
  total: number;
  page: number;
  page_size: number;
  logs: LogEntry[];
}
```

---

### 4. 配置管理 API

#### 获取配置文件

```typescript
/**
 * 获取用户的 YAML 配置文件
 */
export async function getConfig(): Promise<string> {
  const response = await apiClient.get('/api/miner/config');
  return response.data.config; // YAML 字符串
}
```

**Gateway 路由**: `GET /api/miner/config`

**CLIProxyAPI 端点**: `GET /api/user/config`

**响应示例**:
```yaml
# CLIProxyAPI 配置文件
version: "1.0"

# 全局设置
global:
  default_discount: 0.8
  max_requests_per_minute: 100

# Provider 配置
providers:
  - name: openai
    api_key: sk-...
    base_url: https://api.openai.com/v1
    models:
      - gpt-4
      - gpt-3.5-turbo

  - name: anthropic
    api_key: sk-ant-...
    base_url: https://api.anthropic.com
    models:
      - claude-3-sonnet
      - claude-3-haiku

# 定价策略
pricing:
  model_discounts:
    gpt-4: 0.9
    claude-3-sonnet: 0.85

  time_slot_discounts:
    "00:00-04:00": 0.6  # 深夜6折
    "04:00-08:00": 0.7
    "08:00-12:00": 1.0
    "12:00-16:00": 1.0
    "16:00-20:00": 0.9
    "20:00-24:00": 0.8

# 配额管理
quota:
  alert_threshold: 0.7  # 70% 告警
  stop_threshold: 0.9   # 90% 停止服务
```

---

#### 更新配置文件

```typescript
/**
 * 更新用户的 YAML 配置文件
 * @param config - YAML 格式的配置内容
 */
export async function updateConfig(config: string): Promise<void> {
  await apiClient.post('/api/miner/config', { config });
}
```

**Gateway 路由**: `POST /api/miner/config`

**CLIProxyAPI 端点**: `POST /api/user/config`

**请求体**:
```json
{
  "config": "version: \"1.0\"\nglobal:\n  default_discount: 0.8\n..."
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "配置已更新",
  "validated": true
}
```

**错误处理**:
```typescript
try {
  await updateConfig(yamlContent);
  toast.success('配置已保存');
} catch (error) {
  if (error.response?.data?.validation_errors) {
    // YAML 格式错误
    const errors = error.response.data.validation_errors;
    toast.error(`配置格式错误: ${errors.join(', ')}`);
  } else {
    toast.error('保存失败，请稍后重试');
  }
}
```

---

### 5. Provider 管理 API

#### 保存 Provider 凭证

```typescript
/**
 * 保存 AI Provider 的凭证信息
 * @param credentials - Provider 凭证
 */
export async function saveCredentials(credentials: {
  provider: string;
  api_key: string;
  base_url?: string;
  models?: string[];
}): Promise<void> {
  await apiClient.post('/api/miner/providers/credentials', credentials);
}
```

**Gateway 路由**: `POST /api/miner/providers/credentials`

**CLIProxyAPI 端点**: `POST /api/user/providers/credentials`

**请求体**:
```json
{
  "provider": "openai",
  "api_key": "sk-...",
  "base_url": "https://api.openai.com/v1",
  "models": ["gpt-4", "gpt-3.5-turbo"]
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "凭证已保存",
  "channel": "user_123e4567_openai"
}
```

---

#### 获取 Provider 列表

```typescript
/**
 * 获取用户配置的所有 Providers
 */
export async function getProviders(): Promise<Provider[]> {
  const response = await apiClient.get('/api/miner/providers');
  return response.data.providers;
}
```

**Gateway 路由**: `GET /api/miner/providers`

**CLIProxyAPI 端点**: `GET /api/user/providers`

**响应示例**:
```json
{
  "providers": [
    {
      "name": "openai",
      "channel": "user_123e4567_openai",
      "status": "active",
      "models": ["gpt-4", "gpt-3.5-turbo"],
      "created_at": "2026-01-01T00:00:00Z",
      "last_used": "2026-01-18T10:00:00Z"
    },
    {
      "name": "anthropic",
      "channel": "user_123e4567_anthropic",
      "status": "active",
      "models": ["claude-3-sonnet", "claude-3-haiku"],
      "created_at": "2026-01-05T00:00:00Z",
      "last_used": "2026-01-18T09:30:00Z"
    }
  ]
}
```

**TypeScript 类型**:
```typescript
interface Provider {
  name: string;
  channel: string;
  status: 'active' | 'inactive' | 'error';
  models: string[];
  created_at: string;
  last_used: string;
}
```

---

## 🔄 错误处理

### 标准错误响应

```json
{
  "error": {
    "code": "QUOTA_EXCEEDED",
    "message": "配额已耗尽",
    "details": {
      "used": 1000000,
      "total": 1000000
    }
  }
}
```

### 错误代码

| 错误代码 | HTTP 状态 | 说明 |
|---------|----------|------|
| `UNAUTHORIZED` | 401 | Token 无效或过期 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 资源不存在 |
| `QUOTA_EXCEEDED` | 429 | 配额耗尽 |
| `RATE_LIMIT` | 429 | 请求频率过高 |
| `INVALID_CONFIG` | 400 | 配置格式错误 |
| `PROVIDER_ERROR` | 502 | Provider API 错误 |
| `INTERNAL_ERROR` | 500 | 服务器内部错误 |

### 错误处理示例

```typescript
import { toast } from 'sonner';

async function handleApiCall() {
  try {
    const result = await getUserInfo();
    return result;
  } catch (error) {
    // 解析错误
    const errorCode = error.response?.data?.error?.code;
    const errorMessage = error.response?.data?.error?.message;

    // 根据错误代码处理
    switch (errorCode) {
      case 'UNAUTHORIZED':
        toast.error('登录已过期，请重新登录');
        // 跳转到登录页
        window.location.href = '/login';
        break;

      case 'QUOTA_EXCEEDED':
        toast.error('配额已耗尽，请充值或等待重置');
        break;

      case 'RATE_LIMIT':
        toast.warning('请求过于频繁，请稍后再试');
        break;

      case 'INVALID_CONFIG':
        toast.error(`配置错误: ${errorMessage}`);
        break;

      default:
        toast.error(errorMessage || '操作失败，请稍后重试');
    }

    throw error;
  }
}
```

---

## 🔧 开发调试

### 启用调试日志

```typescript
// cliproxyApiClient.ts
const DEBUG = import.meta.env.DEV;

if (DEBUG) {
  apiClient.interceptors.request.use(request => {
    console.log('🚀 API Request:', {
      method: request.method,
      url: request.url,
      params: request.params,
      data: request.data
    });
    return request;
  });

  apiClient.interceptors.response.use(
    response => {
      console.log('✅ API Response:', {
        url: response.config.url,
        status: response.status,
        data: response.data
      });
      return response;
    },
    error => {
      console.error('❌ API Error:', {
        url: error.config?.url,
        status: error.response?.status,
        error: error.response?.data
      });
      return Promise.reject(error);
    }
  );
}
```

### Mock 数据（开发环境）

```typescript
// 开发环境使用 Mock 数据
if (import.meta.env.DEV && import.meta.env.VITE_USE_MOCK === 'true') {
  export async function getUserInfo(): Promise<UserInfo> {
    return {
      user_id: 'mock-user-123',
      username: 'test@example.com',
      quota: {
        total: 1000000,
        used: 250000,
        remaining: 750000,
        percentage: 25.0
      },
      status: 'active',
      created_at: '2026-01-01T00:00:00Z',
      last_active: '2026-01-18T10:00:00Z'
    };
  }
}
```

---

## 📊 性能优化

### 请求缓存

```typescript
import { useQuery } from '@tanstack/react-query';

// 使用 React Query 缓存
function useMinerUserInfo() {
  return useQuery({
    queryKey: ['miner', 'userInfo'],
    queryFn: getUserInfo,
    staleTime: 5 * 60 * 1000, // 5分钟内不重新请求
    cacheTime: 10 * 60 * 1000, // 缓存10分钟
  });
}
```

### 请求去重

```typescript
// 防止重复请求
let pendingRequest: Promise<any> | null = null;

export async function getUserInfo(): Promise<UserInfo> {
  if (pendingRequest) {
    return pendingRequest;
  }

  pendingRequest = apiClient.get('/api/miner/user/info')
    .then(response => response.data)
    .finally(() => {
      pendingRequest = null;
    });

  return pendingRequest;
}
```

---

## 🧪 测试

### API 测试示例

```typescript
import { describe, it, expect, vi } from 'vitest';
import { getUserInfo } from './cliproxyApiClient';

describe('cliproxyApiClient', () => {
  it('should fetch user info successfully', async () => {
    // Mock axios
    vi.mock('axios');

    const mockData = {
      user_id: 'test-123',
      username: 'test@example.com',
      quota: { total: 1000000, used: 0, remaining: 1000000, percentage: 0 }
    };

    // 测试
    const result = await getUserInfo();
    expect(result).toEqual(mockData);
  });

  it('should handle errors correctly', async () => {
    // 测试错误处理
    await expect(getUserInfo()).rejects.toThrow();
  });
});
```

---

## 📝 最佳实践

1. **统一使用 cliproxyApiClient.ts**: 不要直接调用 axios
2. **错误处理**: 所有 API 调用都要有 try-catch
3. **类型定义**: 为所有 API 响应定义 TypeScript 类型
4. **加载状态**: 显示加载指示器
5. **用户反馈**: 使用 toast 提示操作结果
6. **请求缓存**: 使用 React Query 避免重复请求
7. **调试日志**: 开发环境启用详细日志

---

**最后更新**: 2026-01-18
**维护者**: AI Innovation Hub Team
