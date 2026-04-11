import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../../../stores/authStore';
import { useQuery } from '@tanstack/react-query';
import { getUserInfo, getUserToken } from '../api/cliproxyApiClient';
import { motion } from 'framer-motion';
import {
  Activity,
  Zap,
  DollarSign,
  TrendingUp,
  Settings,
  Key,
  Server,
  BarChart3,
  Pickaxe,
  Cpu,
  Globe,
  Sparkles
} from 'lucide-react';

interface QuickStat {
  label: string;
  value: number | string;
  icon: React.ReactNode;
  path: string;
  loading?: boolean;
  sublabel?: string;
  accent: string;
}

interface MinerStats {
  apiKeys: number;
  activeProviders: number;
  totalEarnings: string;
  requestCount: number;
  quota: number;
  usedQuota: number;
}

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变统计卡片
const StatCard = ({ stat, index }: { stat: QuickStat; index: number }) => (
  <motion.button
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
    onClick={() => window.location.href = stat.path}
    className="text-left group"
  >
    <GlassCard className="p-6 h-full">
      {/* 渐变背景发光效果 */}
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${stat.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity duration-500`} />

      <div className="flex items-start justify-between mb-4">
        <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${stat.accent} flex items-center justify-center shadow-lg shadow-purple-500/10`}>
          {stat.icon}
        </div>
        <TrendingUp className="w-4 h-4 text-emerald-400 opacity-0 group-hover:opacity-100 transition-opacity" />
      </div>

      <div className="text-3xl font-bold text-white mb-1">
        {stat.value}
      </div>
      <div className="text-sm text-gray-400">
        {stat.label}
        {stat.sublabel && (
          <span className="ml-1 text-gray-500">· {stat.sublabel}</span>
        )}
      </div>

      {/* 迷你图表装饰 */}
      <div className="flex items-end gap-1 h-8 mt-4 opacity-50 group-hover:opacity-100 transition-opacity">
        {[40, 65, 45, 80, 55, 90, 70].map((h, i) => (
          <motion.div
            key={i}
            initial={{ height: 0 }}
            animate={{ height: `${h}%` }}
            transition={{ duration: 0.5, delay: 0.3 + i * 0.05 }}
            className={`flex-1 rounded-t bg-gradient-to-t ${stat.accent}`}
          />
        ))}
      </div>
    </GlassCard>
  </motion.button>
);

