import { useToast } from '@/components/ui/use-toast';
import { useEffect, useMemo, useState, useCallback, useRef } from 'react';
import { Button } from '../../../components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '../../../components/ui/dialog';
import { Card } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { ArrowLeft, Save, Upload, Download, Sparkles, RefreshCcw, Play, Square, PanelsTopLeft, Boxes, Plug, Wrench, ListTree, Maximize2, Move, MousePointer, AlignHorizontalJustifyStart, AlignVerticalJustifyStart, Copy, Lock, ChevronsLeft, ChevronsRight, Database, Globe, Bot, GitBranch, AlignHorizontalJustifyEnd, AlignVerticalJustifyCenter, Divide, Settings, Settings2, Trash2, BringToFront, SendToBack, Palette, Grid as GridIcon, Paperclip, Send as SendIcon, Eye, Puzzle } from 'lucide-react';
import { useLanguage } from '../../../context/LanguageContext';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import ReactFlow, { Background, MiniMap, addEdge, useEdgesState, useNodesState, Handle, Position, MarkerType, ReactFlowProvider, useReactFlow } from 'reactflow';
import type { Connection, Edge, Node, OnConnect, OnNodesChange, OnEdgesChange } from 'reactflow';
import 'reactflow/dist/style.css';
import './styles/difyCanvas.css';
import { apiClient } from '@/services/api';
import {
  createWorkflowRelease,
  getWorkflowRun,
  getWorkflowRunTaskEvents,
  triggerWorkflow,
  aiDraftWorkflow,
  aiRefineWorkflow,
  aiGenerateWorkflowTests,
} from '@/services/workflows';
import { dslToGraph, graphToDsl } from './utils/dslGraphAdapter';
import type { WorkflowDsl } from './utils/dslGraphAdapter';
import WorkflowNodeLibraryWorkflowStyle from '../integrations/components/WorkflowNodeLibraryWorkflowStyle';
import McpNodeLibrary from './components/McpNodeLibrary';
import ApiMarketNodeLibrary from './components/ApiMarketNodeLibrary';
import ControlFlowNodeLibrary from './components/ControlFlowNodeLibrary';
import CommonNodeLibrary from './components/CommonNodeLibrary';
import R2RNodeLibrary from './components/R2RNodeLibrary';
import SkillNodeLibrary from './components/SkillNodeLibrary';
import { listSkills } from '../skill-market/adapters/skillApi';
import ExternalApiNode from './components/nodes/ExternalApiNode';
import WorkflowPluginNodeLibrary from './components/WorkflowPluginNodeLibrary';
import { PluginTriggerNode, PluginToolNode } from './components/nodes';
import { SchemaForm } from './components/SchemaForm';
import { useWorkflowVariables } from './hooks/useWorkflowVariables';
import { useProjectStore } from '@/stores/projectStore';
import { NODE_CATALOG } from './nodeCatalog';
import { RelationshipPanel } from './components/RelationshipPanel';
import { VariableMonitor } from './components/VariableMonitor';
import { QuickSearch } from './components/QuickSearch';

// 目录已抽离到 nodeCatalog.ts

