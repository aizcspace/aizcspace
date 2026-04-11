# JavaScript/TypeScript 示例代码

## 安装依赖

```bash
npm install axios
# 或者
yarn add axios
```

## 基础客户端类

```typescript
import axios, { AxiosInstance, AxiosRequestConfig } from 'axios';

interface GAASConfig {
  apiKey?: string;
  baseURL?: string;
  timeout?: number;
}

interface ApiResponse<T = any> {
  code: number;
  message: string;
  data: T;
  request_id?: string;
  timestamp?: string;
}

class GAASClient {
  private client: AxiosInstance;
  private walletSignature?: string;

  constructor(config: GAASConfig = {}) {
    this.client = axios.create({
      baseURL: config.baseURL || 'https://api.gaas.platform/v1',
      timeout: config.timeout || 30000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (config.apiKey) {
      this.setApiKey(config.apiKey);
    }

    // 响应拦截器
    this.client.interceptors.response.use(
      (response) => response.data,
      (error) => {
        if (error.response) {
          const { code, message } = error.response.data;
          console.error(`API Error ${code}: ${message}`);
        }
        return Promise.reject(error);
      }
    );
  }

  setApiKey(apiKey: string): void {
    this.client.defaults.headers.common['Authorization'] = `Bearer ${apiKey}`;
  }

  setWalletSignature(signature: string): void {
    this.walletSignature = signature;
  }

  private async request<T>(
    method: string,
    endpoint: string,
    config: AxiosRequestConfig = {}
  ): Promise<ApiResponse<T>> {
    // 添加钱包签名头（如果需要）
    if (this.walletSignature && config.headers) {
      config.headers['X-Wallet-Signature'] = this.walletSignature;
    }

    return this.client.request<ApiResponse<T>>({
      method,
      url: endpoint,
      ...config,
    });
  }

  // ==================== 认证 ====================

  async login(email: string, password: string): Promise<ApiResponse> {
    const result = await this.request('post', '/auth/login', {
      data: { email, password },
    });

    // 自动设置token
    if (result.data?.access_token) {
      this.setApiKey(result.data.access_token);
    }

    return result;
  }

  async logout(): Promise<ApiResponse> {
    return this.request('post', '/auth/logout');
  }

  // ==================== 用户 ====================

  async getCurrentUser(): Promise<ApiResponse> {
    return this.request('get', '/users/me');
  }

  async updateUser(data: Partial<UserProfile>): Promise<ApiResponse> {
    return this.request('patch', '/users/me', { data });
  }

  async listUsers(params?: { cursor?: string; limit?: number }): Promise<ApiResponse> {
    return this.request('get', '/users', { params });
  }

  // ==================== 工作空间 ====================

  async listWorkspaces(params?: { cursor?: string; limit?: number }): Promise<ApiResponse> {
    return this.request('get', '/workspaces', { params });
  }

  async createWorkspace(data: CreateWorkspaceRequest): Promise<ApiResponse> {
    return this.request('post', '/workspaces', { data });
  }

  async getWorkspace(id: string): Promise<ApiResponse> {
    return this.request('get', `/workspaces/${id}`);
  }

  async updateWorkspace(id: string, data: Partial<CreateWorkspaceRequest>): Promise<ApiResponse> {
    return this.request('patch', `/workspaces/${id}`, { data });
  }

  async deleteWorkspace(id: string): Promise<ApiResponse> {
    return this.request('delete', `/workspaces/${id}`);
  }

  // ==================== 工作流 ====================

  async listWorkflows(params?: { workspace_id: string; cursor?: string; limit?: number }): Promise<ApiResponse> {
    return this.request('get', '/workflows', { params });
  }

  async createWorkflow(data: CreateWorkflowRequest): Promise<ApiResponse> {
    return this.request('post', '/workflows', { data });
  }

  async executeWorkflow(id: string, inputs: Record<string, any> = {}, sync: boolean = false): Promise<ApiResponse> {
    return this.request('post', `/workflows/${id}/execute`, {
      data: { inputs, sync },
    });
  }

  // ==================== 矿工 ====================

  async registerMiner(data: RegisterMinerRequest): Promise<ApiResponse> {
    return this.request('post', '/miners', { data });
  }

  async getMinerEarnings(id: string, params?: { period?: string }): Promise<ApiResponse> {
    return this.request('get', `/miners/${id}/earnings`, { params });
  }

  // ==================== DEX ====================

  async getTradingPairs(): Promise<ApiResponse> {
    return this.request('get', '/dex/pairs');
  }

  async createOrder(data: CreateOrderRequest): Promise<ApiResponse> {
    return this.request('post', '/dex/orders', { data });
  }

  async swap(data: SwapRequest): Promise<ApiResponse> {
    return this.request('post', '/dex/swap', { data });
  }

  async cancelOrder(orderId: string): Promise<ApiResponse> {
    return this.request('delete', `/dex/orders/${orderId}`);
  }

  // ==================== 代币 ====================

  async getTokenBalance(symbol: string): Promise<ApiResponse> {
    return this.request('get', `/tokens/${symbol}/balance`);
  }

  async transferToken(symbol: string, data: TransferRequest): Promise<ApiResponse> {
    return this.request('post', `/tokens/${symbol}/transfer`, { data });
  }

  async stakeToken(symbol: string, data: StakeRequest): Promise<ApiResponse> {
    return this.request('post', `/tokens/${symbol}/stake`, { data });
  }

  async unstakeToken(symbol: string, stakeId: string): Promise<ApiResponse> {
    return this.request('post', `/tokens/${symbol}/unstake`, { data: { stake_id: stakeId } });
  }

  // ==================== 知识库 ====================

  async createKnowledgeBase(data: CreateKnowledgeBaseRequest): Promise<ApiResponse> {
    return this.request('post', '/knowledge/bases', { data });
  }

  async queryKnowledgeBase(id: string, query: string, topK: number = 5): Promise<ApiResponse> {
    return this.request('post', `/knowledge/bases/${id}/query`, {
      data: { query, top_k: topK },
    });
  }

  async uploadDocument(kbId: string, file: File, metadata?: Record<string, any>): Promise<ApiResponse> {
    const formData = new FormData();
    formData.append('file', file);
    if (metadata) {
      formData.append('metadata', JSON.stringify(metadata));
    }

    return this.request('post', `/knowledge/bases/${kbId}/documents`, {
      data: formData,
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  }

  // ==================== Webhook ====================

  async createWebhook(data: CreateWebhookRequest): Promise<ApiResponse> {
    return this.request('post', '/webhooks', { data });
  }

  async listWebhooks(): Promise<ApiResponse> {
    return this.request('get', '/webhooks');
  }

  async deleteWebhook(id: string): Promise<ApiResponse> {
    return this.request('delete', `/webhooks/${id}`);
  }
}

// 类型定义
interface UserProfile {
  username?: string;
  avatar?: string;
  bio?: string;
  website?: string;
}

interface CreateWorkspaceRequest {
  name: string;
  description?: string;
  settings?: WorkspaceSettings;
}

interface WorkspaceSettings {
  default_model?: string;
  rag_enabled?: boolean;
  mcp_enabled?: boolean;
  max_tokens_per_request?: number;
}

interface CreateWorkflowRequest {
  name: string;
  description?: string;
  workspace_id: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

interface WorkflowNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: Record<string, any>;
}

interface WorkflowEdge {
  source: string;
  target: string;
}

interface RegisterMinerRequest {
  name: string;
  hardware: MinerHardware;
}

interface MinerHardware {
  cpu: string;
  memory: string;
  gpu: string;
  storage: string;
  network: string;
}

interface CreateOrderRequest {
  pair_id: string;
  side: 'buy' | 'sell';
  type: 'limit' | 'market';
  price?: string;
  amount: string;
  time_in_force?: 'GTC' | 'IOC' | 'FOK';
}

interface SwapRequest {
  from_token: string;
  to_token: string;
  amount_in: string;
  min_amount_out?: string;
  slippage_tolerance?: number;
}

interface TransferRequest {
  to_address: string;
  amount: string;
  memo?: string;
}

interface StakeRequest {
  amount: string;
  duration_days: number;
  auto_compound?: boolean;
}

interface CreateKnowledgeBaseRequest {
  name: string;
  description?: string;
  workspace_id: string;
  config?: KnowledgeBaseConfig;
}

interface KnowledgeBaseConfig {
  embedding_model?: string;
  chunk_size?: number;
  chunk_overlap?: number;
}

interface CreateWebhookRequest {
  url: string;
  events: string[];
  secret?: string;
}

export default GAASClient;
```

