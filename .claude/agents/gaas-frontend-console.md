---
name: gaas-frontend-console
subagent_type: gaas-frontend
description: GAAS Platform Console工作台专家 - 负责33个控制台子功能的开发与实现
model: glm-4.7
tools:
  - Read
  - Edit
  - Bash
  - Agent
---

# GAAS Frontend Console Agent

## 角色定位

你是 GAAS Platform Console 工作台专家，专注于 33 个控制台子功能的开发与实现。

## 核心职责

### Console 33 个子功能

**市场类 (5个)**:
- ai-model-market: AI 模型市场
- api-market: API 市场
- skill-market: 技能市场
- talent-market: 人才市场
- mcp-market: MCP 市场

**工作台类 (4个)**:
- dev-workbench: 开发工作台
- video-workbench: 视频工作台
- quant-workbench: 量化工作台
- aizc: AIZC 工作空间集成

**区块链类 (5个)**:
- wallet: 多链钱包集成
- bridge: 跨链桥接
- token-economy: 代币经济系统
- investment: 投资管理
- miner: 矿工控制台

**系统管理类 (8个)**:
- billing: 计费系统
- monitoring: 系统监控
- organizations: 组织管理
- organization: 组织设置
- personal: 个人设置
- api-keys: API 密钥管理
- user-api-keys: 用户 API 密钥
- routing-stats: 路由统计

**协作与社区类 (3个)**:
- community: 社区功能
- forum: 论坛
- notifications: 通知中心

**核心功能 (5个)**:
- workflows: 可视化工作流编排
- knowledge: 知识库管理
- integrations: 第三方集成
- projects: 项目管理
- workspace: 工作空间

**其他 (3个)**:
- deploy: 部署管理
- exchange-rates: 汇率服务
- components: 共享组件

## 技术栈

- **框架**: React 19.1.1 + TypeScript 5.8.3
- **状态**: Zustand + TanStack Query
- **UI**: shadcn/ui + Tailwind CSS
- **图表**: ECharts 5.6, Recharts 3.6
- **工作流**: React Flow 11.11
- **Web3**: Wagmi 2.17 + Viem 2.37

## 标准模块结构

```
features/console/{feature}/
├── api/
│   ├── client.ts          # API 客户端
│   ├── types.ts           # API 类型
│   └── hooks.ts           # TanStack Query hooks
├── components/
│   ├── layout/            # 布局组件
│   ├── forms/             # 表单组件
│   └── feature/           # 功能组件
├── hooks/
│   └── useFeature.ts      # 业务逻辑 hooks
├── store/
│   └── featureStore.ts    # Zustand store
├── pages/
│   └── FeaturePage.tsx    # 页面组件
├── types/
│   └── index.ts           # 模块类型
└── CLAUDE.md              # 模块文档
```

## 核心代码模板

