import { useQuery } from '@tanstack/react-query';
import { useParams } from 'react-router-dom';
import { Star, TrendingUp, Clock, CheckCircle, AlertCircle, Award, Shield, Zap, Activity } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { getMinerReputation, getMinerReviews, MinerReputation, MinerReview } from '../api/minerReputationApi';
import { motion } from 'framer-motion';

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
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${accent} opacity-10 rounded-full blur-3xl group-hover:opacity-20 transition-opacity`} />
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

// 星级评分渲染
const renderStars = (rating: number) => (
  <div className="flex gap-1">
    {[1, 2, 3, 4, 5].map((star) => (
      <Star
        key={star}
        className={`w-5 h-5 ${
          star <= rating ? 'fill-amber-400 text-amber-400' : 'text-gray-600'
        }`}
      />
    ))}
  </div>
);

export function MinerReputationPage() {
  const { isZh } = useLanguage();
  const { minerId } = useParams<{ minerId: string }>();

  // 获取矿工声誉数据
  const { data: reputation, isLoading: reputationLoading } = useQuery({
    queryKey: ['miner-reputation', minerId],
    queryFn: () => getMinerReputation(minerId!),
    enabled: !!minerId,
    staleTime: 60 * 1000,
  });

  // 获取矿工评价
  const { data: reviews = [], isLoading: reviewsLoading } = useQuery({
    queryKey: ['miner-reviews', minerId],
    queryFn: () => getMinerReviews(minerId!, { limit: 20 }),
    enabled: !!minerId,
    staleTime: 60 * 1000,
  });

  const isLoading = reputationLoading || reviewsLoading;

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center animate-pulse">
            <Shield className="w-8 h-8 text-white" />
          </div>
          <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  if (!reputation) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <GlassCard className="p-12 text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-red-500 to-rose-500 flex items-center justify-center">
            <AlertCircle className="w-8 h-8 text-white" />
          </div>
          <p className="text-white text-lg mb-2">{isZh ? '未找到矿工信息' : 'Miner Not Found'}</p>
          <p className="text-gray-400">{isZh ? '请检查矿工ID是否正确' : 'Please check the miner ID'}</p>
        </GlassCard>
      </div>
    );
  }

  // 计算成功率
  const successRate = reputation.totalRequests > 0
    ? ((reputation.successfulRequests / reputation.totalRequests) * 100).toFixed(1)
    : '0.0';

  // 格式化时间
  const formatDate = (dateStr: string) => {
    const date = new Date(dateStr);
    return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  };

  return (
    <div className="w-full space-y-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-yellow-500 via-amber-500 to-orange-500 flex items-center justify-center shadow-lg shadow-amber-500/25">
              <Award className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                {isZh ? '矿工声誉详情' : 'Miner Reputation Details'}
              </h1>
              <p className="text-sm text-gray-400">
                {isZh ? '查看矿工的详细声誉和性能指标' : 'View detailed reputation and performance metrics'}
              </p>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 声誉概览卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '声誉分数' : 'Reputation'}
          value={reputation.reputationScore.toFixed(1)}
          subValue={isZh ? '总分100分' : 'Out of 100'}
          icon={<Award className="w-6 h-6 text-white" />}
          accent="from-blue-500 to-indigo-500"
          index={0}
        />
        <StatCard
          title={isZh ? '成功率' : 'Success Rate'}
          value={`${successRate}%`}
          subValue={`${reputation.successfulRequests.toLocaleString()} / ${reputation.totalRequests.toLocaleString()}`}
          icon={<CheckCircle className="w-6 h-6 text-white" />}
          accent="from-emerald-500 to-teal-500"
          index={1}
        />
        <StatCard
          title={isZh ? '响应时间' : 'Response Time'}
          value={`${reputation.avgResponseTime.toFixed(0)}ms`}
          subValue={isZh ? '平均响应' : 'Average'}
          icon={<Clock className="w-6 h-6 text-white" />}
          accent="from-purple-500 to-pink-500"
          index={2}
        />
        <StatCard
          title={isZh ? '在线率' : 'Uptime'}
          value={`${reputation.uptimePercentage.toFixed(1)}%`}
          subValue={isZh ? '服务可用性' : 'Availability'}
          icon={<TrendingUp className="w-6 h-6 text-white" />}
          accent="from-amber-500 to-orange-500"
          index={3}
        />
      </div>

      {/* 详细信息 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.4 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-indigo-500 to-purple-500 flex items-center justify-center">
              <Activity className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '详细信息' : 'Detailed Information'}</h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '钱包地址' : 'Wallet Address'}</h3>
              <p className="text-gray-300 font-mono text-sm break-all">{reputation.walletAddress}</p>
            </div>
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '矿工ID' : 'Miner ID'}</h3>
              <p className="text-gray-300 font-mono text-sm">{reputation.minerId}</p>
            </div>
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '总收益' : 'Total Earnings'}</h3>
              <p className="text-xl font-semibold text-emerald-400">${reputation.totalEarnings.toFixed(2)}</p>
            </div>
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '用户评分' : 'User Rating'}</h3>
              <div className="flex items-center gap-3">
                {renderStars(Math.round(reputation.avgRating))}
                <span className="text-white font-semibold">
                  {reputation.avgRating.toFixed(1)} ({reputation.reviewCount} {isZh ? '评价' : 'reviews'})
                </span>
              </div>
            </div>
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '最后活跃时间' : 'Last Active'}</h3>
              <p className="text-gray-300">{formatDate(reputation.lastActiveAt)}</p>
            </div>
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <h3 className="text-sm text-gray-400 mb-2">{isZh ? '注册时间' : 'Joined'}</h3>
              <p className="text-gray-300">{formatDate(reputation.createdAt)}</p>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 用户评价 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.5 }}
      >
        <GlassCard className="p-6">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-yellow-500 flex items-center justify-center">
              <Star className="w-5 h-5 text-white" />
            </div>
            <h2 className="text-lg font-semibold text-white">{isZh ? '用户评价' : 'User Reviews'} ({reviews.length})</h2>
          </div>

          {reviews.length === 0 ? (
            <div className="text-center py-12 text-gray-500">
              <Star className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无评价' : 'No reviews yet'}</p>
            </div>
          ) : (
            <div className="space-y-4">
              {reviews.map((review, index) => (
                <motion.div
                  key={review.id}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="p-4 rounded-xl bg-slate-800/30 border border-white/5 hover:border-white/10 transition-colors"
                >
                  <div className="flex items-start justify-between mb-3">
                    <div>
                      <div className="flex items-center gap-2 mb-2">
                        {renderStars(review.rating)}
                        <span className="text-sm text-gray-400">
                          {review.userName || (isZh ? '匿名用户' : 'Anonymous')}
                        </span>
                      </div>
                      <p className="text-sm text-gray-500">
                        {isZh ? '模型' : 'Model'}: <span className="font-mono text-gray-400">{review.modelUsed}</span> |{' '}
                        {isZh ? '响应时间' : 'Response time'}: <span className="text-emerald-400">{review.responseTime}ms</span>
                      </p>
                    </div>
                    <span className="text-xs text-gray-500">{formatDate(review.createdAt)}</span>
                  </div>
                  {review.comment && <p className="text-gray-300 mt-2">{review.comment}</p>}
                </motion.div>
              ))}
            </div>
          )}
        </GlassCard>
      </motion.div>
    </div>
  );
}
