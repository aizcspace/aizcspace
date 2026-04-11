/**
 * WalletPage.tsx - 钱包页面 (优化版)
 * 第二轮迭代优化：性能提升、可访问性改进
 * TODO: 后端完成后移除模拟数据引用
 */

import { useState, useMemo, useCallback } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Wallet,
  ArrowUpRight,
  ArrowDownLeft,
  History,
  Copy,
  ExternalLink,
  Plus,
  TrendingUp,
  RefreshCw,
  ChevronRight,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';

import { apiClient } from '@/services/api';
import React from 'react';

// Types aligned with backend API
export interface WalletData {
  id?: string;
  address: string;
  chain: 'aptos' | 'ethereum' | 'solana';
  balance: number;
  symbol: string;
  usdValue: number;
  isPrimary: boolean;
}

export interface Transaction {
  id: string;
  type: 'send' | 'receive' | 'swap' | 'stake';
  amount: number;
  symbol: string;
  from: string;
  to: string;
  status: 'pending' | 'success' | 'failed';
  timestamp: string;
  hash: string;
}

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

// 玻璃态卡片组件 - 统一标准
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 状态徽章 - 使用 useMemo 优化
const StatusBadge = React.memo(({ status, type }: { status: string; type: 'wallet' | 'transaction' }) => {
  const config = useMemo(() => {
    const colors = {
      wallet: {
        active: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20',
        inactive: 'text-gray-400 bg-gray-500/10 border-gray-500/20',
      },
      transaction: {
        success: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20',
        pending: 'text-amber-400 bg-amber-500/10 border-amber-500/20',
        failed: 'text-red-400 bg-red-500/10 border-red-500/20',
      },
    };

    const labels = {
      wallet: { active: 'Active', inactive: 'Inactive' },
      transaction: { success: 'Success', pending: 'Pending', failed: 'Failed' },
    };

    return {
      colorClass: colors[type][status as keyof typeof colors[typeof type]] || (type === 'wallet' ? colors.wallet.inactive : colors.transaction.failed),
      label: labels[type][status as keyof typeof labels[typeof type]] || status,
    };
  }, [status, type]);

  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${config.colorClass}`}>
      <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
      {config.label}
    </span>
  );
});
StatusBadge.displayName = 'StatusBadge';

// 钱包卡片组件 - 使用 useCallback 优化
const WalletCard = React.memo(({ wallet, index }: { wallet: WalletData; index: number }) => {
  const { isZh } = useLanguage();
  const { toast } = useToast();

  const copyAddress = useCallback(() => {
    navigator.clipboard.writeText(wallet.address);
    toast({
      title: isZh ? '已复制' : 'Copied',
      description: isZh ? '钱包地址已复制到剪贴板' : 'Wallet address copied to clipboard',
    });
  }, [wallet.address, isZh, toast]);

  const chainConfig = useMemo(() => ({
    icons: {
      aptos: '🔷',
      ethereum: '💠',
      solana: '⚡',
    } as Record<string, string>,
    names: {
      aptos: 'Aptos',
      ethereum: 'Ethereum',
      solana: 'Solana',
    } as Record<string, string>,
  }), []);

  return (
    <FadeIn delay={index * 0.1}>
      <GlassCard className="p-6">
        <div className="absolute top-0 right-0 w-40 h-40 bg-gradient-to-br from-blue-500 to-purple-500 opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity" />

        <div className="flex items-start justify-between mb-4">
          <div className="flex items-center gap-3">
            <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-blue-500/25">
              <Wallet className="h-6 w-6 text-white" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-lg font-semibold text-white">{chainConfig.names[wallet.chain]}</h3>
                {wallet.isPrimary && (
                  <Badge variant="secondary" className="bg-blue-500/20 text-blue-400 border-0">
                    {isZh ? '主要' : 'Primary'}
                  </Badge>
                )}
              </div>
              <p className="text-sm text-gray-500">{chainConfig.icons[wallet.chain]} {wallet.symbol}</p>
            </div>
          </div>
          <StatusBadge status="active" type="wallet" />
        </div>

        <div className="mb-4">
          <div className="flex items-baseline gap-2">
            <span className="text-3xl font-bold text-white">
              {wallet.balance.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 4 })}
            </span>
            <span className="text-lg text-gray-400">{wallet.symbol}</span>
          </div>
          <p className="text-sm text-gray-500 mt-1">
            ≈ ${wallet.usdValue.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USD
          </p>
        </div>

        <div className="flex items-center gap-2 p-3 rounded-xl bg-white/5 border border-white/10">
          <code className="flex-1 text-xs text-gray-400 font-mono truncate">
            {wallet.address.slice(0, 10)}...{wallet.address.slice(-8)}
          </code>
          <Button
            variant="ghost"
            size="sm"
            className="h-8 w-8 p-0 text-gray-400 hover:text-white"
            onClick={copyAddress}
            aria-label={isZh ? '复制地址' : 'Copy address'}
          >
            <Copy className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="h-8 w-8 p-0 text-gray-400 hover:text-white"
            onClick={() => window.open(`https://explorer.aptoslabs.com/account/${wallet.address}`, '_blank')}
            aria-label={isZh ? '在浏览器中查看' : 'View in explorer'}
          >
            <ExternalLink className="h-4 w-4" />
          </Button>
        </div>

        <div className="flex gap-2 mt-4">
          <Button
            className="flex-1 rounded-xl bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white"
          >
            <ArrowDownLeft className="h-4 w-4 mr-2" />
            {isZh ? '充值' : 'Deposit'}
          </Button>
          <Button
            variant="outline"
            className="flex-1 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
          >
            <ArrowUpRight className="h-4 w-4 mr-2" />
            {isZh ? '提现' : 'Withdraw'}
          </Button>
        </div>
      </GlassCard>
    </FadeIn>
  );
});
WalletCard.displayName = 'WalletCard';