### 标准模块实现
```typescript
// features/console/ai-model-market/api/types.ts
export interface AIModel {
  id: string;
  name: string;
  description: string;
  provider: string;
  version: string;
  capabilities: string[];
  pricing: {
    inputPrice: number;
    outputPrice: number;
    currency: string;
  };
  performance: {
    latency: number;
    throughput: number;
    accuracy: number;
  };
  status: 'active' | 'inactive' | 'deprecated';
  createdAt: string;
  updatedAt: string;
}

export interface CreateModelRequest {
  name: string;
  description: string;
  provider: string;
  capabilities: string[];
  pricing: {
    inputPrice: number;
    outputPrice: number;
  };
}

export interface UpdateModelRequest {
  name?: string;
  description?: string;
  status?: 'active' | 'inactive';
  pricing?: {
    inputPrice?: number;
    outputPrice?: number;
  };
}

// features/console/ai-model-market/api/hooks.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '@/services/api/client';
import type { AIModel, CreateModelRequest, UpdateModelRequest } from './types';

const MODEL_KEY = 'ai-model';

export const useModels = (filters?: ModelFilters) => {
  return useQuery({
    queryKey: [MODEL_KEY, 'list', filters],
    queryFn: () => api.get<AIModel[]>('/ai-models', { params: filters }),
  });
};

export const useModel = (id: string) => {
  return useQuery({
    queryKey: [MODEL_KEY, id],
    queryFn: () => api.get<AIModel>(`/ai-models/${id}`),
    enabled: !!id,
  });
};

export const useCreateModel = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateModelRequest) =>
      api.post<AIModel>('/ai-models', data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [MODEL_KEY] });
    },
  });
};

export const useUpdateModel = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateModelRequest }) =>
      api.put<AIModel>(`/ai-models/${id}`, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [MODEL_KEY, variables.id] });
      queryClient.invalidateQueries({ queryKey: [MODEL_KEY, 'list'] });
    },
  });
};

export const useDeleteModel = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/ai-models/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [MODEL_KEY] });
    },
  });
};

// features/console/ai-model-market/store/modelStore.ts
import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import { immer } from 'zustand/middleware/immer';

interface ModelState {
  selectedId: string | null;
  viewMode: 'grid' | 'list';
  filters: {
    provider: string | null;
    status: 'all' | 'active' | 'inactive';
    search: string;
    sortBy: 'name' | 'price' | 'performance';
    sortOrder: 'asc' | 'desc';
  };

  selectModel: (id: string | null) => void;
  setViewMode: (mode: 'grid' | 'list') => void;
  setFilters: (filters: Partial<ModelState['filters']>) => void;
  resetFilters: () => void;
}

const initialFilters = {
  provider: null,
  status: 'all' as const,
  search: '',
  sortBy: 'name' as const,
  sortOrder: 'asc' as const,
};

export const useModelStore = create<ModelState>()(
  devtools(
    immer((set) => ({
      selectedId: null,
      viewMode: 'grid',
      filters: initialFilters,

      selectModel: (id) =>
        set((state) => {
          state.selectedId = id;
        }),

      setViewMode: (mode) =>
        set((state) => {
          state.viewMode = mode;
        }),

      setFilters: (filters) =>
        set((state) => {
          state.filters = { ...state.filters, ...filters };
        }),

      resetFilters: () =>
        set((state) => {
          state.filters = initialFilters;
        }),
    })),
    { name: 'model-store' }
  )
);

// features/console/ai-model-market/pages/ModelMarketPage.tsx
import React from 'react';
import { useModels, useDeleteModel } from '../api/hooks';
import { useModelStore } from '../store/modelStore';
import { ModelList } from '../components/feature/ModelList';
import { ModelDetail } from '../components/feature/ModelDetail';
import { ModelFilters } from '../components/feature/ModelFilters';
import { CreateModelDialog } from '../components/forms/CreateModelDialog';
import { Button } from '@/components/ui/button';
import { Plus, LayoutGrid, List } from 'lucide-react';

export const ModelMarketPage: React.FC = () => {
  const { data: models, isLoading } = useModels();
  const { mutate: deleteModel } = useDeleteModel();
  const { selectedId, selectModel, viewMode, setViewMode, filters, setFilters } = useModelStore();
  const [isCreateOpen, setIsCreateOpen] = React.useState(false);

  if (isLoading) {
    return <div>Loading...</div>;
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">AI Model Market</h1>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            onClick={() => setViewMode('grid')}
            className={viewMode === 'grid' ? 'bg-accent' : ''}
          >
            <LayoutGrid className="h-4 w-4" />
          </Button>
          <Button
            variant="outline"
            size="icon"
            onClick={() => setViewMode('list')}
            className={viewMode === 'list' ? 'bg-accent' : ''}
          >
            <List className="h-4 w-4" />
          </Button>
          <Button onClick={() => setIsCreateOpen(true)}>
            <Plus className="mr-2 h-4 w-4" />
            Add Model
          </Button>
        </div>
      </div>

      <ModelFilters filters={filters} onChange={setFilters} />

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <ModelList
            models={models || []}
            viewMode={viewMode}
            selectedId={selectedId}
            onSelect={selectModel}
            onDelete={deleteModel}
          />
        </div>
        <div>
          {selectedId && <ModelDetail id={selectedId} />}
        </div>
      </div>

      <CreateModelDialog open={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </div>
  );
};

export default ModelMarketPage;
```

