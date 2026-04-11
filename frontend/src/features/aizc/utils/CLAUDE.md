# Utils 设计文档

## 目录职责

存放 AIZC 模块的工具函数，包括日期格式化、数据转换、验证等通用辅助函数。

## 文件结构

```
utils/
├── formatters.ts           # 格式化函数
├── validators.ts           # 验证函数
├── transformers.ts         # 数据转换函数
├── constants.ts            # 常量定义
└── index.ts                # 统一导出
```

---

## 工具函数设计

### 1. formatters.ts - 格式化函数

**功能描述**: 日期、时间、数字等格式化函数。

**设计草案**:

```typescript
// formatters.ts 设计草案

/**
 * 格式化日期时间
 */
export function formatDateTime(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}

/**
 * 格式化相对时间 (几分钟前)
 */
export function formatRelativeTime(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  const now = new Date();
  const diff = now.getTime() - d.getTime();

  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);

  if (seconds < 60) return '刚刚';
  if (minutes < 60) return `${minutes}分钟前`;
  if (hours < 24) return `${hours}小时前`;
  if (days < 30) return `${days}天前`;

  return formatDateTime(date);
}

/**
 * 格式化时长
 */
export function formatDuration(
  start: Date,
  end: Date,
  options: { showSeconds?: boolean } = {}
): string {
  const diff = end.getTime() - start.getTime();
  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);

  const { showSeconds = false } = options;

  if (hours > 0) {
    return `${hours}小时${minutes % 60}分钟`;
  }
  if (minutes > 0) {
    return showSeconds
      ? `${minutes}分钟${seconds % 60}秒`
      : `${minutes}分钟`;
  }
  return `${seconds}秒`;
}

/**
 * 格式化文件大小
 */
export function formatFileSize(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let size = bytes;
  let unitIndex = 0;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(2)} ${units[unitIndex]}`;
}

/**
 * 格式化数字 (千分位)
 */
export function formatNumber(num: number): string {
  return num.toLocaleString('zh-CN');
}

/**
 * 截断文本
 */
export function truncateText(text: string, maxLength: number): string {
  if (text.length <= maxLength) return text;
  return text.slice(0, maxLength) + '...';
}
```

---

### 2. validators.ts - 验证函数

**功能描述**: 输入验证函数。

**设计草案**:

```typescript
// validators.ts 设计草案

/**
 * 验证邮箱
 */
export function isValidEmail(email: string): boolean {
  const regex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return regex.test(email);
}

/**
 * 验证 URL
 */
export function isValidUrl(url: string): boolean {
  try {
    new URL(url);
    return true;
  } catch {
    return false;
  }
}

/**
 * 验证 JSON
 */
export function isValidJson(str: string): boolean {
  try {
    JSON.parse(str);
    return true;
  } catch {
    return false;
  }
}

/**
 * 验证文件路径
 */
export function isValidFilePath(path: string): boolean {
  // 简单的路径验证
  const regex = /^[\w\-/.]+$/;
  return regex.test(path);
}

/**
 * 验证任务类型
 */
export function isValidTaskType(type: string): type is TaskType {
  const validTypes: TaskType[] = [
    'code_generation',
    'code_analysis',
    'knowledge_ingest',
    'kg_build',
    'workflow_run',
    'agent_task',
  ];
  return validTypes.includes(type as TaskType);
}

/**
 * 验证 Agent 角色
 */
export function isValidAgentRole(role: string): role is AgentRole {
  const validRoles: AgentRole[] = ['code', 'debug', 'review', 'orchestrator', 'ask'];
  return validRoles.includes(role as AgentRole);
}
```

---

### 3. transformers.ts - 数据转换函数

**功能描述**: 数据格式转换函数。

**设计草案**:

```typescript
// transformers.ts 设计草案

/**
 * 将对象转换为 FormData
 */
export function objectToFormData(obj: Record<string, any>): FormData {
  const formData = new FormData();
  Object.entries(obj).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      formData.append(key, String(value));
    }
  });
  return formData;
}

/**
 * 将查询参数转换为 URL 字符串
 */
export function buildQueryString(params: Record<string, any>): string {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      searchParams.append(key, String(value));
    }
  });
  return searchParams.toString();
}

/**
 * 深拷贝对象
 */
export function deepClone<T>(obj: T): T {
  return JSON.parse(JSON.stringify(obj));
}

/**
 * 扁平化数组
 */
export function flattenArray<T>(arr: T[][]): T[] {
  return arr.reduce((acc, val) => acc.concat(val), []);
}

/**
 * 按 key 分组
 */
export function groupBy<T>(array: T[], key: keyof T): Record<string, T[]> {
  return array.reduce((result, item) => {
    const groupKey = String(item[key]);
    if (!result[groupKey]) {
      result[groupKey] = [];
    }
    result[groupKey].push(item);
    return result;
  }, {} as Record<string, T[]>);
}