// 交易历史项组件 - 使用 useMemo 优化
const TransactionItem = React.memo(({ tx, index }: { tx: Transaction; index: number }) => {
  const { isZh } = useLanguage();

  const config = useMemo(() => {
    const typeIcons = {
      send: ArrowUpRight,
      receive: ArrowDownLeft,
      swap: RefreshCw,
      stake: TrendingUp,
    };

    const typeColors = {
      send: 'from-red-500 to-orange-500',
      receive: 'from-emerald-500 to-teal-500',
      swap: 'from-blue-500 to-purple-500',
      stake: 'from-amber-500 to-yellow-500',
    };

    const typeLabels = {
      send: isZh ? '发送' : 'Send',
      receive: isZh ? '接收' : 'Receive',
      swap: isZh ? '兑换' : 'Swap',
      stake: isZh ? '质押' : 'Stake',
    };

    return {
      Icon: typeIcons[tx.type] || ArrowUpRight,
      color: typeColors[tx.type] || 'from-blue-500 to-cyan-500',
      label: typeLabels[tx.type] || tx.type,
    };
  }, [tx.type, isZh]);

  const formatDate = useCallback((dateStr: string) => {
    const date = new Date(dateStr);
    return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }, [isZh]);

  const { Icon, color, label } = config;

  return (
    <div
      className="flex items-center gap-4 p-4 rounded-xl bg-white/5 border border-white/10 hover:bg-white/10 transition-colors"
    >
      <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${color} flex items-center justify-center shadow-lg`}>
        <Icon className="h-5 w-5 text-white" />
      </div>

      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <span className="font-medium text-white">{label}</span>
          <StatusBadge status={tx.status} type="transaction" />
        </div>
        <p className="text-sm text-gray-500 truncate">
          {isZh ? '至' : 'To'} {tx.to.slice(0, 6)}...{tx.to.slice(-4)}
        </p>
      </div>

      <div className="text-right">
        <p className={`font-medium ${tx.type === 'receive' ? 'text-emerald-400' : 'text-white'}`}>
          {tx.type === 'receive' ? '+' : '-'}{tx.amount.toLocaleString()} {tx.symbol}
        </p>
        <p className="text-xs text-gray-500">{formatDate(tx.timestamp)}</p>
      </div>
    </div>
  );
});
TransactionItem.displayName = 'TransactionItem';

// 主页面组件
export default function WalletPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState('wallets');
  const [showAddWallet, setShowAddWallet] = useState(false);

  // 使用 useMemo 缓存计算值
  const chainConfig = useMemo(() => ({
    icons: {
      aptos: '🔷',
      ethereum: '💠',
      solana: '⚡',
    } as Record<string, string>,
    names: {
      aptos: 'Aptos',
      ethereum: 'Ethereum',
      solana: 'Solana',
    } as Record<string, string>,
  }), []);

  // 真实 API 调用
  const { data: walletsData, isLoading: walletsLoading } = useQuery({
    queryKey: ['wallets'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/wallets');
      return res.data;
    },
  });

  // TODO: 后端暂无钱包交易历史接口，暂时使用空数组
  const transactionsData: { items: Transaction[] } | null = null;
  const transactionsLoading = false;

  const wallets: WalletData[] = (walletsData?.items || []).map((item: any) => ({
    id: item.id || '',
    address: item.address || '',
    chain: item.chain || 'aptos',
    balance: parseFloat(item.balance) || 0,
    symbol: item.symbol || 'AIZC',
    usdValue: parseFloat(item.usd_value || item.usdValue) || 0,
    isPrimary: item.is_primary || item.isPrimary || false,
  }));
  const transactions = transactionsData?.items || [];

  // 使用 useMemo 缓存计算值
  const totalBalance = useMemo(() =>
    wallets.reduce((sum, w) => sum + w.usdValue, 0),
  [wallets]);

  // 错误边界处理
  const handleError = useCallback((error: Error) => {
    console.error('Wallet page error:', error);
    toast({
      title: isZh ? '错误' : 'Error',
      description: isZh ? '加载钱包数据失败' : 'Failed to load wallet data',
      variant: 'destructive',
    });
  }, [isZh, toast]);

  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
              <Wallet className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                {isZh ? '钱包' : 'Wallet'}
              </h1>
              <p className="text-sm text-gray-500 mt-1">
                {isZh ? '管理您的多链资产' : 'Manage your multi-chain assets'}
              </p>
            </div>
          </div>
          <div className="flex gap-3">
            <Button
              onClick={() => setShowAddWallet(true)}
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
              aria-label={isZh ? '添加钱包' : 'Add wallet'}
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '添加钱包' : 'Add Wallet'}
            </Button>
          </div>
        </div>
      </FadeIn>

      {/* Total Balance Card */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-8">
          <div className="absolute top-0 right-0 w-60 h-60 bg-gradient-to-br from-blue-500 to-purple-500 opacity-10 rounded-full blur-3xl" />

          <div className="relative z-10">
            <p className="text-gray-400 text-sm mb-2">{isZh ? '总资产估值' : 'Total Balance'}</p>
            <div className="flex items-baseline gap-4">
              <span className="text-5xl font-bold text-white">
                ${totalBalance.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
              </span>
              <span className="text-emerald-400 text-sm flex items-center">
                <TrendingUp className="w-4 h-4 mr-1" />
                +2.5%
              </span>
            </div>
            <p className="text-gray-500 text-sm mt-2">
              {wallets.length} {isZh ? '个钱包' : 'wallets'} · {isZh ? '跨' : 'across'} 3 {isZh ? '条链' : 'chains'}
            </p>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Tabs */}
      <FadeIn delay={0.2}>
        <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
          <TabsList className="w-full bg-slate-900/50 border border-white/10 rounded-xl p-1">
            <TabsTrigger
              value="wallets"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <Wallet className="w-4 h-4 mr-2" />
              {isZh ? '钱包' : 'Wallets'}
            </TabsTrigger>
            <TabsTrigger
              value="history"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <History className="w-4 h-4 mr-2" />
              {isZh ? '交易历史' : 'History'}
            </TabsTrigger>
          </TabsList>

          <TabsContent value="wallets" className="mt-6">
            {walletsLoading ? (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {[1, 2, 3].map((i) => (
                  <GlassCard key={i} className="p-6">
                    <Skeleton className="h-32 bg-white/10" />
                  </GlassCard>
                ))}
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {wallets.map((wallet, index) => (
                  <WalletCard key={wallet.address} wallet={wallet} index={index} />
                ))}
              </div>
            )}
          </TabsContent>

          <TabsContent value="history" className="mt-6">
            <GlassCard className="p-6">
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
                    <History className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">{isZh ? '交易历史' : 'Transaction History'}</h3>
                    <p className="text-sm text-gray-500">{isZh ? '最近 5 笔交易' : 'Last 5 transactions'}</p>
                  </div>
                </div>
                <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                  {isZh ? '查看全部' : 'View All'}
                  <ChevronRight className="w-4 h-4 ml-2" />
                </Button>
              </div>

              <div className="space-y-3">
                {transactionsLoading ? (
                  [1, 2, 3, 4, 5].map((i) => (
                    <Skeleton key={i} className="h-20 bg-white/10" />
                  ))
                ) : (
                  transactions.slice(0, 5).map((tx, index) => (
                    <TransactionItem key={tx.id} tx={tx} index={index} />
                  ))
                )}
              </div>
            </GlassCard>
          </TabsContent>
        </Tabs>
      </FadeIn>

      {/* Add Wallet Dialog */}
      <Dialog open={showAddWallet} onOpenChange={setShowAddWallet}>
        <DialogContent className="max-w-md rounded-2xl bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? '添加钱包' : 'Add Wallet'}</DialogTitle>
            <DialogDescription className="text-gray-500">
              {isZh ? '选择要添加的区块链网络' : 'Select blockchain network to add'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3 mt-4">
            {['aptos', 'ethereum', 'solana'].map((chain) => (
              <Button
                key={chain}
                variant="outline"
                className="w-full justify-start rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-white h-14"
                onClick={() => {
                  toast({
                    title: isZh ? '开发中' : 'Coming Soon',
                    description: isZh ? '钱包连接功能即将上线' : 'Wallet connection coming soon',
                  });
                  setShowAddWallet(false);
                }}
                aria-label={`${isZh ? '添加' : 'Add'} ${chain}`}
              >
                <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center mr-3">
                  <Wallet className="h-4 w-4 text-white" />
                </div>
                <div className="text-left">
                  <p className="font-medium capitalize">{chain}</p>
                  <p className="text-xs text-gray-500">{isZh ? '点击连接' : 'Click to connect'}</p>
                </div>
              </Button>
            ))}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
