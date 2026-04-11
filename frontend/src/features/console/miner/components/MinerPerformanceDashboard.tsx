import { useState, useEffect, useRef } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Activity, TrendingUp, TrendingDown, AlertCircle, CheckCircle, Clock, Zap, XCircle, BarChart3, Cpu, Shield } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { useLanguage } from '../../../../context/LanguageContext';
import { usePageVisible } from '../../../../hooks/usePageVisible';
import { useWallet } from '@/hooks/useWallet';
import { motion } from 'framer-motion';
import {
  getMinerPerformanceLogs,
  getMinerPerformanceStats,
  PerformanceLog,
  PerformanceStats
} from '../api/minerReputationApi';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变统计卡片
const StatCard = ({ title, value, subValue, icon, accent, index }: {
  title: string;
  value: string | number;
  subValue?: string;
  icon: React.ReactNode;
  accent: string;
  index: number;
}) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
  >
    <GlassCard className="p-6 h-full">
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-center justify-between mb-4">
        <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg`}>
          {icon}
        </div>
        <div className="px-3 py-1 rounded-full bg-white/10 border border-white/20 text-white text-xs font-medium">
          {title}
        </div>
      </div>
      <div className="text-3xl font-bold text-white mb-1">{value}</div>
      {subValue && <div className="text-sm text-gray-400">{subValue}</div>}
    </GlassCard>
  </motion.div>
);

// 状态徽章
const StatusBadge = ({ status, code }: { status: 'success' | 'error'; code?: number }) => (
  <span className={`px-3 py-1 rounded-full text-xs font-medium flex items-center gap-1 ${
    status === 'success'
      ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/30'
      : 'bg-red-500/10 text-red-400 border border-red-500/30'
  }`}>
    {status === 'success' ? (
      <><CheckCircle className="w-3 h-3" /> {code}</>
    ) : (
      <><XCircle className="w-3 h-3" /> {code}</>
    )}
  </span>
);

export function MinerPerformanceDashboard() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const { address } = useWallet();
  const chartRef = useRef<HTMLCanvasElement>(null);
  const errorChartRef = useRef<HTMLCanvasElement>(null);
  const [selectedTimeRange, setSelectedTimeRange] = useState<'24h' | '7d' | '30d'>('24h');

  // 计算日期范围
  const getDateRange = () => {
    const endDate = new Date();
    const startDate = new Date();
    if (selectedTimeRange === '24h') {
      startDate.setHours(startDate.getHours() - 24);
    } else if (selectedTimeRange === '7d') {
      startDate.setDate(startDate.getDate() - 7);
    } else {
      startDate.setDate(startDate.getDate() - 30);
    }
    return {
      startDate: startDate.toISOString(),
      endDate: endDate.toISOString(),
    };
  };

  const dateRange = getDateRange();

  // 获取性能统计
  const { data: stats, isLoading: statsLoading } = useQuery({
    queryKey: ['miner-performance-stats', address, selectedTimeRange],
    queryFn: () => getMinerPerformanceStats(address!, dateRange),
    enabled: !!address && isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000,
  });

  // 获取性能日志
  const { data: logs = [], isLoading: logsLoading } = useQuery({
    queryKey: ['miner-performance-logs', address, selectedTimeRange],
    queryFn: () => getMinerPerformanceLogs(address!, {
      ...dateRange,
      limit: 100,
    }),
    enabled: !!address && isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000,
  });

  const isLoading = statsLoading || logsLoading;

  // 使用统计数据或默认值
  const performanceStats: PerformanceStats = stats || {
    totalRequests: 0,
    successfulRequests: 0,
    failedRequests: 0,
    avgResponseTime: 0,
    minResponseTime: 0,
    maxResponseTime: 0,
    totalTokens: 0,
    successRate: 0,
    errorRate: 0,
    requestsByHour: [],
    errorsByType: [],
  };

  // 绘制请求量趋势图
  useEffect(() => {
    if (!chartRef.current || performanceStats.requestsByHour.length === 0) return;

    const canvas = chartRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const width = canvas.width;
    const height = canvas.height;

    // 清除画布
    ctx.clearRect(0, 0, width, height);

    const data = performanceStats.requestsByHour;
    const maxCount = Math.max(...data.map(d => d.count), 1);
    const barWidth = width / data.length * 0.8;
    const barSpacing = width / data.length;

    // 绘制网格
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)';
    ctx.lineWidth = 1;
    for (let i = 0; i <= 5; i++) {
      const y = (height / 5) * i;
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(width, y);
      ctx.stroke();
    }

    // 绘制柱状图
    data.forEach((item, index) => {
      const x = index * barSpacing + barSpacing * 0.1;
      const barHeight = (item.count / maxCount) * (height - 40);
      const y = height - barHeight - 20;

      // 渐变色
      const gradient = ctx.createLinearGradient(0, y, 0, height);
      gradient.addColorStop(0, '#3b82f6');
      gradient.addColorStop(1, '#8b5cf6');

      ctx.fillStyle = gradient;
      ctx.fillRect(x, y, barWidth, barHeight);

      // 边框发光效果
      ctx.shadowColor = '#3b82f6';
      ctx.shadowBlur = 10;
      ctx.strokeStyle = '#60a5fa';
      ctx.lineWidth = 2;
      ctx.strokeRect(x, y, barWidth, barHeight);
      ctx.shadowBlur = 0;
    });

    // 绘制Y轴标签
    ctx.fillStyle = '#9ca3af';
    ctx.font = '12px Arial';
    ctx.textAlign = 'right';
    for (let i = 0; i <= 5; i++) {
      const value = Math.round((maxCount / 5) * (5 - i));
      const y = (height / 5) * i + 4;
      ctx.fillText(value.toString(), width - 5, y);
    }
  }, [performanceStats.requestsByHour]);

  // 绘制错误类型饼图
  useEffect(() => {
    if (!errorChartRef.current || performanceStats.errorsByType.length === 0) return;

    const canvas = errorChartRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const width = canvas.width;
    const height = canvas.height;
    const centerX = width / 2;
    const centerY = height / 2;
    const radius = Math.min(width, height) / 2 - 40;

    // 清除画布
    ctx.clearRect(0, 0, width, height);

    const data = performanceStats.errorsByType;
    const total = data.reduce((sum, item) => sum + item.count, 0);
    const colors = ['#ef4444', '#f97316', '#f59e0b', '#eab308', '#84cc16', '#22c55e'];

    let startAngle = -Math.PI / 2;

    data.forEach((item, index) => {
      const sliceAngle = (item.count / total) * 2 * Math.PI;
      const endAngle = startAngle + sliceAngle;

      // 绘制扇形
      ctx.beginPath();
      ctx.moveTo(centerX, centerY);
      ctx.arc(centerX, centerY, radius, startAngle, endAngle);
      ctx.closePath();
      ctx.fillStyle = colors[index % colors.length];
      ctx.fill();
      ctx.strokeStyle = '#1e293b';
      ctx.lineWidth = 2;
      ctx.stroke();

      // 绘制标签
      const labelAngle = startAngle + sliceAngle / 2;
      const labelX = centerX + Math.cos(labelAngle) * (radius + 25);
      const labelY = centerY + Math.sin(labelAngle) * (radius + 25);
      const percentage = ((item.count / total) * 100).toFixed(1);

      ctx.fillStyle = '#e5e7eb';
      ctx.font = '12px Arial';
      ctx.textAlign = 'center';
      ctx.fillText(`${item.errorType}`, labelX, labelY - 8);
      ctx.fillText(`${percentage}%`, labelX, labelY + 8);

      startAngle = endAngle;
    });
  }, [performanceStats.errorsByType]);

  // 格式化时间
  const formatTime = (dateStr: string) => {
    const date = new Date(dateStr);
    return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  // 格式化数字
  const formatNumber = (num: number) => {
    if (num >= 1000000) {
      return `${(num / 1000000).toFixed(1)}M`;
    } else if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  if (!address) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <GlassCard className="p-12 text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
            <AlertCircle className="w-8 h-8 text-white" />
          </div>
          <p className="text-white text-lg mb-2">{isZh ? '请连接钱包' : 'Please Connect Wallet'}</p>
          <p className="text-gray-400">{isZh ? '需要连接钱包才能查看性能数据' : 'Connect wallet to view performance data'}</p>
        </GlassCard>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center animate-pulse">
            <Cpu className="w-8 h-8 text-white" />
          </div>
          <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="w-full space-y-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-cyan-500 via-blue-500 to-indigo-500 flex items-center justify-center shadow-lg shadow-blue-500/25">
                <BarChart3 className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? '性能监控仪表板' : 'Performance Monitoring Dashboard'}
                </h1>
                <p className="text-sm text-gray-400">
                  {isZh ? '实时监控矿工性能指标' : 'Real-time monitoring of miner performance metrics'}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-1 p-1 rounded-xl bg-slate-800/50 border border-white/10">
              {(['24h', '7d', '30d'] as const).map((range) => (
                <button
                  key={range}
                  onClick={() => setSelectedTimeRange(range)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition-all ${
                    selectedTimeRange === range
                      ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white shadow-lg'
                      : 'text-gray-400 hover:text-white hover:bg-white/5'
                  }`}
                >
                  {range}
                </button>
              ))}
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 关键指标概览 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '总请求' : 'Total Requests'}
          value={formatNumber(performanceStats.totalRequests)}
          subValue={selectedTimeRange}
          icon={<Activity className="w-6 h-6 text-white" />}
          accent="from-blue-500 to-cyan-500"
          index={0}
        />
        <StatCard
          title={isZh ? '成功率' : 'Success Rate'}
          value={`${performanceStats.successRate.toFixed(1)}%`}
          subValue={`${formatNumber(performanceStats.successfulRequests)} / ${formatNumber(performanceStats.totalRequests)}`}
          icon={<CheckCircle className="w-6 h-6 text-white" />}
          accent="from-emerald-500 to-teal-500"
          index={1}
        />
        <StatCard
          title={isZh ? '平均响应' : 'Avg Response'}
          value={`${performanceStats.avgResponseTime.toFixed(0)}ms`}
          subValue={`${performanceStats.minResponseTime.toFixed(0)}ms - ${performanceStats.maxResponseTime.toFixed(0)}ms`}
          icon={<Clock className="w-6 h-6 text-white" />}
          accent="from-purple-500 to-pink-500"
          index={2}
        />
        <StatCard
          title={isZh ? '处理Token' : 'Tokens Processed'}
          value={formatNumber(performanceStats.totalTokens)}
          subValue={selectedTimeRange}
          icon={<Zap className="w-6 h-6 text-white" />}
          accent="from-amber-500 to-orange-500"
          index={3}
        />
      </div>

      {/* 错误统计 */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-red-500 to-rose-500 flex items-center justify-center">
                <TrendingDown className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="font-semibold text-white">{isZh ? '失败请求' : 'Failed Requests'}</h3>
                <p className="text-3xl font-bold text-red-400">{formatNumber(performanceStats.failedRequests)}</p>
              </div>
            </div>
            <span className="px-3 py-1 rounded-full bg-red-500/10 text-red-400 border border-red-500/30 text-sm">
              {performanceStats.errorRate.toFixed(1)}%
            </span>
          </div>
          <p className="text-sm text-gray-500">
            {isZh ? '失败' : 'Failed'} / {formatNumber(performanceStats.totalRequests)} {isZh ? '总请求' : 'total'}
          </p>
        </GlassCard>

        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                <TrendingUp className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="font-semibold text-white">{isZh ? '成功请求' : 'Successful Requests'}</h3>
                <p className="text-3xl font-bold text-emerald-400">{formatNumber(performanceStats.successfulRequests)}</p>
              </div>
            </div>
            <span className="px-3 py-1 rounded-full bg-emerald-500/10 text-emerald-400 border border-emerald-500/30 text-sm">
              {performanceStats.successRate.toFixed(1)}%
            </span>
          </div>
          <p className="text-sm text-gray-500">
            {isZh ? '成功' : 'Successful'} / {formatNumber(performanceStats.totalRequests)} {isZh ? '总请求' : 'total'}
          </p>
        </GlassCard>
      </div>

      {/* 请求量趋势图 */}
      <GlassCard className="p-6">
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
            <BarChart3 className="w-5 h-5 text-white" />
          </div>
          <h2 className="text-lg font-semibold text-white">{isZh ? '请求量趋势' : 'Request Volume Trend'}</h2>
        </div>
        <canvas
          ref={chartRef}
          width={800}
          height={300}
          className="w-full h-64 rounded-xl border border-white/10 bg-slate-950/30"
        />
      </GlassCard>

      {/* 错误类型分布 */}
      {performanceStats.errorsByType.length > 0 && (
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-4">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-red-500 to-orange-500 flex items-center justify-center">
              <Shield className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '错误类型分布' : 'Error Type Distribution'}</h2>
          </div>
          <canvas
            ref={errorChartRef}
            width={400}
            height={400}
            className="w-full h-96 rounded-xl border border-white/10 bg-slate-950/30"
          />
        </GlassCard>
      )}

      {/* 最近的性能日志 */}
      <GlassCard className="p-6">
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-slate-500 to-gray-500 flex items-center justify-center">
            <Activity className="w-5 h-5 text-white" />
          </div>
          <h2 className="text-lg font-semibold text-white">{isZh ? '最近的性能日志' : 'Recent Performance Logs'} ({logs.length})</h2>
        </div>

        {logs.length === 0 ? (
          <div className="text-center py-12 text-gray-400">
            <Activity className="w-12 h-12 mx-auto mb-4 opacity-50" />
            <p>{isZh ? '暂无日志' : 'No logs available'}</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-white/10">
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '时间' : 'Time'}</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '模型' : 'Model'}</th>
                  <th className="text-center py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '响应时间' : 'Response Time'}</th>
                  <th className="text-center py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '状态' : 'Status'}</th>
                  <th className="text-center py-3 px-4 text-sm font-medium text-gray-400">{isZh ? 'Token数' : 'Tokens'}</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '请求ID' : 'Request ID'}</th>
                </tr>
              </thead>
              <tbody>
                {logs.slice(0, 20).map((log, index) => {
                  const isSuccess = log.statusCode >= 200 && log.statusCode < 300;
                  return (
                    <motion.tr
                      key={log.id}
                      initial={{ opacity: 0, x: -20 }}
                      animate={{ opacity: 1, x: 0 }}
                      transition={{ duration: 0.3, delay: index * 0.05 }}
                      className="border-b border-white/5 hover:bg-white/5 transition-colors"
                    >
                      <td className="py-3 px-4 text-sm text-gray-400">{formatTime(log.timestamp)}</td>
                      <td className="py-3 px-4 text-sm font-mono text-white">{log.modelId}</td>
                      <td className="py-3 px-4 text-center">
                        <span className={`px-2 py-1 rounded-full text-xs ${
                          log.responseTime < 500 ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/30' :
                          log.responseTime < 1000 ? 'bg-amber-500/10 text-amber-400 border border-amber-500/30' :
                          'bg-red-500/10 text-red-400 border border-red-500/30'
                        }`}>
                          {log.responseTime}ms
                        </span>
                      </td>
                      <td className="py-3 px-4 text-center">
                        <StatusBadge status={isSuccess ? 'success' : 'error'} code={log.statusCode} />
                      </td>
                      <td className="py-3 px-4 text-center text-sm text-white">
                        {formatNumber(log.tokensProcessed)}
                      </td>
                      <td className="py-3 px-4 text-sm font-mono text-gray-500">
                        {log.requestId.substring(0, 12)}...
                      </td>
                    </motion.tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </GlassCard>
    </div>
  );
}
