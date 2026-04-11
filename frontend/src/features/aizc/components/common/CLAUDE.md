# Common 组件设计文档

## 目录职责

存放 AIZC 模块通用的 UI 组件，包括加载动画、错误提示、空状态等。这些组件在多个页面和组件中复用。

## 文件结构

```
common/
├── LoadingSpinner.tsx      # 加载动画
├── ErrorAlert.tsx          # 错误提示
├── EmptyState.tsx          # 空状态
├── StatusBadge.tsx         # 通用状态标签
├── DataTable.tsx           # 数据表格
├── SearchInput.tsx         # 搜索输入框
├── ConfirmDialog.tsx       # 确认对话框
├── CodeBlock.tsx           # 代码块展示
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. LoadingSpinner - 加载动画

**功能描述**: 统一的加载动画组件，支持多种尺寸和样式。

**设计草案**:

```typescript
// LoadingSpinner.tsx 设计草案

import { Loader2 } from 'lucide-react';

interface LoadingSpinnerProps {
  size?: 'sm' | 'md' | 'lg' | 'xl';
  className?: string;
  text?: string;
  fullScreen?: boolean;
}

/**
 * 加载动画组件
 *
 * 尺寸映射:
 * - sm: 16px
 * - md: 24px (默认)
 * - lg: 32px
 * - xl: 48px
 */
export function LoadingSpinner({
  size = 'md',
  className,
  text,
  fullScreen = false,
}: LoadingSpinnerProps) {
  const sizeMap = {
    sm: 'h-4 w-4',
    md: 'h-6 w-6',
    lg: 'h-8 w-8',
    xl: 'h-12 w-12',
  };

  const content = (
    <div className={cn('flex items-center gap-2', className)}>
      <Loader2 className={cn('animate-spin text-blue-500', sizeMap[size])} />
      {text && <span className="text-gray-600">{text}</span>}
    </div>
  );

  if (fullScreen) {
    return (
      <div className="fixed inset-0 bg-white/80 flex items-center justify-center z-50">
        <div className="flex flex-col items-center gap-4">
          {content}
          {text && <p className="text-gray-500">{text}</p>}
        </div>
      </div>
    );
  }

  return content;
}

// 骨架屏组件
interface SkeletonProps {
  className?: string;
  count?: number;
}

export function Skeleton({ className, count = 1 }: SkeletonProps) {
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <div
          key={i}
          className={cn(
            'animate-pulse bg-gray-200 rounded',
            className
          )}
        />
      ))}
    </>
  );
}

// 卡片骨架屏
export function CardSkeleton() {
  return (
    <div className="border rounded-lg p-4 space-y-3">
      <div className="flex items-center gap-3">
        <Skeleton className="h-10 w-10 rounded-full" />
        <div className="space-y-2 flex-1">
          <Skeleton className="h-4 w-1/3" />
          <Skeleton className="h-3 w-1/4" />
        </div>
      </div>
      <Skeleton className="h-20 w-full" />
    </div>
  );
}
```

---

### 2. ErrorAlert - 错误提示

**功能描述**: 统一的错误提示组件，支持多种错误类型。

**设计草案**:

```typescript
// ErrorAlert.tsx 设计草案

import { AlertCircle, X } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

interface ErrorAlertProps {
  title?: string;
  message: string;
  onRetry?: () => void;
  onDismiss?: () => void;
  className?: string;
}

/**
 * 错误提示组件
 *
 * 使用场景:
 * - API 请求失败
 * - 操作失败
 * - 系统错误
 */
