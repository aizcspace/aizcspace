// AI Model Market Page
// Redesigned with current project dark theme style
import { useState, useMemo, useEffect } from 'react';
import { useQuery, useMutation } from '@tanstack/react-query';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Brain,
  Zap,
  DollarSign,
  Activity,
  Server,
  Cloud,
  BarChart3,
  RefreshCw,
  CheckCircle,
  Plus,
  Cpu,
  Search,
  Filter,
  ChevronRight,
  Star,
  TrendingUp,
  Clock,
  Shield,
  Sparkles,
  MapPin,
  Wifi,
  Award,
  Users,
  Wallet,
  ExternalLink,
  Info,
  Database,
  Image as ImageIcon,
  Eye,
  Mic,
  Headphones,
  Video,
  LayoutGrid,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { useToast } from '@/hooks/use-toast';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Progress } from '@/components/ui/progress';

// Import components from ai-model-market feature
import { AIZCKlineChart } from '@/features/console/ai-model-market/components/AIZCKlineChart';
import { ModelPriceComparison } from '@/features/console/ai-model-market/components/ModelPriceComparison';
import { OracleService } from '@/features/console/ai-model-market/components/OracleService';

// Import API
import { fetchAIModels, saveModelPreference, fetchModelMiners, AIModel, getOfficialPricing, MinerConfig } from '@/features/console/ai-model-market/api/modelApi';
import { fetchMarketStats } from '@/features/console/ai-model-market/api/statsApi';
import { getOraclePrices } from '@/features/console/ai-model-market/api/oracleApi';

// Animation variants
const containerVariants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.05 },
  },
};

const itemVariants = {
  hidden: { opacity: 0, y: 20 },
  visible: { opacity: 1, y: 0 },
};

// Status config - 使用圆点样式替代长方形
const statusConfig = {
  active: { icon: CheckCircle, color: 'text-emerald-400', dotColor: 'bg-emerald-400', label: '运行中' },
  maintenance: { icon: Clock, color: 'text-amber-400', dotColor: 'bg-amber-400', label: '维护中' },
  inactive: { icon: Server, color: 'text-slate-400', dotColor: 'bg-slate-400', label: '离线' },
};

// 模型分类配置
const categoryConfig: Record<string, { label: string; color: string; icon: string }> = {
  llm: { label: '大语言模型', color: 'from-blue-500 to-cyan-500', icon: '🤖' },
  embedding: { label: '文本嵌入', color: 'from-purple-500 to-pink-500', icon: '📊' },
  'image-gen': { label: '图像生成', color: 'from-emerald-500 to-green-500', icon: '🎨' },
  'image-understanding': { label: '图像理解', color: 'from-amber-500 to-orange-500', icon: '👁️' },
  speech: { label: '语音', color: 'from-rose-500 to-red-500', icon: '🎤' },
  audio: { label: '音频', color: 'from-violet-500 to-purple-500', icon: '🔊' },
  video: { label: '视频', color: 'from-indigo-500 to-blue-500', icon: '🎬' },
};

// 分类导航配置
const categoryNavItems = [
  { id: 'all', label: '全部', icon: Cloud, color: 'from-gray-500 to-slate-500' },
  { id: 'llm', label: '大语言模型', icon: Brain, color: 'from-blue-500 to-cyan-500' },
  { id: 'embedding', label: '文本嵌入', icon: Database, color: 'from-purple-500 to-pink-500' },
  { id: 'image-gen', label: '图像生成', icon: ImageIcon, color: 'from-emerald-500 to-green-500' },
  { id: 'image-understanding', label: '图像理解', icon: Eye, color: 'from-amber-500 to-orange-500' },
  { id: 'speech', label: '语音合成', icon: Mic, color: 'from-rose-500 to-red-500' },
  { id: 'audio', label: '音频处理', icon: Headphones, color: 'from-violet-500 to-purple-500' },
  { id: 'video', label: '视频生成', icon: Video, color: 'from-indigo-500 to-blue-500' },
];

// Provider colors
const providerColors: Record<string, string> = {
  openai: 'from-emerald-500 to-teal-500',
  anthropic: 'from-amber-500 to-orange-500',
  google: 'from-blue-500 to-cyan-500',
  gemini: 'from-blue-500 to-cyan-500',
  mistral: 'from-purple-500 to-pink-500',
  groq: 'from-red-500 to-pink-500',
  'litellm-proxy': 'from-indigo-500 to-purple-500',
  default: 'from-slate-500 to-gray-500',
};

