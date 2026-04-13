# GAAS Platform Frontend - React 应用

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Vercel Next.js App Router**: `../references/next.js/`
  - 核心文件: `packages/next/src/client/` - React 客户端
  - 核心文件: `packages/next/src/server/` - 服务端渲染
  - 用途: 现代 React 应用架构、路由设计

- **shadcn/ui**: `../references/ui/`
  - 核心文件: `apps/www/registry/` - UI 组件库
  - 核心文件: `apps/www/components/` - 组件实现
  - 用途: 高质量 React 组件、Tailwind CSS 集成

- **TanStack Query (React Query)**: `../references/query/`
  - 核心文件: `packages/react-query/src/` - React Query 核心
  - 核心文件: `packages/query-core/src/` - 查询核心
  - 用途: 服务端状态管理、数据缓存

### 辅助参考
- **Zustand**: `../references/zustand/`
  - 核心文件: `src/vanilla.ts` - 状态管理核心
  - 核心文件: `src/react.ts` - React 集成
  - 用途: 轻量级客户端状态管理

- **React Flow**: `../references/xyflow/`
  - 核心文件: `packages/react/src/` - React Flow 核心
  - 用途: 可视化工作流编排

- **Vite**: `../references/vite/`
  - 核心文件: `packages/vite/src/node/` - 构建工具
  - 用途: 快速开发服务器、优化构建

### 架构对比

**Next.js App Router 架构**:
```
Next.js App Router:
├── App Directory (应用目录)
│   ├── Layout (布局)
│   ├── Page (页面)
│   ├── Loading (加载)
│   └── Error (错误)
├── Server Components (服务端组件)
│   ├── Data Fetching (数据获取)
│   ├── Streaming (流式渲染)
│   └── Suspense (悬念)
├── Client Components (客户端组件)
│   ├── Interactivity (交互)
│   ├── State Management (状态管理)
│   └── Effects (副作用)
└── API Routes (API 路由)
    ├── Route Handlers (路由处理器)
    └── Middleware (中间件)
```

**shadcn/ui 架构**:
```
shadcn/ui:
├── Component Registry (组件注册表)
│   ├── UI Components (UI 组件)
│   ├── Variants (变体)
│   └── Composition (组合)
├── Tailwind Integration (Tailwind 集成)
│   ├── Design Tokens (设计令牌)
│   ├── Utility Classes (工具类)
│   └── Custom Styles (自定义样式)
├── Accessibility (可访问性)
│   ├── ARIA Attributes (ARIA 属性)
│   ├── Keyboard Navigation (键盘导航)
│   └── Screen Reader (屏幕阅读器)
└── Radix UI Primitives (Radix UI 原语)
    ├── Unstyled Components (无样式组件)
    └── Behavior Logic (行为逻辑)
```

**TanStack Query 架构**:
```
TanStack Query:
├── Query Client (查询客户端)
│   ├── Query Cache (查询缓存)
│   ├── Mutation Cache (变更缓存)
│   └── Default Options (默认选项)
├── Query Hooks (查询 Hooks)
│   ├── useQuery (查询)
│   ├── useMutation (变更)
│   ├── useInfiniteQuery (无限查询)
│   └── useQueries (批量查询)
├── Cache Management (缓存管理)
│   ├── Stale Time (过期时间)
│   ├── Cache Time (缓存时间)
│   ├── Refetch (重新获取)
│   └── Invalidation (失效)
└── Optimistic Updates (乐观更新)
    ├── onMutate (变更前)
    ├── onSuccess (成功)
    └── onError (错误回滚)
```

**GAAS Frontend 适配**:
```
GAAS Frontend:
├── Feature-based Architecture - 参考 Next.js
│   ├── Workspace (工作空间)
│   ├── Workflow (工作流)
│   ├── Miner (矿工中心)
│   ├── Marketplace (统一市场)
│   ├── Token Economy (代币经济)
│   └── AI Model Market (模型市场)
├── Component System - 参考 shadcn/ui
│   ├── UI Components (shadcn/ui)
│   ├── Layout Components (布局组件)
│   ├── Feature Components (功能组件)
│   └── Common Components (公共组件)
├── State Management - 参考 Zustand + TanStack Query
│   ├── Client State (Zustand)
│   │   ├── UI State (UI 状态)
│   │   ├── User Preferences (用户偏好)
│   │   └── Temporary Data (临时数据)
│   └── Server State (TanStack Query)
│       ├── API Data (API 数据)
│       ├── Cache Strategy (缓存策略)
│       └── Optimistic Updates (乐观更新)
├── Routing - 参考 React Router
│   ├── Nested Routes (嵌套路由)
│   ├── Protected Routes (受保护路由)
│   ├── Lazy Loading (懒加载)
│   └── Route Guards (路由守卫)
├── Workflow Editor - 参考 React Flow
│   ├── Node System (节点系统)
│   ├── Edge System (边系统)
│   ├── Drag & Drop (拖拽)
│   └── Custom Nodes (自定义节点)
└── Build System - 参考 Vite
    ├── Fast HMR (快速热更新)
    ├── Code Splitting (代码分割)
    ├── Tree Shaking (树摇)
    └── Asset Optimization (资源优化)
```

