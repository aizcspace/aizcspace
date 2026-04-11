import { Wallet, RefreshCcw, TrendingUp, Lock, Coins, ArrowUpRight } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface StakeBalanceCardProps {
  balance?: any;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-emerald-500/5 via-green-500/5 to-teal-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function StakeBalanceCard({ balance }: StakeBalanceCardProps) {
  const { isZh } = useLanguage();

  const statItems = [
    {
      icon: Lock,
      label: isZh ? '质押AIZC' : 'Staked AIZC',
      sublabel: isZh ? '已锁定状态' : 'Locked Status',
      value: balance?.staked_value ?? '--',
      badge: isZh ? '已锁定' : 'Locked',
      accent: 'from-green-400 to-emerald-500',
      bgColor: 'bg-emerald-500/10',
      borderColor: 'border-emerald-500/30',
    },
    {
      icon: Coins,
      label: isZh ? '项目代币' : 'Project Token',
      sublabel: isZh ? '持有数量' : 'Holding Amount',
      value: balance?.account_crypto ?? '--',
      badge: isZh ? '持有量' : 'Holding',
      accent: 'from-orange-400 to-amber-500',
      bgColor: 'bg-amber-500/10',
      borderColor: 'border-amber-500/30',
    },
    {
      icon: TrendingUp,
      label: isZh ? '项目代币质押' : 'Project Staked',
      sublabel: isZh ? '质押进行中' : 'Staking in Progress',
      value: balance?.project_token_staked ?? '--',
      badge: isZh ? '质押中' : 'Staking',
      accent: 'from-red-400 to-pink-500',
      bgColor: 'bg-red-500/10',
      borderColor: 'border-red-500/30',
    },
    {
      icon: TrendingUp,
      label: isZh ? '融资' : 'Financing',
      sublabel: isZh ? '预期融资金额' : 'Expected Amount',
      value: balance?.expected_r2r ?? '--',
      badge: isZh ? '预期融资' : 'Expected',
      accent: 'from-indigo-400 to-purple-500',
      bgColor: 'bg-indigo-500/10',
      borderColor: 'border-indigo-500/30',
    },
  ];

  return (
    <GlassCard className="h-full" hover={false}>
      {/* Header */}
      <div className="p-5 border-b border-white/10 bg-gradient-to-r from-emerald-500/10 via-green-500/10 to-teal-500/10">
        <div className="flex items-center gap-3">
          <div className="p-2.5 bg-gradient-to-br from-emerald-500 to-green-600 rounded-xl shadow-lg">
            <Wallet className="w-6 h-6 text-white" />
          </div>
          <div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '质押与余额' : 'Stake & Balance'}</h2>
            <p className="text-xs text-gray-500">{isZh ? '项目代币与质押状态' : 'Project tokens and staking status'}</p>
          </div>
        </div>
      </div>

      <div className="p-5 space-y-5">
        {/* Balance Grid */}
        <div className="grid grid-cols-2 gap-3">
          <div className="p-4 bg-gradient-to-br from-blue-500/10 to-blue-600/5 rounded-xl border border-blue-500/20">
            <div className="flex items-center gap-2 mb-2">
              <div className="w-2 h-2 bg-blue-400 rounded-full" />
              <span className="text-sm font-medium text-gray-300">{isZh ? '余额' : 'Balance'}</span>
            </div>
            <div className="text-2xl font-bold text-white">{balance?.balance_token ?? '--'}</div>
            <div className="text-xs text-gray-500">{isZh ? '可用余额' : 'Available'}</div>
          </div>

          <div className="p-4 bg-gradient-to-br from-purple-500/10 to-purple-600/5 rounded-xl border border-purple-500/20">
            <div className="flex items-center gap-2 mb-2">
              <div className="w-2 h-2 bg-purple-400 rounded-full" />
              <span className="text-sm font-medium text-gray-300">AIZC</span>
            </div>
            <div className="text-2xl font-bold text-white">{balance?.account_token ?? '--'}</div>
            <div className="text-xs text-gray-500">{isZh ? '平台代币' : 'Platform Token'}</div>
          </div>
        </div>

        {/* Action Buttons */}
        <div className="grid grid-cols-2 gap-3">
          <Button
            size="sm"
            className="rounded-xl bg-gradient-to-r from-emerald-500 to-green-600 hover:from-emerald-600 hover:to-green-700 text-white shadow-lg shadow-emerald-500/25"
          >
            <ArrowUpRight className="w-4 h-4 mr-2" />
            {isZh ? '充值' : 'Top up'}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
          >
            <RefreshCcw className="w-4 h-4 mr-2" />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
        </div>

        {/* Staking Info */}
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 bg-gradient-to-r from-emerald-400 to-green-400 rounded-full" />
            <span className="text-sm font-medium text-white">{isZh ? '质押信息' : 'Staking Info'}</span>
          </div>

          <div className="space-y-2">
            {statItems.map((item, idx) => (
              <motion.div
                key={item.label}
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: idx * 0.1 }}
                className={`flex items-center justify-between p-3 rounded-xl border ${item.bgColor} ${item.borderColor} hover:bg-opacity-20 transition-all`}
              >
                <div className="flex items-center gap-3">
                  <div className={`p-2 bg-gradient-to-br ${item.accent} rounded-lg`}>
                    <item.icon className="w-4 h-4 text-white" />
                  </div>
                  <div>
                    <div className="text-sm font-medium text-gray-200">{item.label}</div>
                    <div className="text-xs text-gray-500">{item.sublabel}</div>
                  </div>
                </div>
                <div className="text-right">
                  <div className="text-lg font-bold text-white">{item.value}</div>
                  <Badge variant="outline" className={`text-xs ${item.bgColor} ${item.borderColor}`}>
                    {item.badge}
                  </Badge>
                </div>
              </motion.div>
            ))}
          </div>
        </div>
      </div>
    </GlassCard>
  );
}

export default StakeBalanceCard;
