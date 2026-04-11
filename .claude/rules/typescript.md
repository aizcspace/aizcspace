---
name: typescript-coding-rules
description: TypeScript 代码规范和最佳实践
---

# TypeScript 代码规范

## 命名规范

### 文件命名
- 组件文件: PascalCase (e.g., `UserProfile.tsx`)
- 工具文件: camelCase (e.g., `formatDate.ts`)
- 类型文件: PascalCase (e.g., `UserTypes.ts`)
- 常量文件: UPPER_SNAKE_CASE (e.g., `API_CONSTANTS.ts`)

### 变量命名
- 变量: camelCase
- 常量: UPPER_SNAKE_CASE
- 类型/接口: PascalCase
- 枚举: PascalCase
- 枚举成员: PascalCase

```typescript
// 变量
const userName = 'John';
let isActive = true;

// 常量
const API_BASE_URL = 'https://api.example.com';
const MAX_RETRY_COUNT = 3;

// 类型
interface UserProfile {
  id: string;
  name: string;
}

type UserRole = 'admin' | 'user' | 'guest';

// 枚举
enum OrderStatus {
  Pending = 'pending',
  Completed = 'completed',
  Cancelled = 'cancelled',
}
```

### 函数命名
- 动词开头
- 事件处理: handle + EventName
- 获取数据: fetch/get + ResourceName
- 操作数据: create/update/delete + ResourceName

```typescript
// 普通函数
function calculateTotal(price: number, quantity: number): number {
  return price * quantity;
}

// 事件处理
function handleClick(event: MouseEvent): void {}
function handleSubmit(formData: FormData): void {}

// 数据操作
async function fetchUser(userId: string): Promise<User> {}
async function createUser(data: CreateUserData): Promise<User> {}
async function updateUser(userId: string, data: UpdateUserData): Promise<User> {}
async function deleteUser(userId: string): Promise<void> {}
```

## 类型规范

### 接口 vs 类型别名
```typescript
// 对象结构 - 使用 interface
interface User {
  id: string;
  name: string;
  email: string;
}

// 联合类型 - 使用 type
type Status = 'active' | 'inactive' | 'pending';
type ID = string | number;

// 函数类型 - 使用 type
type Handler = (event: Event) => void;

// 扩展 - 使用 interface
interface AdminUser extends User {
  permissions: string[];
}
```

### 严格类型
```typescript
// 避免 any
// Bad
function processData(data: any): any {
  return data.value;
}

// Good - 使用 unknown
function processData(data: unknown): string {
  if (typeof data === 'object' && data !== null && 'value' in data) {
    return String((data as Record<string, unknown>).value);
  }
  throw new Error('Invalid data');
}

// 使用泛型
function identity<T>(value: T): T {
  return value;
}

// 使用 satisfies
const config = {
  host: 'localhost',
  port: 3000,
} satisfies ServerConfig;
```

### 可选属性与只读
```typescript
interface Product {
  readonly id: string;  // 只读
  name: string;
  description?: string;  // 可选
  price: number;
  tags?: string[];
}

// 使用 Readonly
const product: Readonly<Product> = {
  id: '1',
  name: 'Product',
  price: 100,
};

// 使用 Partial
function updateProduct(product: Product, updates: Partial<Product>): Product {
  return { ...product, ...updates };
}

// 使用 Required
type RequiredProduct = Required<Product>;

// 使用 Pick/Omit
type ProductSummary = Pick<Product, 'id' | 'name'>;
type CreateProductData = Omit<Product, 'id'>;
```

## React 组件规范

### 组件定义
```typescript
// 使用函数组件 + 类型定义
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
      className={`btn btn-${variant}`}
      onClick={onClick}
      disabled={disabled}
    >
      {label}
    </button>
  );
};

// 使用 default export 仅用于页面组件
export default function UserPage() {
  return <div>User Page</div>;
}
```

### Hooks 规范
```typescript
// 自定义 Hook 必须以 use 开头
function useUser(userId: string): UseUserResult {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchUser() {
      try {
        setLoading(true);
        const data = await api.getUser(userId);
        if (!cancelled) {
          setUser(data);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err : new Error('Unknown error'));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    fetchUser();

    return () => {
      cancelled = true;
    };
  }, [userId]);

  return { user, loading, error };
}

// Hook 返回类型
interface UseUserResult {
  user: User | null;
  loading: boolean;
  error: Error | null;
}
```

### 性能优化
```typescript
// 使用 useMemo 缓存计算
const expensiveValue = useMemo(() => {
  return data.filter(item => item.active).map(item => item.value * 2);
}, [data]);

// 使用 useCallback 缓存回调
const handleSubmit = useCallback((values: FormValues) => {
  submitForm(values);
}, []);

// 使用 React.memo 缓存组件
const UserCard = React.memo<UserCardProps>(({ user, onSelect }) => {
  return (
    <div onClick={() => onSelect(user.id)}>
      {user.name}
    </div>
  );
});

// 使用 useId 生成唯一 ID
const id = useId();
```

