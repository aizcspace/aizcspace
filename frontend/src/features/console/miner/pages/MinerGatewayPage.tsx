import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { useQuery } from '@tanstack/react-query';
import {
  Activity,
  TrendingUp,
  TrendingDown,
  Clock,
  Cpu,
  Zap,
  Server,
  AlertCircle,
  CheckCircle,
  XCircle,
  RefreshCw,
  ArrowUpRight,
  ArrowDownRight,
  Loader2,
  Globe,
  BarChart3,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  AreaChart,
  Area,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
} from 'recharts';
import { useToast } from '@/hooks/use-toast';
import {
  fetchGatewayUsage,
  fetchGatewayModels,
  type GatewayUsage,
  type GatewayModel,
} from '../api/minerV2Api';
import { MinerLayout } from '../components/MinerLayout';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 状态样式映射
const statusStyles: Record<string, { bg: string; text: string; label: string; icon: React.ReactNode }> = {
  available: {
    bg: 'bg-emerald-500/20',
    text: 'text-emerald-400',
    label: '可用',
    icon: <CheckCircle className="w-3 h-3" />,
  },
  unavailable: {
    bg: 'bg-red-500/20',
    text: 'text-red-400',
    label: '不可用',
    icon: <XCircle className="w-3 h-3" />,
  },
  deprecated: {
    bg: 'bg-gray-500/20',
    text: 'text-gray-400',
    label: '已弃用',
    icon: <AlertCircle className="w-3 h-3" />,
  },
};

// 颜色配置
const COLORS = ['#a855f7', '#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'];

