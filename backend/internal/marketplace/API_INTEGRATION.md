# Marketplace 统一资源市场前端对接文档

## 概述

本文档描述 Marketplace 统一资源市场模块的后端 API，供前端开发使用。

## 数据模型

### Resource (资源)

```typescript
interface Resource {
  id: string;
  type: ResourceType;
  name: string;
  description: string;
  ownerId: string;
  ownerName: string;
  ownerAvatar?: string;

  // 定价
  price: number;           // AIZC 代币价格
  monthlyPrice?: number;   // 月订阅价格
  yearlyPrice?: number;    // 年订阅价格
  priceModel: 'free' | 'one-time' | 'monthly' | 'yearly';

  // 统计
  downloads: number;
  rating: number;          // 1-5 星
  reviewCount: number;

  // 版本
  latestVersion: string;
  versions: ResourceVersion[];

  // 标签和分类
  tags: string[];
  category: string;

  // 状态
  status: 'draft' | 'pending' | 'approved' | 'rejected';

  // 元数据 (根据类型不同)
  metadata: AIModelMetadata | APIMetadata | MCPMetadata | SkillMetadata | CLIMetadata;

  createdAt: string;
  updatedAt: string;
}

type ResourceType = 'ai-model' | 'api' | 'mcp' | 'skill' | 'cli';

interface ResourceVersion {
  id: string;
  version: string;        // 语义化版本
  changelog: string;
  downloadUrl: string;
  createdAt: string;
}

// AI 模型元数据
interface AIModelMetadata {
  provider: string;       // openai, anthropic, google
  modelId: string;        // gpt-4, claude-3-opus
  contextWindow: number;
  capabilities: string[]; // chat, completion, embedding, vision
  pricing: {
    inputPrice: number;   // 每 1K tokens
    outputPrice: number;
  };
}

// API 元数据
interface APIMetadata {
  baseUrl: string;
  endpoints: APIEndpoint[];
  authType: 'none' | 'api-key' | 'oauth2';
  rateLimit: {
    requests: number;
    period: string;
  };
}

// MCP 元数据
interface MCPMetadata {
  serverUrl: string;
  tools: MCPTool[];
  protocolVersion: string;
}

// Skill 元数据
interface SkillMetadata {
  language: string;       // python, javascript, go
  entryPoint: string;
  dependencies: string[];
  tools: string[];
}

// CLI 元数据
interface CLIMetadata {
  command: string;
  installCommand: string;
  platforms: string[];    // linux, macos, windows
}
```

### Transaction (交易)

```typescript
interface Transaction {
  id: string;
  userId: string;
  resourceId: string;
  resourceName: string;
  amount: number;         // AIZC 金额
  type: 'purchase' | 'subscription' | 'refund';
  status: 'pending' | 'completed' | 'failed';
  paymentMethod: 'aizc' | 'ait';
  createdAt: string;
  completedAt?: string;
}
```

### Review (评价)

```typescript
interface Review {
  id: string;
  userId: string;
  userName: string;
  userAvatar?: string;
  resourceId: string;
  rating: number;         // 1-5
  comment: string;
  helpful: number;        // 有用数
  isVerified: boolean;    // 是否已购买验证
  createdAt: string;
  updatedAt: string;
}
```

## API 端点

### 1. 资源管理

#### 获取资源列表

```http
GET /api/v2/marketplace/resources
```

**查询参数**:
```typescript
{
  page?: number;          // 默认: 1
  limit?: number;         // 默认: 20, 最大: 100
  type?: ResourceType;    // ai-model, api, mcp, skill, cli
  category?: string;
  search?: string;        // 关键词搜索
  sort?: 'popular' | 'newest' | 'rating' | 'price-asc' | 'price-desc';
  minPrice?: number;
  maxPrice?: number;
  tags?: string[];        // 标签过滤
}
```

