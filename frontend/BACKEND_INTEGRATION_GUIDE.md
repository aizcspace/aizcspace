# GAAS Platform 前端 - 后端对接指南

## 概述

本文档详细说明前端项目中所有使用 Mock 数据的位置，方便后端开发完成后进行替换。

## Mock 数据架构

### 中央 Mock 数据服务

**文件**: `src/services/mockData.ts`

该文件包含所有模拟数据，后端完成后可以直接删除或替换为真实 API 调用。

```typescript
// TODO: 后端完成后删除 - Mock 数据导出
export const MOCK_WALLETS = [...];
export const MOCK_TRANSACTIONS = [...];
export const MOCK_KNOWLEDGE_BASES = [...];
export const MOCK_JOBS = [...];
export const MOCK_TALENTS = [...];
export const MOCK_RUN_TRENDS = [...];
export const MOCK_LAUNCHPAD_PROJECTS = [...];
export const MOCK_TOKEN_ECONOMY = {...};
export const MOCK_USER_PROFILE = {...};
```

## 各页面 Mock 数据清单

### 1. Dashboard (仪表板)

**文件**: `src/features/console/dashboard/DashboardPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| Run Trends (运行趋势) | Mock | `MOCK_RUN_TRENDS` | `GET /api/v1/workflows/runs/trends` |
| 统计数据 | Mock | `MOCK_DASHBOARD_STATS` | `GET /api/v1/dashboard/stats` |
| 最近运行 | Mock | `MOCK_RECENT_RUNS` | `GET /api/v1/workflows/runs/recent` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - Dashboard 统计数据
const { data: stats } = useQuery({
  queryKey: ['dashboard', 'stats'],
  queryFn: async () => {
    try {
      return await api.getDashboardStats();
    } catch {
      return MOCK_DASHBOARD_STATS; // 删除此行
    }
  },
});
```

### 2. Wallet (钱包)

**文件**: `src/features/console/wallet/WalletPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 钱包列表 | Mock | `MOCK_WALLETS` | `GET /api/v1/wallets` |
| 交易记录 | Mock | `MOCK_TRANSACTIONS` | `GET /api/v1/wallets/:id/transactions` |
| 余额数据 | Mock | `MOCK_WALLET_BALANCE` | `GET /api/v1/wallets/:id/balance` |
| NFT 收藏 | Mock | `MOCK_NFT_COLLECTION` | `GET /api/v1/wallets/:id/nfts` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - 钱包列表
const fetchWallets = async () => {
  try {
    const response = await api.getWallets();
    return response.data;
  } catch {
    console.warn('API 调用失败，使用 Mock 数据');
    return MOCK_WALLETS; // 删除此行
  }
};
```

### 3. Knowledge (知识库)

**文件**: `src/features/console/knowledge/KnowledgePage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 知识库列表 | Mock | `MOCK_KNOWLEDGE_BASES` | `GET /api/v1/knowledge-bases` |
| 文档列表 | Mock | `MOCK_DOCUMENTS` | `GET /api/v1/knowledge-bases/:id/documents` |
| 分类数据 | Mock | `MOCK_CATEGORIES` | `GET /api/v1/knowledge-bases/categories` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - 知识库列表
const fetchKnowledgeBases = async () => {
  try {
    const response = await fetch('/api/knowledge-bases');
    if (!response.ok) throw new Error('Failed to fetch');
    return await response.json();
  } catch {
    return MOCK_KNOWLEDGE_BASES; // 删除此行
  }
};
```

### 4. Talent Market (人才市场)

**文件**: `src/features/console/talent-market/TalentMarketPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 职位列表 | Mock | `MOCK_JOBS` | `GET /api/v1/jobs` |
| 人才列表 | Mock | `MOCK_TALENTS` | `GET /api/v1/talents` |
| 分类数据 | Mock | `MOCK_JOB_CATEGORIES` | `GET /api/v1/jobs/categories` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - 职位列表
const fetchJobs = async () => {
  try {
    const response = await api.getJobs();
    return response.data;
  } catch {
    return MOCK_JOBS; // 删除此行
  }
};

// TODO: 替换为真实 API - 人才列表
const fetchTalents = async () => {
  try {
    const response = await api.getTalents();
    return response.data;
  } catch {
    return MOCK_TALENTS; // 删除此行
  }
};
```

### 5. Token Economy (代币经济)

**文件**: `src/features/console/token-economy/TokenEconomyPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| AIT 价格 | Mock | `MOCK_TOKEN_ECONOMY.price` | `GET /api/v1/tokens/ait/price` |
| 流通数据 | Mock | `MOCK_TOKEN_ECONOMY.circulation` | `GET /api/v1/tokens/ait/circulation` |
| 锁仓数据 | Mock | `MOCK_TOKEN_ECONOMY.staking` | `GET /api/v1/tokens/ait/staking` |
| 销毁数据 | Mock | `MOCK_TOKEN_ECONOMY.burn` | `GET /api/v1/tokens/ait/burn` |
| 分发数据 | Mock | `MOCK_TOKEN_ECONOMY.distribution` | `GET /api/v1/tokens/ait/distribution` |
| 释放计划 | Mock | `MOCK_TOKEN_ECONOMY.vesting` | `GET /api/v1/tokens/ait/vesting` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - Token Economy 数据
const fetchTokenEconomy = async () => {
  try {
    const response = await api.getTokenEconomy();
    return response.data;
  } catch {
    return MOCK_TOKEN_ECONOMY; // 删除此行
  }
};
```