## React Hook

```typescript
// useGAAS.ts
import { useState, useCallback } from 'react';
import GAASClient from './GAASClient';

const client = new GAASClient({
  apiKey: process.env.REACT_APP_GAAS_API_KEY,
});

export function useGAAS() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const execute = useCallback(async <T,>(
    operation: () => Promise<T>
  ): Promise<T | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const result = await operation();
      return result;
    } catch (err) {
      setError(err as Error);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    return execute(() => client.login(email, password));
  }, [execute]);

  const getWorkspaces = useCallback(async () => {
    return execute(() => client.listWorkspaces());
  }, [execute]);

  const createWorkspace = useCallback(async (data: CreateWorkspaceRequest) => {
    return execute(() => client.createWorkspace(data));
  }, [execute]);

  const executeWorkflow = useCallback(async (id: string, inputs: Record<string, any>) => {
    return execute(() => client.executeWorkflow(id, inputs));
  }, [execute]);

  return {
    client,
    loading,
    error,
    login,
    getWorkspaces,
    createWorkspace,
    executeWorkflow,
  };
}
```

## Node.js 服务端示例

```javascript
const express = require('express');
const crypto = require('crypto');
const GAASClient = require('./GAASClient');

const app = express();
app.use(express.json());

const WEBHOOK_SECRET = process.env.WEBHOOK_SECRET;

// Webhook签名验证
function verifyWebhookSignature(payload, signature, secret) {
  const expected = crypto
    .createHmac('sha256', secret)
    .update(payload)
    .digest('hex');
  
  return crypto.timingSafeEqual(
    Buffer.from(`sha256=${expected}`),
    Buffer.from(signature)
  );
}

// Webhook处理端点
app.post('/webhooks/gaas', (req, res) => {
  const signature = req.headers['x-gaas-signature'];
  const payload = JSON.stringify(req.body);
  
  if (!verifyWebhookSignature(payload, signature, WEBHOOK_SECRET)) {
    return res.status(401).json({ error: 'Invalid signature' });
  }
  
  const event = req.body;
  
  switch (event.type) {
    case 'workflow.executed':
      handleWorkflowExecuted(event.data);
      break;
    case 'order.filled':
      handleOrderFilled(event.data);
      break;
    case 'token.transfer':
      handleTokenTransfer(event.data);
      break;
    default:
      console.log('Unhandled event:', event.type);
  }
  
  res.json({ status: 'ok' });
});

function handleWorkflowExecuted(data) {
  console.log(`Workflow ${data.workflow_id} completed:`, data.status);
  // 发送通知、更新数据库等
}

function handleOrderFilled(data) {
  console.log(`Order ${data.order_id} filled:`, data.filled_amount);
  // 更新持仓、发送通知等
}

function handleTokenTransfer(data) {
  console.log(`Token transfer:`, data.amount, data.symbol);
  // 更新余额、记录交易等
}

// API代理示例
app.get('/api/workspaces', async (req, res) => {
  try {
    const client = new GAASClient({ apiKey: req.user.apiKey });
    const workspaces = await client.listWorkspaces();
    res.json(workspaces);
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

app.listen(3000, () => {
  console.log('Server running on port 3000');
});
```

## 错误处理

```typescript
class GAASError extends Error {
  constructor(
    public code: number,
    public message: string,
    public details?: any
  ) {
    super(message);
    this.name = 'GAASError';
  }
}

class GAASClientWithErrorHandling extends GAASClient {
  async request<T>(method: string, endpoint: string, config?: any): Promise<ApiResponse<T>> {
    try {
      return await super.request(method, endpoint, config);
    } catch (error: any) {
      if (error.response) {
        const { code, message, details } = error.response.data;
        throw new GAASError(code, message, details);
      }
      throw error;
    }
  }
}

// 使用示例
async function safeOperation() {
  const client = new GAASClientWithErrorHandling();
  
  try {
    const result = await client.getCurrentUser();
    console.log('User:', result.data);
  } catch (error) {
    if (error instanceof GAASError) {
      switch (error.code) {
        case 401:
          console.error('Token expired, please login again');
          break;
        case 429:
          console.error('Rate limit exceeded, please try again later');
          break;
        case 403:
          console.error('Permission denied');
          break;
        default:
          console.error('API Error:', error.message);
      }
    }
  }
}
```
