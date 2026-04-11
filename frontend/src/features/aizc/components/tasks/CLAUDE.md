# Tasks 组件设计文档

## 目录职责

存放任务监控相关的 UI 组件，包括任务列表、状态标签、进度条等。用于展示后台任务执行状态和进度。

## 文件结构

```
tasks/
├── TaskTable.tsx           # 任务列表表格
├── TaskStatusBadge.tsx     # 任务状态标签
├── TaskProgress.tsx        # 任务进度条
├── TaskCard.tsx            # 任务卡片
├── TaskFilter.tsx          # 任务筛选器
├── TaskDetailDrawer.tsx    # 任务详情抽屉
├── TaskLogViewer.tsx       # 任务日志查看器
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. TaskTable - 任务列表表格

**功能描述**: 展示任务列表，支持排序、筛选、分页。

**设计草案**:

```typescript
// TaskTable.tsx 设计草案

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { TaskStatusBadge } from './TaskStatusBadge';
import { TaskProgress } from './TaskProgress';

interface TaskTableProps {
  tasks: Task[];
  loading?: boolean;
  onRefresh?: () => void;
  onViewDetail?: (task: Task) => void;
  onCancel?: (taskId: string) => void;
}

/**
 * 任务列表表格
 *
 * 布局结构:
 * ┌────────────────────────────────────────────────────────────┐
 * │ 任务名称    类型      状态      进度      更新时间    操作   │
 * ├────────────────────────────────────────────────────────────┤
 * │ task-001  代码生成  [运行中]  [████░░]  2分钟前   [查看]   │
 * │ task-002  知识摄取  [完成]    [██████]  5分钟前   [查看]   │
 * │ task-003  图谱构建  [失败]    [██░░░░]  10分钟前  [重试]   │
 * └────────────────────────────────────────────────────────────┘
 */