export function ErrorAlert({
  title = '出错了',
  message,
  onRetry,
  onDismiss,
  className,
}: ErrorAlertProps) {
  return (
    <Alert variant="destructive" className={className}>
      <AlertCircle className="h-4 w-4" />
      <AlertTitle className="flex items-center justify-between">
        {title}
        {onDismiss && (
          <Button
            variant="ghost"
            size="icon"
            className="h-4 w-4"
            onClick={onDismiss}
          >
            <X className="h-4 w-4" />
          </Button>
        )}
      </AlertTitle>
      <AlertDescription className="mt-2">
        <p>{message}</p>
        {onRetry && (
          <Button
            variant="outline"
            size="sm"
            onClick={onRetry}
            className="mt-2"
          >
            重试
          </Button>
        )}
      </AlertDescription>
    </Alert>
  );
}

// API 错误提示
interface ApiErrorAlertProps {
  error: ApiError | null;
  onRetry?: () => void;
  className?: string;
}

export function ApiErrorAlert({ error, onRetry, className }: ApiErrorAlertProps) {
  if (!error) return null;

  const errorMessages: Record<string, string> = {
    NETWORK_ERROR: '网络连接失败，请检查网络设置',
    TIMEOUT_ERROR: '请求超时，请稍后重试',
    UNAUTHORIZED: '登录已过期，请重新登录',
    FORBIDDEN: '没有权限执行此操作',
    NOT_FOUND: '请求的资源不存在',
    SERVER_ERROR: '服务器错误，请稍后重试',
  };

  return (
    <ErrorAlert
      title="请求失败"
      message={errorMessages[error.code] || error.message}
      onRetry={onRetry}
      className={className}
    />
  );
}
```

---

### 3. EmptyState - 空状态

**功能描述**: 数据为空时的占位组件。

**设计草案**:

```typescript
// EmptyState.tsx 设计草案

import { LucideIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface EmptyStateProps {
  icon?: LucideIcon;
  title: string;
  description?: string;
  actionLabel?: string;
  onAction?: () => void;
  className?: string;
}

/**
 * 空状态组件
 *
 * 使用场景:
 * - 列表为空
 * - 搜索结果为空
 * - 无权限访问
 */
export function EmptyState({
  icon: Icon,
  title,
  description,
  actionLabel,
  onAction,
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        'flex flex-col items-center justify-center py-12 text-center',
        className
      )}
    >
      {Icon ? (
        <div className="h-16 w-16 rounded-full bg-gray-100 flex items-center justify-center mb-4">
          <Icon className="h-8 w-8 text-gray-400" />
        </div>
      ) : (
        <div className="h-16 w-16 rounded-full bg-gray-100 mb-4" />
      )}
      <h3 className="text-lg font-medium text-gray-900">{title}</h3>
      {description && (
        <p className="text-gray-500 mt-1 max-w-sm">{description}</p>
      )}
      {actionLabel && onAction && (
        <Button onClick={onAction} className="mt-4">
          {actionLabel}
        </Button>
      )}
    </div>
  );
}

// 预定义的空状态
export function EmptySearchResult({ query, onClear }: { query: string; onClear: () => void }) {
  return (
    <EmptyState
      icon={Search}
      title="未找到结果"
      description={`没有找到与 "${query}" 相关的内容`}
      actionLabel="清除搜索"
      onAction={onClear}
    />
  );
}

export function EmptyList({ onCreate }: { onCreate?: () => void }) {
  return (
    <EmptyState
      icon={Inbox}
      title="暂无数据"
      description="还没有任何数据，开始创建第一个吧"
      actionLabel={onCreate ? '创建' : undefined}
      onAction={onCreate}
    />
  );
}
```

---

### 4. StatusBadge - 通用状态标签

**功能描述**: 可复用的状态标签组件。

**设计草案**:

```typescript
// StatusBadge.tsx 设计草案

import { Badge } from '@/components/ui/badge';

type StatusVariant = 'default' | 'success' | 'warning' | 'error' | 'info';

interface StatusBadgeProps {
  status: string;
  label?: string;
  variant?: StatusVariant;
  className?: string;
}

/**
 * 通用状态标签
 *
 * 变体映射:
 * - default:  灰色
 * - success:  绿色
 * - warning:  黄色
 * - error:    红色
 * - info:     蓝色
 */
