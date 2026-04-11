# Workflows 组件设计文档

## 目录职责

存放工作流管理相关的 UI 组件，包括工作流编辑器、节点组件、执行历史等。

## 文件结构

```
workflows/
├── WorkflowEditor.tsx      # 工作流编辑器 (React Flow)
├── WorkflowNode.tsx        # 工作流节点
├── WorkflowEdge.tsx        # 工作流边
├── NodePalette.tsx         # 节点面板
├── WorkflowList.tsx        # 工作流列表
├── WorkflowRunHistory.tsx  # 执行历史
├── WorkflowRunDetail.tsx   # 执行详情
├── RunWorkflowDialog.tsx   # 运行工作流对话框
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. WorkflowEditor - 工作流编辑器

**功能描述**: 基于 React Flow 的可视化工作流编辑器。

**设计草案**:

```typescript
// WorkflowEditor.tsx 设计草案

import ReactFlow, {
  Background,
  Controls,
  MiniMap,
  addEdge,
  useNodesState,
  useEdgesState,
  Connection,
  Node,
  Edge,
} from 'reactflow';
import 'reactflow/dist/style.css';

import { WorkflowNode } from './WorkflowNode';
import { NodePalette } from './NodePalette';

interface WorkflowEditorProps {
  workflow?: WorkflowDetail;
  onSave?: (definition: WorkflowDefinition) => void;
  readOnly?: boolean;
}

const nodeTypes = {
  custom: WorkflowNode,
};

/**
 * 工作流编辑器
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ [保存] [运行]                     [撤销] │
 * ├──────────┬──────────────────────────────┤
 * │          │                              │
 * │  Node    │      React Flow Canvas       │
 * │  Palette │      ┌─────┐    ┌─────┐     │
 * │          │      │Node │───▶│Node │     │
 * │ - Start  │      └──┬──┘    └──┬──┘     │
 * │ - LLM    │         │          │        │
 * │ - Code   │      ┌──▼──┐    ┌──▼──┐     │
 * │ - End    │      │Node │───▶│Node │     │
 * │          │      └─────┘    └─────┘     │
 * │          │                              │
 * └──────────┴──────────────────────────────┘
 */
export function WorkflowEditor({
  workflow,
  onSave,
  readOnly = false,
}: WorkflowEditorProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState(
    workflow?.definition.nodes || []
  );
  const [edges, setEdges, onEdgesChange] = useEdgesState(
    workflow?.definition.edges || []
  );
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);

  const onConnect = useCallback(
    (connection: Connection) => {
      setEdges((eds) => addEdge(connection, eds));
    },
    [setEdges]
  );

  const onNodeClick = useCallback((_: React.MouseEvent, node: Node) => {
    setSelectedNode(node);
  }, []);

  const handleAddNode = (type: string) => {
    const newNode: Node = {
      id: `node_${Date.now()}`,
      type: 'custom',
      position: { x: 100, y: 100 },
      data: { type, label: type, config: {} },
    };
    setNodes((nds) => [...nds, newNode]);
  };

  const handleSave = () => {
    onSave?.({
      nodes,
      edges,
    });
  };

  return (
    <div className="flex h-[600px] border rounded-lg">
      {/* 节点面板 */}
      {!readOnly && (
        <NodePalette onAddNode={handleAddNode} className="w-60 border-r" />
      )}

      {/* 编辑器画布 */}
      <div className="flex-1 relative">
        {/* 工具栏 */}
        <div className="absolute top-4 left-4 right-4 z-10 flex justify-between">
          <div className="flex gap-2">
            {!readOnly && (
              <Button onClick={handleSave}>
                <Save className="h-4 w-4 mr-2" />
                保存
              </Button>
            )}
            <Button variant="outline" onClick={() => onRun?.()}>
              <Play className="h-4 w-4 mr-2" />
              运行
            </Button>
          </div>
        </div>

        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onNodeClick={onNodeClick}
          nodeTypes={nodeTypes}
          fitView
          attributionPosition="bottom-right"
        >
          <Background />
          <Controls />
          <MiniMap />
        </ReactFlow>

        {/* 节点配置面板 */}
        {selectedNode && !readOnly && (
          <NodeConfigPanel
            node={selectedNode}
            onUpdate={(data) => {
              setNodes((nds) =>
                nds.map((n) =>
                  n.id === selectedNode.id ? { ...n, data } : n
                )
              );
            }}
            onClose={() => setSelectedNode(null)}
          />
        )}
      </div>
    </div>
  );
}
```

---

### 2. WorkflowNode - 工作流节点

**功能描述**: 自定义工作流节点组件。

**设计草案**:

```typescript
// WorkflowNode.tsx 设计草案

