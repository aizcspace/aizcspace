---
name: console-development
description: GAAS Console 工作台开发规范
trigger:
  - "Console"
  - "工作台"
  - "console 功能"
---

# Console 开发 Skill

## 何时使用

开发 Console 工作台功能时使用本 Skill。

## Console 架构

### 模块结构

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

### 标准模块模板

```typescript
// api/types.ts
export interface Feature {
  id: string;
  name: string;
  description?: string;
  status: 'active' | 'inactive';
  createdAt: string;
  updatedAt: string;
}

export interface CreateFeatureRequest {
  name: string;
  description?: string;
}

export interface UpdateFeatureRequest {
  name?: string;
  description?: string;
  status?: 'active' | 'inactive';
}
```

```typescript
// api/hooks.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '@/services/api/client';
import type { Feature, CreateFeatureRequest, UpdateFeatureRequest } from './types';

const FEATURE_KEY = 'feature';

export const useFeatures = () => {
  return useQuery({
    queryKey: [FEATURE_KEY, 'list'],
    queryFn: () => api.get<Feature[]>('/features'),
  });
};

export const useFeature = (id: string) => {
  return useQuery({
    queryKey: [FEATURE_KEY, id],
    queryFn: () => api.get<Feature>(`/features/${id}`),
    enabled: !!id,
  });
};

export const useCreateFeature = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateFeatureRequest) =>
      api.post<Feature>('/features', data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [FEATURE_KEY] });
    },
  });
};

export const useUpdateFeature = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateFeatureRequest }) =>
      api.put<Feature>(`/features/${id}`, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [FEATURE_KEY, variables.id] });
      queryClient.invalidateQueries({ queryKey: [FEATURE_KEY, 'list'] });
    },
  });
};

export const useDeleteFeature = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/features/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [FEATURE_KEY] });
    },
  });
};
```

```typescript
// store/featureStore.ts
import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import { immer } from 'zustand/middleware/immer';

interface FeatureState {
  selectedId: string | null;
  viewMode: 'grid' | 'list';
  filters: {
    status: 'all' | 'active' | 'inactive';
    search: string;
  };

  // Actions
  selectFeature: (id: string | null) => void;
  setViewMode: (mode: 'grid' | 'list') => void;
  setFilters: (filters: Partial<FeatureState['filters']>) => void;
  reset: () => void;
}

const initialState = {
  selectedId: null,
  viewMode: 'grid' as const,
  filters: {
    status: 'all' as const,
    search: '',
  },
};

export const useFeatureStore = create<FeatureState>()(
  devtools(
    immer((set) => ({
      ...initialState,

      selectFeature: (id) =>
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

      reset: () =>
        set((state) => {
          Object.assign(state, initialState);
        }),
    })),
    { name: 'feature-store' }
  )
);
```

```typescript
// pages/FeaturePage.tsx
import React from 'react';
import { useFeatures, useDeleteFeature } from '../api/hooks';
import { useFeatureStore } from '../store/featureStore';
import { FeatureList } from '../components/feature/FeatureList';
import { FeatureDetail } from '../components/feature/FeatureDetail';
import { CreateFeatureDialog } from '../components/forms/CreateFeatureDialog';
import { Button } from '@/components/ui/button';
import { Plus } from 'lucide-react';

export const FeaturePage: React.FC = () => {
  const { data: features, isLoading } = useFeatures();
  const { mutate: deleteFeature } = useDeleteFeature();
  const { selectedId, selectFeature, viewMode, setViewMode } = useFeatureStore();
  const [isCreateOpen, setIsCreateOpen] = React.useState(false);

  if (isLoading) {
    return <div>Loading...</div>;
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Features</h1>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => setViewMode(viewMode === 'grid' ? 'list' : 'grid')}>
            {viewMode === 'grid' ? 'List View' : 'Grid View'}
          </Button>
          <Button onClick={() => setIsCreateOpen(true)}>
            <Plus className="mr-2 h-4 w-4" />
            New Feature
          </Button>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <FeatureList
            features={features || []}
            viewMode={viewMode}
            selectedId={selectedId}
            onSelect={selectFeature}
            onDelete={deleteFeature}
          />
        </div>
        <div>
          {selectedId && <FeatureDetail id={selectedId} />}
        </div>
      </div>

      <CreateFeatureDialog open={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </div>
  );
};

export default FeaturePage;
```

## Console 组件规范

### 使用 shadcn/ui

```typescript
// 基础组件从 shadcn/ui 导入
import { Button } from '@/components/ui/button';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Table, TableHeader, TableBody, TableRow, TableCell } from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs';
```

### 卡片组件模板

```typescript
// components/feature/FeatureCard.tsx
import { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Edit, Trash2 } from 'lucide-react';
import type { Feature } from '../../api/types';

interface FeatureCardProps {
  feature: Feature;
  isSelected?: boolean;
  onSelect?: () => void;
  onEdit?: () => void;
  onDelete?: () => void;
}

export const FeatureCard: React.FC<FeatureCardProps> = ({
  feature,
  isSelected,
  onSelect,
  onEdit,
  onDelete,
}) => {
  return (
    <Card
      className={cn(
        'cursor-pointer transition-all',
        isSelected && 'border-primary ring-1 ring-primary'
      )}
      onClick={onSelect}
    >
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between">
          <div>
            <CardTitle className="text-lg">{feature.name}</CardTitle>
            <CardDescription>{feature.description}</CardDescription>
          </div>
          <Badge variant={feature.status === 'active' ? 'default' : 'secondary'}>
            {feature.status}
          </Badge>
        </div>
      </CardHeader>
      <CardContent>
        {/* 内容 */}
      </CardContent>
      <CardFooter className="flex justify-end gap-2">
        <Button variant="ghost" size="sm" onClick={(e) => { e.stopPropagation(); onEdit?.(); }}>
          <Edit className="h-4 w-4" />
        </Button>
        <Button variant="ghost" size="sm" onClick={(e) => { e.stopPropagation(); onDelete?.(); }}>
          <Trash2 className="h-4 w-4" />
        </Button>
      </CardFooter>
    </Card>
  );
};
```

## 路由配置

```typescript
// 懒加载配置
const FeaturePage = lazy(() => import('./features/console/feature/pages/FeaturePage'));

// 路由配置
{
  path: '/console/features',
  element: <FeaturePage />,
}
```

## 最佳实践

1. **状态管理**
   - 服务端状态：TanStack Query
   - 客户端状态：Zustand
   - URL 状态：React Router

2. **数据获取**
   - 使用 React Query 的缓存和自动刷新
   - 乐观更新提升用户体验
   - 错误边界处理

3. **性能优化**
   - 组件懒加载
   - 虚拟列表（长列表）
   - 图片懒加载

4. **表单处理**
   - React Hook Form + Zod
   - 表单验证提示
   - 提交状态反馈

## 相关技能

- `/skill react-patterns` - React 设计模式
- `/skill web3-integration` - Web3 集成
- `/skill ui-components` - UI 组件
