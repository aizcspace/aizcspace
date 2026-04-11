# Agents 组件设计文档

## 目录职责

存放 Agent 管理相关的 UI 组件，包括 Agent 卡片、Agent 列表、状态展示等。用于展示和管理 AI Agent 实例。

## 文件结构

```
agents/
├── AgentCard.tsx           # Agent 卡片
├── AgentList.tsx           # Agent 列表
├── AgentStatus.tsx         # Agent 状态展示
├── AgentDetailModal.tsx    # Agent 详情弹窗
├── AgentControlPanel.tsx   # Agent 控制面板
├── AgentCreateDialog.tsx   # 创建 Agent 对话框
├── AgentRuntimeInfo.tsx    # Agent Runtime 信息
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. AgentCard - Agent 卡片

**功能描述**: 展示单个 Agent 的基本信息和状态。

**设计草案**:

```typescript
// AgentCard.tsx 设计草案

import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { AgentStatus } from './AgentStatus';

interface AgentCardProps {
  agent: Agent;
  onClick?: () => void;
  onControl?: (action: 'stop' | 'pause' | 'resume') => void;
}

/**
 * Agent 卡片组件
 *
 * 布局结构:
 * ┌─────────────────────────────────┐
 * │ [🤖] Agent 名称           [状态]│
 * │ role: code                      │
 * ├─────────────────────────────────┤
 * │ 运行时: runtime-001              │
 * │ URL: ws://localhost:8080        │
 * │                                 │
 * │ [停止] [暂停] [查看详情]        │
 * └─────────────────────────────────┘
 */
