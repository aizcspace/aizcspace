import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { DollarSign, TrendingUp, Activity, Clock, Download, Sparkles, Coins, BarChart3, Zap } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { WithdrawModal } from './WithdrawModal';
import { motion } from 'framer-motion';

// 使用环境变量配置API地址
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api';
const API_BASE = `${API_BASE_URL}/v2/miner/earnings`;

interface EarningsSummary {
  total_requests: number;
  total_tokens: number;
  total_earnings_usd: number;
  total_earnings_ait: number;
  paid_ait: number;
  pending_ait: number;
  first_earning_at?: string;
  last_earning_at?: string;
}

interface ModelEarnings {
  model_name: string;
  request_count: number;
  total_tokens: number;
  total_earnings_usd: number;
  total_earnings_ait: number;
  avg_earnings_per_request: number;
  last_used_at: string;
}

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
  value: string;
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
        {subValue && (
          <span className="px-2 py-1 rounded-full bg-white/10 text-xs text-gray-400 border border-white/10">
            {subValue}
          </span>
        )}
      </div>
      <p className="text-sm text-gray-400 mb-1">{title}</p>
      <p className="text-2xl font-bold text-white">{value}</p>
    </GlassCard>
  </motion.div>
);

export function MinerEarningsDashboard() {
  const { isZh } = useLanguage();
  const [showWithdrawModal, setShowWithdrawModal] = useState(false);

  // 获取收益汇总
  const { data: summary, isLoading: summaryLoading } = useQuery<EarningsSummary>({
    queryKey: ['miner-earnings-summary'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/summary`, {
        credentials: 'include',
      });
      const json = await res.json();
      return json.data;
    },
  });

  // 获取按模型统计
  const { data: modelEarnings = [], isLoading: modelsLoading } = useQuery<ModelEarnings[]>({
    queryKey: ['miner-earnings-by-model'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/by-model`, {
        credentials: 'include',
      });
      const json = await res.json();
      return json.data;
    },
  });

  const formatNumber = (num: number) => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(2)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(2)}K`;
    return num.toFixed(2);
  };

  if (summaryLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center animate-pulse">
            <Coins className="w-8 h-8 text-white" />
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
              <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-emerald-500 via-teal-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
                <Coins className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? '收益统计' : 'Earnings Statistics'}
                </h1>
                <p className="text-sm text-gray-400">
                  {isZh ? '查看您的挖矿收益和统计信息' : 'View your mining earnings and statistics'}
                </p>
              </div>
            </div>

            {summary && summary.pending_ait > 0 && (
              <motion.button
                onClick={() => setShowWithdrawModal(true)}
                className="flex items-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-500 text-white font-semibold shadow-lg shadow-emerald-500/25 hover:shadow-xl transition-all"
                whileHover={{ scale: 1.02 }}
                whileTap={{ scale: 0.98 }}
              >
                <Download className="w-5 h-5" />
                {isZh ? `提现 ${formatNumber(summary.pending_ait)} AIT` : `Withdraw ${formatNumber(summary.pending_ait)} AIT`}
              </motion.button>
            )}
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '总收益 (AIT)' : 'Total Earnings (AIT)'}
          value={`${formatNumber(summary?.total_earnings_ait || 0)} AIT`}
          icon={<DollarSign className="w-5 h-5 text-white" />}
          accent="from-emerald-500 to-teal-500"
          index={0}
        />
        <StatCard
          title={isZh ? '待支付' : 'Pending'}
          value={`${formatNumber(summary?.pending_ait || 0)} AIT`}
          subValue="Pending"
          icon={<Clock className="w-5 h-5 text-white" />}
          accent="from-amber-500 to-orange-500"
          index={1}
        />
        <StatCard
          title={isZh ? '总请求数' : 'Total Requests'}
          value={formatNumber(summary?.total_requests || 0)}
          icon={<Activity className="w-5 h-5 text-white" />}
          accent="from-blue-500 to-indigo-500"
          index={2}
        />
        <StatCard
          title={isZh ? '总Tokens' : 'Total Tokens'}
          value={formatNumber(summary?.total_tokens || 0)}
          icon={<TrendingUp className="w-5 h-5 text-white" />}
          accent="from-purple-500 to-pink-500"
          index={3}
        />
      </div>

      {/* 按模型统计表格 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.4 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
              <BarChart3 className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '按模型统计' : 'Earnings by Model'}</h2>
          </div>

          {modelsLoading ? (
            <div className="text-center py-12 text-gray-400">
              <div className="w-12 h-12 mx-auto mb-4 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center animate-pulse">
                <Zap className="w-6 h-6 text-white" />
              </div>
              <p>{isZh ? '加载中...' : 'Loading...'}</p>
            </div>
          ) : modelEarnings.length === 0 ? (
            <div className="text-center py-12 text-gray-400">
              <Coins className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无收益记录' : 'No earnings yet'}</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-white/10">
                    <th className="text-left py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '模型' : 'Model'}</th>
                    <th className="text-right py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '请求数' : 'Requests'}</th>
                    <th className="text-right py-3 px-4 text-sm font-medium text-gray-400">{isZh ? 'Tokens' : 'Tokens'}</th>
                    <th className="text-right py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '收益(AIT)' : 'Earnings(AIT)'}</th>
                    <th className="text-right py-3 px-4 text-sm font-medium text-gray-400">{isZh ? '平均/次' : 'Avg/Req'}</th>
                  </tr>
                </thead>
                <tbody>
                  {modelEarnings.map((model, index) => (
                    <motion.tr
                      key={index}
                      initial={{ opacity: 0, x: -20 }}
                      animate={{ opacity: 1, x: 0 }}
                      transition={{ duration: 0.3, delay: index * 0.05 }}
                      className="border-b border-white/5 hover:bg-white/5 transition-colors"
                    >
                      <td className="py-4 px-4 font-medium text-white">{model.model_name}</td>
                      <td className="py-4 px-4 text-right text-gray-400">{model.request_count.toLocaleString()}</td>
                      <td className="py-4 px-4 text-right text-gray-400">{formatNumber(model.total_tokens)}</td>
                      <td className="py-4 px-4 text-right font-semibold text-emerald-400">
                        {formatNumber(model.total_earnings_ait)}
                      </td>
                      <td className="py-4 px-4 text-right text-gray-500">
                        {model.avg_earnings_per_request.toFixed(2)}
                      </td>
                    </motion.tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </GlassCard>
      </motion.div>

      {/* 提现弹窗 */}
      <WithdrawModal
        isOpen={showWithdrawModal}
        onClose={() => setShowWithdrawModal(false)}
      />
    </div>
  );
}
