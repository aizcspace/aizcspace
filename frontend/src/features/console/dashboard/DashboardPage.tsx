import { useToast } from '../../../components/ui/use-toast';
import { Skeleton } from "../../../components/ui/skeleton";
import {
  Building2,
  Coins,
  Activity,
  Eye,
  Plus,
  Server,
  Cpu,
  Database,
  Wallet,
  BarChart3,
  Rocket,
  LineChart,
  Video,
  ShoppingBag,
  Monitor,
  Megaphone,
  Search,
  Filter,
  Grid,
  List,
  ArrowUpRight,
  Clock,
  CheckCircle2,
  AlertCircle,
  PauseCircle,
  TrendingUp,
  TrendingDown,
  FolderOpen,
  Sparkles,
  Users,
  GitBranch,
  Bot,
  Workflow,
  Zap,
  Target,
  Flame,
  Star,
  Code2,
  BrainCircuit,
  MessageSquare,
  Calendar,
  ExternalLink,
  ChevronRight,
  MoreHorizontal,
} from 'lucide-react';
import React, { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';

import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Dialog, DialogContent } from '../../../components/ui/dialog';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { Avatar, AvatarFallback, AvatarImage } from '../../../components/ui/avatar';
import { Progress } from '../../../components/ui/progress';
import { useLanguage } from '../../../hooks/useLanguage';
import { useNavigationAdapter } from '@packages/core/platform';
import CreateProjectWizard from '../projects/CreateProjectWizard';
import { apiClient } from '../../../services/api-simple';
import { listMyProjects } from '../../../services/projects';
import { motion } from 'framer-motion';

// 工作台类型定义
type WorkbenchType = 'all' | 'financial' | 'video' | 'ecommerce' | 'dev' | 'marketing';

interface WorkbenchConfig {
  id: WorkbenchType;
  name: { zh: string; en: string };
  icon: React.ReactNode;
  color: string;
  gradient: string;
  description: { zh: string; en: string };
  metrics: { zh: string; en: string };
}

const workbenches: WorkbenchConfig[] = [
  {
    id: 'all',
    name: { zh: '全部项目', en: 'All Projects' },
    icon: <FolderOpen className="w-4 h-4" />,
    color: 'text-violet-400',
    gradient: 'from-violet-500 to-purple-500',
    description: { zh: '查看所有工作台的项目', en: 'View all workbench projects' },
    metrics: { zh: '项目总数', en: 'Total' }
  },
  {
    id: 'financial',
    name: { zh: '金融工作台', en: 'Financial' },
    icon: <LineChart className="w-4 h-4" />,
    color: 'text-cyan-400',
    gradient: 'from-blue-500 to-cyan-500',
    description: { zh: '量化交易与投资策略', en: 'Quantitative trading & investment' },
    metrics: { zh: '总收益', en: 'Total PnL' }
  },
  {
    id: 'video',
    name: { zh: '视频工作台', en: 'Video' },
    icon: <Video className="w-4 h-4" />,
    color: 'text-pink-400',
    gradient: 'from-red-500 to-pink-500',
    description: { zh: 'AI视频生成与编辑', en: 'AI video generation & editing' },
    metrics: { zh: '总播放量', en: 'Total Views' }
  },
  {
    id: 'ecommerce',
    name: { zh: '电商工作台', en: 'E-commerce' },
    icon: <ShoppingBag className="w-4 h-4" />,
    color: 'text-amber-400',
    gradient: 'from-orange-500 to-amber-500',
    description: { zh: '店铺运营与商品管理', en: 'Store operations & product management' },
    metrics: { zh: '总营收', en: 'Revenue' }
  },
  {
    id: 'dev',
    name: { zh: '开发工作台', en: 'Development' },
    icon: <Monitor className="w-4 h-4" />,
    color: 'text-blue-400',
    gradient: 'from-blue-600 to-indigo-500',
    description: { zh: '代码开发与AI辅助', en: 'Code development & AI assistance' },
    metrics: { zh: '代码提交', en: 'Commits' }
  },
  {
    id: 'marketing',
    name: { zh: '营销工作台', en: 'Marketing' },
    icon: <Megaphone className="w-4 h-4" />,
    color: 'text-rose-400',
    gradient: 'from-rose-500 to-pink-500',
    description: { zh: '内容营销与推广', en: 'Content marketing & promotion' },
    metrics: { zh: '转化率', en: 'Conversion' }
  }
];

