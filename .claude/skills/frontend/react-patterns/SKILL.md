---
name: react-patterns
description: React 19 + TypeScript 5.8 设计模式和最佳实践。涵盖组件设计、状态管理、性能优化、Hooks 使用和测试策略。
trigger:
  - "React 组件"
  - "React 设计"
  - "组件设计"
  - "前端架构"
  - "Hooks"
allowed-tools: Read, Edit, Bash, Agent
---

# React 设计模式与最佳实践

## 何时使用

- 设计新的 React 组件
- 重构现有组件
- 选择状态管理方案
- 优化组件性能
- 编写可复用的 UI 组件

## 组件设计原则

### 1. 组件分类

```typescript
// 展示组件 (Presentational)
// 只负责 UI 展示，不处理业务逻辑
interface ButtonProps {
  label: string;
  onClick: () => void;
  variant?: 'primary' | 'secondary' | 'danger';
  disabled?: boolean;
}

export const Button: React.FC<ButtonProps> = ({
  label,
  onClick,
  variant = 'primary',
  disabled = false,
}) => {
  return (
    <button
      className={cn('btn', `btn-${variant}`)}
      onClick={onClick}
      disabled={disabled}
    >
      {label}
    </button>
  );
};

// 容器组件 (Container)
// 处理业务逻辑，管理状态
export const UserListContainer: React.FC = () => {
  const { data: users, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: fetchUsers,
  });

  if (isLoading) return <LoadingSpinner />;

  return <UserList users={users || []} />;
};
```

### 2. 复合组件模式

```typescript
// Card 复合组件
interface CardProps {
  children: React.ReactNode;
  className?: string;
}

export const Card: React.FC<CardProps> & {
  Header: React.FC<CardHeaderProps>;
  Body: React.FC<CardBodyProps>;
  Footer: React.FC<CardFooterProps>;
} = ({ children, className }) => {
  return (
    <div className={cn('rounded-lg border bg-white shadow-sm', className)}>
      {children}
    </div>
  );
};

Card.Header = ({ title, subtitle }) => (
  <div className="border-b px-6 py-4">
    <h3 className="text-lg font-semibold">{title}</h3>
    {subtitle && <p className="text-sm text-gray-500">{subtitle}</p>}
  </div>
);

Card.Body = ({ children }) => (
  <div className="px-6 py-4">{children}</div>
);

Card.Footer = ({ children }) => (
  <div className="border-t bg-gray-50 px-6 py-4">{children}</div>
);

// 使用
<Card>
  <Card.Header title="用户信息" subtitle="查看和管理用户详情" />
  <Card.Body>
    <UserDetails user={user} />
  </Card.Body>
  <Card.Footer>
    <Button onClick={handleSave}>保存</Button>
  </Card.Footer>
</Card>
```

### 3. Render Props 模式

```typescript
// 数据获取组件
interface DataFetcherProps<T> {
  url: string;
  children: (data: T | null, loading: boolean, error: Error | null) => React.ReactNode;
}

export function DataFetcher<T>({ url, children }: DataFetcherProps<T>) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    fetch(url)
      .then(res => res.json())
      .then(setData)
      .catch(setError)
      .finally(() => setLoading(false));
  }, [url]);

  return <>{children(data, loading, error)}</>;
}

// 使用
<DataFetcher url="/api/users">
  {(users, loading, error) => {
    if (loading) return <Loading />;
    if (error) return <ErrorMessage error={error} />;
    return <UserList users={users || []} />;
  }}
</DataFetcher>
```

## 状态管理

### 1. 状态分类

```typescript
// 本地状态 - useState
const [isOpen, setIsOpen] = useState(false);
const [formData, setFormData] = useState<FormData>(initialData);

// 派生状态 - useMemo
const filteredUsers = useMemo(() => {
  return users.filter(user => user.name.includes(searchQuery));
}, [users, searchQuery]);

// 共享状态 - Zustand
import { create } from 'zustand';

interface AuthStore {
  user: User | null;
  isAuthenticated: boolean;
  login: (user: User) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthStore>((set) => ({
  user: null,
  isAuthenticated: false,
  login: (user) => set({ user, isAuthenticated: true }),
  logout: () => set({ user: null, isAuthenticated: false }),
}));

// 服务器状态 - TanStack Query
const { data, isLoading, error } = useQuery({
  queryKey: ['users', page],
  queryFn: () => fetchUsers(page),
  staleTime: 5 * 60 * 1000, // 5分钟
});
```

### 2. 表单状态管理

```typescript
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';

const schema = z.object({
  email: z.string().email('请输入有效的邮箱地址'),
  password: z.string().min(8, '密码至少需要8个字符'),
});

type FormData = z.infer<typeof schema>;

export function LoginForm() {
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormData>({
    resolver: zodResolver(schema),
  });

  const onSubmit = async (data: FormData) => {
    await login(data);
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      <input {...register('email')} />
      {errors.email && <span>{errors.email.message}</span>}

      <input type="password" {...register('password')} />
      {errors.password && <span>{errors.password.message}</span>}

      <button type="submit" disabled={isSubmitting}>
        登录
      </button>
    </form>
  );
}
```

