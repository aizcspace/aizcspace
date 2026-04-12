import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  CreditCard,
  Check,
  X,
  Zap,
  Crown,
  Rocket,
  Shield,
  Clock,
  AlertCircle,
  Loader2,
  RefreshCw,
  Calendar,
  TrendingUp,
  Users,
  Server,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Progress } from '@/components/ui/progress';
import { Switch } from '@/components/ui/switch';
import { Label } from '@/components/ui/label';
import { useToast } from '@/hooks/use-toast';
import {
  fetchSubscription,
  fetchSubscriptionPlans,
  subscribe,
  cancelSubscription,
  type MinerSubscription,
  type SubscriptionPlan,
} from '../api/minerV2Api';
import { MinerLayout } from '../components/MinerLayout';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 套餐配置
const planIcons: Record<string, React.ReactNode> = {
  basic: <Zap className="w-6 h-6" />,
  pro: <Crown className="w-6 h-6" />,
  enterprise: <Rocket className="w-6 h-6" />,
};

const planColors: Record<string, { gradient: string; accent: string }> = {
  basic: { gradient: 'from-gray-500 to-slate-500', accent: 'text-slate-400' },
  pro: { gradient: 'from-purple-500 to-pink-500', accent: 'text-purple-400' },
  enterprise: { gradient: 'from-amber-500 to-orange-500', accent: 'text-amber-400' },
};

const planNames: Record<string, string> = {
  basic: '基础版',
  pro: '专业版',
  enterprise: '企业版',
};

// 状态样式
const statusStyles: Record<string, { bg: string; text: string; label: string }> = {
  active: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', label: '正常' },
  cancelled: { bg: 'bg-yellow-500/20', text: 'text-yellow-400', label: '已取消' },
  expired: { bg: 'bg-gray-500/20', text: 'text-gray-400', label: '已过期' },
  suspended: { bg: 'bg-red-500/20', text: 'text-red-400', label: '已暂停' },
};