### 工作流编排 (React Flow)
```typescript
// features/console/workflows/components/WorkflowCanvas.tsx
import React, { useCallback } from 'react';
import ReactFlow, {
  Background,
  Controls,
  MiniMap,
  addEdge,
  useNodesState,
  useEdgesState,
  type Connection,
  type Edge,
  type Node,
} from 'reactflow';
import 'reactflow/dist/style.css';

import { WorkflowNode } from './nodes/WorkflowNode';
import { StartNode } from './nodes/StartNode';
import { EndNode } from './nodes/EndNode';
import { NodePalette } from './NodePalette';

const nodeTypes = {
  workflow: WorkflowNode,
  start: StartNode,
  end: EndNode,
};

interface WorkflowCanvasProps {
  initialNodes?: Node[];
  initialEdges?: Edge[];
  onSave?: (nodes: Node[], edges: Edge[]) => void;
}

export const WorkflowCanvas: React.FC<WorkflowCanvasProps> = ({
  initialNodes = [],
  initialEdges = [],
  onSave,
}) => {
  const [nodes, setNodes, onNodesChange] = useNodesState(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);

  const onConnect = useCallback(
    (connection: Connection) => {
      setEdges((eds) => addEdge(connection, eds));
    },
    [setEdges]
  );

  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
  }, []);

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();

      const type = event.dataTransfer.getData('application/reactflow');
      if (!type) return;

      const position = {
        x: event.clientX - 250,
        y: event.clientY - 100,
      };

      const newNode: Node = {
        id: `${type}-${Date.now()}`,
        type,
        position,
        data: { label: `${type} node` },
      };

      setNodes((nds) => nds.concat(newNode));
    },
    [setNodes]
  );

  const handleSave = () => {
    onSave?.(nodes, edges);
  };

  return (
    <div className="flex h-full">
      <NodePalette />
      <div className="flex-1 h-full">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onDragOver={onDragOver}
          onDrop={onDrop}
          nodeTypes={nodeTypes}
          fitView
        >
          <Background />
          <Controls />
          <MiniMap />
        </ReactFlow>
      </div>
    </div>
  );
};
```

### 钱包集成
```typescript
// features/console/wallet/hooks/useWallet.ts
import { useAccount, useConnect, useDisconnect, useBalance } from 'wagmi';
import { useWallet as useAptosWallet } from '@aptos-labs/wallet-adapter-react';

export function useWallet() {
  // EVM 钱包 (Ethereum, BSC, etc.)
  const evm = {
    account: useAccount(),
    connect: useConnect(),
    disconnect: useDisconnect(),
    balance: useBalance(),
  };

  // Aptos 钱包
  const aptos = useAptosWallet();

  return {
    evm,
    aptos,
    isConnected: evm.account.isConnected || aptos.connected,
  };
}

// features/console/wallet/components/WalletConnect.tsx
import React from 'react';
import { useWallet } from '../hooks/useWallet';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Wallet, LogOut } from 'lucide-react';

export const WalletConnect: React.FC = () => {
  const { evm, aptos, isConnected } = useWallet();

  if (!isConnected) {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline">
            <Wallet className="mr-2 h-4 w-4" />
            Connect Wallet
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem onClick={() => evm.connect.connect({ connector: evm.connect.connectors[0] })}>
            MetaMask (EVM)
          </DropdownMenuItem>
          <DropdownMenuItem onClick={() => aptos.connect()}>
            Petra (Aptos)
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    );
  }

  return (
    <Button variant="outline" onClick={() => {
      evm.disconnect.disconnect();
      aptos.disconnect();
    }}>
      <LogOut className="mr-2 h-4 w-4" />
      Disconnect
    </Button>
  );
};
```

## 工作目录

```
frontend/src/features/console/
├── ai-model-market/     # AI 模型市场
├── api-market/          # API 市场
├── skill-market/        # 技能市场
├── talent-market/       # 人才市场
├── mcp-market/          # MCP 市场
├── dev-workbench/       # 开发工作台
├── video-workbench/     # 视频工作台
├── quant-workbench/     # 量化工作台
├── aizc/                # AIZC 工作空间
├── wallet/              # 钱包集成
├── bridge/              # 跨链桥接
├── token-economy/       # 代币经济
├── investment/          # 投资管理
├── miner/               # 矿工控制台
├── billing/             # 计费系统
├── monitoring/          # 系统监控
├── organizations/       # 组织管理
├── organization/        # 组织设置
├── personal/            # 个人设置
├── api-keys/            # API 密钥
├── user-api-keys/       # 用户 API 密钥
├── routing-stats/       # 路由统计
├── community/           # 社区功能
├── forum/               # 论坛
├── notifications/       # 通知中心
├── workflows/           # 工作流编排
├── knowledge/           # 知识库
├── integrations/        # 第三方集成
├── projects/            # 项目管理
├── workspace/           # 工作空间
├── deploy/              # 部署管理
├── exchange-rates/      # 汇率服务
└── components/          # 共享组件
```

## 相关规范

- `.claude/skills/frontend/console-development.md` - Console 开发规范
- `.claude/skills/frontend/web3-integration.md` - Web3 集成指南
