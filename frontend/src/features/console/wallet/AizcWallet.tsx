/**
 * AIZC 钱包余额显示组件 - 现代科技风格
 */

import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { motion } from 'framer-motion';
import {
  Wallet,
  TrendingUp,
  TrendingDown,
  ArrowUpRight,
  ArrowDownLeft,
  RefreshCw,
  ChevronRight,
  Coins,
  Sparkles,
} from 'lucide-react';

import { usePageVisible } from '@/hooks/usePageVisible';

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

// 状态徽章
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

export function AizcWalletBalance() {
  const isVisible = usePageVisible();
  const { data, isLoading, refetch, isRefetching } = useQuery({
    queryKey: ['aizc-balance'],
    queryFn: async () => {
      const res = await fetch('/api/v1/billing/wallets/balance');
      if (!res.ok) throw new Error('Failed to fetch balance');
      return res.json();
    },
    enabled: isVisible,
    refetchInterval: 5000, // 每5秒刷新，保证实时性
  });

  const balance = parseFloat(data?.balance || 0);

  if (isLoading) {
    return (
      <GlassCard className="p-6">
        <div className="flex items-center gap-3 mb-6">
          <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center shadow-lg">
            <Wallet className="h-6 w-6 text-white" />
          </div>
          <div>
            <h3 className="text-lg font-semibold text-white">AIZC 余额</h3>
            <p className="text-sm text-gray-500">实时更新</p>
          </div>
        </div>
        <Skeleton className="h-16 w-full bg-white/10" />
      </GlassCard>
    );
  }

  return (
    <FadeIn>
      <GlassCard className="p-6">
        {/* 渐变背景装饰 */}
        <div className="absolute top-0 right-0 w-40 h-40 bg-gradient-to-br from-blue-500 to-purple-500 opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity" />

        <div className="flex items-start justify-between mb-6">
          <div className="flex items-center gap-3">
            <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-blue-500/25">
              <Wallet className="h-6 w-6 text-white" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-white">AIZC 余额</h3>
              <p className="text-sm text-gray-500">实时更新</p>
            </div>
          </div>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => refetch()}
            disabled={isRefetching}
            className="rounded-xl text-gray-400 hover:text-white hover:bg-white/10"
          >
            <RefreshCw className={`h-4 w-4 ${isRefetching ? 'animate-spin' : ''}`} />
          </Button>
        </div>

        {/* 主余额显示 */}
        <div className="mb-6">
          <div className="flex items-baseline gap-3">
            <span className="text-4xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
              {balance.toLocaleString()}
            </span>
            <span className="text-xl text-gray-400">AIZC</span>
          </div>
          <div className="flex items-center gap-2 mt-2">
            <Coins className="h-4 w-4 text-amber-400" />
            <span className="text-sm text-gray-400">
              ≈ ${(balance * 0.05).toFixed(2)} USD
            </span>
            <StatusBadge status="实时" color="text-emerald-400 bg-emerald-500/10 border-emerald-500/20" />
          </div>
        </div>

        {/* 操作按钮 */}
        <div className="grid grid-cols-2 gap-3">
          <Button
            asChild
            className="rounded-xl bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white shadow-lg shadow-emerald-500/25 transition-all duration-300"
          >
            <Link to="/wallet/deposit">
              <ArrowDownLeft className="h-4 w-4 mr-2" />
              充值
            </Link>
          </Button>
          <Button
            asChild
            variant="outline"
            className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 hover:border-white/20 text-gray-300 transition-all duration-300"
          >
            <Link to="/wallet/withdraw">
              <ArrowUpRight className="h-4 w-4 mr-2" />
              提现
            </Link>
          </Button>
        </div>
      </GlassCard>
    </FadeIn>
  );
}

/**
 * AIZC 交易历史组件 - 现代科技风格
 */
