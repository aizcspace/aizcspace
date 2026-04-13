/**
 * AgentMarketPage - Agent市场页面
 *
 * 集成市场中的Agent市场标签页
 * 展示用户发布的Agent，支持购买和使用
 */

import { useState, useMemo } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Bot,
  Search,
  Filter,
  Star,
  Download,
  TrendingUp,
  ShoppingCart,
  Play,
  MoreHorizontal,
  Cpu,
  Code2,
  Video,
  ShoppingBag,
  Megaphone,
  LineChart,
  ArrowRight,
  Sparkles,
  Zap,
  CheckCircle,
  ExternalLink,
  Heart,
  Share2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useLanguage } from '@/context/LanguageContext';
import type { MarketAgent, WorkbenchType } from './types';
import { WORKBENCH_CONFIG, AGENT_CATEGORIES } from './types';
import { mockMarketAgents } from './mocks/agents';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

const TEXT = {
  title: { zh: 'Agent 市场', en: 'Agent Market' },
  subtitle: { zh: '发现、购买和使用 AI Agent', en: 'Discover, purchase and use AI Agents' },
  searchPlaceholder: { zh: '搜索 Agent...', en: 'Search agents...' },
  all: { zh: '全部', en: 'All' },
  trending: { zh: '热门', en: 'Trending' },
  new: { zh: '新品', en: 'New' },
  topRated: { zh: '高分', en: 'Top Rated' },
  myAgents: { zh: '我的 Agent', en: 'My Agents' },
  buy: { zh: '购买', en: 'Buy' },
  try: { zh: '试用', en: 'Try' },
  viewDetails: { zh: '查看详情', en: 'View Details' },
  runs: { zh: '运行', en: 'Runs' },
  sales: { zh: '销量', en: 'Sales' },
  rating: { zh: '评分', en: 'Rating' },
  free: { zh: '免费', en: 'Free' },
  perMonth: { zh: '/月', en: '/month' },
  perUse: { zh: '/次', en: '/use' },
  subscription: { zh: '订阅', en: 'Sub' },
  oneTime: { zh: '一次性', en: 'One-time' },
};

// 工作台筛选选项
const WORKBENCH_FILTERS: { id: WorkbenchType | 'all'; name: { zh: string; en: string }; icon: any }[] = [
  { id: 'all', name: { zh: '全部工作台', en: 'All Workbenches' }, icon: Bot },
  { id: 'dev', name: { zh: '开发', en: 'Dev' }, icon: Code2 },
  { id: 'financial', name: { zh: '金融', en: 'Finance' }, icon: LineChart },
  { id: 'video', name: { zh: '视频', en: 'Video' }, icon: Video },
  { id: 'ecommerce', name: { zh: '电商', en: 'E-commerce' }, icon: ShoppingBag },
  { id: 'marketing', name: { zh: '营销', en: 'Marketing' }, icon: Megaphone },
];

// 排序选项
const SORT_OPTIONS = [
  { id: 'popular', name: { zh: '最受欢迎', en: 'Most Popular' } },
  { id: 'newest', name: { zh: '最新发布', en: 'Newest' } },
  { id: 'rating', name: { zh: '评分最高', en: 'Highest Rated' } },
  { id: 'price_asc', name: { zh: '价格从低到高', en: 'Price: Low to High' } },
  { id: 'price_desc', name: { zh: '价格从高到低', en: 'Price: High to Low' } },
];

