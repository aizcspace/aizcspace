/**
 * 金融工作台 - 开发工作台模式重构
 * 完全参考 WorkspaceHomePage 的设计结构
 */

import { useState, useRef, useEffect } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  LineChart,
  TrendingUp,
  TrendingDown,
  Activity,
  Wallet,
  Bot,
  Plus,
  Send,
  Paperclip,
  Mic,
  MoreVertical,
  Trash2,
  Play,
  Pause,
  Settings,
  ChevronRight,
  DollarSign,
  PieChart,
  BarChart3,
  Shield,
  User,
  Sparkles,
  Search,
  Clock,
  ArrowUpRight,
  ArrowDownRight,
  Target,
  Zap,
  Code,
  Globe,
  Brain,
  Database,
  GitBranch,
  FolderOpen,
  Terminal,
  Users,
  Library,
  BookOpen,
  Workflow,
  Lightbulb,
  FileText,
  UploadCloud,
  Minus,
  Check,
  Loader2,
  Edit,
  Smartphone,
} from 'lucide-react';
import { VPhoneControlCard } from '../vphone/components/VPhoneControlCard';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { motion, AnimatePresence } from 'framer-motion';
import { PublishAgentDialog } from '../agent-market/components/PublishAgentDialog';

// 状态类型定义
type SidebarMode = 'agents' | 'workflows' | 'knowledge';
type RightSidebarMode = 'team' | 'resources' | 'data';
type WorkspaceMode = 'chat' | 'coder' | 'browser' | 'settings' | 'vphone';

// 工作流类型
interface Workflow {
  id: string;
  name: string;
  status: 'running' | 'completed' | 'paused' | 'failed';
  executions: number;
  lastRun: string;
  description: string;
}

// 知识库文件类型
interface KnowledgeFile {
  id: string;
  name: string;
  size: string;
  uploadTime: string;
  type: string;
  status: 'processing' | 'processed';
}

// 金融项目类型
interface FinancialProject {
  id: string;
  name: string;
  description?: string;
  status: 'active' | 'paused' | 'archived';
  createdAt: string;
  updatedAt: string;
  strategy?: string;
  assets?: number;
  pnl24h?: number;
  pnlTotal?: number;
}

// 消息类型
interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: string;
  agentName?: string;
  agentAvatar?: string;
  attachments?: Attachment[];
}

interface Attachment {
  type: 'chart' | 'strategy' | 'data' | 'image';
  title: string;
  data?: any;
}

// AI Agent类型
interface AIAgent {
  id: string;
  name: string;
  role: string;
  description: string;
  avatar: string;
  color: string;
  status: 'online' | 'busy' | 'offline';
  capabilities: string[];
}

// 策略类型
interface Strategy {
  id: string;
  name: string;
  type: 'trend' | 'grid' | 'arbitrage' | 'options';
  performance: number;
  risk: 'low' | 'medium' | 'high';
}

// 资产数据
interface AssetData {
  symbol: string;
  price: number;
  change24h: number;
  holdings: number;
  value: number;
}

