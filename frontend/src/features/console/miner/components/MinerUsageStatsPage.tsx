import { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { PageLoading } from '@/components/ui/FeedbackComponents';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { RefreshCw, TrendingUp, TrendingDown, Activity, DollarSign, AlertCircle } from 'lucide-react';
import { getUsageStats, type UsageStats } from '../api/cliproxyApiClient';
import { useInterval } from '@/hooks/useInterval';

interface UsageData {
  date: string;
  requests: number;
  tokens: number;
  cost: number;
}

export default function MinerUsageStatsPage() {

  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [usageData, setUsageData] = useState<UsageData[]>([]);
  const [timeRange, setTimeRange] = useState<'7d' | '30d' | '90d'>('7d');
  const [autoRefresh, setAutoRefresh] = useState(false);

  // 加载使用统计数据
  const loadUsageStats = async () => {
    try {
      setError(null);
      const data = await getUsageStats();
      if (data.success && data.usage) {
        setUsageData(data.usage);
      }
    } catch (err) {
      console.error('Failed to load usage stats:', err);
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadUsageStats();
  }, [timeRange]);

  // 自动刷新
  useInterval(
    () => {
      if (autoRefresh) {
        loadUsageStats();
      }
    },
    autoRefresh ? 30000 : null // 30秒刷新一次
  );

  // 手动刷新
  const handleRefresh = () => {
    setRefreshing(true);
    loadUsageStats();
  };

  // 计算统计数据
  const calculateStats = () => {
    if (usageData.length === 0) {
      return {
        totalRequests: 0,
        totalTokens: 0,
        totalCost: 0,
        avgRequestsPerDay: 0,
        avgTokensPerRequest: 0,
        trend: 0,
      };
    }

    const totalRequests = usageData.reduce((sum, d) => sum + d.requests, 0);
    const totalTokens = usageData.reduce((sum, d) => sum + d.tokens, 0);
    const totalCost = usageData.reduce((sum, d) => sum + d.cost, 0);
    const avgRequestsPerDay = totalRequests / usageData.length;
    const avgTokensPerRequest = totalRequests > 0 ? totalTokens / totalRequests : 0;

    // 计算趋势（最近一半 vs 前一半）
    const midPoint = Math.floor(usageData.length / 2);
    const recentSum = usageData.slice(midPoint).reduce((sum, d) => sum + d.requests, 0);
    const previousSum = usageData.slice(0, midPoint).reduce((sum, d) => sum + d.requests, 0);
    const trend = previousSum > 0 ? ((recentSum - previousSum) / previousSum) * 100 : 0;

    return {
      totalRequests,
      totalTokens,
      totalCost,
      avgRequestsPerDay,
      avgTokensPerRequest,
      trend,
    };
  };

  const stats = calculateStats();

  // 获取最近的数据点
  const getRecentData = () => {
    return usageData.slice(-7); // 最近7天
  };

  // 简单的柱状图组件
  const SimpleBarChart = ({ data }: { data: UsageData[] }) => {
    if (data.length === 0) return null;

    const maxValue = Math.max(...data.map(d => d.requests));

    return (
      <div className="space-y-2">
        <div className="flex items-end justify-between gap-2 h-48">
          {data.map((item, index) => {
            const height = maxValue > 0 ? (item.requests / maxValue) * 100 : 0;
            return (
              <div key={index} className="flex-1 flex flex-col items-center gap-1">
                <div className="w-full flex flex-col justify-end h-full">
                  <div
                    className="w-full bg-blue-500 dark:bg-blue-400 rounded-t transition-all hover:bg-blue-600"
                    style={{ height: `${height}%` }}
                    title={`${item.requests} 请求`}
                  />
                </div>
                <span className="text-xs text-gray-600 dark:text-gray-400 truncate w-full text-center">
                  {new Date(item.date).toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' })}
                </span>
              </div>
            );
          })}
        </div>
      </div>
    );
  };

  if (loading) {
    return <PageLoading />;
  }

  if (error) {
    return (
      <div className="w-full px-4 py-6">
        <Card className="border-red-200 dark:border-red-800">
          <CardHeader>
            <div className="flex items-center gap-2 text-red-600 dark:text-red-400">
              <AlertCircle className="h-5 w-5" />
              <CardTitle>加载失败</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-gray-600 dark:text-gray-400 mb-4">{error}</p>
            <Button onClick={handleRefresh} variant="outline">
              <RefreshCw className="h-4 w-4 mr-2" />
              重试
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="w-full px-4 py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold">使用统计</h1>
          <p className="text-gray-600 dark:text-gray-400 mt-1">
            查看 API 使用情况和趋势分析
          </p>
        </div>
        <div className="flex gap-2">
          <Select value={timeRange} onValueChange={(value: any) => setTimeRange(value)}>
            <SelectTrigger className="w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="7d">最近 7 天</SelectItem>
              <SelectItem value="30d">最近 30 天</SelectItem>
              <SelectItem value="90d">最近 90 天</SelectItem>
            </SelectContent>
          </Select>
          <Button
            onClick={() => setAutoRefresh(!autoRefresh)}
            variant={autoRefresh ? 'default' : 'outline'}
          >
            <Activity className="h-4 w-4 mr-2" />
            {autoRefresh ? '自动刷新中' : '自动刷新'}
          </Button>
          <Button
            onClick={handleRefresh}
            disabled={refreshing}
            variant="outline"
          >
            <RefreshCw className={`h-4 w-4 mr-2 ${refreshing ? 'animate-spin' : ''}`} />
            刷新
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* 总请求数 */}
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>总请求数</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex items-center justify-between">
              <div>
                <p className="text-3xl font-bold">{stats.totalRequests.toLocaleString()}</p>
                <p className="text-xs text-gray-500 mt-1">
                  平均 {stats.avgRequestsPerDay.toFixed(0)} 次/天
                </p>
              </div>
              {stats.trend !== 0 && (
                <div className={`flex items-center gap-1 ${stats.trend > 0 ? 'text-green-600' : 'text-red-600'}`}>
                  {stats.trend > 0 ? (
                    <TrendingUp className="h-4 w-4" />
                  ) : (
                    <TrendingDown className="h-4 w-4" />
                  )}
                  <span className="text-sm font-medium">
                    {Math.abs(stats.trend).toFixed(1)}%
                  </span>
                </div>
              )}
            </div>
          </CardContent>
        </Card>

        {/* 总 Token 数 */}
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>总 Token 数</CardDescription>
          </CardHeader>
          <CardContent>
            <div>
              <p className="text-3xl font-bold">{stats.totalTokens.toLocaleString()}</p>
              <p className="text-xs text-gray-500 mt-1">
                平均 {stats.avgTokensPerRequest.toFixed(0)} tokens/请求
              </p>
            </div>
          </CardContent>
        </Card>

        {/* 总成本 */}
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>总成本</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              <DollarSign className="h-5 w-5 text-green-600" />
              <div>
                <p className="text-3xl font-bold">${stats.totalCost.toFixed(2)}</p>
                <p className="text-xs text-gray-500 mt-1">
                  平均 ${(stats.totalCost / (usageData.length || 1)).toFixed(2)}/天
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 状态 */}
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>服务状态</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              <Badge variant="default" className="bg-green-500">
                <Activity className="h-3 w-3 mr-1" />
                正常运行
              </Badge>
              <p className="text-xs text-gray-500">
                最后更新: {new Date().toLocaleTimeString('zh-CN')}
              </p>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 请求趋势图 */}
      <Card>
        <CardHeader>
          <CardTitle>请求趋势</CardTitle>
          <CardDescription>
            最近 {timeRange === '7d' ? '7' : timeRange === '30d' ? '30' : '90'} 天的请求量变化
          </CardDescription>
        </CardHeader>
        <CardContent>
          {usageData.length === 0 ? (
            <div className="py-12 text-center text-gray-500">
              暂无数据
            </div>
          ) : (
            <SimpleBarChart data={getRecentData()} />
          )}
        </CardContent>
      </Card>

      {/* 详细数据表格 */}
      <Card>
        <CardHeader>
          <CardTitle>详细数据</CardTitle>
          <CardDescription>
            每日使用明细
          </CardDescription>
        </CardHeader>
        <CardContent>
          {usageData.length === 0 ? (
            <div className="py-12 text-center text-gray-500">
              暂无数据
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="border-b">
                  <tr className="text-left">
                    <th className="pb-2 font-medium">日期</th>
                    <th className="pb-2 font-medium text-right">请求数</th>
                    <th className="pb-2 font-medium text-right">Token 数</th>
                    <th className="pb-2 font-medium text-right">成本</th>
                  </tr>
                </thead>
                <tbody>
                  {usageData.slice().reverse().map((item, index) => (
                    <tr key={index} className="border-b last:border-0">
                      <td className="py-2">
                        {new Date(item.date).toLocaleDateString('zh-CN', {
                          year: 'numeric',
                          month: '2-digit',
                          day: '2-digit',
                        })}
                      </td>
                      <td className="py-2 text-right">{item.requests.toLocaleString()}</td>
                      <td className="py-2 text-right">{item.tokens.toLocaleString()}</td>
                      <td className="py-2 text-right">${item.cost.toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 使用提示 */}
      <Card className="border-blue-200 dark:border-blue-800 bg-blue-50 dark:bg-blue-900/10">
        <CardHeader>
          <CardTitle className="text-blue-900 dark:text-blue-100">
            数据说明
          </CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-blue-800 dark:text-blue-200 space-y-2">
          <p>• 数据每小时更新一次，可能存在轻微延迟</p>
          <p>• Token 数量包括输入和输出 tokens</p>
          <p>• 成本基于实际使用的 API 提供商定价计算</p>
          <p>• 趋势百分比对比前后两个时间段的变化</p>
        </CardContent>
      </Card>
    </div>
  );
}