### 6. Personal Settings (个人设置)

**文件**: `src/features/console/personal/PersonalSettingsPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 用户资料 | Mock | `MOCK_USER_PROFILE` | `GET /api/v1/users/profile` |
| API 密钥 | Mock | `MOCK_API_KEYS` | `GET /api/v1/users/api-keys` |
| 通知设置 | Mock | `MOCK_NOTIFICATION_SETTINGS` | `GET /api/v1/users/notifications/settings` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - 用户资料
const fetchUserProfile = async () => {
  try {
    const response = await api.getUserProfile();
    return response.data;
  } catch {
    return MOCK_USER_PROFILE; // 删除此行
  }
};
```

### 7. Organizations (组织管理)

**文件**: `src/features/console/organizations/OrganizationsPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 组织列表 | Mock | `MOCK_ORGANIZATIONS` | `GET /api/v1/organizations` |
| 成员列表 | Mock | `MOCK_MEMBERS` | `GET /api/v1/organizations/:id/members` |
| 活动日志 | Mock | `MOCK_ACTIVITIES` | `GET /api/v1/organizations/:id/activities` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - 组织列表
const fetchOrganizations = async () => {
  try {
    const response = await api.getOrganizations();
    return response.data;
  } catch {
    return MOCK_ORGANIZATIONS; // 删除此行
  }
};
```

### 8. Launchpad

**文件**: `src/features/console/launchpad/LaunchpadPage.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 项目列表 | Mock | `MOCK_LAUNCHPAD_PROJECTS` | `GET /api/v1/launchpad/projects` |
| 项目详情 | Mock | `MOCK_PROJECT_DETAILS` | `GET /api/v1/launchpad/projects/:id` |
| 投资数据 | Mock | `MOCK_INVESTMENT_DATA` | `GET /api/v1/launchpad/projects/:id/investments` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - Launchpad 项目列表
const fetchLaunchpadProjects = async () => {
  try {
    const response = await api.getLaunchpadProjects();
    return response.data;
  } catch {
    return MOCK_LAUNCHPAD_PROJECTS; // 删除此行
  }
};
```

### 9. Run Trends Chart

**文件**: `src/features/console/dashboard/components/RunTrendsChart.tsx`

| 数据项 | 当前状态 | Mock 数据来源 | 后端 API 建议 |
|--------|----------|---------------|---------------|
| 趋势数据 | Mock | `MOCK_RUN_TRENDS` | `GET /api/v1/workflows/runs/trends` |

**替换代码位置**:
```typescript
// TODO: 替换为真实 API - Run Trends 数据
const fetchRunTrends = async () => {
  try {
    const response = await api.getRunTrends();
    return response.data;
  } catch {
    return MOCK_RUN_TRENDS; // 删除此行
  }
};
```

## 类型定义

所有 Mock 数据都有对应的 TypeScript 类型定义，位于 `src/services/mockData.ts`:

```typescript
export interface Wallet { ... }
export interface Transaction { ... }
export interface KnowledgeBase { ... }
export interface Job { ... }
export interface Talent { ... }
export interface RunTrend { ... }
export interface LaunchpadProject { ... }
export interface TokenEconomyData { ... }
export interface UserProfile { ... }
export interface Organization { ... }
```

## 快速替换步骤

### 步骤 1: 实现后端 API

确保后端实现了上述所有 API 端点。

### 步骤 2: 更新 API 服务层

在 `src/services/api/` 目录下创建或更新对应的 API 服务:

```typescript
// src/services/api/wallet.ts
export const walletApi = {
  getWallets: () => api.get('/api/v1/wallets'),
  getTransactions: (id: string) => api.get(`/api/v1/wallets/${id}/transactions`),
  // ...
};
```

### 步骤 3: 替换 Mock 数据调用

找到所有标记 `// TODO: 替换为真实 API` 的位置，替换为真实 API 调用:

```typescript
// 替换前
const fetchData = async () => {
  try {
    return await api.getData();
  } catch {
    return MOCK_DATA; // 删除此行
  }
};

// 替换后
const fetchData = async () => {
  const response = await api.getData();
  return response.data;
};
```

### 步骤 4: 删除 Mock 数据文件

当所有 API 都替换完成后，可以删除或归档 `src/services/mockData.ts` 文件。

### 步骤 5: 测试验证

- 验证所有页面正常加载
- 验证数据正确显示
- 验证所有交互功能正常

## API 响应格式建议

为了保持前端代码的兼容性，建议后端 API 返回以下格式:

```typescript
// 成功响应
{
  "code": 200,
  "data": { ... },
  "message": "success"
}

// 列表响应
{
  "code": 200,
  "data": {
    "items": [ ... ],
    "total": 100,
    "page": 1,
    "pageSize": 20
  },
  "message": "success"
}

// 错误响应
{
  "code": 400,
  "data": null,
  "message": "Error message"
}
```

## 联系信息

如有问题，请联系前端团队。

---

**最后更新**: 2026-03-22
**文档版本**: v1.0.0