### 代码示例

参考 `next.js/packages/next/src/client/components/app-router.tsx:100-200`:
```tsx
// Feature-based 模块结构（参考 Next.js App Directory）
// features/workspace/pages/WorkspaceList.tsx
import { useQuery } from '@tanstack/react-query';
import { useWorkspaceStore } from '../store';
import { workspaceApi } from '../api';

export function WorkspaceList() {
  // 服务端状态（参考 TanStack Query）
  const { data: workspaces, isLoading } = useQuery({
    queryKey: ['workspaces'],
    queryFn: workspaceApi.list,
    staleTime: 5 * 60 * 1000, // 5分钟
  });

  // 客户端状态（参考 Zustand）
  const { currentWorkspace, setWorkspace } = useWorkspaceStore();

  if (isLoading) {
    return <WorkspaceListSkeleton />;
  }

  return (
    <div className="grid grid-cols-3 gap-4">
      {workspaces?.map((ws) => (
        <WorkspaceCard
          key={ws.id}
          workspace={ws}
          isActive={ws.id === currentWorkspace?.id}
          onClick={() => setWorkspace(ws)}
        />
      ))}
    </div>
  );
}
```

参考 `ui/apps/www/registry/default/ui/button.tsx:1-50`:
```tsx
// UI 组件（参考 shadcn/ui）
// components/ui/button.tsx
import * as React from 'react';
import { Slot } from '@radix-ui/react-slot';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

// 变体定义（参考 shadcn/ui Variants）
const buttonVariants = cva(
  "inline-flex items-center justify-center rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 disabled:pointer-events-none disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        outline: "border border-input bg-background hover:bg-accent hover:text-accent-foreground",
        secondary: "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        ghost: "hover:bg-accent hover:text-accent-foreground",
        link: "text-primary underline-offset-4 hover:underline",
      },
      size: {
        default: "h-10 px-4 py-2",
        sm: "h-9 rounded-md px-3",
        lg: "h-11 rounded-md px-8",
        icon: "h-10 w-10",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean;
}

// 组件实现（参考 shadcn/ui Component）
const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant, size, asChild = false, ...props }, ref) => {
    const Comp = asChild ? Slot : "button";
    return (
      <Comp
        className={cn(buttonVariants({ variant, size, className }))}
        ref={ref}
        {...props}
      />
    );
  }
);
Button.displayName = "Button";

export { Button, buttonVariants };
```

参考 `query/packages/react-query/src/useQuery.ts:50-150`:
```tsx
// API 服务层（参考 TanStack Query）
// features/workspace/api/workspaceApi.ts
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api-client';

export const workspaceApi = {
  list: () => apiClient.get('/workspaces'),
  get: (id: string) => apiClient.get(`/workspaces/${id}`),
  create: (data: CreateWorkspaceInput) => apiClient.post('/workspaces', data),
  update: (id: string, data: UpdateWorkspaceInput) =>
    apiClient.put(`/workspaces/${id}`, data),
  delete: (id: string) => apiClient.delete(`/workspaces/${id}`),
};

// 变更 Hook（参考 TanStack Query Mutation）
export function useCreateWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: workspaceApi.create,
    // 乐观更新（参考 TanStack Query Optimistic Updates）
    onMutate: async (newWorkspace) => {
      // 取消正在进行的查询
      await queryClient.cancelQueries({ queryKey: ['workspaces'] });

      // 保存之前的数据
      const previousWorkspaces = queryClient.getQueryData(['workspaces']);

      // 乐观更新
      queryClient.setQueryData(['workspaces'], (old: any) => [
        ...old,
        { ...newWorkspace, id: 'temp-id' },
      ]);

      return { previousWorkspaces };
    },
    // 成功后失效缓存
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['workspaces'] });
    },
    // 错误回滚（参考 TanStack Query Error Handling）
    onError: (err, newWorkspace, context) => {
      queryClient.setQueryData(['workspaces'], context?.previousWorkspaces);
    },
  });
}
```

