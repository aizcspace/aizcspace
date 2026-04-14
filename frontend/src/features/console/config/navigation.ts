import type { LucideIcon } from 'lucide-react';
import {
  LayoutDashboard,
  Brain,
  FolderOpen,
  Monitor,
  LineChart,
  Video,
  ShoppingBag,
  Megaphone,
  Workflow,
  Book,
  Plug,
  Users,
  Pickaxe,
  Coins,
  Building,
  Server,
  CreditCard,
  Settings,
  BarChart3,
  Sparkles,
  Zap,
  Cpu,
  Activity,
  Wallet,
  Building2,
  Bot,
  Key,
  Globe,
  Shield,
  FileText,
  Layers,
  GitBranch,
  Rocket,
  TrendingUp,
  Briefcase,
  MessageSquare,
  Bell,
  Search,
  User,
  LogOut,
  Menu,
  X,
  ChevronLeft,
  ChevronRight,
  Wifi,
  WifiOff,
  Dna,
  Wrench,
} from 'lucide-react';

export interface NavItem {
  id: string;
  name: string;
  nameEn: string;
  href: string;
  icon: LucideIcon;
  color: string;
  category: 'core' | 'workbench' | 'market' | 'blockchain' | 'community' | 'system';
  badge?: string;
  description?: string;
}

export interface NavCategory {
  id: string;
  name: string;
  nameEn: string;
  description?: string;
}

export const navCategories: Record<string, NavCategory> = {
  core: {
    id: 'core',
    name: '核心',
    nameEn: 'Core',
    description: '平台核心功能',
  },
  workbench: {
    id: 'workbench',
    name: '工作台',
    nameEn: 'Workbenches',
    description: '专业工作台',
  },
  market: {
    id: 'market',
    name: '市场',
    nameEn: 'Markets',
    description: '各类市场',
  },
  blockchain: {
    id: 'blockchain',
    name: '区块链',
    nameEn: 'Blockchain',
    description: '区块链相关',
  },
  community: {
    id: 'community',
    name: '社区',
    nameEn: 'Community',
    description: '社区功能',
  },
  system: {
    id: 'system',
    name: '系统',
    nameEn: 'System',
    description: '系统功能',
  },
};