// 演示项目数据 - 完整的数据结构
const demoProjects = [
  // 金融工作台项目
  {
    id: 'f1',
    name: 'BTC趋势跟踪策略',
    description: '基于MACD和RSI的自动趋势跟踪策略，支持多时间框架分析',
    status: 'active',
    workbench: 'financial',
    progress: 78,
    updatedAt: '2026-03-22',
    metrics: { pnl24h: 2.5, pnlTotal: 12.8, trades: 156 },
    contributors: 3,
    stars: 24,
    forks: 8,
    tags: ['量化', 'BTC', '趋势跟踪'],
    runtime: { cpu: '2C 15%', mem: '4G/8G', disk: '20/100G' }
  },
  {
    id: 'f2',
    name: 'ETH网格交易机器人',
    description: '震荡行情下的网格套利策略，自动调整网格间距',
    status: 'paused',
    workbench: 'financial',
    progress: 45,
    updatedAt: '2026-03-21',
    metrics: { pnl24h: -0.8, pnlTotal: 5.2, trades: 89 },
    contributors: 2,
    stars: 18,
    forks: 5,
    tags: ['网格', 'ETH', '套利'],
    runtime: { cpu: '1C 8%', mem: '2G/8G', disk: '15/100G' }
  },
  {
    id: 'f3',
    name: '多币种套利系统',
    description: '跨交易所套利策略，实时监控价格差异并执行交易',
    status: 'active',
    workbench: 'financial',
    progress: 92,
    updatedAt: '2026-03-20',
    metrics: { pnl24h: 1.2, pnlTotal: 8.5, trades: 234 },
    contributors: 4,
    stars: 31,
    forks: 12,
    tags: ['套利', '多币种', '跨交易所'],
    runtime: { cpu: '4C 35%', mem: '6G/8G', disk: '45/100G' }
  },
  // 视频工作台项目
  {
    id: 'v1',
    name: 'AI产品介绍视频',
    description: '展示新AI功能的宣传视频，包含功能演示和用户场景',
    status: 'editing',
    workbench: 'video',
    progress: 65,
    updatedAt: '2026-03-22',
    metrics: { views: 0, duration: 120, likes: 0 },
    contributors: 2,
    stars: 5,
    forks: 1,
    tags: ['宣传片', 'AI', '产品'],
    runtime: { cpu: '8C 60%', mem: '16G/32G', disk: '120/500G' }
  },
  {
    id: 'v2',
    name: '量化交易教程系列',
    description: '入门量化交易的完整教程，从基础到实战',
    status: 'completed',
    workbench: 'video',
    progress: 100,
    updatedAt: '2026-03-21',
    metrics: { views: 12500, duration: 1800, likes: 856 },
    contributors: 1,
    stars: 156,
    forks: 23,
    tags: ['教程', '量化', '入门'],
    runtime: { cpu: '0C 0%', mem: '0G/32G', disk: '80/500G' }
  },
  {
    id: 'v3',
    name: '市场分析短视频',
    description: '每日市场快速分析，5分钟了解市场动态',
    status: 'published',
    workbench: 'video',
    progress: 100,
    updatedAt: '2026-03-20',
    metrics: { views: 5600, duration: 300, likes: 423 },
    contributors: 2,
    stars: 89,
    forks: 15,
    tags: ['短视频', '市场分析', '日更'],
    runtime: { cpu: '4C 25%', mem: '8G/32G', disk: '200/500G' }
  },
  // 电商工作台项目
  {
    id: 'e1',
    name: 'AI工具旗舰店',
    description: '主营AI开发工具和服务，提供一站式AI解决方案',
    status: 'active',
    workbench: 'ecommerce',
    progress: 85,
    updatedAt: '2026-03-22',
    metrics: { revenue: 45800, orders: 156, customers: 89 },
    contributors: 5,
    stars: 42,
    forks: 6,
    tags: ['旗舰店', 'AI工具', 'B2B'],
    runtime: { cpu: '2C 12%', mem: '4G/16G', disk: '60/200G' }
  },
  {
    id: 'e2',
    name: '春季促销活动',
    description: '2026年春季大促销活动，全场AI课程8折起',
    status: 'active',
    workbench: 'ecommerce',
    progress: 70,
    updatedAt: '2026-03-21',
    metrics: { revenue: 12500, orders: 89, customers: 67 },
    contributors: 3,
    stars: 12,
    forks: 2,
    tags: ['促销', '春季', '课程'],
    runtime: { cpu: '1C 8%', mem: '2G/16G', disk: '30/200G' }
  },
  {
    id: 'e3',
    name: '企业级设备市场',
    description: '企业级二手设备交易平台，提供质检和售后保障',
    status: 'active',
    workbench: 'ecommerce',
    progress: 60,
    updatedAt: '2026-03-20',
    metrics: { revenue: 8200, orders: 45, customers: 23 },
    contributors: 2,
    stars: 8,
    forks: 1,
    tags: ['B2B', '二手设备', '企业'],
    runtime: { cpu: '1C 5%', mem: '2G/16G', disk: '25/200G' }
  },
  // 开发工作台项目
  {
    id: 'd1',
    name: '智能代码助手',
    description: 'AI驱动的代码生成与审查工具，支持多种编程语言',
    status: 'active',
    workbench: 'dev',
    progress: 75,
    updatedAt: '2026-03-22',
    metrics: { commits: 234, issues: 12, prs: 8 },
    contributors: 6,
    stars: 178,
    forks: 45,
    tags: ['IDE插件', '代码生成', 'AI'],
    runtime: { cpu: '4C 30%', mem: '8G/16G', disk: '80/200G' }
  },
  {
    id: 'd2',
    name: '自动化测试Agent',
    description: '自动化测试用例生成与执行，支持UI和API测试',
    status: 'development',
    workbench: 'dev',
    progress: 40,
    updatedAt: '2026-03-21',
    metrics: { commits: 89, issues: 23, prs: 5 },
    contributors: 3,
    stars: 45,
    forks: 8,
    tags: ['测试', '自动化', 'Agent'],
    runtime: { cpu: '2C 15%', mem: '4G/16G', disk: '40/200G' }
  },
  {
    id: 'd3',
    name: 'API文档生成器',
    description: '根据代码自动生成API文档，支持OpenAPI规范',
    status: 'completed',
    workbench: 'dev',
    progress: 100,
    updatedAt: '2026-03-20',
    metrics: { commits: 156, issues: 0, prs: 0 },
    contributors: 2,
    stars: 89,
    forks: 18,
    tags: ['文档', 'API', '工具'],
    runtime: { cpu: '0C 0%', mem: '0G/16G', disk: '20/200G' }
  },
  // 营销工作台项目
  {
    id: 'm1',
    name: '春季AI狂欢节',
    description: '春季大型营销活动，多渠道推广AI产品',
    status: 'active',
    workbench: 'marketing',
    progress: 80,
    updatedAt: '2026-03-22',
    metrics: { leads: 1234, conversion: 3.2, spend: 5000 },
    contributors: 4,
    stars: 15,
    forks: 3,
    tags: ['活动', '春季', '推广'],
    runtime: { cpu: '2C 10%', mem: '4G/8G', disk: '35/100G' }
  },
  {
    id: 'm2',
    name: '社交媒体矩阵',
    description: '多平台内容分发策略，自动化内容发布',
    status: 'planning',
    workbench: 'marketing',
    progress: 30,
    updatedAt: '2026-03-21',
    metrics: { leads: 0, conversion: 0, spend: 1200 },
    contributors: 2,
    stars: 6,
    forks: 1,
    tags: ['社媒', '自动化', '内容'],
    runtime: { cpu: '1C 5%', mem: '2G/8G', disk: '15/100G' }
  },
  {
    id: 'm3',
    name: 'KOL合作计划',
    description: '与关键意见领袖的合作推广，扩大品牌影响力',
    status: 'active',
    workbench: 'marketing',
    progress: 55,
    updatedAt: '2026-03-20',
    metrics: { leads: 567, conversion: 5.8, spend: 8000 },
    contributors: 3,
    stars: 22,
    forks: 4,
    tags: ['KOL', '合作', '品牌'],
    runtime: { cpu: '1C 8%', mem: '2G/8G', disk: '20/100G' }
  }
];

