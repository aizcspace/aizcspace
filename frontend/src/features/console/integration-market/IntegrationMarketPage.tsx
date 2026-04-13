import { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import AddIntegrationDialog from './AddIntegrationDialog';
import {
  Plus,
  Search,
  Globe,
  Puzzle,
  Database,
  Server,
  Link,
  ExternalLink,
  Star,
  Download,
  TrendingUp,
  Zap,
  CheckCircle,
  Activity,
  Brain,
  Cloud,
  MessageCircle,
  Terminal,
  Layers,
  Boxes,
  ArrowRight,
  Sparkles,
  Shield,
  RefreshCw,
  Cpu,
  Code2,
  LayoutGrid,
  Plug,
  Bot,
  ShoppingCart,
  Play,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { useLanguage } from '@/context/LanguageContext';
import { useNavigationAdapter } from '@/packages/core/platform';
import { listIntegrations, type Integration } from '../integrations/api/integrationsApi';
import { mockMarketAgents } from '../agent-market/mocks/agents';
import type { MarketAgent } from '../agent-market/types';

// ... existing code ...

// API 数据类型
interface ApiProduct {
  id: string;
  name: string;
  description: string;
  category: string;
  provider: string;
  price: number;
  rating: number;
  downloads: number;
  tags: string[];
  icon?: string;
}

// MCP 数据类型
interface McpServer {
  id: string;
  name: string;
  description: string;
  category: string;
  provider: string;
  version: string;
  rating: number;
  downloads: number;
  tags: string[];
}

// Skill 数据类型
interface Skill {
  id: string;
  name: string;
  description: string;
  category: string;
  provider: string;
  price: number;
  rating: number;
  executions: number;
  tags: string[];
}

// Tool 数据类型
interface Tool {
  id: string;
  name: string;
  description: string;
  category: string;
  provider: string;
  price: number;
  rating: number;
  downloads: number;
  tags: string[];
  icon?: string;
}

const TEXT = {
  title: {
    zh: '集成市场',
    en: 'Integration Market'
  },
  subtitle: {
    zh: '一站式发现、订阅和管理 API、MCP 服务、AI 技能及外部集成',
    en: 'One-stop discovery, subscription and management of APIs, MCP services, AI skills and external integrations'
  },
  tabs: {
    all: { zh: '全部', en: 'All' },
    api: { zh: 'API 市场', en: 'API Market' },
    mcp: { zh: 'MCP 市场', en: 'MCP Market' },
    skill: { zh: 'Skill 市场', en: 'Skill Market' },
    tool: { zh: '工具市场', en: 'Tool Market' },
    agent: { zh: 'Agent 市场', en: 'Agent Market' },
    integration: { zh: '外部集成', en: 'Integrations' }
  },
  searchPlaceholder: {
    zh: '搜索 API、MCP、Skill、Agent、工具或集成服务...',
    en: 'Search APIs, MCPs, Skills, Agents, Tools or integrations...'
  },
  stats: {
    totalApis: { zh: 'API 服务', en: 'API Services' },
    totalMcps: { zh: 'MCP 服务', en: 'MCP Services' },
    totalSkills: { zh: 'AI 技能', en: 'AI Skills' },
    totalTools: { zh: '工具市场', en: 'Tool Market' },
    totalAgents: { zh: 'Agent 市场', en: 'Agent Market' },
    totalIntegrations: { zh: '外部集成', en: 'External Integrations' }
  },
  actions: {
    subscribe: { zh: '订阅', en: 'Subscribe' },
    install: { zh: '安装', en: 'Install' },
    use: { zh: '使用', en: 'Use' },
    configure: { zh: '配置', en: 'Configure' },
    viewDetails: { zh: '查看详情', en: 'View Details' },
    viewAll: { zh: '查看全部', en: 'View All' }
  }
};

// 模拟 API 数据
const mockApis: ApiProduct[] = [
  {
    id: '1',
    name: 'AI 文本生成 API',
    description: '强大的自然语言生成能力，支持多种语言和风格',
    category: 'ai',
    provider: 'OpenAI',
    price: 0.002,
    rating: 4.8,
    downloads: 125000,
    tags: ['AI', 'NLP', 'Text Generation'],
    icon: 'Brain'
  },
  {
    id: '2',
    name: '图像识别 API',
    description: '高精度图像识别和物体检测服务',
    category: 'ai',
    provider: 'Google Cloud',
    price: 0.0015,
    rating: 4.6,
    downloads: 89000,
    tags: ['Computer Vision', 'AI', 'Image Recognition'],
    icon: 'Eye'
  },
  {
    id: '3',
    name: '区块链数据 API',
    description: '实时区块链数据查询和分析',
    category: 'blockchain',
    provider: 'Alchemy',
    price: 0,
    rating: 4.9,
    downloads: 230000,
    tags: ['Blockchain', 'Web3', 'Data'],
    icon: 'Database'
  },
  {
    id: '4',
    name: '支付网关 API',
    description: '支持多币种、多渠道的支付解决方案',
    category: 'payment',
    provider: 'Stripe',
    price: 0.01,
    rating: 4.7,
    downloads: 180000,
    tags: ['Payment', 'Finance', 'E-commerce'],
    icon: 'CreditCard'
  },
  {
    id: '5',
    name: '实时天气 API',
    description: '全球精准天气预报和历史数据',
    category: 'cloud',
    provider: 'OpenWeather',
    price: 0,
    rating: 4.5,
    downloads: 95000,
    tags: ['Weather', 'Data', 'Location'],
    icon: 'Cloud'
  },
  {
    id: '6',
    name: '语音识别 API',
    description: '多语言语音转文字服务',
    category: 'ai',
    provider: 'DeepSpeech',
    price: 0.003,
    rating: 4.7,
    downloads: 78000,
    tags: ['Voice', 'AI', 'Speech Recognition'],
    icon: 'Mic'
  }
];

// 模拟 MCP 数据
const mockMcps: McpServer[] = [
  {
    id: '1',
    name: 'GitHub MCP Server',
    description: '与 GitHub 仓库、Issue、PR 交互的 MCP 服务',
    category: 'development',
    provider: 'GitHub',
    version: '2.1.0',
    rating: 4.9,
    downloads: 45000,
    tags: ['Git', 'Version Control', 'Development']
  },
  {
    id: '2',
    name: 'Slack MCP Server',
    description: 'Slack 消息发送和频道管理',
    category: 'communication',
    provider: 'Slack',
    version: '1.5.0',
    rating: 4.7,
    downloads: 32000,
    tags: ['Chat', 'Communication', 'Team']
  },
  {
    id: '3',
    name: 'PostgreSQL MCP Server',
    description: '数据库查询和管理工具',
    category: 'database',
    provider: 'PostgreSQL',
    version: '3.0.1',
    rating: 4.8,
    downloads: 28000,
    tags: ['Database', 'SQL', 'Data']
  },
  {
    id: '4',
    name: 'AWS S3 MCP Server',
    description: 'S3 存储桶文件管理',
    category: 'cloud',
    provider: 'AWS',
    version: '2.0.0',
    rating: 4.6,
    downloads: 38000,
    tags: ['Cloud', 'Storage', 'AWS']
  },
  {
    id: '5',
    name: 'Redis MCP Server',
    description: 'Redis 缓存和键值管理',
    category: 'database',
    provider: 'Redis',
    version: '1.8.0',
    rating: 4.8,
    downloads: 22000,
    tags: ['Cache', 'Database', 'In-Memory']
  },
  {
    id: '6',
    name: 'Discord MCP Server',
    description: 'Discord 消息和频道自动化',
    category: 'communication',
    provider: 'Discord',
    version: '1.2.0',
    rating: 4.5,
    downloads: 18000,
    tags: ['Chat', 'Community', 'Bot']
  }
];

// 模拟 Tool 数据
const mockTools: Tool[] = [
  {
    id: '1',
    name: '代码格式化工具',
    description: '支持多种编程语言的代码格式化和美化',
    category: 'development',
    provider: 'AIZC Code',
    price: 10,
    rating: 4.8,
    downloads: 125000,
    tags: ['Code', 'Formatter', 'Development'],
    icon: 'Code2'
  },
  {
    id: '2',
    name: 'API 测试工具',
    description: '快速测试和调试 RESTful API 接口',
    category: 'development',
    provider: 'AIZC Code',
    price: 15,
    rating: 4.6,
    downloads: 89000,
    tags: ['API', 'Testing', 'Development'],
    icon: 'Globe'
  },
  {
    id: '3',
    name: '智能代码补全',
    description: '基于 AI 的智能代码补全和提示',
    category: 'ai',
    provider: 'AIZC Code',
    price: 25,
    rating: 4.9,
    downloads: 230000,
    tags: ['AI', 'Code', 'Productivity'],
    icon: 'Brain'
  },
  {
    id: '4',
    name: '数据库管理器',
    description: '可视化数据库管理和查询工具',
    category: 'database',
    provider: 'AIZC Code',
    price: 20,
    rating: 4.7,
    downloads: 180000,
    tags: ['Database', 'SQL', 'Management'],
    icon: 'Database'
  },
  {
    id: '5',
    name: '日志分析器',
    description: '智能日志分析和错误追踪工具',
    category: 'development',
    provider: 'AIZC Code',
    price: 12,
    rating: 4.5,
    downloads: 95000,
    tags: ['Logs', 'Analysis', 'Debugging'],
    icon: 'Terminal'
  },
  {
    id: '6',
    name: '性能监控工具',
    description: '实时性能监控和优化建议',
    category: 'cloud',
    provider: 'AIZC Code',
    price: 30,
    rating: 4.7,
    downloads: 78000,
    tags: ['Performance', 'Monitoring', 'Cloud'],
    icon: 'Activity'
  }
];

// 模拟 Skill 数据
const mockSkills: Skill[] = [
  {
    id: '1',
    name: '代码审查助手',
    description: '自动审查代码质量、发现潜在问题和优化建议',
    category: 'development',
    provider: 'CodeReview AI',
    price: 0,
    rating: 4.8,
    executions: 150000,
    tags: ['Code Review', 'Quality', 'Automation']
  },
  {
    id: '2',
    name: '智能文档生成',
    description: '根据代码自动生成 API 文档和使用说明',
    category: 'productivity',
    provider: 'DocGen AI',
    price: 0.005,
    rating: 4.7,
    executions: 89000,
    tags: ['Documentation', 'Automation', 'Productivity']
  },
  {
    id: '3',
    name: '数据分析师',
    description: '自动化数据分析和可视化报告生成',
    category: 'data',
    provider: 'DataMind',
    price: 0.01,
    rating: 4.9,
    executions: 67000,
    tags: ['Data Analysis', 'Visualization', 'BI']
  },
  {
    id: '4',
    name: '智能客服',
    description: '7x24 小时智能客服对话机器人',
    category: 'customer_service',
    provider: 'ChatBot Pro',
    price: 0.002,
    rating: 4.6,
    executions: 230000,
    tags: ['Customer Service', 'Chatbot', 'Support']
  },
  {
    id: '5',
    name: '自动化测试',
    description: '智能生成测试用例并执行自动化测试',
    category: 'development',
    provider: 'TestGen AI',
    price: 0.003,
    rating: 4.7,
    executions: 56000,
    tags: ['Testing', 'QA', 'Automation']
  },
  {
    id: '6',
    name: '邮件分类器',
    description: '智能分类和优先级排序邮件',
    category: 'productivity',
    provider: 'MailSort AI',
    price: 0,
    rating: 4.5,
    executions: 120000,
    tags: ['Email', 'Classification', 'Productivity']
  }
];

// 分类选项
const categories = [
  { id: 'all', name: { zh: '全部分类', en: 'All Categories' } },
  { id: 'ai', name: { zh: '人工智能', en: 'AI' } },
  { id: 'blockchain', name: { zh: '区块链', en: 'Blockchain' } },
  { id: 'communication', name: { zh: '通讯协作', en: 'Communication' } },
  { id: 'database', name: { zh: '数据库', en: 'Database' } },
  { id: 'development', name: { zh: '开发工具', en: 'Development' } },
  { id: 'payment', name: { zh: '支付', en: 'Payment' } },
  { id: 'cloud', name: { zh: '云服务', en: 'Cloud' } }
];

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    {/* 发光边框 */}
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 统计卡片组件
const StatCard = ({ icon: Icon, label, value, color, delay }: { icon: any; label: string; value: string | number; color: string; delay: number }) => (
  <FadeIn delay={delay}>
    <GlassCard className="p-6">
      <div className={`absolute top-0 right-0 w-40 h-40 bg-gradient-to-br ${color} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-center justify-between">
        <div>
          <p className="text-gray-400 text-sm mb-1">{label}</p>
          <div className="flex items-baseline gap-2">
            <span className="text-3xl font-bold text-white">{value}</span>
            <span className="text-xs text-emerald-400 flex items-center">
              <TrendingUp className="w-3 h-3 mr-1" />
              +12%
            </span>
          </div>
        </div>
        <div className={`h-12 w-12 rounded-xl bg-gradient-to-br ${color} flex items-center justify-center shadow-lg`}>
          <Icon className="w-6 h-6 text-white" />
        </div>
      </div>
    </GlassCard>
  </FadeIn>
);

// Tab 按钮组件
const TabButton = ({ active, onClick, icon: Icon, label }: { active: boolean; onClick: () => void; icon: any; label: string }) => (
  <button
    onClick={onClick}
    className={`flex items-center gap-2 px-6 py-3 rounded-xl transition-all duration-300 ${
      active
        ? 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white shadow-lg shadow-purple-500/25'
        : 'text-gray-400 hover:text-white hover:bg-white/5'
    }`}
  >
    <Icon className="w-5 h-5" />
    <span className="font-medium">{label}</span>
  </button>
);

export default function IntegrationMarketPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [activeTab, setActiveTab] = useState('all');
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);

  // 模拟外部集成数据 - 包含OpenClaw
const mockIntegrations: Integration[] = [
  {
    id: 'openclaw-001',
    name: 'OpenClaw',
    description: 'GAAS平台边缘计算插件系统，支持多工作台Pod分配和AI任务调度',
    category: 'edge_computing',
    status: 'active',
    type: 'openclaw',
    config: {
      endpoint: 'https://openclaw.gaas-platform.com',
      version: 'v2.0.0',
      supportedWorkspaces: ['dev', 'financial', 'video', 'ecommerce', 'marketing']
    },
    usage: {
      calls: 15234,
      lastUsed: '2026-03-26T10:30:00Z'
    },
    createdAt: '2026-01-15T00:00:00Z',
    updatedAt: '2026-03-26T10:30:00Z'
  },
  {
    id: 'slack-001',
    name: 'Slack',
    description: 'Slack消息通知和频道管理集成',
    category: 'communication',
    status: 'configured',
    type: 'slack',
    config: {},
    usage: {
      calls: 3421,
      lastUsed: '2026-03-25T15:20:00Z'
    },
    createdAt: '2026-02-01T00:00:00Z',
    updatedAt: '2026-03-25T15:20:00Z'
  },
  {
    id: 'github-001',
    name: 'GitHub',
    description: 'GitHub仓库同步和代码管理集成',
    category: 'development',
    status: 'configured',
    type: 'github',
    config: {},
    usage: {
      calls: 8921,
      lastUsed: '2026-03-26T08:45:00Z'
    },
    createdAt: '2026-02-10T00:00:00Z',
    updatedAt: '2026-03-26T08:45:00Z'
  }
];

  // 统计数据
  const stats = {
    totalApis: mockApis.length,
    totalMcps: mockMcps.length,
    totalSkills: mockSkills.length,
    totalTools: mockTools.length,
    totalAgents: mockMarketAgents.filter(a => a.publishStatus === 'published').length,
    totalIntegrations: mockIntegrations.length
  };

  // 过滤 Agent
  const filteredAgents = useMemo(() => {
    const published = mockMarketAgents.filter(a => a.publishStatus === 'published');
    return published.filter(agent => {
      const matchesSearch = agent.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                           agent.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                           agent.tags.some(tag => tag.toLowerCase().includes(searchTerm.toLowerCase()));
      const matchesCategory = selectedCategory === 'all' || agent.category === selectedCategory;
      return matchesSearch && matchesCategory;
    });
  }, [searchTerm, selectedCategory]);

  // 过滤 API
  const filteredApis = useMemo(() => mockApis.filter(api => {
    const matchesSearch = api.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         api.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         api.tags.some(tag => tag.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesCategory = selectedCategory === 'all' || api.category === selectedCategory;
    return matchesSearch && matchesCategory;
  }), [searchTerm, selectedCategory]);

  // 过滤 MCP
  const filteredMcps = useMemo(() => mockMcps.filter(mcp => {
    const matchesSearch = mcp.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         mcp.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         mcp.tags.some(tag => tag.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesCategory = selectedCategory === 'all' || mcp.category === selectedCategory;
    return matchesSearch && matchesCategory;
  }), [searchTerm, selectedCategory]);

  // 过滤 Skills
  const filteredSkills = useMemo(() => mockSkills.filter(skill => {
    const matchesSearch = skill.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         skill.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         skill.tags.some(tag => tag.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesCategory = selectedCategory === 'all' || skill.category === selectedCategory;
    return matchesSearch && matchesCategory;
  }), [searchTerm, selectedCategory]);

  // 过滤 Tools
  const filteredTools = useMemo(() => mockTools.filter(tool => {
    const matchesSearch = tool.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         tool.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         tool.tags.some(tag => tag.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesCategory = selectedCategory === 'all' || tool.category === selectedCategory;
    return matchesSearch && matchesCategory;
  }), [searchTerm, selectedCategory]);

  // 过滤外部集成
  const filteredIntegrations = useMemo(() => mockIntegrations.filter((integration: Integration) => {
    const matchesSearch = integration.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         (integration.description || '').toLowerCase().includes(searchTerm.toLowerCase());
    const matchesCategory = selectedCategory === 'all' || integration.category === selectedCategory;
    return matchesSearch && matchesCategory;
  }), [searchTerm, selectedCategory]);

  // 格式化下载/使用次数
  const formatCount = (count: number) => {
    if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M`;
    if (count >= 1000) return `${(count / 1000).toFixed(1)}K`;
    return count.toString();
  };

  // 获取分类图标
  const getCategoryIcon = (category: string) => {
    switch (category) {
      case 'ai': return Brain;
      case 'blockchain': return Database;
      case 'communication': return MessageCircle;
      case 'database': return Database;
      case 'development': return Terminal;
      case 'cloud': return Cloud;
      default: return Layers;
    }
  };

  // 获取分类颜色
  const getCategoryColor = (category: string) => {
    switch (category) {
      case 'ai': return 'from-blue-500 to-cyan-500';
      case 'blockchain': return 'from-purple-500 to-pink-500';
      case 'communication': return 'from-green-500 to-emerald-500';
      case 'database': return 'from-amber-500 to-orange-500';
      case 'development': return 'from-indigo-500 to-purple-500';
      case 'cloud': return 'from-sky-500 to-blue-500';
      default: return 'from-gray-500 to-slate-500';
    }
  };

  // 渲染 API 卡片
  const renderApiCard = (api: ApiProduct, index: number) => {
    const CategoryIcon = getCategoryIcon(api.category);
    return (
      <motion.div
        key={api.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${getCategoryColor(api.category)} text-white shadow-lg`}>
                <CategoryIcon className="w-6 h-6" />
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{api.name}</h3>
                <p className="text-xs text-gray-400">{api.provider}</p>
              </div>
            </div>
            <Badge variant="secondary" className="bg-white/10 text-gray-300 border-0">
              {api.price === 0 ? (isZh ? '免费' : 'Free') : `${api.price} AIZC`}
            </Badge>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">{api.description}</p>

          <div className="flex flex-wrap gap-2 mb-4">
            {api.tags.slice(0, 3).map((tag, idx) => (
              <span key={idx} className="px-2 py-1 rounded-lg bg-white/5 text-gray-400 text-xs">
                {tag}
              </span>
            ))}
          </div>

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <div className="flex items-center gap-1">
              <Star className="w-4 h-4 text-yellow-500 fill-current" />
              <span className="text-white">{api.rating}</span>
            </div>
            <div className="flex items-center gap-1">
              <Download className="w-4 h-4" />
              <span>{formatCount(api.downloads)}</span>
            </div>
          </div>

          <Button
            className="w-full bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white border-0"
            onClick={() => navigation.push('/console/api-market')}
          >
            {TEXT.actions.subscribe[isZh ? 'zh' : 'en']}
          </Button>
        </GlassCard>
      </motion.div>
    );
  };

  // 渲染 MCP 卡片
  const renderMcpCard = (mcp: McpServer, index: number) => {
    const CategoryIcon = getCategoryIcon(mcp.category);
    return (
      <motion.div
        key={mcp.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${getCategoryColor(mcp.category)} text-white shadow-lg`}>
                <CategoryIcon className="w-6 h-6" />
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{mcp.name}</h3>
                <p className="text-xs text-gray-400">{mcp.provider} · v{mcp.version}</p>
              </div>
            </div>
            <Badge variant="secondary" className="bg-purple-500/20 text-purple-300 border-0">
              MCP
            </Badge>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">{mcp.description}</p>

          <div className="flex flex-wrap gap-2 mb-4">
            {mcp.tags.slice(0, 3).map((tag, idx) => (
              <span key={idx} className="px-2 py-1 rounded-lg bg-white/5 text-gray-400 text-xs">
                {tag}
              </span>
            ))}
          </div>

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <div className="flex items-center gap-1">
              <Star className="w-4 h-4 text-yellow-500 fill-current" />
              <span className="text-white">{mcp.rating}</span>
            </div>
            <div className="flex items-center gap-1">
              <Download className="w-4 h-4" />
              <span>{formatCount(mcp.downloads)}</span>
            </div>
          </div>

          <Button
            className="w-full bg-gradient-to-r from-purple-500 to-pink-500 hover:from-purple-600 hover:to-pink-600 text-white border-0"
            onClick={() => navigation.push('/console/mcp-market')}
          >
            {TEXT.actions.install[isZh ? 'zh' : 'en']}
          </Button>
        </GlassCard>
      </motion.div>
    );
  };

  // 渲染 Skill 卡片
  const renderSkillCard = (skill: Skill, index: number) => {
    const CategoryIcon = getCategoryIcon(skill.category);
    return (
      <motion.div
        key={skill.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${getCategoryColor(skill.category)} text-white shadow-lg`}>
                <CategoryIcon className="w-6 h-6" />
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{skill.name}</h3>
                <p className="text-xs text-gray-400">{skill.provider}</p>
              </div>
            </div>
            <Badge variant="secondary" className="bg-green-500/20 text-green-300 border-0">
              {skill.price === 0 ? (isZh ? '免费' : 'Free') : `${skill.price} AIZC`}
            </Badge>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">{skill.description}</p>

          <div className="flex flex-wrap gap-2 mb-4">
            {skill.tags.slice(0, 3).map((tag, idx) => (
              <span key={idx} className="px-2 py-1 rounded-lg bg-white/5 text-gray-400 text-xs">
                {tag}
              </span>
            ))}
          </div>

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <div className="flex items-center gap-1">
              <Star className="w-4 h-4 text-yellow-500 fill-current" />
              <span className="text-white">{skill.rating}</span>
            </div>
            <div className="flex items-center gap-1">
              <Zap className="w-4 h-4" />
              <span>{formatCount(skill.executions)}</span>
            </div>
          </div>

          <Button
            className="w-full bg-gradient-to-r from-green-500 to-emerald-500 hover:from-green-600 hover:to-emerald-600 text-white border-0"
            onClick={() => navigation.push('/console/skill-market')}
          >
            {TEXT.actions.use[isZh ? 'zh' : 'en']}
          </Button>
        </GlassCard>
      </motion.div>
    );
  };

  // 渲染 Tool 卡片
  const renderToolCard = (tool: Tool, index: number) => {
    const CategoryIcon = getCategoryIcon(tool.category);
    return (
      <motion.div
        key={tool.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${getCategoryColor(tool.category)} text-white shadow-lg`}>
                <CategoryIcon className="w-6 h-6" />
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{tool.name}</h3>
                <p className="text-xs text-gray-400">{tool.provider}</p>
              </div>
            </div>
            <Badge variant="secondary" className="bg-amber-500/20 text-amber-300 border-0">
              {tool.price === 0 ? (isZh ? '免费' : 'Free') : `${tool.price} AIZC`}
            </Badge>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">{tool.description}</p>

          <div className="flex flex-wrap gap-2 mb-4">
            {tool.tags.slice(0, 3).map((tag, idx) => (
              <span key={idx} className="px-2 py-1 rounded-lg bg-white/5 text-gray-400 text-xs">
                {tag}
              </span>
            ))}
          </div>

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <div className="flex items-center gap-1">
              <Star className="w-4 h-4 text-yellow-500 fill-current" />
              <span className="text-white">{tool.rating}</span>
            </div>
            <div className="flex items-center gap-1">
              <Download className="w-4 h-4" />
              <span>{formatCount(tool.downloads)}</span>
            </div>
          </div>

          <Button
            className="w-full bg-gradient-to-r from-amber-500 to-orange-500 hover:from-amber-600 hover:to-orange-600 text-white border-0"
            onClick={() => navigation.push('/console/tool-market')}
          >
            {TEXT.actions.install[isZh ? 'zh' : 'en']}
          </Button>
        </GlassCard>
      </motion.div>
    );
  };

// 渲染 Agent 卡片
  const renderAgentCard = (agent: MarketAgent, index: number) => {
    const formatPrice = () => {
      if (agent.pricing.type === 'free') return isZh ? '免费' : 'Free';
      if (agent.pricing.type === 'subscription') return `${agent.pricing.price} AIZC/${isZh ? '月' : 'mo'}`;
      if (agent.pricing.type === 'pay_per_use') return `${agent.pricing.price} AIZC/${isZh ? '次' : 'use'}`;
      return `${agent.pricing.price} AIZC`;
    };

    const getWorkbenchColor = (type: string) => {
      switch (type) {
        case 'dev': return 'from-blue-500 to-cyan-500';
        case 'financial': return 'from-cyan-500 to-blue-500';
        case 'video': return 'from-red-500 to-pink-500';
        case 'ecommerce': return 'from-orange-500 to-amber-500';
        case 'marketing': return 'from-purple-500 to-pink-500';
        default: return 'from-gray-500 to-slate-500';
      }
    };

    return (
      <motion.div
        key={agent.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${getWorkbenchColor(agent.workbenchType)} text-white shadow-lg`}>
                <Bot className="w-6 h-6" />
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{agent.name}</h3>
                <p className="text-xs text-gray-400">{agent.publisherName}</p>
              </div>
            </div>
            <Badge variant="secondary" className="bg-pink-500/20 text-pink-300 border-0">
              Agent
            </Badge>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">{agent.shortDescription}</p>

          <div className="flex flex-wrap gap-2 mb-4">
            {agent.tags.slice(0, 3).map((tag, idx) => (
              <span key={idx} className="px-2 py-1 rounded-lg bg-white/5 text-gray-400 text-xs">
                {tag}
              </span>
            ))}
          </div>

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <div className="flex items-center gap-1">
              <Star className="w-4 h-4 text-yellow-500 fill-current" />
              <span className="text-white">{agent.rating}</span>
            </div>
            <div className="flex items-center gap-1">
              <Download className="w-4 h-4" />
              <span>{agent.stats.totalSales}</span>
            </div>
            <div className="flex items-center gap-1">
              <Zap className="w-4 h-4" />
              <span>{agent.stats.successRate}%</span>
            </div>
          </div>

          <div className="flex items-center justify-between mb-4">
            <Badge className="bg-amber-500/20 text-amber-300 border-0">
              {formatPrice()}
            </Badge>
            {agent.pricing.trialDays > 0 && (
              <span className="text-xs text-green-400">{agent.pricing.trialDays}{isZh ? '天试用' : 'd trial'}</span>
            )}
          </div>

          <div className="flex gap-2">
            {agent.demo.enabled && (
              <Button
                variant="outline"
                size="sm"
                className="flex-1 border-white/10 text-gray-300 hover:bg-white/5 hover:text-white"
              >
                <Play className="w-4 h-4 mr-1" />
                {isZh ? '试用' : 'Try'}
              </Button>
            )}
            <Button
              size="sm"
              className="flex-1 bg-gradient-to-r from-pink-500 to-purple-500 hover:from-pink-600 hover:to-purple-600 text-white"
              onClick={() => navigation.push('/console/agent-market')}
            >
              <ShoppingCart className="w-4 h-4 mr-1" />
              {isZh ? '购买' : 'Buy'}
            </Button>
          </div>
        </GlassCard>
      </motion.div>
    );
  };

  // 渲染外部集成卡片
  const renderIntegrationCard = (integration: Integration, index: number) => {
    const getStatusInfo = (status: string) => {
      switch (status) {
        case 'configured': return { color: 'bg-green-500/20 text-green-300', text: isZh ? '已配置' : 'Configured' };
        case 'active': return { color: 'bg-blue-500/20 text-blue-300', text: isZh ? '运行中' : 'Active' };
        default: return { color: 'bg-gray-500/20 text-gray-300', text: status };
      }
    };
    const statusInfo = getStatusInfo(integration.status);

    // OpenClaw特殊处理
    const isOpenClaw = integration.type === 'openclaw';
    const iconColor = isOpenClaw ? 'from-green-500 to-emerald-500' : 'from-orange-500 to-red-500';
    const buttonColor = isOpenClaw
      ? 'border-green-500/30 text-green-400 hover:bg-green-500/10 hover:border-green-500/50'
      : 'border-orange-500/30 text-orange-400 hover:bg-orange-500/10 hover:border-orange-500/50';

    return (
      <motion.div
        key={integration.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <GlassCard className="p-6 h-full">
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`p-3 rounded-xl bg-gradient-to-br ${iconColor} text-white shadow-lg`}>
                {isOpenClaw ? <Plug className="w-6 h-6" /> : <Link className="w-6 h-6" />}
              </div>
              <div>
                <h3 className="text-lg font-bold text-white">{integration.name}</h3>
                <Badge className={`${statusInfo.color} text-xs mt-1 border-0`}>
                  {statusInfo.text}
                </Badge>
              </div>
            </div>
          </div>

          <p className="text-sm text-gray-400 mb-4 line-clamp-2">
            {integration.description || (isZh ? '外部服务集成' : 'External service integration')}
          </p>

          {isOpenClaw && integration.config?.supportedWorkspaces && (
            <div className="flex flex-wrap gap-1 mb-4">
              {(integration.config.supportedWorkspaces as string[]).slice(0, 3).map((ws) => (
                <span key={ws} className="px-2 py-0.5 rounded bg-green-500/10 text-green-400 text-xs">
                  {ws}
                </span>
              ))}
              {(integration.config.supportedWorkspaces as string[]).length > 3 && (
                <span className="px-2 py-0.5 rounded bg-green-500/10 text-green-400 text-xs">
                  +{(integration.config.supportedWorkspaces as string[]).length - 3}
                </span>
              )}
            </div>
          )}

          <div className="flex items-center justify-between text-sm text-gray-400 mb-4">
            <span className="text-gray-500">{integration.type}</span>
            <span>{integration.usage?.calls?.toLocaleString() || 0} {isZh ? '次调用' : 'calls'}</span>
          </div>

          <Button
            variant="outline"
            className={`w-full ${buttonColor}`}
            onClick={() => navigation.push(isOpenClaw ? '/console/openclaw' : '/console/integrations')}
          >
            {isOpenClaw ? (isZh ? '管理 Pod' : 'Manage Pod') : TEXT.actions.configure[isZh ? 'zh' : 'en']}
          </Button>
        </GlassCard>
      </motion.div>
    );
  };

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full space-y-8 p-6">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                <LayoutGrid className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {TEXT.title[isZh ? 'zh' : 'en']}
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  {TEXT.subtitle[isZh ? 'zh' : 'en']}
                </p>
              </div>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                onClick={() => setIsAddDialogOpen(true)}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
              >
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '添加集成' : 'Add Integration'}
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* Stats Cards */}
        <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4">
          <StatCard
            icon={Globe}
            label={TEXT.stats.totalApis[isZh ? 'zh' : 'en']}
            value={`${stats.totalApis}+`}
            color="from-blue-500 to-cyan-500"
            delay={0}
          />
          <StatCard
            icon={Server}
            label={TEXT.stats.totalMcps[isZh ? 'zh' : 'en']}
            value={`${stats.totalMcps}+`}
            color="from-purple-500 to-pink-500"
            delay={0.1}
          />
          <StatCard
            icon={Puzzle}
            label={TEXT.stats.totalSkills[isZh ? 'zh' : 'en']}
            value={`${stats.totalSkills}+`}
            color="from-green-500 to-emerald-500"
            delay={0.15}
          />
          <StatCard
            icon={Terminal}
            label={TEXT.stats.totalTools[isZh ? 'zh' : 'en']}
            value={`${stats.totalTools}+`}
            color="from-amber-500 to-orange-500"
            delay={0.2}
          />
          <StatCard
            icon={Bot}
            label={TEXT.stats.totalAgents[isZh ? 'zh' : 'en']}
            value={`${stats.totalAgents}+`}
            color="from-pink-500 to-purple-500"
            delay={0.25}
          />
          <StatCard
            icon={Link}
            label={TEXT.stats.totalIntegrations[isZh ? 'zh' : 'en']}
            value={stats.totalIntegrations}
            color="from-red-500 to-pink-500"
            delay={0.3}
          />
        </div>

        {/* Search and Filter */}
        <FadeIn delay={0.4}>
          <GlassCard className="p-4" hover={false}>
            <div className="flex flex-col md:flex-row gap-4">
              <div className="relative flex-1">
                <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                <Input
                  placeholder={TEXT.searchPlaceholder[isZh ? 'zh' : 'en']}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="pl-12 h-12 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 focus:ring-blue-500/20"
                />
              </div>
              <select
                value={selectedCategory}
                onChange={(e) => setSelectedCategory(e.target.value)}
                className="px-4 py-3 h-12 bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:border-blue-500/50 text-gray-300 min-w-[180px]"
              >
                {categories.map(category => (
                  <option key={category.id} value={category.id} className="bg-slate-900 text-gray-300">
                    {category.name[isZh ? 'zh' : 'en']}
                  </option>
                ))}
              </select>
            </div>
          </GlassCard>
        </FadeIn>

        {/* Tab Navigation */}
        <FadeIn delay={0.5}>
          <div className="flex flex-wrap gap-2 p-2 rounded-2xl bg-white/5 border border-white/10">
            <TabButton
              active={activeTab === 'all'}
              onClick={() => setActiveTab('all')}
              icon={Boxes}
              label={TEXT.tabs.all[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'api'}
              onClick={() => setActiveTab('api')}
              icon={Globe}
              label={TEXT.tabs.api[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'mcp'}
              onClick={() => setActiveTab('mcp')}
              icon={Server}
              label={TEXT.tabs.mcp[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'skill'}
              onClick={() => setActiveTab('skill')}
              icon={Puzzle}
              label={TEXT.tabs.skill[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'tool'}
              onClick={() => setActiveTab('tool')}
              icon={Terminal}
              label={TEXT.tabs.tool[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'agent'}
              onClick={() => setActiveTab('agent')}
              icon={Bot}
              label={TEXT.tabs.agent[isZh ? 'zh' : 'en']}
            />
            <TabButton
              active={activeTab === 'integration'}
              onClick={() => setActiveTab('integration')}
              icon={Link}
              label={TEXT.tabs.integration[isZh ? 'zh' : 'en']}
            />
          </div>
        </FadeIn>

        {/* Content Area */}
        <div className="space-y-8">
          {/* All Tab */}
          {activeTab === 'all' && (
            <>
              {/* API Section */}
              {filteredApis.length > 0 && (
                <FadeIn delay={0.6}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500">
                          <Globe className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.api[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredApis.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('api')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredApis.slice(0, 4).map((api, idx) => renderApiCard(api, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}

              {/* MCP Section */}
              {filteredMcps.length > 0 && (
                <FadeIn delay={0.7}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500">
                          <Server className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.mcp[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredMcps.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('mcp')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredMcps.slice(0, 4).map((mcp, idx) => renderMcpCard(mcp, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}

              {/* Skill Section */}
              {filteredSkills.length > 0 && (
                <FadeIn delay={0.8}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-green-500 to-emerald-500">
                          <Puzzle className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.skill[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredSkills.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('skill')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredSkills.slice(0, 4).map((skill, idx) => renderSkillCard(skill, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}

              {/* Tool Section */}
              {filteredTools.length > 0 && (
                <FadeIn delay={0.85}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500">
                          <Terminal className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.tool[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredTools.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('tool')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredTools.slice(0, 4).map((tool, idx) => renderToolCard(tool, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}

              {/* Agent Section */}
              {filteredAgents.length > 0 && (
                <FadeIn delay={0.875}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-pink-500 to-purple-500">
                          <Bot className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.agent[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredAgents.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('agent')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredAgents.slice(0, 4).map((agent, idx) => renderAgentCard(agent, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}

              {/* Integration Section */}
              {filteredIntegrations.length > 0 && (
                <FadeIn delay={0.9}>
                  <div>
                    <div className="flex items-center justify-between mb-6">
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-xl bg-gradient-to-br from-orange-500 to-red-500">
                          <Link className="w-5 h-5 text-white" />
                        </div>
                        <h2 className="text-xl font-semibold text-white">{TEXT.tabs.integration[isZh ? 'zh' : 'en']}</h2>
                        <Badge className="bg-white/10 text-gray-300 border-0">{filteredIntegrations.length}</Badge>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setActiveTab('integration')}
                        className="text-gray-400 hover:text-white hover:bg-white/5"
                      >
                        {TEXT.actions.viewAll[isZh ? 'zh' : 'en']}
                        <ArrowRight className="w-4 h-4 ml-1" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                      {filteredIntegrations.slice(0, 4).map((integration, idx) => renderIntegrationCard(integration, idx))}
                    </div>
                  </div>
                </FadeIn>
              )}
            </>
          )}

          {/* API Tab */}
          {activeTab === 'api' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredApis.map((api, idx) => renderApiCard(api, idx))}
              </div>
            </FadeIn>
          )}

          {/* MCP Tab */}
          {activeTab === 'mcp' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredMcps.map((mcp, idx) => renderMcpCard(mcp, idx))}
              </div>
            </FadeIn>
          )}

          {/* Skill Tab */}
          {activeTab === 'skill' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredSkills.map((skill, idx) => renderSkillCard(skill, idx))}
              </div>
            </FadeIn>
          )}

          {/* Tool Tab */}
          {activeTab === 'tool' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredTools.map((tool, idx) => renderToolCard(tool, idx))}
              </div>
            </FadeIn>
          )}

          {/* Agent Tab */}
          {activeTab === 'agent' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredAgents.length > 0 ? (
                  filteredAgents.map((agent, idx) => renderAgentCard(agent, idx))
                ) : (
                  <div className="col-span-full text-center py-16">
                    <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-pink-500/20 to-purple-500/20 flex items-center justify-center">
                      <Bot className="w-10 h-10 text-pink-400" />
                    </div>
                    <h3 className="text-xl font-semibold text-white mb-2">
                      {isZh ? '暂无 Agent' : 'No Agents Found'}
                    </h3>
                    <p className="text-gray-400">
                      {isZh ? '前往 Agent 市场发现更多' : 'Go to Agent Market to discover more'}
                    </p>
                    <Button
                      className="mt-4 bg-gradient-to-r from-pink-500 to-purple-500 hover:from-pink-600 hover:to-purple-600"
                      onClick={() => navigation.push('/console/agent-market')}
                    >
                      <Bot className="w-4 h-4 mr-2" />
                      {isZh ? '浏览 Agent 市场' : 'Browse Agent Market'}
                    </Button>
                  </div>
                )}
              </div>
            </FadeIn>
          )}

          {/* Integration Tab */}
          {activeTab === 'integration' && (
            <FadeIn>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
                {filteredIntegrations.length > 0 ? (
                  filteredIntegrations.map((integration, idx) => renderIntegrationCard(integration, idx))
                ) : (
                  <div className="col-span-full text-center py-16">
                    <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-gray-700 to-gray-800 flex items-center justify-center">
                      <Link className="w-10 h-10 text-gray-500" />
                    </div>
                    <h3 className="text-xl font-semibold text-white mb-2">
                      {isZh ? '暂无外部集成' : 'No External Integrations'}
                    </h3>
                    <p className="text-gray-400">
                      {isZh ? '前往外部集成页面添加您的第一个集成' : 'Go to external integrations to add your first one'}
                    </p>
                    <Button
                      className="mt-4 bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600"
                      onClick={() => navigation.push('/console/integrations')}
                    >
                      <Plus className="w-4 h-4 mr-2" />
                      {isZh ? '添加集成' : 'Add Integration'}
                    </Button>
                  </div>
                )}
              </div>
            </FadeIn>
          )}
        </div>
      </div>
      {/* Add Integration Dialog */}
      <AddIntegrationDialog
        isOpen={isAddDialogOpen}
        onClose={() => setIsAddDialogOpen(false)}
      />
    </div>
  );
}