export function AIModelsListPage() {
  const navigation = useNavigationAdapter();
  const { toast } = useToast();
  const [selectedModel, setSelectedModel] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<'models' | 'prices' | 'oracle' | 'chart'>('models');
  const [sortBy, setSortBy] = useState<'default' | 'price' | 'latency'>('default');
  const [favorites, setFavorites] = useState<Set<string>>(new Set());
  const [selectedModelDetail, setSelectedModelDetail] = useState<AIModel | null>(null);
  const [minerDialogOpen, setMinerDialogOpen] = useState(false);
  const [modelMiners, setModelMiners] = useState<MinerConfig[]>([]);
  const [minersLoading, setMinersLoading] = useState(false);

  // Filter states
  const [search, setSearch] = useState('');
  const [providerFilter, setProviderFilter] = useState('all');
  const [categoryFilter, setCategoryFilter] = useState<string>('all');

  // Fetch oracle prices
  const { data: oraclePrices = [], isLoading: oracleLoading, refetch: refetchOracle } = useQuery({
    queryKey: ['oraclePrices'],
    queryFn: getOraclePrices,
    refetchInterval: 30000,
  });

  const lastUpdate = oraclePrices.length > 0 && oraclePrices[0]?.lastUpdate
    ? new Date(oraclePrices[0].lastUpdate)
    : new Date();

  // Fetch AI models from database
  const { data: models = [], isLoading: modelsLoading, error: modelsError } = useQuery({
    queryKey: ['ai-models'],
    queryFn: () => fetchAIModels({ limit: 1000 }),
    staleTime: 5 * 60 * 1000,
    retry: 2,
  });

  // Fetch market stats
  const { data: marketStats } = useQuery({
    queryKey: ['market-stats'],
    queryFn: fetchMarketStats,
    staleTime: 2 * 60 * 1000,
  });

  // Toggle favorite
  const toggleFavorite = (modelId: string) => {
    const newFavorites = new Set(favorites);
    if (newFavorites.has(modelId)) {
      newFavorites.delete(modelId);
    } else {
      newFavorites.add(modelId);
    }
    setFavorites(newFavorites);
  };

  // Filter and sort models
  const filteredAndSortedModels = useMemo(() => {
    let result = [...models];

    // Search filter
    if (search) {
      const searchLower = search.toLowerCase();
      result = result.filter(m =>
        m.name.toLowerCase().includes(searchLower) ||
        m.provider.toLowerCase().includes(searchLower) ||
        m.description.toLowerCase().includes(searchLower)
      );
    }

    // Provider filter
    if (providerFilter !== 'all') {
      result = result.filter(m => m.provider.toLowerCase() === providerFilter.toLowerCase());
    }

    // Category filter
    if (categoryFilter !== 'all') {
      result = result.filter(m => m.category === categoryFilter);
    }

    // Sort
    if (sortBy === 'price') {
      result.sort((a, b) => {
        const priceA = parseFloat(a.platformPrice.replace(/[^0-9.]/g, '')) || 0;
        const priceB = parseFloat(b.platformPrice.replace(/[^0-9.]/g, '')) || 0;
        return priceA - priceB;
      });
    } else if (sortBy === 'latency') {
      result.sort((a, b) => {
        const latencyA = parseFloat(a.latency.replace('ms', '')) || Infinity;
        const latencyB = parseFloat(b.latency.replace('ms', '')) || Infinity;
        return latencyA - latencyB;
      });
    }

    return result;
  }, [models, search, providerFilter, categoryFilter, sortBy]);

  // Get unique providers
  const providers = useMemo(() => {
    const uniqueProviders = [...new Set(models.map(m => m.provider))];
    return ['all', ...uniqueProviders];
  }, [models]);

  // Manual refresh
  const handleManualRefresh = () => {
    refetchOracle();
  };

  // Use model mutation
  const useModelMutation = useMutation({
    mutationFn: (modelId: string) => saveModelPreference({ model_id: modelId, preference_type: 'default' }),
    onSuccess: (data, modelId) => {
      setSelectedModel(modelId);
      toast({
        title: '模型已选择',
        description: '已保存您的模型偏好',
      });
    },
    onError: (error) => {
      toast({
        title: '保存失败',
        description: '无法保存模型偏好，请稍后重试',
        variant: 'destructive',
      });
    },
  });

  const useModel = (modelId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    useModelMutation.mutate(modelId);
  };

  // Format time
  // Fetch miners when dialog opens
  useEffect(() => {
    if (minerDialogOpen && selectedModelDetail) {
      setMinersLoading(true);
      fetchModelMiners(selectedModelDetail.id)
        .then(miners => {
          setModelMiners(miners);
        })
        .catch(err => {
          console.error('Failed to fetch miners:', err);
          setModelMiners([]);
        })
        .finally(() => {
          setMinersLoading(false);
        });
    } else {
      setModelMiners([]);
    }
  }, [minerDialogOpen, selectedModelDetail]);

  const formatTime = (date: Date) => {
    return date.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  // Format number
  const formatNumber = (num: number) => {
    if (num >= 1000000) {
      return `${(num / 1000000).toFixed(1)}M`;
    } else if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  // Get provider color
  const getProviderColor = (provider: string) => {
    return providerColors[provider.toLowerCase()] || providerColors.default;
  };

  // Stats
  const stats = useMemo(() => ({
    total: models.length,
    online: models.filter(m => m.status === 'active').length,
    calls24h: marketStats?.calls_24h || 0,
    aitConsumption: marketStats?.ait_consumption || 0,
  }), [models, marketStats]);

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      {/* Header */}
      <div className="mb-8">
        <motion.div
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          className="flex items-center justify-between"
        >
          <div>
            <div className="flex items-center gap-3 mb-2">
              <div className="p-2 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500">
                <Brain className="w-6 h-6 text-white" />
              </div>
              <h1 className="text-3xl font-bold text-white">AI模型市场</h1>
            </div>
            <p className="text-gray-400">
              基于区块链预言机的AI模型价格对比，使用AIT代币享受优惠价格
            </p>
          </div>
          <div className="flex items-center gap-3">
            <Button
              variant="outline"
              onClick={handleManualRefresh}
              disabled={oracleLoading}
              className="border-white/10 bg-slate-900/50 text-gray-300 hover:bg-slate-800 hover:text-white"
            >
              <RefreshCw className={`w-4 h-4 mr-2 ${oracleLoading ? 'animate-spin' : ''}`} />
              刷新
            </Button>
            <Button
              onClick={() => navigation.push('/console/miner')}
              variant="outline"
              className="border-white/10 bg-slate-900/50 text-gray-300 hover:bg-slate-800 hover:text-white"
            >
              <Cpu className="w-4 h-4 mr-2" />
              矿工控制台
            </Button>
            <Button
              onClick={() => navigation.push('/console/miner-settings')}
              className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:opacity-90 text-white"
            >
              <Plus className="w-4 h-4 mr-2" />
              成为矿工
            </Button>
          </div>
        </motion.div>

        {/* Status Bar */}
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.1 }}
          className="flex items-center gap-6 text-sm text-gray-500 mt-4"
        >
          <div className="flex items-center gap-2">
            <RefreshCw className={`w-4 h-4 ${oracleLoading ? 'animate-spin' : ''}`} />
            <span>最后更新: {formatTime(lastUpdate)}</span>
          </div>
          <div className="flex items-center gap-2">
            <div className={`w-2 h-2 rounded-full ${modelsError ? 'bg-red-500' : 'bg-emerald-500'} animate-pulse`} />
            <span className={modelsError ? 'text-red-400' : 'text-emerald-400'}>
              {modelsError ? '连接失败' : '预言机在线'}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 rounded-full bg-blue-500 animate-pulse" />
            <span className="text-blue-400">实时数据</span>
          </div>
        </motion.div>
      </div>

      {/* Stats Cards */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.1 }}
        className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8"
      >
        {[
          { label: '可用模型', value: stats.total, icon: Cloud, color: 'from-blue-500 to-cyan-500', subtext: `${stats.online} 在线` },
          { label: '24小时调用', value: formatNumber(stats.calls24h), icon: Activity, color: 'from-emerald-500 to-teal-500', subtext: '+12%' },
          { label: 'AIT消耗', value: formatNumber(stats.aitConsumption), icon: DollarSign, color: 'from-purple-500 to-pink-500', subtext: '+8%' },
          { label: '提供商', value: providers.length - 1, icon: Server, color: 'from-amber-500 to-orange-500', subtext: '官方+社区' },
        ].map((stat, index) => (
          <Card key={index} className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-4">
              <div className="flex items-start justify-between">
                <div>
                  <p className="text-gray-400 text-sm mb-1">{stat.label}</p>
                  <div className="flex items-baseline gap-2">
                    <span className="text-2xl font-bold text-white">{stat.value}</span>
                    {stat.subtext && (
                      <span className="text-xs text-emerald-400">{stat.subtext}</span>
                    )}
                  </div>
                </div>
                <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${stat.color} flex items-center justify-center`}>
                  <stat.icon className="w-5 h-5 text-white" />
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </motion.div>

      {/* Tab Navigation */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.2 }}
        className="mb-6"
      >
        <div className="flex items-center justify-between">
          <div className="inline-flex bg-slate-900/50 backdrop-blur-xl rounded-lg p-1 border border-white/10">
            {[
              { id: 'models', label: '模型列表', icon: Brain },
              { id: 'prices', label: '价格对比', icon: DollarSign },
              { id: 'chart', label: 'K线图', icon: BarChart3 },
              { id: 'oracle', label: '预言机', icon: Activity },
            ].map((tab) => {
              const Icon = tab.icon;
              const isActive = activeTab === tab.id;
              return (
                <Button
                  key={tab.id}
                  variant="ghost"
                  onClick={() => setActiveTab(tab.id as any)}
                  className={`flex items-center gap-2 px-4 py-2 rounded-lg transition-all ${
                    isActive
                      ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-white'
                      : 'text-gray-400 hover:text-white hover:bg-white/5'
                  }`}
                >
                  <Icon className={`w-4 h-4 ${isActive ? 'text-blue-400' : ''}`} />
                  {tab.label}
                </Button>
              );
            })}
          </div>

          {/* Sort Dropdown */}
          {activeTab === 'models' && (
            <div className="flex items-center gap-2">
              <select
                value={sortBy}
                onChange={(e) => setSortBy(e.target.value as any)}
                className="bg-slate-900/50 border border-white/10 rounded-lg px-3 py-2 text-sm text-gray-300 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
              >
                <option value="default">默认排序</option>
                <option value="price">价格最低</option>
                <option value="latency">延迟最低</option>
              </select>
            </div>
          )}
        </div>
      </motion.div>

      {/* Tab Content */}
      <AnimatePresence mode="wait">
        {activeTab === 'models' && (
          <motion.div
            key="models"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            transition={{ duration: 0.3 }}
          >
            {/* Category Navigation */}
            <div className="mb-6">
              <div className="flex items-center gap-2 mb-3">
                <LayoutGrid className="w-4 h-4 text-gray-400" />
                <span className="text-sm text-gray-400">模型分类</span>
              </div>
              <div className="flex flex-wrap gap-2">
                {categoryNavItems.map((cat) => {
                  const Icon = cat.icon;
                  const isActive = categoryFilter === cat.id;
                  const count = cat.id === 'all'
                    ? models.length
                    : models.filter(m => m.category === cat.id).length;

                  return (
                    <button
                      key={cat.id}
                      onClick={() => setCategoryFilter(cat.id)}
                      className={`flex items-center gap-2 px-3 py-2 rounded-lg transition-all border ${
                        isActive
                          ? `bg-gradient-to-r ${cat.color} text-white border-transparent`
                          : 'bg-slate-900/50 border-white/10 text-gray-400 hover:text-white hover:bg-slate-800'
                      }`}
                    >
                      <Icon className="w-4 h-4" />
                      <span className="text-sm font-medium">{cat.label}</span>
                      <span className={`text-xs px-1.5 py-0.5 rounded-full ${
                        isActive ? 'bg-white/20' : 'bg-slate-700 text-gray-400'
                      }`}>
                        {count}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Search and Filter */}
            <div className="flex flex-col sm:flex-row gap-4 mb-6">
              <div className="relative flex-1">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-500" />
                <Input
                  placeholder="搜索模型名称、提供商..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="pl-10 bg-slate-900/50 border-white/10 text-white placeholder:text-gray-500"
                />
              </div>
              <div className="flex items-center gap-2">
                <Filter className="w-4 h-4 text-gray-400" />
                <select
                  value={providerFilter}
                  onChange={(e) => setProviderFilter(e.target.value)}
                  className="bg-slate-900/50 border border-white/10 rounded-lg px-3 py-2 text-sm text-gray-300 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                >
                  <option value="all">全部提供商</option>
                  {providers.filter(p => p !== 'all').map((provider) => (
                    <option key={provider} value={provider}>{provider}</option>
                  ))}
                </select>
              </div>
            </div>

            {/* Results count */}
            <div className="mb-4 text-sm text-gray-400">
              找到 <span className="font-bold text-white">{filteredAndSortedModels.length}</span> 个模型
              {favorites.size > 0 && (
                <span className="ml-2 text-amber-400">
                  <Star className="w-3 h-3 inline mr-1" />
                  {favorites.size} 个收藏
                </span>
              )}
            </div>

            {/* Loading state */}
            {modelsLoading && (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                {[...Array(8)].map((_, i) => (
                  <Card key={i} className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                    <CardContent className="p-4">
                      <div className="flex items-center gap-3 mb-4">
                        <div className="w-12 h-12 bg-slate-800 rounded-xl animate-pulse" />
                        <div className="flex-1 space-y-2">
                          <div className="h-4 bg-slate-800 rounded animate-pulse w-3/4" />
                          <div className="h-3 bg-slate-800 rounded animate-pulse w-1/2" />
                        </div>
                      </div>
                      <div className="space-y-2">
                        <div className="h-3 bg-slate-800 rounded animate-pulse" />
                        <div className="h-3 bg-slate-800 rounded animate-pulse w-5/6" />
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            )}

            {/* Error state */}
            {modelsError && !modelsLoading && (
              <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                <CardContent className="py-16 text-center">
                  <div className="w-20 h-20 bg-red-500/10 rounded-full flex items-center justify-center mx-auto mb-6">
                    <RefreshCw className="w-10 h-10 text-red-400" />
                  </div>
                  <h3 className="text-xl font-bold text-white mb-3">加载失败</h3>
                  <p className="text-gray-400 mb-6">无法加载模型列表，请检查网络连接或稍后重试</p>
                  <Button
                    onClick={() => window.location.reload()}
                    className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500"
                  >
                    <RefreshCw className="w-4 h-4 mr-2" />
                    重新加载
                  </Button>
                </CardContent>
              </Card>
            )}

            {/* Empty state */}
            {!modelsLoading && !modelsError && filteredAndSortedModels.length === 0 && (
              <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                <CardContent className="py-16 text-center">
                  <div className="w-20 h-20 bg-slate-800 rounded-full flex items-center justify-center mx-auto mb-6">
                    <Brain className="w-10 h-10 text-gray-500" />
                  </div>
                  <h3 className="text-xl font-bold text-white mb-3">暂无可用模型</h3>
                  <p className="text-gray-400 mb-6">
                    {search || providerFilter !== 'all'
                      ? '没有找到匹配的模型，请尝试调整筛选条件'
                      : '系统中还没有AI模型。如果您是矿工，可以添加您的API配置来提供模型服务。'
                    }
                  </p>
                  {(!search && providerFilter === 'all') && (
                    <Button
                      onClick={() => navigation.push('/console/miner-settings')}
                      className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500"
                    >
                      <Plus className="w-4 h-4 mr-2" />
                      作为矿工添加模型
                    </Button>
                  )}
                </CardContent>
              </Card>
            )}

            {/* Models Grid */}
            {!modelsLoading && !modelsError && filteredAndSortedModels.length > 0 && (
              <motion.div
                variants={containerVariants}
                initial="hidden"
                animate="visible"
                className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4"
              >
                {filteredAndSortedModels.map((model) => {
                  const status = statusConfig[model.status] || statusConfig.inactive;
                  const StatusIcon = status.icon;
                  const isFavorite = favorites.has(model.id);
                  const isSelected = selectedModel === model.id;

                  return (
                    <motion.div
                      key={model.id}
                      variants={itemVariants}
                      onClick={() => {
                        setSelectedModelDetail(model);
                        setMinerDialogOpen(true);
                      }}
                      className="group cursor-pointer"
                    >
                      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10 hover:border-white/20 transition-all duration-300 hover:-translate-y-1 hover:shadow-xl hover:shadow-blue-500/10 h-[320px] flex flex-col">
                        <CardContent className="p-4">
                          {/* Header */}
                          <div className="flex items-start justify-between mb-3">
                            <div className="flex items-center gap-3">
                              <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${getProviderColor(model.provider)} flex items-center justify-center text-xl`}>
                                {model.icon}
                              </div>
                              <div>
                                <h3 className="font-bold text-white group-hover:text-blue-400 transition-colors">{model.name}</h3>
                                <p className="text-sm text-gray-400">{model.provider}</p>
                              </div>
                            </div>
                            <div className="flex flex-col items-end gap-1">
                              <button
                                onClick={(e) => {
                                  e.stopPropagation();
                                  toggleFavorite(model.id);
                                }}
                                className="p-1 rounded-lg hover:bg-white/10 transition-colors"
                              >
                                <Star className={`w-4 h-4 ${isFavorite ? 'text-amber-400 fill-amber-400' : 'text-gray-500'}`} />
                              </button>
                              {/* 状态圆点 */}
                              <div className="flex items-center gap-1.5">
                                <div className={`w-2 h-2 rounded-full ${status.dotColor} animate-pulse`} />
                                <span className={`text-xs ${status.color}`}>{status.label}</span>
                              </div>
                            </div>
                          </div>

                          {/* Description */}
                          <p className="text-sm text-gray-400 mb-3 line-clamp-2">
                            {model.description}
                          </p>

                          {/* Provider Count */}
                          {model.providerCount && (
                            <div className="flex items-center gap-2 mb-3">
                              <Badge variant="outline" className="border-white/10 text-gray-400 text-xs">
                                <Shield className="w-3 h-3 mr-1" />
                                {model.providerCount.total} 个提供商
                              </Badge>
                            </div>
                          )}

                          {/* Stats */}
                          <div className="space-y-2 mb-4">
                            <div className="flex items-center justify-between text-sm">
                              <span className="text-gray-500">官方价格</span>
                              <span className="font-semibold text-gray-300">{model.officialPrice}</span>
                            </div>
                            <div className="flex items-center justify-between text-sm">
                              <span className="text-gray-500">折扣价格</span>
                              <div className="flex items-center gap-2">
                                <span className="font-semibold text-emerald-400">{model.platformPrice}</span>
                                {model.discount && (
                                  <Badge className="bg-emerald-500/10 text-emerald-400 text-xs">
                                    -{model.discount}
                                  </Badge>
                                )}
                              </div>
                            </div>
                            <div className="flex items-center justify-between text-sm">
                              <span className="text-gray-500">平均延迟</span>
                              <span className="font-semibold text-white">{model.latency}</span>
                            </div>
                            <div className="flex items-center justify-between text-sm">
                              <span className="text-gray-500">矿工节点</span>
                              <span className="font-semibold text-purple-400">{model.providerCount?.community || 0} 个</span>
                            </div>
                          </div>

                          {/* Action Button */}
                          <Button
                            size="sm"
                            onClick={(e) => useModel(model.id, e)}
                            disabled={useModelMutation.isPending}
                            className={`w-full ${
                              isSelected
                                ? 'bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30'
                                : 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white hover:opacity-90'
                            }`}
                          >
                            {useModelMutation.isPending ? (
                              <RefreshCw className="w-4 h-4 mr-2 animate-spin" />
                            ) : isSelected ? (
                              <CheckCircle className="w-4 h-4 mr-2" />
                            ) : (
                              <Zap className="w-4 h-4 mr-2" />
                            )}
                            {useModelMutation.isPending ? '保存中...' : isSelected ? '使用中' : '使用模型'}
                          </Button>
                        </CardContent>
                      </Card>
                    </motion.div>
                  );
                })}
              </motion.div>
            )}
          </motion.div>
        )}

        {activeTab === 'prices' && (
          <motion.div
            key="prices"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            transition={{ duration: 0.3 }}
          >
            <ModelPriceComparison />
          </motion.div>
        )}

        {activeTab === 'chart' && (
          <motion.div
            key="chart"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            transition={{ duration: 0.3 }}
          >
            <AIZCKlineChart />
          </motion.div>
        )}

        {activeTab === 'oracle' && (
          <motion.div
            key="oracle"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            transition={{ duration: 0.3 }}
          >
            <OracleService />
          </motion.div>
        )}
      </AnimatePresence>

      {/* Miner Details Dialog */}
      <Dialog open={minerDialogOpen} onOpenChange={setMinerDialogOpen}>
        <DialogContent className="max-w-4xl bg-transparent border-0 text-white max-h-[80vh] overflow-hidden p-0 shadow-none">
          <div className="bg-slate-900/95 backdrop-blur-xl border border-white/10 rounded-lg max-h-[80vh] flex flex-col shadow-2xl">
          <DialogHeader className="sticky top-0 z-10 bg-slate-900/95 backdrop-blur-xl border-b border-white/10 p-6 pb-4">
            <DialogTitle className="flex items-center gap-3 pr-8">
              <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${selectedModelDetail?.color || 'from-blue-500 to-purple-500'} flex items-center justify-center text-xl`}>
                {selectedModelDetail?.icon}
              </div>
              <div>
                <div className="text-xl font-bold">{selectedModelDetail?.name}</div>
                <div className="text-sm text-gray-400 font-normal">矿工节点详情</div>
              </div>
            </DialogTitle>
          </DialogHeader>
          <div className="overflow-y-auto scrollbar-hidden p-6 pt-4">

          {selectedModelDetail && (
            <div className="space-y-6">
              {/* Price Comparison */}
              <div className="grid grid-cols-2 gap-4">
                <Card className="bg-slate-800/50 border-white/10">
                  <CardContent className="p-4">
                    <div className="text-sm text-gray-400 mb-1">官方渠道价格</div>
                    <div className="text-2xl font-bold text-gray-300">{selectedModelDetail.officialPrice}</div>
                    <div className="text-xs text-gray-500 mt-1">直接从API提供商购买</div>
                  </CardContent>
                </Card>
                <Card className="bg-slate-800/50 border-white/10">
                  <CardContent className="p-4">
                    <div className="text-sm text-gray-400 mb-1">平台最低价格</div>
                    <div className="text-2xl font-bold text-emerald-400">{selectedModelDetail.platformPrice}</div>
                    <div className="text-xs text-emerald-500/70 mt-1">
                      {selectedModelDetail.discount ? `节省 ${selectedModelDetail.discount}` : '最优矿工报价'}
                    </div>
                  </CardContent>
                </Card>
              </div>

              {/* Platform Channels - Official Providers */}
              <div>
                <h3 className="text-lg font-semibold mb-4 flex items-center gap-2">
                  <Cloud className="w-5 h-5 text-blue-400" />
                  平台官方通道 (1)
                </h3>
                <div className="rounded-lg border border-white/10 overflow-hidden">
                  <Table>
                    <TableHeader>
                      <TableRow className="border-white/10 bg-slate-800/50">
                        <TableHead className="text-gray-400">提供商</TableHead>
                        <TableHead className="text-gray-400">类型</TableHead>
                        <TableHead className="text-gray-400">价格</TableHead>
                        <TableHead className="text-gray-400">延迟</TableHead>
                        <TableHead className="text-gray-400">状态</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      <TableRow className="border-white/10 hover:bg-slate-800/30">
                        <TableCell>
                          <div className="flex items-center gap-2">
                            <div className={`w-8 h-8 rounded-full bg-gradient-to-br ${selectedModelDetail.color} flex items-center justify-center`}>
                              <Cloud className="w-4 h-4 text-white" />
                            </div>
                            <div>
                              <div className="font-medium text-white">{selectedModelDetail.provider} 官方</div>
                              <div className="text-xs text-gray-500">平台直接对接</div>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge className="bg-blue-500/10 text-blue-400">官方</Badge>
                        </TableCell>
                        <TableCell>
                          <div className="text-gray-300">{selectedModelDetail.officialPrice}</div>
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1">
                            <Wifi className="w-3 h-3 text-emerald-400" />
                            <span className="text-emerald-400">~100ms</span>
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1.5">
                            <div className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
                            <span className="text-emerald-400 text-sm">运行中</span>
                          </div>
                        </TableCell>
                      </TableRow>
                    </TableBody>
                  </Table>
                </div>
              </div>

              {/* Miners Table - Community Providers */}
              <div>
                <h3 className="text-lg font-semibold mb-4 flex items-center gap-2">
                  <Users className="w-5 h-5 text-purple-400" />
                  矿工通道 ({modelMiners.length} 个节点)
                </h3>

                {minersLoading ? (
                  <div className="flex items-center justify-center py-8">
                    <RefreshCw className="w-6 h-6 text-blue-400 animate-spin" />
                    <span className="ml-2 text-gray-400">加载矿工数据中...</span>
                  </div>
                ) : modelMiners.length > 0 ? (
                  <div className="rounded-lg border border-white/10 overflow-hidden">
                    <Table>
                      <TableHeader>
                        <TableRow className="border-white/10 bg-slate-800/50">
                          <TableHead className="text-gray-400">矿工</TableHead>
                          <TableHead className="text-gray-400">地区</TableHead>
                          <TableHead className="text-gray-400">延迟</TableHead>
                          <TableHead className="text-gray-400">稳定性</TableHead>
                          <TableHead className="text-gray-400">折扣</TableHead>
                          <TableHead className="text-gray-400">价格</TableHead>
                          <TableHead className="text-gray-400">信誉</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {modelMiners.map((miner) => (
                          <TableRow key={miner.id} className="border-white/10 hover:bg-slate-800/30">
                            <TableCell>
                              <div className="flex items-center gap-2">
                                <div className="w-8 h-8 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                                  <Server className="w-4 h-4 text-white" />
                                </div>
                                <div>
                                  <div className="font-medium text-white">{miner.name}</div>
                                  <div className="text-xs text-gray-500 font-mono">{miner.address}</div>
                                </div>
                              </div>
                            </TableCell>
                            <TableCell>
                              <div className="flex items-center gap-1 text-gray-300">
                                <MapPin className="w-3 h-3 text-gray-500" />
                                {miner.region}
                              </div>
                            </TableCell>
                            <TableCell>
                              <div className="flex items-center gap-1">
                                <Wifi className="w-3 h-3 text-emerald-400" />
                                <span className={miner.latency < 50 ? 'text-emerald-400' : miner.latency < 100 ? 'text-amber-400' : 'text-red-400'}>
                                  {miner.latency}ms
                                </span>
                              </div>
                            </TableCell>
                            <TableCell>
                              <div className="w-24">
                                <div className="flex items-center justify-between text-xs mb-1">
                                  <span className="text-gray-400">{miner.stability}%</span>
                                </div>
                                <Progress
                                  value={miner.stability}
                                  className="h-1.5 bg-slate-700"
                                />
                              </div>
                            </TableCell>
                            <TableCell>
                              <Badge className="bg-blue-500/10 text-blue-400">
                                {(miner.discount * 100).toFixed(0)}%
                              </Badge>
                            </TableCell>
                            <TableCell>
                              {(() => {
                                const [official, setOfficial] = useState<{ input: number; output: number; currency: string } | null>(null);
                                useEffect(() => {
                                  getOfficialPricing(selectedModelDetail.id).then(setOfficial);
                                }, [selectedModelDetail.id]);
                                if (!official) return '-';
                                const avgPrice = (official.input + official.output) / 2;
                                const platformPrice = (avgPrice * miner.discount).toFixed(2);
                                return (
                                  <div className="text-emerald-400 font-semibold">
                                    ${platformPrice}/M
                                  </div>
                                );
                              })()}
                            </TableCell>
                            <TableCell>
                              <div className="flex items-center gap-1">
                                <Award className="w-4 h-4 text-amber-400" />
                                <span className="text-white">{miner.reputation}</span>
                                <span className="text-xs text-gray-500">({miner.totalStaked >= 1000000 ? (miner.totalStaked / 1000000).toFixed(1) + 'M' : (miner.totalStaked / 1000).toFixed(0) + 'K'} AIT)</span>
                              </div>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                ) : (
                  <Card className="bg-slate-800/50 border-white/10">
                    <CardContent className="py-8 text-center">
                      <Info className="w-12 h-12 text-gray-500 mx-auto mb-3" />
                      <p className="text-gray-400">暂无矿工支持此模型</p>
                      <p className="text-sm text-gray-500 mt-1">成为第一个提供此模型的矿工</p>
                      <Button
                        onClick={() => navigation.push('/console/miner-settings')}
                        className="mt-4 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500"
                      >
                        <Plus className="w-4 h-4 mr-2" />
                        成为矿工
                      </Button>
                    </CardContent>
                  </Card>
                )}
              </div>

              {/* Tips */}
              <div className="bg-blue-500/10 border border-blue-500/20 rounded-lg p-4">
                <div className="flex items-start gap-3">
                  <Info className="w-5 h-5 text-blue-400 mt-0.5" />
                  <div>
                    <div className="font-medium text-blue-400 mb-1">如何选择矿工？</div>
                    <ul className="text-sm text-gray-400 space-y-1">
                      <li>• <span className="text-emerald-400">延迟</span>：越低越好，影响响应速度</li>
                      <li>• <span className="text-amber-400">稳定性</span>：越高越好，影响服务可用性</li>
                      <li>• <span className="text-blue-400">折扣</span>：越低折扣率越优惠</li>
                      <li>• <span className="text-purple-400">质押</span>：质押越多，矿工可信度越高</li>
                    </ul>
                  </div>
                </div>
              </div>
            </div>
          )}
          </div>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