export function StatusBadge({
  status,
  label,
  variant = 'default',
  className,
}: StatusBadgeProps) {
  const variantMap: Record<StatusVariant, string> = {
    default: 'bg-gray-100 text-gray-800',
    success: 'bg-green-100 text-green-800',
    warning: 'bg-yellow-100 text-yellow-800',
    error: 'bg-red-100 text-red-800',
    info: 'bg-blue-100 text-blue-800',
  };

  return (
    <Badge
      variant="secondary"
      className={cn(variantMap[variant], className)}
    >
      {label || status}
    </Badge>
  );
}
```

---

### 5. DataTable - 数据表格

**功能描述**: 通用数据表格组件，支持排序、筛选、分页。

**设计草案**:

```typescript
// DataTable.tsx 设计草案

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';

interface Column<T> {
  key: string;
  title: string;
  render?: (item: T) => React.ReactNode;
  width?: string;
}

interface DataTableProps<T> {
  data: T[];
  columns: Column<T>[];
  keyExtractor: (item: T) => string;
  loading?: boolean;
  emptyText?: string;
  onRowClick?: (item: T) => void;
}

/**
 * 通用数据表格
 */
export function DataTable<T>({
  data,
  columns,
  keyExtractor,
  loading = false,
  emptyText = '暂无数据',
  onRowClick,
}: DataTableProps<T>) {
  if (loading) {
    return (
      <div className="border rounded-lg">
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map((col) => (
                <TableHead key={col.key} style={{ width: col.width }}>
                  {col.title}
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array.from({ length: 3 }).map((_, i) => (
              <TableRow key={i}>
                {columns.map((col) => (
                  <TableCell key={col.key}>
                    <Skeleton className="h-4 w-full" />
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    );
  }

  if (data.length === 0) {
    return (
      <div className="border rounded-lg py-12 text-center text-gray-500">
        {emptyText}
      </div>
    );
  }

  return (
    <div className="border rounded-lg">
      <Table>
        <TableHeader>
          <TableRow>
            {columns.map((col) => (
              <TableHead key={col.key} style={{ width: col.width }}>
                {col.title}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {data.map((item) => (
            <TableRow
              key={keyExtractor(item)}
              className={cn(onRowClick && 'cursor-pointer hover:bg-gray-50')}
              onClick={() => onRowClick?.(item)}
            >
              {columns.map((col) => (
                <TableCell key={col.key}>
                  {col.render
                    ? col.render(item)
                    : (item as any)[col.key]}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
```

---

### 6. SearchInput - 搜索输入框

**功能描述**: 带搜索图标的输入框，支持防抖。

**设计草案**:

```typescript
// SearchInput.tsx 设计草案

import { Search, X } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { useState, useCallback } from 'react';
import { useDebounce } from '@/hooks/useDebounce';

interface SearchInputProps {
  placeholder?: string;
  value?: string;
  onChange: (value: string) => void;
  debounceMs?: number;
  className?: string;
}

/**
 * 搜索输入框
 */
export function SearchInput({
  placeholder = '搜索...',
  value,
  onChange,
  debounceMs = 300,
  className,
}: SearchInputProps) {
  const [inputValue, setInputValue] = useState(value || '');

  const debouncedOnChange = useDebounce(onChange, debounceMs);

  const handleChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const newValue = e.target.value;
      setInputValue(newValue);
      debouncedOnChange(newValue);
    },
    [debouncedOnChange]
  );

  const handleClear = () => {
    setInputValue('');
    onChange('');
  };

  return (
    <div className={cn('relative', className)}>
      <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
      <Input
        type="text"
        placeholder={placeholder}
        value={inputValue}
        onChange={handleChange}
        className="pl-10 pr-10"
      />
      {inputValue && (
        <button
          onClick={handleClear}
          className="absolute right-3 top-1/2 -translate-y-1/2"
        >
          <X className="h-4 w-4 text-gray-400 hover:text-gray-600" />
        </button>
      )}
    </div>
  );
}
```

---

### 7. ConfirmDialog - 确认对话框

**功能描述**: 统一的确认对话框。

**设计草案**:

```typescript
// ConfirmDialog.tsx 设计草案

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';

interface ConfirmDialogProps {
  open: boolean;
  title: string;
  description?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: 'default' | 'destructive';
  onConfirm: () => void;
  onCancel: () => void;
}

/**
 * 确认对话框
 */
export function ConfirmDialog({
  open,
  title,
  description,
  confirmLabel = '确认',
  cancelLabel = '取消',
  variant = 'default',
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  return (
    <AlertDialog open={open} onOpenChange={onCancel}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          {description && (
            <AlertDialogDescription>{description}</AlertDialogDescription>
          )}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel onClick={onCancel}>{cancelLabel}</AlertDialogCancel>
          <AlertDialogAction
            onClick={onConfirm}
            className={variant === 'destructive' ? 'bg-red-600 hover:bg-red-700' : ''}
          >
            {confirmLabel}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
```

---

### 8. CodeBlock - 代码块展示

**功能描述**: 带复制功能的代码块。

**设计草案**:

```typescript
// CodeBlock.tsx 设计草案

import { useState } from 'react';
import { Copy, Check } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';

interface CodeBlockProps {
  code: string;
  language?: string;
  filename?: string;
  showLineNumbers?: boolean;
  className?: string;
}

/**
 * 代码块组件
 */
export function CodeBlock({
  code,
  language = 'typescript',
  filename,
  showLineNumbers = true,
  className,
}: CodeBlockProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    await navigator.clipboard.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className={cn('border rounded-lg overflow-hidden', className)}>
      {/* 标题栏 */}
      <div className="flex items-center justify-between px-4 py-2 bg-gray-100 border-b">
        <div className="flex items-center gap-2">
          <div className="flex gap-1.5">
            <div className="h-3 w-3 rounded-full bg-red-400" />
            <div className="h-3 w-3 rounded-full bg-yellow-400" />
            <div className="h-3 w-3 rounded-full bg-green-400" />
          </div>
          {filename && (
            <span className="text-sm text-gray-600 ml-2">{filename}</span>
          )}
        </div>
        <Button
          variant="ghost"
          size="sm"
          onClick={handleCopy}
          className="h-8"
        >
          {copied ? (
            <>
              <Check className="h-4 w-4 mr-1" />
              已复制
            </>
          ) : (
            <>
              <Copy className="h-4 w-4 mr-1" />
              复制
            </>
          )}
        </Button>
      </div>

      {/* 代码内容 */}
      <SyntaxHighlighter
        language={language}
        showLineNumbers={showLineNumbers}
        customStyle={{
          margin: 0,
          borderRadius: 0,
          fontSize: '13px',
        }}
      >
        {code}
      </SyntaxHighlighter>
    </div>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { LoadingSpinner, Skeleton, CardSkeleton } from './LoadingSpinner';
export { ErrorAlert, ApiErrorAlert } from './ErrorAlert';
export { EmptyState, EmptySearchResult, EmptyList } from './EmptyState';
export { StatusBadge } from './StatusBadge';
export { DataTable } from './DataTable';
export { SearchInput } from './SearchInput';
export { ConfirmDialog } from './ConfirmDialog';
export { CodeBlock } from './CodeBlock';

// 类型导出
export type { LoadingSpinnerProps } from './LoadingSpinner';
export type { ErrorAlertProps } from './ErrorAlert';
export type { EmptyStateProps } from './EmptyState';
export type { StatusBadgeProps } from './StatusBadge';
export type { DataTableProps, Column } from './DataTable';
export type { SearchInputProps } from './SearchInput';
export type { ConfirmDialogProps } from './ConfirmDialog';
export type { CodeBlockProps } from './CodeBlock';
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
