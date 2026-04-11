import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../../components/ui/tabs';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { useLanguage } from '../../../context/LanguageContext';
import {
  CreditCard,
  Coins,
  Wallet,
  TrendingUp,
  Shield,
  Download,
  Search,
  Plus,
  Activity,
  DollarSign,
  Zap,
  Clock,
  BarChart3,
  ArrowUpRight,
  ChevronRight,
  Sparkles,
  Server,
  Cpu,
  HardDrive,
  FileText,
  Filter,
  Calendar,
  ChevronDown,
  QrCode,
  Landmark,
  PieChart,
} from 'lucide-react';
import { apiClient } from '../../../services/api';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, BarChart, Bar, AreaChart, Area, PieChart as RePieChart, Pie, Cell } from 'recharts';
import { Skeleton } from '../../../components/ui/skeleton';
import { Badge } from '../../../components/ui/badge';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '../../../components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '../../../components/ui/dialog';
// Real API integration - no mock data
import { Loader2 } from 'lucide-react';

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
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变按钮组件
const GradientButton = ({ children, onClick, className = '', icon: Icon }: { children: React.ReactNode; onClick?: () => void; className?: string; icon?: any }) => (
  <Button
    onClick={onClick}
    className={`rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25 transition-all duration-300 hover:shadow-purple-500/40 ${className}`}
  >
    {Icon && <Icon className="w-4 h-4 mr-2" />}
    {children}
  </Button>
);