import { Handle, Position, NodeProps } from 'reactflow';

interface WorkflowNodeData {
  type: string;
  label: string;
  config: Record<string, any>;
  status?: 'idle' | 'running' | 'completed' | 'failed';
}

const nodeIcons: Record<string, LucideIcon> = {
  start: Play,
  llm: MessageSquare,
  code: Code,
  condition: GitBranch,
  http: Globe,
  database: Database,
  end: Square,
};

const nodeColors: Record<string, string> = {
  start: 'bg-green-100 border-green-300',
  llm: 'bg-blue-100 border-blue-300',
  code: 'bg-purple-100 border-purple-300',
  condition: 'bg-yellow-100 border-yellow-300',
  http: 'bg-orange-100 border-orange-300',
  database: 'bg-gray-100 border-gray-300',
  end: 'bg-red-100 border-red-300',
};

/**
 * 工作流节点组件
 */
export function WorkflowNode({ data, selected }: NodeProps<WorkflowNodeData>) {
  const Icon = nodeIcons[data.type] || Box;
  const colorClass = nodeColors[data.type] || 'bg-gray-100 border-gray-300';

  return (
    <div
      className={cn(
        'min-w-[120px] rounded-lg border-2 p-3 shadow-sm',
        colorClass,
        selected && 'ring-2 ring-blue-500'
      )}
    >
      {/* 输入连接点 */}
      <Handle
        type="target"
        position={Position.Top}
        className="!bg-gray-400 !w-3 !h-3"
      />

      {/* 节点内容 */}
      <div className="flex items-center gap-2">
        <Icon className="h-4 w-4" />
        <span className="font-medium text-sm">{data.label}</span>
      </div>

      {/* 状态指示器 */}
      {data.status && (
        <div className="mt-2">
          <WorkflowNodeStatus status={data.status} />
        </div>
      )}

      {/* 输出连接点 */}
      <Handle
        type="source"
        position={Position.Bottom}
        className="!bg-gray-400 !w-3 !h-3"
      />
    </div>
  );
}

// 节点状态指示器
function WorkflowNodeStatus({
  status,
}: {
  status: 'idle' | 'running' | 'completed' | 'failed';
}) {
  const config = {
    idle: { color: 'bg-gray-400', label: '等待' },
    running: { color: 'bg-blue-400 animate-pulse', label: '运行中' },
    completed: { color: 'bg-green-400', label: '完成' },
    failed: { color: 'bg-red-400', label: '失败' },
  };

  const { color, label } = config[status];

  return (
    <div className="flex items-center gap-1">
      <span className={cn('h-2 w-2 rounded-full', color)} />
      <span className="text-xs text-gray-600">{label}</span>
    </div>
  );
}
```

---

### 3. NodePalette - 节点面板

**功能描述**: 可拖拽的节点类型面板。

**设计草案**:

```typescript
// NodePalette.tsx 设计草案

interface NodePaletteProps {
  onAddNode: (type: string) => void;
  className?: string;
}

const nodeTypes = [
  { type: 'start', label: '开始', icon: Play, color: 'bg-green-100' },
  { type: 'llm', label: 'LLM', icon: MessageSquare, color: 'bg-blue-100' },
  { type: 'code', label: '代码', icon: Code, color: 'bg-purple-100' },
  { type: 'condition', label: '条件', icon: GitBranch, color: 'bg-yellow-100' },
  { type: 'http', label: 'HTTP', icon: Globe, color: 'bg-orange-100' },
  { type: 'database', label: '数据库', icon: Database, color: 'bg-gray-100' },
  { type: 'end', label: '结束', icon: Square, color: 'bg-red-100' },
];

/**
 * 节点面板组件
 */