export default function RfEditorPage() {
  // 隐藏滚动条的样式
  const hideScrollbarStyle: React.CSSProperties = {
    scrollbarWidth: 'none', // Firefox
    msOverflowStyle: 'none', // IE/Edge
  };
  
  // 动态测量头部高度
  const headerRef = useRef<HTMLDivElement>(null);
  const [headerHeight, setHeaderHeight] = useState(56);
  
  useEffect(() => {
    const updateHeaderHeight = () => {
      if (headerRef.current) {
        const height = headerRef.current.offsetHeight;
        setHeaderHeight(height);
      }
    };
    
    updateHeaderHeight();
    window.addEventListener('resize', updateHeaderHeight);
    return () => window.removeEventListener('resize', updateHeaderHeight);
  }, []);
  
  // 轻量 Tooltip 组件（替换原生 title）
  const Tooltip = ({ label, children }: { label: string; children: React.ReactNode }) => {
    const [show, setShow] = useState(false);
    return (
      <div className="relative inline-flex" onMouseEnter={()=>setShow(true)} onMouseLeave={()=>setShow(false)}>
        {children}
        {show && (
          <div className="absolute -top-8 left-1/2 -translate-x-1/2 bg-black text-white text-[11px] px-2 py-1 rounded shadow z-40 whitespace-nowrap">
            {label}
          </div>
        )}
      </div>
    );
  };
  const { isZh, setLanguage } = useLanguage();
  const { id = 'new' } = useParams();
  const navigation = useNavigationAdapter();
  const { currentProject } = useProjectStore();

  const [name, setName] = useState(isZh ? '未命名工作流' : 'Untitled Workflow');
  const [leftTab, setLeftTab] = useState<'r2r'|'api'|'mcp'|'control'|'common'|'integrations'|'plugins'|'skill'>('r2r');
  const [propTab, setPropTab] = useState<'basic'|'executor'|'advanced'|'help'>('basic');
  const [consoleOpen, setConsoleOpen] = useState<boolean>(false);
  const [leftCollapsed, setLeftCollapsed] = useState<boolean>(false);
  const [rightCollapsed, setRightCollapsed] = useState<boolean>(false);
  const [sseOn, setSseOn] = useState<boolean>(false);
  const eventSourceRef = useRef<EventSource|null>(null);
  // 新增：AI 对话与视图切换
  const [workspaceView, setWorkspaceView] = useState<'canvas'|'chat'>('canvas');
  const [aiMessages, setAiMessages] = useState<Array<{role:'user'|'assistant'; text:string; ts:number}>>([]);
  const [aiInput, setAiInput] = useState<string>('');
  const [aiLoading, setAiLoading] = useState<boolean>(false);
  const [testCases, setTestCases] = useState<any[]>([]);
  const [definition, setDefinition] = useState<WorkflowDsl | null>(null);
  const [testRunMap, setTestRunMap] = useState<Record<string, { runId: string; status: string }>>({});
  const [aiMode, setAiMode] = useState<'draft'|'refine'|'tests'>('draft');
  const renderAiSide = false; // 不单独占一列，改为嵌入节点库下方
  const chatMessagesEndRef = useRef<HTMLDivElement>(null);
  
  // 对话视图自动滚动到底部
  useEffect(() => {
    if (workspaceView === 'chat' && chatMessagesEndRef.current) {
      chatMessagesEndRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [aiMessages, workspaceView]);
  const sendAiMessage = async () => {
    const content = aiInput.trim();
    if (!content || aiLoading) return;
    const ts = Date.now();
    setAiMessages((m)=>[...m, { role:'user', text: content, ts }]);
    setAiInput('');
    setAiLoading(true);
    if (workspaceView !== 'chat') {
      setWorkspaceView('chat');
    }
    try {
      if (aiMode === 'tests') {
        const dsl = await aiGenerateWorkflowTests({
          current_dsl: { nodes, edges },
        });
        if (Array.isArray((dsl as any).test_cases)) {
          setTestCases((dsl as any).test_cases);
        }
        const testCount = (dsl as any).test_cases?.length || 0;
        const reply = isZh
          ? `AI 已生成/更新 ${testCount} 个测试用例。`
          : `AI has generated/updated ${testCount} test cases.`;
        setAiMessages((m)=>[...m, { role:'assistant', text: reply, ts: Date.now() }]);
        appendEvent('info', isZh ? 'AI 已生成测试用例' : 'AI generated tests');
        setConsoleOpen(true);
      } else {
        const currentGraph = { nodes, edges };

        // Load user's SKILLs and build capabilities
        let skillCapabilities: any[] = [];
        try {
          const projectId = currentProject?.id || 'default-project';
          const skills = await listSkills(projectId, {
            status: 'published',
            limit: 50,
          });

          // Convert SKILLs to AI-understandable capability format
          skillCapabilities = skills.map((skill: any) => ({
            type: 'skill',
            id: skill.id,
            name: skill.name,
            description: skill.brief || skill.description || '',
            runtime: skill.runtime,
            inputs: skill.inputSchema || {},
            outputs: skill.outputSchema || {},
            tags: skill.tags || [],
            category: skill.category || 'general',
          }));
        } catch (error) {
          console.error('Failed to load skills for AI capabilities:', error);
        }

        // Merge all capabilities (existing nodes + SKILLs)
        const allCapabilities = [
          ...NODE_CATALOG.r2r.map(n => ({ category: 'r2r', ...n })),
          ...NODE_CATALOG.api.map(n => ({ category: 'api', ...n })),
          ...NODE_CATALOG.mcp.map(n => ({ category: 'mcp', ...n })),
          ...NODE_CATALOG.control.map(n => ({ category: 'control', ...n })),
          ...NODE_CATALOG.common.map(n => ({ category: 'common', ...n })),
          ...skillCapabilities,  // Include SKILLs
        ];

        const aiFn = aiMode === 'draft' ? aiDraftWorkflow : aiRefineWorkflow;
        const dsl = await aiFn({
          message: content,
          current_graph: currentGraph,
          capabilities: allCapabilities,  // Pass capabilities to AI
          project_id: currentProject?.id,
        } as any);
        const nextNodes = Array.isArray(dsl.nodes) ? dsl.nodes : nodes;
        const nextEdges = Array.isArray(dsl.edges) ? dsl.edges : edges;
        const nodeCount = nextNodes.length;
        const edgeCount = nextEdges.length;
        const testCount = (dsl as any).test_cases?.length || 0;
        setNodes(nextNodes as any);
        setEdges(nextEdges as any);
        if (Array.isArray((dsl as any).test_cases)) {
          setTestCases((dsl as any).test_cases);
        }
        const reply = isZh
          ? `AI 已生成/更新工作流：${nodeCount} 个节点，${edgeCount} 条边${testCount > 0 ? `，${testCount} 个测试用例` : ''}。已应用到画布，可切换到画布视图查看。`
          : `AI has generated/updated workflow: ${nodeCount} nodes, ${edgeCount} edges${testCount > 0 ? `, ${testCount} test cases` : ''}. Applied to canvas, switch to canvas view to see.`;
        setAiMessages((m)=>[...m, { role:'assistant', text: reply, ts: Date.now() }]);
        appendEvent('info', isZh ? 'AI 已更新画布' : 'AI updated canvas');
        setConsoleOpen(true);
      }
    } catch (e:any) {
      const msg = e?.message || (isZh ? 'AI 调用失败' : 'AI request failed');
      setAiMessages((m)=>[...m, { role:'assistant', text: `❌ ${msg}`, ts: Date.now() }]);
      appendEvent('error', msg);
      setConsoleOpen(true);
    } finally {
      setAiLoading(false);
    }
  };

  const generateAiTests = async () => {
    if (aiLoading) return;
    setAiLoading(true);
    try {
      const dsl = await aiGenerateWorkflowTests({
        current_dsl: { nodes, edges },
      });
      if (Array.isArray((dsl as any).test_cases)) {
        setTestCases((dsl as any).test_cases);
      }
      appendEvent('success', isZh ? 'AI 已生成测试用例' : 'AI generated test cases');
      setConsoleOpen(true);
    } catch (e: any) {
      const msg = e?.message || (isZh ? '生成测试用例失败' : 'Failed to generate tests');
      appendEvent('error', msg);
      setConsoleOpen(true);
    } finally {
      setAiLoading(false);
    }
  };

  const runAllTests = async () => {
    if (!testCases.length) {
      appendEvent('info', isZh ? '暂无测试用例' : 'No test cases');
      setConsoleOpen(true);
      return;
    }
    setConsoleOpen(true);
    appendEvent(
      'info',
      (isZh ? '开始运行测试用例，共 ' : 'Start running tests, total ') +
        testCases.length
    );

    const nextMap: Record<string, { runId: string; status: string }> = {};

    for (const tc of testCases) {
      try {
        const workflowCode = (definition?.code || (name || '').trim() || `wf_${id}`);
        const resp = await triggerWorkflow({
          workflowName: workflowCode,
          input: tc.inputs || {},
          additionalMetadata: {
            test_case_id: tc.id,
            test_case_name: tc.name,
            triggerSource: 'ui_ai_test',
          },
          priority: runPriority || undefined,
        } as any);
        const rid = (resp as any)?.id || (resp as any)?.run?.id;
        if (rid) {
          nextMap[tc.id] = { runId: String(rid), status: 'RUNNING' };
          appendEvent(
            'info',
            `${tc.name || tc.id}: ${(isZh ? '已触发运行 ' : 'triggered run ')}${rid}`
          );
          // 轻量轮询单个测试 run 状态
          pollRun(String(rid));
        }
      } catch (e: any) {
        appendEvent(
          'error',
          `${tc.name || tc.id}: ${
            e?.message || (isZh ? '触发测试失败' : 'failed to trigger test')
          }`
        );
      }
    }
    setTestRunMap((prev) => ({ ...prev, ...nextMap }));
  };

  const initialNodes = useMemo<Node[]>(() => [
    { id: 'start', position: { x: 80, y: 100 }, data: { label: isZh ? '开始' : 'Start' }, type: 'custom' },
    { id: 'task', position: { x: 300, y: 90 }, data: { label: isZh ? '任务' : 'Task' }, type: 'custom' },
    { id: 'end', position: { x: 560, y: 100 }, data: { label: isZh ? '结束' : 'End' }, type: 'custom' },
  ], [isZh]);
  const initialEdges = useMemo<Edge[]>(() => [
    { id: 'e1', source: 'start', target: 'task' },
    { id: 'e2', source: 'task', target: 'end' },
  ], []);

  const [nodes, setNodes, onNodesChange] = useNodesState(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);
  const onConnect: OnConnect = useCallback((connection: Connection) => setEdges((eds) => addEdge(connection, eds)), [setEdges]);
  const rfRef = useRef<any>(null);

  // 历史记录（轻量撤销/重做）
  const [, setHistory] = useState<Array<{nodes: Node[]; edges: Edge[]}>>([]);
  const [, setRedoStack] = useState<Array<{nodes: Node[]; edges: Edge[]}>>([]);
  const pushSnapshot = useCallback(() => {
    setHistory((h) => [...h.slice(-49), { nodes: JSON.parse(JSON.stringify(nodes)), edges: JSON.parse(JSON.stringify(edges)) }]);
    setRedoStack([]);
  }, [nodes, edges]);
  const handleNodesChange: OnNodesChange = useCallback((changes) => { pushSnapshot(); onNodesChange(changes); }, [pushSnapshot, onNodesChange]);
  const handleEdgesChange: OnEdgesChange = useCallback((changes) => { pushSnapshot(); onEdgesChange(changes); }, [pushSnapshot, onEdgesChange]);
  const undo = () => {
    setHistory((h) => {
      if (!h.length) return h;
      const prev = h[h.length - 1];
      setRedoStack((r) => [...r, { nodes, edges }]);
      setNodes(prev.nodes); setEdges(prev.edges);
      return h.slice(0, -1);
    });
  };
  const redo = () => {
    setRedoStack((r) => {
      if (!r.length) return r;
      const top = r[r.length - 1];
      setHistory((h) => [...h, { nodes, edges }]);
      setNodes(top.nodes); setEdges(top.edges);
      return r.slice(0, -1);
    });
  };

  // DIFY风格的节点组件
  const ICONS: Record<string, any> = { task: Boxes, api: Plug, mcp: Wrench, db: Database, web: Globe, bot: Bot, flow: GitBranch };
  
  // 节点图标颜色映射（暗色主题DIFY风格）
  const getIconColor = (iconType: string) => {
    const colorMap: Record<string, string> = {
      task: 'bg-blue-500/20 text-blue-400',
      api: 'bg-purple-500/20 text-purple-400',
      mcp: 'bg-green-500/20 text-green-400',
      db: 'bg-orange-500/20 text-orange-400',
      web: 'bg-cyan-500/20 text-cyan-400',
      bot: 'bg-pink-500/20 text-pink-400',
      flow: 'bg-indigo-500/20 text-indigo-400',
    }
    return colorMap[iconType] || 'bg-gray-700/50 text-gray-400'
  }

  const [nodeStatus, setNodeStatus] = useState<Record<string,'idle'|'running'|'success'|'failed'>>({});
  const [shiftPressed, setShiftPressed] = useState(false); // Shift键状态（用于关系高亮）
  const [quickSearchOpen, setQuickSearchOpen] = useState(false); // 快速搜索
  const [variableMonitorOpen, setVariableMonitorOpen] = useState(false); // 变量监视器
  const [relationshipPanelOpen, setRelationshipPanelOpen] = useState(false); // 关系面板
  
  // Shift键和快速搜索快捷键监听
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Shift') setShiftPressed(true)
      // Cmd/Ctrl+K 快速搜索
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setQuickSearchOpen(true)
      }
    }
    const handleKeyUp = (e: KeyboardEvent) => {
      if (e.key === 'Shift') setShiftPressed(false)
    }
    window.addEventListener('keydown', handleKeyDown)
    window.addEventListener('keyup', handleKeyUp)
    return () => {
      window.removeEventListener('keydown', handleKeyDown)
      window.removeEventListener('keyup', handleKeyUp)
    }
  }, [])
  
  // 计算关系高亮状态（Shift+选中时）
  const getRelationshipClass = (nodeId: string) => {
    if (!shiftPressed || selectedIds.length === 0) return ''
    if (selectedIds.includes(nodeId)) return 'relationship-highlight'
    
    // 检查是否是相关节点
    const isRelated = edges.some(e => 
      (e.source === nodeId && selectedIds.includes(e.target)) ||
      (e.target === nodeId && selectedIds.includes(e.source))
    )
    if (isRelated) return 'relationship-highlight'
    return 'relationship-dim'
  }
  
  const CustomNode = ({ data, selected, id }: { data: any; selected: boolean; id: string }) => {
    const Icon = ICONS[data?.icon || 'task'] || Boxes;
    const iconType = data?.icon || 'task';
    const status = nodeStatus[data?.id] || 'idle';
    const readOnly = !!data?.readOnly;
    const relationshipClass = getRelationshipClass(id);
    
    // DIFY风格的节点样式（暗色主题）
    const nodeBase = `
      relative bg-gray-900/90 border rounded-lg shadow-sm
      min-w-[200px] px-4 py-3
      transition-all duration-200
      ${selected ? 'border-blue-500 shadow-md ring-1 ring-blue-500/20' : 'border-gray-700 hover:border-gray-600 hover:shadow'}
      ${readOnly ? 'opacity-75' : ''}
      ${relationshipClass}
    `
    
    // 状态指示器
    const getStatusIndicator = () => {
      if (status === 'running') {
        return <div className="absolute top-2 right-2 w-2 h-2 bg-amber-500 rounded-full animate-pulse" />
      }
      if (status === 'success') {
        return <div className="absolute top-2 right-2 w-2 h-2 bg-green-500 rounded-full" />
      }
      if (status === 'failed') {
        return <div className="absolute top-2 right-2 w-2 h-2 bg-red-500 rounded-full" />
      }
      return null
    }
    
    return (
      <div className={nodeBase.trim()}>
        {/* 顶部连接点 - DIFY风格 */}
        <Handle
          type="target"
          position={Position.Top}
          className="!w-2 !h-2 !bg-white !border-2 !border-gray-300 hover:!border-blue-500 !transition-all !duration-200"
          style={{ top: -4 }}
        />
        
        {/* 节点内容 */}
        <div className="flex items-center gap-3">
          {/* 图标（DIFY风格：带背景色的圆角矩形） */}
          <div className={`w-8 h-8 rounded-md flex items-center justify-center flex-shrink-0 ${getIconColor(iconType)}`}>
            <Icon className="w-4 h-4" />
          </div>

          {/* 节点标题 */}
          <div className="flex-1 min-w-0">
            <div className="text-sm font-medium text-gray-100 truncate">
              {data?.label || (isZh ? '节点' : 'Node')}
            </div>
            {data?.desc && (
              <div className="text-xs text-gray-400 truncate mt-0.5">
                {data.desc}
              </div>
            )}
          </div>

          {/* 只读标签 */}
          {readOnly && (
            <span className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400 flex-shrink-0">
              {isZh ? '只读' : 'ReadOnly'}
            </span>
          )}
        </div>
        
        {/* 状态指示器 */}
        {getStatusIndicator()}
        
        {/* 底部连接点 - DIFY风格 */}
        <Handle
          type="source"
          position={Position.Bottom}
          className="!w-2 !h-2 !bg-white !border-2 !border-gray-300 hover:!border-blue-500 !transition-all !duration-200"
          style={{ bottom: -4 }}
        />
      </div>
    );
  };
  // 选择集/锁定与对齐
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  const nodeTypes = useMemo(() => ({ 
    custom: (props: any) => <CustomNode {...props} id={props.id} />,
    externalApi: ExternalApiNode,
    'plugin.trigger': PluginTriggerNode,
    'plugin.tool': PluginToolNode,
  }), [isZh, shiftPressed, selectedIds, edges]);

  // DIFY风格的边样式（平滑曲线 + 淡色 + 箭头）
  const defaultEdgeOptions = useMemo(() => ({
    type: 'smoothstep' as const,
    animated: false, // DIFY风格不显示动画
    style: { 
      stroke: '#cbd5e1', // 更淡的灰色
      strokeWidth: 2,
    },
    markerEnd: { 
      type: MarkerType.ArrowClosed, 
      color: '#94a3b8',
      width: 20,
      height: 20,
    },
  }), []);
  useEffect(() => {
    setSelectedIds(nodes.filter(n => (n as any).selected).map(n => n.id));
  }, [nodes]);
  const selectedNode = useMemo(() => nodes.find(n => n.id === selectedIds[0]), [nodes, selectedIds]);
  const [nodeLabel, setNodeLabel] = useState<string>('');
  const [nodeDesc, setNodeDesc] = useState<string>('');
  const [apiEndpoint, setApiEndpoint] = useState<string>('');
  const [mcpTool, setMcpTool] = useState<string>('');
  const [retryCount, setRetryCount] = useState<number>(0);
  const [dynamicConfig, setDynamicConfig] = useState<Record<string, any>>({});
  
  // 获取可用变量（用于变量选择器）
  const availableVariables = useWorkflowVariables(nodes, edges);
  
  // 获取选中节点的Catalog信息（用于Schema）
  const selectedNodeCatalog = useMemo(() => {
    if (!selectedNode) return null
    const nodeType = (selectedNode as any)?.data?.type || 'task'
    // 从所有分类中查找
    const allEntries = [
      ...NODE_CATALOG.r2r,
      ...NODE_CATALOG.api,
      ...NODE_CATALOG.mcp,
      ...NODE_CATALOG.control,
      ...NODE_CATALOG.common,
    ]
    return allEntries.find(entry => entry.type === nodeType) || null
  }, [selectedNode])
  
  useEffect(() => {
    const d: any = (selectedNode as any)?.data || {};
    setNodeLabel(String(d.label || ''));
    setNodeDesc(String(d.desc || ''));
    const cfg: any = d.config || {};
    setApiEndpoint(String(cfg.endpoint || ''));
    setMcpTool(String(cfg.tool || ''));
    setRetryCount(Number(cfg.retry || 0));
    setDynamicConfig(cfg || {});
  }, [selectedNode]);
  const persistSelectedNode = () => {
    if (!selectedNode) return;
    setNodes(nds => nds.map(n => n.id === selectedNode.id ? ({
      ...n,
      data: { ...(n.data as any), label: nodeLabel, desc: nodeDesc, config: { ...((n.data as any)?.config||{}), ...dynamicConfig, endpoint: apiEndpoint, tool: mcpTool, retry: retryCount } }
    }) : n));
  };
  
  // 带配置的保存方法（用于SchemaForm的onChange）
  const persistSelectedNodeWithConfig = (newConfig: Record<string, any>) => {
    if (!selectedNode) return;
    setNodes(nds => nds.map(n => n.id === selectedNode.id ? ({
      ...n,
      data: { 
        ...(n.data as any), 
        label: nodeLabel, 
        desc: nodeDesc, 
        config: { 
          ...((n.data as any)?.config||{}), 
          ...newConfig, 
          endpoint: apiEndpoint, 
          tool: mcpTool, 
          retry: retryCount 
        } 
      }
    }) : n));
  };

  // 应用 Feishu 回调 mappingPresets 到 fieldMappings
  const applyFeishuMappingPresetsCore = () => {
    const presets: string[] = Array.isArray((dynamicConfig as any)?.mappingPresets) ? (dynamicConfig as any).mappingPresets : [];
    if (presets.length === 0) return;
    const mappings = presets.map((line) => {
      const parts = String(line).split('->');
      const left = (parts[0]||'').trim().replace(/^\$\./,'');
      const right = (parts[1]||'').trim().replace(/^input\./,'');
      return { from: `$.${left}`, to: right || 'value' };
    });
    setDynamicConfig(cfg => ({ ...cfg, fieldMappings: mappings, applyPresets: false }));
  };
  const applyFeishuMappingPresets = () => {
    try { if ((localStorage.getItem('rf_skip_confirm_apply_presets')||'0')==='1') { applyFeishuMappingPresetsCore(); return; } } catch {}
    openConfirm('rf_skip_confirm_apply_presets', isZh?'应用预设到映射':'Apply presets to mappings', isZh?'将覆盖当前 fieldMappings，是否继续？':'This will overwrite current fieldMappings. Continue?', applyFeishuMappingPresetsCore);
  };

  const resetFeishuDefaultMappingsCore = () => {
    const defaults = [
      'action.value -> input.value',
      'action.value.runId -> input.runId',
      'event.sender.union_id -> input.user',
      'event.message.message_id -> input.msgId'
    ];
    const mappings = defaults.map((line) => {
      const parts = line.split('->');
      const left = (parts[0]||'').trim().replace(/^\$\./,'');
      const right = (parts[1]||'').trim().replace(/^input\./,'');
      return { from: `$.${left}`, to: right || 'value' };
    });
    setDynamicConfig(cfg => ({ ...cfg, mappingPresets: defaults, fieldMappings: mappings }));
  };
  const resetFeishuDefaultMappings = () => {
    try { if ((localStorage.getItem('rf_skip_confirm_reset_mappings')||'0')==='1') { resetFeishuDefaultMappingsCore(); return; } } catch {}
    openConfirm('rf_skip_confirm_reset_mappings', isZh?'恢复默认映射':'Reset default mappings', isZh?'将覆盖当前 fieldMappings，是否继续？':'This will overwrite current fieldMappings. Continue?', resetFeishuDefaultMappingsCore);
  };

  const applyWeaviateHybridExampleCore = () => {
    setDynamicConfig(cfg => ({
      ...cfg,
      hybrid: true,
      bm25: { query: (cfg?.bm25?.query)||'', properties: Array.isArray(cfg?.bm25?.properties)? cfg.bm25.properties: [], k: cfg?.bm25?.k ?? 0, b: cfg?.bm25?.b ?? 0 },
      nearText: { concepts: Array.isArray(cfg?.nearText?.concepts)? cfg.nearText.concepts : ['example'], alpha: 0.5, ...(cfg?.nearText||{}) },
    }));
  };
  const applyWeaviateHybridExample = () => {
    try { if ((localStorage.getItem('rf_skip_confirm_hybrid_example')||'0')==='1') { applyWeaviateHybridExampleCore(); return; } } catch {}
    openConfirm('rf_skip_confirm_hybrid_example', 'Weaviate · Hybrid', isZh?'应用示例配置并覆盖相关字段，是否继续？':'Apply example and overwrite related fields?', applyWeaviateHybridExampleCore);
  };

  // 通用确认对话框
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [confirmTitle, setConfirmTitle] = useState('');
  const [confirmDesc, setConfirmDesc] = useState('');
  const [confirmKey, setConfirmKey] = useState<string|undefined>(undefined);
  const [confirmDontAsk, setConfirmDontAsk] = useState(false);
  const confirmActionRef = useRef<null | (()=>void)>(null);
  const openConfirm = (lsKey: string, title: string, desc: string, onConfirm: ()=>void) => {
    setConfirmTitle(title); setConfirmDesc(desc); setConfirmKey(lsKey); setConfirmDontAsk(false);
    confirmActionRef.current = onConfirm; setConfirmOpen(true);
  };
  const handleConfirmDo = () => {
    setConfirmOpen(false);
    try { if (confirmDontAsk && confirmKey) localStorage.setItem(confirmKey, '1'); } catch {}
    try { confirmActionRef.current?.(); } catch {}
  };
  const handleConfirmCancel = () => { setConfirmOpen(false); };

  const alignLeft = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (!sel.length) return;
    const minX = Math.min(...sel.map(n => n.position.x));
    setNodes(nds => nds.map(n => selectedIds.includes(n.id) ? { ...n, position: { x: minX, y: n.position.y } } : n));
  };
  const alignTop = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (!sel.length) return;
    const minY = Math.min(...sel.map(n => n.position.y));
    setNodes(nds => nds.map(n => selectedIds.includes(n.id) ? { ...n, position: { x: n.position.x, y: minY } } : n));
  };
  const alignRight = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (!sel.length) return;
    const maxX = Math.max(...sel.map(n => n.position.x));
    setNodes(nds => nds.map(n => selectedIds.includes(n.id) ? { ...n, position: { x: maxX, y: n.position.y } } : n));
  };
  const alignCenterV = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (sel.length < 2) return;
    const minY = Math.min(...sel.map(n => n.position.y));
    const maxY = Math.max(...sel.map(n => n.position.y));
    const center = (minY + maxY) / 2;
    setNodes(nds => nds.map(n => selectedIds.includes(n.id) ? { ...n, position: { x: n.position.x, y: center } } : n));
  };
  const duplicateSelected = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (!sel.length) return;
    const copies: Node[] = sel.map(n => ({ ...n, id: `${n.id}_copy_${Date.now()}`, position: { x: n.position.x + 40, y: n.position.y + 40 }, selected: false }));
    setNodes(nds => [...nds, ...copies]);
  };
  // 复制/粘贴剪贴板
  const [clipboard, setClipboard] = useState<Node[]|null>(null);
  const copySelection = () => {
    const sel = nodes.filter(n => selectedIds.includes(n.id)); if (!sel.length) return;
    setClipboard(sel.map(n => ({ ...n })));
  };
  const pasteClipboard = () => {
    if (!clipboard || clipboard.length === 0) return;
    const time = Date.now();
    const pasted: Node[] = clipboard.map((n, idx) => ({ ...n, id: `${n.id}_p_${time}_${idx}`, position: { x: n.position.x + 32, y: n.position.y + 32 }, selected: false }));
    setNodes(nds => [...nds, ...pasted]);
  };
  const toggleLock = () => {
    setNodes(nds => nds.map(n => selectedIds.includes(n.id) ? { ...n, draggable: !(n as any).draggable === false } : n));
  };

  // 简易自动布局：按层级横向排布
  // 自动布局参数
  const [layoutOpen, setLayoutOpen] = useState<boolean>(false);
  const [layoutDir, setLayoutDir] = useState<'LR'|'TB'>('LR');
  const [layoutXGap, setLayoutXGap] = useState<number>(220);
  const [layoutYGap, setLayoutYGap] = useState<number>(120);

  const autoLayout = () => {
    const outMap: Record<string, string[]> = {};
    const inDeg: Record<string, number> = {};
    nodes.forEach(n => { inDeg[n.id] = 0; outMap[n.id] = []; });
    edges.forEach(e => { if (e.source && e.target) { outMap[e.source].push(e.target); inDeg[e.target] = (inDeg[e.target]||0) + 1; } });
    const layer: string[][] = [];
    let q = Object.keys(inDeg).filter(id => inDeg[id] === 0);
    const seen = new Set<string>();
    let depth = 0;
    while (q.length) {
      layer[depth] = q;
      const nq: string[] = [];
      q.forEach(id => { seen.add(id); outMap[id].forEach(t => { inDeg[t]--; if (inDeg[t] === 0) nq.push(t); }); });
      q = nq; depth++;
    }
    // 残余环
    Object.keys(inDeg).forEach(id => { if (!seen.has(id)) { (layer[depth] ||= []).push(id); } });
    const xGap = layoutXGap, yGap = layoutYGap;
    const positions: Record<string, {x:number;y:number}> = {};
    layer.forEach((ids, i) => {
      ids.forEach((id, j) => {
        const px = 100 + i * xGap;
        const py = 100 + j * yGap;
        positions[id] = layoutDir === 'LR' ? { x: px, y: py } : { x: py, y: px };
      });
    });
    setNodes(nds => nds.map(n => positions[n.id] ? { ...n, position: positions[n.id] } : n));
  };

  // 设置节点图标
  const setSelectedNodeIcon = (icon: string) => {
    if (!selectedIds.length) return;
    const id = selectedIds[0];
    setNodes(nds => nds.map(n => n.id === id ? { ...n, data: { ...n.data, icon } } : n));
  };
  const toggleSelectedNodeReadOnly = () => {
    if (!selectedIds.length) return;
    const id = selectedIds[0];
    setNodes(nds => nds.map(n => n.id === id ? { ...n, data: { ...(n.data as any), readOnly: !((n.data as any)?.readOnly) } } : n));
  };

  // 边样式切换与连接模式
  const [edgeType, setEdgeType] = useState<'straight'|'smoothstep'|'step'>('smoothstep');
  const [panMode, setPanMode] = useState<boolean>(true);
  // 样式工具条状态（网格/边样式等）
  const [styleOpen, setStyleOpen] = useState<boolean>(()=>{
    try { return (localStorage.getItem('rf_style_open')||'0')==='1'; } catch { return false; }
  });
  const [gridGap, setGridGap] = useState<number>(()=>{
    try { return parseInt(localStorage.getItem('rf_grid_gap')||'20'); } catch { return 20; }
  });
  const [gridSize, setGridSize] = useState<number>(()=>{
    try { return parseInt(localStorage.getItem('rf_grid_size')||'1'); } catch { return 1; }
  });
  const [gridColor, setGridColor] = useState<string>(()=>{
    try { return localStorage.getItem('rf_grid_color') || '#e5e7eb'; } catch { return '#e5e7eb'; }
  });
  const [gridPattern, setGridPattern] = useState<'dots'|'mesh'|'cross'|'diagonal'>(()=>{
    try { return (localStorage.getItem('rf_grid_pattern') as any) || 'mesh'; } catch { return 'mesh'; }
  });
  const [miniMapOn, setMiniMapOn] = useState<boolean>(()=>{
    try { return (localStorage.getItem('rf_minimap')||'1')==='1'; } catch { return true; }
  });
  const [snapOn, setSnapOn] = useState<boolean>(()=>{
    try { return (localStorage.getItem('rf_snap')||'1')==='1'; } catch { return true; }
  });
  const [edgeWidth, setEdgeWidth] = useState<number>(()=>{
    try { return parseInt(localStorage.getItem('rf_edge_width')||'2'); } catch { return 2; }
  });
  const [edgeColor, setEdgeColor] = useState<string>(()=>{
    try { return localStorage.getItem('rf_edge_color') || '#94a3b8'; } catch { return '#94a3b8'; }
  });
  const [edgeDashed, setEdgeDashed] = useState<boolean>(()=>{
    try { return (localStorage.getItem('rf_edge_dashed')||'0')==='1'; } catch { return false; }
  });
  const [arrowMode, setArrowMode] = useState<'none'|'end'|'both'>(()=>{
    try { return (localStorage.getItem('rf_edge_arrow') as any) || 'end'; } catch { return 'end'; }
  });
  const [presetName, setPresetName] = useState<string>(()=>{
    try { return localStorage.getItem('rf_style_preset') || 'default'; } catch { return 'default'; }
  });
  // 进阶视觉
  const [edgeGlow, setEdgeGlow] = useState<boolean>(()=>{ try { return (localStorage.getItem('rf_edge_glow')||'0')==='1'; } catch { return false; } });
  const [edgePattern, setEdgePattern] = useState<'solid'|'dash3'|'dash8'>(()=>{ try { return (localStorage.getItem('rf_edge_pattern') as any) || 'solid'; } catch { return 'solid'; } });
  const [nodeRadius, setNodeRadius] = useState<'sm'|'md'|'lg'>(()=>{ try { return (localStorage.getItem('rf_node_radius') as any) || 'md'; } catch { return 'md'; } });
  const [nodeShadow, setNodeShadow] = useState<'none'|'sm'|'md'|'lg'>(()=>{ try { return (localStorage.getItem('rf_node_shadow') as any) || 'sm'; } catch { return 'sm'; } });
  const [nodeDense, setNodeDense] = useState<boolean>(()=>{ try { return (localStorage.getItem('rf_node_dense')||'0')==='1'; } catch { return false; } });
  const [gridVisible, setGridVisible] = useState<boolean>(()=>{
    try { return (localStorage.getItem('rf_grid_visible')||'1')==='1'; } catch { return true; }
  });
  useEffect(() => {
    setEdges(es => es.map(e => ({ ...e, type: edgeType })));
  }, [edgeType, setEdges]);

  // 持久化样式偏好
  useEffect(()=>{ try { localStorage.setItem('rf_grid_gap', String(gridGap)); } catch {} }, [gridGap]);
  useEffect(()=>{ try { localStorage.setItem('rf_grid_size', String(gridSize)); } catch {} }, [gridSize]);
  useEffect(()=>{ try { localStorage.setItem('rf_grid_color', gridColor); } catch {} }, [gridColor]);
  useEffect(()=>{ try { localStorage.setItem('rf_grid_pattern', gridPattern); } catch {} }, [gridPattern]);
  useEffect(()=>{ try { localStorage.setItem('rf_minimap', miniMapOn?'1':'0'); } catch {} }, [miniMapOn]);
  useEffect(()=>{ try { localStorage.setItem('rf_snap', snapOn?'1':'0'); } catch {} }, [snapOn]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_width', String(edgeWidth)); } catch {} }, [edgeWidth]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_color', edgeColor); } catch {} }, [edgeColor]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_dashed', edgeDashed?'1':'0'); } catch {} }, [edgeDashed]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_arrow', arrowMode); } catch {} }, [arrowMode]);
  useEffect(()=>{ try { localStorage.setItem('rf_style_preset', presetName); } catch {} }, [presetName]);
  useEffect(()=>{ try { localStorage.setItem('rf_style_open', styleOpen?'1':'0'); } catch {} }, [styleOpen]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_glow', edgeGlow?'1':'0'); } catch {} }, [edgeGlow]);
  useEffect(()=>{ try { localStorage.setItem('rf_edge_pattern', edgePattern); } catch {} }, [edgePattern]);
  useEffect(()=>{ try { localStorage.setItem('rf_node_radius', nodeRadius); } catch {} }, [nodeRadius]);
  useEffect(()=>{ try { localStorage.setItem('rf_node_shadow', nodeShadow); } catch {} }, [nodeShadow]);
  useEffect(()=>{ try { localStorage.setItem('rf_node_dense', nodeDense?'1':'0'); } catch {} }, [nodeDense]);
  useEffect(()=>{ try { localStorage.setItem('rf_grid_visible', gridVisible?'1':'0'); } catch {} }, [gridVisible]);

  const applyEdgeStyle = (forSelection=false) => {
    setEdges(es => es.map(e => {
      if (forSelection && !selectedEdgeIds.includes(e.id)) return e;
      const dash = edgePattern==='dash3'? '3 3' : edgePattern==='dash8'? '8 4' : undefined;
      const style = { ...(e.style||{}), stroke: edgeColor, strokeWidth: edgeWidth, strokeDasharray: edgeDashed? (dash||'6 3') : dash, filter: edgeGlow? `drop-shadow(0 0 6px ${edgeColor})` : undefined } as any;
      const markerEnd = (arrowMode==='end' || arrowMode==='both')? { type: MarkerType.ArrowClosed, color: edgeColor } : undefined;
      const markerStart = (arrowMode==='both')? { type: MarkerType.ArrowClosed, color: edgeColor } as any : undefined;
      return { ...e, style, markerEnd, markerStart } as any;
    }));
  };

  const applyPreset = (name: 'default'|'clean'|'engineering'|'neon'|'dark') => {
    setPresetName(name);
    if (name === 'default') {
      setGridGap(20); setGridSize(1); setGridColor('#e5e7eb'); setMiniMapOn(true); setSnapOn(true);
      setEdgeType('smoothstep'); setEdgeWidth(2); setEdgeColor('#94a3b8'); setEdgeDashed(false); setArrowMode('end'); setEdgeGlow(false); setEdgePattern('solid'); setNodeRadius('md'); setNodeShadow('sm'); setNodeDense(false);
    } else if (name === 'clean') {
      setGridGap(20); setGridSize(1); setGridColor('#f1f5f9'); setMiniMapOn(false); setSnapOn(true);
      setEdgeType('straight'); setEdgeWidth(2); setEdgeColor('#a3a3a3'); setEdgeDashed(false); setArrowMode('none'); setEdgeGlow(false); setEdgePattern('solid'); setNodeRadius('lg'); setNodeShadow('none'); setNodeDense(true);
    } else if (name === 'engineering') {
      setGridGap(40); setGridSize(1); setGridColor('#e2e8f0'); setMiniMapOn(true); setSnapOn(true);
      setEdgeType('step'); setEdgeWidth(2); setEdgeColor('#64748b'); setEdgeDashed(true); setArrowMode('both'); setEdgeGlow(true); setEdgePattern('dash8'); setNodeRadius('sm'); setNodeShadow('md'); setNodeDense(false);
    } else if (name === 'dark') {
      setGridGap(20); setGridSize(1); setGridColor('#1f2937'); setMiniMapOn(true); setSnapOn(true);
      setEdgeType('smoothstep'); setEdgeWidth(2); setEdgeColor('#60a5fa'); setEdgeDashed(false); setArrowMode('both'); setEdgeGlow(true); setEdgePattern('dash3'); setNodeRadius('md'); setNodeShadow('lg'); setNodeDense(false);
    } else if (name === 'neon') {
      setGridGap(20); setGridSize(1); setGridColor('#0ea5e9'); setMiniMapOn(true); setSnapOn(true);
      setEdgeType('smoothstep'); setEdgeWidth(2); setEdgeColor('#22d3ee'); setEdgeDashed(false); setArrowMode('both'); setEdgeGlow(true); setEdgePattern('solid'); setNodeRadius('lg'); setNodeShadow('lg'); setNodeDense(false);
    }
    applyEdgeStyle(false);
  };

  const resetStyles = () => applyPreset('default');

  // 选中边集合
  const [selectedEdgeIds, setSelectedEdgeIds] = useState<string[]>([]);
  useEffect(() => {
    setSelectedEdgeIds(edges.filter((e:any) => e.selected).map(e => e.id));
  }, [edges]);
  const setEdgeTypeForSelection = (type: 'straight'|'smoothstep'|'step') => {
    if (selectedEdgeIds.length === 0) { setEdgeType(type); return; }
    setEdges(es => es.map(e => selectedEdgeIds.includes(e.id) ? ({ ...e, type }) : e));
  };

  // （已移除）查找/替换/大纲

  // 快速添加节点到画布中心偏移位置
  // const addQuickNode = (label: string, icon?: string, type?: string, schema?: any, defaults?: any) => {
  //   const id = `${(type||label).replace(/\s+/g,'_')}_${Date.now()}`;
  //   const baseX = 280 + Math.round(Math.random()*80);
  //   const baseY = 160 + Math.round(Math.random()*80);
  //   setNodes(nds => [...nds, { id, position: { x: baseX, y: baseY }, data: { label, icon, type: type||icon||'task', schema, config: defaults||{} }, type: 'custom' } as any]);
  // };

  // 拖拽：从节点库拖到画布
  const onCanvasDrop = (e: React.DragEvent) => {
    e.preventDefault();
    const raw = e.dataTransfer.getData('application/reactflow');
    if (!raw) return;
    const data = JSON.parse(raw||'{}');
    const bounds = (e.currentTarget as HTMLDivElement).getBoundingClientRect();
    const pos = rfRef.current?.project ? rfRef.current.project({ x: e.clientX - bounds.left, y: e.clientY - bounds.top }) : { x: e.clientX - bounds.left, y: e.clientY - bounds.top };
    const id = `${(data?.type||data?.label||'node').replace(/\s+/g,'_')}_${Date.now()}`;
    setNodes(nds => [...nds, { id, position: pos as any, data: { label: data.label, icon: data.icon, type: data.type||data.icon||'task', schema: data.schema, config: data.defaults||{} }, type: 'custom' } as any]);
  };

  // 右键菜单（节点）
  const [menu, setMenu] = useState<{show:boolean;x:number;y:number;nodeId?:string}>({show:false,x:0,y:0});
  const onNodeContextMenu = useCallback((evt:any, node:any) => {
    evt.preventDefault();
    setMenu({ show:true, x: evt.clientX, y: evt.clientY, nodeId: node.id });
  }, []);
  const hideMenu = () => setMenu(m => ({...m, show:false}));
  const cmdDeleteNode = () => { if(!menu.nodeId) return; setNodes(nds => nds.filter(n=>n.id!==menu.nodeId)); hideMenu(); };
  const cmdBringFront = () => { if(!menu.nodeId) return; setNodes(nds => nds.map(n=> n.id===menu.nodeId? {...n, zIndex: (n as any).zIndex? (n as any).zIndex+1:1}:n)); hideMenu(); };
  const cmdSendBack = () => { if(!menu.nodeId) return; setNodes(nds => nds.map(n=> n.id===menu.nodeId? {...n, zIndex: (n as any).zIndex? (n as any).zIndex-1:-1}:n)); hideMenu(); };
  const cmdCopyNode = () => { if(!menu.nodeId) return; setClipboard(nodes.filter(n=>n.id===menu.nodeId)); hideMenu(); };
  const cmdPasteNode = () => { pasteClipboard(); hideMenu(); };
  const cmdToggleLock = () => { if(!menu.nodeId) return; setNodes(nds => nds.map(n=> n.id===menu.nodeId? {...n, draggable: !(n as any).draggable === false } : n)); hideMenu(); };
  const cmdToggleReadOnly = () => { if(!menu.nodeId) return; setNodes(nds => nds.map(n=> n.id===menu.nodeId? ({ ...n, data: { ...(n.data as any), readOnly: !((n.data as any)?.readOnly) } }) : n)); hideMenu(); };
  const cmdEditLabel = () => { if(!menu.nodeId) return; const newName = prompt(isZh?'编辑名称':'Edit label'); if(newName!==null){ setNodes(nds => nds.map(n=> n.id===menu.nodeId? ({ ...n, data: { ...(n.data as any), label: newName } }): n)); } hideMenu(); };

  // 右键菜单（边）
  const [edgeMenu, setEdgeMenu] = useState<{show:boolean;x:number;y:number;edgeId?:string}>({show:false,x:0,y:0});
  const onEdgeContextMenu = useCallback((evt:any, edge:any) => {
    evt.preventDefault();
    setEdgeMenu({ show:true, x: evt.clientX, y: evt.clientY, edgeId: edge.id });
  }, []);
  const hideEdgeMenu = () => setEdgeMenu(m => ({...m, show:false}));
  const cmdDeleteEdge = () => { if(!edgeMenu.edgeId) return; setEdges(es => es.filter(e=>e.id!==edgeMenu.edgeId)); hideEdgeMenu(); };
  const cmdEdgeType = (t:'straight'|'step'|'smoothstep') => { if(!edgeMenu.edgeId) return; setEdges(es => es.map(e=> e.id===edgeMenu.edgeId ? ({...e, type: t}): e)); hideEdgeMenu(); };
  const cmdEdgeColor = (color:string) => { if(!edgeMenu.edgeId) return; setEdges(es => es.map(e=> e.id===edgeMenu.edgeId ? ({...e, style: { ...(e.style||{}), stroke: color, strokeWidth: 2 }}): e)); hideEdgeMenu(); };

  // 运行台联动（简版模拟器，可替换为 SSE）
  const [runId, setRunId] = useState<string>('');
  const [events, setEvents] = useState<Array<{ts:number; level:'info'|'error'|'success'; msg:string}>>([]);
  const timersRef = useRef<number[]>([]);
  const appendEvent = (level:'info'|'error'|'success', msg:string) => setEvents(ev => [...ev, { ts: Date.now(), level, msg }]);
  const [runDialogOpen, setRunDialogOpen] = useState(false);
  const [runInputJson, setRunInputJson] = useState<string>('{}');
  const [runPriority, setRunPriority] = useState<number>(0);
  const [running, setRunning] = useState<boolean>(false);
  const pollRef = useRef<number | null>(null);
  const lastLogsKeyRef = useRef<string>('');

  const clearPolling = () => {
    if (pollRef.current) {
      window.clearInterval(pollRef.current);
      pollRef.current = null;
    }
  };

  const [publishing, setPublishing] = useState(false);
  const publishToMarket = async () => {
    if (id === 'new') {
      appendEvent('error', isZh ? '请先保存工作流再发布' : 'Please save workflow before publishing');
      setConsoleOpen(true);
      return;
    }
    setPublishing(true);
    try {
      // 最小发布 payload：后端可自行补充审核/价格/标签等
      await createWorkflowRelease(String(id), { title: name, description: '', status: 'pending_review' });
      appendEvent('success', isZh ? '已提交发布（等待审核/上架）' : 'Release submitted (pending review/publish)');
      setConsoleOpen(true);
    } catch (e: any) {
      appendEvent('error', (isZh ? '发布失败：' : 'Publish failed: ') + (e?.message || 'unknown'));
      setConsoleOpen(true);
    } finally {
      setPublishing(false);
    }
  };
  const validateGraph = () => {
    const nodeIds = new Set(nodes.map(n=>n.id));
    const outMap: Record<string,string[]> = {}; const inMap: Record<string,string[]> = {};
    nodes.forEach(n=>{ outMap[n.id]=[]; inMap[n.id]=[]; });
    const dangling: string[] = [];
    edges.forEach(e=>{
      if(!nodeIds.has(e.source||'' )|| !nodeIds.has(e.target||'')) dangling.push(e.id);
      if(e.source && e.target){ (outMap[e.source] ||= []).push(e.target); (inMap[e.target] ||= []).push(e.source); }
    });
    const starts = nodes.filter(n=> (inMap[n.id]?.length||0)===0);
    const ends = nodes.filter(n=> (outMap[n.id]?.length||0)===0);
    // DFS 检测环
    const visited = new Set<string>(); const onstack = new Set<string>(); const cycles: string[] = [];
    const dfs = (u:string) => { visited.add(u); onstack.add(u); for(const v of outMap[u]||[]){ if(!visited.has(v)){ dfs(v); } else if(onstack.has(v)){ cycles.push(`${u}->${v}`); } } onstack.delete(u); };
    nodes.forEach(n=>{ if(!visited.has(n.id)) dfs(n.id); });
    // 连通性：从任何入度为0的点出发的可达集合
    const seen = new Set<string>(); const q = starts.map(s=>s.id); while(q.length){ const u = q.shift()!; if(seen.has(u)) continue; seen.add(u); (outMap[u]||[]).forEach(v=>q.push(v)); }
    const islands = nodes.filter(n=> !seen.has(n.id));
    // 输出结果
    setConsoleOpen(true);
    appendEvent('info', isZh?'开始校验工作流':'Start validating workflow');
    if(dangling.length) appendEvent('error', (isZh?'悬空边: ':'Dangling edges: ')+dangling.join(', '));
    if(starts.length===0) appendEvent('error', isZh?'缺少起点节点':'No start node');
    if(ends.length===0) appendEvent('error', isZh?'缺少终点节点':'No end node');
    if(cycles.length) appendEvent('error', (isZh?'检测到环: ':'Cycles detected: ')+cycles.slice(0,3).join('; ')+ (cycles.length>3?' ...':''));
    if(islands.length) appendEvent('error', (isZh?'孤立节点: ':'Isolated nodes: ')+ islands.map(n=> (n.data as any)?.label || n.id).join(', '));
    // 校验必填字段（基于 schema.required）
    const missing: string[] = [];
    nodes.forEach(n => {
      const d: any = (n as any).data || {};
      const req: string[] = (d.schema?.required)||[];
      req.forEach(k => { if ((d.config||{})[k]===undefined || (d.config||{})[k]==='') missing.push(`${(d.label||n.id)}.${k}`); });
    });
    if (missing.length) appendEvent('error', (isZh?'缺少必填字段: ':'Missing required fields: ')+missing.join(', '));
    if(!dangling.length && starts.length>0 && ends.length>0 && !cycles.length && !islands.length && !missing.length){
      appendEvent('success', isZh?'校验通过':'Validation passed');
    }
  };
  const applyRunStatusFromDetails = (details: any) => {
    const tasks: any[] = Array.isArray(details?.tasks) ? details.tasks : [];
    if (!tasks.length) return;

    const byKey = new Map<string, 'idle'|'running'|'success'|'failed'>();
    tasks.forEach((t) => {
      const st = String(t?.status || '').toUpperCase();
      const mapped =
        st === 'RUNNING' || st === 'IN_PROGRESS' ? 'running' :
        st === 'COMPLETED' || st === 'SUCCEEDED' || st === 'SUCCESS' ? 'success' :
        st === 'FAILED' || st === 'ERROR' ? 'failed' :
        'idle';
      const key = String(t?.nodeId || t?.node_id || t?.name || t?.taskId || t?.id || '');
      if (key) byKey.set(key, mapped);
    });

    setNodeStatus((prev) => {
      const next = { ...prev };
      nodes.forEach((n) => {
        const label = String((n as any)?.data?.label || '');
        const hit = byKey.get(n.id) || (label ? byKey.get(label) : undefined);
        if (hit) next[n.id] = hit;
      });
      return next;
    });
  };

  const pollRun = (rid: string) => {
    clearPolling();
    pollRef.current = window.setInterval(async () => {
      try {
        const details = await getWorkflowRun(rid);
        applyRunStatusFromDetails(details);

        const st = String(details?.run?.status || '').toUpperCase();

        if (st === 'COMPLETED' || st === 'FAILED' || st === 'CANCELLED') {
          setRunning(false);
          clearPolling();
          appendEvent(st === 'COMPLETED' ? 'success' : 'error', (isZh ? '运行结束：' : 'Run finished: ') + st);
        }

        if (st === 'COMPLETED' || st === 'FAILED') {
          setTestRunMap((prev) => {
            const next = { ...prev };
            Object.entries(next).forEach(([tcId, info]) => {
              if (info.runId === rid) {
                next[tcId] = {
                  ...info,
                  status: st,
                };
              }
            });
            return next;
          });
        }

        const logs = await getWorkflowRunTaskEvents(rid);
        if (Array.isArray(logs?.rows) && logs.rows.length) {
          const last = logs.rows[logs.rows.length - 1];
          const key = JSON.stringify(last)?.slice(0, 200) || '';
          if (key && key !== lastLogsKeyRef.current) {
            lastLogsKeyRef.current = key;
            const msg = last?.message || last?.msg || last?.data?.message || JSON.stringify(last);
            appendEvent('info', String(msg));
          }
        }
      } catch {
        // ignore transient
      }
    }, 1200) as any;
  };

  const startRun = async () => {
    setConsoleOpen(true);
    setEvents([]);
    const ids = nodes.map(n=>n.id);
    setNodeStatus(Object.fromEntries(ids.map(i=>[i,'idle'])));
    setRunning(true);

    // 如果用户打开 SSE 开关，仍保留原 SSE 逻辑（需要后端实现 /api/runs/:id/events）
    if (sseOn && eventSourceRef.current) {
      try { eventSourceRef.current.close(); } catch {}
      eventSourceRef.current = null;
    }

    try {
      const input = JSON.parse(runInputJson || '{}');
      const workflowCode = (definition?.code || (name || '').trim() || `wf_${id}`);
      const resp = await triggerWorkflow({
        workflowName: workflowCode,
        input,
        priority: runPriority || undefined,
      });
      const rid = (resp as any)?.id || (resp as any)?.run?.id;
      setRunId(String(rid || ''));
      appendEvent('info', (isZh ? '已触发运行：' : 'Triggered run: ') + String(rid || ''));
      if (rid) pollRun(String(rid));
    } catch (e: any) {
      setRunning(false);
      appendEvent('error', (isZh ? '触发运行失败：' : 'Failed to trigger run: ') + (e?.message || 'unknown'));
    }
  };
  const stopRun = () => {
    timersRef.current.forEach(t=>clearTimeout(t)); timersRef.current=[] as any;
    if (eventSourceRef.current) { try { eventSourceRef.current.close(); } catch {} eventSourceRef.current = null; }
    clearPolling();
    setRunning(false);
    appendEvent('info', isZh?'已停止运行':'Run stopped');
  };

  // SSE：当开启开关并存在 runId 时建立连接
  useEffect(() => {
    if (!sseOn) {
      if (eventSourceRef.current) { try { eventSourceRef.current.close(); } catch {} eventSourceRef.current = null; }
      return;
    }
    if (!runId) return;
    try {
      const es = new EventSource(`/api/runs/${encodeURIComponent(runId)}/events`);
      eventSourceRef.current = es;
      es.onmessage = (ev) => {
        try {
          const payload = JSON.parse(ev.data || '{}');
          if (payload?.type === 'log') {
            appendEvent(payload.level==='error'?'error':payload.level==='success'?'success':'info', payload.message || '');
          } else if (payload?.type === 'node_status' && payload.nodeId) {
            const status = payload.status as 'running'|'success'|'failed'|'idle';
            setNodeStatus(s => ({ ...s, [String(payload.nodeId)]: status==='idle'?'idle':status }));
          } else if (payload?.type === 'run_end') {
            appendEvent('info', isZh?'运行结束（SSE）':'Run finished (SSE)');
            try { es.close(); } catch {}
            eventSourceRef.current = null;
          }
        } catch {}
      };
      es.onerror = () => {
        appendEvent('error', isZh?'SSE 连接错误，已断开':'SSE connection error, disconnected');
        try { es.close(); } catch {}
        eventSourceRef.current = null;
      };
    } catch {
      appendEvent('error', isZh?'无法建立 SSE 连接':'Failed to establish SSE');
    }
    return () => {
      if (eventSourceRef.current) { try { eventSourceRef.current.close(); } catch {} eventSourceRef.current = null; }
    };
  }, [sseOn, runId, isZh]);

  // 保存（优先后端 /v2/workflows；兜底 localStorage）
  const doRealSave = useCallback(async () => {
    const graph = { nodes, edges };
    const dsl = graphToDsl(graph, definition || null);
    try {
      const json = JSON.stringify(graph, null, 2);
      localStorage.setItem(`rf_editor_${id}`, json);
    } catch {}

    try {
      const payload: any = {
        name,
        definition: dsl,
        graph: dsl.graph || graph,
      };
      if (id === 'new') {
        const res = await apiClient.post('/v2/workflows', payload);
        const created = (res.data as any)?.data || res.data;
        const newId = created?.id || created?.workflow_id;
        appendEvent('success', isZh ? '已保存到后端并创建工作流' : 'Saved and created workflow');
        if (newId) navigation.push(`/console/workflows/edit/${encodeURIComponent(String(newId))}`);
      } else {
        await apiClient.put(`/v2/workflows/${encodeURIComponent(String(id))}`, payload);
        appendEvent('success', isZh ? '已保存到后端' : 'Saved to backend');
      }
      setDefinition(dsl);
    } catch (e: any) {
      appendEvent('error', (isZh ? '保存到后端失败：' : 'Failed to save to backend: ') + (e?.message || 'unknown'));
    }
  }, [nodes, edges, id, name, isZh, navigation, definition]);

  const handleSave = useCallback(async () => {
    const runs = Object.values(testRunMap || {});
    const anyRunning = runs.some((r) => r.status === 'RUNNING');
    const anyFailed = runs.some((r) => r.status === 'FAILED');

    if (anyRunning) {
      appendEvent('info', isZh ? '测试仍在运行中，请稍后再保存' : 'Tests are still running, please save later');
      setConsoleOpen(true);
      return;
    }

    if (testCases.length > 0 && anyFailed) {
      openConfirm(
        'rf_force_save_with_failed_tests',
        isZh ? '存在失败的测试用例' : 'Some tests have failed',
        isZh
          ? '当前存在失败的测试用例，强制保存可能导致工作流在生产环境出错，是否仍要保存？'
          : 'Some tests failed. Saving may cause runtime issues. Do you still want to save?',
        () => {
          void doRealSave();
        }
      );
      return;
    }

    await doRealSave();
  }, [doRealSave, testRunMap, testCases.length, isZh]);

  // 快捷键：撤销/重做/删除/对齐/复制
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const isCtrl = e.ctrlKey || e.metaKey;
      if (isCtrl && e.key.toLowerCase() === 'd') { e.preventDefault(); duplicateSelected(); }
      if (isCtrl && e.key.toLowerCase() === 'c') { e.preventDefault(); copySelection(); }
      if (isCtrl && e.key.toLowerCase() === 'v') { e.preventDefault(); pasteClipboard(); }
      if (isCtrl && e.key.toLowerCase() === 'z') { e.preventDefault(); undo(); }
      if (isCtrl && (e.key.toLowerCase() === 'y' || (e.shiftKey && e.key.toLowerCase() === 'z'))) { e.preventDefault(); redo(); }
      if (e.key === 'Delete') { e.preventDefault(); setNodes(nds => nds.filter(n => !selectedIds.includes(n.id))); setEdges(es => es.filter(e2 => !(selectedIds.includes((e2 as any).id)))); }
      if (isCtrl && e.key.toLowerCase() === 'l') { e.preventDefault(); alignLeft(); }
      if (isCtrl && e.key.toLowerCase() === 'r') { e.preventDefault(); alignRight(); }
      if (isCtrl && e.key.toLowerCase() === 't') { e.preventDefault(); alignTop(); }
      if (isCtrl && e.key.toLowerCase() === 'e') { e.preventDefault(); alignCenterV(); }
      if (isCtrl && e.key === '0') { e.preventDefault(); try { rfRef.current?.fitView?.(); } catch (_) {} }
      if (isCtrl && (e.key === '+' || e.key === '=')) { e.preventDefault(); try { rfRef.current?.zoomIn?.(); } catch (_) {} }
      if (isCtrl && e.key === '-') { e.preventDefault(); try { rfRef.current?.zoomOut?.(); } catch (_) {} }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [selectedIds]);

  // Ctrl+S 快捷保存
  useEffect(() => {
    const onSave = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') { e.preventDefault(); handleSave(); }
    };
    window.addEventListener('keydown', onSave);
    return () => window.removeEventListener('keydown', onSave);
  }, [handleSave]);

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      if (id !== 'new') {
        try {
          const res = await apiClient.get(`/v2/workflows/${encodeURIComponent(String(id))}`);
          const wf = (res.data as any)?.data || res.data;
          const rawDef = wf?.definition || wf?.dsl || null;
          let graph: any = wf?.graph || wf?.workflow?.graph || null;
          if (rawDef && !graph) {
            try {
              const dsl = rawDef as WorkflowDsl;
              const g = dslToGraph(dsl);
              graph = g;
              if (!cancelled) setDefinition(dsl);
            } catch {
              // ignore, fallback to graph field
            }
          }
          const ns = graph?.nodes || wf?.nodes;
          const es = graph?.edges || wf?.edges;
          if (!cancelled) {
            if (wf?.name) setName(String(wf.name));
            if (Array.isArray(ns)) setNodes(ns);
            if (Array.isArray(es)) setEdges(es);
            appendEvent('info', isZh ? '已从后端加载工作流' : 'Loaded workflow from backend');
          }
          return;
        } catch {
          // fallthrough
        }
      }
      const cached = localStorage.getItem(`rf_editor_${id}`);
      if (cached) {
        try {
          const { nodes: ns = [], edges: es = [] } = JSON.parse(cached || '{}');
          if (!cancelled) {
            if (Array.isArray(ns)) setNodes(ns);
            if (Array.isArray(es)) setEdges(es);
          }
        } catch {}
      }
    };
    load();
    return () => { cancelled = true; };
  }, [id, setNodes, setEdges, isZh]);

  return (
    <>
    <ReactFlowProvider>
    <div className="relative h-screen overflow-hidden">
      {/* 顶部工具条 - 固定定位（暗色主题玻璃态） */}
      <div ref={headerRef} className="fixed top-0 left-0 right-0 z-50 border-b border-white/10 px-3 py-2 bg-slate-900/90 backdrop-blur-xl flex items-center gap-2">
        <Button variant="ghost" onClick={()=>navigation.replace('/console/workflows')} className="text-gray-300 hover:text-white hover:bg-white/10"><ArrowLeft className="w-4 h-4 mr-1"/>{isZh ? '返回' : 'Back'}</Button>
        <Input className="w-64 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500" value={name} onChange={(e)=>setName(e.target.value)} placeholder={isZh ? '工作流名称' : 'Workflow name'} />
        <Button size="sm" variant="outline" title={isZh?'切换语言':'Switch Language'} onClick={()=>setLanguage(isZh?'en':'zh')} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white">{isZh?'中文/EN':'EN/中文'}</Button>
        <div className="hidden md:inline-flex items-center gap-2 pl-2 border-l border-white/10">
          <Button size="sm" variant="outline" onClick={autoLayout} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"><Sparkles className="w-4 h-4 mr-1"/>{isZh ? '自动布局' : 'Layout'}</Button>
          <Button size="sm" variant="outline" onClick={()=>setLayoutOpen(v=>!v)} title={isZh?'布局参数':'Layout settings'} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><Settings2 className="w-4 h-4"/></Button>
          <Button size="sm" variant="outline" onClick={validateGraph} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"><RefreshCcw className="w-4 h-4 mr-1"/>{isZh ? '校验' : 'Validate'}</Button>
          <Button size="sm" variant={styleOpen?'default':'outline'} onClick={()=>setStyleOpen(v=>!v)} title={isZh?'样式工具条':'Style Bar'} className={styleOpen ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-0' : 'border-white/10 bg-white/5 text-gray-300 hover:bg-white/10'}><Palette className="w-4 h-4"/></Button>
        </div>
        <div className="hidden md:inline-flex items-center gap-2 pl-2 border-l border-white/10">
          <Button size="sm" onClick={()=>setRunDialogOpen(true)} disabled={running} className="bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white border-0"><Play className="w-4 h-4 mr-1"/>{isZh ? '运行' : 'Run'}</Button>
          <Button size="sm" variant="outline" onClick={stopRun} disabled={!running} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"><Square className="w-4 h-4 mr-1"/>{isZh ? '停止' : 'Stop'}</Button>
          <Button size="sm" variant={sseOn? 'default':'outline'} onClick={()=>setSseOn(v=>!v)} title={isZh?'切换 SSE 联动':'Toggle SSE'} className={sseOn ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0' : 'border-white/10 bg-white/5 text-gray-300 hover:bg-white/10'}>{isZh?'SSE联动':'SSE'}</Button>
          <Button size="sm" variant="outline" onClick={generateAiTests} disabled={aiLoading} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white">
            <Sparkles className="w-4 h-4 mr-1"/>{isZh ? 'AI生成测试' : 'AI Tests'}
          </Button>
          <Button size="sm" variant="outline" onClick={runAllTests} disabled={!testCases.length || running} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white">
            <Play className="w-4 h-4 mr-1"/>{isZh ? '运行测试' : 'Run Tests'}
          </Button>
          {testCases.length > 0 && (
            <span className="ml-1 text-[11px] text-gray-400">
              {isZh ? `测试用例: ${testCases.length} 个` : `Tests: ${testCases.length}`}
            </span>
          )}
        </div>
        <div className="ml-auto inline-flex gap-2 items-center">
          <Tooltip label={(isZh?'保存':'Save')+' (Ctrl+S)'}>
            <Button size="sm" variant="default" onClick={handleSave} className="bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white border-0"><Save className="w-4 h-4 mr-1"/>{isZh ? '保存' : 'Save'}</Button>
          </Tooltip>
          <Tooltip label={id==='new' ? (isZh?'先保存再发布':'Save before publish') : (isZh?'发布到平台市场':'Publish to market')}>
            <Button
              size="sm"
              variant="outline"
              onClick={publishToMarket}
              disabled={publishing || id === 'new'}
              className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"
            >
              <SendIcon className="w-4 h-4 mr-1" />
              {isZh ? '发布' : 'Publish'}
            </Button>
          </Tooltip>
          <label className="inline-flex">
            <input type="file" accept="application/json" className="hidden" />
            <Button asChild variant="outline" className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"><span><Upload className="w-4 h-4 mr-1"/>{isZh ? '导入DSL' : 'Import DSL'}</span></Button>
          </label>
          <Button variant="outline" onClick={()=>{
            const blob = new Blob([JSON.stringify({ nodes, edges }, null, 2)], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a'); a.href = url; a.download = `${name || 'workflow'}.json`; a.click(); URL.revokeObjectURL(url);
          }} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"><Download className="w-4 h-4 mr-1"/>{isZh ? '导出DSL' : 'Export DSL'}</Button>
          {/* 对齐/分布/边样式/复制/锁定 */}
          <Tooltip label={isZh?'左对齐 (Ctrl+L)':'Align Left (Ctrl+L)'}>
            <Button size="sm" variant="outline" onClick={alignLeft} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><AlignHorizontalJustifyStart className="w-4 h-4"/></Button>
          </Tooltip>
          <Tooltip label={isZh?'右对齐 (Ctrl+R)':'Align Right (Ctrl+R)'}>
            <Button size="sm" variant="outline" onClick={alignRight} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><AlignHorizontalJustifyEnd className="w-4 h-4"/></Button>
          </Tooltip>
          <Tooltip label={isZh?'顶对齐 (Ctrl+T)':'Align Top (Ctrl+T)'}>
            <Button size="sm" variant="outline" onClick={alignTop} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><AlignVerticalJustifyStart className="w-4 h-4"/></Button>
          </Tooltip>
          <Tooltip label={isZh?'垂直居中 (Ctrl+E)':'Center V (Ctrl+E)'}>
            <Button size="sm" variant="outline" onClick={alignCenterV} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><AlignVerticalJustifyCenter className="w-4 h-4"/></Button>
          </Tooltip>
          <Tooltip label={isZh?'直线边（选中边/全局）':'Straight edge'}>
            <Button size="sm" variant={edgeType==='straight'?'default':'outline'} onClick={()=>setEdgeTypeForSelection('straight')} className={edgeType==='straight' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-0' : 'border-white/10 bg-white/5 text-gray-300 hover:bg-white/10'}>—</Button>
          </Tooltip>
          <Tooltip label={isZh?'步进边（选中边/全局）':'Step edge'}>
            <Button size="sm" variant={edgeType==='step'?'default':'outline'} onClick={()=>setEdgeTypeForSelection('step')} className={edgeType==='step' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-0' : 'border-white/10 bg-white/5 text-gray-300 hover:bg-white/10'}><Divide className="w-4 h-4"/></Button>
          </Tooltip>
          <Tooltip label={isZh?'圆角边（选中边/全局）':'Smooth edge'}>
            <Button size="sm" variant={edgeType==='smoothstep'?'default':'outline'} onClick={()=>setEdgeTypeForSelection('smoothstep')} className={edgeType==='smoothstep' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-0' : 'border-white/10 bg-white/5 text-gray-300 hover:bg-white/10'}>∿</Button>
          </Tooltip>
          <Tooltip label={isZh?'复制 (Ctrl+C) / 粘贴 (Ctrl+V)':'Copy (Ctrl+C) / Paste (Ctrl+V)'}>
            <Button size="sm" variant="outline" onClick={copySelection} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><Copy className="w-4 h-4"/></Button>
          </Tooltip>
          <Button size="sm" variant="outline" title={isZh?'锁定/解锁':'Lock/Unlock'} onClick={toggleLock} className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10"><Lock className="w-4 h-4"/></Button>
        </div>
      </div>

      {/* 触发运行对话框 */}
      <Dialog open={runDialogOpen} onOpenChange={setRunDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isZh ? '触发工作流运行' : 'Trigger workflow run'}</DialogTitle>
            <DialogDescription>
              {isZh ? '将当前工作流名称作为 workflowName 触发 Hatchet。' : 'Triggers Hatchet using current workflow name as workflowName.'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3">
            <div className="text-xs text-slate-500">{isZh ? 'workflowName' : 'workflowName'}</div>
            <Input value={name} disabled />
            <div className="grid grid-cols-3 gap-2 items-center">
              <div className="text-xs text-slate-500">{isZh ? '优先级' : 'Priority'}</div>
              <Input className="col-span-2" type="number" value={runPriority} onChange={(e)=>setRunPriority(parseInt(e.target.value||'0')||0)} />
            </div>
            <div className="text-xs text-slate-500">{isZh ? '输入参数（JSON）' : 'Input (JSON)'}</div>
            <textarea
              className="w-full h-40 border rounded p-2 font-mono text-xs"
              value={runInputJson}
              onChange={(e)=>setRunInputJson(e.target.value)}
              placeholder="{}"
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={()=>setRunDialogOpen(false)} disabled={running}>{isZh?'取消':'Cancel'}</Button>
            <Button onClick={async()=>{
              try { JSON.parse(runInputJson||'{}'); } catch { appendEvent('error', isZh?'输入 JSON 无效':'Invalid JSON'); setConsoleOpen(true); return; }
              setRunDialogOpen(false);
              await startRun();
            }} disabled={running}>{isZh?'触发运行':'Trigger'}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 主内容区域 - 固定在头部下方，占据剩余全部空间 */}
      <div className="absolute left-0 right-0 bottom-0 flex gap-3 overflow-hidden relative" style={{ top: `${headerHeight}px`, height: `calc(100vh - ${headerHeight}px)` }}>
        {renderAiSide && (<div />)}

        {/* 左：节点库（暗色主题） */}
        <Card className={`p-0 rounded-xl border border-gray-800 transition-all duration-200 ${leftCollapsed ? 'w-[44px]' : 'w-[280px]'} h-full flex flex-col overflow-hidden bg-gray-900/90`}>
          {/* 区域1：顶部标题和折叠按钮 */}
          <div className="p-2 border-b border-gray-800 bg-gray-900 flex items-center justify-between gap-2 flex-shrink-0">
            <div className="flex items-center gap-2">
              <PanelsTopLeft className="w-4 h-4 text-gray-400"/>
              {!leftCollapsed && <div className="text-xs font-medium text-gray-200">{isZh ? '节点库' : 'Nodes'}</div>}
            </div>
            <Button size="sm" variant="ghost" onClick={()=>setLeftCollapsed(v=>!v)} title={isZh? (leftCollapsed?'展开':'最小化') : (leftCollapsed?'Expand':'Collapse')}>
              {leftCollapsed ? <ChevronsRight className="w-4 h-4 text-gray-400"/> : <ChevronsLeft className="w-4 h-4 text-gray-400"/>}
            </Button>
          </div>

          {!leftCollapsed && (
          <>
            {/* 区域2：标签页和搜索 */}
            <div className="px-2 py-2 border-b border-gray-800 bg-gray-900 flex-shrink-0">
              {/* 标签页 */}
              <div className="flex items-center gap-2 flex-wrap mb-2">
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='r2r'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('r2r')}><Boxes className="w-3.5 h-3.5 mr-1"/>R2R</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='api'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('api')}><Plug className="w-3.5 h-3.5 mr-1"/>{isZh?'API 市场':'API'}</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='mcp'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('mcp')}><Wrench className="w-3.5 h-3.5 mr-1"/>MCP</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='skill'?'bg-purple-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('skill')}><Puzzle className="w-3.5 h-3.5 mr-1"/>{isZh?'Skills':'Skills'}</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='control'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('control')}><GitBranch className="w-3.5 h-3.5 mr-1"/>{isZh?'控制流':'Control'}</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='common'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('common')}><Database className="w-3.5 h-3.5 mr-1"/>{isZh?'通用':'Common'}</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='integrations'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('integrations')}><Settings className="w-3.5 h-3.5 mr-1"/>{isZh?'外部集成':'Integrations'}</div>
                <div className={`text-[11px] px-2.5 h-8 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${leftTab==='plugins'?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`} onClick={()=>setLeftTab('plugins')}><Plug className="w-3.5 h-3.5 mr-1"/>{isZh?'插件':'Plugins'}</div>
              </div>
            </div>
            
            {/* 区域3：节点库内容区域（可滚动，占据剩余空间） */}
            <div className="flex-1 overflow-auto min-h-0">
              {leftTab === 'integrations' ? (
                <WorkflowNodeLibraryWorkflowStyle
                  onNodeSelect={(nodeType, integration) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 }; // 默认位置
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: `${integration.name}${isZh ? '节点' : ' Node'}`,
                        desc: integration.description || '',
                        icon: 'api', // 集成节点使用api图标
                        category: integration.category,
                        integration: {
                          id: integration.id,
                          name: integration.name,
                          icon: integration.icon,
                          color: integration.color
                        },
                        config: {
                          credential_id: '',
                          action: integration.actions[0] || '',
                          parameters: {}
                        },
                        status: 'idle'
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureIntegration={(integration) => {
                    console.log('Configure integration:', integration);
                  }}
                  onTestIntegration={(integration) => {
                    console.log('Test integration:', integration);
                  }}
                />
              ) : leftTab === 'mcp' ? (
                <McpNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: data.name,
                        desc: data.description,
                        icon: 'mcp',
                        tool: data,
                        status: 'idle',
                        config: {}
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure MCP tool:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test MCP tool:', data);
                  }}
                />
              ) : leftTab === 'api' ? (
                <ApiMarketNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: data.name,
                        desc: data.brief,
                        icon: 'api',
                        service: data,
                        status: 'idle',
                        config: {}
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure API service:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test API service:', data);
                  }}
                />
              ) : leftTab === 'control' ? (
                <ControlFlowNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: isZh ? data.name : data.nameEn,
                        desc: isZh ? data.description : data.descriptionEn,
                        icon: 'flow',
                        node: data,
                        status: 'idle',
                        schema: data.schema,
                        config: data.defaults || {}
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure control flow node:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test control flow node:', data);
                  }}
                />
              ) : leftTab === 'common' ? (
                <CommonNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: isZh ? data.name : data.nameEn,
                        desc: isZh ? data.description : data.descriptionEn,
                        icon: data.icon || 'task',
                        node: data,
                        status: 'idle',
                        schema: data.schema,
                        config: data.defaults || {}
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure common node:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test common node:', data);
                  }}
                />
              ) : leftTab === 'r2r' ? (
                <R2RNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    // 统一使用custom类型，确保使用DIFY风格
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: isZh ? data.name : data.nameEn,
                        desc: isZh ? data.description : data.descriptionEn,
                        icon: 'task', // R2R节点使用task图标
                        node: data,
                        status: 'idle',
                        config: {}
                      },
                      type: 'custom' // 统一使用custom类型，使用DIFY风格
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure R2R node:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test R2R node:', data);
                  }}
                />
              ) : leftTab === 'plugins' ? (
                <WorkflowPluginNodeLibrary
                  onNodeSelect={(nodeType, data) => {
                    const id = `${nodeType}_${Date.now()}`;
                    const pos = { x: 300, y: 200 };
                    setNodes(nds => [...nds, {
                      id,
                      position: pos,
                      data: {
                        id,
                        type: nodeType,
                        label: data.pluginName || data.toolName || (isZh ? '插件节点' : 'Plugin Node'),
                        config: data.config || {},
                        status: 'idle'
                      },
                      type: nodeType
                    } as any]);
                  }}
                  onConfigureNode={(data) => {
                    console.log('Configure plugin:', data);
                  }}
                  onTestNode={(data) => {
                    console.log('Test plugin:', data);
                  }}
                />
              ) : leftTab === 'skill' ? (
                <SkillNodeLibrary
                  onNodeDragStart={(e, type, label) => {
                    e.dataTransfer.effectAllowed = 'move';
                    e.dataTransfer.setData('application/reactflow', JSON.stringify({
                      type,
                      label
                    }));
                  }}
                />
              ) : (
                <div className="px-2 py-2 h-full flex flex-col relative">
                  <div className="text-center py-8 text-gray-500">
                    <Boxes className="w-8 h-8 mx-auto mb-2 opacity-50" />
                    <p className="text-xs">{isZh ? '请选择节点库' : 'Please select a node library'}</p>
                  </div>
                </div>
              )}
            </div>
            
            {/* 区域4：AI 对话交互区（固定在底部，合理高度）（暗色主题） */}
            <div className="border-t border-gray-800 bg-gray-900" style={{height: '200px', flexShrink: 0}}>
              <div className="h-full p-2">
                <div className="h-full relative">
                  <div className="flex items-center gap-1 mb-1 text-[11px] text-gray-400">
                    <span>{isZh ? 'AI 模式：' : 'AI mode:'}</span>
                    <button
                      type="button"
                      className={`px-2 py-0.5 rounded-full border text-[11px] ${
                        aiMode === 'draft'
                          ? 'bg-blue-600 text-white border-blue-600'
                          : 'bg-gray-800 text-gray-300 border-gray-700'
                      }`}
                      onClick={() => setAiMode('draft')}
                    >
                      {isZh ? '草稿' : 'Draft'}
                    </button>
                    <button
                      type="button"
                      className={`px-2 py-0.5 rounded-full border text-[11px] ${
                        aiMode === 'refine'
                          ? 'bg-blue-600 text-white border-blue-600'
                          : 'bg-gray-800 text-gray-300 border-gray-700'
                      }`}
                      onClick={() => setAiMode('refine')}
                    >
                      {isZh ? '改写' : 'Refine'}
                    </button>
                    <button
                      type="button"
                      className={`px-2 py-0.5 rounded-full border text-[11px] ${
                        aiMode === 'tests'
                          ? 'bg-blue-600 text-white border-blue-600'
                          : 'bg-gray-800 text-gray-300 border-gray-700'
                      }`}
                      onClick={() => setAiMode('tests')}
                    >
                      {isZh ? '生成测试' : 'Tests only'}
                    </button>
                  </div>
                  <textarea
                    className="w-full text-xs bg-gray-800 border border-gray-700 rounded-md pl-3 pr-12 py-3 resize-none focus:outline-none focus:ring-2 focus:ring-blue-500 focus:bg-gray-800 text-gray-200 placeholder:text-gray-500"
                    style={{height: 'calc(100% - 28px)'}}
                    placeholder={isZh?'向AI描述你的工作流需求...':'Describe your workflow requirements to AI...'}
                    value={aiInput}
                    onChange={(e)=>setAiInput(e.target.value)}
                    onKeyDown={(e)=>{
                      if (e.key === 'Enter' && !e.shiftKey) {
                        e.preventDefault();
                        sendAiMessage();
                      }
                    }}
                  />
                  {/* 附件按钮 */}
                  <button className="absolute right-12 bottom-2 w-6 h-6 rounded-full hover:bg-gray-200 flex items-center justify-center text-gray-500" title={isZh?'上传附件':'Attach'}>
                    <Paperclip className="w-3 h-3" />
                  </button>
                  {/* 发送按钮 */}
                  <button
                    className="absolute right-1 bottom-2 w-8 h-8 rounded-full bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white flex items-center justify-center disabled:opacity-60"
                    onClick={sendAiMessage}
                    disabled={aiLoading}
                    title={isZh?'发送':'Send'}
                  >
                    <SendIcon className="w-3 h-3" />
                  </button>
                </div>
              </div>
            </div>
          </>) }
        </Card>

        {/* 中：React Flow 画布（暗色主题） */}
        {/* 中：画布（自适应剩余宽度） */}
        <div className="flex-1 relative min-h-0" style={{ height: '100%' }}>
          {/* 左侧栅栏按钮（现代圆形玻璃拟态暗色） */}
          <button
            className="absolute top-3 -left-3 z-10 w-8 h-8 rounded-full bg-gray-800/80 backdrop-blur border border-gray-700 shadow-sm hover:shadow transition flex items-center justify-center text-gray-300 hover:text-white"
            onClick={()=>setLeftCollapsed(v=>!v)}
            title={isZh? (leftCollapsed?'展开':'最小化') : (leftCollapsed?'Expand':'Collapse')}
          >
            {leftCollapsed ? <ChevronsRight className="w-4 h-4"/> : <ChevronsLeft className="w-4 h-4"/>}
          </button>
          {/* 右侧栅栏按钮（现代圆形玻璃拟态暗色） */}
          <button
            className="absolute top-3 -right-3 z-10 w-8 h-8 rounded-full bg-gray-800/80 backdrop-blur border border-gray-700 shadow-sm hover:shadow transition flex items-center justify-center text-gray-300 hover:text-white"
            onClick={()=>setRightCollapsed(v=>!v)}
            title={isZh? (rightCollapsed?'展开':'最小化') : (rightCollapsed?'Expand':'Collapse')}
          >
            {rightCollapsed ? <ChevronsLeft className="w-4 h-4"/> : <ChevronsRight className="w-4 h-4"/>}
          </button>
          <Card className="p-0 overflow-hidden rounded-xl w-full relative flex flex-col bg-gray-950" style={{ height: '100%' }}>
            {workspaceView==='canvas' ? (
              <div className="absolute inset-0 bg-slate-950">
                <ReactFlow
                  nodes={nodes}
                  edges={edges}
                  onEdgesChange={handleEdgesChange}
                  onConnect={onConnect}
                  onInit={(instance)=>{ rfRef.current = instance; }}
                  onConnectStart={() => {}}
                  onConnectEnd={() => {}}
                  onNodeContextMenu={onNodeContextMenu}
                  onEdgeContextMenu={onEdgeContextMenu}
                  fitView
                  nodeTypes={nodeTypes}
                  defaultEdgeOptions={defaultEdgeOptions}
                  snapToGrid={snapOn}
                  snapGrid={[gridGap, gridGap]}
                  panOnDrag={panMode}
                  selectionOnDrag={!panMode}
                  proOptions={{ hideAttribution: true }}
                  onDrop={onCanvasDrop}
                  onDragOver={(e)=>{ e.preventDefault(); e.dataTransfer.dropEffect='move'; }}
                  // DIFY风格的连接线样式
                  connectionLineStyle={{ stroke: '#cbd5e1', strokeWidth: 2 }}
                  deleteKeyCode="Delete"
                  multiSelectionKeyCode="Shift"
                  // 节点选中时的关系高亮
                  onNodesChange={(changes) => {
                    handleNodesChange(changes)
                    // 如果按住Shift键，高亮相关节点
                    if (shiftPressed && changes.some(c => c.type === 'select' && c.selected)) {
                      setRelationshipPanelOpen(true)
                    }
                  }}
                >
                {/* DIFY风格的MiniMap：右下角，简洁样式 */}
                {miniMapOn && (
                  <MiniMap 
                    nodeColor={(node) => {
                      if (node.selected) return '#3b82f6'
                      if (node.data?.status === 'running') return '#f59e0b'
                      if (node.data?.status === 'success') return '#10b981'
                      if (node.data?.status === 'failed') return '#ef4444'
                      return '#94a3b8'
                    }}
                    maskColor="rgba(0, 0, 0, 0.4)"
                    style={{
                      backgroundColor: '#0f172a',
                      border: '1px solid rgba(255,255,255,0.1)',
                      borderRadius: '8px',
                    }}
                    pannable
                    zoomable
                  />
                )}
                
                {/* DIFY风格的工具栏：右上角，简洁设计 */}
                <div className="absolute top-3 right-3 z-20 flex flex-col gap-2">
                  {/* 视图控制 */}
                  <div className="bg-slate-900/90 backdrop-blur-sm rounded-lg border border-white/10 shadow-sm flex flex-col overflow-hidden">
                    <button
                      title={isZh?'适配视图':'Fit View'}
                      className="w-9 h-9 flex items-center justify-center text-gray-400 hover:text-white hover:bg-white/10 transition-colors"
                      onClick={()=>{ try{ rfRef.current?.fitView?.(); }catch(_){} }}
                    >
                      <Maximize2 className="w-4 h-4"/>
                    </button>
                    <div className="h-px bg-white/10"/>
                    <button
                      title={isZh?'重置缩放':'Reset Zoom'}
                      className="w-9 h-9 flex items-center justify-center text-gray-400 hover:text-white hover:bg-white/10 transition-colors"
                      onClick={()=>{ try{ rfRef.current?.zoomTo?.(1); }catch(_){} }}
                    >
                      <span className="text-xs font-medium">100%</span>
                    </button>
                  </div>
                  
                  {/* 模式切换 */}
                  <div className="bg-slate-900/90 backdrop-blur-sm rounded-lg border border-white/10 shadow-sm flex flex-col overflow-hidden">
                    <button
                      title={isZh? (panMode?'拖拽平移':'切换为拖拽平移') : (panMode?'Pan Mode':'Switch to Pan')}
                      className={`w-9 h-9 flex items-center justify-center transition-colors ${
                        panMode
                          ? 'bg-blue-500/20 text-blue-400'
                          : 'text-gray-400 hover:bg-white/10 hover:text-white'
                      }`}
                      onClick={()=>setPanMode(true)}
                    >
                      <Move className="w-4 h-4"/>
                    </button>
                    <div className="h-px bg-white/10"/>
                    <button
                      title={isZh? (!panMode?'拖拽选择':'切换为拖拽选择') : (!panMode?'Select Mode':'Switch to Select')}
                      className={`w-9 h-9 flex items-center justify-center transition-colors ${
                        !panMode
                          ? 'bg-blue-500/20 text-blue-400'
                          : 'text-gray-400 hover:bg-white/10 hover:text-white'
                      }`}
                      onClick={()=>setPanMode(false)}
                    >
                      <MousePointer className="w-4 h-4"/>
                    </button>
                  </div>
                  
                  {/* 显示控制 */}
                  <div className="bg-slate-900/90 backdrop-blur-sm rounded-lg border border-white/10 shadow-sm flex flex-col overflow-hidden">
                    <button
                      title={isZh?'背景网格':'Toggle Grid'}
                      className={`w-9 h-9 flex items-center justify-center transition-colors ${
                        gridVisible
                          ? 'bg-blue-500/20 text-blue-400'
                          : 'text-gray-400 hover:bg-white/10 hover:text-white'
                      }`}
                      onClick={()=>setGridVisible(v=>!v)}
                    >
                      <GridIcon className="w-4 h-4"/>
                    </button>
                    <div className="h-px bg-white/10"/>
                    <button
                      title={isZh?'缩略图':'Toggle MiniMap'}
                      className={`w-9 h-9 flex items-center justify-center transition-colors ${
                        miniMapOn
                          ? 'bg-blue-500/20 text-blue-400'
                          : 'text-gray-400 hover:bg-white/10 hover:text-white'
                      }`}
                      onClick={()=>setMiniMapOn(v=>!v)}
                    >
                      <PanelsTopLeft className="w-4 h-4"/>
                    </button>
                  </div>
                </div>
                {/* 暗色背景：深色背景 + 点状网格 */}
                <Background
                  gap={20}
                  size={1}
                  color="rgba(255,255,255,0.08)"
                />
                </ReactFlow>
              </div>
            ) : (
              /* 对话视图：展示对话记录（暗色主题） */
              <div className="absolute inset-0 flex flex-col overflow-hidden bg-gray-900" style={{ paddingTop: '3.5rem', paddingBottom: consoleOpen ? '16rem' : '1rem' }}>
                {/* 对话列表区域 */}
                <div className="flex-1 overflow-auto p-4 space-y-3 min-h-0 [&::-webkit-scrollbar]:hidden" style={hideScrollbarStyle}>
                  {aiMessages.length===0 && (
                    <div className="flex items-center justify-center h-full min-h-0">
                      <div className="text-sm text-gray-400 text-center">
                        {isZh? '开始与 AI 讨论你的工作流需求，左侧输入栏发送消息…' : 'Start discussing your workflow with AI. Use the left input to send messages…'}
                      </div>
                    </div>
                  )}
                  {aiMessages.map((m,i)=> (
                    <div key={i} className={`flex ${m.role==='user'?'justify-end':'justify-start'}`}>
                      <div className={`max-w-[70%] text-sm rounded-lg px-4 py-2.5 ${
                        m.role==='user'
                          ? 'bg-blue-600 text-white'
                          : 'bg-gray-800 text-gray-200 border border-gray-700'
                      }`}>
                        <div className="whitespace-pre-wrap break-words">{m.text}</div>
                        <div className={`text-[10px] mt-1 ${
                          m.role==='user' ? 'text-blue-100' : 'text-gray-400'
                        }`}>
                          {new Date(m.ts).toLocaleTimeString()}
                        </div>
                      </div>
                    </div>
                  ))}
                  {aiLoading && (
                    <div className="flex justify-start">
                      <div className="bg-gray-800 text-gray-200 border border-gray-700 rounded-lg px-4 py-2.5 text-sm flex items-center gap-2">
                        <span>{isZh ? 'AI 正在思考...' : 'AI is thinking...'}</span>
                        <span className="inline-block w-2 h-2 bg-gray-400 rounded-full animate-pulse"></span>
                      </div>
                    </div>
                  )}
                  <div ref={chatMessagesEndRef} />
                </div>
              </div>
            )}
          </Card>
          {/* 画布顶部左侧：与"预设"同一水平的 对话/画布 切换（暗色） */}
          <div className="absolute top-2 left-1/2 -translate-x-1/2 z-40 bg-gray-900/90 backdrop-blur border border-gray-700 rounded-full shadow px-2 py-1 flex items-center gap-2">
            <Button size="sm" variant={workspaceView==='chat'?'default':'outline'} onClick={()=>setWorkspaceView('chat')}>{isZh?'对话':'Chat'}</Button>
            <Button size="sm" variant={workspaceView==='canvas'?'default':'outline'} onClick={()=>setWorkspaceView('canvas')}>{isZh?'画布':'Canvas'}</Button>
          </div>
          {/* 原"大纲/查找"已删除 */}
          {/* 布局参数面板（暗色） */}
          {layoutOpen && (
            <div className="absolute top-12 right-3 z-20 bg-gray-900 border border-gray-800 rounded-xl shadow p-3 text-xs space-y-2 w-52">
              <div className="font-medium text-gray-200">{isZh?'布局参数':'Layout Settings'}</div>
              <div className="flex items-center justify-between"><span className="text-gray-400">{isZh?'方向':'Direction'}</span>
                <select className="border border-gray-700 bg-gray-800 rounded px-2 py-1 text-gray-200" value={layoutDir} onChange={e=>setLayoutDir(e.target.value as any)}>
                  <option value="LR">LR</option>
                  <option value="TB">TB</option>
                </select>
              </div>
              <div className="flex items-center justify-between"><span className="text-gray-400">X Gap</span><input className="border border-gray-700 bg-gray-800 rounded px-2 py-1 w-20 text-gray-200" type="number" value={layoutXGap} onChange={e=>setLayoutXGap(parseInt(e.target.value||'0'))}/></div>
              <div className="flex items-center justify-between"><span className="text-gray-400">Y Gap</span><input className="border border-gray-700 bg-gray-800 rounded px-2 py-1 w-20 text-gray-200" type="number" value={layoutYGap} onChange={e=>setLayoutYGap(parseInt(e.target.value||'0'))}/></div>
            </div>
          )}
          {/* 样式工具条面板（暗色） */}
          {styleOpen && (
            <div className="absolute top-12 right-60 z-20 bg-gray-900 border border-gray-800 rounded-xl shadow p-3 text-xs space-y-2 w-[28rem]">
              <div className="font-medium mb-1 text-gray-200">{isZh?'样式工具条':'Style Toolbar'}</div>
              <div className="flex items-center gap-2 flex-nowrap overflow-x-auto">
                <Button size="sm" variant={presetName==='default'?'default':'outline'} onClick={()=>applyPreset('default')}>{isZh?'默认':'Default'}</Button>
                <Button size="sm" variant={presetName==='clean'?'default':'outline'} onClick={()=>applyPreset('clean')}>{isZh?'清爽':'Clean'}</Button>
                <Button size="sm" variant={presetName==='engineering'?'default':'outline'} onClick={()=>applyPreset('engineering')}>{isZh?'工程':'Engineering'}</Button>
                <Button size="sm" variant={presetName==='dark'?'default':'outline'} onClick={()=>applyPreset('dark')}>{isZh?'暗夜':'Dark'}</Button>
                <Button size="sm" variant={presetName==='neon'?'default':'outline'} onClick={()=>applyPreset('neon')}>{isZh?'霓虹':'Neon'}</Button>
                <Button size="sm" variant="outline" onClick={resetStyles}>{isZh?'重置':'Reset'}</Button>
              </div>
              <div className="text-[11px] text-slate-500">{isZh?'背景网格':'Grid'}</div>
              <div className="grid grid-cols-3 gap-2 items-center">
                <label>Gap</label>
                <input className="col-span-2 border rounded px-2 py-1 w-full" type="number" value={gridGap} onChange={(e)=>setGridGap(parseInt(e.target.value||'0')||0)} />
                <label>Size</label>
                <input className="col-span-2 border rounded px-2 py-1 w-full" type="number" value={gridSize} onChange={(e)=>setGridSize(parseInt(e.target.value||'0')||1)} />
                <label>Color</label>
                <input className="col-span-2 border rounded px-2 py-1 w-full" type="color" value={gridColor} onChange={(e)=>setGridColor(e.target.value)} />
                <label>{isZh?'样式':'Pattern'}</label>
                <select className="col-span-2 border rounded px-2 py-1" value={gridPattern} onChange={(e)=>setGridPattern(e.target.value as any)}>
                  <option value="mesh">Mesh</option>
                  <option value="dots">Dots</option>
                  <option value="cross">Cross</option>
                  <option value="diagonal">Diagonal</option>
                </select>
              </div>
              <div className="mt-2 text-[11px] text-slate-500">{isZh?'边样式':'Edge'}</div>
              <div className="grid grid-cols-3 gap-2 items-center">
                <label>{isZh?'粗细':'Width'}</label>
                <input className="col-span-2" type="range" min={1} max={6} value={edgeWidth} onChange={(e)=>setEdgeWidth(parseInt(e.target.value))} />
                <label>{isZh?'颜色':'Color'}</label>
                <input className="col-span-2 border rounded px-2 py-1 w-full" type="color" value={edgeColor} onChange={(e)=>setEdgeColor(e.target.value)} />
                <label>{isZh?'虚线':'Dashed'}</label>
                <input className="col-span-2" type="checkbox" checked={edgeDashed} onChange={(e)=>setEdgeDashed(e.target.checked)} />
                <label>{isZh?'辉光':'Glow'}</label>
                <input className="col-span-2" type="checkbox" checked={edgeGlow} onChange={(e)=>{ setEdgeGlow(e.target.checked); applyEdgeStyle(false); }} />
                <label>{isZh?'模式':'Pattern'}</label>
                <select className="col-span-2 border rounded px-2 py-1" value={edgePattern} onChange={(e)=>{ setEdgePattern(e.target.value as any); applyEdgeStyle(false); }}>
                  <option value="solid">Solid</option>
                  <option value="dash3">3-3</option>
                  <option value="dash8">8-4</option>
                </select>
                <label>{isZh?'箭头':'Arrow'}</label>
                <select className="col-span-2 border rounded px-2 py-1" value={arrowMode} onChange={(e)=>setArrowMode(e.target.value as any)}>
                  <option value="none">{isZh?'无':'None'}</option>
                  <option value="end">{isZh?'末端':'End'}</option>
                  <option value="both">{isZh?'双端':'Both'}</option>
                </select>
              </div>
              <div className="flex gap-2 mt-2">
                <Button size="sm" variant="outline" onClick={()=>applyEdgeStyle(false)}>{isZh?'应用到全部边':'Apply All'}</Button>
                <Button size="sm" variant="outline" onClick={()=>applyEdgeStyle(true)}>{isZh?'应用到选中边':'Apply Selection'}</Button>
              </div>
              <div className="mt-2 text-[11px] text-slate-500">{isZh?'节点卡片':'Node Card'}</div>
              <div className="grid grid-cols-3 gap-2 items-center">
                <label>{isZh?'圆角':'Radius'}</label>
                <select className="col-span-2 border rounded px-2 py-1" value={nodeRadius} onChange={(e)=>setNodeRadius(e.target.value as any)}>
                  <option value="sm">sm</option>
                  <option value="md">md</option>
                  <option value="lg">lg</option>
                </select>
                <label>{isZh?'阴影':'Shadow'}</label>
                <select className="col-span-2 border rounded px-2 py-1" value={nodeShadow} onChange={(e)=>setNodeShadow(e.target.value as any)}>
                  <option value="none">none</option>
                  <option value="sm">sm</option>
                  <option value="md">md</option>
                  <option value="lg">lg</option>
                </select>
                <label>{isZh?'紧凑':'Dense'}</label>
                <input className="col-span-2" type="checkbox" checked={nodeDense} onChange={(e)=>setNodeDense(e.target.checked)} />
              </div>
              <div className="mt-2 text-[11px] text-slate-500">{isZh?'视图':'View'}</div>
              <div className="flex items-center justify-between">
                <div>{isZh?'MiniMap':'MiniMap'}</div>
                <input type="checkbox" checked={miniMapOn} onChange={(e)=>setMiniMapOn(e.target.checked)} />
              </div>
              <div className="flex items-center justify-between">
                <div>{isZh?'网格吸附':'Snap to Grid'}</div>
                <input type="checkbox" checked={snapOn} onChange={(e)=>setSnapOn(e.target.checked)} />
              </div>
            </div>
          )}
          {/* 右键菜单 */}
          {menu.show && (
            <div className="absolute z-30 bg-slate-900 border border-white/10 shadow-2xl shadow-black/50 rounded-lg text-xs" style={{ top: menu.y, left: menu.x }} onMouseLeave={hideMenu}>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdDeleteNode}><Trash2 className="w-3.5 h-3.5"/>{isZh?'删除':'Delete'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdBringFront}><BringToFront className="w-3.5 h-3.5"/>{isZh?'置顶':'Bring to front'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdSendBack}><SendToBack className="w-3.5 h-3.5"/>{isZh?'置底':'Send to back'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdCopyNode}><Copy className="w-3.5 h-3.5"/>{isZh?'复制':'Copy'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdPasteNode}><Boxes className="w-3.5 h-3.5"/>{isZh?'粘贴':'Paste'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer flex items-center gap-2" onClick={cmdToggleLock}><Lock className="w-3.5 h-3.5"/>{isZh?'锁定/解锁':'Lock/Unlock'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={cmdToggleReadOnly}>{isZh?'切换只读':'Toggle ReadOnly'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={cmdEditLabel}>{isZh?'编辑名称':'Edit Label'}</div>
            </div>
          )}
          {edgeMenu.show && (
            <div className="absolute z-30 bg-slate-900 border border-white/10 shadow-2xl shadow-black/50 rounded-lg text-xs" style={{ top: edgeMenu.y, left: edgeMenu.x }} onMouseLeave={hideEdgeMenu}>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={()=>cmdEdgeType('straight')}>{isZh?'直线':'Straight'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={()=>cmdEdgeType('step')}>{isZh?'步进':'Step'}</div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={()=>cmdEdgeType('smoothstep')}>{isZh?'圆角':'Smooth'}</div>
              <div className="px-3 py-2 border-t border-white/10 text-[11px] text-gray-500">{isZh?'颜色':'Color'}</div>
              <div className="flex items-center gap-1 px-3 py-2">
                {['#94a3b8','#2563eb','#10b981','#f59e0b','#ef4444'].map(c => (
                  <div key={c} className="w-4 h-4 rounded-full cursor-pointer border" style={{background:c}} onClick={()=>cmdEdgeColor(c)} />
                ))}
              </div>
              <div className="px-3 py-2 hover:bg-white/5 cursor-pointer" onClick={cmdDeleteEdge}>{isZh?'删除':'Delete'}</div>
            </div>
          )}
        </div>

        {/* 右：属性面板 + 关系面板（暗色主题） */}
        <Card className={`p-0 rounded-xl overflow-hidden transition-all duration-200 ${rightCollapsed ? 'w-[44px]' : 'w-[320px]'} bg-gray-900/90 border-gray-800`}>
          <div className="p-2 border-b border-gray-800 bg-gray-900 flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <ListTree className="w-4 h-4 text-gray-400"/>
              {!rightCollapsed && (
                <div className="flex items-center gap-1">
                  <div className="text-xs font-medium text-gray-200">{isZh ? '属性' : 'Properties'}</div>
                  {selectedNode && (
                    <button
                      onClick={() => setRelationshipPanelOpen(!relationshipPanelOpen)}
                      className={`text-[10px] px-1.5 py-0.5 rounded ${
                        relationshipPanelOpen
                          ? 'bg-blue-500/20 text-blue-400'
                          : 'text-gray-400 hover:bg-white/10 hover:text-white'
                      }`}
                      title={isZh ? '关系面板 (Shift+点击节点)' : 'Relationship Panel (Shift+click node)'}
                    >
                      {isZh ? '关系' : 'Relations'}
                    </button>
                  )}
                </div>
              )}
            </div>
            <Button size="sm" variant="ghost" onClick={()=>setRightCollapsed(v=>!v)} title={isZh? (rightCollapsed?'展开':'最小化') : (rightCollapsed?'Expand':'Collapse')}>
              {rightCollapsed ? <ChevronsLeft className="w-4 h-4"/> : <ChevronsRight className="w-4 h-4"/>}
            </Button>
          </div>
          {!rightCollapsed && (
            <>
              {relationshipPanelOpen && selectedNode ? (
                <RelationshipPanel
                  selectedNodeId={selectedNode.id}
                  nodes={nodes}
                  edges={edges}
                  onNodeClick={(nodeId) => {
                    // 选中节点并聚焦
                    setNodes(nds => nds.map(n => ({
                      ...n,
                      selected: n.id === nodeId
                    })))
                    rfRef.current?.fitView?.({ nodes: [{ id: nodeId }], padding: 0.3 })
                  }}
                />
              ) : (
                <>
              <div className="px-2 py-1 flex items-center gap-1 text-[11px] border-b border-gray-800">
                {(['basic','executor','advanced','help'] as const).map(t => (
                  <div key={t} onClick={()=>setPropTab(t)} className={`px-2 py-1 rounded cursor-pointer ${propTab===t?'bg-blue-600 text-white':'bg-gray-800 text-gray-300'}`}>{
                    t==='basic'?(isZh?'基础':'Basic'):
                    t==='executor'?(isZh?'执行器':'Executor'):
                    t==='advanced'?(isZh?'高级':'Advanced'):(isZh?'帮助':'Help')
                  }</div>
                ))}
              </div>
              <div className="p-3 text-xs text-gray-400 space-y-2">
                {!selectedNode && <div>{isZh?'选择节点以编辑属性（React Flow 版占位）':'Select a node to edit properties (React Flow placeholder)'}</div>}
                {selectedNode && (
                  <>
                    <div className="grid grid-cols-3 gap-2 items-center">
                      <label className="text-[11px] text-slate-500">{isZh?'名称':'Name'}</label>
                      <Input className="col-span-2 h-8" value={nodeLabel} onChange={(e)=>setNodeLabel(e.target.value)} />
                      <label className="text-[11px] text-slate-500">{isZh?'说明':'Desc'}</label>
                      <Input className="col-span-2 h-8" value={nodeDesc} onChange={(e)=>setNodeDesc(e.target.value)} />
                    </div>
                    {((selectedNode as any)?.data?.icon||'task')==='api' && (
                      <div className="grid grid-cols-3 gap-2 items-center">
                        <label className="text-[11px] text-slate-500">API</label>
                        <Input className="col-span-2 h-8" placeholder="https://..." value={apiEndpoint} onChange={(e)=>setApiEndpoint(e.target.value)} />
                      </div>
                    )}
                    {((selectedNode as any)?.data?.icon||'task')==='mcp' && (
                      <div className="grid grid-cols-3 gap-2 items-center">
                        <label className="text-[11px] text-slate-500">MCP Tool</label>
                        <Input className="col-span-2 h-8" placeholder="server.tool" value={mcpTool} onChange={(e)=>setMcpTool(e.target.value)} />
                      </div>
                    )}
                    {/* Schema驱动的配置表单（参考DIFY设计） */}
                    {propTab === 'basic' && (selectedNodeCatalog?.schema || (selectedNode as any)?.data?.schema) && (
                      <div className="space-y-2 border-t pt-2 mt-2">
                        <div className="text-[11px] font-medium text-slate-600 mb-2">
                          {isZh ? '节点配置' : 'Node Configuration'}
                            </div>
                        <SchemaForm
                          schema={selectedNodeCatalog?.schema || (selectedNode as any)?.data?.schema}
                          value={dynamicConfig}
                          onChange={(newConfig) => {
                            setDynamicConfig(newConfig)
                            // 自动保存到节点
                            persistSelectedNodeWithConfig(newConfig)
                          }}
                          availableVariables={availableVariables}
                          currentNodeId={selectedNode?.id}
                          className="text-xs"
                        />
                        {/* Feishu 回调：应用预设到映射 */}
                        {((selectedNode as any)?.data?.type)==='trigger.feishu.callback' && (
                          <div className="flex items-center gap-2 pt-1">
                            <Button size="sm" variant="outline" onClick={applyFeishuMappingPresets}>{isZh?'应用预设到映射':'Apply presets to mappings'}</Button>
                            <Button size="sm" variant="outline" onClick={resetFeishuDefaultMappings}>{isZh?'恢复默认映射':'Reset default mappings'}</Button>
                            {Array.isArray((dynamicConfig as any)?.mappingPresets) && (dynamicConfig as any).mappingPresets.length>0 && <span className="text-[11px] text-slate-500">{isZh?'将预设写入 fieldMappings':'Write presets into fieldMappings'}</span>}
                          </div>
                        )}
                        {/* Weaviate Hybrid 提示 */}
                        {((selectedNode as any)?.data?.type)==='weaviate.query' && (
                          <div className="pt-1 space-y-1">
                            {dynamicConfig?.hybrid && !(((dynamicConfig?.bm25||{})?.query) || ((dynamicConfig?.nearText||{})?.concepts||[])?.length || (Array.isArray(dynamicConfig?.nearVector) && dynamicConfig?.nearVector?.length>0)) && (
                              <div className="text-[12px] text-amber-600">{isZh?'Hybrid 启用但缺少 bm25/nearText/nearVector 任一来源':'Hybrid is on but no bm25/nearText/nearVector provided'}</div>
                            )}
                            {typeof (dynamicConfig?.nearText||{}).alpha === 'number' && ((dynamicConfig?.nearText||{}).alpha < 0 || (dynamicConfig?.nearText||{}).alpha > 1) && (
                              <div className="text-[12px] text-rose-600">alpha must be between 0 and 1</div>
                            )}
                            <div className="pt-1">
                              <Button size="sm" variant="outline" onClick={applyWeaviateHybridExample}>{isZh?'应用 Hybrid 示例配置':'Apply hybrid example'}</Button>
                            </div>
                          </div>
                        )}
                      </div>
                    )}
                    <div className="grid grid-cols-3 gap-2 items-center">
                      <label className="text-[11px] text-slate-500">{isZh?'重试次数':'Retry'}</label>
                      <input className="col-span-2 border rounded px-2 py-1 h-8" type="number" value={retryCount} onChange={(e)=>setRetryCount(parseInt(e.target.value||'0'))} />
                    </div>
                    <div className="pt-1">
                      <Button size="sm" variant="default" onClick={persistSelectedNode}>{isZh?'保存属性':'Save'}</Button>
                    </div>
                  </>
                )}
                <div className="text-[11px] text-slate-500">{isZh?'快速设置图标：':'Quick set icon:'}</div>
                <div className="flex items-center gap-1">
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('task')}><Boxes className="w-3.5 h-3.5 mr-1"/>{isZh?'任务':'Task'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('api')}><Plug className="w-3.5 h-3.5 mr-1"/>{isZh?'API':'API'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('mcp')}><Wrench className="w-3.5 h-3.5 mr-1"/>{isZh?'MCP':'MCP'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('db')}><Database className="w-3.5 h-3.5 mr-1"/>{isZh?'数据库':'DB'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('web')}><Globe className="w-3.5 h-3.5 mr-1"/>{isZh?'网络':'Web'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setSelectedNodeIcon('bot')}><Bot className="w-3.5 h-3.5 mr-1"/>{isZh?'代理':'Agent'}</Button>
                </div>
                <div className="pt-1">
                  <Button size="sm" variant="outline" onClick={toggleSelectedNodeReadOnly}>{isZh?'切换只读':'Toggle ReadOnly'}</Button>
                </div>
              </div>
                </>
              )}
            </>
          )}
        </Card>

        {/* 快速搜索（Cmd/Ctrl+K） */}
        {quickSearchOpen && (
          <QuickSearch
            nodes={nodes}
            onNodeSelect={(nodeId) => {
              setNodes(nds => nds.map(n => ({
                ...n,
                selected: n.id === nodeId
              })))
              rfRef.current?.fitView?.({ nodes: [{ id: nodeId }], padding: 0.3 })
              setQuickSearchOpen(false)
            }}
            onClose={() => setQuickSearchOpen(false)}
          />
        )}

        {/* 变量监视器（画布底部） */}
        {variableMonitorOpen && (
          <div className="absolute bottom-0 left-0 right-0 h-64 z-30 border-t border-white/10 bg-slate-900 shadow-lg">
            <VariableMonitor
              nodes={nodes}
              edges={edges}
              onVariableChange={(variableId, value) => {
                console.log('Variable changed:', variableId, value)
                // TODO: 更新变量值并触发重新渲染
              }}
            />
            <button
              onClick={() => setVariableMonitorOpen(false)}
              className="absolute top-2 right-2 w-6 h-6 rounded-full bg-white/5 hover:bg-white/10 flex items-center justify-center text-gray-400 hover:text-white"
            >
              ×
            </button>
          </div>
        )}

        {/* 变量监视器切换按钮（右下角，MiniMap上方） */}
        <button
          onClick={() => setVariableMonitorOpen(!variableMonitorOpen)}
          className={`absolute bottom-3 right-3 z-20 w-10 h-10 rounded-lg border shadow-sm flex items-center justify-center transition-colors ${
            variableMonitorOpen
              ? 'bg-blue-500/10 text-blue-400 border-blue-500/20'
              : 'bg-slate-900/90 text-gray-400 border-white/10 hover:bg-white/5 hover:text-white'
          }`}
          title={isZh ? '变量监视器 (Ctrl+K 搜索)' : 'Variable Monitor (Ctrl+K to search)'}
        >
          <Eye className="w-5 h-5" />
        </button>

        {/* 底部运行台（暗色主题） */}
        {consoleOpen && (
          <Card className="absolute left-3 right-3 bottom-3 p-3 rounded-xl border border-gray-800 bg-gray-900/95 backdrop-blur max-h-56 overflow-auto z-30">
            <div className="text-xs font-medium mb-2 flex items-center justify-between text-gray-200">
              <span>{isZh?'运行台':'Run Console'} · {runId||'-'}</span>
              <Button size="sm" variant="outline" onClick={()=>setConsoleOpen(false)}>X</Button>
            </div>
            <div className="text-[12px] space-y-1">
              {events.map((e,i)=> (
                <div key={i} className={`${e.level==='error'?'text-rose-400': e.level==='success'?'text-emerald-400':'text-gray-400'}`}>{new Date(e.ts).toLocaleTimeString()} - {e.msg}</div>
              ))}
            </div>
          </Card>
        )}
      </div>

    </div>
    </ReactFlowProvider>
    {/* 通用确认对话框 */}
    <Dialog open={confirmOpen} onOpenChange={setConfirmOpen}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{confirmTitle}</DialogTitle>
          <DialogDescription>{confirmDesc}</DialogDescription>
        </DialogHeader>
        <div className="flex items-center space-x-2">
          <input
            type="checkbox"
            id="dontAsk"
            checked={confirmDontAsk}
            onChange={(e) => setConfirmDontAsk(e.target.checked)}
          />
          <label htmlFor="dontAsk" className="text-sm">
            {isZh?'本次不再提示':'Do not ask again'}
          </label>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={handleConfirmCancel}>
            {isZh?'取消':'Cancel'}
          </Button>
          <Button onClick={handleConfirmDo}>
            {isZh?'确认':'Confirm'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
    </>
  );
}


