import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Button } from '../../../components/ui/button';
import { Card } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { RefreshCcw, Save, Play, Square, Upload, Download, Plus, GitBranch, Network, Settings, HelpCircle, CheckCircle2, ChevronDown, ChevronRight, History } from 'lucide-react';
import ReactFlow, { Background, BackgroundVariant, Controls, MiniMap, addEdge, useEdgesState, useNodesState } from 'reactflow';
import type { Connection, Edge, Node, ReactFlowInstance } from 'reactflow';
import 'reactflow/dist/style.css';
import { fetchNodeCatalog } from './nodeCatalog';
import type { NodeCatalogItem } from './nodeCatalog';
import WorkflowNode from './WorkflowNode';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

const nodeTypes = { default: WorkflowNode } as const;

export default function WorkflowEditorPage() {
  const [name, setName] = useState('新工作流');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [catalog, setCatalog] = useState<NodeCatalogItem[]>([]);
  const [triggers, setTriggers] = useState<{ manual: boolean; cron?: string; webhook?: string; git?: string }>({ manual: true });
  const [historyOpen, setHistoryOpen] = useState(false);

  useEffect(() => { fetchNodeCatalog().then(setCatalog); }, []);

  const grouped = useMemo(() => {
    const g: Record<string, NodeCatalogItem[]> = {};
    for (const it of catalog) {
      g[it.category] = g[it.category] || [];
      g[it.category].push(it);
    }
    return g;
  }, [catalog]);

  const initialNodes = useMemo<Node[]>(() => ([
    { id: 'start', position: { x: 150, y: 80 }, data: { label: 'Start' }, type: 'input' },
  ]), []);
  const [nodes, setNodes, onNodesChange] = useNodesState(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [guideOpen, setGuideOpen] = useState(true);
  const reactFlowWrapper = useRef<HTMLDivElement>(null);
  const rfInstance = useRef<ReactFlowInstance | null>(null);

  const onConnect = useCallback((connection: Connection) => setEdges((eds) => addEdge({ ...connection, animated: true }, eds)), [setEdges]);

  const addNodeAt = (type: string, label: string, x: number, y: number) => {
    const id = `${type}-${Date.now().toString(36).slice(4)}`;
    const newNode: Node = {
      id,
      position: { x, y },
      data: { label, type, config: { retry: { max: 3, backoff: 'exponential' }, timeoutSec: 1800, concurrency: 1, agent: { auto: true, mode: type === 'r2r.research' ? 'research' : 'rag', streaming: true, model: 'auto', temperature: 0.2, maxTokens: 'auto', xmlTools: false, tools: 'auto', collection: 'default', searchMode: 'advanced', k: 5, hybrid: true } } },
      type: 'default',
    };
    setNodes((ns) => ns.concat(newNode));
  };

  const onDrop = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    if (!reactFlowWrapper.current || !rfInstance.current) return;
    const bounds = reactFlowWrapper.current.getBoundingClientRect();
    const type = event.dataTransfer.getData('application/wf-type');
    const label = event.dataTransfer.getData('application/wf-label') || type;
    const position = rfInstance.current.project({ x: event.clientX - bounds.left, y: event.clientY - bounds.top });
    addNodeAt(type, label, position.x, position.y);
  }, []);

  const onDragOver = useCallback((event: React.DragEvent) => { event.preventDefault(); event.dataTransfer.dropEffect = 'move'; }, []);
  const onInit = (inst: ReactFlowInstance) => { rfInstance.current = inst; };
  const onNodeClick = useCallback((_: any, node: Node) => setSelectedNode(node), []);
  const onKeyDown = useCallback((e: React.KeyboardEvent<HTMLDivElement>) => {
    if ((e.key === 'Delete' || e.key === 'Backspace') && selectedNode) {
      setNodes((ns) => ns.filter((n) => n.id !== selectedNode.id));
      setEdges((es) => es.filter((e) => e.source !== selectedNode.id && e.target !== selectedNode.id));
      setSelectedNode(null);
    }
  }, [selectedNode, setEdges, setNodes]);

  const exportDsl = () => {
    const dsl = { version: 1, name, triggers, nodes: nodes.map((n) => ({ id: n.id, type: (n.data as any)?.type || n.type, label: (n.data as any)?.label, x: n.position.x, y: n.position.y, config: (n.data as any)?.config })), edges: edges.map((e) => ({ from: e.source, to: e.target })) };
    const blob = new Blob([JSON.stringify(dsl, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a'); a.href = url; a.download = `${name || 'workflow'}.json`; a.click(); URL.revokeObjectURL(url);
  };

  const patchSelectedNode = (updater: (cfg: any) => any) => {
    if (!selectedNode) return;
    setNodes((ns) => ns.map((n) => { if (n.id !== selectedNode.id) return n; const data: any = { ...(n.data as any) }; data.config = updater({ ...(data.config || {}) }); return { ...n, data } as Node; }));
  };

  const nodeType = (selectedNode?.data as any)?.type as string | undefined;
  const nodeConfig = ((selectedNode?.data as any)?.config) || {};

  const hasIngest = nodes.some((n) => (n.data as any)?.type === 'r2r.ingest');
  const hasIndex = nodes.some((n) => (n.data as any)?.type === 'r2r.index');
  const hasGraph = nodes.some((n) => (n.data as any)?.type === 'r2r.graph.build');
  const hasAgent = nodes.some((n) => ['r2r.rag','r2r.research'].includes((n.data as any)?.type));
  const hasEdges = edges.length > 0;
  const finished = [hasIngest || hasIndex || hasGraph || hasAgent, hasEdges, hasAgent].filter(Boolean).length;

  const schemaFor = (type?: string) => catalog.find((c) => c.type === type)?.configSchema;
  const renderSchemaForm = (schema: Record<string, any> | undefined, path: string[], cfg: any, onChange: (next: any) => void) => {
    if (!schema) return null;
    const entries = Object.entries(schema);
    if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
      <div className="space-y-2">
        {entries.map(([key, def]) => {
          const fullKey = [...path, key];
          const val = fullKey.reduce((acc, k) => (acc?.[k]), cfg);
          const setVal = (v: any) => { const draft = { ...cfg }; let cur: any = draft; for (let i=0;i<path.length;i++) { const k = path[i]; cur[k] = cur[k] ?? {}; cur = cur[k]; } cur[key] = v; onChange(draft); };
          if (def.type === 'number') return (<div key={key}>{def.title||key}：<Input type="number" defaultValue={val ?? def.default ?? 0} onBlur={(e)=>setVal(Number(e.target.value||0))}/></div>);
          if (def.type === 'boolean') return (<div key={key} className="text-xs"><label className="inline-flex items-center gap-2"><input type="checkbox" defaultChecked={val ?? def.default ?? false} onChange={(e)=>setVal(e.target.checked)} />{def.title||key}</label></div>);
          if (def.type === 'string' && Array.isArray(def.enum)) return (<div key={key}>{def.title||key}：<select defaultValue={val ?? def.default ?? def.enum[0]} className="border rounded px-2 py-1 text-sm w-full" onChange={(e)=>setVal(e.target.value)}>{def.enum.map((opt: any)=> <option key={opt} value={opt}>{opt}</option>)}</select></div>);
          return (<div key={key}>{def.title||key}：<Input defaultValue={val ?? def.default ?? ''} onBlur={(e)=>setVal(e.target.value)}/></div>);
        })}
      </div>
    );
  };

  return (
    <div className="p-4 space-y-3 h-full flex flex-col bg-gradient-to-br from-gray-950 via-gray-900 to-gray-950" onKeyDown={onKeyDown} tabIndex={0}>
      {/* 顶部工具栏：毛玻璃 + 黏顶（暗色主题） */}
      <div className="sticky top-0 z-20 backdrop-blur supports-[backdrop-filter]:bg-gray-900/80 bg-gray-900/90 rounded-xl border border-gray-800 shadow-sm px-3 py-2 flex items-center gap-2">
        <Input value={name} onChange={(e) => setName(e.target.value)} className="w-64 bg-gray-800 border-gray-700 text-gray-100" />
        <div className="inline-flex gap-2">
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800"><Save className="w-4 h-4 mr-1"/>保存</Button>
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800"><RefreshCcw className="w-4 h-4 mr-1"/>校验</Button>
          <Button className="shadow-sm bg-blue-600 hover:bg-blue-700"><Play className="w-4 h-4 mr-1"/>运行</Button>
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800"><Square className="w-4 h-4 mr-1"/>停止</Button>
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800" onClick={()=>setHistoryOpen(true)}><History className="w-4 h-4 mr-1"/>历史</Button>
        </div>
        <div className="ml-auto inline-flex gap-2">
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800" onClick={() => addNodeAt('r2r.rag','R2R · RAG 检索', 380, 160)}>快速添加RAG</Button>
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800" onClick={exportDsl}><Download className="w-4 h-4 mr-1"/>导出DSL</Button>
          <Button variant="outline" className="shadow-sm border-gray-700 text-gray-300 hover:bg-gray-800"><Upload className="w-4 h-4 mr-1"/>发布</Button>
        </div>
      </div>

      {/* 触发器卡片：暗色背景 */}
      <Card className="px-4 py-3 text-xs text-gray-300 rounded-xl border border-gray-800 shadow-sm bg-gray-900/80">
        <div className="flex items-center gap-3">
          <span className="font-medium text-gray-200">触发器</span>
          <label className="inline-flex items-center gap-1 text-gray-400"><input type="checkbox" checked={triggers.manual} onChange={(e)=>setTriggers({...triggers, manual: e.target.checked})}/>手动</label>
          <span className="text-gray-500">Cron</span>
          <Input className="w-40 bg-gray-800 border-gray-700 text-gray-200" placeholder="0 2 * * *" defaultValue={triggers.cron} onBlur={(e)=>setTriggers({...triggers, cron: e.target.value||undefined})}/>
          <span className="text-gray-500">Webhook</span>
          <Input className="w-56 bg-gray-800 border-gray-700 text-gray-200" placeholder="/api/hooks/xxx" defaultValue={triggers.webhook} onBlur={(e)=>setTriggers({...triggers, webhook: e.target.value||undefined})}/>
          <span className="text-gray-500">Git</span>
          <Input className="w-40 bg-gray-800 border-gray-700 text-gray-200" placeholder="repo:branch|event" defaultValue={triggers.git} onBlur={(e)=>setTriggers({...triggers, git: e.target.value||undefined})}/>
        </div>
      </Card>

      {/* 流程指引：进度条 + 暗色背景 */}
      <Card className="px-4 py-3 rounded-xl border border-gray-800 shadow-sm bg-gradient-to-br from-gray-900 to-gray-800">
        <div className="flex items-center gap-3 text-xs text-gray-400 select-none">
          <Button variant="outline" size="sm" onClick={() => setGuideOpen(!guideOpen)} className="border-gray-700 text-gray-300 hover:bg-gray-800">{guideOpen ? <ChevronDown className="w-4 h-4"/> : <ChevronRight className="w-4 h-4"/>}</Button>
          <HelpCircle className="w-4 h-4 text-gray-500"/>
          <span className="font-medium text-gray-300">制作流程指引</span>
          <div className="w-40 h-1.5 rounded bg-gray-800 overflow-hidden">
            <div className="h-full bg-blue-500 transition-all" style={{ width: `${(finished/5)*100}%` }} />
          </div>
          <span className="text-gray-500">完成度 {finished}/5</span>
        </div>
        {guideOpen && (
          <div className="flex items-center gap-4 mt-2 text-xs text-gray-400">
            {["添加节点","连接节点","配置代理","校验","运行"].map((t,i)=> (
              <div key={i} className="inline-flex items-center gap-1 whitespace-nowrap">
                <CheckCircle2 className={`w-4 h-4 ${i<finished ? 'text-green-400' : 'text-gray-600'}`}/><span>{t}</span>
              </div>
            ))}
          </div>
        )}
      </Card>

      {/* 三列布局 */}
      <div className="grid grid-cols-12 gap-4 flex-1 min-h-[560px]">
        {/* 左：节点库（暗色主题） */}
        <Card className="col-span-2 p-3 space-y-4 overflow-auto rounded-xl border border-gray-800 shadow-sm bg-gray-900/80">
          {Object.entries(grouped).map(([cat, items]) => (
            <div key={cat} className="space-y-2">
              <div className="text-[11px] uppercase tracking-wide text-gray-500">{cat}</div>
              {items.map((it) => (
                <div key={it.type} draggable onDragStart={(e)=>{ e.dataTransfer.setData('application/wf-type', it.type); e.dataTransfer.setData('application/wf-label', it.name); }} onClick={() => addNodeAt(it.type, it.name, 260 + Math.random()*220, 120 + Math.random()*180)} className="border border-gray-700 rounded-lg px-3 py-2 text-sm flex items-center gap-2 hover:bg-gray-800 cursor-pointer transition ring-0 hover:ring-1 hover:ring-blue-500/30 text-gray-300">
                  <Plus className="w-4 h-4 text-blue-400"/><span className="text-gray-300">{it.name}</span>
                </div>
              ))}
            </div>
          ))}
        </Card>

        {/* 中：画布（暗色主题） */}
        <div ref={reactFlowWrapper} className="col-span-7 rounded-xl overflow-hidden border border-gray-800 shadow-sm bg-gradient-to-b from-gray-900 to-gray-800">
          <ReactFlow nodes={nodes.map(n => ({...n, data: { ...(n.data as any), onChange: (patch: any) => {
            setNodes((ns)=> ns.map(x => x.id===n.id ? { ...x, data: { ...(x.data as any), ...(patch.label ? { label: patch.label } : {}), ...(patch.config ? { config: patch.config } : {}) } } : x));
          } }}))} edges={edges} onNodesChange={onNodesChange} onEdgesChange={onEdgesChange} onConnect={onConnect} onNodeClick={onNodeClick} onInit={onInit} onDrop={onDrop} onDragOver={onDragOver} fitView nodeTypes={nodeTypes}>
            <Background variant={BackgroundVariant.Dots} gap={16} size={1} color="#374151" />
            <MiniMap pannable zoomable className="!bg-gray-900/90 !rounded-md shadow border-gray-800" />
            <Controls className="shadow-sm" />
          </ReactFlow>
        </div>

        {/* 右：属性（暗色主题） */}
        <Card className="col-span-3 p-3 space-y-4 overflow-auto rounded-xl border border-gray-800 shadow-sm bg-gray-900/80">
          <div className="text-[11px] uppercase tracking-wide text-gray-500">属性</div>
          {!selectedNode ? (
            <div className="text-sm text-gray-500">选择一个节点查看配置</div>
          ) : (
            <div className="space-y-4 text-sm">
              <div className="space-y-2">
                <div className="font-medium text-gray-300">基础</div>
                <Input defaultValue={(selectedNode.data as any)?.label} onBlur={(e) => { const v = e.target.value; setNodes((ns) => ns.map((n) => n.id === selectedNode.id ? { ...n, data: { ...(n.data as any), label: v } } : n)); }} className="bg-gray-800 border-gray-700 text-gray-200" />
                <div className="flex items-center gap-2 text-xs text-gray-500"><GitBranch className="w-3 h-3"/>依赖 <Network className="w-3 h-3"/>并发 <Settings className="w-3 h-3"/>重试/超时</div>
              </div>
              <div className="space-y-2">
                <div className="font-medium text-gray-300">执行</div>
                <div className="grid grid-cols-3 gap-2">
                  <Input type="number" className="bg-gray-800 border-gray-700 text-gray-200" defaultValue={nodeConfig.retry?.max ?? 3} onBlur={(e) => patchSelectedNode((cfg) => ({ ...cfg, retry: { ...(cfg.retry||{}), max: Number(e.target.value||0) } }))} />
                  <Input type="number" className="bg-gray-800 border-gray-700 text-gray-200" defaultValue={nodeConfig.timeoutSec ?? 1800} onBlur={(e) => patchSelectedNode((cfg) => ({ ...cfg, timeoutSec: Number(e.target.value||0) }))} />
                  <Input type="number" className="bg-gray-800 border-gray-700 text-gray-200" defaultValue={nodeConfig.concurrency ?? 1} onBlur={(e) => patchSelectedNode((cfg) => ({ ...cfg, concurrency: Number(e.target.value||0) }))} />
                </div>
              </div>
              {schemaFor(nodeType) && (
                <div className="space-y-2">
                  <div className="font-medium text-gray-300">配置</div>
                  {renderSchemaForm(schemaFor(nodeType), [], nodeConfig, (next)=>patchSelectedNode(()=>next))}
                </div>
              )}
            </div>
          )}
        </Card>
      </div>

      {/* 运行台（暗色主题） */}
      <Card className="p-4 text-xs rounded-xl border border-gray-800 shadow-sm bg-gray-900/80">
        <div className="flex items-center gap-3 text-gray-300"><span className="font-medium">运行台</span><span className="text-gray-500">当前无运行。发布后可在此查看事件、日志与指标。</span></div>
      </Card>

      {/* 历史抽屉：暗色主题 */}
      {historyOpen && (
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-end">
          <div className="bg-gray-900 w-[440px] h-full p-4 overflow-auto shadow-2xl border-l border-gray-800">
            <div className="flex items-center justify-between">
              <div className="font-medium text-gray-200">运行历史（示例）</div>
              <Button variant="outline" size="sm" onClick={()=>setHistoryOpen(false)} className="border-gray-700 text-gray-300 hover:bg-gray-800">关闭</Button>
            </div>
            <div className="mt-3 space-y-3 text-xs">
              {[1,2,3].map((i)=> (
                <div key={i} className="border border-gray-800 rounded-lg p-3 bg-gray-800/60">
                  <div className="flex items-center justify-between">
                    <div className="text-gray-400">runId: run_{i}</div>
                    <div className={`px-2 py-0.5 rounded-full text-[11px] ${i===2? 'bg-rose-500/20 text-rose-400' : 'bg-green-500/20 text-green-400'}`}>{i===2? 'failed' : 'success'}</div>
                  </div>
                  <div className="mt-2 flex gap-2">
                    <Button variant="outline" size="sm" className="border-gray-700 text-gray-300 hover:bg-gray-800">查看日志</Button>
                    {i===2 && <Button size="sm" className="bg-blue-600 hover:bg-blue-700">重跑失败节点</Button>}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