**响应**:
```json
{
  "items": [
    {
      "id": "res-123",
      "type": "ai-model",
      "name": "GPT-4 Turbo",
      "description": "OpenAI 最强大的模型",
      "ownerId": "user-456",
      "ownerName": "OpenAI Official",
      "price": 100,
      "priceModel": "one-time",
      "downloads": 15000,
      "rating": 4.8,
      "reviewCount": 2300,
      "latestVersion": "1.0.0",
      "tags": ["llm", "chat", "official"],
      "category": "large-language-model",
      "status": "approved",
      "metadata": {
        "provider": "openai",
        "modelId": "gpt-4-turbo",
        "contextWindow": 128000,
        "capabilities": ["chat", "completion", "vision"],
        "pricing": {
          "inputPrice": 0.01,
          "outputPrice": 0.03
        }
      },
      "createdAt": "2026-01-15T08:00:00Z",
      "updatedAt": "2026-03-20T10:30:00Z"
    }
  ],
  "total": 1500,
  "page": 1,
  "limit": 20,
  "filters": {
    "types": [
      { "value": "ai-model", "count": 500 },
      { "value": "api", "count": 300 },
      { "value": "mcp", "count": 200 },
      { "value": "skill", "count": 400 },
      { "value": "cli", "count": 100 }
    ],
    "categories": [
      { "value": "large-language-model", "count": 200 },
      { "value": "image-generation", "count": 150 }
    ]
  }
}
```

#### 获取资源详情

```http
GET /api/v2/marketplace/resources/:id
```

**响应**: 完整 Resource 对象

#### 发布资源

```http
POST /api/v2/marketplace/resources
```

**请求体**:
```json
{
  "type": "ai-model",
  "name": "我的自定义模型",
  "description": "这是一个自定义训练的模型",
  "price": 50,
  "priceModel": "one-time",
  "tags": ["custom", "trained"],
  "category": "custom-model",
  "metadata": {
    "provider": "custom",
    "modelId": "my-model-v1",
    "contextWindow": 8192,
    "capabilities": ["chat"],
    "pricing": {
      "inputPrice": 0.005,
      "outputPrice": 0.015
    }
  }
}
```

**响应**:
```json
{
  "id": "res-789",
  "status": "pending",
  "message": "资源已提交审核，预计24小时内完成"
}
```

#### 更新资源

```http
PUT /api/v2/marketplace/resources/:id
```

#### 删除资源

```http
DELETE /api/v2/marketplace/resources/:id
```

### 2. 购买和支付

#### 购买资源

```http
POST /api/v2/marketplace/resources/:id/purchase
```

**请求体**:
```json
{
  "paymentType": "one-time",  // one-time, monthly, yearly
  "useAIT": false             // 是否使用 AIT 代币支付
}
```

**响应**:
```json
{
  "transactionId": "txn-456",
  "status": "completed",
  "amount": 100,
  "currency": "AIZC",
  "message": "购买成功",
  "accessGranted": true,
  "downloadUrl": "https://..."
}
```

#### 获取用户已购资源

```http
GET /api/v2/marketplace/purchases
```

**响应**:
```json
{
  "items": [
    {
      "resourceId": "res-123",
      "resourceName": "GPT-4 Turbo",
      "purchasedAt": "2026-03-20T10:30:00Z",
      "expiresAt": null,           // 订阅制会有过期时间
      "accessKey": "ak-xxx",       // 访问密钥
      "usage": {
        "calls": 1500,
        "quota": 10000             // 配额限制
      }
    }
  ]
}
```

#### 取消订阅

```http
POST /api/v2/marketplace/purchases/:resourceId/cancel
```

### 3. 评价系统

#### 获取资源评价

```http
GET /api/v2/marketplace/resources/:id/reviews?page=1&limit=20&sort=newest
```

**响应**:
```json
{
  "items": [
    {
      "id": "rev-123",
      "userId": "user-789",
      "userName": "张三",
      "userAvatar": "https://...",
      "rating": 5,
      "comment": "非常好用的模型，响应速度快！",
      "helpful": 23,
      "isVerified": true,
      "createdAt": "2026-03-15T08:00:00Z"
    }
  ],
  "total": 2300,
  "stats": {
    "average": 4.8,
    "distribution": {
      "5": 1800,
      "4": 350,
      "3": 100,
      "2": 30,
      "1": 20
    }
  }
}
```

#### 提交评价

```http
POST /api/v2/marketplace/resources/:id/reviews
```

**请求体**:
```json
{
  "rating": 5,
  "comment": "非常好用的模型！"
}
```

**注意**: 只有购买过该资源的用户才能评价

#### 标记评价有用

```http
POST /api/v2/marketplace/reviews/:id/helpful
```

### 4. 搜索和推荐

#### 搜索资源

