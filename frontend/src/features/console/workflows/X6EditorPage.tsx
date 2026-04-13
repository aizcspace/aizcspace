import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useEffect, useMemo, useRef, useState } from 'react';
import { Button } from '../../../components/ui/button';
import { Card } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { Save, RefreshCcw, Play, Square, Upload, Download, Sparkles, ArrowLeft, Search, PanelsTopLeft, Boxes, Plug, Wrench, ListTree, ChevronDown, ChevronUp, ZoomIn, ZoomOut, Maximize2, Move, MousePointer, Grid as GridIcon, Magnet, Copy, Clipboard as ClipboardIcon, Undo2, Redo2, Trash2, BringToFront, SendToBack, AlignHorizontalJustifyStart, AlignVerticalJustifyStart, Link2, Route, GitBranch } from 'lucide-react';
import { Graph, Shape } from '@antv/x6';
import { Keyboard } from '@antv/x6-plugin-keyboard';
import { Selection } from '@antv/x6-plugin-selection';
import { Snapline } from '@antv/x6-plugin-snapline';
import { History } from '@antv/x6-plugin-history';
import { Clipboard } from '@antv/x6-plugin-clipboard';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { DagreLayout } from '@antv/layout';
import { useLanguage } from '../../../context/LanguageContext';

// 简单模板库（演示）
const TEMPLATES: Record<string, any> = {
  new: {
    cells: [
      { shape: 'start-circle', x: 60, y: 80, label: '开始', id: 'start' },
      { shape: 'task-rect', x: 200, y: 70, label: 'R2R · 检索', id: 'r2r' },
      { shape: 'task-rect', x: 400, y: 70, label: 'OpenHands · 执行', id: 'oh' },
      { shape: 'end-circle', x: 620, y: 80, label: '结束', id: 'end' },
      { shape: 'edge', source: 'start', target: 'r2r' },
      { shape: 'edge', source: 'r2r', target: 'oh' },
      { shape: 'edge', source: 'oh', target: 'end' },
    ],
  },
  pub_daily: {
    cells: [
      { shape: 'start-circle', x: 60, y: 80, label: 'Cron', id: 'cron' },
      { shape: 'task-rect', x: 220, y: 60, label: '数据摄取', id: 'ingest' },
      { shape: 'task-rect', x: 420, y: 60, label: '变化检测', id: 'diff' },
      { shape: 'task-rect', x: 620, y: 60, label: '洞察生成', id: 'insight' },
      { shape: 'task-rect', x: 820, y: 60, label: '通知推送', id: 'notify' },
      { shape: 'end-circle', x: 1000, y: 80, label: '结束', id: 'end' },
      { shape: 'edge', source: 'cron', target: 'ingest' },
      { shape: 'edge', source: 'ingest', target: 'diff' },
      { shape: 'edge', source: 'diff', target: 'insight' },
      { shape: 'edge', source: 'insight', target: 'notify' },
      { shape: 'edge', source: 'notify', target: 'end' },
    ],
  },
};

// 深色主题渐变定义
const GRADIENT_COLORS = {
  start: '#10b981',
  task: '#3b82f6',
  end: '#ef4444',
};

