---
name: console-dev
description: GAAS Platform Console 控制台开发最佳实践。涵盖 33 个功能模块的组件设计、页面布局、状态管理和 API 集成。
trigger:
  - "Console 开发"
  - "控制台"
  - "功能模块"
  - "工作台"
  - "市场"
allowed-tools: Read, Edit, Bash, Agent
---

# GAAS Console 开发指南

## 何时使用

- 开发新的 Console 功能模块
- 重构现有 Console 组件
- 设计工作台布局
- 实现市场功能
- 集成区块链模块

## Console 架构

### 功能模块分类

```
features/console/
├── ai-model-market/       # AI 模型市场
├── api-market/           # API 市场
├── skill-market/         # 技能市场
├── talent-market/        # 人才市场
├── mcp-market/           # MCP 市场
├── dev-workbench/        # 开发工作台
├── video-workbench/      # 视频工作台
├── quant-workbench/      # 量化工作台
├── aizc/                 # AIZC 工作空间
├── wallet/               # 多链钱包
├── bridge/               # 跨链桥接
├── token-economy/        # 代币经济
├── investment/           # 投资管理
├── miner/                # 矿工控制台
├── billing/              # 计费系统
├── monitoring/           # 系统监控
├── organizations/        # 组织管理
├── workflows/            # 可视化工作流
├── knowledge/            # 知识库管理
└── ...                   # 其他模块
```

### 目录结构

```
feature-name/
├── api/                   # API 调用
│   └── index.ts
├── components/           # 组件
│   ├── FeatureList.tsx
│   ├── FeatureCard.tsx
│   └── FeatureDetail.tsx
├── hooks/                # 自定义 Hooks
│   └── useFeature.ts
├── pages/                # 页面组件
│   ├── ListPage.tsx
│   └── DetailPage.tsx
├── store/                # 状态管理 (可选)
│   └── featureStore.ts
├── types/                # 类型定义
│   └── index.ts
└── utils/                # 工具函数 (可选)
    └── helpers.ts
```

## 组件设计模式

### 1. 功能模块入口组件

```typescript
// features/console/ai-model-market/pages/MarketPage.tsx
import { useQuery } from '@tanstack/react-query';
import { ModelList } from '../components/ModelList';
import { ModelFilter } from '../components/ModelFilter';
import { fetchModels } from '../api';

export function MarketPage() {
  const [filters, setFilters] = useState<ModelFilters>({});
  const { data: models, isLoading } = useQuery({
    queryKey: ['ai-models', filters],
    queryFn: () => fetchModels(filters),
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="AI 模型市场"
        description="发现和部署最先进的 AI 模型"
      />
      <ModelFilter onChange={setFilters} />
      {isLoading ? (
        <LoadingGrid />
      ) : (
        <ModelList models={models || []} />
      )}
    </div>
  );
}
```

### 2. 列表组件

```typescript
// features/console/ai-model-market/components/ModelList.tsx
import { ModelCard } from './ModelCard';
import type { AIModel } from '../types';

interface ModelListProps {
  models: AIModel[];
}

export function ModelList({ models }: ModelListProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {models.map((model) => (
        <ModelCard key={model.id} model={model} />
      ))}
    </div>
  );
}
```

### 3. 卡片组件

```typescript
// features/console/ai-model-market/components/ModelCard.tsx
import { Card, CardHeader, CardContent, CardFooter } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import type { AIModel } from '../types';

interface ModelCardProps {
  model: AIModel;
}

export function ModelCard({ model }: ModelCardProps) {
  const navigate = useNavigate();

  return (
    <Card className="hover:shadow-lg transition-shadow">
      <CardHeader>
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-semibold">{model.name}</h3>
          <Badge variant={model.status === 'active' ? 'default' : 'secondary'}>
            {model.status}
          </Badge>
        </div>
        <p className="text-sm text-gray-500">{model.provider}</p>
      </CardHeader>
      <CardContent>
        <p className="text-sm line-clamp-3">{model.description}</p>
        <div className="mt-4 flex items-center gap-4">
          <span className="text-lg font-bold">${model.price}/1K tokens</span>
          <span className="text-sm text-gray-500">
            {model.downloads.toLocaleString()} 下载
          </span>
        </div>
      </CardContent>
      <CardFooter className="flex gap-2">
        <Button
          variant="outline"
          onClick={() => navigate(`/console/ai-model-market/${model.id}`)}
        >
          查看详情
        </Button>
        <Button onClick={() => handleDeploy(model.id)}>
          部署
        </Button>
      </CardFooter>
    </Card>
  );
}
```

## API 集成模式

### 1. API 定义

```typescript
// features/console/ai-model-market/api/index.ts
import { apiClient } from '@/services/api';
import type { AIModel, ModelFilters, ModelListResponse } from '../types';

export async function fetchModels(filters: ModelFilters): Promise<AIModel[]> {
  const response = await apiClient.get<ModelListResponse>('/api/v1/ai-models', {
    params: filters,
  });
  return response.data.models;
}

export async function fetchModelDetail(id: string): Promise<AIModel> {
  const response = await apiClient.get<{ model: AIModel }>(`/api/v1/ai-models/${id}`);
  return response.data.model;
}

export async function deployModel(id: string, config: DeployConfig): Promise<void> {
  await apiClient.post(`/api/v1/ai-models/${id}/deploy`, config);
}
```

### 2. React Query Hooks

```typescript
// features/console/ai-model-market/hooks/useModels.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { fetchModels, fetchModelDetail, deployModel } from '../api';
import type { ModelFilters, DeployConfig } from '../types';

export function useModels(filters: ModelFilters) {
  return useQuery({
    queryKey: ['ai-models', filters],
    queryFn: () => fetchModels(filters),
    staleTime: 5 * 60 * 1000, // 5分钟
  });
}

export function useModelDetail(id: string) {
  return useQuery({
    queryKey: ['ai-model', id],
    queryFn: () => fetchModelDetail(id),
    enabled: !!id,
  });
}

export function useDeployModel() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, config }: { id: string; config: DeployConfig }) =>
      deployModel(id, config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-models'] });
    },
  });
}
```