export const consoleNavigation: NavItem[] = [
  // ========== 核心功能 ==========
  {
    id: 'dashboard',
    category: 'core',
    name: '仪表板',
    nameEn: 'Dashboard',
    href: '/console/dashboard',
    icon: LayoutDashboard,
    color: 'from-violet-500 to-purple-500',
    description: '查看平台概览和关键指标',
  },
  {
    id: 'ai-model-market',
    category: 'core',
    name: 'AI模型市场',
    nameEn: 'AI Model Market',
    href: '/console/ai-model-market',
    icon: Brain,
    color: 'from-blue-500 to-cyan-500',
    description: '浏览和购买AI模型',
  },
  {
    id: 'projects',
    category: 'core',
    name: '项目',
    nameEn: 'Projects',
    href: '/console/projects',
    icon: FolderOpen,
    color: 'from-emerald-500 to-teal-500',
    description: '管理您的项目',
  },

  // ========== 工作台 ==========
  {
    id: 'dev-workbench',
    category: 'workbench',
    name: '开发工作台',
    nameEn: 'Dev Workspace',
    href: '/console/workspace',
    icon: Monitor,
    color: 'from-orange-500 to-amber-500',
    description: '代码开发和调试环境',
  },
  {
    id: 'financial-workbench',
    category: 'workbench',
    name: '金融工作台',
    nameEn: 'Financial Workbench',
    href: '/console/financial',
    icon: LineChart,
    color: 'from-pink-500 to-rose-500',
    description: '量化交易和金融分析',
  },
  {
    id: 'video-workbench',
    category: 'workbench',
    name: '视频工作台',
    nameEn: 'Video Workbench',
    href: '/console/video',
    icon: Video,
    color: 'from-red-500 to-pink-500',
    description: '视频编辑和处理',
  },
  {
    id: 'ecommerce-workbench',
    category: 'workbench',
    name: '电商工作台',
    nameEn: 'E-commerce Workbench',
    href: '/console/ecommerce',
    icon: ShoppingBag,
    color: 'from-orange-500 to-amber-500',
    description: '电商管理和运营',
  },
  {
    id: 'marketing-workbench',
    category: 'workbench',
    name: '营销工作台',
    nameEn: 'Marketing Workbench',
    href: '/console/marketing',
    icon: Megaphone,
    color: 'from-purple-500 to-pink-500',
    description: '营销活动和内容管理',
  },
  {
    id: 'skills',
    category: 'workbench',
    name: '技能编辑器',
    nameEn: 'Skills Editor',
    href: '/console/skills',
    icon: Wrench,
    color: 'from-lime-500 to-green-500',
    description: '编辑和管理 AI 技能',
  },
  {
    id: 'workflows',
    category: 'workbench',
    name: '工作流',
    nameEn: 'Workflows',
    href: '/console/workflows',
    icon: Workflow,
    color: 'from-indigo-500 to-blue-500',
    description: '可视化工作流编排',
  },
  {
    id: 'knowledge',
    category: 'workbench',
    name: '知识与数据',
    nameEn: 'Knowledge',
    href: '/console/knowledge',
    icon: Book,
    color: 'from-amber-500 to-yellow-500',
    description: '知识库和数据管理',
  },

  // ========== 市场 ==========
  {
    id: 'integration-market',
    category: 'market',
    name: '集成市场',
    nameEn: 'Integration Market',
    href: '/console/integration-market',
    icon: Plug,
    color: 'from-teal-500 to-emerald-500',
    description: '第三方集成和插件',
  },
  {
    id: 'talent-market',
    category: 'market',
    name: '人才市场',
    nameEn: 'Talent Market',
    href: '/console/talent-market',
    icon: Users,
    color: 'from-fuchsia-500 to-pink-500',
    description: '寻找和雇佣人才',
  },
  {
    id: 'miner-center',
    category: 'market',
    name: '矿工中心',
    nameEn: 'Miner Center',
    href: '/console/miner',
    icon: Pickaxe,
    color: 'from-yellow-500 to-amber-500',
    description: '算力市场和矿工管理',
  },
  {
    id: 'agent-evolution',
    category: 'market',
    name: 'Agent 进化',
    nameEn: 'Agent Evolution',
    href: '/console/agent-evolution',
    icon: Dna,
    color: 'from-green-500 to-emerald-500',
    description: 'Agent 自优化和进化管理',
  },

  // ========== 区块链 ==========
  {
    id: 'token-economy',
    category: 'blockchain',
    name: '代币经济',
    nameEn: 'Token Economy',
    href: '/console/token-economy',
    icon: Coins,
    color: 'from-yellow-500 to-amber-500',
    description: '代币管理和经济系统',
  },

  // ========== 社区 ==========
  {
    id: 'organization',
    category: 'community',
    name: '团队',
    nameEn: 'Teams',
    href: '/console/organization',
    icon: Building,
    color: 'from-slate-500 to-gray-500',
    description: '团队和组织管理',
  },
  {
    id: 'community',
    category: 'community',
    name: '消息',
    nameEn: 'Messages',
    href: '/console/community',
    icon: MessageSquare,
    color: 'from-cyan-500 to-blue-500',
    description: '社区消息和讨论',
  },

  // ========== 系统 ==========
  {
    id: 'deploy',
    category: 'system',
    name: '部署',
    nameEn: 'Deploy',
    href: '/console/deploy',
    icon: Server,
    color: 'from-red-500 to-orange-500',
    description: '应用部署管理',
  },
  // 注意：设置项已从侧边栏移除，因为顶部右侧已有设置图标
];

// 按分类分组导航
export const getNavByCategory = (category: NavItem['category']): NavItem[] => {
  return consoleNavigation.filter(item => item.category === category);
};

// 获取所有分类
export const getCategories = (): NavCategory[] => {
  return Object.values(navCategories);
};

// 根据ID获取导航项
export const getNavItemById = (id: string): NavItem | undefined => {
  return consoleNavigation.find(item => item.id === id);
};

// 根据路径获取导航项
export const getNavItemByPath = (path: string): NavItem | undefined => {
  return consoleNavigation.find(item => item.href === path || path.startsWith(item.href + '/'));
};

// 搜索导航
export const searchNavigation = (query: string): NavItem[] => {
  const lowerQuery = query.toLowerCase();
  return consoleNavigation.filter(
    item =>
      item.name.toLowerCase().includes(lowerQuery) ||
      item.nameEn.toLowerCase().includes(lowerQuery) ||
      item.description?.toLowerCase().includes(lowerQuery)
  );
};

// 导出图标映射（用于动态渲染）
export const iconMap: Record<string, LucideIcon> = {
  LayoutDashboard,
  Brain,
  FolderOpen,
  Monitor,
  LineChart,
  Video,
  ShoppingBag,
  Megaphone,
  Workflow,
  Book,
  Plug,
  Users,
  Pickaxe,
  Coins,
  Building,
  Server,
  CreditCard,
  Settings,
  BarChart3,
  Sparkles,
  Zap,
  Cpu,
  Activity,
  Wallet,
  Building2,
  Bot,
  Key,
  Globe,
  Shield,
  FileText,
  Layers,
  GitBranch,
  Rocket,
  TrendingUp,
  Briefcase,
  MessageSquare,
  Bell,
  Search,
  User,
  LogOut,
  Menu,
  X,
  ChevronLeft,
  ChevronRight,
  Wifi,
  Dna,
  Wrench,
};
