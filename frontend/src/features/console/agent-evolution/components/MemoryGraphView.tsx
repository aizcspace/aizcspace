/**
 * MemoryGraphView — 记忆图谱可视化
 * 使用 React Flow 展示记忆节点，节点颜色按 category，大小按权重
 * 点击节点展示详情
 */

import React, { useMemo, useCallback } from 'react';
import ReactFlow, {
  Node,
  Edge,
  Controls,
  Background,
  BackgroundVariant,
  useNodesState,
  useEdgesState,
  Handle,
  Position,
  NodeProps,
} from 'reactflow';
import 'reactflow/dist/style.css';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { cn } from '@/lib/utils';
import { useEvolutionMemory } from '../api';
import { useEvolutionStore } from '../store';
import type { MemoryNode, MutationCategory, MemoryOutcome } from '../types';
import { MUTATION_CATEGORY_LABELS } from '../types';

// ── Color map ─────────────────────────────────────────────

const CATEGORY_BG: Record<MutationCategory, string> = {
  repair: '#fca5a5',   // red-300
  optimize: '#93c5fd', // blue-300
  innovate: '#86efac', // green-300
};

const CATEGORY_BORDER: Record<MutationCategory, string> = {
  repair: '#ef4444',
  optimize: '#3b82f6',
  innovate: '#22c55e',
};

const OUTCOME_ICON: Record<MemoryOutcome, string> = {
  success: '✓',
  failure: '✗',
  partial: '~',
};

// ── Custom Memory Node ─────────────────────────────────────

interface MemoryNodeData {
  memoryNode: MemoryNode;
  isSelected: boolean;
  onSelect: (id: string) => void;
}

function MemoryFlowNode({ data }: NodeProps<MemoryNodeData>) {
  const { memoryNode: node, isSelected, onSelect } = data;
  const size = Math.max(40, Math.min(80, node.weight * 60));
  const bg = CATEGORY_BG[node.category] ?? '#e5e7eb';
  const border = CATEGORY_BORDER[node.category] ?? '#9ca3af';

  return (
    <>
      <Handle type="target" position={Position.Top} className="opacity-0" />
      <div
        onClick={() => onSelect(node.id)}
        className={cn(
          'rounded-full flex flex-col items-center justify-center cursor-pointer transition-all',
          isSelected && 'ring-2 ring-offset-2 ring-primary',
        )}
        style={{
          width: size,
          height: size,
          backgroundColor: bg,
          border: `2px solid ${border}`,
        }}
      >
        <span className="text-xs font-bold leading-none">
          {OUTCOME_ICON[node.outcome]}
        </span>
        <span className="text-[9px] text-gray-700 leading-none mt-0.5">
          {node.weight.toFixed(2)}
        </span>
      </div>
      <Handle type="source" position={Position.Bottom} className="opacity-0" />
    </>
  );
}

const nodeTypes = { memoryNode: MemoryFlowNode };

// ── Detail Panel ─────────────────────────────────────────

interface DetailPanelProps {
  node: MemoryNode | null;
}

function DetailPanel({ node }: DetailPanelProps) {
  if (!node) {
    return (
      <div className="text-sm text-muted-foreground text-center py-8">
        点击节点查看详情
      </div>
    );
  }

  return (
    <div className="space-y-3 text-sm">
      <div>
        <p className="text-xs text-muted-foreground mb-1">信号摘要</p>
        <p className="font-medium">{node.signal_summary || '—'}</p>
      </div>
      <div className="flex gap-4">
        <div>
          <p className="text-xs text-muted-foreground">类型</p>
          <Badge variant="outline" className="mt-0.5">
            {MUTATION_CATEGORY_LABELS[node.category]}
          </Badge>
        </div>
        <div>
          <p className="text-xs text-muted-foreground">结果</p>
          <p
            className={cn(
              'font-semibold mt-0.5',
              node.outcome === 'success' && 'text-green-600',
              node.outcome === 'failure' && 'text-red-600',
              node.outcome === 'partial' && 'text-yellow-600',
            )}
          >
            {node.outcome === 'success' ? '成功' : node.outcome === 'failure' ? '失败' : '部分成功'}
          </p>
        </div>
        <div>
          <p className="text-xs text-muted-foreground">权重</p>
          <p className="font-mono font-semibold mt-0.5">{node.weight.toFixed(3)}</p>
        </div>
      </div>
      <div>
        <p className="text-xs text-muted-foreground">分数变化</p>
        <p
          className={cn(
            'font-mono font-semibold',
            node.score_delta >= 0 ? 'text-green-600' : 'text-red-600',
          )}
        >
          {node.score_delta >= 0 ? '+' : ''}{node.score_delta.toFixed(3)}
        </p>
      </div>
      {node.env_fingerprint && (
        <div>
          <p className="text-xs text-muted-foreground">环境指纹</p>
          <p className="font-mono text-xs text-foreground/70 truncate">
            {node.env_fingerprint}
          </p>
        </div>
      )}
      <div>
        <p className="text-xs text-muted-foreground">时间</p>
        <p className="text-xs">{new Date(node.created_at).toLocaleString('zh-CN')}</p>
      </div>
    </div>
  );
}