// 项目状态配置
const statusConfig: Record<string, { label: { zh: string; en: string }; color: string; bgColor: string; borderColor: string; icon: React.ReactNode }> = {
  active: {
    label: { zh: '运行中', en: 'Running' },
    color: 'text-emerald-400',
    bgColor: 'bg-emerald-500/10',
    borderColor: 'border-emerald-500/20',
    icon: <Zap className="w-3 h-3" />
  },
  editing: {
    label: { zh: '编辑中', en: 'Editing' },
    color: 'text-blue-400',
    bgColor: 'bg-blue-500/10',
    borderColor: 'border-blue-500/20',
    icon: <Code2 className="w-3 h-3" />
  },
  paused: {
    label: { zh: '已暂停', en: 'Paused' },
    color: 'text-amber-400',
    bgColor: 'bg-amber-500/10',
    borderColor: 'border-amber-500/20',
    icon: <PauseCircle className="w-3 h-3" />
  },
  completed: {
    label: { zh: '已完成', en: 'Completed' },
    color: 'text-cyan-400',
    bgColor: 'bg-cyan-500/10',
    borderColor: 'border-cyan-500/20',
    icon: <CheckCircle2 className="w-3 h-3" />
  },
  published: {
    label: { zh: '已发布', en: 'Published' },
    color: 'text-purple-400',
    bgColor: 'bg-purple-500/10',
    borderColor: 'border-purple-500/20',
    icon: <Rocket className="w-3 h-3" />
  },
  development: {
    label: { zh: '开发中', en: 'Developing' },
    color: 'text-indigo-400',
    bgColor: 'bg-indigo-500/10',
    borderColor: 'border-indigo-500/20',
    icon: <BrainCircuit className="w-3 h-3" />
  },
  planning: {
    label: { zh: '规划中', en: 'Planning' },
    color: 'text-gray-400',
    bgColor: 'bg-gray-500/10',
    borderColor: 'border-gray-500/20',
    icon: <Target className="w-3 h-3" />
  }
};