参考 `zustand/src/react.ts:50-150`:
```tsx
// 状态管理（参考 Zustand）
// features/workspace/store/workspaceStore.ts
import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface WorkspaceState {
  // 状态
  currentWorkspace: Workspace | null;
  sidebarOpen: boolean;
  viewMode: 'grid' | 'list';

  // 动作
  setWorkspace: (workspace: Workspace | null) => void;
  toggleSidebar: () => void;
  setViewMode: (mode: 'grid' | 'list') => void;
}

// 创建 Store（参考 Zustand Create）
export const useWorkspaceStore = create<WorkspaceState>()(
  devtools(
    persist(
      (set) => ({
        // 初始状态
        currentWorkspace: null,
        sidebarOpen: true,
        viewMode: 'grid',

        // 动作实现
        setWorkspace: (workspace) => set({ currentWorkspace: workspace }),
        toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
        setViewMode: (mode) => set({ viewMode: mode }),
      }),
      {
        name: 'workspace-storage', // localStorage key
        partialize: (state) => ({ viewMode: state.viewMode }), // 只持久化部分状态
      }
    ),
    { name: 'WorkspaceStore' } // Redux DevTools 名称
  )
);
```

参考 `xyflow/packages/react/src/components/ReactFlow/index.tsx:100-200`:
```tsx
// 工作流编辑器（参考 React Flow）
// features/workflow/components/WorkflowEditor.tsx
import ReactFlow, {
  Node,
  Edge,
  Controls,
  Background,
  useNodesState,
  useEdgesState,
  addEdge,
  Connection,
} from 'reactflow';
import 'reactflow/dist/style.css';

import { CustomNode } from './CustomNode';

// 自定义节点类型（参考 React Flow Custom Nodes）
const nodeTypes = {
  custom: CustomNode,
};

export function WorkflowEditor({ workflowId }: { workflowId: string }) {
  // 节点和边的状态（参考 React Flow State Management）
  const [nodes, setNodes, onNodesChange] = useNodesState([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);

  // 连接处理（参考 React Flow Connection）
  const onConnect = (connection: Connection) => {
    setEdges((eds) => addEdge(connection, eds));
  };

  return (
    <div className="h-screen w-full">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        nodeTypes={nodeTypes}
        fitView
      >
        <Controls />
        <Background />
      </ReactFlow>
    </div>
  );
}
```

参考 `vite/packages/vite/src/node/config.ts:100-200`:
```typescript
// Vite 配置（参考 Vite Config）
// vite.config.ts
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],

  // 路径别名（参考 Vite Resolve）
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },

  // 开发服务器（参考 Vite Server）
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },

  // 构建优化（参考 Vite Build）
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['react', 'react-dom', 'react-router-dom'],
          'ui': ['@radix-ui/react-dialog', '@radix-ui/react-dropdown-menu'],
          'query': ['@tanstack/react-query'],
          'flow': ['reactflow'],
        },
      },
    },
  },
});
```

### 核心创新

**相比标准 React 应用的扩展**:
1. **Feature-based 架构**: 按业务功能组织代码，而非技术层级
2. **双状态管理**: Zustand (客户端) + TanStack Query (服务端)，职责清晰
3. **组件库集成**: shadcn/ui 提供高质量、可定制的 UI 组件
4. **工作流可视化**: React Flow 实现拖拽式工作流编排
5. **智能缓存策略**: TanStack Query 自动管理服务端数据缓存
6. **类型安全**: 完整的 TypeScript 类型定义，减少运行时错误
7. **性能优化**: Vite 快速开发、代码分割、懒加载

### Multica 借鉴: Internal Packages + 严格状态管理 ⭐⭐⭐

参考 [Multica](../../references/multica/) 的前端 monorepo 架构，GAAS Frontend 应逐步演进为跨平台共享包模式：

**Internal Packages 架构**:
```
packages/
├── core/          # Headless 业务逻辑 (zero react-dom, zero next/*)
│   ├── platform/  # CoreProvider + NavigationAdapter
│   ├── stores/    # Zustand stores
│   ├── queries/   # TanStack Query keys + queryOptions
│   └── api/       # API client + types
├── ui/            # 纯 UI 组件 (zero business logic)
│   └── components/ui/
└── views/         # 共享业务页面 (zero next/*, zero react-router-dom)
    ├── console/
    ├── skills/
    └── workflow/
```

**依赖方向**: `views → core + ui`，core 和 ui 互不依赖。

**严格状态管理 Hard Rules**:
- **TanStack Query 独占服务端状态** — API 数据必须进 Query Cache
- **Zustand 独占客户端状态** — UI 状态、filters、drafts
- **WebSocket 仅用于 query invalidation** — 绝不直接写入 store
- **Workspace-scoped queries 必须 key on `wsId`**