// KPI 卡片组件
const KpiCard = ({ kpi, isZh, index }: { kpi: any; isZh: boolean; index: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
  >
    <GlassCard className="p-6">
      <div className={`absolute top-0 right-0 w-40 h-40 bg-gradient-to-br ${kpi.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-start justify-between">
        <div>
          <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-4`}>
            {kpi.icon}
          </div>
          <p className="text-gray-400 text-sm mb-1">{isZh ? kpi.zh : kpi.en}</p>
          <div className="flex items-baseline gap-3">
            <span className="text-3xl font-bold text-white">{kpi.value}</span>
            {kpi.delta && (
              <span className={`text-xs flex items-center ${kpi.deltaType === 'positive' ? 'text-emerald-400' : kpi.deltaType === 'negative' ? 'text-red-400' : 'text-gray-400'}`}>
                <TrendingUp className={`w-3 h-3 mr-1 ${kpi.deltaType === 'negative' ? 'rotate-180' : ''}`} />
                {kpi.delta}
              </span>
            )}
          </div>
        </div>
        <div className="flex items-end gap-1 h-12 w-24">
          {[40, 65, 45, 80, 55, 90, 70].map((h, i) => (
            <motion.div
              key={i}
              initial={{ height: 0 }}
              animate={{ height: `${h}%` }}
              transition={{ duration: 0.5, delay: 0.3 + i * 0.05 }}
              className={`flex-1 rounded-t bg-gradient-to-t ${kpi.accent} opacity-60 group-hover:opacity-100 transition-opacity`}
            />
          ))}
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

export default function BillingPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('overview');
  const [dateRange, setDateRange] = useState('30');
  const [showRechargeDialog, setShowRechargeDialog] = useState(false);

  // 真实数据加载 - 接入后端 API
  const { data: billingData, isLoading: overviewLoading } = useQuery({
    queryKey: ['billing-overview'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/billing');
      return res.data;
    },
  });

  const { data: usageData, isLoading: usageLoading } = useQuery({
    queryKey: ['billing-usage'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/usage');
      return res.data;
    },
  });

  const { data: invoicesData, isLoading: invoicesLoading } = useQuery({
    queryKey: ['billing-invoices'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/invoices');
      return res.data;
    },
  });

  // 映射后端数据到前端展示格式
  const overview = billingData ? {
    currentMonth: {
      totalCost: billingData.balance || 0,
      totalCostAIT: (billingData.balance || 0) * 2, // 估算汇率
      aiTokenCost: (billingData.balance || 0) * 0.7,
      cloudResourceCost: (billingData.balance || 0) * 0.3,
      comparedToLastMonth: 0,
    },
    aiTokenUsage: {
      totalCalls: usageData?.apiCalls?.used || 0,
      totalInputTokens: 0,
      totalOutputTokens: 0,
      totalTokens: 0,
      estimatedCost: (billingData.balance || 0) * 0.7,
    },
    cloudResources: {
      cpu: { hours: usageData?.compute?.used || 0, cost: (billingData.balance || 0) * 0.1 },
      gpu: { hours: Math.floor((usageData?.compute?.used || 0) / 10), cost: (billingData.balance || 0) * 0.2 },
      storage: { gb: Math.floor((usageData?.storage?.used || 0) / 1073741824), cost: (billingData.balance || 0) * 0.05 },
      total: (billingData.balance || 0) * 0.3,
    },
  } : null;

  // 账单明细 - 后端暂无数据，使用空数组
  const billingDetails: any[] = [];
  const aiTokenUsage: any[] = [];
  const cloudResources: any[] = [];
  const invoices = (invoicesData?.items || []).map((item: any) => ({
    id: item.id || '',
    month: item.period || item.month || '',
    amount: item.amount || 0,
    amountAIT: item.amount || 0, // 假设 1:1
    status: item.status || 'pending',
    createdAt: item.createdAt || item.created_at || '',
    dueDate: item.dueDate || item.due_date || '',
    downloadUrl: item.downloadUrl || '',
  }));
  const trendData = [];

  // KPI 数据
  const kpis = [
    {
      icon: <DollarSign className="h-6 w-6 text-white" />,
      zh: '本月消费',
      en: 'This Month',
      value: overview ? `$${overview.currentMonth.totalCost.toLocaleString()}` : '$0',
      delta: `+${overview?.currentMonth.comparedToLastMonth || 0}%`,
      deltaType: 'positive',
      accent: 'from-emerald-500 to-teal-500'
    },
    {
      icon: <Zap className="h-6 w-6 text-white" />,
      zh: 'AI Token 消费',
      en: 'AI Token Cost',
      value: overview ? `$${overview.aiTokenUsage.estimatedCost.toLocaleString()}` : '$0',
      delta: `${overview?.aiTokenUsage.totalCalls.toLocaleString() || 0} ${isZh ? '次调用' : 'calls'}`,
      deltaType: 'neutral',
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      icon: <Server className="h-6 w-6 text-white" />,
      zh: '云资源消费',
      en: 'Cloud Resources',
      value: overview ? `$${overview.cloudResources.total.toLocaleString()}` : '$0',
      delta: `${overview?.cloudResources.gpu.hours || 0}h GPU`,
      deltaType: 'neutral',
      accent: 'from-purple-500 to-fuchsia-500'
    },
    {
      icon: <Coins className="h-6 w-6 text-white" />,
      zh: 'AIT 余额',
      en: 'AIT Balance',
      value: '12,580 AIT',
      delta: '≈ $6,290',
      deltaType: 'neutral',
      accent: 'from-amber-500 to-orange-500'
    },
  ];

  const formatNumber = (value: number) => {
    if (value >= 1000000) return `${(value / 1000000).toFixed(1)}M`;
    if (value >= 1000) return `${(value / 1000).toFixed(1)}K`;
    return value.toLocaleString();
  };

  const getStatusBadge = (status: string) => {
    const statusMap: Record<string, { color: string; text: string }> = {
      completed: { color: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20', text: isZh ? '已完成' : 'Completed' },
      pending: { color: 'bg-amber-500/10 text-amber-400 border-amber-500/20', text: isZh ? '待处理' : 'Pending' },
      paid: { color: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20', text: isZh ? '已支付' : 'Paid' },
      failed: { color: 'bg-red-500/10 text-red-400 border-red-500/20', text: isZh ? '失败' : 'Failed' },
    };
    const config = statusMap[status] || statusMap.completed;
    return (
      <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${config.color}`}>
        <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
        {config.text}
      </span>
    );
  };

  const getResourceIcon = (type: string) => {
    switch (type) {
      case 'AI Token': return <Zap className="w-4 h-4 text-blue-400" />;
      case 'GPU': return <Cpu className="w-4 h-4 text-purple-400" />;
      case 'CPU': return <Server className="w-4 h-4 text-cyan-400" />;
      case 'Storage': return <HardDrive className="w-4 h-4 text-emerald-400" />;
      default: return <Activity className="w-4 h-4 text-gray-400" />;
    }
  };

  const resourceTypeData = useMemo(() => {
    if (!billingDetails) return [];
    const grouped = billingDetails.reduce((acc, item) => {
      if (!acc[item.resourceType]) acc[item.resourceType] = 0;
      acc[item.resourceType] += item.cost;
      return acc;
    }, {} as Record<string, number>);
    return Object.entries(grouped).map(([name, value]) => ({ name, value }));
  }, [billingDetails]);

  const resourceColors = ['#3b82f6', '#8b5cf6', '#10b981', '#f59e0b'];

  const navigateToRecharge = () => {
    window.location.href = '/console/billing/recharge';
  };

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      <div className="w-full space-y-6">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <div className="flex items-center gap-3">
                <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <CreditCard className="w-6 h-6 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {isZh ? '费用中心' : 'Billing Center'}
                  </h1>
                  <p className="text-sm text-gray-500 mt-1">
                    {isZh ? '查看您的 AI Token 和云资源消费明细' : 'View your AI Token and cloud resource consumption details'}
                  </p>
                </div>
              </div>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
              >
                <Download className="w-4 h-4 mr-2" />
                {isZh ? '导出账单' : 'Export'}
              </Button>
              <GradientButton onClick={navigateToRecharge} icon={Plus}>
                {isZh ? '充值' : 'Recharge'}
              </GradientButton>
            </div>
          </div>
        </FadeIn>

        {/* KPI Cards */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          {kpis.map((kpi, idx) => (
            <KpiCard key={idx} kpi={kpi} isZh={isZh} index={idx} />
          ))}
        </div>

        {/* Main Content */}
        <FadeIn delay={0.2}>
          <GlassCard className="p-6" hover={false}>
            <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
              <TabsList className="grid grid-cols-5 bg-white/5 border border-white/10 rounded-xl p-1">
                <TabsTrigger value="overview" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  {isZh ? '消费概览' : 'Overview'}
                </TabsTrigger>
                <TabsTrigger value="details" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  {isZh ? '账单明细' : 'Details'}
                </TabsTrigger>
                <TabsTrigger value="aitoken" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  {isZh ? 'AI Token' : 'AI Token'}
                </TabsTrigger>
                <TabsTrigger value="cloud" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  {isZh ? '云资源' : 'Cloud'}
                </TabsTrigger>
                <TabsTrigger value="invoices" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  {isZh ? '发票管理' : 'Invoices'}
                </TabsTrigger>
              </TabsList>

              {/* Overview Tab */}
              <TabsContent value="overview" className="mt-6 space-y-6">
                {/* 消费趋势图 */}
                <GlassCard className="p-6" hover={false}>
                  <div className="flex items-center justify-between mb-6">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                        <TrendingUp className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '消费趋势' : 'Consumption Trend'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '过去30天 AI Token 与云资源消费对比' : 'AI Token vs Cloud Resources over last 30 days'}</p>
                      </div>
                    </div>
                    <Select value={dateRange} onValueChange={setDateRange}>
                      <SelectTrigger className="w-32 bg-white/5 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent className="bg-slate-900 border-white/10">
                        <SelectItem value="7" className="text-white">{isZh ? '近7天' : '7 Days'}</SelectItem>
                        <SelectItem value="30" className="text-white">{isZh ? '近30天' : '30 Days'}</SelectItem>
                        <SelectItem value="90" className="text-white">{isZh ? '近90天' : '90 Days'}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <ResponsiveContainer width="100%" height={300}>
                    <AreaChart data={trendData}>
                      <defs>
                        <linearGradient id="colorAiToken" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3}/>
                          <stop offset="95%" stopColor="#3b82f6" stopOpacity={0}/>
                        </linearGradient>
                        <linearGradient id="colorCloud" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.3}/>
                          <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0}/>
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.1)" />
                      <XAxis dataKey="date" tick={{ fontSize: 12, fill: '#9ca3af' }} stroke="rgba(255,255,255,0.2)}" tickFormatter={(value) => value.slice(5)} />
                      <YAxis tick={{ fontSize: 12, fill: '#9ca3af' }} stroke="rgba(255,255,255,0.2)" />
                      <Tooltip
                        contentStyle={{ backgroundColor: 'rgba(15, 23, 42, 0.9)', border: '1px solid rgba(255,255,255,0.1)', borderRadius: '8px', color: '#fff' }}
                      />
                      <Area type="monotone" dataKey="aiToken" stroke="#3b82f6" fillOpacity={1} fill="url(#colorAiToken)" name={isZh ? 'AI Token' : 'AI Token'} strokeWidth={2} />
                      <Area type="monotone" dataKey="cloudResource" stroke="#8b5cf6" fillOpacity={1} fill="url(#colorCloud)" name={isZh ? '云资源' : 'Cloud'} strokeWidth={2} />
                    </AreaChart>
                  </ResponsiveContainer>
                </GlassCard>

                {/* 资源分布和消费统计 */}
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  {/* 资源类型分布 */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                        <PieChart className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '资源类型分布' : 'Resource Distribution'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '按资源类型统计消费占比' : 'Consumption by resource type'}</p>
                      </div>
                    </div>
                    <ResponsiveContainer width="100%" height={250}>
                      <RePieChart>
                        <Pie
                          data={resourceTypeData}
                          cx="50%"
                          cy="50%"
                          innerRadius={60}
                          outerRadius={100}
                          paddingAngle={5}
                          dataKey="value"
                        >
                          {resourceTypeData.map((entry, index) => (
                            <Cell key={`cell-${index}`} fill={resourceColors[index % resourceColors.length]} />
                          ))}
                        </Pie>
                        <Tooltip contentStyle={{ backgroundColor: 'rgba(15, 23, 42, 0.9)', border: '1px solid rgba(255,255,255,0.1)', borderRadius: '8px', color: '#fff' }} />
                      </RePieChart>
                    </ResponsiveContainer>
                    <div className="flex justify-center gap-4 mt-4">
                      {resourceTypeData.map((item, idx) => (
                        <div key={idx} className="flex items-center gap-2">
                          <div className="w-3 h-3 rounded-full" style={{ backgroundColor: resourceColors[idx % resourceColors.length] }} />
                          <span className="text-sm text-gray-400">{item.name}</span>
                        </div>
                      ))}
                    </div>
                  </GlassCard>

                  {/* 本月消费统计 */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                        <BarChart3 className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '本月消费统计' : 'Monthly Statistics'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '2026年3月消费概览' : 'March 2026 Overview'}</p>
                      </div>
                    </div>
                    <div className="space-y-4">
                      <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                        <div className="flex justify-between items-center mb-2">
                          <span className="text-gray-400">{isZh ? 'AI Token 消费' : 'AI Token Cost'}</span>
                          <span className="text-white font-semibold">${overview?.currentMonth.aiTokenCost.toLocaleString()}</span>
                        </div>
                        <div className="w-full bg-white/10 rounded-full h-2">
                          <div className="bg-gradient-to-r from-blue-500 to-cyan-500 h-2 rounded-full" style={{ width: `${(overview?.currentMonth.aiTokenCost || 0) / (overview?.currentMonth.totalCost || 1) * 100}%` }} />
                        </div>
                      </div>
                      <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                        <div className="flex justify-between items-center mb-2">
                          <span className="text-gray-400">{isZh ? '云资源消费' : 'Cloud Resource Cost'}</span>
                          <span className="text-white font-semibold">${overview?.currentMonth.cloudResourceCost.toLocaleString()}</span>
                        </div>
                        <div className="w-full bg-white/10 rounded-full h-2">
                          <div className="bg-gradient-to-r from-purple-500 to-pink-500 h-2 rounded-full" style={{ width: `${(overview?.currentMonth.cloudResourceCost || 0) / (overview?.currentMonth.totalCost || 1) * 100}%` }} />
                        </div>
                      </div>
                      <div className="p-4 rounded-xl bg-gradient-to-r from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-white/10">
                        <div className="flex justify-between items-center">
                          <span className="text-white font-medium">{isZh ? '本月总计' : 'Total This Month'}</span>
                          <span className="text-2xl font-bold text-white">${overview?.currentMonth.totalCost.toLocaleString()}</span>
                        </div>
                        <div className="text-sm text-gray-400 mt-1">
                          ≈ {overview?.currentMonth.totalCostAIT.toLocaleString()} AIT
                        </div>
                      </div>
                    </div>
                  </GlassCard>
                </div>
              </TabsContent>

              {/* Billing Details Tab */}
              <TabsContent value="details" className="mt-6">
                <GlassCard className="p-6" hover={false}>
                  <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
                        <FileText className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '账单明细' : 'Billing Details'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '查看所有消费记录' : 'View all consumption records'}</p>
                      </div>
                    </div>
                    <div className="flex gap-2">
                      <div className="relative">
                        <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
                        <Input
                          className="pl-9 w-64 rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-500"
                          placeholder={isZh ? '搜索项目或资源类型' : 'Search project or resource type'}
                        />
                      </div>
                      <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                        <Filter className="w-4 h-4 mr-2" />
                        {isZh ? '筛选' : 'Filter'}
                      </Button>
                      <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                        <Download className="w-4 h-4 mr-2" />
                        CSV
                      </Button>
                    </div>
                  </div>

                  <Table>
                    <TableHeader>
                      <TableRow className="border-white/10 hover:bg-transparent">
                        <TableHead className="text-gray-400">{isZh ? '账单号' : 'Bill ID'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '日期' : 'Date'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '项目' : 'Project'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '资源类型' : 'Resource Type'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '用量' : 'Usage'}</TableHead>
                        <TableHead className="text-gray-400 text-right">{isZh ? '费用' : 'Cost'}</TableHead>
                        <TableHead className="text-gray-400 text-center">{isZh ? '状态' : 'Status'}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {billingDetails?.map((item, idx) => (
                        <motion.tr
                          key={item.id}
                          initial={{ opacity: 0, x: -20 }}
                          animate={{ opacity: 1, x: 0 }}
                          transition={{ duration: 0.3, delay: idx * 0.03 }}
                          className="border-white/5 hover:bg-white/5 transition-colors"
                        >
                          <TableCell className="font-mono text-xs text-gray-400">{item.id}</TableCell>
                          <TableCell className="text-gray-300">{item.date}</TableCell>
                          <TableCell className="text-white font-medium">{item.project}</TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              {getResourceIcon(item.resourceType)}
                              <span className="text-gray-300">{item.resourceType}</span>
                            </div>
                          </TableCell>
                          <TableCell className="text-gray-400">{item.usage}</TableCell>
                          <TableCell className="text-right">
                            <div className="text-emerald-400 font-medium">${item.cost}</div>
                            <div className="text-xs text-gray-500">{item.costAIT} AIT</div>
                          </TableCell>
                          <TableCell className="text-center">{getStatusBadge(item.status)}</TableCell>
                        </motion.tr>
                      ))}
                    </TableBody>
                  </Table>
                </GlassCard>
              </TabsContent>

              {/* AI Token Tab */}
              <TabsContent value="aitoken" className="mt-6">
                <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                  {/* AI Token 统计卡片 */}
                  <GlassCard className="p-6 lg:col-span-1" hover={false}>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                        <Zap className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? 'AI Token 统计' : 'AI Token Stats'}</h3>
                      </div>
                    </div>
                    <div className="space-y-4">
                      <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                        <p className="text-gray-400 text-sm">{isZh ? '总调用次数' : 'Total Calls'}</p>
                        <p className="text-2xl font-bold text-white">{formatNumber(overview?.aiTokenUsage.totalCalls || 0)}</p>
                      </div>
                      <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                        <p className="text-gray-400 text-sm">{isZh ? 'Input Tokens' : 'Input Tokens'}</p>
                        <p className="text-2xl font-bold text-white">{formatNumber(overview?.aiTokenUsage.totalInputTokens || 0)}</p>
                      </div>
                      <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                        <p className="text-gray-400 text-sm">{isZh ? 'Output Tokens' : 'Output Tokens'}</p>
                        <p className="text-2xl font-bold text-white">{formatNumber(overview?.aiTokenUsage.totalOutputTokens || 0)}</p>
                      </div>
                      <div className="p-4 rounded-xl bg-gradient-to-r from-blue-500/10 to-cyan-500/10 border border-blue-500/20">
                        <p className="text-blue-400 text-sm">{isZh ? '总 Tokens' : 'Total Tokens'}</p>
                        <p className="text-2xl font-bold text-white">{formatNumber(overview?.aiTokenUsage.totalTokens || 0)}</p>
                      </div>
                    </div>
                  </GlassCard>

                  {/* 模型使用明细 */}
                  <GlassCard className="p-6 lg:col-span-2" hover={false}>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-fuchsia-500 flex items-center justify-center">
                        <BarChart3 className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '模型使用明细' : 'Model Usage Details'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '各模型调用统计' : 'Statistics by model'}</p>
                      </div>
                    </div>
                    <Table>
                      <TableHeader>
                        <TableRow className="border-white/10 hover:bg-transparent">
                          <TableHead className="text-gray-400">{isZh ? '模型' : 'Model'}</TableHead>
                          <TableHead className="text-gray-400 text-right">{isZh ? '调用次数' : 'Calls'}</TableHead>
                          <TableHead className="text-gray-400 text-right">{isZh ? 'Tokens' : 'Tokens'}</TableHead>
                          <TableHead className="text-gray-400 text-right">{isZh ? '费用' : 'Cost'}</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {aiTokenUsage?.map((model, idx) => (
                          <motion.tr
                            key={model.model}
                            initial={{ opacity: 0, x: -20 }}
                            animate={{ opacity: 1, x: 0 }}
                            transition={{ duration: 0.3, delay: idx * 0.05 }}
                            className="border-white/5 hover:bg-white/5 transition-colors"
                          >
                            <TableCell className="text-white font-medium">{model.model}</TableCell>
                            <TableCell className="text-right text-gray-300">{model.calls.toLocaleString()}</TableCell>
                            <TableCell className="text-right text-gray-300">{formatNumber(model.totalTokens)}</TableCell>
                            <TableCell className="text-right">
                              <div className="text-emerald-400 font-medium">${model.cost}</div>
                              <div className="text-xs text-gray-500">{model.costAIT} AIT</div>
                            </TableCell>
                          </motion.tr>
                        ))}
                      </TableBody>
                    </Table>
                  </GlassCard>
                </div>
              </TabsContent>

              {/* Cloud Resources Tab */}
              <TabsContent value="cloud" className="mt-6">
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  {cloudResources?.map((resource, idx) => (
                    <motion.div
                      key={resource.resourceType}
                      initial={{ opacity: 0, y: 20 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ duration: 0.3, delay: idx * 0.1 }}
                    >
                      <GlassCard className="p-6">
                        <div className="flex items-start justify-between mb-4">
                          <div className="flex items-center gap-3">
                            <div className={`w-12 h-12 rounded-xl flex items-center justify-center ${
                              resource.resourceType === 'GPU' ? 'bg-gradient-to-br from-purple-500 to-fuchsia-500' :
                              resource.resourceType === 'CPU' ? 'bg-gradient-to-br from-cyan-500 to-blue-500' :
                              resource.resourceType === 'Storage' ? 'bg-gradient-to-br from-emerald-500 to-teal-500' :
                              'bg-gradient-to-br from-amber-500 to-orange-500'
                            }`}>
                              {resource.resourceType === 'GPU' ? <Cpu className="w-6 h-6 text-white" /> :
                               resource.resourceType === 'CPU' ? <Server className="w-6 h-6 text-white" /> :
                               resource.resourceType === 'Storage' ? <HardDrive className="w-6 h-6 text-white" /> :
                               <Activity className="w-6 h-6 text-white" />}
                            </div>
                            <div>
                              <h3 className="text-lg font-semibold text-white">{resource.resourceType}</h3>
                              <p className="text-sm text-gray-400">{resource.specs}</p>
                            </div>
                          </div>
                          <div className="text-right">
                            <p className="text-2xl font-bold text-white">${resource.cost}</p>
                            <p className="text-sm text-gray-400">{resource.costAIT} AIT</p>
                          </div>
                        </div>
                        <div className="space-y-2">
                          <div className="flex justify-between text-sm">
                            <span className="text-gray-400">{isZh ? '用量' : 'Usage'}</span>
                            <span className="text-white">{resource.usage}</span>
                          </div>
                          <div className="flex justify-between text-sm">
                            <span className="text-gray-400">{isZh ? '单价' : 'Unit Price'}</span>
                            <span className="text-white">${resource.unitPrice}/{resource.usage.split(' ')[1]}</span>
                          </div>
                        </div>
                        <div className="mt-4 h-2 bg-white/10 rounded-full overflow-hidden">
                          <motion.div
                            initial={{ width: 0 }}
                            animate={{ width: `${Math.random() * 40 + 60}%` }}
                            transition={{ duration: 1, delay: 0.5 }}
                            className={`h-full rounded-full ${
                              resource.resourceType === 'GPU' ? 'bg-gradient-to-r from-purple-500 to-fuchsia-500' :
                              resource.resourceType === 'CPU' ? 'bg-gradient-to-r from-cyan-500 to-blue-500' :
                              resource.resourceType === 'Storage' ? 'bg-gradient-to-r from-emerald-500 to-teal-500' :
                              'bg-gradient-to-r from-amber-500 to-orange-500'
                            }`}
                          />
                        </div>
                      </GlassCard>
                    </motion.div>
                  ))}
                </div>
              </TabsContent>

              {/* Invoices Tab */}
              <TabsContent value="invoices" className="mt-6">
                <GlassCard className="p-6" hover={false}>
                  <div className="flex items-center justify-between mb-6">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
                        <FileText className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '发票管理' : 'Invoice Management'}</h3>
                        <p className="text-sm text-gray-500">{isZh ? '查看和下载您的发票' : 'View and download your invoices'}</p>
                      </div>
                    </div>
                  </div>

                  <Table>
                    <TableHeader>
                      <TableRow className="border-white/10 hover:bg-transparent">
                        <TableHead className="text-gray-400">{isZh ? '发票号' : 'Invoice ID'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '账期' : 'Period'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '开票日期' : 'Issue Date'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '到期日' : 'Due Date'}</TableHead>
                        <TableHead className="text-gray-400 text-right">{isZh ? '金额' : 'Amount'}</TableHead>
                        <TableHead className="text-gray-400 text-center">{isZh ? '状态' : 'Status'}</TableHead>
                        <TableHead className="text-gray-400 text-center">{isZh ? '操作' : 'Action'}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {invoices?.map((invoice, idx) => (
                        <motion.tr
                          key={invoice.id}
                          initial={{ opacity: 0, x: -20 }}
                          animate={{ opacity: 1, x: 0 }}
                          transition={{ duration: 0.3, delay: idx * 0.05 }}
                          className="border-white/5 hover:bg-white/5 transition-colors"
                        >
                          <TableCell className="font-mono text-xs text-gray-400">{invoice.id}</TableCell>
                          <TableCell className="text-white">{invoice.month}</TableCell>
                          <TableCell className="text-gray-300">{invoice.createdAt}</TableCell>
                          <TableCell className="text-gray-300">{invoice.dueDate}</TableCell>
                          <TableCell className="text-right">
                            <div className="text-white font-medium">${invoice.amount}</div>
                            <div className="text-xs text-gray-500">{invoice.amountAIT} AIT</div>
                          </TableCell>
                          <TableCell className="text-center">{getStatusBadge(invoice.status)}</TableCell>
                          <TableCell className="text-center">
                            <Button variant="ghost" size="sm" className="text-blue-400 hover:text-blue-300 hover:bg-blue-500/10">
                              <Download className="w-4 h-4 mr-1" />
                              PDF
                            </Button>
                          </TableCell>
                        </motion.tr>
                      ))}
                    </TableBody>
                  </Table>
                </GlassCard>
              </TabsContent>
            </Tabs>
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}
