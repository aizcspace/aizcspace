export interface WorkflowNode {
  id: string;
  type: string;
  label: string;
  icon?: string;
  config?: Record<string, any>;
  metadata?: Record<string, any>;
}

export interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  label?: string;
  condition?: any;
  metadata?: Record<string, any>;
}

export interface WorkflowTestCase {
  id: string;
  name: string;
  description?: string;
  inputs: Record<string, any>;
  expected_outputs?: Record<string, any>;
  assertions?: any[];
  metadata?: Record<string, any>;
}

export interface WorkflowDsl {
  id?: string;
  code?: string;
  name?: string;
  version?: number;
  workbench?: string;
  backend?: string;
  description?: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
  test_cases?: WorkflowTestCase[];
  graph?: {
    nodes: any[];
    edges: any[];
  };
  metadata?: Record<string, any>;
}

export interface ReactFlowGraph {
  nodes: any[];
  edges: any[];
}

function defaultPositionForIndex(
  idx: number,
  _node: WorkflowNode,
  _dsl: WorkflowDsl
) {
  const baseX = 80;
  const baseY = 80;
  const gapX = 220;
  const gapY = 120;
  const col = idx;
  return {
    x: baseX + col * gapX,
    y: baseY + (idx % 3) * gapY,
  };
}

function stripKnownFields<T extends Record<string, any>>(
  obj: T | undefined,
  keys: string[]
): Record<string, any> {
  const src = obj || ({} as T);
  const copy: Record<string, any> = {};
  Object.keys(src).forEach((k) => {
    if (!keys.includes(k)) copy[k] = src[k];
  });
  return copy;
}

// DSL → ReactFlow graph
export function dslToGraph(dsl: WorkflowDsl): ReactFlowGraph {
  const nodes = (dsl.nodes || []).map((n, idx) => {
    const metaPos = (n.metadata as any)?.position;
    const position =
      metaPos && typeof metaPos.x === 'number' && typeof metaPos.y === 'number'
        ? metaPos
        : defaultPositionForIndex(idx, n, dsl);

    return {
      id: n.id,
      position,
      data: {
        id: n.id,
        label: n.label,
        icon: n.icon || 'task',
        type: n.type,
        config: n.config || {},
        ...(n.metadata || {}),
      },
      type: 'custom',
    };
  });

  const edges = (dsl.edges || []).map((e) => ({
    id: e.id,
    source: e.source,
    target: e.target,
    label: e.label,
    data: {
      condition: e.condition,
      ...(e.metadata || {}),
    },
  }));

  return { nodes, edges };
}

// ReactFlow graph → DSL（基于 baseDsl 合并）
export function graphToDsl(
  graph: ReactFlowGraph,
  baseDsl: WorkflowDsl | null = null
): WorkflowDsl {
  const base: WorkflowDsl = (baseDsl || { nodes: [], edges: [] }) as WorkflowDsl;

  const nodes: WorkflowNode[] = graph.nodes.map((n: any) => ({
    id: n.id,
    type: n.data?.type || n.data?.icon || 'task',
    label: n.data?.label || n.id,
    icon: n.data?.icon,
    config: n.data?.config || {},
    metadata: {
      position: n.position,
      ...stripKnownFields(n.data || {}, ['label', 'icon', 'type', 'config']),
    },
  }));

  const edges: WorkflowEdge[] = graph.edges.map((e: any) => ({
    id: e.id,
    source: e.source,
    target: e.target,
    label: e.label,
    condition: e.data?.condition,
    metadata: stripKnownFields(e.data || {}, ['condition']),
  }));

  return {
    ...base,
    nodes,
    edges,
    graph: {
      nodes: graph.nodes,
      edges: graph.edges,
    },
  };
}