```http
GET /api/v2/marketplace/search?q=GPT&filters={"type":"ai-model"}
```

**响应**:
```json
{
  "items": [/* Resource 数组 */],
  "total": 150,
  "suggestions": ["GPT-4", "GPT-3.5", "ChatGPT"],
  "facets": {
    "types": [...],
    "categories": [...],
    "priceRanges": [...]
  }
}
```

#### AI 推荐

```http
GET /api/v2/marketplace/recommendations?limit=10
```

**响应**:
```json
{
  "items": [/* Resource 数组 */],
  "reason": "基于您的历史购买和使用习惯推荐"
}
```

#### 热门资源

```http
GET /api/v2/marketplace/trending?period=week&limit=10
```

**period**: day, week, month

### 5. 版本管理

#### 获取版本列表

```http
GET /api/v2/marketplace/resources/:id/versions
```

**响应**:
```json
{
  "items": [
    {
      "id": "ver-123",
      "version": "1.2.0",
      "changelog": "- 优化性能\n- 修复bug",
      "downloadUrl": "https://...",
      "createdAt": "2026-03-20T10:00:00Z"
    }
  ]
}
```

#### 发布新版本

```http
POST /api/v2/marketplace/resources/:id/versions
```

**请求体**:
```json
{
  "version": "1.2.0",
  "changelog": "- 优化性能\n- 修复bug",
  "file": "..."  // 文件上传
}
```

## 错误处理

### 错误响应格式

```json
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "资源不存在",
    "details": {
      "resourceId": "res-123"
    }
  }
}
```

### 错误码列表

| 错误码 | HTTP状态 | 说明 |
|--------|----------|------|
| RESOURCE_NOT_FOUND | 404 | 资源不存在 |
| RESOURCE_ALREADY_EXISTS | 409 | 资源已存在 |
| INSUFFICIENT_BALANCE | 400 | AIZC 余额不足 |
| ALREADY_PURCHASED | 400 | 已购买该资源 |
| REVIEW_NOT_ALLOWED | 403 | 未购买不能评价 |
| ALREADY_REVIEWED | 400 | 已评价过 |
| VERSION_EXISTS | 409 | 版本号已存在 |
| INVALID_VERSION | 400 | 版本号格式无效 |
| PAYMENT_FAILED | 500 | 支付失败 |

## 前端集成示例

### React Hook

```typescript
import { useState, useCallback } from 'react';

export function useMarketplace() {
  const [resources, setResources] = useState<Resource[]>([]);
  const [loading, setLoading] = useState(false);

  // 获取资源列表
  const fetchResources = useCallback(async (filters?: Filters) => {
    setLoading(true);
    const params = new URLSearchParams(filters);
    const res = await fetch(`/api/v2/marketplace/resources?${params}`);
    const data = await res.json();
    setResources(data.items);
    setLoading(false);
    return data;
  }, []);

  // 购买资源
  const purchaseResource = useCallback(async (resourceId: string, paymentType: string) => {
    const res = await fetch(`/api/v2/marketplace/resources/${resourceId}/purchase`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ paymentType }),
    });
    return res.json();
  }, []);

  return { resources, loading, fetchResources, purchaseResource };
}
```

### 资源卡片组件

```tsx
function ResourceCard({ resource }: { resource: Resource }) {
  return (
    <div className="resource-card">
      <div className="resource-header">
        <ResourceIcon type={resource.type} />
        <h3>{resource.name}</h3>
        <span className="badge">{resource.type}</span>
      </div>

      <p className="description">{resource.description}</p>

      <div className="resource-meta">
        <div className="rating">
          <StarIcon /> {resource.rating} ({resource.reviewCount})
        </div>
        <div className="downloads">
          <DownloadIcon /> {resource.downloads}
        </div>
      </div>

      <div className="resource-footer">
        <div className="price">
          {resource.price === 0 ? '免费' : `${resource.price} AIZC`}
        </div>
        <button onClick={() => handlePurchase(resource.id)}>
          购买
        </button>
      </div>
    </div>
  );
}
```

## 测试环境

- **开发环境**: `http://localhost:8080/api/v2`
- **测试环境**: `https://api-staging.example.com/api/v2`
- **生产环境**: `https://api.example.com/api/v2`

---

**最后更新**: 2026-03-25
**版本**: v1.0.0