export default function AgentMarketPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [searchQuery, setSearchQuery] = useState('');
  const [workbenchFilter, setWorkbenchFilter] = useState<WorkbenchType | 'all'>('all');
  const [categoryFilter, setCategoryFilter] = useState<string>('all');
  const [sortBy, setSortBy] = useState('popular');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');

  // 统计数据
  const stats = useMemo(() => {
    const published = mockMarketAgents.filter(a => a.publishStatus === 'published');
    return {
      total: published.length,
      totalSales: published.reduce((sum, a) => sum + a.stats.totalSales, 0),
      avgRating: published.length > 0
        ? (published.reduce((sum, a) => sum + a.rating, 0) / published.length).toFixed(1)
        : '0',
    };
  }, []);

  // 筛选和排序
  const filteredAgents = useMemo(() => {
    let agents = mockMarketAgents.filter(agent => agent.publishStatus === 'published');

    // 搜索
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      agents = agents.filter(
        agent =>
          agent.name.toLowerCase().includes(query) ||
          agent.description.toLowerCase().includes(query) ||
          agent.tags.some(tag => tag.toLowerCase().includes(query))
      );
    }

    // 工作台筛选
    if (workbenchFilter !== 'all') {
      agents = agents.filter(agent => agent.workbenchType === workbenchFilter);
    }

    // 分类筛选
    if (categoryFilter !== 'all') {
      agents = agents.filter(agent => agent.category === categoryFilter);
    }

    // 排序
    switch (sortBy) {
      case 'popular':
        agents = agents.sort((a, b) => b.stats.totalSales - a.stats.totalSales);
        break;
      case 'newest':
        agents = agents.sort((a, b) => new Date(b.publishedAt || '').getTime() - new Date(a.publishedAt || '').getTime());
        break;
      case 'rating':
        agents = agents.sort((a, b) => b.rating - a.rating);
        break;
      case 'price_asc':
        agents = agents.sort((a, b) => a.pricing.price - b.pricing.price);
        break;
      case 'price_desc':
        agents = agents.sort((a, b) => b.pricing.price - a.pricing.price);
        break;
    }

    return agents;
  }, [searchQuery, workbenchFilter, categoryFilter, sortBy]);

  // 热门Agent
  const trendingAgents = useMemo(() => {
    return mockMarketAgents
      .filter(a => a.publishStatus === 'published')
      .sort((a, b) => b.stats.totalSales - a.stats.totalSales)
      .slice(0, 4);
  }, []);

  // 格式化数字
  const formatNumber = (num: number) => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  };

  // 格式化价格
  const formatPrice = (agent: MarketAgent) => {
    const { pricing } = agent;
    if (pricing.type === 'free') return TEXT.free[isZh ? 'zh' : 'en'];
    if (pricing.type === 'subscription') return `${pricing.price} AIZC${TEXT.perMonth[isZh ? 'zh' : 'en']}`;
    if (pricing.type === 'pay_per_use') return `${pricing.price} AIZC${TEXT.perUse[isZh ? 'zh' : 'en']}`;
    return `${pricing.price} AIZC`;
  };

  // 渲染Agent卡片
  const renderAgentCard = (agent: MarketAgent, index: number) => {
    const workbench = WORKBENCH_CONFIG[agent.workbenchType];

    return (
      <motion.div
        key={agent.id}
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3, delay: index * 0.05 }}
      >
        <Card className="group bg-slate-900/50 backdrop-blur-xl border-white/10 hover:border-white/20 transition-all duration-300 overflow-hidden">
          {/* 封面 */}
          <div className={`h-32 bg-gradient-to-br ${workbench.gradient} relative`}>
            <div className="absolute inset-0 bg-black/20" />
            <div className="absolute top-3 right-3 flex gap-2">
              <Badge className="bg-black/30 text-white border-0 backdrop-blur-sm">
                <Star className="w-3 h-3 mr-1 text-yellow-400 fill-current" />
                {agent.rating}
              </Badge>
            </div>
            <div className="absolute bottom-3 left-3">
              <Badge className={`bg-${workbench.color}-500/30 text-white border-0 backdrop-blur-sm`}>
                {workbench.name[isZh ? 'zh' : 'en']}
              </Badge>
            </div>
          </div>

          <CardContent className="p-4">
            {/* 标题和价格 */}
            <div className="flex items-start justify-between mb-2">
              <div>
                <h3 className="font-semibold text-white group-hover:text-blue-400 transition-colors line-clamp-1">
                  {agent.name}
                </h3>
                <p className="text-xs text-slate-400">{agent.publisherName}</p>
              </div>
              <div className="text-right">
                <p className="text-sm font-bold text-amber-400">
                  {formatPrice(agent)}
                </p>
                {agent.pricing.type === 'subscription' && agent.pricing.trialDays && (
                  <p className="text-xs text-green-400">
                    {agent.pricing.trialDays} {isZh ? '天试用' : 'day trial'}
                  </p>
                )}
              </div>
            </div>

            {/* 简短描述 */}
            <p className="text-sm text-slate-400 mb-3 line-clamp-2">
              {agent.shortDescription}
            </p>

            {/* 标签 */}
            <div className="flex flex-wrap gap-1 mb-3">
              {agent.tags.slice(0, 3).map(tag => (
                <Badge
                  key={tag}
                  variant="outline"
                  className="text-xs border-white/10 text-slate-400"
                >
                  {tag}
                </Badge>
              ))}
            </div>

            {/* 统计 */}
            <div className="flex items-center gap-4 text-xs text-slate-500 mb-3">
              <span className="flex items-center gap-1">
                <Download className="w-3 h-3" />
                {formatNumber(agent.stats.totalSales)}
              </span>
              <span className="flex items-center gap-1">
                <Zap className="w-3 h-3" />
                {formatNumber(agent.stats.totalExecutions)}
              </span>
              <span className="flex items-center gap-1">
                <CheckCircle className="w-3 h-3" />
                {agent.stats.successRate}%
              </span>
            </div>

            {/* 操作按钮 */}
            <div className="flex gap-2">
              {agent.demo.enabled && (
                <Button
                  variant="outline"
                  size="sm"
                  className="flex-1 border-white/10 text-slate-300 hover:bg-white/5 hover:text-white"
                >
                  <Play className="w-3 h-3 mr-1" />
                  {TEXT.try[isZh ? 'zh' : 'en']}
                </Button>
              )}
              <Button
                size="sm"
                className={`flex-1 bg-gradient-to-r ${workbench.gradient} text-white`}
              >
                <ShoppingCart className="w-3 h-3 mr-1" />
                {TEXT.buy[isZh ? 'zh' : 'en']}
              </Button>
            </div>
          </CardContent>
        </Card>
      </motion.div>
    );
  };

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      <div className="max-w-7xl mx-auto space-y-8">
        {/* Header */}
        <motion.div
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          className="flex items-center justify-between"
        >
          <div className="flex items-center gap-3">
            <div className="p-3 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
              <Bot className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-2xl font-bold text-white">{TEXT.title[isZh ? 'zh' : 'en']}</h1>
              <p className="text-sm text-slate-400">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
            </div>
          </div>
          <div className="flex gap-3">
            <Button
              variant="outline"
              className="border-white/10 text-white hover:bg-white/5"
              onClick={() => navigation.push('/console/my-agents')}
            >
              {TEXT.myAgents[isZh ? 'zh' : 'en']}
            </Button>
          </div>
        </motion.div>

        {/* Stats */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
          className="grid grid-cols-3 gap-4"
        >
          <Card className="bg-slate-900/50 border-white/10">
            <CardContent className="p-4 flex items-center gap-4">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                <Bot className="w-5 h-5 text-white" />
              </div>
              <div>
                <p className="text-sm text-slate-400">{TEXT.all[isZh ? 'zh' : 'en']}</p>
                <p className="text-xl font-bold text-white">{stats.total}</p>
              </div>
            </CardContent>
          </Card>
          <Card className="bg-slate-900/50 border-white/10">
            <CardContent className="p-4 flex items-center gap-4">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-green-500 to-emerald-500 flex items-center justify-center">
                <ShoppingCart className="w-5 h-5 text-white" />
              </div>
              <div>
                <p className="text-sm text-slate-400">{TEXT.sales[isZh ? 'zh' : 'en']}</p>
                <p className="text-xl font-bold text-white">{formatNumber(stats.totalSales)}</p>
              </div>
            </CardContent>
          </Card>
          <Card className="bg-slate-900/50 border-white/10">
            <CardContent className="p-4 flex items-center gap-4">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-yellow-500 to-amber-500 flex items-center justify-center">
                <Star className="w-5 h-5 text-white" />
              </div>
              <div>
                <p className="text-sm text-slate-400">{TEXT.rating[isZh ? 'zh' : 'en']}</p>
                <p className="text-xl font-bold text-white">{stats.avgRating}</p>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        {/* 热门推荐 */}
        {trendingAgents.length > 0 && !searchQuery && workbenchFilter === 'all' && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.2 }}
            className="space-y-4"
          >
            <div className="flex items-center gap-2">
              <TrendingUp className="w-5 h-5 text-red-400" />
              <h2 className="text-lg font-semibold text-white">{TEXT.trending[isZh ? 'zh' : 'en']}</h2>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              {trendingAgents.map((agent, idx) => renderAgentCard(agent, idx))}
            </div>
          </motion.div>
        )}

        {/* 筛选栏 */}
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.3 }}
          className="space-y-4"
        >
          {/* 搜索 */}
          <div className="relative">
            <Search className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-500" />
            <Input
              placeholder={TEXT.searchPlaceholder[isZh ? 'zh' : 'en']}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-12 h-12 bg-slate-900/50 border-white/10 text-white placeholder:text-slate-500"
            />
          </div>

          {/* 工作台筛选 */}
          <div className="flex flex-wrap gap-2">
            {WORKBENCH_FILTERS.map((filter) => (
              <Button
                key={filter.id}
                variant={workbenchFilter === filter.id ? 'default' : 'outline'}
                size="sm"
                onClick={() => setWorkbenchFilter(filter.id)}
                className={
                  workbenchFilter === filter.id
                    ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0'
                    : 'border-white/10 text-slate-400 hover:text-white hover:bg-white/5'
                }
              >
                <filter.icon className="w-4 h-4 mr-1" />
                {filter.name[isZh ? 'zh' : 'en']}
              </Button>
            ))}
          </div>

          {/* 分类和排序 */}
          <div className="flex gap-3">
            <Select value={categoryFilter} onValueChange={setCategoryFilter}>
              <SelectTrigger className="w-40 bg-slate-900/50 border-white/10 text-white">
                <Filter className="w-4 h-4 mr-2" />
                <SelectValue placeholder={isZh ? '分类' : 'Category'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-900 border-white/10">
                <SelectItem value="all" className="text-white">{TEXT.all[isZh ? 'zh' : 'en']}</SelectItem>
                {AGENT_CATEGORIES.map(cat => (
                  <SelectItem key={cat.id} value={cat.id} className="text-white">
                    {cat.name[isZh ? 'zh' : 'en']}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>

            <Select value={sortBy} onValueChange={setSortBy}>
              <SelectTrigger className="w-48 bg-slate-900/50 border-white/10 text-white">
                <Sparkles className="w-4 h-4 mr-2" />
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-900 border-white/10">
                {SORT_OPTIONS.map(opt => (
                  <SelectItem key={opt.id} value={opt.id} className="text-white">
                    {opt.name[isZh ? 'zh' : 'en']}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </motion.div>

        {/* Agent列表 */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {filteredAgents.map((agent, idx) => renderAgentCard(agent, idx))}
        </div>

        {/* 空状态 */}
        {filteredAgents.length === 0 && (
          <motion.div
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            className="text-center py-20"
          >
            <div className="w-20 h-20 mx-auto mb-4 rounded-full bg-slate-800 flex items-center justify-center">
              <Bot className="w-10 h-10 text-slate-500" />
            </div>
            <h3 className="text-xl font-semibold text-white mb-2">
              {isZh ? '暂无 Agent' : 'No Agents Found'}
            </h3>
            <p className="text-slate-400">
              {isZh ? '尝试调整筛选条件或搜索关键词' : 'Try adjusting filters or search terms'}
            </p>
          </motion.div>
        )}
      </div>
    </div>
  );
}