export function NodePalette({ onAddNode, className }: NodePaletteProps) {
  return (
    <div className={cn('bg-gray-50 p-4', className)}>
      <h3 className="font-medium mb-4">节点类型</h3>
      <div className="space-y-2">
        {nodeTypes.map((node) => (
          <button
            key={node.type}
            onClick={() => onAddNode(node.type)}
            className={cn(
              'w-full flex items-center gap-3 p-2 rounded-lg border',
              'hover:shadow-sm transition-shadow',
              'bg-white hover:border-blue-300'
            )}
          >
            <div className={cn('h-8 w-8 rounded flex items-center justify-center', node.color)}>
              <node.icon className="h-4 w-4" />
            </div>
            <span className="text-sm font-medium">{node.label}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
```

---

### 4. WorkflowRunHistory - 执行历史

**功能描述**: 展示工作流执行历史。

**设计草案**:

```typescript
// WorkflowRunHistory.tsx 设计草案

interface WorkflowRunHistoryProps {
  runs: WorkflowRun[];
  onViewDetail?: (run: WorkflowRun) => void;
}

/**
 * 工作流执行历史
 */
export function WorkflowRunHistory({ runs, onViewDetail }: WorkflowRunHistoryProps) {
  return (
    <div className="border rounded-lg">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>执行 ID</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>开始时间</TableHead>
            <TableHead>耗时</TableHead>
            <TableHead className="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {runs.map((run) => (
            <TableRow key={run.id}>
              <TableCell className="font-mono text-xs">{run.id}</TableCell>
              <TableCell>
                <WorkflowRunStatusBadge status={run.status} />
              </TableCell>
              <TableCell>{formatDateTime(run.started_at)}</TableCell>
              <TableCell>
                {run.completed_at
                  ? formatDuration(
                      new Date(run.started_at),
                      new Date(run.completed_at)
                    )
                  : '-'}
              </TableCell>
              <TableCell className="text-right">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => onViewDetail?.(run)}
                >
                  <Eye className="h-4 w-4" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}

// 执行状态标签
function WorkflowRunStatusBadge({
  status,
}: {
  status: WorkflowRunStatus;
}) {
  const config: Record<WorkflowRunStatus, { variant: string; label: string }> = {
    pending: { variant: 'secondary', label: '等待中' },
    running: { variant: 'default', label: '运行中' },
    completed: { variant: 'success', label: '完成' },
    failed: { variant: 'destructive', label: '失败' },
    cancelled: { variant: 'warning', label: '已取消' },
  };

  const { variant, label } = config[status];
  return <Badge variant={variant}>{label}</Badge>;
}
```

---

### 5. RunWorkflowDialog - 运行工作流对话框

**功能描述**: 配置并运行工作流的对话框。

**设计草案**:

```typescript
// RunWorkflowDialog.tsx 设计草案

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';

interface RunWorkflowDialogProps {
  workflow: Workflow;
  open: boolean;
  onClose: () => void;
  onSubmit: (input: any, async: boolean) => void;
}

/**
 * 运行工作流对话框
 */
export function RunWorkflowDialog({
  workflow,
  open,
  onClose,
  onSubmit,
}: RunWorkflowDialogProps) {
  const [inputData, setInputData] = useState('{}');
  const [isAsync, setIsAsync] = useState(true);
  const [isRunning, setIsRunning] = useState(false);

  const handleSubmit = async () => {
    setIsRunning(true);
    try {
      const parsed = JSON.parse(inputData);
      await onSubmit(parsed, isAsync);
      onClose();
    } catch (e) {
      toast.error('输入数据格式错误');
    } finally {
      setIsRunning(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>运行工作流: {workflow.name}</DialogTitle>
        </DialogHeader>

        <div className="space-y-4 py-4">
          {/* 输入参数 */}
          <div className="space-y-2">
            <Label>输入参数 (JSON)</Label>
            <Textarea
              value={inputData}
              onChange={(e) => setInputData(e.target.value)}
              rows={6}
              className="font-mono text-sm"
              placeholder='{"key": "value"}'
            />
          </div>

          {/* 异步选项 */}
          <div className="flex items-center gap-2">
            <Switch checked={isAsync} onCheckedChange={setIsAsync} />
            <Label>异步执行</Label>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={isRunning}>
            {isRunning ? (
              <>
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                运行中...
              </>
            ) : (
              <>
                <Play className="h-4 w-4 mr-2" />
                运行
              </>
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { WorkflowEditor } from './WorkflowEditor';
export { WorkflowNode } from './WorkflowNode';
export { WorkflowEdge } from './WorkflowEdge';
export { NodePalette } from './NodePalette';
export { WorkflowList } from './WorkflowList';
export { WorkflowRunHistory } from './WorkflowRunHistory';
export { WorkflowRunDetail } from './WorkflowRunDetail';
export { RunWorkflowDialog } from './RunWorkflowDialog';
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