/**
 * 去重数组
 */
export function uniqueArray<T>(array: T[], key?: keyof T): T[] {
  if (!key) {
    return [...new Set(array)];
  }
  const seen = new Set();
  return array.filter((item) => {
    const val = item[key];
    if (seen.has(val)) {
      return false;
    }
    seen.add(val);
    return true;
  });
}
```

---

### 4. constants.ts - 常量定义

**功能描述**: 模块常量定义。

**设计草案**:

```typescript
// constants.ts 设计草案

/**
 * 任务类型映射
 */
export const TASK_TYPE_LABELS: Record<TaskType, string> = {
  code_generation: '代码生成',
  code_analysis: '代码分析',
  knowledge_ingest: '知识摄取',
  kg_build: '图谱构建',
  workflow_run: '工作流执行',
  agent_task: 'Agent 任务',
};

/**
 * 任务状态映射
 */
export const TASK_STATUS_LABELS: Record<TaskStatus, string> = {
  pending: '等待中',
  running: '运行中',
  completed: '已完成',
  failed: '失败',
  cancelled: '已取消',
  paused: '已暂停',
};

/**
 * Agent 角色映射
 */
export const AGENT_ROLE_LABELS: Record<AgentRole, string> = {
  code: '编码',
  debug: '调试',
  review: '审查',
  orchestrator: '编排',
  ask: '问答',
};

/**
 * Agent 状态映射
 */
export const AGENT_STATUS_LABELS: Record<AgentStatus, string> = {
  idle: '空闲',
  running: '运行中',
  paused: '已暂停',
  stopped: '已停止',
  error: '错误',
};

/**
 * 工作流运行状态映射
 */
export const WORKFLOW_RUN_STATUS_LABELS: Record<WorkflowRunStatus, string> = {
  pending: '等待中',
  running: '运行中',
  completed: '已完成',
  failed: '失败',
  cancelled: '已取消',
};

/**
 * 模型选项
 */
export const MODEL_OPTIONS = [
  { value: 'claude-3-opus', label: 'Claude 3 Opus' },
  { value: 'claude-3-sonnet', label: 'Claude 3 Sonnet' },
  { value: 'claude-3-haiku', label: 'Claude 3 Haiku' },
  { value: 'gpt-4', label: 'GPT-4' },
  { value: 'gpt-3.5-turbo', label: 'GPT-3.5 Turbo' },
] as const;

/**
 * 默认分页配置
 */
export const DEFAULT_PAGINATION = {
  page: 1,
  limit: 20,
} as const;

/**
 * 自动刷新间隔 (毫秒)
 */
export const REFRESH_INTERVALS = {
  TASKS: 5000,
  AGENTS: 10000,
  STATUS: 30000,
} as const;

/**
 * 本地存储键名
 */
export const STORAGE_KEYS = {
  CHAT_SESSIONS: 'aizc_chat_sessions',
  CHAT_OPTIONS: 'aizc_chat_options',
  AIZC_CONFIG: 'aizc_config',
} as const;
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

// 格式化函数
export {
  formatDateTime,
  formatRelativeTime,
  formatDuration,
  formatFileSize,
  formatNumber,
  truncateText,
} from './formatters';

// 验证函数
export {
  isValidEmail,
  isValidUrl,
  isValidJson,
  isValidFilePath,
  isValidTaskType,
  isValidAgentRole,
} from './validators';

// 转换函数
export {
  objectToFormData,
  buildQueryString,
  deepClone,
  flattenArray,
  groupBy,
  uniqueArray,
} from './transformers';

// 常量
export {
  TASK_TYPE_LABELS,
  TASK_STATUS_LABELS,
  AGENT_ROLE_LABELS,
  AGENT_STATUS_LABELS,
  WORKFLOW_RUN_STATUS_LABELS,
  MODEL_OPTIONS,
  DEFAULT_PAGINATION,
  REFRESH_INTERVALS,
  STORAGE_KEYS,
} from './constants';
```

---

## 使用示例

```typescript
// 格式化
import { formatRelativeTime, formatFileSize } from '@/features/aizc/utils';

formatRelativeTime(task.updated_at); // "5分钟前"
formatFileSize(1024 * 1024); // "1.00 MB"

// 验证
import { isValidJson, isValidUrl } from '@/features/aizc/utils';

isValidJson('{"key": "value"}'); // true
isValidUrl('https://example.com'); // true

// 常量
import { TASK_STATUS_LABELS, MODEL_OPTIONS } from '@/features/aizc/utils';

TASK_STATUS_LABELS['running']; // "运行中"
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