export function AgentCard({ agent, onClick, onControl }: AgentCardProps) {
  const roleIcons: Record<AgentRole, LucideIcon> = {
    code: Code,
    debug: Bug,
    review: Eye,
    orchestrator: Workflow,
    ask: MessageSquare,
  };

  const RoleIcon = roleIcons[agent.role] || Bot;

  return (
    <Card
      className={cn(
        'cursor-pointer transition-all',
        onClick && 'hover:shadow-md hover:border-blue-300'
      )}
      onClick={onClick}
    >
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center">
              <RoleIcon className="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 className="font-semibold">{agent.name}</h3>
              <Badge variant="outline" className="text-xs">
                {agent.role}
              </Badge>
            </div>
          </div>
          <AgentStatus status={agent.status} />
        </div>
      </CardHeader>

      <CardContent>
        <div className="space-y-2 text-sm text-gray-600">
          <div className="flex items-center gap-2">
            <Server className="h-4 w-4" />
            <span className="font-mono text-xs">{agent.runtime_id}</span>
          </div>
          {agent.url && (
            <div className="flex items-center gap-2">
              <Link className="h-4 w-4" />
              <span className="font-mono text-xs truncate">{agent.url}</span>
            </div>
          )}
        </div>

        {/* 控制按钮 */}
        <div className="flex gap-2 mt-4">
          {agent.status === 'running' && (
            <>
              <Button
                variant="outline"
                size="sm"
                onClick={(e) => {
                  e.stopPropagation();
                  onControl?.('pause');
                }}
              >
                <Pause className="h-4 w-4 mr-1" />
                暂停
              </Button>
              <Button
                variant="destructive"
                size="sm"
                onClick={(e) => {
                  e.stopPropagation();
                  onControl?.('stop');
                }}
              >
                <Square className="h-4 w-4 mr-1" />
                停止
              </Button>
            </>
          )}
          {agent.status === 'paused' && (
            <Button
              variant="outline"
              size="sm"
              onClick={(e) => {
                e.stopPropagation();
                onControl?.('resume');
              }}
            >
              <Play className="h-4 w-4 mr-1" />
              恢复
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
```

**样式规范**:
- 头像: `h-10 w-10 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600`
- 角色标签: `Badge variant="outline"`
- 控制按钮间距: `gap-2`

---

### 2. AgentList - Agent 列表

**功能描述**: 网格布局展示所有 Agent。

**设计草案**:

```typescript
// AgentList.tsx 设计草案

import { AgentCard } from './AgentCard';

interface AgentListProps {
  agents: Agent[];
  loading?: boolean;
  onSelect?: (agent: Agent) => void;
  onControl?: (agentId: string, action: 'stop' | 'pause' | 'resume') => void;
}

/**
 * Agent 列表组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ [创建 Agent]  共 5 个 Agent             │
 * ├─────────────────────────────────────────┤
 * │ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
 * │ │ AgentCard│ │ AgentCard│ │ AgentCard│ │
 * │ └──────────┘ └──────────┘ └──────────┘ │
 * │ ┌──────────┐ ┌──────────┐              │
 * │ │ AgentCard│ │ AgentCard│              │
 * │ └──────────┘ └──────────┘              │
 * └─────────────────────────────────────────┘
 */
export function AgentList({
  agents,
  loading = false,
  onSelect,
  onControl,
}: AgentListProps) {
  if (loading) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {Array.from({ length: 3 }).map((_, i) => (
          <AgentCardSkeleton key={i} />
        ))}
      </div>
    );
  }

  if (agents.length === 0) {
    return (
      <div className="text-center py-12">
        <Bot className="h-12 w-12 mx-auto text-gray-300 mb-4" />
        <h3 className="text-lg font-medium text-gray-900">暂无 Agent</h3>
        <p className="text-gray-500 mt-1">创建你的第一个 AI Agent</p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {agents.map((agent) => (
        <AgentCard
          key={agent.id}
          agent={agent}
          onClick={() => onSelect?.(agent)}
          onControl={(action) => onControl?.(agent.id, action)}
        />
      ))}
    </div>
  );
}

// 骨架屏
function AgentCardSkeleton() {
  return (
    <Card className="animate-pulse">
      <CardHeader className="pb-2">
        <div className="flex items-center gap-3">
          <div className="h-10 w-10 rounded-lg bg-gray-200" />
          <div className="space-y-2">
            <div className="h-4 w-24 bg-gray-200 rounded" />
            <div className="h-3 w-16 bg-gray-200 rounded" />
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <div className="space-y-2">
          <div className="h-3 w-full bg-gray-200 rounded" />
          <div className="h-3 w-2/3 bg-gray-200 rounded" />
        </div>
      </CardContent>
    </Card>
  );
}
```

---

### 3. AgentStatus - Agent 状态

**功能描述**: 展示 Agent 运行状态，带动态指示器。

**设计草案**:

```typescript
// AgentStatus.tsx 设计草案

import { Badge } from '@/components/ui/badge';

interface AgentStatusProps {
  status: AgentStatus;
  showDot?: boolean;
}

/**
 * Agent 状态组件
 *
 * 状态映射:
 * - idle:     灰色    "空闲"
 * - running:  绿色动态 "运行中"
 * - paused:   黄色    "已暂停"
 * - stopped:  灰色    "已停止"
 * - error:    红色    "错误"
 */
export function AgentStatus({ status, showDot = true }: AgentStatusProps) {
  const config: Record<AgentStatus, { color: string; label: string; animate?: boolean }> = {
    idle: {
      color: 'bg-gray-500',
      label: '空闲',
    },
    running: {
      color: 'bg-green-500',
      label: '运行中',
      animate: true,
    },
    paused: {
      color: 'bg-yellow-500',
      label: '已暂停',
    },
    stopped: {
      color: 'bg-gray-400',
      label: '已停止',
    },
    error: {
      color: 'bg-red-500',
      label: '错误',
    },
  };

  const { color, label, animate } = config[status];

  return (
    <div className="flex items-center gap-2">
      {showDot && (
        <span
          className={cn(
            'h-2 w-2 rounded-full',
            color,
            animate && 'animate-pulse'
          )}
        />
      )}
      <Badge variant={status === 'error' ? 'destructive' : 'secondary'}>
        {label}
      </Badge>
    </div>
  );
}
```

---

### 4. AgentDetailModal - Agent 详情弹窗

**功能描述**: 展示 Agent 详细信息和统计数据。

**设计草案**:

```typescript
// AgentDetailModal.tsx 设计草案

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { AgentRuntimeInfo } from './AgentRuntimeInfo';

interface AgentDetailModalProps {
  agent: Agent | null;
  open: boolean;
  onClose: () => void;
}

/**
 * Agent 详情弹窗
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ Agent 名称                    [X]       │
 * ├─────────────────────────────────────────┤
 * │ [概览] [配置] [统计] [日志]             │
 * ├─────────────────────────────────────────┤
 * │                                         │
 * │  Agent 详细信息面板                     │
 * │                                         │
 * │  - 基本信息                             │
 * │  - 配置参数                             │
 * │  - 统计数据                             │
 * │  - 日志输出                             │
 * │                                         │
 * └─────────────────────────────────────────┘
 */
export function AgentDetailModal({
  agent,
  open,
  onClose,
}: AgentDetailModalProps) {
  if (!agent) return null;

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-4xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-3">
            <div className="h-8 w-8 rounded bg-blue-100 flex items-center justify-center">
              <Bot className="h-4 w-4 text-blue-600" />
            </div>
            <div>
              {agent.name}
              <span className="text-sm text-gray-500 ml-2">{agent.id}</span>
            </div>
          </DialogTitle>
        </DialogHeader>

        <Tabs defaultValue="overview">
          <TabsList className="grid w-full grid-cols-4">
            <TabsTrigger value="overview">概览</TabsTrigger>
            <TabsTrigger value="config">配置</TabsTrigger>
            <TabsTrigger value="stats">统计</TabsTrigger>
            <TabsTrigger value="logs">日志</TabsTrigger>
          </TabsList>

          <TabsContent value="overview" className="space-y-4">
            <AgentOverview agent={agent} />
          </TabsContent>

          <TabsContent value="config">
            <AgentConfig config={agent.config} />
          </TabsContent>

          <TabsContent value="stats">
            <AgentStats stats={agent.stats} />
          </TabsContent>

          <TabsContent value="logs">
            <AgentLogViewer agentId={agent.id} />
          </TabsContent>
        </Tabs>
      </DialogContent>
    </Dialog>
  );
}

// Agent 概览
function AgentOverview({ agent }: { agent: Agent }) {
  return (
    <div className="grid grid-cols-2 gap-6">
      <Card>
        <CardHeader>
          <CardTitle className="text-sm">基本信息</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          <div className="flex justify-between">
            <span className="text-gray-500">ID</span>
            <span className="font-mono">{agent.id}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-500">角色</span>
            <Badge>{agent.role}</Badge>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-500">状态</span>
            <AgentStatus status={agent.status} />
          </div>
          <div className="flex justify-between">
            <span className="text-gray-500">Runtime</span>
            <span>{agent.runtime_id}</span>
          </div>
        </CardContent>
      </Card>

      <AgentRuntimeInfo url={agent.url} />
    </div>
  );
}
```

---

### 5. AgentCreateDialog - 创建 Agent 对话框

**功能描述**: 创建新 Agent 的表单对话框。

**设计草案**:

```typescript
// AgentCreateDialog.tsx 设计草案

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Form,
  FormField,
  FormItem,
  FormLabel,
  FormControl,
  FormMessage,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

const createAgentSchema = z.object({
  name: z.string().min(1, '请输入 Agent 名称'),
  role: z.enum(['code', 'debug', 'review', 'orchestrator', 'ask']),
  workspace_id: z.string().optional(),
  model: z.string().default('claude-3-sonnet'),
  temperature: z.number().min(0).max(1).default(0.7),
});

interface AgentCreateDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: CreateAgentRequest) => void;
}

