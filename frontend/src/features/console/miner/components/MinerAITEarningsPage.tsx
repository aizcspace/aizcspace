import { useEffect, useMemo, useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Separator } from '../../../../components/ui/separator';
import { Loader2, TrendingUp, Coins, CalendarRange, RefreshCw, TrendingDown, DollarSign, Sparkles } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { earningsApi, EarningsSummary, EarningsDailyPoint, PayoutItem } from '../api/earningsApi';
import { motion } from 'framer-motion';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变统计卡片
const StatCard = ({ title, value, icon, accent, index }: {
  title: string;
  value: string | number;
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
      <div className="flex items-center gap-4 mb-4">
        <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg`}>
          {icon}
        </div>
        <div>
          <p className="text-sm text-gray-400">{title}</p>
          <p className="text-2xl font-bold text-white">{value}</p>
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

function formatNumber(n?: number, digits = 2) {
  if (typeof n !== 'number') return '—';
  return n.toLocaleString(undefined, { minimumFractionDigits: digits, maximumFractionDigits: digits });
}

export function MinerAITEarningsPage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [period, setPeriod] = useState<'day'|'week'|'month'>('month');
  const [summary, setSummary] = useState<EarningsSummary | null>(null);
  const [daily, setDaily] = useState<EarningsDailyPoint[]>([]);
  const [payouts, setPayouts] = useState<PayoutItem[]>([]);

  const refresh = async () => {
    setLoading(true);
    try {
      const [sum, d, p] = await Promise.all([
        earningsApi.getSummary(period),
        earningsApi.getDaily(period === 'day' ? 7 : (period === 'week' ? 14 : 30)),
        earningsApi.getPayouts()
      ]);
      setSummary(sum);
      setDaily(d);
      setPayouts(p);
    } catch (err) {
      console.error('加载收益失败:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { refresh(); }, [period]);

  const totalAIT = useMemo(() => summary?.total_ait ?? 0, [summary]);
  const totalUSD = useMemo(() => summary?.total_usd ?? undefined, [summary]);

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
              <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-green-500 via-emerald-500 to-teal-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
                <Coins className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? 'AIT 收益' : 'AIT Earnings'}
                </h1>
                <p className="text-sm text-gray-400">
                  {isZh ? '来自 AI-ROUTER-SERVICE 的结算统计' : 'Settlement stats from AI-ROUTER-SERVICE'}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-3">
              {/* 周期选择器 - 玻璃态 */}
              <div className="flex items-center gap-1 p-1 rounded-xl bg-slate-800/50 border border-white/10">
                {(['day', 'week', 'month'] as const).map((p) => (
                  <button
                    key={p}
                    onClick={() => setPeriod(p)}
                    className={`px-4 py-2 rounded-lg text-sm font-medium transition-all ${
                      period === p
                        ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white shadow-lg'
                        : 'text-gray-400 hover:text-white hover:bg-white/5'
                    }`}
                  >
                    {isZh ? (p === 'day' ? '日' : p === 'week' ? '周' : '月') : p.toUpperCase()}
                  </button>
                ))}
              </div>

              <Button
                variant="outline"
                onClick={refresh}
                disabled={loading}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              >
                {loading ? <Loader2 className="w-4 h-4 mr-2 animate-spin" /> : <RefreshCw className="w-4 h-4 mr-2" />}
                {isZh ? '刷新' : 'Refresh'}
              </Button>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid gap-4 md:grid-cols-3">
        <StatCard
          title={isZh ? '总 AIT 收益' : 'Total AIT'}
          value={`${formatNumber(totalAIT, 4)} AIT`}
          icon={<Coins className="w-5 h-5 text-white" />}
          accent="from-emerald-500 to-teal-500"
          index={0}
        />
        <StatCard
          title={isZh ? '总 USD 折算' : 'Total USD'}
          value={`$${formatNumber(totalUSD, 2)}`}
          icon={<DollarSign className="w-5 h-5 text-white" />}
          accent="from-blue-500 to-indigo-500"
          index={1}
        />
        <StatCard
          title={isZh ? '周期' : 'Period'}
          value={period.toUpperCase()}
          icon={<CalendarRange className="w-5 h-5 text-white" />}
          accent="from-purple-500 to-pink-500"
          index={2}
        />
      </div>

      {/* 每日趋势 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.3 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
              <TrendingUp className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '每日趋势' : 'Daily Trend'}</h2>
          </div>

          {daily.length > 0 ? (
            <div className="space-y-3">
              {daily.map((pt, index) => (
                <motion.div
                  key={pt.date}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="flex items-center justify-between p-3 rounded-xl bg-slate-800/30 border border-white/5 hover:border-white/10 transition-colors"
                >
                  <span className="text-gray-400 text-sm">{pt.date}</span>
                  <div className="flex items-center gap-2">
                    <Sparkles className="w-4 h-4 text-amber-400" />
                    <span className="font-mono text-emerald-400 font-semibold">{formatNumber(pt.ait, 4)} AIT</span>
                  </div>
                </motion.div>
              ))}
            </div>
          ) : (
            <div className="text-center py-12 text-gray-500">
              <TrendingDown className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无数据' : 'No data'}</p>
            </div>
          )}
        </GlassCard>
      </motion.div>

      {/* 结算记录 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.4 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
              <Coins className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '结算记录' : 'Payouts'}</h2>
          </div>

          {payouts.length > 0 ? (
            <div className="space-y-3">
              {payouts.map((p, index) => (
                <motion.div
                  key={p.id}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="flex items-center justify-between p-3 rounded-xl bg-slate-800/30 border border-white/5 hover:border-white/10 transition-colors"
                >
                  <div className="flex items-center gap-4">
                    <span className="text-gray-400 text-sm">{p.created_at}</span>
                    <span className={`px-2 py-1 rounded-full text-xs font-medium ${
                      p.status === 'completed' ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30' :
                      p.status === 'pending' ? 'bg-amber-500/20 text-amber-400 border border-amber-500/30' :
                      'bg-gray-500/20 text-gray-400 border border-gray-500/30'
                    }`}>
                      {p.status.toUpperCase()}
                    </span>
                  </div>
                  <span className="font-mono text-emerald-400 font-semibold">{formatNumber(p.amount_ait, 4)} AIT</span>
                </motion.div>
              ))}
            </div>
          ) : (
            <div className="text-center py-12 text-gray-500">
              <Coins className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无结算记录' : 'No payouts yet'}</p>
            </div>
          )}
        </GlassCard>
      </motion.div>

      {/* 提示信息 */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.5, delay: 0.5 }}
        className="text-xs text-gray-500 border-t border-white/10 pt-4"
      >
        {isZh ? '提示：数据由 AI-ROUTER-SERVICE 提供，具体端点通过网关代理 /api/ai-router。' : 'Hint: data provided by AI-ROUTER-SERVICE via gateway /api/ai-router.'}
      </motion.div>
    </div>
  );
}
