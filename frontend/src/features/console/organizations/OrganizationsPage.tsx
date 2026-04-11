/**
 * 组织监控中心
 * 展示4个工作台（开发、金融、视频、电商）的AI代理和主代理工作情况
 * 以及人才市场招聘人员的工作分配
 */

import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import {
  Monitor,
  LineChart,
  Video,
  ShoppingBag,
  Bot,
  Users,
  Activity,
  Clock,
  CheckCircle2,
  AlertCircle,
  Play,
  Pause,
  Cpu,
  MemoryStick,
  HardDrive,
  Globe,
  Briefcase,
  UserCheck,
  TrendingUp,
  BarChart3,
  RefreshCw,
  Filter,
  Search,
  ChevronDown,
  ChevronRight,
  MoreHorizontal,
  Zap,
  Server,
  Terminal,
  LayoutGrid,
  List,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

// 工作台类型
 type WorkbenchType = 'dev' | 'financial' | 'video' | 'ecommerce';

interface Workbench {
  id: WorkbenchType;
  name: string;
  nameEn: string;
  icon: React.ElementType;
  color: string;
  bgColor: string;
  podStatus: 'running' | 'stopped' | 'error';
  resourceUsage: {
    cpu: number;
    memory: number;
    disk: number;
  };
}

interface Agent {
  id: string;
  name: string;
  type: 'master' | 'slave';
  workbenchId: WorkbenchType;
  status: 'online' | 'offline' | 'busy' | 'error';
  currentTask?: string;
  taskProgress?: number;
  lastActive: string;
  capabilities: string[];
}

interface HumanMember {
  id: string;
  name: string;
  avatar?: string;
  role: string;
  department: string;
  workbenchId: WorkbenchType;
  status: 'online' | 'offline' | 'busy';
  currentTask?: string;
  joinedAt: string;
  performance: number;
  // 工作量统计
  workload: {
    daily: number;      // 今日工作时长(分钟)
    weekly: number;     // 本周工作时长(分钟)
    monthly: number;    // 本月工作时长(分钟)
    taskCount: number;  // 完成任务数
    completedTasks: number; // 已完成任务数
    pendingTasks: number;   // 待处理任务数
    efficiency: number;     // 工作效率(0-100)
    quality: number;        // 工作质量评分(0-100)
  };
  // 历史记录
  history: WorkHistoryRecord[];
}

// 工作历史记录
interface WorkHistoryRecord {
  id: string;
  date: string;
  taskTitle: string;
  workbenchId: WorkbenchType;
  duration: number;      // 工作时长(分钟)
  status: 'completed' | 'in_progress' | 'pending';
  outputQuality: number; // 产出质量(0-100)
  notes?: string;
}

// 绩效评估
interface PerformanceReview {
  id: string;
  humanId: string;
  period: string;        // 评估周期
  overall: number;       // 综合评分
  efficiency: number;    // 效率评分
  quality: number;       // 质量评分
  teamwork: number;      // 协作评分
  attendance: number;    // 出勤评分
  reviewer: string;
  reviewDate: string;
  comments: string;
}

interface WorkTask {
  id: string;
  title: string;
  description: string;
  workbenchId: WorkbenchType;
  assigneeType: 'agent' | 'human';
  assigneeId: string;
  assigneeName: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  priority: 'low' | 'medium' | 'high' | 'urgent';
  progress: number;
  startTime?: string;
  endTime?: string;
  estimatedDuration: number; // minutes
}

// 4个工作台配置
const WORKBENCHES: Workbench[] = [
  {
    id: 'dev',
    name: '开发工作台',
    nameEn: 'Dev Workbench',
    icon: Monitor,
    color: 'from-orange-500 to-amber-500',
    bgColor: 'bg-orange-500/10',
    podStatus: 'running',
    resourceUsage: { cpu: 65, memory: 72, disk: 45 },
  },
  {
    id: 'financial',
    name: '金融工作台',
    nameEn: 'Financial Workbench',
    icon: LineChart,
    color: 'from-pink-500 to-rose-500',
    bgColor: 'bg-pink-500/10',
    podStatus: 'running',
    resourceUsage: { cpu: 42, memory: 58, disk: 38 },
  },
  {
    id: 'video',
    name: '视频工作台',
    nameEn: 'Video Workbench',
    icon: Video,
    color: 'from-red-500 to-pink-500',
    bgColor: 'bg-red-500/10',
    podStatus: 'running',
    resourceUsage: { cpu: 78, memory: 85, disk: 62 },
  },
  {
    id: 'ecommerce',
    name: '电商工作台',
    nameEn: 'E-commerce Workbench',
    icon: ShoppingBag,
    color: 'from-emerald-500 to-teal-500',
    bgColor: 'bg-emerald-500/10',
    podStatus: 'running',
    resourceUsage: { cpu: 55, memory: 48, disk: 52 },
  },
];

// 模拟AI代理数据
const MOCK_AGENTS: Agent[] = [
  // 开发工作台代理
  { id: 'agent-dev-master', name: 'Dev Master Agent', type: 'master', workbenchId: 'dev', status: 'online', currentTask: '代码审查与优化', taskProgress: 75, lastActive: '2分钟前', capabilities: ['代码生成', '代码审查', 'Bug修复'] },
  { id: 'agent-dev-1', name: 'Frontend Agent', type: 'slave', workbenchId: 'dev', status: 'busy', currentTask: 'React组件开发', taskProgress: 45, lastActive: '5分钟前', capabilities: ['React', 'TypeScript', 'CSS'] },
  { id: 'agent-dev-2', name: 'Backend Agent', type: 'slave', workbenchId: 'dev', status: 'online', currentTask: 'API接口设计', taskProgress: 30, lastActive: '刚刚', capabilities: ['Go', 'Python', '数据库'] },
  { id: 'agent-dev-3', name: 'Test Agent', type: 'slave', workbenchId: 'dev', status: 'offline', lastActive: '2小时前', capabilities: ['单元测试', 'E2E测试', '性能测试'] },

  // 金融工作台代理
  { id: 'agent-fin-master', name: 'Finance Master Agent', type: 'master', workbenchId: 'financial', status: 'online', currentTask: '量化策略回测', taskProgress: 60, lastActive: '3分钟前', capabilities: ['量化分析', '风险评估', '投资组合'] },
  { id: 'agent-fin-1', name: 'Trading Agent', type: 'slave', workbenchId: 'financial', status: 'busy', currentTask: '实时交易监控', taskProgress: 90, lastActive: '1分钟前', capabilities: ['自动交易', '套利', '风控'] },
  { id: 'agent-fin-2', name: 'Analysis Agent', type: 'slave', workbenchId: 'financial', status: 'online', currentTask: '市场趋势分析', taskProgress: 25, lastActive: '10分钟前', capabilities: ['技术分析', '基本面分析', '情绪分析'] },

  // 视频工作台代理
  { id: 'agent-vid-master', name: 'Video Master Agent', type: 'master', workbenchId: 'video', status: 'online', currentTask: '视频渲染队列管理', taskProgress: 80, lastActive: '刚刚', capabilities: ['视频剪辑', '特效合成', '编码优化'] },
  { id: 'agent-vid-1', name: 'Edit Agent', type: 'slave', workbenchId: 'video', status: 'busy', currentTask: '自动剪辑处理', taskProgress: 55, lastActive: '5分钟前', capabilities: ['智能剪辑', '字幕生成', '调色'] },
  { id: 'agent-vid-2', name: 'Render Agent', type: 'slave', workbenchId: 'video', status: 'online', currentTask: '4K视频渲染', taskProgress: 35, lastActive: '8分钟前', capabilities: ['GPU渲染', '分布式渲染', '格式转换'] },

  // 电商工作台代理
  { id: 'agent-eco-master', name: 'E-com Master Agent', type: 'master', workbenchId: 'ecommerce', status: 'online', currentTask: '商品数据同步', taskProgress: 40, lastActive: '4分钟前', capabilities: ['商品管理', '订单处理', '库存同步'] },
  { id: 'agent-eco-1', name: 'Listing Agent', type: 'slave', workbenchId: 'ecommerce', status: 'busy', currentTask: '批量上架商品', taskProgress: 70, lastActive: '6分钟前', capabilities: ['标题优化', '图片处理', '描述生成'] },
  { id: 'agent-eco-2', name: 'Customer Agent', type: 'slave', workbenchId: 'ecommerce', status: 'online', currentTask: '客服自动回复', taskProgress: 50, lastActive: '2分钟前', capabilities: ['智能客服', '售后处理', '投诉管理'] },
];

// 模拟人员数据
const MOCK_HUMANS: HumanMember[] = [
  {
    id: 'human-1', name: '张三', role: '高级开发工程师', department: '技术研发', workbenchId: 'dev', status: 'online', currentTask: '架构设计评审', joinedAt: '2024-01-15', performance: 95,
    workload: {
      daily: 420, weekly: 2120, monthly: 8560,
      taskCount: 12, completedTasks: 10, pendingTasks: 2,
      efficiency: 92, quality: 95
    },
    history: [
      { id: 'wh-1', date: '2024-03-21', taskTitle: '架构设计评审', workbenchId: 'dev', duration: 180, status: 'completed', outputQuality: 95, notes: '完成核心模块设计' },
      { id: 'wh-2', date: '2024-03-20', taskTitle: 'API接口优化', workbenchId: 'dev', duration: 240, status: 'completed', outputQuality: 92 },
      { id: 'wh-3', date: '2024-03-19', taskTitle: '代码审查', workbenchId: 'dev', duration: 120, status: 'completed', outputQuality: 90 },
    ]
  },
  {
    id: 'human-2', name: '李四', role: '量化分析师', department: '金融工程', workbenchId: 'financial', status: 'busy', currentTask: '策略模型优化', joinedAt: '2024-02-01', performance: 88,
    workload: {
      daily: 380, weekly: 1890, monthly: 7680,
      taskCount: 8, completedTasks: 6, pendingTasks: 2,
      efficiency: 85, quality: 88
    },
    history: [
      { id: 'wh-4', date: '2024-03-21', taskTitle: '策略模型优化', workbenchId: 'financial', duration: 300, status: 'in_progress', outputQuality: 88 },
      { id: 'wh-5', date: '2024-03-20', taskTitle: '风险评估报告', workbenchId: 'financial', duration: 180, status: 'completed', outputQuality: 90 },
    ]
  },
  {
    id: 'human-3', name: '王五', role: '视频剪辑师', department: '内容创作', workbenchId: 'video', status: 'online', currentTask: '宣传片制作', joinedAt: '2024-01-20', performance: 92,
    workload: {
      daily: 360, weekly: 1820, monthly: 7420,
      taskCount: 15, completedTasks: 14, pendingTasks: 1,
      efficiency: 90, quality: 93
    },
    history: [
      { id: 'wh-6', date: '2024-03-21', taskTitle: '宣传片制作', workbenchId: 'video', duration: 360, status: 'completed', outputQuality: 93 },
      { id: 'wh-7', date: '2024-03-20', taskTitle: '产品视频剪辑', workbenchId: 'video', duration: 280, status: 'completed', outputQuality: 91 },
    ]
  },
  {
    id: 'human-4', name: '赵六', role: '电商运营', department: '电商运营', workbenchId: 'ecommerce', status: 'offline', currentTask: '活动策划', joinedAt: '2024-03-01', performance: 85,
    workload: {
      daily: 280, weekly: 1420, monthly: 5680,
      taskCount: 10, completedTasks: 8, pendingTasks: 2,
      efficiency: 82, quality: 85
    },
    history: [
      { id: 'wh-8', date: '2024-03-21', taskTitle: '活动策划', workbenchId: 'ecommerce', duration: 240, status: 'completed', outputQuality: 85 },
      { id: 'wh-9', date: '2024-03-20', taskTitle: '商品上架审核', workbenchId: 'ecommerce', duration: 180, status: 'completed', outputQuality: 84 },
    ]
  },
  {
    id: 'human-5', name: '钱七', role: '前端开发', department: '技术研发', workbenchId: 'dev', status: 'online', currentTask: 'UI组件开发', joinedAt: '2024-02-15', performance: 90,
    workload: {
      daily: 400, weekly: 1980, monthly: 7920,
      taskCount: 14, completedTasks: 12, pendingTasks: 2,
      efficiency: 88, quality: 90
    },
    history: [
      { id: 'wh-10', date: '2024-03-21', taskTitle: 'UI组件开发', workbenchId: 'dev', duration: 320, status: 'in_progress', outputQuality: 90 },
      { id: 'wh-11', date: '2024-03-20', taskTitle: '页面响应式适配', workbenchId: 'dev', duration: 260, status: 'completed', outputQuality: 89 },
    ]
  },
  {
    id: 'human-6', name: '孙八', role: '数据分析师', department: '数据分析', workbenchId: 'financial', status: 'busy', currentTask: '报表自动化', joinedAt: '2024-01-10', performance: 87,
    workload: {
      daily: 390, weekly: 1950, monthly: 7860,
      taskCount: 9, completedTasks: 7, pendingTasks: 2,
      efficiency: 86, quality: 87
    },
    history: [
      { id: 'wh-12', date: '2024-03-21', taskTitle: '报表自动化', workbenchId: 'financial', duration: 300, status: 'in_progress', outputQuality: 87 },
      { id: 'wh-13', date: '2024-03-20', taskTitle: '数据清洗', workbenchId: 'financial', duration: 240, status: 'completed', outputQuality: 88 },
    ]
  },
];

// 模拟绩效评估数据
const MOCK_PERFORMANCE_REVIEWS: PerformanceReview[] = [
  { id: 'pr-1', humanId: 'human-1', period: '2024-Q1', overall: 95, efficiency: 93, quality: 96, teamwork: 95, attendance: 98, reviewer: '技术总监', reviewDate: '2024-03-15', comments: '工作出色，技术能力强，团队协作好' },
  { id: 'pr-2', humanId: 'human-2', period: '2024-Q1', overall: 88, efficiency: 85, quality: 90, teamwork: 88, attendance: 95, reviewer: '金融主管', reviewDate: '2024-03-15', comments: '分析能力优秀，需要提高文档质量' },
  { id: 'pr-3', humanId: 'human-3', period: '2024-Q1', overall: 92, efficiency: 90, quality: 93, teamwork: 92, attendance: 96, reviewer: '内容总监', reviewDate: '2024-03-15', comments: '创意十足，交付质量高' },
];

// 模拟任务数据
const MOCK_TASKS: WorkTask[] = [
  { id: 'task-1', title: '智能合约开发', description: '开发代币合约', workbenchId: 'dev', assigneeType: 'agent', assigneeId: 'agent-dev-master', assigneeName: 'Dev Master Agent', status: 'running', priority: 'high', progress: 65, startTime: '2024-03-21T09:00:00Z', estimatedDuration: 240 },
  { id: 'task-2', title: 'API性能优化', description: '优化网关响应速度', workbenchId: 'dev', assigneeType: 'human', assigneeId: 'human-1', assigneeName: '张三', status: 'running', priority: 'urgent', progress: 40, startTime: '2024-03-21T10:00:00Z', estimatedDuration: 180 },
  { id: 'task-3', title: '量化策略回测', description: '回测新策略', workbenchId: 'financial', assigneeType: 'agent', assigneeId: 'agent-fin-master', assigneeName: 'Finance Master Agent', status: 'running', priority: 'high', progress: 60, startTime: '2024-03-21T08:30:00Z', estimatedDuration: 360 },
  { id: 'task-4', title: '风险评估报告', description: '生成月度风险报告', workbenchId: 'financial', assigneeType: 'human', assigneeId: 'human-2', assigneeName: '李四', status: 'pending', priority: 'medium', progress: 0, estimatedDuration: 120 },
  { id: 'task-5', title: '产品视频剪辑', description: '新产品发布视频', workbenchId: 'video', assigneeType: 'human', assigneeId: 'human-3', assigneeName: '王五', status: 'running', priority: 'high', progress: 75, startTime: '2024-03-21T09:30:00Z', estimatedDuration: 300 },
  { id: 'task-6', title: '4K渲染任务', description: '宣传片渲染', workbenchId: 'video', assigneeType: 'agent', assigneeId: 'agent-vid-2', assigneeName: 'Render Agent', status: 'running', priority: 'urgent', progress: 35, startTime: '2024-03-21T07:00:00Z', estimatedDuration: 480 },
  { id: 'task-7', title: '商品批量上架', description: '新品上架处理', workbenchId: 'ecommerce', assigneeType: 'agent', assigneeId: 'agent-eco-1', assigneeName: 'Listing Agent', status: 'running', priority: 'medium', progress: 70, startTime: '2024-03-21T10:00:00Z', estimatedDuration: 150 },
  { id: 'task-8', title: '客服质检', description: '检查客服回复质量', workbenchId: 'ecommerce', assigneeType: 'human', assigneeId: 'human-4', assigneeName: '赵六', status: 'completed', priority: 'low', progress: 100, startTime: '2024-03-21T08:00:00Z', endTime: '2024-03-21T09:30:00Z', estimatedDuration: 90 },
];

// 状态配置
const statusConfig = {
  online: { label: '在线', color: 'text-emerald-400', bg: 'bg-emerald-500/20', dot: 'bg-emerald-500' },
  offline: { label: '离线', color: 'text-gray-400', bg: 'bg-gray-500/20', dot: 'bg-gray-500' },
  busy: { label: '忙碌', color: 'text-amber-400', bg: 'bg-amber-500/20', dot: 'bg-amber-500' },
  error: { label: '异常', color: 'text-red-400', bg: 'bg-red-500/20', dot: 'bg-red-500' },
  running: { label: '运行中', color: 'text-blue-400', bg: 'bg-blue-500/20', dot: 'bg-blue-500' },
  pending: { label: '待执行', color: 'text-gray-400', bg: 'bg-gray-500/20', dot: 'bg-gray-500' },
  completed: { label: '已完成', color: 'text-emerald-400', bg: 'bg-emerald-500/20', dot: 'bg-emerald-500' },
  failed: { label: '失败', color: 'text-red-400', bg: 'bg-red-500/20', dot: 'bg-red-500' },
  stopped: { label: '已停止', color: 'text-gray-400', bg: 'bg-gray-500/20', dot: 'bg-gray-500' },
};

const priorityConfig = {
  low: { label: '低', color: 'bg-gray-500/20 text-gray-400' },
  medium: { label: '中', color: 'bg-blue-500/20 text-blue-400' },
  high: { label: '高', color: 'bg-amber-500/20 text-amber-400' },
  urgent: { label: '紧急', color: 'bg-red-500/20 text-red-400' },
};

export function OrganizationsPage() {
  const { isZh } = useLanguage();
  const [selectedWorkbench, setSelectedWorkbench] = useState<WorkbenchType | 'all'>('all');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [searchQuery, setSearchQuery] = useState('');
  const [activeTab, setActiveTab] = useState('overview');

  // 过滤数据
  const filteredAgents = MOCK_AGENTS.filter(agent => {
    const matchWorkbench = selectedWorkbench === 'all' || agent.workbenchId === selectedWorkbench;
    const matchSearch = agent.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                       agent.currentTask?.toLowerCase().includes(searchQuery.toLowerCase());
    return matchWorkbench && matchSearch;
  });

  const filteredHumans = MOCK_HUMANS.filter(human => {
    const matchWorkbench = selectedWorkbench === 'all' || human.workbenchId === selectedWorkbench;
    const matchSearch = human.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                       human.currentTask?.toLowerCase().includes(searchQuery.toLowerCase());
    return matchWorkbench && matchSearch;
  });

  const filteredTasks = MOCK_TASKS.filter(task => {
    const matchWorkbench = selectedWorkbench === 'all' || task.workbenchId === selectedWorkbench;
    const matchSearch = task.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
                       task.assigneeName.toLowerCase().includes(searchQuery.toLowerCase());
    return matchWorkbench && matchSearch;
  });

  // 统计数据
  const stats = {
    totalAgents: MOCK_AGENTS.length,
    onlineAgents: MOCK_AGENTS.filter(a => a.status === 'online' || a.status === 'busy').length,
    totalHumans: MOCK_HUMANS.length,
    onlineHumans: MOCK_HUMANS.filter(h => h.status === 'online' || h.status === 'busy').length,
    runningTasks: MOCK_TASKS.filter(t => t.status === 'running').length,
    pendingTasks: MOCK_TASKS.filter(t => t.status === 'pending').length,
    completedTasks: MOCK_TASKS.filter(t => t.status === 'completed').length,
  };

  // 工作台卡片
  const WorkbenchCard = ({ workbench }: { workbench: Workbench }) => {
    const Icon = workbench.icon;
    const workbenchAgents = MOCK_AGENTS.filter(a => a.workbenchId === workbench.id);
    const workbenchHumans = MOCK_HUMANS.filter(h => h.workbenchId === workbench.id);
    const activeAgents = workbenchAgents.filter(a => a.status === 'online' || a.status === 'busy').length;
    const activeHumans = workbenchHumans.filter(h => h.status === 'online' || h.status === 'busy').length;

    return (
      <motion.div
        whileHover={{ scale: 1.02 }}
        className={`rounded-xl border border-white/10 ${workbench.bgColor} backdrop-blur-xl p-4 cursor-pointer transition-all hover:border-white/20`}
        onClick={() => setSelectedWorkbench(workbench.id)}
      >
        <div className="flex items-start justify-between mb-3">
          <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${workbench.color} flex items-center justify-center`}>
            <Icon className="w-5 h-5 text-white" />
          </div>
          <Badge className={`${statusConfig[workbench.podStatus].bg} ${statusConfig[workbench.podStatus].color} border-0`}>
            {isZh ? statusConfig[workbench.podStatus].label : workbench.podStatus}
          </Badge>
        </div>

        <h3 className="text-lg font-semibold text-white mb-1">{isZh ? workbench.name : workbench.nameEn}</h3>
        <p className="text-sm text-gray-400 mb-4">AIZC Pod {isZh ? '运行中' : 'Running'}</p>

        <div className="space-y-3">
          <div className="flex items-center justify-between text-sm">
            <span className="text-gray-400 flex items-center gap-1.5">
              <Bot className="w-4 h-4" /> {isZh ? 'AI代理' : 'AI Agents'}
            </span>
            <span className="text-white font-medium">{activeAgents}/{workbenchAgents.length}</span>
          </div>
          <div className="flex items-center justify-between text-sm">
            <span className="text-gray-400 flex items-center gap-1.5">
              <Users className="w-4 h-4" /> {isZh ? '人员' : 'Humans'}
            </span>
            <span className="text-white font-medium">{activeHumans}/{workbenchHumans.length}</span>
          </div>
        </div>

        <div className="mt-4 pt-3 border-t border-white/10 space-y-2">
          <div className="flex items-center gap-2">
            <Cpu className="w-4 h-4 text-gray-500" />
            <Progress value={workbench.resourceUsage.cpu} className="h-1.5 flex-1 bg-white/10" />
            <span className="text-xs text-gray-400 w-8">{workbench.resourceUsage.cpu}%</span>
          </div>
          <div className="flex items-center gap-2">
            <MemoryStick className="w-4 h-4 text-gray-500" />
            <Progress value={workbench.resourceUsage.memory} className="h-1.5 flex-1 bg-white/10" />
            <span className="text-xs text-gray-400 w-8">{workbench.resourceUsage.memory}%</span>
          </div>
        </div>
      </motion.div>
    );
  };

  // 代理行组件
  const AgentRow = ({ agent }: { agent: Agent }) => {
    const workbench = WORKBENCHES.find(w => w.id === agent.workbenchId);
    const status = statusConfig[agent.status];

    return (
      <TableRow className="hover:bg-white/5 border-white/5">
        <TableCell>
          <div className="flex items-center gap-3">
            <div className="relative">
              <div className="w-9 h-9 rounded-lg bg-gradient-to-br from-purple-500 to-blue-500 flex items-center justify-center">
                <Bot className="w-4 h-4 text-white" />
              </div>
              <span className={`absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full border-2 border-slate-900 ${status.dot}`} />
            </div>
            <div>
              <p className="font-medium text-gray-200">{agent.name}</p>
              <p className="text-xs text-gray-500">{agent.type === 'master' ? (isZh ? '主代理' : 'Master') : (isZh ? '从代理' : 'Slave')}</p>
            </div>
          </div>
        </TableCell>
        <TableCell>
          {workbench && (
            <div className="flex items-center gap-1.5">
              <workbench.icon className="w-4 h-4 text-gray-400" />
              <span className="text-sm text-gray-300">{isZh ? workbench.name : workbench.nameEn}</span>
            </div>
          )}
        </TableCell>
        <TableCell>
          <Badge className={`${status.bg} ${status.color} border-0`}>
            {isZh ? status.label : agent.status}
          </Badge>
        </TableCell>
        <TableCell>
          {agent.currentTask ? (
            <div className="space-y-1">
              <p className="text-sm text-gray-300 truncate max-w-[200px]">{agent.currentTask}</p>
              <Progress value={agent.taskProgress} className="h-1 w-24 bg-white/10" />
            </div>
          ) : (
            <span className="text-sm text-gray-500">{isZh ? '空闲' : 'Idle'}</span>
          )}
        </TableCell>
        <TableCell>
          <div className="flex flex-wrap gap-1">
            {agent.capabilities.slice(0, 2).map(cap => (
              <Badge key={cap} variant="secondary" className="bg-white/5 text-gray-400 text-xs">
                {cap}
              </Badge>
            ))}
          </div>
        </TableCell>
        <TableCell className="text-right text-sm text-gray-400">{agent.lastActive}</TableCell>
      </TableRow>
    );
  };

  // 人员行组件
  const HumanRow = ({ human }: { human: HumanMember }) => {
    const workbench = WORKBENCHES.find(w => w.id === human.workbenchId);
    const status = statusConfig[human.status];

    return (
      <TableRow className="hover:bg-white/5 border-white/5">
        <TableCell>
          <div className="flex items-center gap-3">
            <Avatar className="w-9 h-9 ring-2 ring-white/10">
              <AvatarImage src={human.avatar} />
              <AvatarFallback className="bg-gradient-to-br from-emerald-500 to-cyan-500 text-white text-sm">
                {human.name.charAt(0)}
              </AvatarFallback>
            </Avatar>
            <div>
              <p className="font-medium text-gray-200">{human.name}</p>
              <p className="text-xs text-gray-500">{human.role}</p>
            </div>
          </div>
        </TableCell>
        <TableCell>
          {workbench && (
            <div className="flex items-center gap-1.5">
              <workbench.icon className="w-4 h-4 text-gray-400" />
              <span className="text-sm text-gray-300">{isZh ? workbench.name : workbench.nameEn}</span>
            </div>
          )}
        </TableCell>
        <TableCell>
          <Badge className={`${status.bg} ${status.color} border-0`}>
            {isZh ? status.label : human.status}
          </Badge>
        </TableCell>
        <TableCell>
          {human.currentTask ? (
            <span className="text-sm text-gray-300">{human.currentTask}</span>
          ) : (
            <span className="text-sm text-gray-500">{isZh ? '空闲' : 'Idle'}</span>
          )}
        </TableCell>
        <TableCell>
          <div className="flex items-center gap-2">
            <Progress value={human.performance} className="h-1.5 w-16 bg-white/10" />
            <span className="text-sm text-gray-400">{human.performance}%</span>
          </div>
        </TableCell>
        <TableCell className="text-right text-sm text-gray-400">{human.joinedAt}</TableCell>
      </TableRow>
    );
  };

  // 任务行组件
  const TaskRow = ({ task }: { task: WorkTask }) => {
    const workbench = WORKBENCHES.find(w => w.id === task.workbenchId);
    const status = statusConfig[task.status];
    const priority = priorityConfig[task.priority];

    return (
      <TableRow className="hover:bg-white/5 border-white/5">
        <TableCell>
          <div>
            <p className="font-medium text-gray-200">{task.title}</p>
            <p className="text-xs text-gray-500 truncate max-w-[200px]">{task.description}</p>
          </div>
        </TableCell>
        <TableCell>
          {workbench && (
            <div className="flex items-center gap-1.5">
              <workbench.icon className="w-4 h-4 text-gray-400" />
              <span className="text-sm text-gray-300">{isZh ? workbench.name : workbench.nameEn}</span>
            </div>
          )}
        </TableCell>
        <TableCell>
          <div className="flex items-center gap-2">
            {task.assigneeType === 'agent' ? (
              <Bot className="w-4 h-4 text-purple-400" />
            ) : (
              <Users className="w-4 h-4 text-emerald-400" />
            )}
            <span className="text-sm text-gray-300">{task.assigneeName}</span>
          </div>
        </TableCell>
        <TableCell>
          <div className="flex items-center gap-2">
            <Badge className={`${status.bg} ${status.color} border-0`}>
              {isZh ? status.label : task.status}
            </Badge>
            <Badge className={`${priority.color} border-0`}>
              {isZh ? priority.label : task.priority}
            </Badge>
          </div>
        </TableCell>
        <TableCell>
          <div className="flex items-center gap-2">
            <Progress value={task.progress} className="h-1.5 w-20 bg-white/10" />
            <span className="text-sm text-gray-400">{task.progress}%</span>
          </div>
        </TableCell>
        <TableCell className="text-right text-sm text-gray-400">
          {task.startTime ? new Date(task.startTime).toLocaleTimeString() : '-'}
        </TableCell>
      </TableRow>
    );
  };

  return (
    <div className="space-y-6 p-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-2 text-2xl font-bold text-white">
            <LayoutGrid className="w-6 h-6 text-violet-400" />
            {isZh ? '组织监控中心' : 'Organization Monitor'}
          </div>
          <div className="text-sm text-gray-400 mt-1">
            {isZh ? '监控4个工作台的AI代理和人员工作状态' : 'Monitor AI agents and human workers across 4 workbenches'}
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" className="border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <RefreshCw className="w-4 h-4 mr-1" />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-400">{isZh ? 'AI代理总数' : 'Total Agents'}</p>
                <p className="text-2xl font-bold text-white">{stats.totalAgents}</p>
              </div>
              <div className="w-10 h-10 rounded-lg bg-purple-500/20 flex items-center justify-center">
                <Bot className="w-5 h-5 text-purple-400" />
              </div>
            </div>
            <div className="mt-2 flex items-center gap-2 text-sm">
              <span className="text-emerald-400">{stats.onlineAgents} {isZh ? '在线' : 'Online'}</span>
              <span className="text-gray-500">/</span>
              <span className="text-gray-400">{stats.totalAgents - stats.onlineAgents} {isZh ? '离线' : 'Offline'}</span>
            </div>
          </CardContent>
        </Card>

        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-400">{isZh ? '人员总数' : 'Total Humans'}</p>
                <p className="text-2xl font-bold text-white">{stats.totalHumans}</p>
              </div>
              <div className="w-10 h-10 rounded-lg bg-emerald-500/20 flex items-center justify-center">
                <Users className="w-5 h-5 text-emerald-400" />
              </div>
            </div>
            <div className="mt-2 flex items-center gap-2 text-sm">
              <span className="text-emerald-400">{stats.onlineHumans} {isZh ? '在线' : 'Online'}</span>
              <span className="text-gray-500">/</span>
              <span className="text-gray-400">{stats.totalHumans - stats.onlineHumans} {isZh ? '离线' : 'Offline'}</span>
            </div>
          </CardContent>
        </Card>

        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-400">{isZh ? '运行中任务' : 'Running Tasks'}</p>
                <p className="text-2xl font-bold text-white">{stats.runningTasks}</p>
              </div>
              <div className="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
                <Activity className="w-5 h-5 text-blue-400" />
              </div>
            </div>
            <div className="mt-2 flex items-center gap-2 text-sm">
              <span className="text-amber-400">{stats.pendingTasks} {isZh ? '待执行' : 'Pending'}</span>
              <span className="text-gray-500">/</span>
              <span className="text-emerald-400">{stats.completedTasks} {isZh ? '已完成' : 'Done'}</span>
            </div>
          </CardContent>
        </Card>

        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-400">{isZh ? '活跃工作台' : 'Active Workbenches'}</p>
                <p className="text-2xl font-bold text-white">4/4</p>
              </div>
              <div className="w-10 h-10 rounded-lg bg-amber-500/20 flex items-center justify-center">
                <Server className="w-5 h-5 text-amber-400" />
              </div>
            </div>
            <div className="mt-2 text-sm text-emerald-400">
              {isZh ? '所有POD运行正常' : 'All PODs running'}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 工作台概览 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {WORKBENCHES.map(workbench => (
          <WorkbenchCard key={workbench.id} workbench={workbench} />
        ))}
      </div>

      {/* 过滤和搜索 */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div className="flex items-center gap-2">
          <Select value={selectedWorkbench} onValueChange={(v) => setSelectedWorkbench(v as WorkbenchType | 'all')}>
            <SelectTrigger className="w-40 bg-slate-900/50 border-white/10 text-gray-200">
              <SelectValue placeholder={isZh ? '选择工作台' : 'Select Workbench'} />
            </SelectTrigger>
            <SelectContent className="bg-slate-900 border-white/10">
              <SelectItem value="all">{isZh ? '全部工作台' : 'All Workbenches'}</SelectItem>
              {WORKBENCHES.map(w => (
                <SelectItem key={w.id} value={w.id}>{isZh ? w.name : w.nameEn}</SelectItem>
              ))}
            </SelectContent>
          </Select>

          <div className="relative">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
            <Input
              placeholder={isZh ? '搜索代理或人员...' : 'Search agents or humans...'}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-9 w-64 bg-slate-900/50 border-white/10 text-gray-200 placeholder:text-gray-500"
            />
          </div>
        </div>

        <div className="flex items-center gap-2">
          <Button
            variant={viewMode === 'grid' ? 'default' : 'outline'}
            size="sm"
            onClick={() => setViewMode('grid')}
            className={viewMode === 'grid' ? 'bg-blue-600 hover:bg-blue-500' : 'border-white/10 bg-white/5 hover:bg-white/10 text-gray-300'}
          >
            <LayoutGrid className="w-4 h-4" />
          </Button>
          <Button
            variant={viewMode === 'list' ? 'default' : 'outline'}
            size="sm"
            onClick={() => setViewMode('list')}
            className={viewMode === 'list' ? 'bg-blue-600 hover:bg-blue-500' : 'border-white/10 bg-white/5 hover:bg-white/10 text-gray-300'}
          >
            <List className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* 详细数据标签页 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
        <TabsList className="bg-slate-900/50 border border-white/10 p-1">
          <TabsTrigger value="overview" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            {isZh ? '总览' : 'Overview'}
          </TabsTrigger>
          <TabsTrigger value="agents" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            <Bot className="w-4 h-4 mr-1" />
            {isZh ? 'AI代理' : 'AI Agents'} ({filteredAgents.length})
          </TabsTrigger>
          <TabsTrigger value="humans" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            <Users className="w-4 h-4 mr-1" />
            {isZh ? '人员' : 'Humans'} ({filteredHumans.length})
          </TabsTrigger>
          <TabsTrigger value="workload" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            <BarChart3 className="w-4 h-4 mr-1" />
            {isZh ? '工作量' : 'Workload'}
          </TabsTrigger>
          <TabsTrigger value="performance" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            <TrendingUp className="w-4 h-4 mr-1" />
            {isZh ? '绩效评估' : 'Performance'}
          </TabsTrigger>
          <TabsTrigger value="tasks" className="data-[state=active]:bg-blue-600 text-gray-300 data-[state=active]:text-white">
            <Activity className="w-4 h-4 mr-1" />
            {isZh ? '任务' : 'Tasks'} ({filteredTasks.length})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="mt-4 space-y-4">
          {/* 运行中任务概览 */}
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardHeader>
              <CardTitle className="text-gray-100 flex items-center gap-2">
                <Zap className="w-5 h-5 text-amber-400" />
                {isZh ? '运行中任务' : 'Running Tasks'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {filteredTasks.filter(t => t.status === 'running').slice(0, 4).map(task => (
                  <div key={task.id} className="p-3 rounded-lg bg-white/5 border border-white/10">
                    <div className="flex items-center justify-between mb-2">
                      <span className="text-sm font-medium text-gray-200">{task.title}</span>
                      <Badge className={`${priorityConfig[task.priority].color} border-0`}>
                        {isZh ? priorityConfig[task.priority].label : task.priority}
                      </Badge>
                    </div>
                    <div className="flex items-center gap-2 text-xs text-gray-400 mb-2">
                      {task.assigneeType === 'agent' ? <Bot className="w-3 h-3" /> : <Users className="w-3 h-3" />}
                      <span>{task.assigneeName}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <Progress value={task.progress} className="h-1.5 flex-1 bg-white/10" />
                      <span className="text-xs text-gray-400 w-8">{task.progress}%</span>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>

          {/* 活跃代理和人员 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardHeader>
                <CardTitle className="text-gray-100 flex items-center gap-2">
                  <Bot className="w-5 h-5 text-purple-400" />
                  {isZh ? '活跃AI代理' : 'Active AI Agents'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  {filteredAgents.filter(a => a.status === 'online' || a.status === 'busy').slice(0, 4).map(agent => (
                    <div key={agent.id} className="flex items-center justify-between p-2 rounded-lg bg-white/5">
                      <div className="flex items-center gap-2">
                        <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-purple-500 to-blue-500 flex items-center justify-center">
                          <Bot className="w-4 h-4 text-white" />
                        </div>
                        <div>
                          <p className="text-sm font-medium text-gray-200">{agent.name}</p>
                          <p className="text-xs text-gray-500 truncate max-w-[150px]">{agent.currentTask || (isZh ? '空闲' : 'Idle')}</p>
                        </div>
                      </div>
                      {agent.taskProgress && (
                        <div className="flex items-center gap-2">
                          <Progress value={agent.taskProgress} className="h-1 w-16 bg-white/10" />
                          <span className="text-xs text-gray-400">{agent.taskProgress}%</span>
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>

            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardHeader>
                <CardTitle className="text-gray-100 flex items-center gap-2">
                  <Users className="w-5 h-5 text-emerald-400" />
                  {isZh ? '活跃人员' : 'Active Humans'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  {filteredHumans.filter(h => h.status === 'online' || h.status === 'busy').slice(0, 4).map(human => (
                    <div key={human.id} className="flex items-center justify-between p-2 rounded-lg bg-white/5">
                      <div className="flex items-center gap-2">
                        <Avatar className="w-8 h-8">
                          <AvatarFallback className="bg-gradient-to-br from-emerald-500 to-cyan-500 text-white text-xs">
                            {human.name.charAt(0)}
                          </AvatarFallback>
                        </Avatar>
                        <div>
                          <p className="text-sm font-medium text-gray-200">{human.name}</p>
                          <p className="text-xs text-gray-500">{human.currentTask || (isZh ? '空闲' : 'Idle')}</p>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Progress value={human.performance} className="h-1 w-12 bg-white/10" />
                        <span className="text-xs text-gray-400">{human.performance}%</span>
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="agents" className="mt-4">
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <ScrollArea className="h-[500px]">
              <Table>
                <TableHeader>
                  <TableRow className="border-white/10 hover:bg-transparent">
                    <TableHead className="text-gray-400">{isZh ? '代理' : 'Agent'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '工作台' : 'Workbench'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '当前任务' : 'Current Task'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '能力' : 'Capabilities'}</TableHead>
                    <TableHead className="text-gray-400 text-right">{isZh ? '最后活跃' : 'Last Active'}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredAgents.map(agent => <AgentRow key={agent.id} agent={agent} />)}
                </TableBody>
              </Table>
            </ScrollArea>
          </Card>
        </TabsContent>

        <TabsContent value="humans" className="mt-4">
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <ScrollArea className="h-[500px]">
              <Table>
                <TableHeader>
                  <TableRow className="border-white/10 hover:bg-transparent">
                    <TableHead className="text-gray-400">{isZh ? '人员' : 'Human'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '工作台' : 'Workbench'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '当前任务' : 'Current Task'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '绩效' : 'Performance'}</TableHead>
                    <TableHead className="text-gray-400 text-right">{isZh ? '加入时间' : 'Joined'}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredHumans.map(human => <HumanRow key={human.id} human={human} />)}
                </TableBody>
              </Table>
            </ScrollArea>
          </Card>
        </TabsContent>

        <TabsContent value="tasks" className="mt-4">
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <ScrollArea className="h-[500px]">
              <Table>
                <TableHeader>
                  <TableRow className="border-white/10 hover:bg-transparent">
                    <TableHead className="text-gray-400">{isZh ? '任务' : 'Task'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '工作台' : 'Workbench'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '执行者' : 'Assignee'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '状态/优先级' : 'Status/Priority'}</TableHead>
                    <TableHead className="text-gray-400">{isZh ? '进度' : 'Progress'}</TableHead>
                    <TableHead className="text-gray-400 text-right">{isZh ? '开始时间' : 'Start Time'}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredTasks.map(task => <TaskRow key={task.id} task={task} />)}
                </TableBody>
              </Table>
            </ScrollArea>
          </Card>
        </TabsContent>

        {/* 工作量统计标签页 */}
        <TabsContent value="workload" className="mt-4 space-y-4">
          {/* 工作量概览卡片 */}
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '今日总工作时长' : 'Today Work Hours'}</p>
                    <p className="text-2xl font-bold text-white">{(filteredHumans.reduce((sum, h) => sum + h.workload.daily, 0) / 60).toFixed(1)}h</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
                    <Clock className="w-5 h-5 text-blue-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '本周总工作时长' : 'Weekly Work Hours'}</p>
                    <p className="text-2xl font-bold text-white">{(filteredHumans.reduce((sum, h) => sum + h.workload.weekly, 0) / 60).toFixed(1)}h</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-purple-500/20 flex items-center justify-center">
                    <BarChart3 className="w-5 h-5 text-purple-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '完成任务总数' : 'Completed Tasks'}</p>
                    <p className="text-2xl font-bold text-white">{filteredHumans.reduce((sum, h) => sum + h.workload.completedTasks, 0)}</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-emerald-500/20 flex items-center justify-center">
                    <CheckCircle2 className="w-5 h-5 text-emerald-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '平均工作效率' : 'Avg Efficiency'}</p>
                    <p className="text-2xl font-bold text-white">{Math.round(filteredHumans.reduce((sum, h) => sum + h.workload.efficiency, 0) / filteredHumans.length || 0)}%</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-amber-500/20 flex items-center justify-center">
                    <Zap className="w-5 h-5 text-amber-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 人员工作量详细表 */}
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardHeader>
              <CardTitle className="text-gray-100 flex items-center gap-2">
                <Users className="w-5 h-5 text-emerald-400" />
                {isZh ? '人员工作量详情' : 'Human Workload Details'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <ScrollArea className="h-[400px]">
                <Table>
                  <TableHeader>
                    <TableRow className="border-white/10 hover:bg-transparent">
                      <TableHead className="text-gray-400">{isZh ? '人员' : 'Human'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '工作台' : 'Workbench'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '今日时长' : 'Today'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '本周时长' : 'Weekly'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '任务数' : 'Tasks'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '效率/质量' : 'Eff/Qty'}</TableHead>
                      <TableHead className="text-gray-400 text-right">{isZh ? '操作' : 'Action'}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {filteredHumans.map(human => {
                      const workbench = WORKBENCHES.find(w => w.id === human.workbenchId);
                      return (
                        <TableRow key={human.id} className="hover:bg-white/5 border-white/5">
                          <TableCell>
                            <div className="flex items-center gap-3">
                              <Avatar className="w-8 h-8">
                                <AvatarFallback className="bg-gradient-to-br from-emerald-500 to-cyan-500 text-white text-xs">
                                  {human.name.charAt(0)}
                                </AvatarFallback>
                              </Avatar>
                              <div>
                                <p className="font-medium text-gray-200">{human.name}</p>
                                <p className="text-xs text-gray-500">{human.role}</p>
                              </div>
                            </div>
                          </TableCell>
                          <TableCell>
                            {workbench && (
                              <div className="flex items-center gap-1.5">
                                <workbench.icon className="w-4 h-4 text-gray-400" />
                                <span className="text-sm text-gray-300">{isZh ? workbench.name : workbench.nameEn}</span>
                              </div>
                            )}
                          </TableCell>
                          <TableCell>
                            <span className="text-sm text-gray-300">{(human.workload.daily / 60).toFixed(1)}h</span>
                          </TableCell>
                          <TableCell>
                            <span className="text-sm text-gray-300">{(human.workload.weekly / 60).toFixed(1)}h</span>
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <span className="text-sm text-emerald-400">{human.workload.completedTasks}</span>
                              <span className="text-gray-500">/</span>
                              <span className="text-sm text-amber-400">{human.workload.pendingTasks}</span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <div className="flex flex-col gap-0.5">
                                <div className="flex items-center gap-1">
                                  <Progress value={human.workload.efficiency} className="h-1 w-12 bg-white/10" />
                                  <span className="text-xs text-gray-400">{human.workload.efficiency}%</span>
                                </div>
                                <div className="flex items-center gap-1">
                                  <Progress value={human.workload.quality} className="h-1 w-12 bg-white/10" />
                                  <span className="text-xs text-gray-400">{human.workload.quality}%</span>
                                </div>
                              </div>
                            </div>
                          </TableCell>
                          <TableCell className="text-right">
                            <Button variant="ghost" size="sm" className="text-blue-400 hover:text-blue-300 hover:bg-blue-500/10">
                              {isZh ? '查看历史' : 'History'}
                            </Button>
                          </TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              </ScrollArea>
            </CardContent>
          </Card>

          {/* 工作历史记录 */}
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardHeader>
              <CardTitle className="text-gray-100 flex items-center gap-2">
                <Clock className="w-5 h-5 text-blue-400" />
                {isZh ? '工作历史记录' : 'Work History'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <ScrollArea className="h-[300px]">
                <div className="space-y-2">
                  {filteredHumans.flatMap(h => h.history).sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime()).slice(0, 10).map(record => {
                    const human = filteredHumans.find(h => h.history.includes(record));
                    const workbench = WORKBENCHES.find(w => w.id === record.workbenchId);
                    return (
                      <div key={record.id} className="flex items-center justify-between p-3 rounded-lg bg-white/5 border border-white/10">
                        <div className="flex items-center gap-3">
                          <Avatar className="w-8 h-8">
                            <AvatarFallback className="bg-gradient-to-br from-emerald-500 to-cyan-500 text-white text-xs">
                              {human?.name.charAt(0)}
                            </AvatarFallback>
                          </Avatar>
                          <div>
                            <p className="text-sm font-medium text-gray-200">{record.taskTitle}</p>
                            <div className="flex items-center gap-2 text-xs text-gray-500">
                              <span>{human?.name}</span>
                              <span>·</span>
                              <span>{workbench && (isZh ? workbench.name : workbench.nameEn)}</span>
                              <span>·</span>
                              <span>{record.date}</span>
                            </div>
                          </div>
                        </div>
                        <div className="flex items-center gap-3">
                          <span className="text-sm text-gray-400">{(record.duration / 60).toFixed(1)}h</span>
                          <Badge className={`${record.status === 'completed' ? 'bg-emerald-500/20 text-emerald-400' : record.status === 'in_progress' ? 'bg-blue-500/20 text-blue-400' : 'bg-gray-500/20 text-gray-400'} border-0`}>
                            {record.status === 'completed' ? (isZh ? '已完成' : 'Done') : record.status === 'in_progress' ? (isZh ? '进行中' : 'In Progress') : (isZh ? '待处理' : 'Pending')}
                          </Badge>
                          {record.outputQuality && (
                            <span className="text-xs text-gray-400">{isZh ? '质量' : 'Qty'}: {record.outputQuality}%</span>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </ScrollArea>
            </CardContent>
          </Card>
        </TabsContent>

        {/* 绩效评估标签页 */}
        <TabsContent value="performance" className="mt-4 space-y-4">
          {/* 绩效概览 */}
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '平均绩效评分' : 'Avg Performance'}</p>
                    <p className="text-2xl font-bold text-white">{Math.round(filteredHumans.reduce((sum, h) => sum + h.performance, 0) / filteredHumans.length || 0)}%</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-emerald-500/20 flex items-center justify-center">
                    <TrendingUp className="w-5 h-5 text-emerald-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '优秀员工数' : 'Excellent Staff'}</p>
                    <p className="text-2xl font-bold text-white">{filteredHumans.filter(h => h.performance >= 90).length}</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-amber-500/20 flex items-center justify-center">
                    <UserCheck className="w-5 h-5 text-amber-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '平均效率' : 'Avg Efficiency'}</p>
                    <p className="text-2xl font-bold text-white">{Math.round(filteredHumans.reduce((sum, h) => sum + h.workload.efficiency, 0) / filteredHumans.length || 0)}%</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
                    <Zap className="w-5 h-5 text-blue-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-gray-400">{isZh ? '平均质量分' : 'Avg Quality'}</p>
                    <p className="text-2xl font-bold text-white">{Math.round(filteredHumans.reduce((sum, h) => sum + h.workload.quality, 0) / filteredHumans.length || 0)}%</p>
                  </div>
                  <div className="w-10 h-10 rounded-lg bg-purple-500/20 flex items-center justify-center">
                    <CheckCircle2 className="w-5 h-5 text-purple-400" />
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 绩效评估表 */}
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardHeader>
              <CardTitle className="text-gray-100 flex items-center gap-2">
                <BarChart3 className="w-5 h-5 text-amber-400" />
                {isZh ? '绩效评估记录' : 'Performance Reviews'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <ScrollArea className="h-[400px]">
                <Table>
                  <TableHeader>
                    <TableRow className="border-white/10 hover:bg-transparent">
                      <TableHead className="text-gray-400">{isZh ? '人员' : 'Human'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '评估周期' : 'Period'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '综合评分' : 'Overall'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '效率/质量' : 'Eff/Qty'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '协作/出勤' : 'Team/Att'}</TableHead>
                      <TableHead className="text-gray-400">{isZh ? '评估人' : 'Reviewer'}</TableHead>
                      <TableHead className="text-gray-400 text-right">{isZh ? '日期' : 'Date'}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {MOCK_PERFORMANCE_REVIEWS.filter(pr => filteredHumans.some(h => h.id === pr.humanId)).map(review => {
                      const human = filteredHumans.find(h => h.id === review.humanId);
                      return (
                        <TableRow key={review.id} className="hover:bg-white/5 border-white/5">
                          <TableCell>
                            <div className="flex items-center gap-3">
                              <Avatar className="w-8 h-8">
                                <AvatarFallback className="bg-gradient-to-br from-emerald-500 to-cyan-500 text-white text-xs">
                                  {human?.name.charAt(0)}
                                </AvatarFallback>
                              </Avatar>
                              <span className="font-medium text-gray-200">{human?.name}</span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <span className="text-sm text-gray-300">{review.period}</span>
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <Progress value={review.overall} className="h-2 w-16 bg-white/10" />
                              <span className={`text-sm font-medium ${review.overall >= 90 ? 'text-emerald-400' : review.overall >= 80 ? 'text-blue-400' : 'text-amber-400'}`}>
                                {review.overall}%
                              </span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <div className="flex flex-col gap-0.5 text-xs">
                              <span className="text-gray-400">{isZh ? '效率' : 'Eff'}: {review.efficiency}%</span>
                              <span className="text-gray-400">{isZh ? '质量' : 'Qty'}: {review.quality}%</span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <div className="flex flex-col gap-0.5 text-xs">
                              <span className="text-gray-400">{isZh ? '协作' : 'Team'}: {review.teamwork}%</span>
                              <span className="text-gray-400">{isZh ? '出勤' : 'Att'}: {review.attendance}%</span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <span className="text-sm text-gray-300">{review.reviewer}</span>
                          </TableCell>
                          <TableCell className="text-right text-sm text-gray-400">{review.reviewDate}</TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              </ScrollArea>
            </CardContent>
          </Card>

          {/* 评估说明 */}
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardHeader>
              <CardTitle className="text-gray-100 text-sm">{isZh ? '绩效评估标准' : 'Performance Review Criteria'}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 md:grid-cols-5 gap-4 text-sm">
                <div className="p-3 rounded-lg bg-emerald-500/10 border border-emerald-500/20">
                  <p className="font-medium text-emerald-400 mb-1">{isZh ? '优秀 (90-100)' : 'Excellent (90-100)'}</p>
                  <p className="text-xs text-gray-400">{isZh ? '超出预期，表现卓越' : 'Exceeds expectations'}</p>
                </div>
                <div className="p-3 rounded-lg bg-blue-500/10 border border-blue-500/20">
                  <p className="font-medium text-blue-400 mb-1">{isZh ? '良好 (80-89)' : 'Good (80-89)'}</p>
                  <p className="text-xs text-gray-400">{isZh ? '达到预期，表现稳定' : 'Meets expectations'}</p>
                </div>
                <div className="p-3 rounded-lg bg-amber-500/10 border border-amber-500/20">
                  <p className="font-medium text-amber-400 mb-1">{isZh ? '合格 (70-79)' : 'Satisfactory (70-79)'}</p>
                  <p className="text-xs text-gray-400">{isZh ? '基本达标，有提升空间' : 'Needs improvement'}</p>
                </div>
                <div className="p-3 rounded-lg bg-orange-500/10 border border-orange-500/20">
                  <p className="font-medium text-orange-400 mb-1">{isZh ? '待改进 (60-69)' : 'Needs Work (60-69)'}</p>
                  <p className="text-xs text-gray-400">{isZh ? '未达标准，需重点关注' : 'Below expectations'}</p>
                </div>
                <div className="p-3 rounded-lg bg-red-500/10 border border-red-500/20">
                  <p className="font-medium text-red-400 mb-1">{isZh ? '不合格 (<60)' : 'Poor (<60)'}</p>
                  <p className="text-xs text-gray-400">{isZh ? '严重不达标，需介入' : 'Unsatisfactory'}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default OrganizationsPage;