## 状态管理

### 1. Zustand Store (跨组件状态)

```typescript
// features/console/ai-model-market/store/modelStore.ts
import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type { ModelFilters, ViewMode } from '../types';

interface ModelState {
  filters: ModelFilters;
  viewMode: ViewMode;
  selectedModelIds: string[];
  setFilters: (filters: ModelFilters) => void;
  setViewMode: (mode: ViewMode) => void;
  toggleModelSelection: (id: string) => void;
  clearSelection: () => void;
}

export const useModelStore = create<ModelState>()(
  devtools(
    persist(
      (set) => ({
        filters: {},
        viewMode: 'grid',
        selectedModelIds: [],
        setFilters: (filters) => set({ filters }),
        setViewMode: (mode) => set({ viewMode: mode }),
        toggleModelSelection: (id) =>
          set((state) => ({
            selectedModelIds: state.selectedModelIds.includes(id)
              ? state.selectedModelIds.filter((i) => i !== id)
              : [...state.selectedModelIds, id],
          })),
        clearSelection: () => set({ selectedModelIds: [] }),
      }),
      {
        name: 'model-store',
      }
    )
  )
);
```

## 路由配置

```typescript
// src/routes/console.tsx
import { Route } from 'react-router-dom';
import { ConsoleLayout } from '@/features/console/layouts/ConsoleLayout';

export const consoleRoutes = [
  {
    path: '/console',
    element: <ConsoleLayout />,
    children: [
      {
        path: 'ai-model-market',
        lazy: () => import('@/features/console/ai-model-market/pages/MarketPage'),
      },
      {
        path: 'ai-model-market/:id',
        lazy: () => import('@/features/console/ai-model-market/pages/DetailPage'),
      },
      {
        path: 'workflows',
        lazy: () => import('@/features/console/workflows/pages/WorkflowsPage'),
      },
      {
        path: 'wallet',
        lazy: () => import('@/features/console/wallet/pages/WalletPage'),
      },
      // ... 其他模块
    ],
  },
];
```

## 工作台模式

### Dev Workbench

```typescript
// features/console/dev-workbench/pages/DevWorkbenchPage.tsx
export function DevWorkbenchPage() {
  return (
    <div className="flex h-full">
      <Sidebar>
        <FileExplorer />
        <PackageManager />
      </Sidebar>
      <MainContent>
        <CodeEditor />
        <Terminal />
      </MainContent>
      <RightSidebar>
        <AIAssistant />
        <Preview />
      </RightSidebar>
    </div>
  );
}
```

### 量化工作台

```typescript
// features/console/quant-workbench/pages/QuantWorkbenchPage.tsx
export function QuantWorkbenchPage() {
  return (
    <div className="space-y-6">
      <StrategyEditor />
      <BacktestPanel />
      <LiveTradingPanel />
      <RiskManagementPanel />
    </div>
  );
}
```

## Web3 集成

### 钱包连接

```typescript
// features/console/wallet/hooks/useWallet.ts
import { useWallet } from '@aptos-labs/wallet-adapter-react';

export function useGAASWallet() {
  const { account, wallet, connect, disconnect } = useWallet();

  return {
    address: account?.address,
    isConnected: !!account,
    connect,
    disconnect,
    signTransaction: wallet?.signTransaction,
  };
}
```

### 合约交互

```typescript
// features/console/wallet/api/contract.ts
import { AptosClient } from '@aptos-labs/ts-sdk';

const client = new AptosClient('https://fullnode.mainnet.aptoslabs.com');

export async function getTokenBalance(address: string, tokenType: string): Promise<string> {
  const resource = await client.getAccountResource(
    address,
    `0x1::coin::CoinStore<${tokenType}>`
  );
  return resource.data.coin.value;
}
```

## 最佳实践

1. **组件拆分**: 每个组件不超过 300 行
2. **Props 类型**: 始终定义 Props 接口
3. **错误处理**: 使用 ErrorBoundary 捕获错误
4. **加载状态**: 统一使用 Skeleton 组件
5. **空状态**: 提供友好的空状态提示
6. **权限控制**: 使用 RBAC 组件控制访问
7. **数据刷新**: 使用 React Query 的 refetch
8. **性能优化**: 使用 React.memo 和 useMemo

## 33 个功能模块

### 市场类 (5个)
- ai-model-market: AI 模型市场
- api-market: API 市场
- skill-market: 技能市场
- talent-market: 人才市场
- mcp-market: MCP 市场

### 工作台类 (4个)
- dev-workbench: 开发工作台
- video-workbench: 视频工作台
- quant-workbench: 量化工作台
- aizc: AIZC 工作空间

### 区块链类 (5个)
- wallet: 多链钱包
- bridge: 跨链桥接
- token-economy: 代币经济
- investment: 投资管理
- miner: 矿工控制台

### 系统管理类 (8个)
- billing: 计费系统
- monitoring: 系统监控
- organizations: 组织管理
- api-keys: API 密钥管理
- routing-stats: 路由统计
- personal: 个人设置

### 协作与社区类 (3个)
- community: 社区功能
- forum: 论坛
- notifications: 通知中心

### 核心功能 (5个)
- workflows: 可视化工作流
- knowledge: 知识库
- integrations: 第三方集成
- projects: 项目管理
- workspace: 工作空间

### 其他功能 (3个)
- deploy: 部署管理
- exchange-rates: 汇率服务
- components: 共享组件