```typescript
// packages/core/queries/skillKeys.ts (参考 Multica)
export const skillKeys = {
  all: ['skills'] as const,
  lists: (wsId: string) => [...skillKeys.all, 'list', wsId] as const,
  detail: (wsId: string, id: string) => [...skillKeys.all, 'detail', wsId, id] as const,
};
```

**NavigationAdapter 跨平台路由桥接**:
```typescript
// packages/core/platform/navigation-adapter.ts
export interface NavigationAdapter {
  push(path: string): void;
  replace(path: string): void;
  back(): void;
}

// apps/web/platform/web-navigation.tsx
import { useRouter } from 'next/navigation';
export const useWebNavigation = (): NavigationAdapter => {
  const router = useRouter();
  return { push: router.push, replace: router.replace, back: router.back };
};
```

## 项目概述

这是 GAAS 平台的前端应用，使用最新的 React 技术栈开发。

## 技术栈

| 类别 | 技术 | 版本 |
|------|------|------|
| **框架** | React | 18.3+ |
| **语言** | TypeScript | 5.5+ |
| **构建** | Vite | 6+ |
| **路由** | React Router | 7+ |
| **状态管理** | Zustand | 5+ |
| **数据请求** | TanStack Query | 5+ |
| **样式** | Tailwind CSS | 4+ |
| **UI 组件** | shadcn/ui | latest |
| **表单** | React Hook Form + Zod | latest |
| **工作流** | React Flow | 12+ |
| **图表** | Recharts | 3+ |

## 目录结构

```
frontend/
├── src/
│   ├── features/              # 功能模块 (Feature-based)
│   │   ├── workspace/        # 工作空间
│   │   ├── cliproxy/         # CLI Proxy 管理
│   │   ├── workflow/         # 工作流编排
│   │   ├── rag/              # RAG 知识库
│   │   ├── mcp/              # MCP 服务
│   │   ├── skill/            # 技能管理
│   │   ├── auth/             # 认证
│   │   ├── settings/         # 设置
│   │   └── chat/             # AI 对话
│   ├── components/            # 通用组件
│   │   ├── ui/               # shadcn/ui 组件
│   │   ├── layout/           # 布局组件
│   │   └── common/           # 公共组件
│   ├── hooks/                 # 全局 Hooks
│   ├── stores/                # 全局状态
│   ├── services/              # API 服务
│   ├── types/                 # 全局类型
│   ├── lib/                   # 工具库
│   ├── config/                # 配置
│   ├── utils/                 # 工具函数
│   ├── styles/                # 样式文件
│   ├── assets/                # 静态资源
│   ├── App.tsx               # 根组件
│   └── main.tsx              # 入口文件
├── public/                    # 公共资源
├── tests/                     # 测试文件
├── index.html
├── vite.config.ts
├── tailwind.config.ts
├── tsconfig.json
└── package.json
```

## 开发规范

### 组件规范
```tsx
// 使用函数式组件 + TypeScript
interface Props {
  title: string;
  onSubmit: (data: FormData) => void;
}

export function MyComponent({ title, onSubmit }: Props) {
  return (
    <div className="p-4">
      <h1>{title}</h1>
    </div>
  );
}
```

### 状态管理
```tsx
// 使用 Zustand
import { create } from 'zustand';

interface WorkspaceStore {
  currentWorkspace: Workspace | null;
  setWorkspace: (ws: Workspace) => void;
}

export const useWorkspaceStore = create<WorkspaceStore>((set) => ({
  currentWorkspace: null,
  setWorkspace: (ws) => set({ currentWorkspace: ws }),
}));
```

### API 调用
```tsx
// 使用 TanStack Query
import { useQuery, useMutation } from '@tanstack/react-query';

export function useWorkspaces() {
  return useQuery({
    queryKey: ['workspaces'],
    queryFn: () => api.getWorkspaces(),
  });
}

export function useCreateWorkspace() {
  return useMutation({
    mutationFn: (data: CreateWorkspaceInput) => api.createWorkspace(data),
  });
}
```

### 样式规范
```tsx
// 使用 Tailwind CSS + cn 工具
import { cn } from '@/lib/utils';

<div className={cn(
  "flex items-center gap-2",
  isActive && "bg-primary text-white"
)} />
```

## 常用命令

```bash
# 开发
npm run dev

# 构建
npm run build

# 预览
npm run preview

# 测试
npm run test

# 类型检查
npm run typecheck

# 代码检查
npm run lint
```

## 环境变量

```bash
VITE_API_URL=/api
VITE_APP_NAME=GAAS Platform
VITE_APP_VERSION=1.0.0
```