// 最近活动数据
const recentActivities = [
  {
    id: 1,
    type: 'workflow',
    message: '工作流 "数据处理流程" 执行完成',
    messageEn: 'Workflow "Data Processing" completed',
    time: '5分钟前',
    timeEn: '5 min ago',
    icon: Workflow,
    color: 'from-blue-500 to-cyan-500'
  },
  {
    id: 2,
    type: 'commit',
    message: '张三提交了代码到 BTC趋势跟踪策略',
    messageEn: 'Alice pushed code to BTC Trend Strategy',
    time: '1小时前',
    timeEn: '1 hour ago',
    icon: GitBranch,
    color: 'from-purple-500 to-pink-500'
  },
  {
    id: 3,
    type: 'agent',
    message: 'AI代理完成代码审查，发现3个问题',
    messageEn: 'AI Agent completed review, found 3 issues',
    time: '2小时前',
    timeEn: '2 hours ago',
    icon: Bot,
    color: 'from-emerald-500 to-teal-500'
  },
  {
    id: 4,
    type: 'order',
    message: '电商工作台收到新订单 #12345',
    messageEn: 'E-commerce received new order #12345',
    time: '3小时前',
    timeEn: '3 hours ago',
    icon: ShoppingBag,
    color: 'from-orange-500 to-amber-500'
  }
];

// 快捷操作
const quickActions = [
  { id: 'workspace', label: 'AI工作空间', labelEn: 'AI Workspace', icon: Bot, color: 'from-blue-500 to-cyan-500', desc: '进入OpenHands', descEn: 'Open OpenHands' },
  { id: 'workflow', label: '工作流', labelEn: 'Workflows', icon: Workflow, color: 'from-purple-500 to-pink-500', desc: '自动化流程', descEn: 'Automation' },
  { id: 'knowledge', label: '知识库', labelEn: 'Knowledge', icon: Database, color: 'from-emerald-500 to-teal-500', desc: '管理文档', descEn: 'Documents' },
  { id: 'billing', label: '计费', labelEn: 'Billing', icon: Wallet, color: 'from-amber-500 to-orange-500', desc: '查看余额', descEn: 'Balance' },
  { id: 'settings', label: '设置', labelEn: 'Settings', icon: Server, color: 'from-rose-500 to-pink-500', desc: '配置项目', descEn: 'Configure' },
];

