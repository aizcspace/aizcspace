import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  CreditCard,
  TrendingUp,
  TrendingDown,
  DollarSign,
  Calendar,
  ArrowRight,
  Zap,
  Server,
  Cpu,
  HardDrive,
  Wallet,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface UsageStats {
  compute: { used: number; total: number; unit: string };
  storage: { used: number; total: number; unit: string };
  bandwidth: { used: number; total: number; unit: string };
}

interface BillingSummary {
  currentBalance: number;
  currentMonthCost: number;
  lastMonthCost: number;
  projectedCost: number;
  discount: number;
}

interface BillingOverviewProps {
  summary?: BillingSummary;
  stats?: UsageStats;
}

export function BillingOverview({
  summary = {
    currentBalance: 1250.00,
    currentMonthCost: 485.50,
    lastMonthCost: 420.00,
    projectedCost: 520.00,
    discount: 15,
  },
  stats = {
    compute: { used: 750, total: 1000, unit: 'hours' },
    storage: { used: 450, total: 500, unit: 'GB' },
    bandwidth: { used: 2.5, total: 10, unit: 'TB' },
  },
}: BillingOverviewProps) {
  const { isZh } = useLanguage();
  const [selectedPeriod, setSelectedPeriod] = useState<'month' | 'quarter' | 'year'>('month');

  const costChange = ((summary.currentMonthCost - summary.lastMonthCost) / summary.lastMonthCost) * 100;

  const usageItems = [
    {
      icon: Cpu,
      name: isZh ? '计算资源' : 'Compute',
      ...stats.compute,
      color: 'from-blue-500 to-cyan-500',
    },
    {
      icon: HardDrive,
      name: isZh ? '存储空间' : 'Storage',
      ...stats.storage,
      color: 'from-purple-500 to-pink-500',
    },
    {
      icon: Zap,
      name: isZh ? '网络带宽' : 'Bandwidth',
      ...stats.bandwidth,
      color: 'from-amber-500 to-orange-500',
    },
  ];

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '计费概览' : 'Billing Overview'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '查看您的账户余额和使用情况' : 'View your account balance and usage'}
            </p>
          </div>
          <div className="flex gap-2">
            {(['month', 'quarter', 'year'] as const).map((period) => (
              <Button
                key={period}
                variant={selectedPeriod === period ? 'default' : 'outline'}
                size="sm"
                onClick={() => setSelectedPeriod(period)}
                className={cn(
                  selectedPeriod === period
                    ? 'bg-gradient-to-r from-blue-500 to-purple-500'
                    : 'border-slate-700 text-slate-300 hover:bg-slate-800'
                )}
              >
                {isZh
                  ? period === 'month' ? '本月' : period === 'quarter' ? '本季' : '本年'
                  : period === 'month' ? 'Month' : period === 'quarter' ? 'Quarter' : 'Year'}
              </Button>
            ))}
          </div>
        </div>
      </FadeIn>

      {/* Balance Card */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-6">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            {/* Current Balance */}
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-slate-400">
                <Wallet className="w-4 h-4" />
                <span className="text-sm">{isZh ? '当前余额' : 'Current Balance'}</span>
              </div>
              <div className="text-3xl font-bold text-white">
                ${summary.currentBalance.toFixed(2)}
              </div>
              <Button size="sm" className="bg-gradient-to-r from-emerald-500 to-teal-500">
                <DollarSign className="w-4 h-4 mr-1" />
                {isZh ? '充值' : 'Recharge'}
              </Button>
            </div>

            {/* Current Month Cost */}
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-slate-400">
                <Calendar className="w-4 h-4" />
                <span className="text-sm">{isZh ? '本月消费' : 'This Month'}</span>
              </div>
              <div className="text-3xl font-bold text-white">
                ${summary.currentMonthCost.toFixed(2)}
              </div>
              <div className="flex items-center gap-1 text-sm">
                {costChange >= 0 ? (
                  <>
                    <TrendingUp className="w-4 h-4 text-red-400" />
                    <span className="text-red-400">+{costChange.toFixed(1)}%</span>
                  </>
                ) : (
                  <>
                    <TrendingDown className="w-4 h-4 text-emerald-400" />
                    <span className="text-emerald-400">{costChange.toFixed(1)}%</span>
                  </>
                )}
                <span className="text-slate-500">{isZh ? '较上月' : 'vs last month'}</span>
              </div>
            </div>

            {/* Projected Cost */}
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-slate-400">
                <TrendingUp className="w-4 h-4" />
                <span className="text-sm">{isZh ? '预计消费' : 'Projected'}</span>
              </div>
              <div className="text-3xl font-bold text-white">
                ${summary.projectedCost.toFixed(2)}
              </div>
              <Badge variant="secondary" className="bg-amber-500/10 text-amber-400">
                {isZh ? '基于当前使用率' : 'Based on current usage'}
              </Badge>
            </div>

            {/* Discount */}
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-slate-400">
                <CreditCard className="w-4 h-4" />
                <span className="text-sm">{isZh ? '当前折扣' : 'Current Discount'}</span>
              </div>
              <div className="text-3xl font-bold text-white">
                {summary.discount}%
              </div>
              <Badge variant="secondary" className="bg-emerald-500/10 text-emerald-400">
                {isZh ? 'VIP 会员' : 'VIP Member'}
              </Badge>
            </div>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Usage Stats */}
      <FadeIn delay={0.2}>
        <h2 className="text-lg font-semibold text-white mb-4">
          {isZh ? '资源使用' : 'Resource Usage'}
        </h2>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          {usageItems.map((item) => {
            const percentage = (item.used / item.total) * 100;
            return (
              <GlassCard key={item.name} className="p-5">
                <div className="flex items-center gap-3 mb-4">
                  <div className={cn(
                    'w-10 h-10 rounded-lg bg-gradient-to-br flex items-center justify-center',
                    item.color
                  )}>
                    <item.icon className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <p className="text-slate-400 text-sm">{item.name}</p>
                    <p className="text-white font-semibold">
                      {item.used} / {item.total} {item.unit}
                    </p>
                  </div>
                </div>
                <Progress
                  value={percentage}
                  className="h-2 bg-slate-700"
                />
                <div className="flex justify-between mt-2 text-xs">
                  <span className="text-slate-500">{percentage.toFixed(1)}%</span>
                  <span className={cn(
                    percentage > 80 ? 'text-red-400' : 'text-emerald-400'
                  )}>
                    {percentage > 80
                      ? (isZh ? '即将超限' : 'Near limit')
                      : (isZh ? '正常' : 'Normal')}
                  </span>
                </div>
              </GlassCard>
            );
          })}
        </div>
      </FadeIn>

      {/* Quick Actions */}
      <FadeIn delay={0.3}>
        <h2 className="text-lg font-semibold text-white mb-4">
          {isZh ? '快捷操作' : 'Quick Actions'}
        </h2>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {[
            {
              icon: DollarSign,
              title: isZh ? '充值账户' : 'Recharge Account',
              desc: isZh ? '添加资金到您的账户' : 'Add funds to your account',
              color: 'from-emerald-500 to-teal-500',
            },
            {
              icon: Server,
              title: isZh ? '查看详情' : 'View Details',
              desc: isZh ? '查看详细使用明细' : 'View detailed usage breakdown',
              color: 'from-blue-500 to-cyan-500',
            },
            {
              icon: CreditCard,
              title: isZh ? '支付方式' : 'Payment Methods',
              desc: isZh ? '管理您的支付方式' : 'Manage your payment methods',
              color: 'from-purple-500 to-pink-500',
            },
            {
              icon: Calendar,
              title: isZh ? '历史账单' : 'Billing History',
              desc: isZh ? '查看过往账单记录' : 'View past billing records',
              color: 'from-amber-500 to-orange-500',
            },
          ].map((action) => (
            <GlassCard key={action.title} className="p-5 cursor-pointer" hover>
              <div className="flex items-start justify-between">
                <div className={cn(
                  'w-10 h-10 rounded-lg bg-gradient-to-br flex items-center justify-center',
                  action.color
                )}>
                  <action.icon className="w-5 h-5 text-white" />
                </div>
                <ArrowRight className="w-4 h-4 text-slate-500 group-hover:text-white transition-colors" />
              </div>
              <h3 className="text-white font-medium mt-3">{action.title}</h3>
              <p className="text-slate-400 text-sm mt-1">{action.desc}</p>
            </GlassCard>
          ))}
        </div>
      </FadeIn>
    </div>
  );
}

export default BillingOverview;