export default function X6EditorPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['x6editors'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/x6editors');
      return response.data;
    }
  });

  const { id = 'new' } = useParams();
  const { isZh, setLanguage } = useLanguage();
  const navigation = useNavigationAdapter();
  const storageKey = useMemo(() => `wf_editor_${id}`, [id]);
  const containerRef = useRef<HTMLDivElement | null>(null);
  const graphRef = useRef<Graph | null>(null);
  const initOnceRef = useRef<boolean>(false);
  const toolbarRef = useRef<HTMLDivElement | null>(null);
  const [name, setName] = useState(isZh ? '未命名工作流' : 'Untitled Workflow');
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null);
  const [selectedName, setSelectedName] = useState('');
  const [introLoading, setIntroLoading] = useState(true);
  const [progress, setProgress] = useState<number>(8);
  const [gridHeight, setGridHeight] = useState<number>(typeof window !== 'undefined' ? window.innerHeight : 800);
  const [leftTab, setLeftTab] = useState<'r2r'|'api'|'mcp'|'control'|'common'>('r2r');
  const [propTab, setPropTab] = useState<'basic'|'executor'|'advanced'|'help'>('basic');
  const [consoleOpen, setConsoleOpen] = useState<boolean>(false);
  const [panMode, setPanMode] = useState<boolean>(true);
  const [gridVisible, setGridVisible] = useState<boolean>(true);
  const [snapEnabled, setSnapEnabled] = useState<boolean>(true);
  const [awaitConnect, setAwaitConnect] = useState<boolean>(false);
  const [routerManhattan, setRouterManhattan] = useState<boolean>(true);
  const [connectorRounded, setConnectorRounded] = useState<boolean>(true);
  const [zoom, setZoom] = useState<number>(1);
  const [stats, setStats] = useState<{nodes:number; edges:number}>({ nodes: 0, edges: 0 });

  // 初始化图（在引导加载结束后进行，确保容器尺寸已稳定），并加一次性保护
  useEffect(() => {
    if (introLoading) return;
    const container = containerRef.current; if (!container) return;
    if (initOnceRef.current) return;

    const graph = new Graph({
      container,
      autoResize: true,
      grid: {
        size: 10,
        visible: true,
        type: 'mesh',
        args: {
          color: 'rgba(148, 163, 184, 0.15)',
          thickness: 1
        }
      },
      panning: { enabled: true, eventTypes: ['leftMouseDown', 'mouseWheel'] },
      mousewheel: { enabled: true, modifiers: ['ctrl', 'meta'] },
      connecting: {
        allowBlank: false,
        allowLoop: false,
        highlight: true,
        snap: true,
        connector: 'rounded',
        router: 'manhattan',
        anchor: 'center',
        connectionPoint: 'anchor'
      },
      background: {
        color: 'transparent'
      },
    });

    graph.use(new Selection({ enabled: true, multiple: true, rubberband: true, showNodeSelectionBox: true }));
    graph.use(new Keyboard());
    graph.use(new History());
    graph.use(new Clipboard());
    graph.use(new Snapline({ enabled: true }));

    // 定义节点样式 - 深色主题渐变
    Shape.Rect.define({
      shape: 'task-rect',
      width: 180,
      height: 50,
      attrs: {
        body: {
          rx: 12,
          ry: 12,
          fill: {
            type: 'linearGradient',
            stops: [
              { offset: '0%', color: 'rgba(30, 58, 138, 0.4)' },
              { offset: '100%', color: 'rgba(37, 99, 235, 0.2)' }
            ]
          },
          stroke: 'rgba(59, 130, 246, 0.4)',
          strokeWidth: 1,
          filter: {
            name: 'dropShadow',
            args: { dx: 0, dy: 4, blur: 10, color: 'rgba(0, 0, 0, 0.4)' }
          }
        },
        label: {
          fontSize: 13,
          fill: '#f1f5f9',
          fontWeight: 500
        }
      }
    });

    Shape.Circle.define({
      shape: 'start-circle',
      width: 50,
      height: 50,
      attrs: {
        body: {
          fill: {
            type: 'linearGradient',
            stops: [
              { offset: '0%', color: 'rgba(6, 78, 59, 0.5)' },
              { offset: '100%', color: 'rgba(5, 150, 105, 0.3)' }
            ]
          },
          stroke: 'rgba(16, 185, 129, 0.5)',
          strokeWidth: 2,
          filter: {
            name: 'dropShadow',
            args: { dx: 0, dy: 4, blur: 10, color: 'rgba(16, 185, 129, 0.3)' }
          }
        },
        label: {
          fontSize: 12,
          fill: '#f1f5f9',
          fontWeight: 500
        }
      }
    });

    Shape.Circle.define({
      shape: 'end-circle',
      width: 50,
      height: 50,
      attrs: {
        body: {
          fill: {
            type: 'linearGradient',
            stops: [
              { offset: '0%', color: 'rgba(153, 27, 27, 0.5)' },
              { offset: '100%', color: 'rgba(220, 38, 38, 0.3)' }
            ]
          },
          stroke: 'rgba(239, 68, 68, 0.5)',
          strokeWidth: 2,
          filter: {
            name: 'dropShadow',
            args: { dx: 0, dy: 4, blur: 10, color: 'rgba(239, 68, 68, 0.3)' }
          }
        },
        label: {
          fontSize: 12,
          fill: '#f1f5f9',
          fontWeight: 500
        }
      }
    });

    // 选择事件 → 属性面板
    graph.on('node:selected', ({ node }) => {
      setSelectedNodeId(node.id);
      const text = (node as any).attr?.('label/text') || (node as any).getAttrs?.()?.label?.text || '';
      setSelectedName(String(text));
    });
    graph.on('blank:click', () => {
      setSelectedNodeId(null);
      setSelectedName('');
    });

    // 缩放与统计事件（状态栏）
    const updateStats = () => setStats({ nodes: graph.getNodes().length, edges: graph.getEdges().length });
    updateStats();
    graph.on('scale', () => { try { setZoom(graph.scale().sx || 1); } catch {} });
    graph.on('node:added', updateStats);
    graph.on('node:removed', updateStats);
    graph.on('edge:added', updateStats);
    graph.on('edge:removed', updateStats);

    // 支持"连接模式"：选中源节点后点击目标节点自动连线
    graph.on('node:click', ({ node }) => {
      if (awaitConnect && selectedNodeId && node.id !== selectedNodeId) {
        graph.addEdge({ shape: 'edge', source: selectedNodeId, target: node.id });
        setAwaitConnect(false);
      }
    });

    graphRef.current = graph;
    initOnceRef.current = true;
    setProgress((p)=> Math.max(p, 55));

    // 初次创建后立即根据实际尺寸调整一次，避免 0 尺寸问题
    const resizeToContainer = () => {
      const rect = container.getBoundingClientRect();
      if (rect.width > 0 && rect.height > 0) {
        graph.resize(rect.width, rect.height);
      }
    };
    resizeToContainer();

    // 窗口尺寸变化时自适应
    const onWindowResize = () => resizeToContainer();
    window.addEventListener('resize', onWindowResize);
    return () => window.removeEventListener('resize', onWindowResize);
  }, [introLoading]);

  // 初次进入：显示引导加载动画
  useEffect(() => {
    const ticker = setInterval(() => {
      setProgress((p) => (p < 90 ? p + Math.max(1, Math.floor((90 - p) / 8)) : p));
    }, 120);

    const timer = setTimeout(() => {
      setIntroLoading(false);
    }, 400);
    return () => { clearInterval(ticker); clearTimeout(timer); };
  }, []);

  // 根据 id 加载模板或本地缓存
  useEffect(() => {
    const graph = graphRef.current; if (!graph) return;
    const cached = localStorage.getItem(storageKey);
    if (cached) {
      try {
        graph.fromJSON(JSON.parse(cached));
        setProgress(100);
        return;
      } catch (_) {}
    }
    const tpl = TEMPLATES[id] || TEMPLATES.new;
    graph.clearCells();
    const nodes: any[] = [];
    const edges: any[] = [];
    (tpl.cells || []).forEach((c: any) => {
      if (c.shape === 'edge') edges.push(c); else nodes.push(c);
    });
    nodes.forEach(n => graph.addNode(n));
    edges.forEach(e => graph.addEdge(e));
    setProgress(100);
  }, [id, storageKey, introLoading]);

  // 偏好加载
  useEffect(() => {
    try {
      const p = JSON.parse(localStorage.getItem('x6_prefs') || '{}');
      if (p.leftTab) setLeftTab(p.leftTab);
      if (p.propTab) setPropTab(p.propTab);
      if (typeof p.consoleOpen === 'boolean') setConsoleOpen(p.consoleOpen);
      if (typeof p.panMode === 'boolean') setPanMode(p.panMode);
      if (typeof p.gridVisible === 'boolean') setGridVisible(p.gridVisible);
      if (typeof p.snapEnabled === 'boolean') setSnapEnabled(p.snapEnabled);
      if (typeof p.routerManhattan === 'boolean') setRouterManhattan(p.routerManhattan);
      if (typeof p.connectorRounded === 'boolean') setConnectorRounded(p.connectorRounded);
    } catch {}
  }, []);

  // 偏好持久化
  useEffect(() => {
    try {
      localStorage.setItem('x6_prefs', JSON.stringify({ leftTab, propTab, consoleOpen, panMode, gridVisible, snapEnabled, routerManhattan, connectorRounded }));
    } catch {}
  }, [leftTab, propTab, consoleOpen, panMode, gridVisible, snapEnabled, routerManhattan, connectorRounded]);

  // 保存
  const handleSave = () => {
    const graph = graphRef.current; if (!graph) return;
    const json = graph.toJSON();
    localStorage.setItem(storageKey, JSON.stringify(json));
  };

  // 导出/导入
  const handleExport = () => {
    const graph = graphRef.current; if (!graph) return;
    const json = graph.toJSON();
    const blob = new Blob([JSON.stringify(json, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = `${name || (isZh ? '工作流' : 'workflow')}.json`; a.click(); URL.revokeObjectURL(url);
  };
  const handleImport = async (evt: React.ChangeEvent<HTMLInputElement>) => {
    const file = evt.target.files?.[0]; if (!file) return;
    const text = await file.text();
    const json = JSON.parse(text);
    graphRef.current?.fromJSON(json);
  };

  // 自动布局
  const handleAutoLayout = async () => {
    const graph = graphRef.current; if (!graph) return;
    const nodes = graph.getNodes();
    const edges = graph.getEdges();
    const layout = new DagreLayout({ rankdir: 'LR', nodesep: 40, ranksep: 60 } as any);
    const data = (layout as any).layout({
      nodes: nodes.map((n) => ({ id: n.id, width: n.size().width, height: n.size().height })),
      edges: edges.map((e) => ({ source: (e.getSourceCell() as any)?.id, target: (e.getTargetCell() as any)?.id })),
    });
    const pos = new Map<any, any>((data.nodes || []).map((n: any) => [n.id, n]));
    nodes.forEach((n) => {
      const p: any = pos.get(n.id) || {};
      if (typeof p.x === 'number' && typeof p.y === 'number') n.position(p.x, p.y);
    });
  };

  // 属性面板更新
  const handleUpdateNodeName = () => {
    const graph = graphRef.current; if (!graph || !selectedNodeId) return;
    const node = graph.getCellById(selectedNodeId);
    if (node && (node as any).setLabel) (node as any).setLabel(selectedName);
    else if (node) (node as any).attr?.('label/text', selectedName);
  };

  const handleDragStart = (e: React.DragEvent, shape: string, label: string) => {
    e.dataTransfer.setData('shape', shape);
    e.dataTransfer.setData('label', label);
  };

  // 根据工具栏实际高度动态计算
  useEffect(() => {
    const recalc = () => {
      const th = toolbarRef.current?.offsetHeight || 56;
      const h = Math.max(200, window.innerHeight - th);
      setGridHeight(h);
      const container = containerRef.current; const graph = graphRef.current;
      if (container && graph) {
        const rect = container.getBoundingClientRect();
        if (rect.width > 0 && h > 0) graph.resize(rect.width, h);
      }
    };
    recalc();
    window.addEventListener('resize', recalc);
    return () => window.removeEventListener('resize', recalc);
  }, []);

  return (
    <div className="relative h-screen overflow-hidden bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950">
      {/* 背景装饰 */}
      <div className="fixed inset-0 bg-[radial-gradient(ellipse_at_top,rgba(59,130,246,0.1),transparent_50%)] pointer-events-none" />

      {/* 顶部进度条 */}
      {progress < 100 && (
        <div className="absolute top-0 left-0 right-0 z-30">
          <div
            className="h-0.5 transition-all duration-300"
            style={{
              width: `${Math.min(progress, 100)}%`,
              background: 'linear-gradient(90deg, #3b82f6 0%, #8b5cf6 50%, #ec4899 100%)'
            }}
          />
        </div>
      )}

      {introLoading && (
        <div className="absolute inset-0 z-20 flex items-center justify-center bg-slate-950">
          <div className="flex flex-col items-center gap-4">
            <div
              className="h-12 w-12 animate-spin rounded-full border-2"
              style={{
                borderColor: 'rgba(59, 130, 246, 0.2)',
                borderTopColor: '#3b82f6',
                boxShadow: '0 0 20px rgba(59, 130, 246, 0.3)'
              }}
            />
            <div className="text-sm text-slate-400">{isZh ? '正在加载画布与模板...' : 'Loading canvas and templates...'}</div>
            <div className="text-xs text-slate-500 font-mono">{progress}%</div>
          </div>
        </div>
      )}

      {/* 工具栏 */}
      <div
        ref={toolbarRef}
        className="sticky top-0 z-10 border-b border-white/10 px-4 py-3 flex items-center gap-3"
        style={{
          background: 'rgba(15, 23, 42, 0.8)',
          backdropFilter: 'blur(20px)'
        }}
      >
        <Button
          variant="ghost"
          onClick={()=>navigation.replace('/console/workflows')}
          className="text-slate-300 hover:text-white hover:bg-white/10"
        >
          <ArrowLeft className="w-4 h-4 mr-2"/>
          {isZh ? '返回' : 'Back'}
        </Button>

        <Input
          className="w-64 bg-slate-800/50 border-white/10 text-white placeholder:text-slate-500 focus:border-blue-500/50"
          value={name}
          onChange={(e)=>setName(e.target.value)}
          placeholder={isZh ? '工作流名称' : 'Workflow name'}
        />

        <Button
          size="sm"
          variant="outline"
          onClick={()=>setLanguage(isZh?'en':'zh')}
          className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
        >
          {isZh?'中文/EN':'EN/中文'}
        </Button>

        {/* 分组：画布/校验 */}
        <div className="hidden md:inline-flex items-center gap-2 pl-3 border-l border-white/10">
          <Button
            size="sm"
            variant="outline"
            onClick={handleAutoLayout}
            className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
          >
            <Sparkles className="w-4 h-4 mr-2"/>
            {isZh ? '自动布局' : 'Layout'}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
          >
            <RefreshCcw className="w-4 h-4 mr-2"/>
            {isZh ? '校验' : 'Validate'}
          </Button>
        </div>

        {/* 分组：运行 */}
        <div className="hidden md:inline-flex items-center gap-2 pl-3 border-l border-white/10">
          <Button
            size="sm"
            className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white border-0"
          >
            <Play className="w-4 h-4 mr-2"/>
            {isZh ? '运行' : 'Run'}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
          >
            <Square className="w-4 h-4 mr-2"/>
            {isZh ? '停止' : 'Stop'}
          </Button>
        </div>

        {/* 分组：连接与边样式 */}
        <div className="hidden md:inline-flex items-center gap-2 pl-3 border-l border-white/10">
          <Button
            size="sm"
            variant={awaitConnect?'default':'outline'}
            onClick={()=>setAwaitConnect(v=>!v)}
            className={awaitConnect
              ? 'bg-gradient-to-r from-emerald-500 to-teal-500 text-white border-0'
              : 'border-white/10 text-slate-300 hover:bg-white/10 hover:text-white'
            }
          >
            <Link2 className="w-4 h-4 mr-2"/>
            {isZh?'连接':'Connect'}
          </Button>
          <Button
            size="sm"
            variant={routerManhattan?'default':'outline'}
            onClick={()=>{ const g=graphRef.current; if(!g) return; const edges=g.getEdges(); edges.forEach(e=>e.setRouter(routerManhattan? 'normal':'manhattan' as any)); setRouterManhattan(v=>!v); }}
            className={routerManhattan
              ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-0'
              : 'border-white/10 text-slate-300 hover:bg-white/10 hover:text-white'
            }
          >
            <Route className="w-4 h-4 mr-2"/>
            {isZh?'路由':'Router'}
          </Button>
          <Button
            size="sm"
            variant={connectorRounded?'default':'outline'}
            onClick={()=>{ const g=graphRef.current; if(!g) return; const edges=g.getEdges(); edges.forEach(e=>e.setConnector(connectorRounded? 'normal':'rounded' as any)); setConnectorRounded(v=>!v); }}
            className={connectorRounded
              ? 'bg-gradient-to-r from-violet-500 to-purple-500 text-white border-0'
              : 'border-white/10 text-slate-300 hover:bg-white/10 hover:text-white'
            }
          >
            <GitBranch className="w-4 h-4 mr-2"/>
            {isZh?'连接器':'Connector'}
          </Button>
        </div>

        {/* 分组：保存/导入导出 */}
        <div className="ml-auto inline-flex gap-2 items-center">
          <Button
            size="sm"
            onClick={handleSave}
            className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white border-0"
          >
            <Save className="w-4 h-4 mr-2"/>
            {isZh ? '保存' : 'Save'}
          </Button>
          <label className="inline-flex">
            <input type="file" accept="application/json" className="hidden" onChange={handleImport} />
            <Button
              asChild
              variant="outline"
              className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
            >
              <span><Upload className="w-4 h-4 mr-2"/>{isZh ? '导入DSL' : 'Import DSL'}</span>
            </Button>
          </label>
          <Button
            variant="outline"
            onClick={handleExport}
            className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
          >
            <Download className="w-4 h-4 mr-2"/>
            {isZh ? '导出DSL' : 'Export DSL'}
          </Button>
        </div>
      </div>

      <div className="grid grid-cols-12 gap-4 p-4" style={{ height: gridHeight }}>
        {/* 左：节点库 */}
        <Card
          className="col-span-2 p-0 overflow-hidden rounded-2xl border-white/10"
          style={{
            background: 'rgba(15, 23, 42, 0.6)',
            backdropFilter: 'blur(20px)'
          }}
        >
          <div
            className="p-3 border-b border-white/10 flex items-center gap-3"
            style={{ background: 'rgba(15, 23, 42, 0.8)' }}
          >
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center">
              <PanelsTopLeft className="w-4 h-4 text-white"/>
            </div>
            <div className="text-sm font-semibold text-white">{isZh ? '节点库' : 'Nodes'}</div>
          </div>

          <div className="px-3 py-3 border-b border-white/10 flex items-center gap-2 flex-wrap">
            <TabPill
              active={leftTab==='r2r'}
              onClick={()=>setLeftTab('r2r')}
              icon={Boxes}
              label="R2R"
              color="purple"
            />
            <TabPill
              active={leftTab==='api'}
              onClick={()=>setLeftTab('api')}
              icon={Plug}
              label={isZh?'API':'API'}
              color="blue"
            />
            <TabPill
              active={leftTab==='mcp'}
              onClick={()=>setLeftTab('mcp')}
              icon={Wrench}
              label="MCP"
              color="emerald"
            />
          </div>

          <div className="px-3 py-3 border-b border-white/10 flex items-center gap-2 flex-wrap">
            <TabPill
              active={leftTab==='control'}
              onClick={()=>setLeftTab('control')}
              label={isZh?'控制流':'Control'}
              color="slate"
            />
            <TabPill
              active={leftTab==='common'}
              onClick={()=>setLeftTab('common')}
              label={isZh?'通用':'Common'}
              color="slate"
            />
          </div>

          <div className="px-3 py-3">
            <div className="relative mb-3">
              <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-500"/>
              <Input
                className="pl-10 h-9 text-sm bg-slate-800/50 border-white/10 text-white placeholder:text-slate-500 focus:border-blue-500/50"
                placeholder={isZh?'搜索节点':'Search nodes'}
              />
            </div>

            <div className="space-y-2 text-sm max-h-[calc(100vh-320px)] overflow-auto scrollbar-invisible">
              {leftTab==='r2r' && (
                <>
                  <NodeItem
                    icon={Boxes}
                    color="purple"
                    label={`R2R · ${isZh?'摄取':'Ingest'}`}
                    onDragStart={(e)=>handleDragStart(e, 'task-rect', isZh ? 'R2R · 摄取' : 'R2R Ingest')}
                  />
                  <NodeItem
                    icon={Boxes}
                    color="purple"
                    label={`R2R · ${isZh?'索引':'Index'}`}
                    onDragStart={(e)=>handleDragStart(e, 'task-rect', isZh ? 'R2R · 索引' : 'R2R Index')}
                  />
                </>
              )}
              {leftTab==='api' && (
                <>
                  <NodeItem icon={Plug} color="blue" label="external.api · http.request" />
                  <NodeItem icon={Plug} color="blue" label="external.api · slack.chat.post" />
                </>
              )}
              {leftTab==='mcp' && (
                <>
                  <NodeItem icon={Wrench} color="emerald" label="mcp.tool · browser.open" />
                  <NodeItem icon={Wrench} color="emerald" label="mcp.tool · repo.clone" />
                </>
              )}
              {leftTab==='control' && (
                <>
                  <NodeItem
                    icon={GitBranch}
                    color="amber"
                    label="If"
                    onDragStart={(e)=>handleDragStart(e, 'task-rect', 'If')}
                  />
                  <NodeItem
                    icon={Boxes}
                    color="amber"
                    label="Parallel"
                    onDragStart={(e)=>handleDragStart(e, 'task-rect', 'Parallel')}
                  />
                </>
              )}
              {leftTab==='common' && (
                <>
                  <NodeItem
                    icon={Play}
                    color="emerald"
                    label={isZh ? '开始' : 'Start'}
                    onDragStart={(e)=>handleDragStart(e, 'start-circle', isZh ? '开始' : 'Start')}
                  />
                  <NodeItem
                    icon={Square}
                    color="red"
                    label={isZh ? '结束' : 'End'}
                    onDragStart={(e)=>handleDragStart(e, 'end-circle', isZh ? '结束' : 'End')}
                  />
                </>
              )}
            </div>
          </div>
        </Card>

        {/* 中：X6 画布 */}
        <Card
          className="col-span-8 p-0 overflow-hidden rounded-2xl h-full relative border-white/10"
          style={{
            background: 'rgba(15, 23, 42, 0.3)',
            backdropFilter: 'blur(10px)'
          }}
        >
          {/* SVG 渐变定义 */}
          <svg width="0" height="0" className="absolute">
            <defs>
              <linearGradient id="edge-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
                <stop offset="0%" stopColor="#3b82f6" />
                <stop offset="50%" stopColor="#8b5cf6" />
                <stop offset="100%" stopColor="#ec4899" />
              </linearGradient>
              <linearGradient id="edge-gradient-selected" x1="0%" y1="0%" x2="100%" y2="0%">
                <stop offset="0%" stopColor="#60a5fa" />
                <stop offset="50%" stopColor="#a78bfa" />
                <stop offset="100%" stopColor="#f472b6" />
              </linearGradient>
            </defs>
          </svg>

          <div
            ref={containerRef}
            className="w-full h-full"
            style={{
              background: 'linear-gradient(135deg, #0f172a 0%, #1e293b 50%, #0f172a 100%)'
            }}
            onDragOver={(e)=>e.preventDefault()}
            onDrop={(e)=>{
              const shape = e.dataTransfer.getData('shape');
              const label = e.dataTransfer.getData('label');
              const rect = (e.currentTarget as HTMLDivElement).getBoundingClientRect();
              const x = e.clientX - rect.left;
              const y = e.clientY - rect.top;
              if (graphRef.current && shape) {
                graphRef.current.addNode({ shape, x, y, label: label || '' });
              }
            }}
          />

          {/* 画布工具条 */}
          <div
            className="absolute top-4 left-4 z-10 rounded-xl px-3 py-2 flex items-center gap-1 border border-white/10"
            style={{
              background: 'rgba(15, 23, 42, 0.8)',
              backdropFilter: 'blur(20px)'
            }}
          >
            <ToolbarButton icon={ZoomIn} onClick={()=>{ const g=graphRef.current; if(!g) return; g.zoom(0.1); }} title={isZh?'放大':'Zoom In'} />
            <ToolbarButton icon={ZoomOut} onClick={()=>{ const g=graphRef.current; if(!g) return; g.zoom(-0.1); }} title={isZh?'缩小':'Zoom Out'} />
            <ToolbarButton label="100%" onClick={()=>{ const g=graphRef.current; if(!g) return; g.zoomTo(1); }} title={isZh?'重置':'Reset'} />
            <ToolbarButton icon={Maximize2} onClick={()=>{ const g=graphRef.current; if(!g) return; g.zoomToFit({padding:20}); }} title={isZh?'适配':'Fit'} />
            <div className="mx-2 w-px h-4 bg-white/20" />
            <ToolbarButton icon={Move} active={panMode} onClick={()=>{ setPanMode(true); const g=graphRef.current; if(g){ g.enablePanning(); } }} title={isZh?'平移':'Pan'} />
            <ToolbarButton icon={MousePointer} active={!panMode} onClick={()=>{ setPanMode(false); const g=graphRef.current; if(g){ g.disablePanning(); } }} title={isZh?'选择':'Select'} />
            <div className="mx-2 w-px h-4 bg-white/20" />
            <ToolbarButton icon={GridIcon} active={gridVisible} onClick={()=>{ const g=graphRef.current; if(!g) return; const vis=!gridVisible; setGridVisible(vis); if(vis){ g.showGrid(); } else { g.hideGrid(); } }} title={isZh?'网格':'Grid'} />
            <ToolbarButton icon={Magnet} active={snapEnabled} onClick={()=>{ const g:any=graphRef.current; if(!g) return; const p=g.getPlugin?.('snapline'); if(p){ if(snapEnabled){ p.disable(); } else { p.enable(); } setSnapEnabled(!snapEnabled); } }} title={isZh?'吸附':'Snap'} />
            <div className="mx-2 w-px h-4 bg-white/20" />
            <ToolbarButton icon={Undo2} onClick={()=>graphRef.current?.undo()} title={isZh?'撤销':'Undo'} />
            <ToolbarButton icon={Redo2} onClick={()=>graphRef.current?.redo()} title={isZh?'重做':'Redo'} />
            <ToolbarButton icon={Copy} onClick={()=>{ const g=graphRef.current; if(!g) return; const cells=g.getSelectedCells(); if(cells.length) g.copy(cells); }} title={isZh?'复制':'Copy'} />
            <ToolbarButton icon={ClipboardIcon} onClick={()=>{ const g=graphRef.current; if(!g) return; g.paste({offset:32}); }} title={isZh?'粘贴':'Paste'} />
            <ToolbarButton icon={Trash2} onClick={()=>{ const g=graphRef.current; if(!g) return; const cells=g.getSelectedCells(); if(cells.length) g.removeCells(cells); }} title={isZh?'删除':'Delete'} />
            <div className="mx-2 w-px h-4 bg-white/20" />
            <ToolbarButton icon={BringToFront} onClick={()=>{ const g=graphRef.current; if(!g) return; g.getSelectedCells().forEach(c=>c.toFront()); }} title={isZh?'置顶':'Front'} />
            <ToolbarButton icon={SendToBack} onClick={()=>{ const g=graphRef.current; if(!g) return; g.getSelectedCells().forEach(c=>c.toBack()); }} title={isZh?'置底':'Back'} />
            <ToolbarButton icon={AlignHorizontalJustifyStart} onClick={()=>{ const g=graphRef.current; if(!g) return; const nodes=g.getSelectedCells().filter(c=>c.isNode()); if(!nodes.length) return; const minX=Math.min(...nodes.map((n:any)=>n.position().x)); nodes.forEach((n:any)=>n.position(minX, n.position().y)); }} title={isZh?'左对齐':'Align Left'} />
            <ToolbarButton icon={AlignVerticalJustifyStart} onClick={()=>{ const g=graphRef.current; if(!g) return; const nodes=g.getSelectedCells().filter(c=>c.isNode()); if(!nodes.length) return; const minY=Math.min(...nodes.map((n:any)=>n.position().y)); nodes.forEach((n:any)=>n.position(n.position().x, minY)); }} title={isZh?'顶对齐':'Align Top'} />
          </div>

          {/* 状态栏 */}
          <div
            className="absolute right-4 bottom-4 z-10 rounded-lg px-3 py-2 text-xs flex items-center gap-3 border border-white/10"
            style={{
              background: 'rgba(15, 23, 42, 0.8)',
              backdropFilter: 'blur(20px)',
              color: '#94a3b8'
            }}
          >
            <span>{isZh?'缩放':'Zoom'}: {Math.round(zoom*100)}%</span>
            <span className="text-slate-600">|</span>
            <span>{isZh?'节点':'Nodes'}: {stats.nodes}</span>
            <span className="text-slate-600">|</span>
            <span>{isZh?'边':'Edges'}: {stats.edges}</span>
            <span className="text-slate-600">|</span>
            <span>{isZh?'模板':'Template'}: {id}</span>
          </div>
        </Card>

        {/* 右：属性面板 */}
        <Card
          className="col-span-2 p-0 rounded-2xl overflow-hidden border-white/10"
          style={{
            background: 'rgba(15, 23, 42, 0.6)',
            backdropFilter: 'blur(20px)'
          }}
        >
          <div
            className="p-3 border-b border-white/10 flex items-center gap-3"
            style={{ background: 'rgba(15, 23, 42, 0.8)' }}
          >
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center">
              <ListTree className="w-4 h-4 text-white"/>
            </div>
            <div className="text-sm font-semibold text-white">{isZh ? '属性' : 'Properties'}</div>
          </div>

          <div className="px-2 py-2 flex items-center gap-1 text-xs border-b border-white/10">
            {(['basic','executor','advanced','help'] as const).map(t => (
              <PropTabPill
                key={t}
                active={propTab===t}
                onClick={()=>setPropTab(t)}
                label={t==='basic'?(isZh?'基础':'Basic'):t==='executor'?(isZh?'执行器':'Executor'):t==='advanced'?(isZh?'高级':'Advanced'):(isZh?'帮助':'Help')}
              />
            ))}
          </div>

          <div className="p-4 space-y-3 text-sm">
            {selectedNodeId ? (
              <>
                <div className="text-xs text-slate-500 font-mono">ID: {selectedNodeId}</div>
                {propTab==='basic' && (
                  <div className="space-y-3">
                    <Input
                      value={selectedName}
                      onChange={(e)=>setSelectedName(e.target.value)}
                      placeholder={isZh ? '节点名称' : 'Node name'}
                      className="bg-slate-800/50 border-white/10 text-white placeholder:text-slate-500 focus:border-blue-500/50"
                    />
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={handleUpdateNodeName}
                      className="w-full border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
                    >
                      {isZh ? '更新' : 'Update'}
                    </Button>
                  </div>
                )}
                {propTab==='executor' && (
                  <div className="text-xs text-slate-400 leading-relaxed">
                    {isZh?'根据节点类型渲染对应表单（API/MCP/R2R）':'Render executor-specific form (API/MCP/R2R)'}
                  </div>
                )}
                {propTab==='advanced' && (
                  <div className="text-xs text-slate-400 leading-relaxed">
                    {isZh?'缓存/幂等/Trace 标签等高级配置':'Cache/Idempotency/Trace tags'}
                  </div>
                )}
                {propTab==='help' && (
                  <div className="text-xs text-slate-400 leading-relaxed">
                    {isZh?'示例与调试请求展示区域':'Examples and debug inspector'}
                  </div>
                )}
              </>
            ) : (
              <div className="text-xs text-slate-500 text-center py-8">
                {isZh ? '选中节点以编辑属性' : 'Select a node to edit properties'}
              </div>
            )}
          </div>
        </Card>
      </div>

      {/* 底部运行台 */}
      <div className="absolute bottom-0 left-0 right-0">
        <div className="px-4 pb-3 flex justify-center">
          <Button
            size="sm"
            variant="outline"
            onClick={()=>setConsoleOpen(v=>!v)}
            className="border-white/10 text-slate-300 hover:bg-white/10 hover:text-white"
          >
            {consoleOpen ? (<><ChevronDown className="w-4 h-4 mr-2"/>{isZh?'收起运行台':'Hide Console'}</>) : (<><ChevronUp className="w-4 h-4 mr-2"/>{isZh?'展开运行台':'Show Console'}</>)}
          </Button>
        </div>
        {consoleOpen && (
          <Card
            className="mx-4 mb-4 p-4 rounded-2xl border-white/10"
            style={{
              background: 'rgba(15, 23, 42, 0.8)',
              backdropFilter: 'blur(20px)'
            }}
          >
            <div className="text-sm font-semibold text-white mb-3">{isZh?'运行台':'Run Console'}</div>
            <div className="text-xs text-slate-400">{isZh?'日志与事件将在此处滚动显示':'Logs and events streaming here'}</div>
          </Card>
        )}
      </div>
    </div>
  );
}

// Tab Pill Component
interface TabPillProps {
  active: boolean;
  onClick: () => void;
  icon?: React.ComponentType<{className?: string}>;
  label: string;
  color?: 'purple' | 'blue' | 'emerald' | 'amber' | 'slate';
}

const TabPill: React.FC<TabPillProps> = ({ active, onClick, icon: Icon, label, color = 'blue' }) => {
  const colorMap = {
    purple: 'from-purple-500 to-violet-600',
    blue: 'from-blue-500 to-cyan-600',
    emerald: 'from-emerald-500 to-teal-600',
    amber: 'from-amber-500 to-orange-600',
    slate: 'from-slate-500 to-slate-600'
  };

  return (
    <button
      onClick={onClick}
      className={`
        flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all duration-200
        ${active
          ? `bg-gradient-to-r ${colorMap[color]} text-white shadow-lg`
          : 'bg-slate-800/50 text-slate-400 hover:bg-slate-700/50 hover:text-slate-200'
        }
      `}
    >
      {Icon && <Icon className="w-3.5 h-3.5" />}
      {label}
    </button>
  );
};

// Prop Tab Pill Component
interface PropTabPillProps {
  active: boolean;
  onClick: () => void;
  label: string;
}

const PropTabPill: React.FC<PropTabPillProps> = ({ active, onClick, label }) => (
  <button
    onClick={onClick}
    className={`
      px-3 py-1.5 rounded-lg text-xs font-medium transition-all duration-200
      ${active
        ? 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white shadow-lg'
        : 'bg-slate-800/50 text-slate-400 hover:bg-slate-700/50 hover:text-slate-200'
      }
    `}
  >
    {label}
  </button>
);

// Node Item Component
interface NodeItemProps {
  icon: React.ComponentType<{className?: string}>;
  color: 'purple' | 'blue' | 'emerald' | 'amber' | 'red' | 'slate';
  label: string;
  onDragStart?: (e: React.DragEvent) => void;
}

const NodeItem: React.FC<NodeItemProps> = ({ icon: Icon, color, label, onDragStart }) => {
  const colorMap = {
    purple: 'from-purple-500/20 to-purple-600/10 text-purple-400 border-purple-500/30',
    blue: 'from-blue-500/20 to-blue-600/10 text-blue-400 border-blue-500/30',
    emerald: 'from-emerald-500/20 to-emerald-600/10 text-emerald-400 border-emerald-500/30',
    amber: 'from-amber-500/20 to-amber-600/10 text-amber-400 border-amber-500/30',
    red: 'from-red-500/20 to-red-600/10 text-red-400 border-red-500/30',
    slate: 'from-slate-500/20 to-slate-600/10 text-slate-400 border-slate-500/30'
  };

  return (
    <div
      className={`
        flex items-center gap-3 px-3 py-2.5 rounded-xl border cursor-move transition-all duration-200
        bg-gradient-to-r ${colorMap[color]}
        hover:scale-[1.02] hover:shadow-lg
      `}
      draggable
      onDragStart={onDragStart}
    >
      <Icon className="w-4 h-4 flex-shrink-0" />
      <span className="text-slate-200 text-xs truncate">{label}</span>
    </div>
  );
};

// Toolbar Button Component
interface ToolbarButtonProps {
  icon?: React.ComponentType<{className?: string}>;
  label?: string;
  onClick: () => void;
  active?: boolean;
  title?: string;
}

const ToolbarButton: React.FC<ToolbarButtonProps> = ({ icon: Icon, label, onClick, active, title }) => (
  <button
    onClick={onClick}
    title={title}
    className={`
      p-2 rounded-lg transition-all duration-200
      ${active
        ? 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white shadow-lg'
        : 'text-slate-400 hover:text-white hover:bg-white/10'
      }
    `}
  >
    {Icon && <Icon className="w-4 h-4" />}
    {label && <span className="text-xs font-medium">{label}</span>}
  </button>
);
