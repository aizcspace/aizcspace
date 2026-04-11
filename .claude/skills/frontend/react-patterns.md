---
name: react-patterns
description: GAAS React 开发最佳实践和常用模式
trigger:
  - "React"
  - "组件"
  - "前端开发"
---

# React 模式 Skill

## 何时使用

开发 React 组件、页面或功能模块时使用本 Skill。

## 核心规范

### 1. 组件结构

```typescript
// components/FeatureCard/FeatureCard.tsx
import React from 'react';
import { cn } from '@/lib/utils';

// Props 接口定义
interface FeatureCardProps {
  title: string;
  description?: string;
  icon?: React.ReactNode;
  onClick?: () => void;
  className?: string;
  disabled?: boolean;
}

// 组件实现
export const FeatureCard: React.FC<FeatureCardProps> = ({
  title,
  description,
  icon,
  onClick,
  className,
  disabled = false,
}) => {
  return (
    <div
      className={cn(
        'rounded-lg border bg-card p-6 shadow-sm',
        'transition-all duration-200',
        onClick && !disabled && 'cursor-pointer hover:shadow-md hover:border-primary',
        disabled && 'opacity-50 cursor-not-allowed',
        className
      )}
      onClick={disabled ? undefined : onClick}
    >
      {icon && <div className="mb-4">{icon}</div>}
      <h3 className="text-lg font-semibold">{title}</h3>
      {description && (
        <p className="mt-2 text-sm text-muted-foreground">{description}</p>
      )}
    </div>
  );
};

// 默认导出
export default FeatureCard;
```

### 2. 自定义 Hooks

```typescript
// hooks/useFeature.ts
import { useState, useCallback, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

interface UseFeatureOptions {
  enabled?: boolean;
  refetchInterval?: number;
}

export const useFeature = (id: string, options: UseFeatureOptions = {}) => {
  const queryClient = useQueryClient();

  // 查询
  const query = useQuery({
    queryKey: ['feature', id],
    queryFn: () => api.get(`/features/${id}`),
    enabled: options.enabled !== false,
    refetchInterval: options.refetchInterval,
  });

  // 更新
  const update = useMutation({
    mutationFn: (data: UpdateData) =>
      api.put(`/features/${id}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['feature', id] });
    },
  });

  return {
    data: query.data,
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
    update,
  };
};

// 使用自定义 Hook
export const useFeatureList = (filters?: Filters) => {
  return useQuery({
    queryKey: ['features', 'list', filters],
    queryFn: () => api.get('/features', { params: filters }),
  });
};
```

### 3. Zustand Store

```typescript
// store/featureStore.ts
import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import { immer } from 'zustand/middleware/immer';

interface FeatureState {
  // 状态
  selectedId: string | null;
  filters: FilterState;
  viewMode: 'grid' | 'list';

  // Actions
  selectFeature: (id: string | null) => void;
  setFilters: (filters: Partial<FilterState>) => void;
  setViewMode: (mode: 'grid' | 'list') => void;
  reset: () => void;
}

const initialState = {
  selectedId: null,
  filters: {
    status: null,
    category: null,
    search: '',
  },
  viewMode: 'grid' as const,
};

export const useFeatureStore = create<FeatureState>()(
  devtools(
    persist(
      immer((set) => ({
        ...initialState,

        selectFeature: (id) =>
          set((state) => {
            state.selectedId = id;
          }),

        setFilters: (filters) =>
          set((state) => {
            state.filters = { ...state.filters, ...filters };
          }),

        setViewMode: (mode) =>
          set((state) => {
            state.viewMode = mode;
          }),

        reset: () =>
          set((state) => {
            Object.assign(state, initialState);
          }),
      })),
      { name: 'feature-store' }
    )
  )
);
```

### 4. 表单处理

```typescript
// components/FeatureForm/FeatureForm.tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import {
  Form,
  FormField,
  FormItem,
  FormLabel,
  FormControl,
  FormMessage,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