// ── Main Component ─────────────────────────────────────────

interface MemoryGraphViewProps {
  agentId: string;
}

const MemoryGraphView: React.FC<MemoryGraphViewProps> = ({ agentId }) => {
  const { selectedMemoryNodeId, selectMemoryNode } = useEvolutionStore();
  const { data: memoryNodes = [], isLoading } = useEvolutionMemory(agentId);

  // Build React Flow nodes (simple radial layout)
  const flowNodes: Node<MemoryNodeData>[] = useMemo(() => {
    const count = memoryNodes.length;
    return memoryNodes.map((n, i) => {
      const angle = (2 * Math.PI * i) / Math.max(count, 1);
      const radius = Math.min(200, 60 + count * 8);
      return {
        id: n.id,
        type: 'memoryNode',
        position: {
          x: 300 + radius * Math.cos(angle),
          y: 200 + radius * Math.sin(angle),
        },
        data: {
          memoryNode: n,
          isSelected: selectedMemoryNodeId === n.id,
          onSelect: selectMemoryNode,
        },
      };
    });
  }, [memoryNodes, selectedMemoryNodeId, selectMemoryNode]);

  // Edges: connect nodes within 1 day of each other (lightweight)
  const flowEdges: Edge[] = useMemo(() => {
    const edges: Edge[] = [];
    for (let i = 0; i < memoryNodes.length - 1; i++) {
      edges.push({
        id: `e-${i}`,
        source: memoryNodes[i].id,
        target: memoryNodes[i + 1].id,
        style: { stroke: '#e5e7eb', strokeWidth: 1 },
        animated: false,
      });
    }
    return edges;
  }, [memoryNodes]);

  const [nodes, , onNodesChange] = useNodesState(flowNodes);
  const [edges, , onEdgesChange] = useEdgesState(flowEdges);

  const selectedNode = memoryNodes.find((n) => n.id === selectedMemoryNodeId) ?? null;

  const onPaneClick = useCallback(() => selectMemoryNode(null), [selectMemoryNode]);

  if (isLoading) {
    return <Skeleton className="h-[500px] w-full rounded-lg" />;
  }

  if (memoryNodes.length === 0) {
    return (
      <Card>
        <CardContent className="py-16 text-center text-muted-foreground text-sm">
          暂无记忆节点
        </CardContent>
      </Card>
    );
  }

  // Legend
  const categoryLegend: { cat: MutationCategory; label: string }[] = [
    { cat: 'repair', label: '修复' },
    { cat: 'optimize', label: '优化' },
    { cat: 'innovate', label: '创新' },
  ];

  return (
    <div className="flex gap-4 h-[520px]">
      {/* Graph */}
      <div className="flex-1 border rounded-lg overflow-hidden relative">
        {/* Legend overlay */}
        <div className="absolute top-3 left-3 z-10 flex gap-2">
          {categoryLegend.map(({ cat, label }) => (
            <span
              key={cat}
              className="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full bg-background/80 backdrop-blur border"
            >
              <span
                className="w-2.5 h-2.5 rounded-full"
                style={{ backgroundColor: CATEGORY_BG[cat] }}
              />
              {label}
            </span>
          ))}
        </div>

        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          nodeTypes={nodeTypes}
          onPaneClick={onPaneClick}
          fitView
          fitViewOptions={{ padding: 0.3 }}
          minZoom={0.3}
          maxZoom={2}
          attributionPosition="bottom-right"
        >
          <Controls showInteractive={false} />
          <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
        </ReactFlow>
      </div>

      {/* Detail panel */}
      <Card className="w-64 shrink-0 overflow-auto">
        <CardHeader className="pb-2 pt-4 px-4">
          <CardTitle className="text-sm">节点详情</CardTitle>
        </CardHeader>
        <CardContent className="px-4 pb-4">
          <DetailPanel node={selectedNode} />
        </CardContent>
      </Card>
    </div>
  );
};

export default MemoryGraphView;
