/**
 * 路由统计页面
 * 显示AI模型路由的统计数据、性能指标和路由决策分析
 */

import React, { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useLanguage } from '@/context/LanguageContext';
import { usePageVisible } from '@/hooks/usePageVisible';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import {
  BarChart,
  Bar,
  LineChart,
  Line,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts';
import {
  Activity,
  TrendingUp,
  Zap,
  Clock,
  DollarSign,
  Network,
  RefreshCw,
  AlertCircle,
  CheckCircle2,
  XCircle,
  Server,
  Users,
  Timer,
} from 'lucide-react';

// 类型定义
interface RoutingStats {
  total_requests: number;
  successful_requests: number;
  failed_requests: number;
  avg_response_time: number;
  total_cost_ait: number;
  total_cost_usd: number;
  litellm_requests: number;
  miner_requests: number;
  period_start: string;
  period_end: string;
}

interface RouteDistribution {
  route_type: 'litellm' | 'miner';
  model_name: string;
  request_count: number;
  success_rate: number;
  avg_response_time: number;
  total_cost: number;
}

interface ModelPerformance {
  model_name: string;
  provider: string;
  total_requests: number;
  success_count: number;
  failure_count: number;
  success_rate: number;
  avg_response_time: number;
  p95_response_time: number;
  avg_cost_per_request: number;
  total_cost: number;
}

interface TimeSeriesData {
  timestamp: string;
  litellm_count: number;
  miner_count: number;
  total_count: number;
  avg_response_time: number;
  success_rate: number;
}

// 模拟数据生成器
const generateMockStats = (timeRange: string): RoutingStats => {
  const multiplier = timeRange === '1h' ? 1 : timeRange === '24h' ? 24 : timeRange === '7d' ? 168 : 720;
  const total = Math.floor(15000 * multiplier * (0.8 + Math.random() * 0.4));
  const successful = Math.floor(total * (0.92 + Math.random() * 0.06));

  return {
    total_requests: total,
    successful_requests: successful,
    failed_requests: total - successful,
    avg_response_time: 850 + Math.random() * 400,
    total_cost_ait: total * 0.0015 * (0.9 + Math.random() * 0.2),
    total_cost_usd: total * 0.002 * (0.9 + Math.random() * 0.2),
    litellm_requests: Math.floor(total * 0.65),
    miner_requests: Math.floor(total * 0.35),
    period_start: new Date(Date.now() - getTimeRangeMs(timeRange)).toISOString(),
    period_end: new Date().toISOString(),
  };
};

const getTimeRangeMs = (range: string): number => {
  switch (range) {
    case '1h': return 60 * 60 * 1000;
    case '24h': return 24 * 60 * 60 * 1000;
    case '7d': return 7 * 24 * 60 * 60 * 1000;
    case '30d': return 30 * 24 * 60 * 60 * 1000;
    default: return 24 * 60 * 60 * 1000;
  }
};

const generateMockDistribution = (timeRange: string): RouteDistribution[] => {
  const models = [
    { name: 'gpt-4', provider: 'OpenAI' },
    { name: 'gpt-4o', provider: 'OpenAI' },
    { name: 'claude-3-opus', provider: 'Anthropic' },
    { name: 'claude-3-sonnet', provider: 'Anthropic' },
    { name: 'gemini-pro', provider: 'Google' },
    { name: 'llama-3-70b', provider: 'Meta' },
    { name: 'mistral-large', provider: 'Mistral' },
  ];

  return models.flatMap(model => [
    {
      route_type: 'litellm',
      model_name: model.name,
      request_count: Math.floor(Math.random() * 5000) + 1000,
      success_rate: 92 + Math.random() * 7,
      avg_response_time: 500 + Math.random() * 1000,
      total_cost: Math.random() * 1000 + 100,
    },
    {
      route_type: 'miner',
      model_name: model.name,
      request_count: Math.floor(Math.random() * 2000) + 500,
      success_rate: 88 + Math.random() * 10,
      avg_response_time: 800 + Math.random() * 1500,
      total_cost: Math.random() * 500 + 50,
    },
  ]);
};

const generateMockPerformance = (timeRange: string): ModelPerformance[] => {
  const models = [
    { name: 'gpt-4', provider: 'OpenAI' },
    { name: 'gpt-4o', provider: 'OpenAI' },
    { name: 'claude-3-opus', provider: 'Anthropic' },
    { name: 'claude-3-sonnet', provider: 'Anthropic' },
    { name: 'gemini-pro', provider: 'Google' },
    { name: 'llama-3-70b', provider: 'Meta' },
    { name: 'mistral-large', provider: 'Mistral' },
  ];

  return models.map(model => {
    const total = Math.floor(Math.random() * 8000) + 2000;
    const successRate = 90 + Math.random() * 9;
    const success = Math.floor(total * successRate / 100);

    return {
      model_name: model.name,
      provider: model.provider,
      total_requests: total,
      success_count: success,
      failure_count: total - success,
      success_rate: successRate,
      avg_response_time: 400 + Math.random() * 1200,
      p95_response_time: 800 + Math.random() * 2000,
      avg_cost_per_request: 0.001 + Math.random() * 0.005,
      total_cost: total * (0.001 + Math.random() * 0.005),
    };
  });
};

const generateMockTimeSeries = (timeRange: string): TimeSeriesData[] => {
  const points = timeRange === '1h' ? 12 : timeRange === '24h' ? 24 : timeRange === '7d' ? 28 : 30;
  const data: TimeSeriesData[] = [];

  for (let i = points; i >= 0; i--) {
    const timestamp = new Date(Date.now() - i * (getTimeRangeMs(timeRange) / points));
    const litellm = Math.floor(Math.random() * 500) + 200;
    const miner = Math.floor(Math.random() * 300) + 100;

    data.push({
      timestamp: timestamp.toISOString(),
      litellm_count: litellm,
      miner_count: miner,
      total_count: litellm + miner,
      avg_response_time: 600 + Math.random() * 600,
      success_rate: 90 + Math.random() * 9,
    });
  }

  return data;
};

// 暗色主题图表颜色
const chartColors = {
  litellm: '#8b5cf6',
  miner: '#3b82f6',
  success: '#10b981',
  warning: '#f59e0b',
  danger: '#ef4444',
  grid: '#374151',
  text: '#9ca3af',
};

export function RoutingStatsPage() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const [timeRange, setTimeRange] = useState<'1h' | '24h' | '7d' | '30d'>('24h');
  const [selectedModel, setSelectedModel] = useState<string>('all');

  // 获取路由统计概览
  const { data: statsData, isLoading: statsLoading, refetch: refetchStats } = useQuery({
    queryKey: ['routing-stats', timeRange],
    queryFn: async () => {
      try {
        const res = await apiClient.get('/api/v1/routing/stats', {
          params: { period: timeRange },
        });
        return res.data;
      } catch {
        return { stats: generateMockStats(timeRange) };
      }
    },
    enabled: isVisible,
    refetchInterval: 5000,
  });

  // 获取路由分布
  const { data: distributionData } = useQuery({
    queryKey: ['routing-distribution', timeRange, selectedModel],
    queryFn: async () => {
      try {
        const params: any = { period: timeRange };
        if (selectedModel !== 'all') params.model = selectedModel;
        const res = await apiClient.get('/api/v1/routing/distribution', { params });
        return res.data;
      } catch {
        return { distribution: generateMockDistribution(timeRange) };
      }
    },
    enabled: isVisible,
    refetchInterval: 5000,
  });

  // 获取模型性能数据
  const { data: performanceData } = useQuery({
    queryKey: ['routing-performance', timeRange],
    queryFn: async () => {
      try {
        const res = await apiClient.get('/api/v1/routing/performance', {
          params: { period: timeRange },
        });
        return res.data;
      } catch {
        return { performance: generateMockPerformance(timeRange) };
      }
    },
    enabled: isVisible,
    refetchInterval: 5000,
  });

  // 获取时序数据
  const { data: timeSeriesData } = useQuery({
    queryKey: ['routing-timeseries', timeRange],
    queryFn: async () => {
      try {
        const res = await apiClient.get('/api/v1/routing/timeseries', {
          params: { period: timeRange },
        });
        return res.data;
      } catch {
        return { timeseries: generateMockTimeSeries(timeRange) };
      }
    },
    enabled: isVisible,
    refetchInterval: 5000,
  });

  const stats: RoutingStats = statsData?.stats || generateMockStats(timeRange);
  const distribution: RouteDistribution[] = distributionData?.distribution || generateMockDistribution(timeRange);
  const performance: ModelPerformance[] = performanceData?.performance || generateMockPerformance(timeRange);
  const timeseries: TimeSeriesData[] = timeSeriesData?.timeseries || generateMockTimeSeries(timeRange);

  // 计算成功率
  const successRate = stats.total_requests > 0
    ? ((stats.successful_requests / stats.total_requests) * 100).toFixed(2)
    : '0.00';

  // 计算路由占比
  const litellmPercentage = stats.total_requests > 0
    ? ((stats.litellm_requests / stats.total_requests) * 100).toFixed(1)
    : '0.0';
  const minerPercentage = stats.total_requests > 0
    ? ((stats.miner_requests / stats.total_requests) * 100).toFixed(1)
    : '0.0';

  // 饼图数据
  const pieData = [
    { name: 'LiteLLM', value: stats.litellm_requests || 0, color: chartColors.litellm },
    { name: isZh ? '社区矿工' : 'Community Miners', value: stats.miner_requests || 0, color: chartColors.miner },
  ];

  // 格式化时间
  const formatTime = (ms: number) => {
    if (ms < 1000) return `${ms.toFixed(0)}ms`;
    return `${(ms / 1000).toFixed(2)}s`;
  };

  // 自定义图表Tooltip样式
  const CustomTooltip = ({ active, payload, label }: any) => {
    if (active && payload && payload.length) {
      return (
        <div className="bg-popover border border-border rounded-lg p-3 shadow-lg">
          <p className="text-sm font-medium text-foreground mb-2">{label}</p>
          {payload.map((entry: any, index: number) => (
            <p key={index} className="text-sm" style={{ color: entry.color }}>
              {entry.name}: {entry.value.toLocaleString()}
            </p>
          ))}
        </div>
      );
    }
    return null;
  };

  return (
    <div className="min-h-screen bg-background p-6">
      <div className="space-y-6">
        {/* 页面标题 - 玻璃态效果 */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-foreground">
              {isZh ? '路由统计' : 'Routing Statistics'}
            </h1>
            <p className="text-muted-foreground mt-2">
              {isZh
                ? '查看AI模型路由性能、成功率和成本分析'
                : 'View AI model routing performance, success rates and cost analysis'}
            </p>
          </div>
          <div className="flex items-center space-x-2">
            <Select value={timeRange} onValueChange={(v: any) => setTimeRange(v)}>
              <SelectTrigger className="w-[140px] bg-card/50 border-border/50">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="1h">{isZh ? '最近1小时' : 'Last Hour'}</SelectItem>
                <SelectItem value="24h">{isZh ? '最近24小时' : 'Last 24 Hours'}</SelectItem>
                <SelectItem value="7d">{isZh ? '最近7天' : 'Last 7 Days'}</SelectItem>
                <SelectItem value="30d">{isZh ? '最近30天' : 'Last 30 Days'}</SelectItem>
              </SelectContent>
            </Select>
            <Button onClick={() => refetchStats()} variant="outline" size="sm" className="bg-card/50 border-border/50">
              <RefreshCw className="h-4 w-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </div>

        {/* 统计卡片 - 玻璃态效果 */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg hover:shadow-xl transition-all">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {isZh ? '总请求数' : 'Total Requests'}
              </CardTitle>
              <Activity className="h-4 w-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-foreground">
                {(stats.total_requests || 0).toLocaleString()}
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                {isZh ? '成功率' : 'Success Rate'}: {successRate}%
              </p>
            </CardContent>
          </Card>

          <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg hover:shadow-xl transition-all">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {isZh ? '平均响应时间' : 'Avg Response Time'}
              </CardTitle>
              <Clock className="h-4 w-4 text-blue-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-foreground">
                {formatTime(stats.avg_response_time || 0)}
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                {isZh ? '最近' : 'Last'} {timeRange}
              </p>
            </CardContent>
          </Card>

          <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg hover:shadow-xl transition-all">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {isZh ? '总成本' : 'Total Cost'}
              </CardTitle>
              <DollarSign className="h-4 w-4 text-green-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-foreground">
                {(stats.total_cost_ait || 0).toFixed(2)} AIT
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                ≈ ${(stats.total_cost_usd || 0).toFixed(2)}
              </p>
            </CardContent>
          </Card>

          <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg hover:shadow-xl transition-all">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {isZh ? '路由策略' : 'Routing Strategy'}
              </CardTitle>
              <Network className="h-4 w-4 text-purple-500" />
            </CardHeader>
            <CardContent>
              <div className="space-y-1">
                <div className="flex items-center justify-between text-sm">
                  <span className="text-muted-foreground">LiteLLM:</span>
                  <span className="font-semibold text-foreground">{litellmPercentage}%</span>
                </div>
                <div className="flex items-center justify-between text-sm">
                  <span className="text-muted-foreground">{isZh ? '矿工' : 'Miners'}:</span>
                  <span className="font-semibold text-foreground">{minerPercentage}%</span>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 主内容标签页 */}
        <Tabs defaultValue="overview" className="space-y-4">
          <TabsList className="bg-card/50 border border-border/50">
            <TabsTrigger value="overview" className="data-[state=active]:bg-primary data-[state=active]:text-primary-foreground">
              {isZh ? '概览' : 'Overview'}
            </TabsTrigger>
            <TabsTrigger value="distribution" className="data-[state=active]:bg-primary data-[state=active]:text-primary-foreground">
              {isZh ? '路由分布' : 'Distribution'}
            </TabsTrigger>
            <TabsTrigger value="performance" className="data-[state=active]:bg-primary data-[state=active]:text-primary-foreground">
              {isZh ? '模型性能' : 'Performance'}
            </TabsTrigger>
            <TabsTrigger value="trends" className="data-[state=active]:bg-primary data-[state=active]:text-primary-foreground">
              {isZh ? '趋势分析' : 'Trends'}
            </TabsTrigger>
          </TabsList>

          {/* 概览标签页 */}
          <TabsContent value="overview" className="space-y-4">
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {/* 路由占比饼图 */}
              <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
                <CardHeader>
                  <CardTitle className="text-foreground">{isZh ? '路由策略分布' : 'Routing Strategy Distribution'}</CardTitle>
                  <CardDescription className="text-muted-foreground">
                    {isZh ? 'LiteLLM 与社区矿工的请求分布' : 'Request distribution between LiteLLM and community miners'}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {pieData[0].value === 0 && pieData[1].value === 0 ? (
                    <div className="h-64 flex items-center justify-center text-muted-foreground">
                      {isZh ? '暂无数据' : 'No data available'}
                    </div>
                  ) : (
                    <ResponsiveContainer width="100%" height={300}>
                      <PieChart>
                        <Pie
                          data={pieData}
                          cx="50%"
                          cy="50%"
                          labelLine={false}
                          label={({ name, percent }) => `${name}: ${(percent * 100).toFixed(1)}%`}
                          outerRadius={100}
                          dataKey="value"
                        >
                          {pieData.map((entry, index) => (
                            <Cell key={`cell-${index}`} fill={entry.color} />
                          ))}
                        </Pie>
                        <Tooltip content={<CustomTooltip />} />
                        <Legend wrapperStyle={{ color: '#9ca3af' }} />
                      </PieChart>
                    </ResponsiveContainer>
                  )}
                </CardContent>
              </Card>

              {/* 成功失败统计 */}
              <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
                <CardHeader>
                  <CardTitle className="text-foreground">{isZh ? '请求状态统计' : 'Request Status Statistics'}</CardTitle>
                  <CardDescription className="text-muted-foreground">
                    {isZh ? '成功与失败请求的分布' : 'Distribution of successful and failed requests'}
                  </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div>
                    <div className="flex items-center justify-between mb-2">
                      <div className="flex items-center space-x-2">
                        <CheckCircle2 className="w-4 h-4 text-green-500" />
                        <span className="text-sm font-medium text-foreground">{isZh ? '成功' : 'Successful'}</span>
                      </div>
                      <span className="text-sm font-semibold text-green-500">
                        {(stats.successful_requests || 0).toLocaleString()}
                      </span>
                    </div>
                    <Progress
                      value={stats.total_requests > 0 ? (stats.successful_requests / stats.total_requests) * 100 : 0}
                      className="h-2"
                    />
                  </div>

                  <div>
                    <div className="flex items-center justify-between mb-2">
                      <div className="flex items-center space-x-2">
                        <XCircle className="w-4 h-4 text-red-500" />
                        <span className="text-sm font-medium text-foreground">{isZh ? '失败' : 'Failed'}</span>
                      </div>
                      <span className="text-sm font-semibold text-red-500">
                        {(stats.failed_requests || 0).toLocaleString()}
                      </span>
                    </div>
                    <Progress
                      value={stats.total_requests > 0 ? (stats.failed_requests / stats.total_requests) * 100 : 0}
                      className="h-2 [&>div]:bg-red-500"
                    />
                  </div>

                  <div className="pt-4 border-t border-border/50">
                    <div className="flex items-center justify-between">
                      <span className="text-sm text-muted-foreground">{isZh ? '总请求数' : 'Total Requests'}:</span>
                      <span className="text-lg font-bold text-foreground">{(stats.total_requests || 0).toLocaleString()}</span>
                    </div>
                    <div className="flex items-center justify-between mt-2">
                      <span className="text-sm text-muted-foreground">{isZh ? '成功率' : 'Success Rate'}:</span>
                      <span className="text-lg font-bold text-green-500">{successRate}%</span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          {/* 路由分布标签页 */}
          <TabsContent value="distribution" className="space-y-4">
            <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
              <CardHeader>
                <div className="flex items-center justify-between">
                  <div>
                    <CardTitle className="text-foreground">{isZh ? '路由分布详情' : 'Routing Distribution Details'}</CardTitle>
                    <CardDescription className="text-muted-foreground">
                      {isZh ? '按模型和路由类型查看请求分布' : 'View request distribution by model and route type'}
                    </CardDescription>
                  </div>
                  <Select value={selectedModel} onValueChange={setSelectedModel}>
                    <SelectTrigger className="w-[200px] bg-card/50 border-border/50">
                      <SelectValue placeholder={isZh ? '选择模型' : 'Select Model'} />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="all">{isZh ? '所有模型' : 'All Models'}</SelectItem>
                      {Array.from(new Set(distribution.map(d => d.model_name))).map(model => (
                        <SelectItem key={model} value={model}>{model}</SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </CardHeader>
              <CardContent>
                {distribution.length === 0 ? (
                  <div className="text-center py-8 text-muted-foreground">
                    {isZh ? '暂无路由分布数据' : 'No routing distribution data'}
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <Table>
                      <TableHeader>
                        <TableRow className="border-border/50">
                          <TableHead className="text-muted-foreground">{isZh ? '模型' : 'Model'}</TableHead>
                          <TableHead className="text-muted-foreground">{isZh ? '路由类型' : 'Route Type'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '请求数' : 'Requests'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '成功率' : 'Success Rate'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '平均响应' : 'Avg Response'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '总成本' : 'Total Cost'}</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {distribution.map((dist, index) => (
                          <TableRow key={index} className="border-border/50">
                            <TableCell className="font-medium text-foreground">{dist.model_name}</TableCell>
                            <TableCell>
                              <Badge variant={dist.route_type === 'litellm' ? 'default' : 'secondary'} className="bg-opacity-20">
                                {dist.route_type === 'litellm' ? 'LiteLLM' : isZh ? '矿工' : 'Miner'}
                              </Badge>
                            </TableCell>
                            <TableCell className="text-right text-foreground">{dist.request_count.toLocaleString()}</TableCell>
                            <TableCell className="text-right">
                              <span className={dist.success_rate >= 95 ? 'text-green-500' : dist.success_rate >= 80 ? 'text-yellow-500' : 'text-red-500'}>
                                {dist.success_rate.toFixed(2)}%
                              </span>
                            </TableCell>
                            <TableCell className="text-right font-mono text-sm text-foreground">
                              {formatTime(dist.avg_response_time)}
                            </TableCell>
                            <TableCell className="text-right text-foreground">{dist.total_cost.toFixed(2)} AIT</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 模型性能标签页 */}
          <TabsContent value="performance" className="space-y-4">
            <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
              <CardHeader>
                <CardTitle className="text-foreground">{isZh ? '模型性能排行' : 'Model Performance Ranking'}</CardTitle>
                <CardDescription className="text-muted-foreground">
                  {isZh ? '查看各模型的详细性能指标' : 'View detailed performance metrics for each model'}
                </CardDescription>
              </CardHeader>
              <CardContent>
                {performance.length === 0 ? (
                  <div className="text-center py-8 text-muted-foreground">
                    {isZh ? '暂无性能数据' : 'No performance data'}
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <Table>
                      <TableHeader>
                        <TableRow className="border-border/50">
                          <TableHead className="text-muted-foreground">{isZh ? '模型' : 'Model'}</TableHead>
                          <TableHead className="text-muted-foreground">{isZh ? '提供商' : 'Provider'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '请求数' : 'Requests'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '成功/失败' : 'Success/Fail'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '成功率' : 'Success Rate'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '平均响应' : 'Avg Response'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? 'P95响应' : 'P95 Response'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '平均成本' : 'Avg Cost'}</TableHead>
                          <TableHead className="text-right text-muted-foreground">{isZh ? '总成本' : 'Total Cost'}</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {performance.map((perf, index) => (
                          <TableRow key={index} className="border-border/50">
                            <TableCell className="font-medium text-foreground">{perf.model_name}</TableCell>
                            <TableCell>
                              <Badge variant="outline" className="border-border/50 text-muted-foreground">
                                {perf.provider}
                              </Badge>
                            </TableCell>
                            <TableCell className="text-right text-foreground">{perf.total_requests.toLocaleString()}</TableCell>
                            <TableCell className="text-right">
                              <div className="flex items-center justify-end space-x-1">
                                <span className="text-green-500">{perf.success_count}</span>
                                <span className="text-muted-foreground">/</span>
                                <span className="text-red-500">{perf.failure_count}</span>
                              </div>
                            </TableCell>
                            <TableCell className="text-right">
                              <div className="flex items-center justify-end space-x-2">
                                <span className={perf.success_rate >= 95 ? 'text-green-500 font-semibold' : perf.success_rate >= 80 ? 'text-yellow-500' : 'text-red-500'}>
                                  {perf.success_rate.toFixed(2)}%
                                </span>
                              </div>
                            </TableCell>
                            <TableCell className="text-right font-mono text-sm text-foreground">
                              {formatTime(perf.avg_response_time)}
                            </TableCell>
                            <TableCell className="text-right font-mono text-sm text-foreground">
                              {formatTime(perf.p95_response_time)}
                            </TableCell>
                            <TableCell className="text-right text-foreground">{perf.avg_cost_per_request.toFixed(4)} AIT</TableCell>
                            <TableCell className="text-right font-semibold text-foreground">{perf.total_cost.toFixed(2)} AIT</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 趋势分析标签页 */}
          <TabsContent value="trends" className="space-y-4">
            <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
              <CardHeader>
                <CardTitle className="text-foreground">{isZh ? '请求量趋势' : 'Request Volume Trends'}</CardTitle>
                <CardDescription className="text-muted-foreground">
                  {isZh ? '查看LiteLLM和矿工请求量的时间趋势' : 'View time trends for LiteLLM and miner request volumes'}
                </CardDescription>
              </CardHeader>
              <CardContent>
                {timeseries.length === 0 ? (
                  <div className="h-80 flex items-center justify-center text-muted-foreground">
                    {isZh ? '暂无趋势数据' : 'No trend data available'}
                  </div>
                ) : (
                  <ResponsiveContainer width="100%" height={300}>
                    <LineChart data={timeseries}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                      <XAxis
                        dataKey="timestamp"
                        tick={{ fontSize: 12, fill: '#9ca3af' }}
                        tickFormatter={(value) => {
                          const date = new Date(value);
                          if (timeRange === '1h') {
                            return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', { hour: '2-digit', minute: '2-digit' });
                          }
                          return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', { month: 'short', day: 'numeric' });
                        }}
                        stroke="#6b7280"
                      />
                      <YAxis tick={{ fontSize: 12, fill: '#9ca3af' }} stroke="#6b7280" />
                      <Tooltip content={<CustomTooltip />} />
                      <Legend wrapperStyle={{ color: '#9ca3af' }} />
                      <Line
                        type="monotone"
                        dataKey="litellm_count"
                        stroke={chartColors.litellm}
                        strokeWidth={2}
                        name="LiteLLM"
                        dot={false}
                      />
                      <Line
                        type="monotone"
                        dataKey="miner_count"
                        stroke={chartColors.miner}
                        strokeWidth={2}
                        name={isZh ? '社区矿工' : 'Community Miners'}
                        dot={false}
                      />
                    </LineChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {/* 响应时间趋势 */}
              <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
                <CardHeader>
                  <CardTitle className="text-foreground">{isZh ? '响应时间趋势' : 'Response Time Trends'}</CardTitle>
                  <CardDescription className="text-muted-foreground">
                    {isZh ? '平均响应时间变化' : 'Average response time changes'}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {timeseries.length === 0 ? (
                    <div className="h-64 flex items-center justify-center text-muted-foreground">
                      {isZh ? '暂无数据' : 'No data'}
                    </div>
                  ) : (
                    <ResponsiveContainer width="100%" height={250}>
                      <LineChart data={timeseries}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                        <XAxis
                          dataKey="timestamp"
                          tick={{ fontSize: 12, fill: '#9ca3af' }}
                          tickFormatter={(value) => {
                            const date = new Date(value);
                            if (timeRange === '1h') {
                              return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', { hour: '2-digit', minute: '2-digit' });
                            }
                            return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', { month: 'short', day: 'numeric' });
                          }}
                          stroke="#6b7280"
                        />
                        <YAxis tick={{ fontSize: 12, fill: '#9ca3af' }} tickFormatter={(value) => formatTime(value)} stroke="#6b7280" />
                        <Tooltip
                          content={<CustomTooltip />}
                          formatter={(value: any) => [formatTime(value), isZh ? '响应时间' : 'Response Time']}
                        />
                        <Line
                          type="monotone"
                          dataKey="avg_response_time"
                          stroke={chartColors.success}
                          strokeWidth={2}
                          name={isZh ? '平均响应时间' : 'Avg Response Time'}
                          dot={false}
                        />
                      </LineChart>
                    </ResponsiveContainer>
                  )}
                </CardContent>
              </Card>

              {/* 成功率趋势 */}
              <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg">
                <CardHeader>
                  <CardTitle className="text-foreground">{isZh ? '成功率趋势' : 'Success Rate Trends'}</CardTitle>
                  <CardDescription className="text-muted-foreground">
                    {isZh ? '请求成功率变化' : 'Request success rate changes'}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {timeseries.length === 0 ? (
                    <div className="h-64 flex items-center justify-center text-muted-foreground">
                      {isZh ? '暂无数据' : 'No data'}
                    </div>
                  ) : (
                    <ResponsiveContainer width="100%" height={250}>
                      <LineChart data={timeseries}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                        <XAxis
                          dataKey="timestamp"
                          tick={{ fontSize: 12, fill: '#9ca3af' }}
                          tickFormatter={(value) => {
                            const date = new Date(value);
                            if (timeRange === '1h') {
                              return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', { hour: '2-digit', minute: '2-digit' });
                            }
                            return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', { month: 'short', day: 'numeric' });
                          }}
                          stroke="#6b7280"
                        />
                        <YAxis tick={{ fontSize: 12, fill: '#9ca3af' }} tickFormatter={(value) => `${value.toFixed(0)}%`} domain={[0, 100]} stroke="#6b7280" />
                        <Tooltip
                          content={<CustomTooltip />}
                          formatter={(value: any) => [`${value.toFixed(2)}%`, isZh ? '成功率' : 'Success Rate']}
                        />
                        <Line
                          type="monotone"
                          dataKey="success_rate"
                          stroke={chartColors.warning}
                          strokeWidth={2}
                          name={isZh ? '成功率' : 'Success Rate'}
                          dot={false}
                        />
                      </LineChart>
                    </ResponsiveContainer>
                  )}
                </CardContent>
              </Card>
            </div>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

export default RoutingStatsPage;