export function AizcTransactionHistory() {
  const { data, isLoading } = useQuery({
    queryKey: ['aizc-transactions'],
    queryFn: async () => {
      const res = await fetch('/api/v1/billing/transactions?limit=10');
      if (!res.ok) throw new Error('Failed to fetch transactions');
      return res.json();
    },
  });

  const transactions = data?.transactions || [];

  const transactionTypeLabels: Record<string, string> = {
    deposit: '充值',
    withdraw: '提现',
    workspace_deduct: '工作空间扣费',
    workspace_refund: '工作空间退款',
    workspace_creation: '创建工作空间',
    workspace_usage: '工作空间使用',
    market_purchase: '市场购买',
    market_sale: '市场销售',
    forum_reward: '论坛打赏',
    salary: '薪资',
    refund: '退款',
  };

  const transactionTypeColors: Record<string, { bg: string; icon: string; text: string }> = {
    deposit: { bg: 'from-emerald-500/20 to-teal-500/20', icon: 'from-emerald-500 to-teal-500', text: 'text-emerald-400' },
    withdraw: { bg: 'from-red-500/20 to-pink-500/20', icon: 'from-red-500 to-pink-500', text: 'text-red-400' },
    workspace_deduct: { bg: 'from-blue-500/20 to-indigo-500/20', icon: 'from-blue-500 to-indigo-500', text: 'text-blue-400' },
    workspace_refund: { bg: 'from-emerald-500/20 to-teal-500/20', icon: 'from-emerald-500 to-teal-500', text: 'text-emerald-400' },
    workspace_creation: { bg: 'from-purple-500/20 to-pink-500/20', icon: 'from-purple-500 to-pink-500', text: 'text-purple-400' },
    workspace_usage: { bg: 'from-amber-500/20 to-orange-500/20', icon: 'from-amber-500 to-orange-500', text: 'text-amber-400' },
    market_purchase: { bg: 'from-red-500/20 to-pink-500/20', icon: 'from-red-500 to-pink-500', text: 'text-red-400' },
    market_sale: { bg: 'from-emerald-500/20 to-teal-500/20', icon: 'from-emerald-500 to-teal-500', text: 'text-emerald-400' },
    forum_reward: { bg: 'from-pink-500/20 to-rose-500/20', icon: 'from-pink-500 to-rose-500', text: 'text-pink-400' },
    salary: { bg: 'from-emerald-500/20 to-teal-500/20', icon: 'from-emerald-500 to-teal-500', text: 'text-emerald-400' },
    refund: { bg: 'from-emerald-500/20 to-teal-500/20', icon: 'from-emerald-500 to-teal-500', text: 'text-emerald-400' },
  };

  if (isLoading) {
    return (
      <GlassCard className="p-6">
        <div className="flex items-center gap-3 mb-6">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center shadow-lg">
            <Sparkles className="h-5 w-5 text-white" />
          </div>
          <h3 className="text-lg font-semibold text-white">最近交易</h3>
        </div>
        <div className="space-y-3">
          {[...Array(5)].map((_, i) => (
            <Skeleton key={i} className="h-16 w-full bg-white/10" />
          ))}
        </div>
      </GlassCard>
    );
  }

  return (
    <FadeIn delay={0.1}>
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center shadow-lg shadow-amber-500/25">
              <Sparkles className="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-white">最近交易</h3>
              <p className="text-sm text-gray-500">最近 10 笔交易记录</p>
            </div>
          </div>
          {transactions.length > 0 && (
            <Button
              asChild
              variant="ghost"
              size="sm"
              className="text-gray-400 hover:text-white hover:bg-white/5"
            >
              <Link to="/wallet/transactions">
                查看全部
                <ChevronRight className="w-4 h-4 ml-1" />
              </Link>
            </Button>
          )}
        </div>

        {transactions.length === 0 ? (
          <div className="text-center py-12 text-gray-500">
            <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-gray-500/20 to-gray-600/20 flex items-center justify-center">
              <Sparkles className="w-8 h-8 text-gray-500" />
            </div>
            <p>暂无交易记录</p>
            <p className="text-sm text-gray-600 mt-1">开始您的第一笔交易</p>
          </div>
        ) : (
          <div className="space-y-3">
            {transactions.map((tx: any, index: number) => {
              const isIncome = ['deposit', 'market_sale', 'salary', 'refund', 'workspace_refund'].includes(tx.transaction_type);
              const amount = parseFloat(tx.amount);
              const colors = transactionTypeColors[tx.transaction_type] || {
                bg: 'from-gray-500/20 to-gray-600/20',
                icon: 'from-gray-500 to-gray-600',
                text: 'text-gray-400',
              };

              return (
                <div
                  key={tx.transaction_id}
                  className="group flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10 hover:border-white/20 hover:bg-white/10 transition-all duration-300 cursor-pointer"
                >
                  <div className="flex items-center gap-4">
                    <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${colors.bg} flex items-center justify-center`}>
                      <div className={`w-6 h-6 rounded-lg bg-gradient-to-br ${colors.icon} flex items-center justify-center`}>
                        {isIncome ? (
                          <TrendingUp className="h-3.5 w-3.5 text-white" />
                        ) : (
                          <TrendingDown className="h-3.5 w-3.5 text-white" />
                        )}
                      </div>
                    </div>
                    <div>
                      <div className="font-medium text-white group-hover:text-blue-400 transition-colors">
                        {transactionTypeLabels[tx.transaction_type] || tx.transaction_type}
                      </div>
                      <div className="text-xs text-gray-500">
                        {new Date(tx.created_at).toLocaleString('zh-CN')}
                      </div>
                      {tx.description && (
                        <div className="text-xs text-gray-500 truncate max-w-[200px]">
                          {tx.description}
                        </div>
                      )}
                    </div>
                  </div>
                  <div className={`text-lg font-bold ${isIncome ? 'text-emerald-400' : 'text-red-400'}`}>
                    {isIncome ? '+' : '-'}{amount.toFixed(2)}
                    <span className="text-sm font-normal text-gray-500 ml-1">AIZC</span>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </GlassCard>
    </FadeIn>
  );
}

/**
 * AIZC 支出统计组件 - 现代科技风格
 */
export function AizcSpendingStats({ period = '30d' }: { period?: '7d' | '30d' | '1y' }) {
  const { data, isLoading } = useQuery({
    queryKey: ['aizc-spending', period],
    queryFn: async () => {
      const res = await fetch(`/api/v1/billing/statistics?period=${period}`);
      if (!res.ok) throw new Error('Failed to fetch stats');
      return res.json();
    },
  });

  const stats = data?.stats || {};
  const periodLabels = {
    '7d': '最近7天',
    '30d': '最近30天',
    '1y': '最近一年'
  };

  const statItems = [
    { label: '工作空间', value: parseFloat(stats.workspace_spending || 0), icon: 'from-blue-500 to-indigo-500' },
    { label: '市场购买', value: parseFloat(stats.market_spending || 0), icon: 'from-purple-500 to-pink-500' },
    { label: '论坛打赏', value: parseFloat(stats.forum_rewards || 0), icon: 'from-pink-500 to-rose-500' },
    { label: '总支出', value: parseFloat(stats.total_spending || 0), icon: 'from-red-500 to-orange-500', isTotal: true },
  ];

  if (isLoading) {
    return (
      <GlassCard className="p-6">
        <div className="flex items-center gap-3 mb-6">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
            <BarChart3 className="h-5 w-5 text-white" />
          </div>
          <h3 className="text-lg font-semibold text-white">支出统计</h3>
        </div>
        <div className="grid grid-cols-2 gap-4">
          {[...Array(4)].map((_, i) => (
            <Skeleton key={i} className="h-20 w-full bg-white/10" />
          ))}
        </div>
      </GlassCard>
    );
  }

  return (
    <FadeIn delay={0.2}>
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
              <BarChart3 className="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-white">支出统计</h3>
              <p className="text-sm text-gray-500">{periodLabels[period]}</p>
            </div>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4">
          {statItems.map((item) => (
            <div
              key={item.label}
              className={`p-4 rounded-xl border ${item.isTotal ? 'border-red-500/20 bg-red-500/5' : 'border-white/10 bg-white/5'} hover:border-white/20 transition-all duration-300`}
            >
              <div className="flex items-center gap-2 mb-2">
                <div className={`w-2 h-2 rounded-full bg-gradient-to-r ${item.icon}`} />
                <span className="text-sm text-gray-400">{item.label}</span>
              </div>
              <div className={`text-xl font-bold ${item.isTotal ? 'text-red-400' : 'text-white'}`}>
                {item.value.toFixed(2)}
                <span className="text-sm font-normal text-gray-500 ml-1">AIZC</span>
              </div>
            </div>
          ))}
        </div>
      </GlassCard>
    </FadeIn>
  );
}

// 导入 BarChart3
import { BarChart3 } from 'lucide-react';