export default function FinancialWorkbenchPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 侧边栏模式状态
  const [sidebarMode, setSidebarMode] = useState<SidebarMode>('agents');
  const [rightSidebarMode, setRightSidebarMode] = useState<RightSidebarMode>('team');
  const [workspaceMode, setWorkspaceMode] = useState<WorkspaceMode>('chat');

  // 项目状态
  const [projects, setProjects] = useState<FinancialProject[]>([
    {
      id: '1',
      name: isZh ? 'BTC趋势跟踪策略' : 'BTC Trend Following',
      description: isZh ? '基于MACD和RSI的自动趋势跟踪' : 'Auto trend following based on MACD and RSI',
      status: 'active',
      createdAt: '2026-03-20',
      updatedAt: '2026-03-22',
      strategy: 'trend-following',
      assets: 15000,
      pnl24h: 2.5,
      pnlTotal: 12.8
    },
    {
      id: '2',
      name: isZh ? 'ETH网格交易' : 'ETH Grid Trading',
      description: isZh ? '震荡行情下的网格套利策略' : 'Grid arbitrage strategy for volatile markets',
      status: 'active',
      createdAt: '2026-03-18',
      updatedAt: '2026-03-21',
      strategy: 'grid-trading',
      assets: 8000,
      pnl24h: -0.8,
      pnlTotal: 5.2
    },
    {
      id: '3',
      name: isZh ? '多币种套利' : 'Multi-Coin Arbitrage',
      description: isZh ? '跨交易所套利策略' : 'Cross-exchange arbitrage strategy',
      status: 'paused',
      createdAt: '2026-03-15',
      updatedAt: '2026-03-20',
      strategy: 'arbitrage',
      assets: 20000,
      pnl24h: 0,
      pnlTotal: 8.5
    }
  ]);

  const [selectedProject, setSelectedProject] = useState<FinancialProject | null>(projects[0]);
  const [messages, setMessages] = useState<Message[]>([
    {
      id: '1',
      role: 'assistant',
      content: isZh
        ? '你好！我是你的量化策略师AI。我可以帮你：\n1. 分析市场趋势\n2. 设计和优化交易策略\n3. 执行回测分析\n4. 提供风控建议\n\n请告诉我你想分析什么？'
        : 'Hello! I am your Quant Strategist AI. I can help you:\n1. Analyze market trends\n2. Design and optimize trading strategies\n3. Run backtesting analysis\n4. Provide risk management advice\n\nWhat would you like to analyze?',
      timestamp: new Date().toISOString(),
      agentName: isZh ? '量化策略师' : 'Quant Strategist',
      agentAvatar: '📊'
    }
  ]);
  const [inputMessage, setInputMessage] = useState('');
  const [isTyping, setIsTyping] = useState(false);
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [newProjectName, setNewProjectName] = useState('');
  const [newProjectDesc, setNewProjectDesc] = useState('');

  // 发布Agent对话框状态
  const [publishDialogOpen, setPublishDialogOpen] = useState(false);

  // 工作流状态
  const [workflows, setWorkflows] = useState<Workflow[]>([
    { id: '1', name: isZh ? '策略回测流程' : 'Backtest Workflow', status: 'running', executions: 12, lastRun: isZh ? '5分钟前' : '5m ago', description: isZh ? '自动回测和优化策略参数' : 'Auto backtest and optimize parameters' },
    { id: '2', name: isZh ? '风险监控流程' : 'Risk Monitor Workflow', status: 'completed', executions: 8, lastRun: isZh ? '1小时前' : '1h ago', description: isZh ? '实时监控仓位和风险指标' : 'Real-time position and risk monitoring' },
    { id: '3', name: isZh ? '交易执行流程' : 'Execution Workflow', status: 'paused', executions: 3, lastRun: isZh ? '2小时前' : '2h ago', description: isZh ? '多交易所订单分发和执行' : 'Multi-exchange order routing' },
  ]);

  // 知识库文件状态
  const [knowledgeFiles, setKnowledgeFiles] = useState<KnowledgeFile[]>([
    { id: '1', name: isZh ? '量化策略库.pdf' : 'Quant Strategy Library.pdf', size: '2.3MB', uploadTime: isZh ? '1天前' : '1d ago', type: 'pdf', status: 'processed' },
    { id: '2', name: isZh ? '市场研报.docx' : 'Market Research.docx', size: '1.8MB', uploadTime: isZh ? '2天前' : '2d ago', type: 'docx', status: 'processed' },
    { id: '3', name: isZh ? '交易经验.txt' : 'Trading Experience.txt', size: '456KB', uploadTime: isZh ? '3天前' : '3d ago', type: 'txt', status: 'processed' },
  ]);

  // 文件输入引用
  const fileInputRef = useRef<HTMLInputElement>(null);

  // AI Agents
  const agents: AIAgent[] = [
    {
      id: '1',
      name: isZh ? '量化策略师' : 'Quant Strategist',
      role: isZh ? '策略开发' : 'Strategy Dev',
      description: isZh ? '设计和优化交易策略' : 'Design and optimize trading strategies',
      avatar: '📊',
      color: 'from-blue-500 to-cyan-500',
      status: 'online',
      capabilities: [isZh ? '策略设计' : 'Strategy Design', isZh ? '参数优化' : 'Parameter Optimization', isZh ? '回测' : 'Backtesting']
    },
    {
      id: '2',
      name: isZh ? '宏观分析师' : 'Macro Analyst',
      role: isZh ? '市场分析' : 'Market Analysis',
      description: isZh ? '宏观经济和市场趋势分析' : 'Macroeconomic and market trend analysis',
      avatar: '📈',
      color: 'from-cyan-500 to-teal-500',
      status: 'online',
      capabilities: [isZh ? '趋势分析' : 'Trend Analysis', isZh ? '新闻解读' : 'News Analysis', isZh ? '情绪指标' : 'Sentiment Indicators']
    },
    {
      id: '3',
      name: isZh ? '风控官' : 'Risk Officer',
      role: isZh ? '风险管理' : 'Risk Management',
      description: isZh ? '风险评估和控制' : 'Risk assessment and control',
      avatar: '🛡️',
      color: 'from-blue-600 to-indigo-500',
      status: 'online',
      capabilities: [isZh ? '风险评估' : 'Risk Assessment', isZh ? '仓位管理' : 'Position Management', isZh ? '止损设置' : 'Stop Loss']
    },
    {
      id: '4',
      name: isZh ? '执行交易员' : 'Execution Trader',
      role: isZh ? '交易执行' : 'Trade Execution',
      description: isZh ? '自动化交易执行' : 'Automated trade execution',
      avatar: '⚡',
      color: 'from-sky-500 to-blue-500',
      status: 'busy',
      capabilities: [isZh ? '订单执行' : 'Order Execution', isZh ? '滑点优化' : 'Slippage Optimization', isZh ? '多交易所' : 'Multi-Exchange']
    }
  ];

  // 策略数据
  const strategies: Strategy[] = [
    { id: '1', name: isZh ? '趋势跟踪' : 'Trend Following', type: 'trend', performance: 15.2, risk: 'medium' },
    { id: '2', name: isZh ? '网格交易' : 'Grid Trading', type: 'grid', performance: 8.5, risk: 'low' },
    { id: '3', name: isZh ? '跨所套利' : 'Arbitrage', type: 'arbitrage', performance: 12.3, risk: 'low' },
    { id: '4', name: isZh ? '期权策略' : 'Options', type: 'options', performance: 22.1, risk: 'high' }
  ];

  // 资产数据
  const assets: AssetData[] = [
    { symbol: 'BTC', price: 67234.50, change24h: 2.5, holdings: 0.15, value: 10085.18 },
    { symbol: 'ETH', price: 3456.78, change24h: -1.2, holdings: 1.5, value: 5185.17 },
    { symbol: 'SOL', price: 145.32, change24h: 5.8, holdings: 20, value: 2906.40 }
  ];

  // 滚动到底部
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  // 发送消息
  const handleSendMessage = async () => {
    if (!inputMessage.trim()) return;

    const userMessage: Message = {
      id: Date.now().toString(),
      role: 'user',
      content: inputMessage,
      timestamp: new Date().toISOString()
    };

    setMessages(prev => [...prev, userMessage]);
    setInputMessage('');
    setIsTyping(true);

    // 模拟AI响应
    setTimeout(() => {
      let response = '';
      const lowerInput = inputMessage.toLowerCase();

      if (lowerInput.includes('btc') || lowerInput.includes('bitcoin')) {
        response = isZh
          ? 'BTC当前价格 $67,234.50，24h涨幅 +2.5%。从技术形态看：\n• MACD：金叉形成中，动能向上\n• RSI：62，处于强势区间\n• 布林带：价格运行在中上轨之间\n\n建议：短期偏多，可考虑在$66,000附近加仓，止损设在$64,500。'
          : 'BTC current price $67,234.50, 24h +2.5%. Technical analysis:\n• MACD: Golden cross forming, momentum up\n• RSI: 62, in strong zone\n• Bollinger: Price between mid-upper bands\n\nSuggestion: Bullish short-term, consider adding at $66,000, stop loss at $64,500.';
      } else if (lowerInput.includes('strategy') || lowerInput.includes('策略')) {
        response = isZh
          ? '我为您推荐以下策略组合：\n1. **趋势跟踪策略** - 适合当前牛市，预期年化15-25%\n2. **网格交易策略** - 适合震荡行情，稳健收益8-12%\n3. **动态对冲策略** - 降低回撤风险\n\n您想了解哪个策略的详细参数设置？'
          : 'I recommend the following strategy portfolio:\n1. **Trend Following** - For bull markets, 15-25% annual return\n2. **Grid Trading** - For sideways markets, steady 8-12%\n3. **Dynamic Hedging** - Reduce drawdown risk\n\nWhich strategy would you like to explore in detail?';
      } else {
        response = isZh
          ? '我来帮您分析这个问题。从当前市场数据来看，建议关注以下几点：\n1. 市场情绪指标显示偏多\n2. 主要资产波动率处于合理区间\n3. 建议保持60%仓位，预留40%现金应对回调\n\n您希望我针对具体哪个方面深入分析？'
          : 'Let me analyze this for you. Based on current market data:\n1. Sentiment indicators show bullish bias\n2. Major assets volatility in reasonable range\n3. Suggest 60% position, 40% cash for pullback\n\nWhich specific aspect would you like me to dive deeper into?';
      }

      const aiMessage: Message = {
        id: (Date.now() + 1).toString(),
        role: 'assistant',
        content: response,
        timestamp: new Date().toISOString(),
        agentName: isZh ? '量化策略师' : 'Quant Strategist',
        agentAvatar: '📊'
      };

      setMessages(prev => [...prev, aiMessage]);
      setIsTyping(false);
    }, 1500);
  };

  // 创建新项目
  const handleCreateProject = () => {
    if (!newProjectName.trim()) {
      toast({
        title: isZh ? '请输入项目名称' : 'Please enter project name',
        variant: 'destructive'
      });
      return;
    }

    const newProject: FinancialProject = {
      id: Date.now().toString(),
      name: newProjectName,
      description: newProjectDesc,
      status: 'active',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      assets: 0,
      pnl24h: 0,
      pnlTotal: 0
    };

    setProjects([newProject, ...projects]);
    setSelectedProject(newProject);
    setCreateDialogOpen(false);
    setNewProjectName('');
    setNewProjectDesc('');

    toast({
      title: isZh ? '项目创建成功' : 'Project created',
      description: `${newProject.name} ${isZh ? '已创建' : 'has been created'}`
    });
  };

  // 删除项目
  const handleDeleteProject = (id: string) => {
    setProjects(prev => prev.filter(p => p.id !== id));
    if (selectedProject?.id === id) {
      setSelectedProject(projects.length > 1 ? projects.find(p => p.id !== id) || null : null);
    }
  };

  // 格式化时间
  const formatTime = (timestamp: string) => {
    return new Date(timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  };

  const totalAssets = assets.reduce((sum, asset) => sum + asset.value, 0);
  const totalChange = assets.reduce((sum, asset) => sum + (asset.value * asset.change24h / 100), 0);
  const totalChangePercent = (totalChange / totalAssets) * 100;

  // ===== 工作流功能 =====
  const handleCreateWorkflow = () => {
    const newWorkflow: Workflow = {
      id: Date.now().toString(),
      name: isZh ? '新工作流' : 'New Workflow',
      status: 'paused',
      executions: 0,
      lastRun: isZh ? '从未' : 'Never',
      description: isZh ? '新建的工作流' : 'Newly created workflow'
    };
    setWorkflows([...workflows, newWorkflow]);
    toast({ title: isZh ? '工作流创建成功' : 'Workflow created' });
  };

  const handleEditWorkflow = (workflowId: string) => {
    // 编辑工作流逻辑
    toast({ title: isZh ? '编辑工作流' : 'Edit workflow', description: workflowId });
  };

  const handleToggleWorkflow = (workflowId: string) => {
    setWorkflows(workflows.map(w => {
      if (w.id === workflowId) {
        return { ...w, status: w.status === 'running' ? 'paused' : 'running' };
      }
      return w;
    }));
  };

  const handleDeleteWorkflow = (workflowId: string) => {
    if (confirm(isZh ? '确定要删除此工作流吗？' : 'Are you sure?')) {
      setWorkflows(workflows.filter(w => w.id !== workflowId));
      toast({ title: isZh ? '工作流已删除' : 'Workflow deleted' });
    }
  };

  // ===== 知识库功能 =====
  const handleFileUpload = () => {
    fileInputRef.current?.click();
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      Array.from(files).forEach(file => {
        const newFile: KnowledgeFile = {
          id: Date.now().toString(),
          name: file.name,
          size: `${(file.size / 1024 / 1024).toFixed(1)}MB`,
          uploadTime: isZh ? '刚刚' : 'Just now',
          type: file.name.split('.').pop() || 'unknown',
          status: 'processing'
        };
        setKnowledgeFiles(prev => [newFile, ...prev]);
        // 模拟处理完成
        setTimeout(() => {
          setKnowledgeFiles(prev => prev.map(f => f.id === newFile.id ? { ...f, status: 'processed' } : f));
        }, 2000);
      });
      toast({ title: isZh ? '文件上传成功' : 'File uploaded' });
    }
  };

  const handlePreviewFile = (file: KnowledgeFile) => {
    toast({ title: isZh ? '预览文件' : 'Preview file', description: file.name });
  };

  const handleDeleteFile = (fileId: string) => {
    if (confirm(isZh ? '确定要删除此文件吗？' : 'Are you sure?')) {
      setKnowledgeFiles(knowledgeFiles.filter(f => f.id !== fileId));
      toast({ title: isZh ? '文件已删除' : 'File deleted' });
    }
  };

  // 左侧边栏内容渲染
  const renderLeftSidebarContent = () => {
    switch (sidebarMode) {
      case 'agents':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? 'AI代理' : 'AI Agents'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                  title={isZh ? '新建AI代理' : 'New AI Agent'}
                  onClick={() => toast({ title: isZh ? '新建AI代理' : 'New AI Agent' })}
                >
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
              <div className="space-y-2">
                {agents.map((agent) => (
                  <div key={agent.id} className="group p-3 rounded-lg cursor-pointer hover:bg-white/10 bg-white/5 border border-white/5">
                    <div className="flex items-center space-x-3">
                      <div className={`w-8 h-8 bg-gradient-to-r ${agent.color || 'from-blue-500 to-cyan-500'} rounded-full flex items-center justify-center text-white text-sm font-medium`}>
                        {agent.avatar}
                      </div>
                      <div className="flex-1 min-w-0">
                        <div className="text-sm font-medium text-white truncate">{agent.name}</div>
                        <div className="text-xs text-gray-400 truncate">{agent.description}</div>
                      </div>
                      <div className="flex items-center space-x-1">
                        <div className={`w-2 h-2 rounded-full ${agent.status === 'online' ? 'bg-green-500' : agent.status === 'busy' ? 'bg-yellow-500' : 'bg-gray-500'}`} />
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                          title={isZh ? '编辑AI代理' : 'Edit AI Agent'}
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '编辑AI代理' : 'Edit AI Agent', description: agent.name }); }}
                        >
                          <Edit className="w-3 h-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '删除AI代理' : 'Delete AI Agent'}
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '删除AI代理' : 'Delete AI Agent', description: agent.name }); }}
                        >
                          <Trash2 className="w-3 h-3" />
                        </Button>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        );
      case 'workflows':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? '运行中的工作流' : 'Running Workflows'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                  title={isZh ? '新建工作流' : 'New Workflow'}
                  onClick={handleCreateWorkflow}
                >
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
              <div className="space-y-2">
                {workflows.map((workflow) => (
                  <div key={workflow.id} className="group p-3 bg-white/5 border border-white/5 rounded-lg hover:bg-white/10 transition-colors cursor-pointer">
                    <div className="flex items-center justify-between mb-2">
                      <div className="text-sm font-medium text-white truncate flex-1">{workflow.name}</div>
                      <div className="flex items-center space-x-1 ml-2">
                        <div className={`px-2 py-1 rounded-full text-xs ${
                          workflow.status === 'running' ? 'bg-green-500/20 text-green-400' :
                          workflow.status === 'completed' ? 'bg-blue-500/20 text-blue-400' :
                          workflow.status === 'paused' ? 'bg-yellow-500/20 text-yellow-400' :
                          'bg-red-500/20 text-red-400'
                        }`}>
                          {workflow.status === 'running' ? (isZh ? '运行中' : 'Running') :
                           workflow.status === 'completed' ? (isZh ? '已完成' : 'Completed') :
                           workflow.status === 'paused' ? (isZh ? '已暂停' : 'Paused') :
                           (isZh ? '失败' : 'Failed')}
                        </div>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                          title={isZh ? '编辑工作流' : 'Edit Workflow'}
                          onClick={(e) => { e.stopPropagation(); handleEditWorkflow(workflow.id); }}
                        >
                          <Edit className="w-3 h-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-yellow-500/20 hover:text-yellow-400 transition-opacity"
                          title={workflow.status === 'running' ? (isZh ? '暂停' : 'Pause') : (isZh ? '启动' : 'Start')}
                          onClick={(e) => { e.stopPropagation(); handleToggleWorkflow(workflow.id); }}
                        >
                          {workflow.status === 'running' ? <Minus className="w-3 h-3" /> : <Play className="w-3 h-3" />}
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '删除工作流' : 'Delete Workflow'}
                          onClick={(e) => { e.stopPropagation(); handleDeleteWorkflow(workflow.id); }}
                        >
                          <Trash2 className="w-3 h-3" />
                        </Button>
                      </div>
                    </div>
                    <div className="text-xs text-gray-400">
                      {isZh ? '执行次数' : 'Executions'}: {workflow.executions} | {isZh ? '最后运行' : 'Last run'}: {workflow.lastRun}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        );
      case 'knowledge':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? '知识库管理' : 'Knowledge Management'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                  title={isZh ? '上传文件' : 'Upload File'}
                  onClick={handleFileUpload}
                >
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
              <input
                type="file"
                ref={fileInputRef}
                onChange={handleFileSelect}
                multiple
                accept=".pdf,.doc,.docx,.txt,.md,.json"
                className="hidden"
              />
              <div
                className="border-2 border-dashed border-white/20 rounded-lg p-4 text-center hover:border-white/40 transition-colors cursor-pointer bg-white/5"
                onClick={handleFileUpload}
              >
                <div className="text-gray-400 mb-2 text-sm">{isZh ? '点击上传文件' : 'Click to upload files'}</div>
                <div className="text-xs text-gray-500">{isZh ? '支持 PDF, DOC, TXT 等格式' : 'Supports PDF, DOC, TXT formats'}</div>
              </div>
              <div className="space-y-2">
                {knowledgeFiles.map((file) => (
                  <div key={file.id} className="group p-3 bg-white/5 border border-white/5 rounded-lg hover:bg-white/10 transition-colors cursor-pointer">
                    <div className="flex items-center justify-between">
                      <div className="flex-1 min-w-0">
                        <div className="text-sm font-medium text-white truncate">{file.name}</div>
                        <div className="text-xs text-gray-400">{file.size} | {file.uploadTime}</div>
                      </div>
                      <div className="flex items-center space-x-1 ml-2">
                        {file.status === 'processing' && <Loader2 className="w-4 h-4 text-blue-400 animate-spin" />}
                        {file.status === 'processed' && <Check className="w-4 h-4 text-green-400" />}
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                          title={isZh ? '预览文件' : 'Preview File'}
                          onClick={(e) => { e.stopPropagation(); handlePreviewFile(file); }}
                        >
                          <FileText className="w-3 h-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '删除文件' : 'Delete File'}
                          onClick={(e) => { e.stopPropagation(); handleDeleteFile(file.id); }}
                        >
                          <Trash2 className="w-3 h-3" />
                        </Button>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        );
    }
  };

  // 右侧边栏内容渲染
  const renderRightSidebarContent = () => {
    switch (rightSidebarMode) {
      case 'team':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {agents.map((agent, index) => (
                <motion.div
                  key={agent.id}
                  initial={{ opacity: 0, x: 10 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.1 }}
                  className="flex items-center gap-3 p-2 rounded-xl bg-slate-800/30 hover:bg-slate-800/50 transition-all duration-300 border border-white/5 cursor-pointer group"
                >
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${agent.color} flex items-center justify-center text-white text-lg shadow-lg group-hover:scale-110 transition-transform duration-300`}>
                    {agent.avatar}
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-sm text-white">{agent.name}</span>
                      <span className={`w-2 h-2 rounded-full shadow-[0_0_8px_rgba(74,222,128,0.6)] ${
                        agent.status === 'online' ? 'bg-green-400 animate-pulse' :
                        agent.status === 'busy' ? 'bg-yellow-400 shadow-[0_0_8px_rgba(250,204,21,0.6)]' : 'bg-gray-400'
                      }`} />
                    </div>
                    <p className="text-xs text-gray-400 truncate">{agent.description}</p>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        );
      case 'resources':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {strategies.map((strategy, index) => (
                <motion.div
                  key={strategy.id}
                  initial={{ opacity: 0, y: 5 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="flex items-center justify-between p-2 rounded-lg bg-slate-800/20 border border-white/5 hover:bg-slate-800/40 hover:border-white/10 transition-all duration-300 cursor-pointer group"
                >
                  <div className="flex items-center gap-2">
                    <div className={`w-2 h-2 rounded-full shadow-[0_0_8px_rgba(74,222,128,0.6)] ${
                      strategy.risk === 'low' ? 'bg-green-400' :
                      strategy.risk === 'medium' ? 'bg-yellow-400 shadow-[0_0_8px_rgba(250,204,21,0.6)]' : 'bg-red-400 shadow-[0_0_8px_rgba(248,113,113,0.6)]'
                    }`} />
                    <span className="text-sm text-white group-hover:text-cyan-400 transition-colors">{strategy.name}</span>
                  </div>
                  <span className="text-xs text-cyan-400 font-medium">+{strategy.performance}%</span>
                </motion.div>
              ))}
            </div>
          </div>
        );
      case 'data':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {assets.map((asset, index) => (
                <motion.div
                  key={asset.symbol}
                  initial={{ opacity: 0, y: 5 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.1 }}
                  className="p-3 rounded-xl bg-gradient-to-br from-slate-800/50 to-slate-900/50 border border-white/10 hover:border-cyan-500/30 transition-all duration-300"
                >
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <span className="font-bold text-sm text-white">{asset.symbol}</span>
                      <span className="text-xs text-gray-500">{asset.holdings}</span>
                    </div>
                    <div className="text-right">
                      <span className="text-sm font-medium text-white">${asset.value.toLocaleString(undefined, { maximumFractionDigits: 0 })}</span>
                    </div>
                  </div>
                  <div className="flex items-center justify-between mt-1">
                    <span className="text-xs text-gray-500">${asset.price.toLocaleString()}</span>
                    <span className={`text-xs flex items-center gap-0.5 ${asset.change24h >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                      {asset.change24h >= 0 ? <ArrowUpRight className="w-3 h-3" /> : <ArrowDownRight className="w-3 h-3" />}
                      {Math.abs(asset.change24h).toFixed(1)}%
                    </span>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        );
    }
  };

  return (
    <div className="h-full flex flex-col bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 overflow-hidden">
      {/* 主内容区域 */}
      <div className="flex-1 flex overflow-hidden min-h-0">
        {/* 左侧边栏 - 固定宽度 320px (w-80) */}
        <motion.div
          initial={{ opacity: 0, x: -20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5 }}
          className="w-80 bg-slate-900/50 border-r border-white/10 flex flex-col backdrop-blur-xl"
        >
          {/* 项目选择器按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex items-center gap-2 mb-4">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-blue-500/20">
                <LineChart className="w-5 h-5 text-white" />
              </div>
              <h2 className="font-bold text-lg bg-gradient-to-r from-white to-gray-300 bg-clip-text text-transparent">
                {isZh ? '金融工作台' : 'Financial Workbench'}
              </h2>
            </div>
            <Button
              onClick={() => setCreateDialogOpen(true)}
              className="w-full bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-400 hover:opacity-90 text-white shadow-lg shadow-blue-500/20 transition-all duration-300 hover:shadow-xl hover:shadow-blue-500/30"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建项目' : 'New Project'}
            </Button>
            {selectedProject && (
              <Button
                variant="outline"
                onClick={() => setPublishDialogOpen(true)}
                className="w-full mt-2 bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10"
              >
                <UploadCloud className="w-4 h-4 mr-2" />
                {isZh ? '发布 Agent' : 'Publish Agent'}
              </Button>
            )}
          </div>

          {/* 左侧切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={sidebarMode === 'agents' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'agents' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('agents')}
              >
                <Brain className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI代理' : 'AI'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'workflows' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'workflows' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('workflows')}
              >
                <GitBranch className="w-4 h-4" />
                <span className="ml-1">{isZh ? '工作流' : 'Flow'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'knowledge' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'knowledge' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('knowledge')}
              >
                <Database className="w-4 h-4" />
                <span className="ml-1">{isZh ? '知识库' : 'KB'}</span>
              </Button>
            </div>
          </div>

          {/* 左侧内容区域 */}
          {renderLeftSidebarContent()}

          {/* 总资产概览 */}
          <div className="p-4 border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0">
            <p className="text-xs text-gray-500 mb-1">{isZh ? '总资产' : 'Total Assets'}</p>
            <div className="text-2xl font-bold text-white">${totalAssets.toLocaleString(undefined, { maximumFractionDigits: 0 })}</div>
            <div className={`text-sm flex items-center gap-1 mt-1 ${totalChange >= 0 ? 'text-green-400' : 'text-red-400'}`}>
              {totalChange >= 0 ? <TrendingUp className="w-4 h-4" /> : <TrendingDown className="w-4 h-4" />}
              <span>{totalChange >= 0 ? '+' : ''}{totalChangePercent.toFixed(2)}% (24h)</span>
            </div>
          </div>
        </motion.div>

        {/* 中间聊天区域 - 自适应宽度 */}
        <div className="flex-1 relative group min-h-0 flex flex-col">
          {/* 头部 - 固定高度，包含模式切换 */}
          <div className="h-16 border-b border-white/10 flex items-center justify-between px-6 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="flex items-center gap-3">
              {selectedProject ? (
                <>
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-blue-500/20">
                    <Bot className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="font-medium text-white">{selectedProject.name}</h3>
                    <p className="text-xs text-gray-400 flex items-center gap-1">
                      <span className="w-1.5 h-1.5 rounded-full bg-green-400 animate-pulse" />
                      {isZh ? '4个AI助手在线' : '4 AI assistants online'}
                    </p>
                  </div>
                </>
              ) : (
                <span className="text-gray-400">{isZh ? '请选择一个项目' : 'Please select a project'}</span>
              )}
            </div>

            {/* 顶部模式切换按钮 */}
            <div className="flex items-center gap-2">
              <Button
                variant={workspaceMode === 'chat' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('chat')}
                className={workspaceMode === 'chat' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Zap className="w-4 h-4 mr-1" />
                {isZh ? '工作台' : 'Workbench'}
              </Button>
              <Button
                variant={workspaceMode === 'coder' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('coder')}
                className={workspaceMode === 'coder' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Code className="w-4 h-4 mr-1" />
                CODER
              </Button>
              <Button
                variant={workspaceMode === 'browser' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('browser')}
                className={workspaceMode === 'browser' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Globe className="w-4 h-4 mr-1" />
                {isZh ? '浏览器' : 'Browser'}
              </Button>
              <Button
                variant={workspaceMode === 'settings' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('settings')}
                className={workspaceMode === 'settings' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Settings className="w-4 h-4 mr-1" />
                {isZh ? '参数' : 'Settings'}
              </Button>
              <Button
                variant={workspaceMode === 'vphone' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('vphone')}
                className={workspaceMode === 'vphone' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Smartphone className="w-4 h-4 mr-1" />
                {isZh ? '虚拟手机' : 'VPhone'}
              </Button>
            </div>
          </div>

          {/* 消息列表 - 可滚动 - 仅在chat模式显示 */}
          {workspaceMode === 'chat' && (
          <div className="flex-1 p-6 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0">
            <div className="space-y-4 max-w-4xl mx-auto">
              <AnimatePresence>
                {messages.map((message, index) => (
                  <motion.div
                    key={message.id}
                    initial={{ opacity: 0, x: message.role === 'user' ? 20 : -20 }}
                    animate={{ opacity: 1, x: 0 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.3, ease: "easeOut" }}
                    className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : ''}`}
                  >
                    <Avatar className={`w-10 h-10 ${message.role === 'assistant' ? 'ring-2 ring-cyan-500/50 shadow-lg shadow-cyan-500/20' : ''}`}>
                      {message.role === 'assistant' ? (
                        <AvatarFallback className="bg-gradient-to-br from-blue-500 to-cyan-500 text-white text-lg">
                          {message.agentAvatar}
                        </AvatarFallback>
                      ) : (
                        <AvatarFallback className="bg-slate-700">
                          <User className="w-4 h-4 text-gray-300" />
                        </AvatarFallback>
                      )}
                    </Avatar>
                    <div className={`max-w-[80%] ${message.role === 'user' ? 'text-right' : ''}`}>
                      {message.role === 'assistant' && (
                        <div className="flex items-center gap-2 mb-1">
                          <span className="text-xs font-medium text-cyan-400">{message.agentName}</span>
                          <Badge variant="secondary" className="text-xs bg-cyan-500/20 text-cyan-300 border-0">
                            AI
                          </Badge>
                        </div>
                      )}
                      <motion.div
                        initial={{ scale: 0.95 }}
                        animate={{ scale: 1 }}
                        transition={{ duration: 0.2 }}
                        className={`p-3 rounded-2xl text-sm leading-relaxed ${
                          message.role === 'user'
                            ? 'bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-400 text-white shadow-lg shadow-blue-500/20'
                            : 'bg-slate-800/80 backdrop-blur-sm border border-white/10'
                        }`}
                      >
                        <div className="whitespace-pre-wrap text-gray-100">{message.content}</div>
                      </motion.div>
                      <span className="text-xs text-gray-500 mt-1 inline-block">
                        {formatTime(message.timestamp)}
                      </span>
                    </div>
                  </motion.div>
                ))}
              </AnimatePresence>
              {isTyping && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  className="flex gap-3"
                >
                  <Avatar className="w-10 h-10 ring-2 ring-cyan-500/50 shadow-lg shadow-cyan-500/20">
                    <AvatarFallback className="bg-gradient-to-br from-blue-500 to-cyan-500 text-white text-lg">
                      📊
                    </AvatarFallback>
                  </Avatar>
                  <div className="bg-slate-800/80 backdrop-blur-sm border border-white/10 p-3 rounded-2xl">
                    <div className="flex gap-1">
                      <span className="w-2 h-2 bg-cyan-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(34,211,238,0.6)]" style={{ animationDelay: '0ms' }} />
                      <span className="w-2 h-2 bg-cyan-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(34,211,238,0.6)]" style={{ animationDelay: '150ms' }} />
                      <span className="w-2 h-2 bg-cyan-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(34,211,238,0.6)]" style={{ animationDelay: '300ms' }} />
                    </div>
                  </div>
                </motion.div>
              )}
              <div ref={messagesEndRef} />
            </div>
          </div>
          )}

          {/* CODER模式 */}
          {workspaceMode === 'coder' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Code className="w-5 h-5 text-cyan-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '代码编辑器' : 'Code Editor'}</h3>
                </div>
                <div className="flex-1 p-4 rounded-lg bg-slate-950 border border-white/10 font-mono text-sm text-gray-300 space-y-2 overflow-y-auto">
                  <div className="text-gray-500">// {isZh ? '量化交易策略脚本' : 'Quant Trading Strategy Script'}</div>
                  <div><span className="text-cyan-400">const</span> <span className="text-blue-400">strategyConfig</span> = {'{'}</div>
                  <div className="pl-4"><span className="text-green-400">name</span>: <span className="text-yellow-400">'{selectedProject?.name || 'BTC Strategy'}'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">assets</span>: {selectedProject?.assets || 15000},</div>
                  <div className="pl-4"><span className="text-green-400">riskLevel</span>: <span className="text-yellow-400">'medium'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">timeframe</span>: <span className="text-yellow-400">'1h'</span>,</div>
                  <div>{'}'};</div>
                  <div className="mt-4 text-gray-500">// {isZh ? '交易逻辑' : 'Trading Logic'}</div>
                  <div><span className="text-cyan-400">async function</span> <span className="text-blue-400">executeTrade</span>() {'{'}</div>
                  <div className="pl-4"><span className="text-cyan-400">const</span> signal = <span className="text-cyan-400">await</span> analyzeMarket();</div>
                  <div className="pl-4"><span className="text-cyan-400">if</span> (signal === <span className="text-yellow-400">'buy'</span>) <span className="text-cyan-400">return</span> placeOrder(<span className="text-yellow-400">'long'</span>);</div>
                  <div className="pl-4"><span className="text-cyan-400">if</span> (signal === <span className="text-yellow-400">'sell'</span>) <span className="text-cyan-400">return</span> placeOrder(<span className="text-yellow-400">'short'</span>);</div>
                  <div>{'}'}</div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* BROWSER模式 */}
          {workspaceMode === 'browser' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Globe className="w-5 h-5 text-cyan-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '浏览器预览' : 'Browser Preview'}</h3>
                </div>
                <div className="flex-1 p-4 rounded-lg bg-white border border-white/10 overflow-y-auto">
                  <div className="border-b pb-2 mb-4 flex items-center gap-2">
                    <div className="flex gap-1.5">
                      <div className="w-3 h-3 rounded-full bg-red-400" />
                      <div className="w-3 h-3 rounded-full bg-yellow-400" />
                      <div className="w-3 h-3 rounded-full bg-green-400" />
                    </div>
                    <div className="flex-1 bg-gray-100 rounded px-3 py-1 text-sm text-gray-600">
                      https://gaas-platform.com/trading/preview/{selectedProject?.id || 'strategy-1'}
                    </div>
                  </div>
                  <div className="space-y-4 text-gray-800">
                    <div className="p-4 bg-gradient-to-r from-blue-100 to-cyan-100 rounded-lg">
                      <h4 className="font-bold text-lg text-cyan-800">{selectedProject?.name || (isZh ? 'BTC趋势策略' : 'BTC Trend Strategy')}</h4>
                      <p className="text-sm text-gray-600 mt-1">{selectedProject?.description || (isZh ? '基于MACD和RSI的自动趋势跟踪' : 'Auto trend following based on MACD and RSI')}</p>
                      <div className="flex gap-4 mt-3">
                        <div className="text-center">
                          <div className="text-2xl font-bold text-blue-600">+{selectedProject?.pnl24h || 2.5}%</div>
                          <div className="text-xs text-gray-500">{isZh ? '24h收益' : '24h PnL'}</div>
                        </div>
                        <div className="text-center">
                          <div className="text-2xl font-bold text-cyan-600">+{selectedProject?.pnlTotal || 12.8}%</div>
                          <div className="text-xs text-gray-500">{isZh ? '总收益' : 'Total PnL'}</div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* SETTINGS模式 */}
          {workspaceMode === 'settings' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Settings className="w-5 h-5 text-cyan-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '交易参数设置' : 'Trading Settings'}</h3>
                </div>
                <div className="flex-1 space-y-4 overflow-y-auto">
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '自动交易' : 'Auto Trading'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '根据信号自动执行交易' : 'Execute trades automatically based on signals'}</div>
                    </div>
                    <Switch checked={true} />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '止损保护' : 'Stop Loss'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '自动触发止损订单' : 'Automatically trigger stop-loss orders'}</div>
                    </div>
                    <Switch checked={true} />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '杠杆交易' : 'Leverage Trading'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '启用合约杠杆交易' : 'Enable futures leverage trading'}</div>
                    </div>
                    <Switch checked={false} />
                  </div>
                  <div className="p-3 rounded-lg bg-white/5">
                    <div className="text-white font-medium mb-2">{isZh ? '最大杠杆' : 'Max Leverage'}</div>
                    <div className="flex items-center gap-4">
                      <input type="range" className="flex-1" min="1" max="100" defaultValue={10} />
                      <span className="text-white w-12 text-right">10x</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* VPHONE模式 */}
          {workspaceMode === 'vphone' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <VPhoneControlCard
                workbenchType="quant"
                projectId={selectedProject?.id || 'default'}
                isZh={isZh}
              />
            </div>
          </div>
          )}

          {/* 输入框 - 固定在底部 - 仅在chat模式显示 */}
          {workspaceMode === 'chat' && (
          <div className="p-4 border-t border-white/10 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="max-w-4xl mx-auto">
              <div className="flex gap-2 items-end">
                <div className="flex-1 relative">
                  <div className="relative bg-slate-800/50 border border-white/10 rounded-2xl focus-within:border-cyan-500/50 focus-within:bg-slate-800/80 transition-all duration-300">
                    <Input
                      value={inputMessage}
                      onChange={(e) => setInputMessage(e.target.value)}
                      onKeyDown={(e) => e.key === 'Enter' && !e.shiftKey && handleSendMessage()}
                      placeholder={isZh ? '输入您的问题，例如"分析一下BTC当前趋势"...' : 'Ask anything about your trading strategy...'}
                      className="pr-20 py-4 min-h-[52px] bg-transparent border-0 focus-visible:ring-0 focus-visible:ring-offset-0 text-gray-100 placeholder:text-gray-500"
                    />
                    <div className="absolute right-2 top-1/2 -translate-y-1/2 flex gap-1">
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-white/70 hover:text-white hover:bg-white/10">
                        <Paperclip className="w-4 h-4" />
                      </Button>
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-white/70 hover:text-white hover:bg-white/10">
                        <Mic className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                </div>
                <Button
                  onClick={handleSendMessage}
                  disabled={!inputMessage.trim() || isTyping}
                  className="h-[52px] px-4 bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-400 hover:opacity-90 text-white shadow-lg shadow-blue-500/20 transition-all duration-300 hover:shadow-xl hover:shadow-blue-500/30 rounded-xl disabled:opacity-50"
                >
                  <Send className="w-5 h-5" />
                </Button>
              </div>
              <p className="text-xs text-center text-gray-500 mt-2">
                {isZh ? 'AI助手可能会产生不准确的建议，请自行判断投资风险' : 'AI assistants may provide inaccurate advice. Please assess investment risks independently.'}
              </p>
            </div>
          </div>
          )}
        </div>

        {/* 右侧边栏 - 固定宽度 320px (w-80) */}
        <motion.div
          initial={{ opacity: 0, x: 20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5 }}
          className="w-80 bg-slate-900/50 border-l border-white/10 flex flex-col backdrop-blur-xl"
        >
          {/* 右侧切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={rightSidebarMode === 'team' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'team' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('team')}
              >
                <Users className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI团队' : 'Team'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'resources' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'resources' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('resources')}
              >
                <Library className="w-4 h-4" />
                <span className="ml-1">{isZh ? '策略库' : 'Library'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'data' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'data' ? 'bg-gradient-to-r from-blue-500 to-cyan-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('data')}
              >
                <PieChart className="w-4 h-4" />
                <span className="ml-1">{isZh ? '持仓' : 'Holdings'}</span>
              </Button>
            </div>
          </div>

          {/* 右侧内容区域 */}
          {renderRightSidebarContent()}

          {/* 快捷操作 */}
          <div className="p-4 border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0">
            <h3 className="font-semibold mb-3 flex items-center gap-2 text-white">
              <Zap className="w-4 h-4 text-cyan-400" />
              {isZh ? '快捷操作' : 'Quick Actions'}
            </h3>
            <div className="grid grid-cols-2 gap-2">
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-cyan-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <BarChart3 className="w-3 h-3 mr-1 text-cyan-400" />
                {isZh ? '查看K线' : 'Charts'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-cyan-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Activity className="w-3 h-3 mr-1 text-cyan-400" />
                {isZh ? '运行回测' : 'Backtest'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-cyan-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Shield className="w-3 h-3 mr-1 text-cyan-400" />
                {isZh ? '风险评估' : 'Risk Check'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-cyan-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <DollarSign className="w-3 h-3 mr-1 text-cyan-400" />
                {isZh ? '一键下单' : 'Trade'}
              </Button>
            </div>
          </div>
        </motion.div>
      </div>

      {/* 创建项目对话框 */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? '新建金融项目' : 'New Financial Project'}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '创建一个新的量化交易项目' : 'Create a new quantitative trading project'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '项目名称' : 'Project Name'}</label>
              <Input
                value={newProjectName}
                onChange={(e) => setNewProjectName(e.target.value)}
                placeholder={isZh ? '例如：BTC趋势跟踪策略' : 'e.g., BTC Trend Following Strategy'}
                className="bg-slate-800/50 border-white/10 focus:border-cyan-500/50 text-white placeholder:text-gray-500"
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '描述' : 'Description'}</label>
              <Input
                value={newProjectDesc}
                onChange={(e) => setNewProjectDesc(e.target.value)}
                placeholder={isZh ? '描述您的交易策略...' : 'Describe your trading strategy...'}
                className="bg-slate-800/50 border-white/10 focus:border-cyan-500/50 text-white placeholder:text-gray-500"
              />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCreateDialogOpen(false)} className="border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleCreateProject} className="bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-400 hover:opacity-90 text-white shadow-lg shadow-blue-500/20">
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建' : 'Create'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
      {/* 发布Agent对话框 */}
      {selectedProject && (
        <PublishAgentDialog
          isOpen={publishDialogOpen}
          onClose={() => setPublishDialogOpen(false)}
          workbenchType="financial"
          sourceAgentId={selectedProject.id}
          sourceAgentName={selectedProject.name}
        />
      )}
    </div>
  );
}