export function TaskTable({
  tasks,
  loading = false,
  onRefresh,
  onViewDetail,
  onCancel,
}: TaskTableProps) {
  return (
    <div className="border rounded-lg">
      {/* 工具栏 */}
      <div className="flex items-center justify-between p-4 border-b">
        <h3 className="font-semibold">后台任务</h3>
        <Button
          variant="outline"
          size="sm"
          onClick={onRefresh}
          disabled={loading}
        >
          <RefreshCw className={cn('h-4 w-4 mr-2', loading && 'animate-spin')} />
          刷新
        </Button>
      </div>

      {/* 表格 */}
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>任务名称</TableHead>
            <TableHead>类型</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>进度</TableHead>
            <TableHead>更新时间</TableHead>
            <TableHead className="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {tasks.length === 0 ? (
            <TableRow>
              <TableCell colSpan={6} className="text-center py-8">
                暂无任务
              </TableCell>
            </TableRow>
          ) : (
            tasks.map((task) => (
              <TableRow key={task.id}>
                <TableCell>
                  <div className="font-medium">{task.name}</div>
                  <div className="text-xs text-gray-500">{task.id}</div>
                </TableCell>
                <TableCell>
                  <TaskTypeLabel type={task.type} />
                </TableCell>
                <TableCell>
                  <TaskStatusBadge status={task.status} />
                </TableCell>
                <TableCell>
                  <TaskProgress
                    progress={task.progress}
                    status={task.status}
                  />
                </TableCell>
                <TableCell>{formatRelativeTime(task.updated_at)}</TableCell>
                <TableCell className="text-right">
                  <TaskActions
                    task={task}
                    onView={() => onViewDetail?.(task)}
                    onCancel={() => onCancel?.(task.id)}
                  />
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  );
}

// 任务类型标签
function TaskTypeLabel({ type }: { type: TaskType }) {
  const labels: Record<TaskType, string> = {
    code_generation: '代码生成',
    code_analysis: '代码分析',
    knowledge_ingest: '知识摄取',
    kg_build: '图谱构建',
    workflow_run: '工作流执行',
    agent_task: 'Agent 任务',
  };

  return <span className="text-sm">{labels[type]}</span>;
}

// 任务操作按钮
function TaskActions({
  task,
  onView,
  onCancel,
}: {
  task: Task;
  onView: () => void;
  onCancel: () => void;
}) {
  return (
    <div className="flex items-center gap-2">
      <Button variant="ghost" size="sm" onClick={onView}>
        <Eye className="h-4 w-4" />
      </Button>
      {(task.status === 'running' || task.status === 'pending') && (
        <Button variant="ghost" size="sm" onClick={onCancel}>
          <XCircle className="h-4 w-4 text-red-500" />
        </Button>
      )}
    </div>
  );
}
```

---

### 2. TaskStatusBadge - 任务状态标签

**功能描述**: 根据任务状态显示不同样式的标签。

**设计草案**:

```typescript
// TaskStatusBadge.tsx 设计草案

import { Badge } from '@/components/ui/badge';

interface TaskStatusBadgeProps {
  status: TaskStatus;
  className?: string;
}

/**
 * 任务状态标签
 *
 * 状态映射:
 * - pending:   灰色    "等待中"
 * - running:   蓝色    "运行中"
 * - completed: 绿色    "已完成"
 * - failed:    红色    "失败"
 * - cancelled: 橙色    "已取消"
 * - paused:    黄色    "已暂停"
 */
export function TaskStatusBadge({ status, className }: TaskStatusBadgeProps) {
  const config: Record<TaskStatus, { variant: string; label: string; icon?: LucideIcon }> = {
    pending: {
      variant: 'secondary',
      label: '等待中',
      icon: Clock,
    },
    running: {
      variant: 'default',
      label: '运行中',
      icon: Loader2,
    },
    completed: {
      variant: 'success',
      label: '已完成',
      icon: CheckCircle,
    },
    failed: {
      variant: 'destructive',
      label: '失败',
      icon: XCircle,
    },
    cancelled: {
      variant: 'warning',
      label: '已取消',
      icon: Ban,
    },
    paused: {
      variant: 'outline',
      label: '已暂停',
      icon: Pause,
    },
  };

  const { variant, label, icon: Icon } = config[status];

  return (
    <Badge variant={variant} className={className}>
      {Icon && <Icon className="h-3 w-3 mr-1" />}
      {label}
    </Badge>
  );
}
```

**状态样式映射**:

| 状态 | 颜色 | 变体 | 图标 |
|------|------|------|------|
| pending | 灰色 | secondary | Clock |
| running | 蓝色 | default | Loader2 |
| completed | 绿色 | success | CheckCircle |
| failed | 红色 | destructive | XCircle |
| cancelled | 橙色 | warning | Ban |
| paused | 黄色 | outline | Pause |

---

### 3. TaskProgress - 任务进度条

**功能描述**: 显示任务执行进度，支持不同状态的样式。

**设计草案**:

```typescript
// TaskProgress.tsx 设计草案

import { Progress } from '@/components/ui/progress';

interface TaskProgressProps {
  progress?: number; // 0-100
  status: TaskStatus;
  showLabel?: boolean;
  size?: 'sm' | 'default' | 'lg';
}

/**
 * 任务进度条
 *
 * 显示样式:
 * - 运行中: 蓝色动画进度条
 * - 完成:   绿色满进度条
 * - 失败:   红色进度条
 * - 其他:   灰色进度条
 */
export function TaskProgress({
  progress = 0,
  status,
  showLabel = true,
  size = 'default',
}: TaskProgressProps) {
  const normalizedProgress = Math.min(Math.max(progress, 0), 100);

  const getProgressColor = () => {
    switch (status) {
      case 'completed':
        return 'bg-green-500';
      case 'failed':
        return 'bg-red-500';
      case 'running':
        return 'bg-blue-500';
      default:
        return 'bg-gray-400';
    }
  };

  const heightClass = {
    sm: 'h-1',
    default: 'h-2',
    lg: 'h-3',
  }[size];

  return (
    <div className="flex items-center gap-2">
      <div className={cn('flex-1', heightClass)}>
        <Progress
          value={normalizedProgress}
          className={cn(heightClass, getProgressColor())}
        />
      </div>
      {showLabel && (
        <span className="text-xs text-gray-500 w-10 text-right">
          {Math.round(normalizedProgress)}%
        </span>
      )}
    </div>
  );
}
```

---

### 4. TaskCard - 任务卡片

**功能描述**: 卡片式任务展示，适用于概览页面。

**设计草案**:

```typescript
// TaskCard.tsx 设计草案

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface TaskCardProps {
  task: Task;
  onClick?: () => void;
}

/**
 * 任务卡片组件
 *
 * 布局结构:
 * ┌─────────────────────────────────┐
 * │ [图标] 任务名称            [状态]│
 * │                                 │
 * │ 类型: 代码生成                  │
 * │                                 │
 * │ [==========>    ] 65%          │
 * │                                 │
 * │ 开始: 2分钟前    预计: 3分钟后  │
 * └─────────────────────────────────┘
 */
export function TaskCard({ task, onClick }: TaskCardProps) {
  const Icon = getTaskIcon(task.type);

  return (
    <Card
      className={cn('cursor-pointer hover:shadow-md transition-shadow', onClick && 'hover:border-blue-300')}
      onClick={onClick}
    >
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-2">
            <div className="h-8 w-8 rounded bg-blue-100 flex items-center justify-center">
              <Icon className="h-4 w-4 text-blue-600" />
            </div>
            <CardTitle className="text-sm font-medium">{task.name}</CardTitle>
          </div>
          <TaskStatusBadge status={task.status} />
        </div>
      </CardHeader>
      <CardContent>
        <p className="text-xs text-gray-500 mb-3">
          {getTaskTypeLabel(task.type)}
        </p>

        <TaskProgress progress={task.progress} status={task.status} />

        <div className="flex items-center justify-between mt-3 text-xs text-gray-400">
          <span>开始: {formatRelativeTime(task.created_at)}</span>
          {task.status === 'running' && (
            <span>预计: {calculateETA(task)}</span>
          )}
        </div>
      </CardContent>
    </Card>
  );
}

// 获取任务图标
function getTaskIcon(type: TaskType): LucideIcon {
  const icons: Record<TaskType, LucideIcon> = {
    code_generation: Code,
    code_analysis: Search,
    knowledge_ingest: Database,
    kg_build: Share2,
    workflow_run: Workflow,
    agent_task: Bot,
  };
  return icons[type];
}
```

---

### 5. TaskDetailDrawer - 任务详情抽屉

**功能描述**: 侧边抽屉展示任务详细信息。

**设计草案**:

```typescript
// TaskDetailDrawer.tsx 设计草案

import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { TaskLogViewer } from './TaskLogViewer';

interface TaskDetailDrawerProps {
  task: Task | null;
  open: boolean;
  onClose: () => void;
}

/**
 * 任务详情抽屉
 *
 * 布局结构:
 * ┌─────────────────────────┐
 * │ 任务详情            [X] │
 * ├─────────────────────────┤
 * │ [概览] [日志] [结果]    │
 * ├─────────────────────────┤
 * │                         │
 * │  任务信息面板           │
 * │                         │
 * │  日志查看器             │
 * │                         │
 * │  结果展示               │
 * │                         │
 * └─────────────────────────┘
 */
export function TaskDetailDrawer({
  task,
  open,
  onClose,
}: TaskDetailDrawerProps) {
  if (!task) return null;

  return (
    <Sheet open={open} onOpenChange={onClose}>
      <SheetContent className="w-[600px] sm:max-w-[600px]">
        <SheetHeader>
          <SheetTitle className="flex items-center gap-2">
            {task.name}
            <TaskStatusBadge status={task.status} />
          </SheetTitle>
        </SheetHeader>

        <Tabs defaultValue="overview" className="mt-4">
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="overview">概览</TabsTrigger>
            <TabsTrigger value="logs">日志</TabsTrigger>
            <TabsTrigger value="result">结果</TabsTrigger>
          </TabsList>

          <TabsContent value="overview" className="space-y-4">
            <TaskOverview task={task} />
          </TabsContent>

          <TabsContent value="logs">
            <TaskLogViewer taskId={task.id} />
          </TabsContent>

          <TabsContent value="result">
            <TaskResult task={task} />
          </TabsContent>
        </Tabs>
      </SheetContent>
    </Sheet>
  );
}

// 任务概览
function TaskOverview({ task }: { task: Task }) {
  return (
    <div className="space-y-4">
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="text-xs text-gray-500">任务 ID</label>
          <p className="font-mono text-sm">{task.id}</p>
        </div>
        <div>
          <label className="text-xs text-gray-500">类型</label>
          <p className="text-sm">{getTaskTypeLabel(task.type)}</p>
        </div>
        <div>
          <label className="text-xs text-gray-500">优先级</label>
          <p className="text-sm">{task.priority}</p>
        </div>
        <div>
          <label className="text-xs text-gray-500">Agent</label>
          <p className="text-sm">{task.agent_id || 'N/A'}</p>
        </div>
      </div>

      <div>
        <label className="text-xs text-gray-500">进度</label>
        <TaskProgress progress={task.progress} status={task.status} size="lg" />
      </div>

      <div className="grid grid-cols-2 gap-4 text-sm">
        <div>
          <label className="text-xs text-gray-500">创建时间</label>
          <p>{formatDateTime(task.created_at)}</p>
        </div>
        <div>
          <label className="text-xs text-gray-500">更新时间</label>
          <p>{formatDateTime(task.updated_at)}</p>
        </div>
        {task.started_at && (
          <div>
            <label className="text-xs text-gray-500">开始时间</label>
            <p>{formatDateTime(task.started_at)}</p>
          </div>
        )}
        {task.completed_at && (
          <div>
            <label className="text-xs text-gray-500">完成时间</label>
            <p>{formatDateTime(task.completed_at)}</p>
          </div>
        )}
      </div>

      {task.message && (
        <div>
          <label className="text-xs text-gray-500">当前消息</label>
          <p className="text-sm bg-gray-50 p-2 rounded">{task.message}</p>
        </div>
      )}

      {task.error && (
        <div>
          <label className="text-xs text-red-500">错误信息</label>
          <p className="text-sm bg-red-50 text-red-600 p-2 rounded">
            {task.error.message}
          </p>
        </div>
      )}
    </div>
  );
}
```

---

### 6. TaskLogViewer - 任务日志查看器

**功能描述**: 实时显示任务执行日志。

**设计草案**:

```typescript
// TaskLogViewer.tsx 设计草案

import { useEffect, useRef, useState } from 'react';
import { ScrollArea } from '@/components/ui/scroll-area';

interface TaskLogViewerProps {
  taskId: string;
  autoScroll?: boolean;
}

/**
 * 任务日志查看器
 *
 * 布局结构:
 * ┌─────────────────────────┐
 * │ [自动滚动 ▼] [清空]     │
 * ├─────────────────────────┤
 * │ 2024-01-20 10:23:45     │
 * │ [INFO] 开始执行任务     │
 * │                         │
 * │ 2024-01-20 10:23:46     │
 * │ [DEBUG] 加载配置...     │
 * │                         │
 * │ 2024-01-20 10:23:47     │
 * │ [INFO] 处理完成         │
 * └─────────────────────────┘
 */
export function TaskLogViewer({ taskId, autoScroll = true }: TaskLogViewerProps) {
  const [logs, setLogs] = useState<TaskLog[]>([]);
  const scrollRef = useRef<HTMLDivElement>(null);

  // 模拟 WebSocket 实时日志
  useEffect(() => {
    const unsubscribe = websocketService.onTaskLog(taskId, (log) => {
      setLogs((prev) => [...prev, log]);
    });

    return unsubscribe;
  }, [taskId]);

  // 自动滚动到底部
  useEffect(() => {
    if (autoScroll && scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [logs, autoScroll]);

  return (
    <div className="border rounded-lg h-[400px]">
      {/* 工具栏 */}
      <div className="flex items-center justify-between p-2 border-b bg-gray-50">
        <Select defaultValue="all">
          <SelectTrigger className="w-[120px] h-8">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部日志</SelectItem>
            <SelectItem value="info">信息</SelectItem>
            <SelectItem value="warn">警告</SelectItem>
            <SelectItem value="error">错误</SelectItem>
          </SelectContent>
        </Select>
        <Button variant="ghost" size="sm">
          <Trash className="h-4 w-4 mr-1" />
          清空
        </Button>
      </div>

      {/* 日志内容 */}
      <ScrollArea ref={scrollRef} className="h-[350px] p-2 font-mono text-xs">
        {logs.length === 0 ? (
          <div className="text-center text-gray-400 py-8">暂无日志</div>
        ) : (
          <div className="space-y-1">
            {logs.map((log, index) => (
              <LogLine key={index} log={log} />
            ))}
          </div>
        )}
      </ScrollArea>
    </div>
  );
}

// 单行日志
function LogLine({ log }: { log: TaskLog }) {
  const levelColors: Record<string, string> = {
    debug: 'text-gray-500',
    info: 'text-blue-600',
    warn: 'text-yellow-600',
    error: 'text-red-600',
  };

  return (
    <div className="flex gap-2">
      <span className="text-gray-400">{formatTime(log.timestamp)}</span>
      <span className={cn('font-semibold', levelColors[log.level])}>
        [{log.level.toUpperCase()}]
      </span>
      <span className="text-gray-700">{log.message}</span>
    </div>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { TaskTable } from './TaskTable';
export { TaskStatusBadge } from './TaskStatusBadge';
export { TaskProgress } from './TaskProgress';
export { TaskCard } from './TaskCard';
export { TaskFilter } from './TaskFilter';
export { TaskDetailDrawer } from './TaskDetailDrawer';
export { TaskLogViewer } from './TaskLogViewer';

// 类型导出
export type { TaskTableProps } from './TaskTable';
export type { TaskStatusBadgeProps } from './TaskStatusBadge';
export type { TaskProgressProps } from './TaskProgress';
export type { TaskCardProps } from './TaskCard';
```

---

## 使用示例

### 任务监控页面

```tsx
import {
  TaskTable,
  TaskCard,
  TaskDetailDrawer,
} from '@/features/aizc/components/tasks';

function TaskMonitorPage() {
  const { tasks, loading, refresh } = useTasks();
  const [selectedTask, setSelectedTask] = useState<Task | null>(null);

  return (
    <div className="space-y-6">
      {/* 运行中任务卡片 */}
      <div className="grid grid-cols-3 gap-4">
        {tasks
          .filter((t) => t.status === 'running')
          .map((task) => (
            <TaskCard
              key={task.id}
              task={task}
              onClick={() => setSelectedTask(task)}
            />
          ))}
      </div>

      {/* 任务列表 */}
      <TaskTable
        tasks={tasks}
        loading={loading}
        onRefresh={refresh}
        onViewDetail={setSelectedTask}
      />

      {/* 详情抽屉 */}
      <TaskDetailDrawer
        task={selectedTask}
        open={!!selectedTask}
        onClose={() => setSelectedTask(null)}
      />
    </div>
  );
}
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