export function DashboardPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { toast } = useToast();

  const [showCreate, setShowCreate] = React.useState(false);
  const [activeWorkbench, setActiveWorkbench] = useState<WorkbenchType>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [statusFilter, setStatusFilter] = useState<string>('all');

  // 获取用户头部状态
  const { data: headerData, isLoading: headerLoading } = useQuery({
    queryKey: ['user-header'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/header');
      return res;
    },
  });

  // 获取真实项目列表
  const { data: projectsData, isLoading: projectsLoading } = useQuery({
    queryKey: ['my-projects'],
    queryFn: () => listMyProjects({ page: 1, limit: 100 }),
  });

  // 将真实项目映射为仪表盘格式
  const realProjects = useMemo(() => {
    if (!projectsData?.items?.length) return [];
    const categoryMap: Record<string, string> = {
      financial: 'financial',
      quant: 'financial',
      trading: 'financial',
      video: 'video',
      media: 'video',
      ecommerce: 'ecommerce',
      shop: 'ecommerce',
      retail: 'ecommerce',
      dev: 'dev',
      development: 'dev',
      code: 'dev',
      marketing: 'marketing',
      market: 'marketing',
    };
    const getWorkbench = (category?: string | null) => {
      if (!category) return 'dev';
      const key = category.toLowerCase();
      return categoryMap[key] || 'dev';
    };
    const getMetrics = (workbench: string) => {
      switch (workbench) {
        case 'financial': return { pnl24h: 0, pnlTotal: 0, trades: 0 };
        case 'video': return { views: 0, duration: 0, likes: 0 };
        case 'ecommerce': return { revenue: 0, orders: 0, customers: 0 };
        case 'marketing': return { leads: 0, conversion: 0, spend: 0 };
        default: return { commits: 0, issues: 0, prs: 0 };
      }
    };
    return projectsData.items.map((p, index) => {
      const workbench = getWorkbench(p.category) as WorkbenchType;
      const status = p.status || 'active';
      return {
        id: p.id,
        name: p.name,
        description: p.description || '',
        status,
        workbench,
        progress: status === 'completed' ? 100 : status === 'paused' ? 45 : 75,
        updatedAt: p.updated_at ? p.updated_at.split('T')[0] : new Date().toISOString().split('T')[0],
        metrics: getMetrics(workbench),
        contributors: 1 + (index % 4),
        stars: 5 + (index * 3),
        forks: 1 + (index % 3),
        tags: p.category ? [p.category] : ['项目'],
        runtime: { cpu: '1C 10%', mem: '2G/8G', disk: '15/100G' }
      };
    });
  }, [projectsData]);

  const displayProjects = realProjects.length > 0 ? realProjects : demoProjects;

  // 获取工作流统计
  const { data: workflowsData } = useQuery({
    queryKey: ['user-workflows-stats'],
    queryFn: async () => {
      try {
        const res = await apiClient.get<any>('/v2/workflows', { page: 1, limit: 100 });
        const workflows = res.items || [];
        return {
          active: workflows.filter((w: any) => w.status === 'active' || w.status === 'running').length,
          total: workflows.length,
        };
      } catch {
        return { active: 12, total: 28 };
      }
    },
  });

  // 知识库文档数量
  const { data: docsData } = useQuery({
    queryKey: ['knowledge-docs-count'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/knowledge/documents', { page: 1, limit: 1 });
      return res;
    },
    retry: 1,
  });

  const docsTotal = docsData?.total ?? 156;
  const loading = headerLoading || projectsLoading;

  // 运行时信息
  const runtime = headerData?.system?.runtime;
  const gpu = runtime?.gpu;
  const gpuDisplay = gpu
    ? `${gpu.active ?? gpu.total ?? 0}/${gpu.total ?? gpu.active ?? 0}`
    : '5/8';

  // 构建KPI数据
  const kpis = [
    {
      icon: <Flame className="h-5 w-5" />,
      zh: '活跃项目',
      en: 'Active Projects',
      value: String(displayProjects.filter(p => p.status === 'active').length),
      delta: '+3',
      accent: 'from-blue-500 to-indigo-500'
    },
    {
      icon: <Workflow className="h-5 w-5" />,
      zh: '工作流',
      en: 'Workflows',
      value: String(workflowsData?.total || 28),
      delta: '+5',
      accent: 'from-purple-500 to-fuchsia-500'
    },
    {
      icon: <Cpu className="h-5 w-5" />,
      zh: 'GPU使用',
      en: 'GPU Usage',
      value: gpuDisplay,
      delta: '62%',
      accent: 'from-emerald-500 to-green-500'
    },
    {
      icon: <Database className="h-5 w-5" />,
      zh: '知识文档',
      en: 'Documents',
      value: docsTotal >= 1000 ? `${(docsTotal / 1000).toFixed(1)}k` : String(docsTotal),
      delta: '+12',
      accent: 'from-amber-500 to-orange-500'
    },
  ];

  // 根据工作台过滤项目
  const filteredProjects = useMemo(() => {
    let projects = activeWorkbench === 'all'
      ? displayProjects
      : displayProjects.filter(p => p.workbench === activeWorkbench);

    // 搜索过滤
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      projects = projects.filter(p =>
        p.name.toLowerCase().includes(query) ||
        p.description.toLowerCase().includes(query) ||
        p.tags.some((t: string) => t.toLowerCase().includes(query))
      );
    }

    // 状态过滤
    if (statusFilter !== 'all') {
      projects = projects.filter(p => p.status === statusFilter);
    }

    return projects;
  }, [activeWorkbench, searchQuery, statusFilter]);

  // 获取工作台统计
  const workbenchStats = useMemo(() => {
    const stats: Record<WorkbenchType, number> = {
      all: displayProjects.length,
      financial: displayProjects.filter(p => p.workbench === 'financial').length,
      video: displayProjects.filter(p => p.workbench === 'video').length,
      ecommerce: displayProjects.filter(p => p.workbench === 'ecommerce').length,
      dev: displayProjects.filter(p => p.workbench === 'dev').length,
      marketing: displayProjects.filter(p => p.workbench === 'marketing').length
    };
    return stats;
  }, []);

  // 项目卡片组件
  const ProjectCard = ({ project, index }: { project: any; index: number }) => {
    const workbench = workbenches.find(w => w.id === project.workbench) || workbenches[0];
    const status = statusConfig[project.status] || statusConfig.active;

    // 获取指标显示
    const getMetricDisplay = () => {
      if (project.workbench === 'financial' && project.metrics.pnlTotal !== undefined) {
        return {
          value: `${project.metrics.pnlTotal >= 0 ? '+' : ''}${project.metrics.pnlTotal}%`,
          label: isZh ? '总收益' : 'Total PnL',
          positive: project.metrics.pnlTotal >= 0
        };
      }
      if (project.workbench === 'video' && project.metrics.views !== undefined) {
        return {
          value: project.metrics.views > 1000
            ? `${(project.metrics.views / 1000).toFixed(1)}k`
            : String(project.metrics.views),
          label: isZh ? '播放量' : 'Views',
          positive: true
        };
      }
      if (project.workbench === 'ecommerce' && project.metrics.revenue !== undefined) {
        return {
          value: `$${(project.metrics.revenue / 1000).toFixed(1)}k`,
          label: isZh ? '营收' : 'Revenue',
          positive: true
        };
      }
      if (project.workbench === 'dev' && project.metrics.commits !== undefined) {
        return {
          value: String(project.metrics.commits),
          label: isZh ? '提交' : 'Commits',
          positive: true
        };
      }
      if (project.workbench === 'marketing' && project.metrics.leads !== undefined) {
        return {
          value: String(project.metrics.leads),
          label: isZh ? '线索' : 'Leads',
          positive: true
        };
      }
      return null;
    };

    const metric = getMetricDisplay();

    return (
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
        className="group"
      >
        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10 overflow-hidden hover:border-white/20 transition-all duration-300 cursor-pointer h-full"
          onClick={() => navigation.push(`/console/projects/${project.id}`)}>
          <CardContent className="p-0">
            {/* 头部渐变区域 */}
            <div className={`h-20 bg-gradient-to-r ${workbench.gradient} relative overflow-hidden`}>
              <div className="absolute inset-0 bg-black/20" />
              <div className="absolute top-4 right-4 flex items-center gap-2">
                <Badge className={`${status.bgColor} ${status.color} border ${status.borderColor} backdrop-blur-sm`}>
                  <span className="flex items-center gap-1">
                    {status.icon}
                    {status.label[isZh ? 'zh' : 'en']}
                  </span>
                </Badge>
              </div>
              <div className="absolute bottom-4 left-5 flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-white/20 backdrop-blur-sm flex items-center justify-center">
                  {workbench.icon}
                </div>
                <div>
                  <h3 className="font-semibold text-white line-clamp-1">{project.name}</h3>
                  <p className="text-xs text-white/70">{workbench.name[isZh ? 'zh' : 'en']}</p>
                </div>
              </div>
            </div>

            {/* 内容区域 */}
            <div className="p-5">
              {/* 描述 */}
              <p className="text-sm text-gray-400 mb-4 line-clamp-2 h-10">{project.description}</p>

              {/* 标签 */}
              <div className="flex flex-wrap gap-1.5 mb-4">
                {project.tags.slice(0, 3).map((tag: string) => (
                  <Badge key={tag} variant="secondary" className="text-[10px] bg-white/5 text-gray-400 border-white/10">
                    {tag}
                  </Badge>
                ))}
              </div>

              {/* 进度 */}
              <div className="mb-4">
                <div className="flex items-center justify-between text-xs text-gray-400 mb-1.5">
                  <span>{isZh ? '项目进度' : 'Progress'}</span>
                  <span className="text-white font-medium">{project.progress}%</span>
                </div>
                <div className="h-1.5 bg-white/10 rounded-full overflow-hidden">
                  <div
                    className={`h-full rounded-full bg-gradient-to-r ${workbench.gradient} transition-all duration-500`}
                    style={{ width: `${project.progress}%` }}
                  />
                </div>
              </div>

              {/* 运行时资源 */}
              <div className="grid grid-cols-3 gap-2 mb-4 text-[10px] text-gray-500">
                <div className="flex items-center gap-1">
                  <Cpu className="w-3 h-3" />
                  <span>{project.runtime.cpu}</span>
                </div>
                <div className="flex items-center gap-1">
                  <Database className="w-3 h-3" />
                  <span>{project.runtime.mem}</span>
                </div>
                <div className="flex items-center gap-1">
                  <Server className="w-3 h-3" />
                  <span>{project.runtime.disk}</span>
                </div>
              </div>

              {/* 底部信息 */}
              <div className="flex items-center justify-between pt-4 border-t border-white/5">
                <div className="flex items-center gap-3">
                  {/* 贡献者头像 */}
                  <div className="flex -space-x-1.5">
                    {[...Array(Math.min(3, project.contributors))].map((_, i) => (
                      <Avatar key={i} className="w-5 h-5 border border-slate-900">
                        <AvatarFallback className="text-[8px] bg-gradient-to-br from-blue-500 to-purple-500">
                          {String.fromCharCode(65 + i)}
                        </AvatarFallback>
                      </Avatar>
                    ))}
                    {project.contributors > 3 && (
                      <div className="w-5 h-5 rounded-full bg-white/10 flex items-center justify-center text-[8px] text-gray-400 border border-slate-900">
                        +{project.contributors - 3}
                      </div>
                    )}
                  </div>

                  {/* Star和Fork */}
                  <div className="flex items-center gap-2 text-xs text-gray-500">
                    <span className="flex items-center gap-0.5">
                      <Star className="w-3 h-3" />
                      {project.stars}
                    </span>
                    <span className="flex items-center gap-0.5">
                      <GitBranch className="w-3 h-3" />
                      {project.forks}
                    </span>
                  </div>
                </div>

                {/* 指标显示 */}
                {metric && (
                  <div className={`text-right ${metric.positive ? 'text-emerald-400' : 'text-red-400'}`}>
                    <div className="text-sm font-bold">{metric.value}</div>
                    <div className="text-[10px] text-gray-500">{metric.label}</div>
                  </div>
                )}
              </div>
            </div>
          </CardContent>
        </Card>
      </motion.div>
    );
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-2 text-2xl font-bold text-white">
            <BarChart3 className="w-6 h-6 text-violet-400" />
            {isZh ? '项目仪表板' : 'Dashboard'}
          </div>
          <div className="text-sm text-gray-400 mt-1">
            {isZh ? '管理您的AI项目、查看运行状态和团队协作' : 'Manage AI projects, view status and team collaboration'}
          </div>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={()=>navigation.push('/console/billing')} className="border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <Wallet className="w-4 h-4 mr-2" />
            {isZh ? '余额' : 'Balance'}
          </Button>
          <Button onClick={()=>setShowCreate(true)} className="bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-500 hover:to-cyan-500 text-white">
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '新建项目' : 'New Project'}
          </Button>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {kpis.map((kpi, idx) => (
          <motion.div
            key={idx}
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: idx * 0.1 }}
          >
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10 overflow-hidden group hover:border-white/20 transition-all">
              <CardContent className="p-5">
                <div className="flex items-start justify-between">
                  <div>
                    <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-3 group-hover:scale-110 transition-transform`}>
                      {kpi.icon}
                    </div>
                    <p className="text-xs text-gray-400">{isZh ? kpi.zh : kpi.en}</p>
                    <div className="flex items-baseline gap-2 mt-1">
                      <span className="text-2xl font-bold text-white">{kpi.value}</span>
                      {kpi.delta && (
                        <span className="text-xs text-emerald-400 bg-emerald-500/10 px-1.5 py-0.5 rounded">{kpi.delta}</span>
                      )}
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </motion.div>
        ))}
      </div>

      {/* 工作台项目区域 */}
      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10 overflow-hidden">
        <CardHeader className="pb-4">
          <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20">
                <Sparkles className="w-5 h-5 text-blue-400" />
              </div>
              <div>
                <CardTitle className="text-gray-100">{isZh ? '工作台项目' : 'Workbench Projects'}</CardTitle>
                <p className="text-xs text-gray-500">
                  {isZh ? `共 ${filteredProjects.length} 个项目` : `${filteredProjects.length} projects`}
                </p>
              </div>
            </div>

            {/* 搜索和过滤 */}
            <div className="flex items-center gap-2 flex-wrap">
              <div className="relative">
                <Search className="w-4 h-4 text-gray-500 absolute left-3 top-1/2 -translate-y-1/2" />
                <Input
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder={isZh ? '搜索项目...' : 'Search projects...'}
                  className="pl-9 h-9 w-48 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50"
                />
              </div>

              <div className="flex items-center gap-1 bg-white/5 rounded-lg p-1">
                <Button
                  size="sm"
                  variant={statusFilter === 'all' ? 'default' : 'ghost'}
                  onClick={() => setStatusFilter('all')}
                  className={`h-7 text-xs ${statusFilter === 'all' ? 'bg-white/10 text-white' : 'text-gray-500 hover:text-white'}`}
                >
                  {isZh ? '全部' : 'All'}
                </Button>
                <Button
                  size="sm"
                  variant={statusFilter === 'active' ? 'default' : 'ghost'}
                  onClick={() => setStatusFilter('active')}
                  className={`h-7 text-xs ${statusFilter === 'active' ? 'bg-emerald-500/20 text-emerald-400' : 'text-gray-500 hover:text-white'}`}
                >
                  {isZh ? '运行中' : 'Active'}
                </Button>
              </div>

              <div className="flex items-center gap-1 bg-white/5 rounded-lg p-1">
                <Button
                  size="sm"
                  variant={viewMode === 'grid' ? 'default' : 'ghost'}
                  onClick={() => setViewMode('grid')}
                  className={`h-7 w-7 p-0 ${viewMode === 'grid' ? 'bg-white/10 text-white' : 'text-gray-500 hover:text-white'}`}
                >
                  <Grid className="w-4 h-4" />
                </Button>
                <Button
                  size="sm"
                  variant={viewMode === 'list' ? 'default' : 'ghost'}
                  onClick={() => setViewMode('list')}
                  className={`h-7 w-7 p-0 ${viewMode === 'list' ? 'bg-white/10 text-white' : 'text-gray-500 hover:text-white'}`}
                >
                  <List className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </div>
        </CardHeader>

        <CardContent>
          {/* 工作台 Tabs */}
          <Tabs value={activeWorkbench} onValueChange={(v) => setActiveWorkbench(v as WorkbenchType)} className="w-full">
            <TabsList className="w-full justify-start bg-white/5 p-1 mb-6 flex-wrap h-auto gap-1">
              {workbenches.map((workbench) => (
                <TabsTrigger
                  key={workbench.id}
                  value={workbench.id}
                  className={`flex items-center gap-2 px-4 py-2 data-[state=active]:bg-gradient-to-r ${workbench.gradient} data-[state=active]:text-white`}
                >
                  {workbench.icon}
                  <span>{workbench.name[isZh ? 'zh' : 'en']}</span>
                  <span className="ml-1 px-1.5 py-0.5 rounded-full bg-white/20 text-xs">
                    {workbenchStats[workbench.id]}
                  </span>
                </TabsTrigger>
              ))}
            </TabsList>

            <TabsContent value={activeWorkbench} className="mt-0">
              {filteredProjects.length === 0 ? (
                <div className="text-center py-12">
                  <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-white/5 flex items-center justify-center">
                    <FolderOpen className="w-8 h-8 text-gray-500" />
                  </div>
                  <h3 className="text-lg font-medium text-white mb-2">{isZh ? '暂无项目' : 'No projects'}</h3>
                  <Button
                    onClick={() => setShowCreate(true)}
                    className="bg-gradient-to-r from-blue-500 to-cyan-500 text-white"
                  >
                    <Plus className="w-4 h-4 mr-2" />
                    {isZh ? '创建项目' : 'Create Project'}
                  </Button>
                </div>
              ) : (
                <div className={`grid gap-4 ${viewMode === 'grid' ? 'grid-cols-1 md:grid-cols-2 xl:grid-cols-3' : 'grid-cols-1'}`}>
                  {filteredProjects.map((project, index) => (
                    <ProjectCard key={project.id} project={project} index={index} />
                  ))}
                </div>
              )}
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>

      {/* 底部区域：最近活动 + 快捷入口 */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* 最近活动 */}
        <Card className="lg:col-span-2 bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardHeader>
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-xl bg-gradient-to-br from-amber-500/20 to-orange-500/20">
                  <Activity className="w-5 h-5 text-amber-400" />
                </div>
                <CardTitle className="text-gray-100">{isZh ? '最近活动' : 'Recent Activities'}</CardTitle>
              </div>
              <Button variant="ghost" size="sm" className="text-gray-400 hover:text-white">
                {isZh ? '查看全部' : 'View All'}
                <ChevronRight className="w-4 h-4 ml-1" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {recentActivities.map((activity, index) => {
                const Icon = activity.icon;
                return (
                  <motion.div
                    key={activity.id}
                    initial={{ opacity: 0, x: -20 }}
                    animate={{ opacity: 1, x: 0 }}
                    transition={{ delay: index * 0.1 }}
                    className="flex items-center gap-4 p-3 rounded-xl bg-white/5 hover:bg-white/10 transition-colors cursor-pointer group"
                  >
                    <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${activity.color} flex items-center justify-center flex-shrink-0`}>
                      <Icon className="w-5 h-5 text-white" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm text-gray-200 group-hover:text-white transition-colors">{isZh ? activity.message : activity.messageEn}</p>
                      <p className="text-xs text-gray-500">{isZh ? activity.time : activity.timeEn}</p>
                    </div>
                    <ArrowUpRight className="w-4 h-4 text-gray-500 opacity-0 group-hover:opacity-100 transition-opacity" />
                  </motion.div>
                );
              })}
            </div>
          </CardContent>
        </Card>

        {/* 快捷入口 */}
        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardHeader>
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-xl bg-gradient-to-br from-emerald-500/20 to-teal-500/20">
                <Zap className="w-5 h-5 text-emerald-400" />
              </div>
              <CardTitle className="text-gray-100">{isZh ? '快捷入口' : 'Quick Actions'}</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              {quickActions.map((action) => (
                <Button
                  key={action.id}
                  variant="outline"
                  className="w-full justify-start h-auto py-3 px-4 border-white/10 bg-white/5 hover:bg-white/10 hover:border-white/20 text-gray-300 transition-all group"
                  onClick={() => {
                    if (action.id === 'workspace') navigation.push('/console/workspace');
                    if (action.id === 'workflow') navigation.push('/console/workflows');
                    if (action.id === 'knowledge') navigation.push('/console/knowledge');
                    if (action.id === 'billing') navigation.push('/console/billing');
                    if (action.id === 'settings') navigation.push('/console/settings');
                  }}
                >
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${action.color} flex items-center justify-center mr-3 group-hover:scale-110 transition-transform`}>
                    <action.icon className="w-5 h-5 text-white" />
                  </div>
                  <div className="text-left">
                    <div className="font-medium text-white">{isZh ? action.label : action.labelEn}</div>
                    <div className="text-xs text-gray-500">{isZh ? action.desc : action.descEn}</div>
                  </div>
                  <ChevronRight className="w-4 h-4 ml-auto text-gray-500 opacity-0 group-hover:opacity-100 transition-opacity" />
                </Button>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 弹屏：新建项目向导 */}
      <Dialog open={showCreate} onOpenChange={(v)=>setShowCreate(v)}>
        <DialogContent className="max-w-5xl p-0 bg-slate-950 border-white/10 rounded-2xl overflow-hidden">
          <CreateProjectWizard />
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default DashboardPage;