export default function MinerSubscriptionPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isUpgradeDialogOpen, setIsUpgradeDialogOpen] = useState(false);
  const [isCancelDialogOpen, setIsCancelDialogOpen] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<SubscriptionPlan | null>(null);

  // 查询当前订阅
  const { data: subscription, isLoading: subLoading } = useQuery({
    queryKey: ['miner-subscription'],
    queryFn: fetchSubscription,
  });

  // 查询套餐列表
  const { data: plans = [], isLoading: plansLoading } = useQuery({
    queryKey: ['miner-subscription-plans'],
    queryFn: fetchSubscriptionPlans,
  });

  // 订阅
  const subscribeMutation = useMutation({
    mutationFn: ({ planId, autoRenew }: { planId: string; autoRenew: boolean }) =>
      subscribe(planId, autoRenew),
    onSuccess: () => {
      toast({ title: '订阅成功', description: '感谢您的订阅！' });
      setIsUpgradeDialogOpen(false);
      setSelectedPlan(null);
      queryClient.invalidateQueries({ queryKey: ['miner-subscription'] });
    },
    onError: (err: Error) => {
      toast({ title: '订阅失败', description: err.message, variant: 'destructive' });
    },
  });

  // 取消订阅
  const cancelMutation = useMutation({
    mutationFn: cancelSubscription,
    onSuccess: () => {
      toast({
        title: '取消成功',
        description: '您的订阅将在当前计费周期结束后停止',
      });
      setIsCancelDialogOpen(false);
      queryClient.invalidateQueries({ queryKey: ['miner-subscription'] });
    },
    onError: (err: Error) => {
      toast({ title: '取消失败', description: err.message, variant: 'destructive' });
    },
  });

  const handleSubscribe = () => {
    if (selectedPlan) {
      subscribeMutation.mutate({ planId: selectedPlan.id, autoRenew: true });
    }
  };

  const handleCancel = () => {
    cancelMutation.mutate();
  };

  // 计算进度
  const getUsagePercent = (used: number, max: number) => {
    if (!max) return 0;
    return Math.min((used / max) * 100, 100);
  };

  // 计算剩余天数
  const getRemainingDays = (endDate?: string) => {
    if (!endDate) return 0;
    const expiry = new Date(endDate);
    const now = new Date();
    const diff = expiry.getTime() - now.getTime();
    return Math.ceil(diff / (1000 * 60 * 60 * 24));
  };

  const currentPlan = subscription?.plan || 'basic';
  const statusStyle = statusStyles[subscription?.status || 'expired'];

  return (
    <MinerLayout>
    <div className="w-full space-y-6 p-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-cyan-500 via-blue-500 to-indigo-500 flex items-center justify-center shadow-lg shadow-blue-500/25">
                <CreditCard className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  订阅管理
                </h1>
                <p className="text-gray-400">
                  管理您的矿工服务订阅
                </p>
              </div>
            </div>
            {subscription?.status === 'active' && (
              <Button
                variant="outline"
                onClick={() => setIsCancelDialogOpen(true)}
              >
                <X className="w-4 h-4 mr-2" />
                取消订阅
              </Button>
            )}
          </div>
        </GlassCard>
      </motion.div>

      {/* 当前订阅状态 */}
      {subscription?.status === 'active' && (
        <GlassCard className="p-6">
          <div className="flex items-start justify-between mb-6">
            <div className="flex items-center gap-4">
              <div className={`w-14 h-14 rounded-2xl bg-gradient-to-br ${planColors[currentPlan].gradient} flex items-center justify-center`}>
                {planIcons[currentPlan]}
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <h2 className="text-xl font-bold text-white">
                    {planNames[currentPlan]}
                  </h2>
                  <span className={`px-2 py-0.5 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                    {statusStyle.label}
                  </span>
                </div>
                <p className="text-gray-400">
                  订阅到期：{new Date(subscription.end_date).toLocaleDateString('zh-CN')}（
                  <span className={getRemainingDays(subscription.end_date) < 7 ? 'text-yellow-400' : 'text-emerald-400'}>
                    还剩 {getRemainingDays(subscription.end_date)} 天
                  </span>
                  ）
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Switch
                checked={subscription.auto_renew}
                onCheckedChange={() => {}}
              />
              <Label className="text-gray-400">自动续费</Label>
            </div>
          </div>

          {/* 使用情况 */}
          <div className="space-y-4">
            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400">AI 账号</span>
                <span className="text-sm text-white">
                  {subscription.usage.accounts_used} / {subscription.features.max_accounts}
                </span>
              </div>
              <Progress
                value={getUsagePercent(subscription.usage.accounts_used, subscription.features.max_accounts)}
                className="h-2 bg-slate-800"
              />
            </div>

            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400">VM 实例</span>
                <span className="text-sm text-white">
                  {subscription.usage.vms_used} / {subscription.features.max_vms}
                </span>
              </div>
              <Progress
                value={getUsagePercent(subscription.usage.vms_used, subscription.features.max_vms)}
                className="h-2 bg-slate-800"
              />
            </div>

            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400">代理 IP</span>
                <span className="text-sm text-white">
                  {subscription.usage.proxies_used} / {subscription.features.max_proxies}
                </span>
              </div>
              <Progress
                value={getUsagePercent(subscription.usage.proxies_used, subscription.features.max_proxies)}
                className="h-2 bg-slate-800"
              />
            </div>
          </div>
        </GlassCard>
      )}

      {/* 套餐选择 */}
      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">选择套餐</h2>
          <p className="text-sm text-gray-500">按月付费，随时可升级或取消</p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {plansLoading ? (
            <div className="col-span-3 flex items-center justify-center h-64">
              <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
            </div>
          ) : !plans || plans.length === 0 ? (
            <div className="col-span-3 flex flex-col items-center justify-center h-64 text-center">
              <AlertCircle className="w-12 h-12 text-gray-500 mb-4" />
              <p className="text-gray-400">暂无套餐数据</p>
              <p className="text-sm text-gray-500 mt-1">请稍后刷新页面重试</p>
            </div>
          ) : plans.map((plan) => {
            const colors = planColors[plan.id];
            const isCurrent = currentPlan === plan.id && subscription?.status === 'active';
            return (
              <GlassCard
                key={plan.id}
                className={`p-6 ${isCurrent ? 'border-purple-500/50' : ''}`}
              >
                <div className="flex items-center gap-3 mb-4">
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${colors.gradient} flex items-center justify-center`}>
                    {planIcons[plan.id]}
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">{plan.name}</h3>
                    <p className="text-xs text-gray-500">{plan.description}</p>
                  </div>
                </div>

                <div className="mb-6">
                  <div className="flex items-baseline gap-1">
                    <span className="text-3xl font-bold text-white">
                      ${plan.price_monthly}
                    </span>
                    <span className="text-gray-400">/月</span>
                  </div>
                  <p className="text-sm text-gray-500">
                    年付 ${plan.price_yearly}/年 (省 {Math.round((1 - plan.price_yearly / (plan.price_monthly * 12)) * 100)}%)
                  </p>
                </div>

                <div className="space-y-3 mb-6">
                  <div className="flex items-center gap-2 text-sm">
                    <Users className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">{plan.features.max_accounts} 个 AI 账号</span>
                  </div>
                  <div className="flex items-center gap-2 text-sm">
                    <Server className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">{plan.features.max_vms} 个 VM 实例</span>
                  </div>
                  <div className="flex items-center gap-2 text-sm">
                    <Shield className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">{plan.features.max_proxies} 个代理 IP</span>
                  </div>
                  {plan.features.priority_support && (
                    <div className="flex items-center gap-2 text-sm">
                      <Zap className="w-4 h-4 text-amber-400" />
                      <span className="text-amber-400">优先技术支持</span>
                    </div>
                  )}
                  {plan.features.analytics_advanced && (
                    <div className="flex items-center gap-2 text-sm">
                      <TrendingUp className="w-4 h-4 text-blue-400" />
                      <span className="text-blue-400">高级数据分析</span>
                    </div>
                  )}
                </div>

                <Button
                  className={`w-full ${
                    isCurrent
                      ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/50'
                      : `bg-gradient-to-r ${colors.gradient}`
                  }`}
                  disabled={isCurrent}
                  onClick={() => {
                    setSelectedPlan(plan);
                    setIsUpgradeDialogOpen(true);
                  }}
                >
                  {isCurrent ? (
                    <>
                      <Check className="w-4 h-4 mr-2" />
                      当前套餐
                    </>
                  ) : (
                    currentPlan === 'basic' || !subscription || subscription.status !== 'active' ? '订阅' : '升级'
                  )}
                </Button>
              </GlassCard>
            );
          })}
        </div>
      </div>

      {/* 功能对比 */}
      <GlassCard className="p-6">
        <h2 className="text-lg font-semibold text-white mb-4">功能对比</h2>
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-white/10">
                <th className="text-left py-3 px-4 text-gray-400 font-normal">功能</th>
                <th className="text-center py-3 px-4 text-gray-400 font-normal">基础版</th>
                <th className="text-center py-3 px-4 text-purple-400 font-normal">专业版</th>
                <th className="text-center py-3 px-4 text-amber-400 font-normal">企业版</th>
              </tr>
            </thead>
            <tbody className="text-sm">
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">AI 账号数量</td>
                <td className="text-center py-3 px-4 text-gray-400">3</td>
                <td className="text-center py-3 px-4 text-white">10</td>
                <td className="text-center py-3 px-4 text-white">无限制</td>
              </tr>
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">VM 实例</td>
                <td className="text-center py-3 px-4 text-gray-400">2</td>
                <td className="text-center py-3 px-4 text-white">10</td>
                <td className="text-center py-3 px-4 text-white">50</td>
              </tr>
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">代理 IP</td>
                <td className="text-center py-3 px-4 text-gray-400">1</td>
                <td className="text-center py-3 px-4 text-white">5</td>
                <td className="text-center py-3 px-4 text-white">20</td>
              </tr>
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">GPU 支持</td>
                <td className="text-center py-3 px-4"><X className="w-4 h-4 text-gray-600 mx-auto" /></td>
                <td className="text-center py-3 px-4"><Check className="w-4 h-4 text-emerald-400 mx-auto" /></td>
                <td className="text-center py-3 px-4"><Check className="w-4 h-4 text-emerald-400 mx-auto" /></td>
              </tr>
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">高级数据分析</td>
                <td className="text-center py-3 px-4"><X className="w-4 h-4 text-gray-600 mx-auto" /></td>
                <td className="text-center py-3 px-4"><Check className="w-4 h-4 text-emerald-400 mx-auto" /></td>
                <td className="text-center py-3 px-4"><Check className="w-4 h-4 text-emerald-400 mx-auto" /></td>
              </tr>
              <tr className="border-b border-white/5">
                <td className="py-3 px-4 text-gray-300">优先技术支持</td>
                <td className="text-center py-3 px-4"><X className="w-4 h-4 text-gray-600 mx-auto" /></td>
                <td className="text-center py-3 px-4"><X className="w-4 h-4 text-gray-600 mx-auto" /></td>
                <td className="text-center py-3 px-4"><Check className="w-4 h-4 text-emerald-400 mx-auto" /></td>
              </tr>
            </tbody>
          </table>
        </div>
      </GlassCard>

      {/* 升级/订阅对话框 */}
      <Dialog open={isUpgradeDialogOpen} onOpenChange={setIsUpgradeDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Crown className="w-5 h-5 text-purple-400" />
              {currentPlan === 'basic' || !subscription || subscription.status !== 'active' ? '确认订阅' : '确认升级'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              您选择了 <strong>{selectedPlan?.name}</strong> 套餐
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="flex items-center justify-between p-4 rounded-lg bg-slate-800/50">
              <span className="text-gray-400">月付价格</span>
              <span className="text-2xl font-bold text-white">
                ${selectedPlan?.price_monthly}
              </span>
            </div>

            <div className="space-y-2">
              <div className="flex items-center gap-2 text-sm">
                <Check className="w-4 h-4 text-emerald-400" />
                <span className="text-gray-300">
                  {selectedPlan?.features.max_accounts} 个 AI 账号
                </span>
              </div>
              <div className="flex items-center gap-2 text-sm">
                <Check className="w-4 h-4 text-emerald-400" />
                <span className="text-gray-300">
                  {selectedPlan?.features.max_vms} 个 VM 实例
                </span>
              </div>
              <div className="flex items-center gap-2 text-sm">
                <Check className="w-4 h-4 text-emerald-400" />
                <span className="text-gray-300">
                  {selectedPlan?.features.max_proxies} 个代理 IP
                </span>
              </div>
            </div>

            <div className="p-3 rounded-lg bg-yellow-500/10 border border-yellow-500/20">
              <p className="text-xs text-yellow-400 flex items-start gap-2">
                <AlertCircle className="w-4 h-4 flex-shrink-0 mt-0.5" />
                订阅将立即生效，费用将从您的 AIT 余额中扣除。
                开启自动续费可在到期前自动扣款。
              </p>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setIsUpgradeDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSubscribe}
              disabled={subscribeMutation.isPending}
              className="bg-gradient-to-r from-purple-500 to-pink-500"
            >
              {subscribeMutation.isPending && <Loader2 className="w-4 h-4 animate-spin mr-2" />}
              {currentPlan === 'basic' || !subscription || subscription.status !== 'active' ? '确认订阅' : '确认升级'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 取消订阅对话框 */}
      <Dialog open={isCancelDialogOpen} onOpenChange={setIsCancelDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-red-400">
              <X className="w-5 h-5" />
              确认取消订阅
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              确定要取消订阅吗？
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="p-4 rounded-lg bg-slate-800/50">
              <p className="text-gray-300">
                取消订阅后，您仍可使用服务直到当前计费周期结束（
                {subscription?.end_date && new Date(subscription.end_date).toLocaleDateString('zh-CN')}
                ）。
              </p>
            </div>

            <div className="p-3 rounded-lg bg-yellow-500/10 border border-yellow-500/20">
              <p className="text-xs text-yellow-400 flex items-start gap-2">
                <AlertCircle className="w-4 h-4 flex-shrink-0 mt-0.5" />
                取消后如需恢复服务，需要重新订阅。
              </p>
            </div>
          </div>


          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCancelDialogOpen(false)}>
              保留订阅
            </Button>
            <Button
              variant="destructive"
              onClick={handleCancel}
              disabled={cancelMutation.isPending}
            >
              {cancelMutation.isPending && <Loader2 className="w-4 h-4 animate-spin mr-2" />}
              确认取消
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
    </MinerLayout>
  );
}
