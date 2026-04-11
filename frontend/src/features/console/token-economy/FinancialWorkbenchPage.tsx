import { useState, useEffect, useRef } from 'react';
import { Button } from '../../../components/ui/button';
import {
  Monitor,
  Tablet,
  Smartphone,
  Settings,
  MessageCircle,
  Globe,
  Terminal,
  Brain,
  Layers,
  Paperclip,
  Send,
  Plus,
  Minus,
  Edit,
  ChevronDown,
  FolderOpen,
  Database,
  GitBranch,
  ArrowUpRight,
  Sparkles,
  Activity,
  Zap,
  TrendingUp,
  Target,
  Workflow,
  ChevronRight,
  BarChart3,
  LineChart,
  CandlestickChart,
  PieChart,
  Wallet,
  Coins,
  ArrowRightLeft,
  Calculator,
  Clock,
  History,
  Play,
  Pause,
  RotateCcw,
  Download,
  Upload,
  FileText,
  Bot,
  Shield,
  AlertTriangle,
  CheckCircle2,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { useLanguage } from '../../../context/LanguageContext';
import { listProjects } from '../../../services/workspace';
import { listAgents, type Agent as AgentType } from '../../../services/agents';
import { useQuery } from '@tanstack/react-query';

// Import components
import BrowserViewport from '../workspace/components/BrowserViewport';
import { useToast } from '@/hooks/use-toast';

// Animation Components
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// Status Badge Component
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

// Project Interface
interface Project {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'inactive' | 'archived';
  lastModified: string;
  previewUrl: string;
  devPort: number;
  buildPath: string;
  color: string;
  icon: string;
}

// AI Agent Interface
type Agent = AgentType;

// Mock Projects (as fallback) - 金融策略项目
const mockProjects: Project[] = [
  {
    id: 'strat-1',
    name: '多因子量化策略',
    description: '基于价值、动量、质量因子的多因子选股策略',
    status: 'active',
    lastModified: '2小时前',
    previewUrl: 'http://localhost:3000/strategy/strat-1',
    devPort: 3000,
    buildPath: '/dist',
    color: 'blue',
    icon: '📈'
  },
  {
    id: 'strat-2',
    name: 'CTA趋势跟踪',
    description: '商品期货趋势跟踪策略，基于均线突破',
    status: 'active',
    lastModified: '1天前',
    previewUrl: 'http://localhost:3001/strategy/strat-2',
    devPort: 3001,
    buildPath: '/dist',
    color: 'green',
    icon: '📊'
  },
  {
    id: 'strat-3',
    name: '套利策略组合',
    description: '期现套利与跨期套利策略组合',
    status: 'inactive',
    lastModified: '3天前',
    previewUrl: 'http://localhost:3002/strategy/strat-3',
    devPort: 3002,
    buildPath: '/dist',
    color: 'purple',
    icon: '⚡'
  },
  {
    id: 'strat-4',
    name: '高频做市策略',
    description: '基于订单簿的高频做市策略',
    status: 'active',
    lastModified: '5小时前',
    previewUrl: 'http://localhost:3003/strategy/strat-4',
    devPort: 3003,
    buildPath: '/dist',
    color: 'orange',
    icon: '🔥'
  }
];

// Mock Agents (as fallback) - 金融AI代理
const mockAgents: Agent[] = [
  {
    id: 'agent-quant-1',
    name: '量化策略师',
    description: '多因子策略生成与回测助手',
    type: 'code',
    model: 'gpt-4-turbo',
    status: 'online',
    capabilities: ['策略生成', '回测优化', '风险分析'],
    last_active: '刚刚',
    avatar: '📈',
    color: 'blue'
  },
  {
    id: 'agent-macro-1',
    name: '宏观分析师',
    description: '宏观事件与市场因子分析专家',
    type: 'analysis',
    model: 'claude-3',
    status: 'online',
    capabilities: ['宏观分析', '事件研究', '情绪分析'],
    last_active: '5分钟前',
    avatar: '🌐',
    color: 'green'
  },
  {
    id: 'agent-risk-1',
    name: '风控官',
    description: '风险评估与仓位管理专家',
    type: 'analysis',
    model: 'gpt-4',
    status: 'online',
    capabilities: ['VaR计算', '压力测试', '回撤控制'],
    last_active: '1分钟前',
    avatar: '🛡️',
    color: 'red'
  },
  {
    id: 'agent-exec-1',
    name: '执行交易员',
    description: '交易执行与算法订单优化',
    type: 'automation',
    model: 'gpt-3.5',
    status: 'busy',
    capabilities: ['TWAP/VWAP', '滑点控制', '冲击成本'],
    last_active: '2分钟前',
    avatar: '⚡',
    color: 'purple'
  },
  {
    id: 'agent-data-1',
    name: '数据工程师',
    description: '数据清洗与特征工程助手',
    type: 'code',
    model: 'claude-3',
    status: 'online',
    capabilities: ['数据清洗', '特征工程', '数据验证'],
    last_active: '10分钟前',
    avatar: '🔧',
    color: 'yellow'
  }
];

// Mock Portfolio Data
const mockPortfolio = {
  totalValue: 1256789.45,
  totalReturn: 12.34,
  dayReturn: 2.15,
  positions: [
    { symbol: 'AAPL', name: 'Apple Inc.', quantity: 100, price: 182.50, value: 18250, return: 15.2 },
    { symbol: 'MSFT', name: 'Microsoft', quantity: 50, price: 380.25, value: 19012.50, return: 8.5 },
    { symbol: 'GOOGL', name: 'Alphabet', quantity: 30, price: 142.30, value: 4269, return: -2.1 },
    { symbol: 'TSLA', name: 'Tesla', quantity: 80, price: 238.45, value: 19076, return: 22.3 },
  ]
};

// Mock Market Data
const mockMarketData = [
  { symbol: 'SPY', name: 'S&P 500', price: 485.20, change: 1.25, changePercent: 0.26 },
  { symbol: 'QQQ', name: 'Nasdaq 100', price: 412.35, change: 2.15, changePercent: 0.52 },
  { symbol: 'IWM', name: 'Russell 2000', price: 198.45, change: -0.85, changePercent: -0.43 },
  { symbol: 'VIX', name: 'Volatility Index', price: 14.25, change: -0.45, changePercent: -3.06 },
];

// Mock Backtest Results
const mockBacktests = [
  { id: 1, name: '多因子策略_2024Q1', status: 'completed', sharpe: 1.85, return: 15.2, maxDrawdown: -8.5, date: '2小时前' },
  { id: 2, name: 'CTA趋势_回测', status: 'running', sharpe: 0, return: 0, maxDrawdown: 0, date: '进行中' },
  { id: 3, name: '套利组合_优化', status: 'completed', sharpe: 2.12, return: 8.7, maxDrawdown: -3.2, date: '1天前' },
];

export default function FinancialWorkbenchPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();

  // Fetch project list
  const { data: projectsData } = useQuery({
    queryKey: ['financial-workbench-projects'],
    queryFn: async () => {
      try {
        const resp = await listProjects(1, 50);
        return resp.items.map((p: any) => ({
          id: p.id,
          name: p.name,
          description: p.description || '',
          status: (p.status || 'active') as any,
          lastModified: p.updated_at || p.created_at || '',
          previewUrl: '',
          devPort: 0,
          buildPath: '',
          color: 'blue',
          icon: '📈',
        }));
      } catch {
        return mockProjects;
      }
    },
  });

  // Fetch AI agents list
  const { data: agentsData } = useQuery({
    queryKey: ['financial-workbench-agents'],
    queryFn: async () => {
      try {
        const agents = await listAgents();
        return agents.map((a: any) => ({
          ...a,
          type: a.type || 'chat',
          status: a.status || 'offline',
          capabilities: a.capabilities || [],
          lastActive: a.lastActive || '',
          avatar: a.avatar || '🤖',
          color: a.color || 'blue',
        }));
      } catch {
        return mockAgents;
      }
    },
  });

  const projects = projectsData || mockProjects;
  const agents = agentsData || mockAgents;

  // State management
  const [currentProject, setCurrentProject] = useState<Project | null>(projects[0] || null);
  const [error, setError] = useState<string | null>(null);
  const [currentAgent, setCurrentAgent] = useState<Agent | null>(agents[0] || null);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [workspaceMode, setWorkspaceMode] = useState<'strategy' | 'market' | 'backtest' | 'trade'>('strategy');
  const [sidebarMode, setSidebarMode] = useState<'agents' | 'workflows' | 'knowledge'>('agents');
  const [devToolsOpen, setDevToolsOpen] = useState(false);
  const [currentDevice, setCurrentDevice] = useState<'desktop' | 'tablet' | 'mobile'>('desktop');
  const [projectDropdownOpen, setProjectDropdownOpen] = useState(false);
  const [activeBacktest, setActiveBacktest] = useState<number | null>(null);
  const projectDropdownRef = useRef<HTMLDivElement>(null);

  // Update current project/agent when data loads
  useEffect(() => {
    if (projects.length > 0 && !currentProject) {
      setCurrentProject(projects[0]);
    }
  }, [projects, currentProject]);

  useEffect(() => {
    if (agents.length > 0 && !currentAgent) {
      setCurrentAgent(agents[0]);
    }
  }, [agents, currentAgent]);

  // Close dropdown when clicking outside
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (projectDropdownRef.current && !projectDropdownRef.current.contains(event.target as Node)) {
        setProjectDropdownOpen(false);
      }
    };

    if (projectDropdownOpen) {
      document.addEventListener('mousedown', handleClickOutside);
    }

    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, [projectDropdownOpen]);

  // Error handling
  if (error) return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 p-6 flex items-center justify-center">
      <GlassCard className="p-8 text-center">
        <div className="text-red-400 text-lg">{error}</div>
      </GlassCard>
    </div>
  );

  // Workspace mode switch
  const handleWorkspaceModeSwitch = (mode: 'strategy' | 'market' | 'backtest' | 'trade') => {
    setWorkspaceMode(mode);
  };

  // Sidebar mode switch
  const handleSidebarModeSwitch = (mode: 'agents' | 'workflows' | 'knowledge') => {
    setSidebarMode(mode);
  };

  // AI agent switch
  const handleAgentSwitch = (agent: Agent) => {
    setCurrentAgent(agent);
    toast({
      title: isZh ? '已切换AI代理' : 'Agent Switched',
      description: `${agent.name} - ${agent.description}`,
    });
  };

  // Project switch
  const handleProjectSwitch = (project: Project) => {
    setCurrentProject(project);
    setProjectDropdownOpen(false);
    toast({
      title: isZh ? '已切换策略项目' : 'Strategy Project Switched',
      description: project.name,
    });
  };

  // Run backtest
  const handleRunBacktest = () => {
    toast({
      title: isZh ? '开始回测' : 'Starting Backtest',
      description: isZh ? '正在运行策略回测...' : 'Running strategy backtest...',
    });
  };

  // New strategy
  const handleNewStrategy = () => {
    toast({
      title: isZh ? '新建策略' : 'New Strategy',
      description: isZh ? '创建新的量化策略项目' : 'Creating new quantitative strategy project',
    });
  };

  // Deploy strategy
  const handleDeployStrategy = () => {
    toast({
      title: isZh ? '部署策略' : 'Deploy Strategy',
      description: isZh ? '正在部署策略到生产环境...' : 'Deploying strategy to production...',
    });
  };

  return (
    <div className="h-full flex flex-col bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 overflow-hidden">
      {/* Header */}
      <FadeIn>
        <div className="px-6 py-4 border-b border-white/10 flex-shrink-0">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                <BarChart3 className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? '金融工作台' : 'Financial Workbench'}
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  {isZh ? 'AI驱动的量化金融分析与策略开发平台' : 'AI-powered quantitative finance analysis and strategy development platform'}
                </p>
              </div>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                onClick={() => handleWorkspaceModeSwitch('market')}
              >
                <TrendingUp className="w-4 h-4 mr-2" />
                {isZh ? '市场数据' : 'Market Data'}
              </Button>
              <Button
                variant="outline"
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                onClick={handleRunBacktest}
              >
                <Play className="w-4 h-4 mr-2" />
                {isZh ? '运行回测' : 'Run Backtest'}
              </Button>
              <Button
                className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
                onClick={handleNewStrategy}
              >
                <Sparkles className="w-4 h-4 mr-2" />
                {isZh ? '新建策略' : 'New Strategy'}
              </Button>
            </div>
          </div>
        </div>
      </FadeIn>

      {/* Main Content Area */}
      <div className="flex-1 flex overflow-hidden min-h-0 px-6 py-4">
        {/* Sidebar */}
        <FadeIn delay={0.1}>
          <GlassCard className={`${sidebarCollapsed ? 'w-16' : 'w-80'} flex flex-col mr-6`} hover={false}>
            {/* Project Selector - Top */}
            <div className="p-4 border-b border-white/10">
              <div className="relative" ref={projectDropdownRef}>
                <Button
                  variant="outline"
                  className="w-full justify-between h-10 bg-white/5 border-white/10 text-white hover:bg-white/10 hover:text-white"
                  onClick={() => setProjectDropdownOpen(!projectDropdownOpen)}
                >
                  <div className="flex items-center space-x-2">
                    <FolderOpen className="w-4 h-4 text-blue-400" />
                    {!sidebarCollapsed && (
                      <span className="text-sm font-medium truncate">
                        {currentProject?.name || (isZh ? '选择策略项目' : 'Select Strategy')}
                      </span>
                    )}
                  </div>
                  {!sidebarCollapsed && <ChevronDown className="w-4 h-4" />}
                </Button>

                {/* Project Dropdown Menu */}
                {projectDropdownOpen && !sidebarCollapsed && (
                  <div className="absolute top-full left-0 right-0 mt-1 bg-slate-900 border border-white/10 rounded-xl shadow-xl z-50 backdrop-blur-xl">
                    <div className="py-1">
                      {projects.map((project) => (
                        <button
                          key={project.id}
                          className="w-full px-3 py-2 text-left hover:bg-white/5 flex items-center space-x-2 transition-colors"
                          onClick={() => handleProjectSwitch(project)}
                        >
                          <div
                            className="w-3 h-3 rounded-full"
                            style={{ backgroundColor: project.color }}
                          />
                          <div className="flex-1 min-w-0">
                            <div className="text-sm font-medium text-white truncate">
                              {project.name}
                            </div>
                            <div className="text-xs text-gray-500 truncate">
                              {project.description}
                            </div>
                          </div>
                          {currentProject?.id === project.id && (
                            <div className="w-2 h-2 bg-blue-500 rounded-full" />
                          )}
                        </button>
                      ))}
                      <div className="border-t border-white/10 mt-1 pt-1">
                        <button
                          className="w-full px-3 py-2 text-left hover:bg-white/5 flex items-center space-x-2 text-blue-400 transition-colors"
                          onClick={handleNewStrategy}
                        >
                          <Plus className="w-4 h-4" />
                          <span className="text-sm font-medium">
                            {isZh ? '新建策略项目' : 'New Strategy Project'}
                          </span>
                        </button>
                      </div>
                    </div>
                  </div>
                )}
              </div>
            </div>

            {/* Sidebar Mode Switch Buttons - Horizontal */}
            <div className="p-4 border-b border-white/10">
              <div className="flex space-x-1">
                <Button
                  variant={sidebarMode === 'agents' ? 'default' : 'outline'}
                  size="sm"
                  className={`flex-1 ${sidebarMode === 'agents' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                  onClick={() => handleSidebarModeSwitch('agents')}
                >
                  <Brain className="w-4 h-4" />
                  {!sidebarCollapsed && <span className="ml-1">{isZh ? 'AI代理' : 'AI'}</span>}
                </Button>

                <Button
                  variant={sidebarMode === 'workflows' ? 'default' : 'outline'}
                  size="sm"
                  className={`flex-1 ${sidebarMode === 'workflows' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                  onClick={() => handleSidebarModeSwitch('workflows')}
                >
                  <GitBranch className="w-4 h-4" />
                  {!sidebarCollapsed && <span className="ml-1">{isZh ? '工作流' : 'Flow'}</span>}
                </Button>

                <Button
                  variant={sidebarMode === 'knowledge' ? 'default' : 'outline'}
                  size="sm"
                  className={`flex-1 ${sidebarMode === 'knowledge' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                  onClick={() => handleSidebarModeSwitch('knowledge')}
                >
                  <Database className="w-4 h-4" />
                  {!sidebarCollapsed && <span className="ml-1">{isZh ? '知识库' : 'KB'}</span>}
                </Button>
              </div>
            </div>

            {/* Current Mode Content Area */}
            <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
              {sidebarMode === 'agents' && (
                <div className="space-y-3">
                  {/* Action Button Bar */}
                  <div className="flex items-center justify-between">
                    <h3 className="text-sm font-medium text-white">
                      {isZh ? '金融AI代理' : 'Financial AI Agents'}
                    </h3>
                    <div className="flex items-center space-x-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 w-7 p-0 hover:bg-emerald-500/20 hover:text-emerald-400"
                        title={isZh ? '新建AI代理' : 'New AI Agent'}
                      >
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>

                  {/* AI Agent List */}
                  <div className="space-y-2">
                    {agents.map((agent) => (
                      <div
                        key={agent.id}
                        className={`group p-3 rounded-xl cursor-pointer transition-all ${
                          currentAgent?.id === agent.id
                            ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 border border-blue-500/30'
                            : 'bg-white/5 hover:bg-white/10 border border-transparent'
                        }`}
                        onClick={() => handleAgentSwitch(agent)}
                      >
                        <div className="flex items-center space-x-3">
                          <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white text-sm font-medium">
                            {agent.avatar || agent.name.charAt(0)}
                          </div>
                          <div className="flex-1 min-w-0">
                            <div className="text-sm font-medium text-white truncate">{agent.name}</div>
                            <div className="text-xs text-gray-500 truncate">{agent.description}</div>
                          </div>
                          <div className="flex items-center space-x-1">
                            <div className={`w-2 h-2 rounded-full ${
                              agent.status === 'online' ? 'bg-emerald-500' : 'bg-gray-500'
                            }`} />

                            {/* Edit Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                              title={isZh ? '编辑AI代理' : 'Edit AI Agent'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Edit agent:', agent.id);
                              }}
                            >
                              <Edit className="w-3 h-3" />
                            </Button>

                            {/* Delete Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                              title={isZh ? '删除AI代理' : 'Delete AI Agent'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Delete agent:', agent.id);
                              }}
                            >
                              <Minus className="w-3 h-3" />
                            </Button>
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {sidebarMode === 'workflows' && (
                <div className="space-y-3">
                  {/* Action Button Bar */}
                  <div className="flex items-center justify-between">
                    <h3 className="text-sm font-medium text-white">
                      {isZh ? '策略工作流' : 'Strategy Workflows'}
                    </h3>
                    <div className="flex items-center space-x-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 w-7 p-0 hover:bg-emerald-500/20 hover:text-emerald-400"
                        title={isZh ? '新建工作流' : 'New Workflow'}
                      >
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>

                  {/* Workflow List */}
                  <div className="space-y-2">
                    {[
                      { id: 1, name: isZh ? '数据获取 -> 特征工程 -> 模型训练' : 'Data -> Features -> Train', status: 'running', executions: 15, lastRun: isZh ? '2分钟前' : '2 min ago' },
                      { id: 2, name: isZh ? '每日收盘数据更新' : 'Daily Close Update', status: 'completed', executions: 8, lastRun: isZh ? '1小时前' : '1 hour ago' },
                      { id: 3, name: isZh ? '风险预警监控' : 'Risk Alert Monitor', status: 'failed', executions: 3, lastRun: isZh ? '3小时前' : '3 hours ago' }
                    ].map((workflow) => (
                      <div key={workflow.id} className="group p-3 bg-white/5 rounded-xl hover:bg-white/10 transition-all border border-transparent hover:border-white/10">
                        <div className="flex items-center justify-between mb-2">
                          <div className="text-sm font-medium text-white">{workflow.name}</div>
                          <div className="flex items-center space-x-1">
                            <div className={`px-2 py-1 rounded-full text-xs ${
                              workflow.status === 'running' ? 'bg-emerald-500/20 text-emerald-400' :
                              workflow.status === 'completed' ? 'bg-blue-500/20 text-blue-400' :
                              'bg-red-500/20 text-red-400'
                            }`}>
                              {workflow.status === 'running' ? (isZh ? '运行中' : 'Running') :
                               workflow.status === 'completed' ? (isZh ? '已完成' : 'Completed') :
                               (isZh ? '失败' : 'Failed')}
                            </div>

                            {/* Edit Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                              title={isZh ? '编辑工作流' : 'Edit Workflow'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Edit workflow:', workflow.id);
                              }}
                            >
                              <Edit className="w-3 h-3" />
                            </Button>

                            {/* Delete Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                              title={isZh ? '删除工作流' : 'Delete Workflow'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Delete workflow:', workflow.id);
                              }}
                            >
                              <Minus className="w-3 h-3" />
                            </Button>
                          </div>
                        </div>
                        <div className="text-xs text-gray-500">
                          {isZh ? '执行次数' : 'Executions'}: {workflow.executions} | {isZh ? '最后运行' : 'Last run'}: {workflow.lastRun}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {sidebarMode === 'knowledge' && (
                <div className="space-y-3">
                  {/* Action Button Bar */}
                  <div className="flex items-center justify-between">
                    <h3 className="text-sm font-medium text-white">
                      {isZh ? '金融知识库' : 'Financial Knowledge'}
                    </h3>
                    <div className="flex items-center space-x-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 w-7 p-0 hover:bg-emerald-500/20 hover:text-emerald-400"
                        title={isZh ? '上传文件' : 'Upload File'}
                      >
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>

                  {/* Upload Area */}
                  <div className="border-2 border-dashed border-white/20 rounded-xl p-4 text-center hover:border-white/40 transition-colors cursor-pointer bg-white/5">
                    <div className="text-gray-400 mb-2">
                      {isZh ? '上传研究报告/数据' : 'Upload Research/Data'}
                    </div>
                    <div className="text-xs text-gray-500">
                      {isZh ? '支持 PDF, CSV, Excel, Python' : 'Supports PDF, CSV, Excel, Python'}
                    </div>
                  </div>

                  {/* Uploaded Files List */}
                  <div className="space-y-2">
                    {[
                      { id: 1, name: isZh ? '量化投资策略报告.pdf' : 'Quant Strategy Report.pdf', size: '2.3MB', uploadTime: isZh ? '1天前' : '1 day ago' },
                      { id: 2, name: isZh ? '历史行情数据.csv' : 'Historical Data.csv', size: '15.8MB', uploadTime: isZh ? '2天前' : '2 days ago' },
                      { id: 3, name: isZh ? '因子分析 notebook.ipynb' : 'Factor Analysis.ipynb', size: '456KB', uploadTime: isZh ? '3天前' : '3 days ago' }
                    ].map((file) => (
                      <div key={file.id} className="group p-3 bg-white/5 rounded-xl hover:bg-white/10 transition-all border border-transparent hover:border-white/10">
                        <div className="flex items-center justify-between">
                          <div className="flex-1 min-w-0">
                            <div className="text-sm font-medium text-white truncate">{file.name}</div>
                            <div className="text-xs text-gray-500">
                              {file.size} | {file.uploadTime}
                            </div>
                          </div>

                          <div className="flex items-center space-x-1">
                            {/* Edit Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                              title={isZh ? '编辑文件' : 'Edit File'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Edit file:', file.id);
                              }}
                            >
                              <Edit className="w-3 h-3" />
                            </Button>

                            {/* Delete Button */}
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                              title={isZh ? '删除文件' : 'Delete File'}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log('Delete file:', file.id);
                              }}
                            >
                              <Minus className="w-3 h-3" />
                            </Button>
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Input Area - Fixed at Bottom of Sidebar */}
            <div className="border-t border-white/10 p-2 bg-transparent flex-shrink-0">
              <div className="relative h-32">
                <textarea
                  placeholder={isZh ? '向AI代理描述你的策略需求...' : 'Describe your strategy requirements to AI agent...'}
                  className="w-full h-full px-4 py-4 pr-20 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:bg-white/10 resize-none transition-all duration-200 text-white placeholder:text-gray-500"
                  style={{ minHeight: '120px', maxHeight: '100%' }}
                />

                {/* Right Function Buttons */}
                <div className="absolute right-2 bottom-2 flex items-center space-x-1">
                  {/* Attachment Upload Button */}
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-8 w-8 p-0 hover:bg-white/10 rounded-full"
                    title={isZh ? '上传附件' : 'Upload Attachment'}
                  >
                    <Paperclip className="w-4 h-4 text-gray-400" />
                  </Button>

                  {/* Send Button */}
                  <Button
                    size="sm"
                    className="h-8 w-8 p-0 rounded-full bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600"
                  >
                    <Send className="w-4 h-4 text-white" />
                  </Button>
                </div>
              </div>
            </div>
          </GlassCard>
        </FadeIn>

        {/* Main Workspace */}
        <FadeIn delay={0.2}>
          <GlassCard className="flex-1 relative min-h-0" hover={false}>
            {/* Workspace Mode Switch - Fixed on Right */}
            <div className="absolute top-4 right-4 z-10">
              <div className="flex flex-col space-y-2">
                {/* Mode Switch Buttons */}
                <div className="flex items-center space-x-1 bg-slate-900/80 border border-white/10 rounded-xl shadow-lg p-1 backdrop-blur-xl">
                  <Button
                    variant={workspaceMode === 'strategy' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => handleWorkspaceModeSwitch('strategy')}
                    className={`h-8 px-3 rounded-lg ${workspaceMode === 'strategy' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}`}
                  >
                    <Brain className="w-4 h-4 mr-1" />
                    {isZh ? '策略开发' : 'Strategy'}
                  </Button>
                  <Button
                    variant={workspaceMode === 'market' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => handleWorkspaceModeSwitch('market')}
                    className={`h-8 px-3 rounded-lg ${workspaceMode === 'market' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}`}
                  >
                    <LineChart className="w-4 h-4 mr-1" />
                    {isZh ? '市场数据' : 'Market'}
                  </Button>
                  <Button
                    variant={workspaceMode === 'backtest' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => handleWorkspaceModeSwitch('backtest')}
                    className={`h-8 px-3 rounded-lg ${workspaceMode === 'backtest' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}`}
                  >
                    <RotateCcw className="w-4 h-4 mr-1" />
                    {isZh ? '回测中心' : 'Backtest'}
                  </Button>
                  <Button
                    variant={workspaceMode === 'trade' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => handleWorkspaceModeSwitch('trade')}
                    className={`h-8 px-3 rounded-lg ${workspaceMode === 'trade' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}`}
                  >
                    <ArrowRightLeft className="w-4 h-4 mr-1" />
                    {isZh ? '交易执行' : 'Trade'}
                  </Button>
                </div>
              </div>
            </div>

            {/* Content based on mode */}
            {workspaceMode === 'strategy' && (
              <div className="absolute inset-0 flex flex-col">
                {/* Strategy Development Mode */}
                <div className="flex-1 flex flex-col min-h-0">
                  {/* Strategy Info Bar */}
                  <div className="border-b border-white/10 p-4 bg-gradient-to-r from-blue-500/10 to-purple-500/10">
                    <div className="flex items-center space-x-3">
                      <div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white text-lg font-bold">
                        {currentAgent?.avatar || '🤖'}
                      </div>
                      <div>
                        <div className="text-lg font-semibold text-white">
                          {currentAgent?.name || (isZh ? 'AI策略助手' : 'AI Strategy Assistant')}
                        </div>
                        <div className="text-sm text-gray-400">
                          {currentAgent?.description || (isZh ? '智能策略开发与优化助手' : 'Intelligent strategy development assistant')}
                        </div>
                      </div>
                      <div className="ml-auto flex items-center space-x-2">
                        <div className="w-2 h-2 bg-emerald-500 rounded-full animate-pulse"></div>
                        <span className="text-xs text-gray-500">
                          {currentAgent?.status === 'online' ? (isZh ? '在线' : 'Online') : (isZh ? '离线' : 'Offline')}
                        </span>
                      </div>
                    </div>
                  </div>

                  {/* Strategy Chat Record Area */}
                  <div className="flex-1 p-6 overflow-y-auto scrollbar-invisible min-h-0">
                    <div className="max-w-4xl mx-auto">
                      <div className="space-y-6">
                        {/* AI Welcome Message */}
                        <div className="flex items-start space-x-3">
                          <div className="w-8 h-8 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white text-sm font-bold">
                            {currentAgent?.avatar || '🤖'}
                          </div>
                          <div className="bg-white/5 rounded-xl p-4 shadow-sm max-w-2xl border border-white/10">
                            <p className="text-gray-200">
                              {isZh
                                ? `你好！我是${currentAgent?.name || '你的AI策略助手'}。我可以帮助你开发和优化量化交易策略。请告诉我你的策略需求，比如因子选择、回测参数或风险管理设置。`
                                : `Hello! I'm ${currentAgent?.name || 'your AI strategy assistant'}. I can help you develop and optimize quantitative trading strategies. Tell me your strategy requirements, such as factor selection, backtest parameters, or risk management settings.`}
                            </p>
                            <div className="text-xs text-gray-500 mt-2">
                              {isZh ? '刚刚' : 'Just now'}
                            </div>
                          </div>
                        </div>

                        {/* Example User Request */}
                        <div className="flex items-start space-x-3 justify-end">
                          <div className="bg-gradient-to-r from-blue-500 to-purple-500 rounded-xl p-4 shadow-sm max-w-2xl">
                            <p className="text-white">
                              {isZh ? '帮我设计一个基于动量和价值的双因子选股策略，回测区间2020-2024年' : 'Help me design a dual-factor stock selection strategy based on momentum and value, backtest period 2020-2024'}
                            </p>
                            <div className="text-xs text-blue-100 mt-2">
                              {isZh ? '1分钟前' : '1 minute ago'}
                            </div>
                          </div>
                          <div className="w-8 h-8 bg-white/10 rounded-full flex items-center justify-center text-white text-sm font-medium">
                            {isZh ? '我' : 'Me'}
                          </div>
                        </div>

                        {/* AI Task Assignment Response */}
                        <div className="flex items-start space-x-3">
                          <div className="w-8 h-8 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white text-sm font-bold">
                            {currentAgent?.avatar || '🤖'}
                          </div>
                          <div className="bg-white/5 rounded-xl p-4 shadow-sm max-w-2xl border border-white/10">
                            <p className="text-gray-200 mb-3">
                              {isZh ? '好的！我来为你设计这个双因子策略。我将分以下几步完成：' : 'Great! I\'ll design this dual-factor strategy for you. I\'ll complete it in the following steps:'}
                            </p>
                            <div className="space-y-2">
                              <div className="flex items-center space-x-2 text-sm">
                                <div className="w-6 h-6 bg-purple-500/20 rounded-full flex items-center justify-center">
                                  <span className="text-purple-400 text-xs font-bold">1</span>
                                </div>
                                <span className="text-gray-300">
                                  {isZh ? '定义动量因子（12个月收益率）和价值因子（PB比率）' : 'Define momentum factor (12-month return) and value factor (PB ratio)'}
                                </span>
                                <CheckCircle2 className="w-4 h-4 text-emerald-500" />
                              </div>
                              <div className="flex items-center space-x-2 text-sm">
                                <div className="w-6 h-6 bg-blue-500/20 rounded-full flex items-center justify-center">
                                  <span className="text-blue-400 text-xs font-bold">2</span>
                                </div>
                                <span className="text-gray-300">
                                  {isZh ? '构建股票筛选逻辑和打分系统' : 'Build stock screening logic and scoring system'}
                                </span>
                                <CheckCircle2 className="w-4 h-4 text-emerald-500" />
                              </div>
                              <div className="flex items-center space-x-2 text-sm">
                                <div className="w-6 h-6 bg-orange-500/20 rounded-full flex items-center justify-center">
                                  <span className="text-orange-400 text-xs font-bold">3</span>
                                </div>
                                <span className="text-gray-300">
                                  {isZh ? '设置回测参数和交易成本' : 'Set backtest parameters and trading costs'}
                                </span>
                                <div className="w-2 h-2 bg-yellow-500 rounded-full animate-pulse"></div>
                              </div>
                            </div>
                            <div className="text-xs text-gray-500 mt-3">
                              {isZh ? '正在生成策略代码...' : 'Generating strategy code...'}
                            </div>
                          </div>
                        </div>

                        {/* Strategy Code Preview */}
                        <div className="bg-slate-900/80 rounded-xl p-4 border border-white/10">
                          <div className="flex items-center justify-between mb-3">
                            <span className="text-sm font-medium text-blue-400">
                              {isZh ? '生成的策略代码' : 'Generated Strategy Code'}
                            </span>
                            <Button
                              size="sm"
                              variant="ghost"
                              className="h-6 px-2 text-xs hover:bg-white/10"
                            >
                              <Download className="w-3 h-3 mr-1" />
                              {isZh ? '下载' : 'Download'}
                            </Button>
                          </div>
                          <pre className="text-xs text-gray-300 font-mono overflow-x-auto">
{`class DualFactorStrategy:
    def __init__(self):
        self.momentum_window = 252  # 12个月
        self.value_field = 'pb_ratio'
        self.top_n = 50  # 选股数量

    def calculate_momentum(self, prices):
        '''计算动量因子'''
        return prices.pct_change(self.momentum_window)

    def select_stocks(self, data):
        '''双因子选股'''
        momentum_score = self.calculate_momentum(data['close'])
        value_score = 1 / data[self.value_field]  # PB越低分数越高

        # 综合打分
        combined_score = 0.5 * momentum_score + 0.5 * value_score
        return combined_score.nlargest(self.top_n).index`}
                          </pre>
                        </div>
                      </div>
                    </div>
                  </div>

                  {/* Quick Actions */}
                  <div className="border-t border-white/10 p-4 bg-slate-900/50">
                    <div className="flex items-center gap-2">
                      <span className="text-sm text-gray-400">{isZh ? '快速操作:' : 'Quick Actions:'}</span>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 text-xs border-white/10 bg-white/5 hover:bg-white/10"
                        onClick={handleRunBacktest}
                      >
                        <Play className="w-3 h-3 mr-1" />
                        {isZh ? '运行回测' : 'Run Backtest'}
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 text-xs border-white/10 bg-white/5 hover:bg-white/10"
                        onClick={handleDeployStrategy}
                      >
                        <Upload className="w-3 h-3 mr-1" />
                        {isZh ? '部署策略' : 'Deploy'}
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 text-xs border-white/10 bg-white/5 hover:bg-white/10"
                      >
                        <FileText className="w-3 h-3 mr-1" />
                        {isZh ? '生成报告' : 'Report'}
                      </Button>
                    </div>
                  </div>
                </div>
              </div>
            )}

            {workspaceMode === 'market' && (
              <div className="absolute inset-0 p-6 overflow-y-auto scrollbar-invisible">
                {/* Market Data Mode */}
                <div className="space-y-6">
                  {/* Market Overview Cards */}
                  <div className="grid grid-cols-4 gap-4">
                    {mockMarketData.map((market) => (
                      <GlassCard key={market.symbol} className="p-4" hover={true}>
                        <div className="flex items-center justify-between mb-2">
                          <span className="text-sm font-medium text-gray-400">{market.symbol}</span>
                          <span className={`text-xs ${market.change >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>
                            {market.change >= 0 ? '+' : ''}{market.changePercent}%
                          </span>
                        </div>
                        <div className="text-2xl font-bold text-white">{market.price.toFixed(2)}</div>
                        <div className="text-xs text-gray-500">{market.name}</div>
                      </GlassCard>
                    ))}
                  </div>

                  {/* Portfolio Overview */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="flex items-center justify-between mb-4">
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '投资组合概览' : 'Portfolio Overview'}</h3>
                        <p className="text-sm text-gray-400">{isZh ? '实时资产与收益情况' : 'Real-time assets and returns'}</p>
                      </div>
                      <div className="flex items-center gap-4">
                        <div className="text-right">
                          <div className="text-2xl font-bold text-white">${mockPortfolio.totalValue.toLocaleString()}</div>
                          <div className={`text-sm ${mockPortfolio.totalReturn >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>
                            {mockPortfolio.totalReturn >= 0 ? '+' : ''}{mockPortfolio.totalReturn}%
                          </div>
                        </div>
                      </div>
                    </div>

                    {/* Portfolio Holdings Table */}
                    <div className="overflow-x-auto">
                      <table className="w-full">
                        <thead>
                          <tr className="border-b border-white/10">
                            <th className="text-left py-2 text-sm font-medium text-gray-400">{isZh ? '代码' : 'Symbol'}</th>
                            <th className="text-left py-2 text-sm font-medium text-gray-400">{isZh ? '名称' : 'Name'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '持仓' : 'Qty'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '价格' : 'Price'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '市值' : 'Value'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '收益' : 'Return'}</th>
                          </tr>
                        </thead>
                        <tbody>
                          {mockPortfolio.positions.map((pos) => (
                            <tr key={pos.symbol} className="border-b border-white/5 hover:bg-white/5 transition-colors">
                              <td className="py-3 text-sm font-medium text-white">{pos.symbol}</td>
                              <td className="py-3 text-sm text-gray-400">{pos.name}</td>
                              <td className="py-3 text-sm text-white text-right">{pos.quantity}</td>
                              <td className="py-3 text-sm text-white text-right">${pos.price.toFixed(2)}</td>
                              <td className="py-3 text-sm text-white text-right">${pos.value.toLocaleString()}</td>
                              <td className={`py-3 text-sm text-right ${pos.return >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>
                                {pos.return >= 0 ? '+' : ''}{pos.return}%
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </GlassCard>

                  {/* Market Chart Placeholder */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="flex items-center justify-between mb-4">
                      <h3 className="text-lg font-semibold text-white">{isZh ? '市场走势' : 'Market Trends'}</h3>
                      <div className="flex items-center gap-2">
                        <Button size="sm" variant="outline" className="h-7 text-xs border-white/10 bg-white/5">1D</Button>
                        <Button size="sm" variant="outline" className="h-7 text-xs border-white/10 bg-white/5">1W</Button>
                        <Button size="sm" variant="outline" className="h-7 text-xs border-white/10 bg-white/5">1M</Button>
                        <Button size="sm" variant="outline" className="h-7 text-xs border-white/10 bg-white/5 bg-white/10">1Y</Button>
                      </div>
                    </div>
                    <div className="h-64 bg-slate-900/50 rounded-xl flex items-center justify-center border border-white/10">
                      <div className="text-center">
                        <CandlestickChart className="w-12 h-12 text-gray-600 mx-auto mb-2" />
                        <p className="text-gray-500">{isZh ? 'K线图组件区域' : 'Candlestick Chart Area'}</p>
                        <p className="text-xs text-gray-600">{isZh ? '可集成 ECharts/TradingView' : 'Can integrate ECharts/TradingView'}</p>
                      </div>
                    </div>
                  </GlassCard>
                </div>
              </div>
            )}

            {workspaceMode === 'backtest' && (
              <div className="absolute inset-0 p-6 overflow-y-auto scrollbar-invisible">
                {/* Backtest Center Mode */}
                <div className="space-y-6">
                  {/* Backtest Header */}
                  <div className="flex items-center justify-between">
                    <div>
                      <h3 className="text-lg font-semibold text-white">{isZh ? '回测中心' : 'Backtest Center'}</h3>
                      <p className="text-sm text-gray-400">{isZh ? '策略历史表现验证' : 'Strategy historical performance validation'}</p>
                    </div>
                    <Button
                      className="bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600"
                      onClick={handleRunBacktest}
                    >
                      <Play className="w-4 h-4 mr-2" />
                      {isZh ? '新建回测' : 'New Backtest'}
                    </Button>
                  </div>

                  {/* Backtest Results Table */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="overflow-x-auto">
                      <table className="w-full">
                        <thead>
                          <tr className="border-b border-white/10">
                            <th className="text-left py-2 text-sm font-medium text-gray-400">{isZh ? '回测名称' : 'Name'}</th>
                            <th className="text-center py-2 text-sm font-medium text-gray-400">{isZh ? '状态' : 'Status'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '夏普比率' : 'Sharpe'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '年化收益' : 'Return'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '最大回撤' : 'Max DD'}</th>
                            <th className="text-right py-2 text-sm font-medium text-gray-400">{isZh ? '操作' : 'Actions'}</th>
                          </tr>
                        </thead>
                        <tbody>
                          {mockBacktests.map((bt) => (
                            <tr key={bt.id} className="border-b border-white/5 hover:bg-white/5 transition-colors">
                              <td className="py-3 text-sm font-medium text-white">{bt.name}</td>
                              <td className="py-3 text-center">
                                <span className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs ${
                                  bt.status === 'completed' ? 'bg-emerald-500/20 text-emerald-400' : 'bg-blue-500/20 text-blue-400'
                                }`}>
                                  {bt.status === 'completed' ? (isZh ? '已完成' : 'Completed') : (isZh ? '运行中' : 'Running')}
                                </span>
                              </td>
                              <td className="py-3 text-sm text-white text-right">{bt.sharpe > 0 ? bt.sharpe.toFixed(2) : '-'}</td>
                              <td className={`py-3 text-sm text-right ${bt.return >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>
                                {bt.return > 0 ? '+' : ''}{bt.return}%
                              </td>
                              <td className="py-3 text-sm text-red-400 text-right">{bt.maxDrawdown}%</td>
                              <td className="py-3 text-right">
                                <div className="flex items-center justify-end gap-1">
                                  <Button
                                    size="sm"
                                    variant="ghost"
                                    className="h-7 w-7 p-0 hover:bg-blue-500/20 hover:text-blue-400"
                                    title={isZh ? '查看详情' : 'View Details'}
                                  >
                                    <BarChart3 className="w-4 h-4" />
                                  </Button>
                                  <Button
                                    size="sm"
                                    variant="ghost"
                                    className="h-7 w-7 p-0 hover:bg-emerald-500/20 hover:text-emerald-400"
                                    title={isZh ? '下载报告' : 'Download Report'}
                                  >
                                    <Download className="w-4 h-4" />
                                  </Button>
                                  <Button
                                    size="sm"
                                    variant="ghost"
                                    className="h-7 w-7 p-0 hover:bg-red-500/20 hover:text-red-400"
                                    title={isZh ? '删除' : 'Delete'}
                                  >
                                    <Minus className="w-4 h-4" />
                                  </Button>
                                </div>
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </GlassCard>

                  {/* Backtest Configuration */}
                  <GlassCard className="p-6" hover={false}>
                    <h3 className="text-lg font-semibold text-white mb-4">{isZh ? '回测参数设置' : 'Backtest Parameters'}</h3>
                    <div className="grid grid-cols-3 gap-4">
                      <div className="space-y-2">
                        <label className="text-sm text-gray-400">{isZh ? '回测区间' : 'Period'}</label>
                        <div className="flex items-center gap-2">
                          <input
                            type="date"
                            className="flex-1 h-9 px-3 rounded-lg bg-white/5 border border-white/10 text-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                            defaultValue="2020-01-01"
                          />
                          <span className="text-gray-500">-</span>
                          <input
                            type="date"
                            className="flex-1 h-9 px-3 rounded-lg bg-white/5 border border-white/10 text-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                            defaultValue="2024-12-31"
                          />
                        </div>
                      </div>
                      <div className="space-y-2">
                        <label className="text-sm text-gray-400">{isZh ? '初始资金' : 'Initial Capital'}</label>
                        <div className="flex items-center gap-2">
                          <span className="text-gray-500">$</span>
                          <input
                            type="number"
                            className="flex-1 h-9 px-3 rounded-lg bg-white/5 border border-white/10 text-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                            defaultValue={1000000}
                          />
                        </div>
                      </div>
                      <div className="space-y-2">
                        <label className="text-sm text-gray-400">{isZh ? '手续费率' : 'Commission'}</label>
                        <div className="flex items-center gap-2">
                          <input
                            type="number"
                            className="flex-1 h-9 px-3 rounded-lg bg-white/5 border border-white/10 text-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                            defaultValue={0.001}
                            step={0.0001}
                          />
                          <span className="text-gray-500">%</span>
                        </div>
                      </div>
                    </div>
                  </GlassCard>
                </div>
              </div>
            )}

            {workspaceMode === 'trade' && (
              <div className="absolute inset-0 flex items-center justify-center">
                {/* Trade Execution Mode */}
                <div className="text-center space-y-6 max-w-2xl px-6">
                  <div className="w-20 h-20 mx-auto rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                    <ArrowRightLeft className="w-10 h-10 text-white" />
                  </div>
                  <div>
                    <h3 className="text-2xl font-bold text-white mb-2">{isZh ? '交易执行中心' : 'Trade Execution Center'}</h3>
                    <p className="text-gray-400">
                      {isZh
                        ? '连接真实交易账户，执行策略交易。支持多券商接口、算法订单和风险控制。'
                        : 'Connect real trading accounts and execute strategy trades. Supports multiple broker APIs, algorithmic orders, and risk control.'}
                    </p>
                  </div>

                  {/* Connection Status */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="flex items-center justify-between mb-4">
                      <span className="text-sm font-medium text-white">{isZh ? '券商连接状态' : 'Broker Connection'}</span>
                      <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs bg-yellow-500/20 text-yellow-400">
                        <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5" />
                        {isZh ? '未连接' : 'Disconnected'}
                      </span>
                    </div>
                    <div className="space-y-2">
                      <Button
                        variant="outline"
                        className="w-full justify-between border-white/10 bg-white/5 hover:bg-white/10"
                      >
                        <span className="flex items-center gap-2">
                          <Wallet className="w-4 h-4" />
                          {isZh ? 'Interactive Brokers' : 'Interactive Brokers'}
                        </span>
                        <ChevronRight className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="outline"
                        className="w-full justify-between border-white/10 bg-white/5 hover:bg-white/10"
                      >
                        <span className="flex items-center gap-2">
                          <Coins className="w-4 h-4" />
                          {isZh ? '币安 API' : 'Binance API'}
                        </span>
                        <ChevronRight className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="outline"
                        className="w-full justify-between border-white/10 bg-white/5 hover:bg-white/10"
                      >
                        <span className="flex items-center gap-2">
                          <Database className="w-4 h-4" />
                          {isZh ? '添加自定义接口' : 'Add Custom API'}
                        </span>
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                  </GlassCard>

                  <div className="flex items-center justify-center gap-4 text-sm text-gray-500">
                    <Shield className="w-4 h-4" />
                    <span>{isZh ? '交易前请确认风险控制参数已设置' : 'Please confirm risk control parameters before trading'}</span>
                  </div>
                </div>
              </div>
            )}
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}