## 异步处理

### Promise 处理
```typescript
// 使用 async/await
async function fetchData(): Promise<Data> {
  try {
    const response = await api.get('/data');
    return response.data;
  } catch (error) {
    if (error instanceof AxiosError) {
      throw new Error(`API Error: ${error.message}`);
    }
    throw error;
  }
}

// 使用 Promise.all 并行处理
async function fetchMultiple() {
  const [users, orders, products] = await Promise.all([
    fetchUsers(),
    fetchOrders(),
    fetchProducts(),
  ]);
  return { users, orders, products };
}

// 使用 Promise.allSettled
async function fetchWithFallback() {
  const results = await Promise.allSettled([
    fetchPrimary(),
    fetchFallback(),
  ]);

  for (const result of results) {
    if (result.status === 'fulfilled') {
      return result.value;
    }
  }
  throw new Error('All fetch attempts failed');
}
```

### 错误处理
```typescript
// 定义错误类型
class APIError extends Error {
  constructor(
    message: string,
    public statusCode: number,
    public response?: unknown
  ) {
    super(message);
    this.name = 'APIError';
  }
}

// 使用 Result 类型
type Result<T, E = Error> =
  | { success: true; data: T }
  | { success: false; error: E };

async function safeFetch<T>(promise: Promise<T>): Promise<Result<T>> {
  try {
    const data = await promise;
    return { success: true, data };
  } catch (error) {
    return {
      success: false,
      error: error instanceof Error ? error : new Error(String(error)),
    };
  }
}
```

## 导入规范

### 排序
```typescript
// 1. 外部库
import React from 'react';
import { useQuery } from '@tanstack/react-query';

// 2. 内部绝对路径
import { api } from '@/services/api';
import { Button } from '@/components/ui/button';

// 3. 内部相对路径
import { useUser } from './hooks/useUser';
import { UserCard } from './components/UserCard';

// 4. 类型导入
import type { User } from '@/types/user';
```

### 路径别名
```typescript
// tsconfig.json
{
  "compilerOptions": {
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"],
      "@/components/*": ["src/components/*"],
      "@/hooks/*": ["src/hooks/*"],
      "@/services/*": ["src/services/*"],
      "@/types/*": ["src/types/*"],
      "@/utils/*": ["src/utils/*"],
      "@/store/*": ["src/store/*"]
    }
  }
}
```

## 测试规范

### 组件测试
```typescript
import { render, screen, fireEvent } from '@testing-library/react';
import { Button } from './Button';

describe('Button', () => {
  it('renders with label', () => {
    render(<Button label="Click me" onClick={vi.fn()} />);
    expect(screen.getByText('Click me')).toBeInTheDocument();
  });

  it('calls onClick when clicked', () => {
    const handleClick = vi.fn();
    render(<Button label="Click me" onClick={handleClick} />);
    fireEvent.click(screen.getByText('Click me'));
    expect(handleClick).toHaveBeenCalledTimes(1);
  });

  it('is disabled when disabled prop is true', () => {
    render(<Button label="Click me" onClick={vi.fn()} disabled />);
    expect(screen.getByRole('button')).toBeDisabled();
  });
});
```

### Hook 测试
```typescript
import { renderHook, waitFor } from '@testing-library/react';
import { useUser } from './useUser';

describe('useUser', () => {
  it('fetches user data', async () => {
    const { result } = renderHook(() => useUser('123'));

    expect(result.current.loading).toBe(true);

    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });

    expect(result.current.user).toBeDefined();
  });
});
```

## 最佳实践

### 类型守卫
```typescript
// 使用类型守卫
function isString(value: unknown): value is string {
  return typeof value === 'string';
}

function isUser(value: unknown): value is User {
  return (
    typeof value === 'object' &&
    value !== null &&
    'id' in value &&
    'name' in value
  );
}

// 使用
function process(value: unknown) {
  if (isString(value)) {
    // value 被推断为 string
    return value.toUpperCase();
  }
}
```

### 常量断言
```typescript
// 使用 as const
const config = {
  api: {
    baseUrl: 'https://api.example.com',
    timeout: 5000,
  },
  features: {
    darkMode: true,
    notifications: false,
  },
} as const;

// config 的类型被推断为 readonly
```

### 模板字面量类型
```typescript
type EventName<T extends string> = `on${Capitalize<T>}`;

type UserEvents = {
  [K in EventName<'click' | 'hover' | 'focus'>]: () => void;
};
// 结果: { onClick: () => void; onHover: () => void; onFocus: () => void }
```
