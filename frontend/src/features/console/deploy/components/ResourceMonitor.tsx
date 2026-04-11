import React, { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import {
  Cpu,
  HardDrive,
  Network,
  AlertTriangle,
  CheckCircle2,
  Clock,
  RefreshCw,
  Server,
  Activity,
  Zap,
  TrendingUp,
  TrendingDown,
  Minus,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/hooks/useLanguage';
import type { HarvestNode, DeployOverviewData } from '../api/harvestApi';
import { NodeCardSkeleton, ChartSkeleton } from './DeploySkeleton';

interface ResourceMonitoringProps {
  overview: DeployOverviewData | null;
  nodes: HarvestNode[];
  isLoading: boolean;
  onRefresh: () => Promise<void>;
}

// 渐变按钮
const GradientButton: React.FC<{
  children: React.ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  className?: string;
  variant?: 'primary' | 'secondary' | 'danger';
}> = ({ children, onClick, disabled, className = '', variant = 'primary' }) => {
  const gradientClasses = {
    primary: 'from-blue-500 via-purple-500 to-pink-500 hover:from-blue-400 hover:via-purple-400 hover:to-pink-400',
    secondary: 'from-slate-600 via-slate-500 to-slate-400 hover:from-slate-500 hover:via-slate-400 hover:to-slate-300',
    danger: 'from-red-500 via-orange-500 to-yellow-500 hover:from-red-400 hover:via-orange-400 hover:to-yellow-400',
  };

  return (
    <motion.button
      whileHover={{ scale: disabled ? 1 : 1.02 }}
      whileTap={{ scale: disabled ? 1 : 0.98 }}
      onClick={onClick}
      disabled={disabled}
      className={`
        relative px-4 py-2 rounded-xl font-medium text-white
        bg-gradient-to-r ${gradientClasses[variant]}
        shadow-lg shadow-purple-500/25
        transition-all duration-300
        disabled:opacity-50 disabled:cursor-not-allowed
        ${className}
      `}
    >
      {children}
    </motion.button>
  );
};

// 玻璃态卡片
const GlassCard: React.FC<{
  children: React.ReactNode;
  className?: string;
  hover?: boolean;
}> = ({ children, className = '', hover = true }) => (
  <motion.div
    whileHover={hover ? { scale: 1.01 } : undefined}
    className={`
      bg-slate-900/50 backdrop-blur-xl
      border border-white/10
      rounded-2xl
      transition-all duration-300
      ${hover ? 'hover:border-white/20 hover:shadow-xl hover:shadow-purple-500/10' : ''}
      ${className}
    `}
  >
    {children}
  </motion.div>
);

// 环形进度组件
const CircularProgress: React.FC<{ percentage: number; size?: number; strokeWidth?: number }> = ({
  percentage,
  size = 120,
  strokeWidth = 8,
}) => {
  const radius = (size - strokeWidth) / 2;
  const circumference = radius * 2 * Math.PI;
  const offset = circumference - (percentage / 100) * circumference;

  const getColor = (pct: number) => {
    if (pct >= 90) return '#ef4444';
    if (pct >= 70) return '#f97316';
    if (pct >= 50) return '#eab308';
    return '#22c55e';
  };

  return (
    <div className="relative" style={{ width: size, height: size }}>
      <svg width={size} height={size} className="transform -rotate-90">
        {/* 背景圆环 */}
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          stroke="rgba(255,255,255,0.1)"
          strokeWidth={strokeWidth}
        />
        {/* 进度圆环 */}
        <motion.circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          stroke={getColor(percentage)}
          strokeWidth={strokeWidth}
          strokeLinecap="round"
          strokeDasharray={circumference}
          initial={{ strokeDashoffset: circumference }}
          animate={{ strokeDashoffset: offset }}
          transition={{ duration: 1, ease: 'easeOut' }}
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center">
        <span className="text-2xl font-bold text-white">{percentage}%</span>
        <span className="text-xs text-slate-400">Used</span>
      </div>
    </div>
  );
};

// 节点卡片
const NodeCard: React.FC<{ node: HarvestNode; isZh: boolean }> = ({ node, isZh }) => {
  const isReady = node.status === 'Ready';

  return (
    <GlassCard className="p-5">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <div className={`p-2 rounded-lg ${isReady ? 'bg-green-500/20' : 'bg-red-500/20'}`}>
            <Server className={`h-5 w-5 ${isReady ? 'text-green-400' : 'text-red-400'}`} />
          </div>
          <div>
            <h3 className="font-semibold text-white">{node.name}</h3>
            <div className="flex items-center gap-2 mt-1">
              <Badge
                className={`${
                  isReady
                    ? 'bg-green-500/20 text-green-400 border-green-500/30'
                    : 'bg-red-500/20 text-red-400 border-red-500/30'
                }`}
              >
                {isZh ? (isReady ? '就绪' : '未就绪') : node.status}
              </Badge>
              <span className="text-xs text-slate-400">{node.role}</span>
            </div>
          </div>
        </div>
      </div>

      <div className="mt-4 grid grid-cols-3 gap-4">
        <div className="text-center">
          <div className="text-xs text-slate-400 mb-1">CPU</div>
          <div className={`font-semibold ${node.cpu.usage && node.cpu.usage > 80 ? 'text-red-400' : 'text-white'}`}>
            {node.cpu.usage || 0}%
          </div>
          <div className="text-xs text-slate-500">
            {node.cpu.capacity} {isZh ? '核' : 'cores'}
          </div>
        </div>
        <div className="text-center">
          <div className="text-xs text-slate-400 mb-1">{isZh ? '内存' : 'Memory'}</div>
          <div className="font-semibold text-white">-</div>
          <div className="text-xs text-slate-500">{node.memory.capacity}</div>
        </div>
        <div className="text-center">
          <div className="text-xs text-slate-400 mb-1">{isZh ? '存储' : 'Storage'}</div>
          <div className="font-semibold text-white">-</div>
          <div className="text-xs text-slate-500">{node.storage.capacity}</div>
        </div>
      </div>
    </GlassCard>
  );
};

// 统计卡片
const StatCard: React.FC<{
  icon: React.ReactNode;
  title: string;
  value: string | number;
  subtitle?: string;
  trend?: 'up' | 'down' | 'stable';
  trendValue?: string;
}> = ({ icon, title, value, subtitle, trend, trendValue }) => {
  const trendIcons = {
    up: <TrendingUp className="h-4 w-4 text-green-400" />,
    down: <TrendingDown className="h-4 w-4 text-red-400" />,
    stable: <Minus className="h-4 w-4 text-slate-400" />,
  };

  return (
    <GlassCard className="p-5">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-sm text-slate-400">{title}</p>
          <h3 className="text-2xl font-bold text-white mt-1">{value}</h3>
          {subtitle && <p className="text-xs text-slate-500 mt-1">{subtitle}</p>}
        </div>
        <div className="p-2 rounded-lg bg-slate-800/50 text-slate-300">{icon}</div>
      </div>
      {trend && (
        <div className="flex items-center gap-1 mt-3">
          {trendIcons[trend]}
          <span
            className={`text-xs ${
              trend === 'up' ? 'text-green-400' : trend === 'down' ? 'text-red-400' : 'text-slate-400'
            }`}
          >
            {trendValue}
          </span>
        </div>
      )}
    </GlassCard>
  );
};

// 主组件
const ResourceMonitoring: React.FC<ResourceMonitoringProps> = ({
  overview,
  nodes,
  isLoading,
  onRefresh,
}) => {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [timeRange, setTimeRange] = useState('1h');
  const [isRefreshing, setIsRefreshing] = useState(false);

  const handleRefresh = async () => {
    setIsRefreshing(true);
    try {
      await onRefresh();
      toast({
        title: isZh ? '刷新成功' : 'Refreshed',
        description: isZh ? '数据已更新' : 'Data updated',
      });
    } catch (error) {
      toast({
        title: isZh ? '刷新失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    } finally {
      setIsRefreshing(false);
    }
  };

  const TEXT = {
    title: { zh: '资源监控', en: 'Resource Monitoring' },
    subtitle: { zh: '实时监控集群资源使用情况', en: 'Real-time cluster resource monitoring' },
    refresh: { zh: '刷新', en: 'Refresh' },
    timeRange: { zh: '时间范围', en: 'Time Range' },
    lastHour: { zh: '最近1小时', en: 'Last Hour' },
    last6Hours: { zh: '最近6小时', en: 'Last 6 Hours' },
    last24Hours: { zh: '最近24小时', en: 'Last 24 Hours' },
    last7Days: { zh: '最近7天', en: 'Last 7 Days' },
    overview: { zh: '资源概览', en: 'Overview' },
    nodes: { zh: '节点状态', en: 'Node Status' },
    vms: { zh: '虚拟机', en: 'VMs' },
    volumes: { zh: '存储卷', en: 'Volumes' },
    cpuUsage: { zh: 'CPU 使用率', en: 'CPU Usage' },
    memoryUsage: { zh: '内存使用率', en: 'Memory Usage' },
    storageUsage: { zh: '存储使用率', en: 'Storage Usage' },
    networkTraffic: { zh: '网络流量', en: 'Network Traffic' },
    ingress: { zh: '入站', en: 'Ingress' },
    egress: { zh: '出站', en: 'Egress' },
    connections: { zh: '连接数', en: 'Connections' },
  };

  return (
    <div className="space-y-6">
      {/* 头部 */}
      <GlassCard className="p-6">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <h2 className="text-xl font-bold text-white">{TEXT.title[isZh ? 'zh' : 'en']}</h2>
            <p className="text-sm text-slate-400">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
          </div>
          <div className="flex items-center gap-3">
            <Select value={timeRange} onValueChange={setTimeRange}>
              <SelectTrigger className="w-40 bg-slate-800/50 border-white/10 text-white">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
                <SelectItem value="1h">{TEXT.lastHour[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="6h">{TEXT.last6Hours[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="24h">{TEXT.last24Hours[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="7d">{TEXT.last7Days[isZh ? 'zh' : 'en']}</SelectItem>
              </SelectContent>
            </Select>
            <motion.button
              whileHover={{ scale: 1.02 }}
              whileTap={{ scale: 0.98 }}
              onClick={handleRefresh}
              disabled={isRefreshing}
              className="p-2 rounded-xl bg-slate-800/50 border border-white/10 text-slate-300 hover:text-white hover:bg-slate-700/50 transition-colors disabled:opacity-50"
            >
              <RefreshCw className={`h-5 w-5 ${isRefreshing ? 'animate-spin' : ''}`} />
            </motion.button>
          </div>
        </div>
      </GlassCard>

      {/* 统计概览 */}
      {isLoading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <GlassCard key={i} className="p-5 h-32" hover={false}>
              <div className="animate-pulse space-y-3">
                <div className="flex items-center justify-between">
                  <div className="h-4 w-24 bg-slate-700/50 rounded" />
                  <div className="h-8 w-8 bg-slate-700/50 rounded" />
                </div>
                <div className="h-8 w-16 bg-slate-700/50 rounded" />
              </div>
            </GlassCard>
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <StatCard
            icon={<Server className="h-5 w-5" />}
            title={isZh ? '虚拟机' : 'VMs'}
            value={overview?.vms.total || 0}
            subtitle={`${overview?.vms.running || 0} ${isZh ? '运行中' : 'running'}`}
          />
          <StatCard
            icon={<HardDrive className="h-5 w-5" />}
            title={isZh ? '存储卷' : 'Volumes'}
            value={overview?.volumes.total || 0}
            subtitle={`${overview?.volumes.totalSize || 0} ${isZh ? '总容量' : 'total'}`}
          />
          <StatCard
            icon={<Zap className="h-5 w-5" />}
            title={isZh ? '节点' : 'Nodes'}
            value={overview?.nodes.total || 0}
            subtitle={`${overview?.nodes.ready || 0} ${isZh ? '就绪' : 'ready'}`}
          />
          <StatCard
            icon={<Activity className="h-5 w-5" />}
            title={isZh ? '日成本' : 'Daily Cost'}
            value={`$${overview?.costs.daily || 0}`}
            trend={overview?.costs.trend}
            trendValue={isZh ? '较昨日' : 'vs yesterday'}
          />
        </div>
      )}

      {/* 资源使用详情 */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* CPU */}
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <Cpu className="h-5 w-5 text-blue-400" />
              <h3 className="font-semibold text-white">{TEXT.cpuUsage[isZh ? 'zh' : 'en']}</h3>
            </div>
          </div>
          {isLoading ? (
            <ChartSkeleton />
          ) : (
            <div className="flex justify-center py-4">
              <CircularProgress percentage={overview?.nodes.cpuUsage || 0} />
            </div>
          )}
        </GlassCard>

        {/* 内存 */}
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <HardDrive className="h-5 w-5 text-purple-400" />
              <h3 className="font-semibold text-white">{TEXT.memoryUsage[isZh ? 'zh' : 'en']}</h3>
            </div>
          </div>
          {isLoading ? (
            <ChartSkeleton />
          ) : (
            <div className="flex justify-center py-4">
              <CircularProgress percentage={overview?.nodes.memoryUsage || 0} />
            </div>
          )}
        </GlassCard>

        {/* 存储 */}
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <Server className="h-5 w-5 text-cyan-400" />
              <h3 className="font-semibold text-white">{TEXT.storageUsage[isZh ? 'zh' : 'en']}</h3>
            </div>
          </div>
          {isLoading ? (
            <ChartSkeleton />
          ) : (
            <div className="flex justify-center py-4">
              <CircularProgress percentage={overview?.nodes.storageUsage || 0} />
            </div>
          )}
        </GlassCard>
      </div>

      {/* 节点状态 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-2">
            <Server className="h-5 w-5 text-pink-400" />
            <h3 className="font-semibold text-white">{TEXT.nodes[isZh ? 'zh' : 'en']}</h3>
          </div>
          <Badge className="bg-slate-800/50 text-slate-300">
            {nodes.length} {isZh ? '节点' : 'Nodes'}
          </Badge>
        </div>
        {isLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {Array.from({ length: 3 }).map((_, i) => (
              <NodeCardSkeleton key={i} />
            ))}
          </div>
        ) : nodes.length === 0 ? (
          <div className="text-center py-12">
            <Server className="h-12 w-12 mx-auto text-slate-600 mb-4" />
            <p className="text-slate-400">{isZh ? '暂无节点' : 'No nodes'}</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {nodes.map((node) => (
              <NodeCard key={node.id} node={node} isZh={isZh} />
            ))}
          </div>
        )}
      </GlassCard>
    </div>
  );
};

export default ResourceMonitoring;