export function AgentCreateDialog({
  open,
  onClose,
  onSubmit,
}: AgentCreateDialogProps) {
  const form = useForm<z.infer<typeof createAgentSchema>>({
    resolver: zodResolver(createAgentSchema),
    defaultValues: {
      name: '',
      role: 'code',
      model: 'claude-3-sonnet',
      temperature: 0.7,
    },
  });

  const handleSubmit = (values: z.infer<typeof createAgentSchema>) => {
    onSubmit({
      name: values.name,
      role: values.role,
      workspace_id: values.workspace_id,
      config: {
        model: values.model,
        temperature: values.temperature,
        max_iterations: 10,
        permissions: {
          read: true,
          write: true,
          execute: true,
          web_search: true,
        },
      },
    });
    form.reset();
    onClose();
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>创建 Agent</DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(handleSubmit)}
            className="space-y-4"
          >
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input placeholder="输入 Agent 名称" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="role"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>角色</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="选择角色" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="code">编码</SelectItem>
                      <SelectItem value="debug">调试</SelectItem>
                      <SelectItem value="review">审查</SelectItem>
                      <SelectItem value="orchestrator">编排</SelectItem>
                      <SelectItem value="ask">问答</SelectItem>
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="model"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模型</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="claude-3-opus">Claude 3 Opus</SelectItem>
                      <SelectItem value="claude-3-sonnet">Claude 3 Sonnet</SelectItem>
                      <SelectItem value="gpt-4">GPT-4</SelectItem>
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <DialogFooter>
              <Button type="button" variant="outline" onClick={onClose}>
                取消
              </Button>
              <Button type="submit">创建</Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
```

---

### 6. AgentRuntimeInfo - Runtime 信息

**功能描述**: 展示 Agent Runtime 连接信息。

**设计草案**:

```typescript
// AgentRuntimeInfo.tsx 设计草案

interface AgentRuntimeInfoProps {
  url?: string;
}

export function AgentRuntimeInfo({ url }: AgentRuntimeInfoProps) {
  const [connectionStatus, setConnectionStatus] = useState<'connected' | 'disconnected'>('disconnected');

  useEffect(() => {
    if (!url) return;

    // WebSocket 连接状态检测
    const ws = new WebSocket(url);
    ws.onopen = () => setConnectionStatus('connected');
    ws.onclose = () => setConnectionStatus('disconnected');

    return () => ws.close();
  }, [url]);

  if (!url) {
    return (
      <Card>
        <CardContent className="py-8 text-center text-gray-500">
          <Unlink className="h-8 w-8 mx-auto mb-2" />
          <p>未连接到 Runtime</p>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-sm flex items-center gap-2">
          Runtime 信息
          <Badge
            variant={connectionStatus === 'connected' ? 'success' : 'destructive'}
          >
            {connectionStatus === 'connected' ? '已连接' : '未连接'}
          </Badge>
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-2">
        <div>
          <label className="text-xs text-gray-500">WebSocket URL</label>
          <code className="block bg-gray-100 p-2 rounded text-xs">{url}</code>
        </div>
        <div>
          <label className="text-xs text-gray-500">延迟</label>
          <p className="text-sm">12ms</p>
        </div>
      </CardContent>
    </Card>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { AgentCard } from './AgentCard';
export { AgentList } from './AgentList';
export { AgentStatus } from './AgentStatus';
export { AgentDetailModal } from './AgentDetailModal';
export { AgentControlPanel } from './AgentControlPanel';
export { AgentCreateDialog } from './AgentCreateDialog';
export { AgentRuntimeInfo } from './AgentRuntimeInfo';

// 类型导出
export type { AgentCardProps } from './AgentCard';
export type { AgentListProps } from './AgentList';
export type { AgentStatusProps } from './AgentStatus';
```

---

## 使用示例

```tsx
import {
  AgentList,
  AgentDetailModal,
  AgentCreateDialog,
} from '@/features/aizc/components/agents';

function AgentsPage() {
  const { agents, createAgent, controlAgent } = useAgents();
  const [selectedAgent, setSelectedAgent] = useState<Agent | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold">AI Agents</h2>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4 mr-2" />
          创建 Agent
        </Button>
      </div>

      <AgentList
        agents={agents}
        onSelect={setSelectedAgent}
        onControl={controlAgent}
      />

      <AgentDetailModal
        agent={selectedAgent}
        open={!!selectedAgent}
        onClose={() => setSelectedAgent(null)}
      />

      <AgentCreateDialog
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onSubmit={createAgent}
      />
    </div>
  );
}
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