const schema = z.object({
  name: z.string().min(2, 'Name must be at least 2 characters'),
  email: z.string().email('Invalid email address'),
  description: z.string().optional(),
});

type FormData = z.infer<typeof schema>;

interface FeatureFormProps {
  initialData?: Partial<FormData>;
  onSubmit: (data: FormData) => Promise<void>;
  onCancel?: () => void;
}

export const FeatureForm: React.FC<FeatureFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
}) => {
  const form = useForm<FormData>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: '',
      email: '',
      description: '',
      ...initialData,
    },
  });

  const handleSubmit = async (data: FormData) => {
    await onSubmit(data);
    form.reset();
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input placeholder="Enter name" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="email"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Email</FormLabel>
              <FormControl>
                <Input type="email" placeholder="Enter email" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <div className="flex justify-end gap-2">
          {onCancel && (
            <Button type="button" variant="outline" onClick={onCancel}>
              Cancel
            </Button>
          )}
          <Button type="submit" disabled={form.formState.isSubmitting}>
            {form.formState.isSubmitting ? 'Saving...' : 'Save'}
          </Button>
        </div>
      </form>
    </Form>
  );
};
```

### 5. 错误边界

```typescript
// components/ErrorBoundary/ErrorBoundary.tsx
import React from 'react';
import { AlertCircle } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface Props {
  children: React.ReactNode;
  fallback?: React.ReactNode;
}

interface State {
  hasError: boolean;
  error?: Error;
}

export class ErrorBoundary extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = { hasError: false };
  }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    console.error('ErrorBoundary caught an error:', error, errorInfo);
  }

  render() {
    if (this.state.hasError) {
      if (this.props.fallback) {
        return this.props.fallback;
      }

      return (
        <div className="flex flex-col items-center justify-center p-8">
          <AlertCircle className="h-12 w-12 text-destructive" />
          <h2 className="mt-4 text-lg font-semibold">Something went wrong</h2>
          <p className="mt-2 text-sm text-muted-foreground">
            {this.state.error?.message || 'An unexpected error occurred'}
          </p>
          <Button
            className="mt-4"
            onClick={() => this.setState({ hasError: false })}
          >
            Try again
          </Button>
        </div>
      );
    }

    return this.props.children;
  }
}
```

## 性能优化

### 1. 使用 React.memo

```typescript
// 纯组件使用 memo
export const PureComponent = React.memo(({ data }) => {
  return <div>{data.name}</div>;
});

// 自定义比较函数
export const ComplexComponent = React.memo(
  ({ user, settings }) => {
    return <UserProfile user={user} settings={settings} />;
  },
  (prev, next) =>
    prev.user.id === next.user.id &&
    prev.settings.theme === next.settings.theme
);
```

### 2. 使用 useMemo 和 useCallback

```typescript
const Component = ({ items, onSelect }) => {
  // 缓存计算结果
  const sortedItems = useMemo(
    () => items.sort((a, b) => b.date - a.date),
    [items]
  );

  // 缓存回调函数
  const handleClick = useCallback(
    (id: string) => {
      onSelect(id);
    },
    [onSelect]
  );

  return <List items={sortedItems} onItemClick={handleClick} />;
};
```

## 代码分割

```typescript
// 使用 React.lazy 进行代码分割
const Dashboard = lazy(() => import('./pages/Dashboard'));
const Settings = lazy(() => import('./pages/Settings'));

// 使用 Suspense 包裹
const App = () => (
  <Suspense fallback={<Loading />}>
    <Routes>
      <Route path="/dashboard" element={<Dashboard />} />
      <Route path="/settings" element={<Settings />} />
    </Routes>
  </Suspense>
);
```

## 相关技能

- `/skill console-development` - Console 开发规范
- `/skill web3-integration` - Web3 集成指南
- `/skill state-management` - 状态管理最佳实践