// 快速操作卡片
const QuickActionCard = ({ title, description, icon, path, color }: {
  title: string;
  description: string;
  icon: React.ReactNode;
  path: string;
  color: string;
}) => (
  <Link to={path}>
    <GlassCard className="p-5 group cursor-pointer">
      <div className="flex items-center gap-4">
        <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${color} flex items-center justify-center shadow-lg group-hover:scale-110 transition-transform duration-300`}>
          {icon}
        </div>
        <div className="flex-1">
          <h3 className="font-semibold text-white group-hover:text-transparent group-hover:bg-clip-text group-hover:bg-gradient-to-r group-hover:from-white group-hover:to-gray-300 transition-all">
            {title}
          </h3>
          <p className="text-xs text-gray-500">{description}</p>
        </div>
        <Sparkles className="w-4 h-4 text-gray-600 group-hover:text-white transition-colors" />
      </div>
    </GlassCard>
  </Link>
);

export function MinerDashboard() {
  const navigate = useNavigate();
  const { user } = useAuthStore();

  // 使用 React Query 获取用户信息
  const { data: userInfo, isLoading: loadingUserInfo } = useQuery({
    queryKey: ['cliproxy-user-info'],
    queryFn: getUserInfo,
    enabled: !!user,
  });

  // 使用 React Query 获取用户 token
  const { data: userToken, isLoading: loadingToken } = useQuery({
    queryKey: ['cliproxy-user-token'],
    queryFn: getUserToken,
    enabled: !!user,
  });

  const loading = loadingUserInfo || loadingToken;

  const stats: MinerStats = {
    apiKeys: userToken ? 1 : 0,
    activeProviders: 0,
    totalEarnings: '0.00',
    requestCount: userInfo?.user?.requestCount || 0,
    quota: userInfo?.user?.quota || userToken?.quota || 0,
    usedQuota: userInfo?.user?.usedQuota || userToken?.usedQuota || 0,
  };

  const quickStats: QuickStat[] = [
    {
      label: 'API 密钥',
      value: loading ? '...' : stats.apiKeys,
      icon: <Key className="h-6 w-6 text-white" />,
      path: '/console/miner-ai-router-api-keys',
      sublabel: '已配置',
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      label: 'AI 提供商',
      value: loading ? '...' : stats.activeProviders,
      icon: <Server className="h-6 w-6 text-white" />,
      path: '/console/miner-ai-router-providers',
      sublabel: '活跃中',
      accent: 'from-emerald-500 to-teal-500'
    },
    {
      label: 'AIT 收益',
      value: loading ? '...' : stats.totalEarnings,
      icon: <DollarSign className="h-6 w-6 text-white" />,
      path: '/console/miner-ait-earnings',
      sublabel: 'AIT',
      accent: 'from-purple-500 to-pink-500'
    },
    {
      label: '请求总数',
      value: loading ? '...' : stats.requestCount.toLocaleString(),
      icon: <Activity className="h-6 w-6 text-white" />,
      path: '/console/miner-ai-router-status',
      sublabel: '次',
      accent: 'from-amber-500 to-orange-500'
    }
  ];

  const quotaPercentage = stats.quota > 0
    ? ((stats.usedQuota / stats.quota) * 100).toFixed(1)
    : 0;

  return (
    <div className="w-full space-y-8">
      {/* 欢迎头部 - 科技风格 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.6 }}
      >
        <GlassCard className="p-8" hover={false}>
          <div className="flex items-center gap-6">
            <div className="w-16 h-16 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
              <Pickaxe className="w-8 h-8 text-white" />
            </div>
            <div>
              <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent mb-2">
                矿工控制台仪表板
              </h1>
              <p className="text-gray-400 flex items-center gap-2">
                <Sparkles className="w-4 h-4 text-amber-400" />
                欢迎回来，{user?.name || user?.email}！
                <span className="px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 text-xs border border-emerald-500/30">
                  在线
                </span>
              </p>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 快速统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5">
        {quickStats.map((stat, index) => (
          <StatCard key={index} stat={stat} index={index} />
        ))}
      </div>

      {/* 配额使用情况 - 玻璃态风格 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.4 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-4">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-yellow-500 to-amber-500 flex items-center justify-center">
              <Zap className="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">配额使用情况</h2>
              <p className="text-sm text-gray-500">Resource Quota Usage</p>
            </div>
          </div>

          <div className="space-y-4">
            <div className="flex justify-between text-sm">
              <span className="text-gray-400">已使用 / 总配额</span>
              <span className="font-semibold text-white">
                <span className="text-blue-400">{stats.usedQuota.toLocaleString()}</span>
                <span className="text-gray-500"> / </span>
                <span className="text-white">{stats.quota.toLocaleString()}</span>
              </span>
            </div>

            {/* 进度条 - 渐变风格 */}
            <div className="relative">
              <div className="w-full bg-slate-800 rounded-full h-3 overflow-hidden">
                <motion.div
                  initial={{ width: 0 }}
                  animate={{ width: `${Math.min(Number(quotaPercentage), 100)}%` }}
                  transition={{ duration: 1, delay: 0.5 }}
                  className="h-full rounded-full bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500"
                />
              </div>
              {/* 发光效果 */}
              <div
                className="absolute inset-0 rounded-full bg-gradient-to-r from-blue-500/20 via-purple-500/20 to-pink-500/20 blur-sm"
                style={{ width: `${Math.min(Number(quotaPercentage), 100)}%` }}
              />
            </div>

            <div className="flex items-center justify-between text-xs">
              <span className="text-gray-500">
                剩余 <span className="text-emerald-400 font-semibold">{((stats.quota - stats.usedQuota) / stats.quota * 100).toFixed(1)}%</span> 配额可用
              </span>
              <span className="text-gray-500">{quotaPercentage}%</span>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 快速操作 - 玻璃态卡片 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.5 }}
      >
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-indigo-500 to-purple-500 flex items-center justify-center">
            <Globe className="w-5 h-5 text-white" />
          </div>
          <h2 className="text-lg font-semibold text-white">快速操作</h2>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <QuickActionCard
            title="矿工设置"
            description="配置基本信息和参数"
            icon={<Settings className="w-5 h-5 text-white" />}
            path="/console/miner-settings"
            color="from-blue-500 to-cyan-500"
          />

          <QuickActionCard
            title="AI 提供商"
            description="管理 API 配置和密钥"
            icon={<Server className="w-5 h-5 text-white" />}
            path="/console/miner-ai-router-providers"
            color="from-emerald-500 to-teal-500"
          />

          <QuickActionCard
            title="性能监控"
            description="查看实时运行状态"
            icon={<BarChart3 className="w-5 h-5 text-white" />}
            path="/console/miner-performance"
            color="from-purple-500 to-pink-500"
          />
        </div>
      </motion.div>

      {/* 系统状态指示器 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.6 }}
        className="grid grid-cols-1 md:grid-cols-3 gap-4"
      >
        <GlassCard className="p-4 flex items-center gap-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
            <Cpu className="w-5 h-5 text-white" />
          </div>
          <div>
            <p className="text-sm text-gray-400">系统状态</p>
            <p className="text-sm font-semibold text-emerald-400 flex items-center gap-1">
              <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
              正常运行
            </p>
          </div>
        </GlassCard>

        <GlassCard className="p-4 flex items-center gap-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
            <Globe className="w-5 h-5 text-white" />
          </div>
          <div>
            <p className="text-sm text-gray-400">网络连接</p>
            <p className="text-sm font-semibold text-blue-400 flex items-center gap-1">
              <span className="w-2 h-2 rounded-full bg-blue-400 animate-pulse" />
              已连接
            </p>
          </div>
        </GlassCard>

        <GlassCard className="p-4 flex items-center gap-4">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
            <Activity className="w-5 h-5 text-white" />
          </div>
          <div>
            <p className="text-sm text-gray-400">API 响应</p>
            <p className="text-sm font-semibold text-purple-400">~245ms</p>
          </div>
        </GlassCard>
      </motion.div>
    </div>
  );
}