export default function MinerGatewayPage() {
  const { toast } = useToast();
  const [timeRange, setTimeRange] = useState('7');
  const [selectedTab, setSelectedTab] = useState('overview');

  // 查询网关使用量
  const { data: usage, isLoading: usageLoading, refetch: refetchUsage } = useQuery({
    queryKey: ['miner-gateway-usage', timeRange],
    queryFn: () => fetchGatewayUsage(parseInt(timeRange)),
  });

  // 查询网关模型
  const { data: models = [], isLoading: modelsLoading, refetch: refetchModels } = useQuery({
    queryKey: ['miner-gateway-models'],
    queryFn: fetchGatewayModels,
  });

  const handleRefresh = () => {
    refetchUsage();
    refetchModels();
    toast({ title: '刷新成功' });
  };

  // 生成模拟图表数据（实际应从API获取）
  const generateChartData = () => {
    const data = [];
    const days = parseInt(timeRange);
    for (let i = days - 1; i >= 0; i--) {
      const date = new Date();
      date.setDate(date.getDate() - i);
      data.push({
        date: date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' }),
        requests: Math.floor(Math.random() * 10000) + 5000,
        tokens: Math.floor(Math.random() * 1000000) + 500000,
        latency: Math.floor(Math.random() * 200) + 100,
      });
    }
    return data;
  };

  const chartData = generateChartData();

  // 按模型统计
  const modelStats = models.slice(0, 6).map((model, index) => ({
    name: model.model_name.split('/').pop() || model.model_name,
    calls: model.total_calls,
    color: COLORS[index % COLORS.length],
  }));

  // 格式化数字
  const formatNumber = (num: number) => {
    if (num >= 1000000) return (num / 1000000).toFixed(1) + 'M';
    if (num >= 1000) return (num / 1000).toFixed(1) + 'K';
    return num.toString();
  };

  return (
    <MinerLayout>
    <div className="w-full space-y-6 p-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-emerald-500 via-teal-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
                <Globe className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  网关统计
                </h1>
                <p className="text-gray-400">
                  查看 AI 网关的使用量和模型性能
                </p>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <Select value={timeRange} onValueChange={setTimeRange}>
                <SelectTrigger className="w-32 bg-slate-800 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="7">近7天</SelectItem>
                  <SelectItem value="30">近30天</SelectItem>
                  <SelectItem value="90">近3个月</SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline" onClick={handleRefresh}>
                <RefreshCw className="w-4 h-4 mr-2" />
                刷新
              </Button>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">总请求数</p>
              <p className="text-2xl font-bold text-white">
                {usageLoading ? '-' : formatNumber(usage?.total_requests || 0)}
              </p>
              <div className="flex items-center gap-1 mt-1">
                <ArrowUpRight className="w-3 h-3 text-emerald-400" />
                <span className="text-xs text-emerald-400">+12.5%</span>
              </div>
            </div>
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center">
              <Activity className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">总Token数</p>
              <p className="text-2xl font-bold text-purple-400">
                {usageLoading ? '-' : formatNumber(usage?.total_tokens || 0)}
              </p>
              <div className="flex items-center gap-1 mt-1">
                <ArrowUpRight className="w-3 h-3 text-emerald-400" />
                <span className="text-xs text-emerald-400">+8.3%</span>
              </div>
            </div>
            <div className="w-10 h-10 rounded-xl bg-purple-500/20 flex items-center justify-center">
              <Zap className="w-5 h-5 text-purple-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">平均延迟</p>
              <p className="text-2xl font-bold text-emerald-400">
                {usageLoading ? '-' : Math.round(usage?.avg_latency_ms || 0)}ms
              </p>
              <div className="flex items-center gap-1 mt-1">
                <ArrowDownRight className="w-3 h-3 text-emerald-400" />
                <span className="text-xs text-emerald-400">-5.2%</span>
              </div>
            </div>
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center">
              <Clock className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">成功率</p>
              <p className="text-2xl font-bold text-blue-400">
                {usageLoading ? '-' : ((usage?.success_rate || 0) * 100).toFixed(1)}%
              </p>
              <div className="flex items-center gap-1 mt-1">
                <ArrowUpRight className="w-3 h-3 text-emerald-400" />
                <span className="text-xs text-emerald-400">+0.5%</span>
              </div>
            </div>
            <div className="w-10 h-10 rounded-xl bg-cyan-500/20 flex items-center justify-center">
              <CheckCircle className="w-5 h-5 text-cyan-400" />
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 图表区域 */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* 请求趋势 */}
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div>
              <h3 className="text-lg font-semibold text-white">请求趋势</h3>
              <p className="text-sm text-gray-500">API 调用次数统计</p>
            </div>
            <Badge variant="outline" className="text-emerald-400 border-emerald-400/50">
              <TrendingUp className="w-3 h-3 mr-1" />
              上升
            </Badge>
          </div>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={chartData}>
                <defs>
                  <linearGradient id="colorRequests" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="date" stroke="#64748b" />
                <YAxis stroke="#64748b" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#1e293b',
                    border: '1px solid rgba(255,255,255,0.1)',
                    borderRadius: '8px',
                  }}
                />
                <Line
                  type="monotone"
                  dataKey="requests"
                  stroke="#3b82f6"
                  strokeWidth={2}
                  dot={false}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </GlassCard>

        {/* Token消耗 */}
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div>
              <h3 className="text-lg font-semibold text-white">Token 消耗</h3>
              <p className="text-sm text-gray-500">输入输出 Token 统计</p>
            </div>
            <Badge variant="outline" className="text-purple-400 border-purple-400/50">
              <Zap className="w-3 h-3 mr-1" />
              实时
            </Badge>
          </div>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={chartData}>
                <defs>
                  <linearGradient id="colorTokens" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#a855f7" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#a855f7" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="date" stroke="#64748b" />
                <YAxis stroke="#64748b" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#1e293b',
                    border: '1px solid rgba(255,255,255,0.1)',
                    borderRadius: '8px',
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="tokens"
                  stroke="#a855f7"
                  fill="url(#colorTokens)"
                  strokeWidth={2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </GlassCard>
      </div>

      {/* 模型统计 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h3 className="text-lg font-semibold text-white">模型统计</h3>
            <p className="text-sm text-gray-500">各模型使用情况</p>
          </div>
          <Badge variant="outline" className="text-blue-400 border-blue-400/50">
            {models.length} 个模型
          </Badge>
        </div>

        {modelsLoading ? (
          <div className="flex items-center justify-center h-48">
            <Loader2 className="w-8 h-8 animate-spin text-emerald-500" />
          </div>
        ) : (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* 模型调用排行 */}
            <div>
              <h4 className="text-sm text-gray-400 mb-3">调用量排行</h4>
              <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={modelStats} layout="vertical">
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" horizontal={false} />
                    <XAxis type="number" stroke="#64748b" />
                    <YAxis dataKey="name" type="category" stroke="#64748b" width={100} />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: '#1e293b',
                        border: '1px solid rgba(255,255,255,0.1)',
                        borderRadius: '8px',
                      }}
                    />
                    <Bar dataKey="calls" radius={[0, 4, 4, 0]}>
                      {modelStats.map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={entry.color} />
                      ))}
                    </Bar>
                  </BarChart>
                </ResponsiveContainer>
              </div>
            </div>

            {/* 模型饼图 */}
            <div>
              <h4 className="text-sm text-gray-400 mb-3">调用分布</h4>
              <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={modelStats}
                      cx="50%"
                      cy="50%"
                      innerRadius={60}
                      outerRadius={80}
                      paddingAngle={5}
                      dataKey="calls"
                    >
                      {modelStats.map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={entry.color} />
                      ))}
                    </Pie>
                    <Tooltip
                      contentStyle={{
                        backgroundColor: '#1e293b',
                        border: '1px solid rgba(255,255,255,0.1)',
                        borderRadius: '8px',
                      }}
                    />
                  </PieChart>
                </ResponsiveContainer>
              </div>
            </div>
          </div>
        )}
      </GlassCard>

      {/* 模型列表 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h3 className="text-lg font-semibold text-white">可用模型</h3>
            <p className="text-sm text-gray-500">网关支持的所有 AI 模型</p>
          </div>
        </div>

        {modelsLoading ? (
          <div className="flex items-center justify-center h-48">
            <Loader2 className="w-8 h-8 animate-spin text-emerald-500" />
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-white/10">
                  <th className="text-left py-3 px-4 text-gray-400 font-normal">模型</th>
                  <th className="text-left py-3 px-4 text-gray-400 font-normal">提供商</th>
                  <th className="text-left py-3 px-4 text-gray-400 font-normal">状态</th>
                  <th className="text-left py-3 px-4 text-gray-400 font-normal">能力</th>
                  <th className="text-right py-3 px-4 text-gray-400 font-normal">定价</th>
                  <th className="text-right py-3 px-4 text-gray-400 font-normal">调用量</th>
                  <th className="text-right py-3 px-4 text-gray-400 font-normal">成功率</th>
                </tr>
              </thead>
              <tbody className="text-sm">
                {models.map((model) => {
                  const statusStyle = statusStyles[model.status];
                  return (
                    <tr key={model.model_id} className="border-b border-white/5">
                      <td className="py-3 px-4">
                        <div>
                          <p className="text-white font-medium">{model.model_name}</p>
                          <p className="text-xs text-gray-500">{model.model_id}</p>
                        </div>
                      </td>
                      <td className="py-3 px-4">
                        <Badge variant="outline" className="capitalize">
                          {model.provider}
                        </Badge>
                      </td>
                      <td className="py-3 px-4">
                        <span className={`inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                          {statusStyle.icon}
                          {statusStyle.label}
                        </span>
                      </td>
                      <td className="py-3 px-4">
                        <div className="flex flex-wrap gap-1">
                          {model.capabilities.slice(0, 3).map((cap) => (
                            <Badge key={cap} variant="outline" className="text-xs">
                              {cap}
                            </Badge>
                          ))}
                          {model.capabilities.length > 3 && (
                            <Badge variant="outline" className="text-xs">
                              +{model.capabilities.length - 3}
                            </Badge>
                          )}
                        </div>
                      </td>
                      <td className="py-3 px-4 text-right">
                        <div className="text-gray-300">
                          <p>${model.pricing.input_price}/1K in</p>
                          <p>${model.pricing.output_price}/1K out</p>
                        </div>
                      </td>
                      <td className="py-3 px-4 text-right text-white">
                        {model.total_calls.toLocaleString()}
                      </td>
                      <td className="py-3 px-4 text-right">
                        <span className={`${model.success_rate > 0.95 ? 'text-emerald-400' : model.success_rate > 0.9 ? 'text-yellow-400' : 'text-red-400'}`}>
                          {(model.success_rate * 100).toFixed(1)}%
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </GlassCard>
    </div>
    </MinerLayout>
  );
}