## Hooks 最佳实践

### 1. 自定义 Hooks

```typescript
// useDebounce.ts
export function useDebounce<T>(value: T, delay: number): T {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedValue(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);

  return debouncedValue;
}

// useLocalStorage.ts
export function useLocalStorage<T>(key: string, initialValue: T) {
  const [storedValue, setStoredValue] = useState<T>(() => {
    try {
      const item = window.localStorage.getItem(key);
      return item ? JSON.parse(item) : initialValue;
    } catch {
      return initialValue;
    }
  });

  const setValue = (value: T | ((val: T) => T)) => {
    const valueToStore = value instanceof Function ? value(storedValue) : value;
    setStoredValue(valueToStore);
    window.localStorage.setItem(key, JSON.stringify(valueToStore));
  };

  return [storedValue, setValue] as const;
}

// useAsync.ts
export function useAsync<T>(asyncFn: () => Promise<T>) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const execute = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await asyncFn();
      setData(result);
      return result;
    } catch (err) {
      setError(err as Error);
      throw err;
    } finally {
      setLoading(false);
    }
  }, [asyncFn]);

  return { data, loading, error, execute };
}
```

### 2. Hooks 规则

```typescript
// ✅ 在顶层调用
function Component() {
  const [count, setCount] = useState(0);      // ✅
  const [name, setName] = useState('');        // ✅

  if (condition) {
    // ❌ 不要在条件语句中调用 Hooks
    useEffect(() => {}, []);
  }

  useEffect(() => {                             // ✅
    // 副作用逻辑
  }, [count]);

  return <div />;
}

// ✅ 只在 React 函数中调用
function Component() {
  useEffect(() => {}, []);                      // ✅
  return <div />;
}

function regularFunction() {
  useEffect(() => {}, []);                      // ❌ 普通函数中不要调用
}
```

## 性能优化

### 1. 使用 React.memo

```typescript
// 纯展示组件使用 React.memo
export const UserCard = React.memo<UserCardProps>(({ user, onSelect }) => {
  return (
    <div onClick={() => onSelect(user.id)}>
      <img src={user.avatar} alt={user.name} />
      <span>{user.name}</span>
    </div>
  );
}, (prevProps, nextProps) => {
  // 自定义比较函数
  return prevProps.user.id === nextProps.user.id;
});
```

### 2. 使用 useMemo 和 useCallback

```typescript
function UserList({ users, onUserSelect }: UserListProps) {
  // ✅ 缓存计算结果
  const sortedUsers = useMemo(() => {
    return [...users].sort((a, b) => a.name.localeCompare(b.name));
  }, [users]);

  // ✅ 缓存回调函数
  const handleSelect = useCallback((id: string) => {
    onUserSelect(id);
  }, [onUserSelect]);

  // ❌ 不必要的 useMemo
  const count = useMemo(() => users.length, [users]);
  // 直接计算更简单
  const count = users.length;

  return (
    <ul>
      {sortedUsers.map(user => (
        <UserCard
          key={user.id}
          user={user}
          onSelect={handleSelect}
        />
      ))}
    </ul>
  );
}
```

### 3. 代码分割

```typescript
import { lazy, Suspense } from 'react';

// 懒加载路由组件
const Dashboard = lazy(() => import('./pages/Dashboard'));
const Settings = lazy(() => import('./pages/Settings'));

function App() {
  return (
    <Suspense fallback={<LoadingSpinner />}>
      <Routes>
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/settings" element={<Settings />} />
      </Routes>
    </Suspense>
  );
}
```

## 类型安全

### 1. 组件 Props 类型

```typescript
// 使用 interface 定义 Props
interface ButtonProps {
  label: string;
  onClick: () => void;
  variant?: 'primary' | 'secondary' | 'danger';
  disabled?: boolean;
  icon?: React.ReactNode;
}

// 泛型组件
interface ListProps<T> {
  items: T[];
  renderItem: (item: T) => React.ReactNode;
  keyExtractor: (item: T) => string;
}

export function List<T>({ items, renderItem, keyExtractor }: ListProps<T>) {
  return (
    <ul>
      {items.map(item => (
        <li key={keyExtractor(item)}>{renderItem(item)}</li>
      ))}
    </ul>
  );
}

// 使用
<List<User>
  items={users}
  renderItem={(user) => <UserCard user={user} />}
  keyExtractor={(user) => user.id}
/>
```

## 最佳实践总结

1. **单一职责**: 每个组件只做一件事
2. **Props 向下传递**: 数据从父组件流向子组件
3. **回调向上传递**: 事件从子组件流向父组件
4. **避免深层嵌套**: 使用组合代替嵌套
5. **类型安全**: 始终定义 Props 类型
6. **性能意识**: 只在必要时优化
7. **测试友好**: 编写可测试的组件
