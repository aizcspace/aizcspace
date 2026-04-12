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
  Calendar,
  Cpu,
  MemoryStick,
  HardDrive,
  Globe,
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
import { Slider } from '@/components/ui/slider';
import { useToast } from '@/hooks/use-toast';
import {
  fetchSubscription,
  fetchSubscriptionPlans,
  subscribe,
  cancelSubscription,
  type MinerSubscription,
  type SubscriptionPlan,
  type PodResourcesInput,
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

// Pod资源配置选项
interface PodResources {
  cpu: number;
  memory: number; // GB
  storage: number; // GB
  ipCount: number;
}

// 预配置套餐
const PRESET_CONFIGS: Record<string, PodResources> = {
  basic: { cpu: 2, memory: 4, storage: 50, ipCount: 1 },
  pro: { cpu: 4, memory: 8, storage: 100, ipCount: 3 },
  enterprise: { cpu: 8, memory: 16, storage: 200, ipCount: 10 },
};

// 单价配置
const UNIT_PRICES = {
  cpu: 5, // $/核/月
  memory: 3, // $/GB/月
  storage: 0.5, // $/GB/月
  ip: 10, // $/IP/月
};

export default function MinerSubscriptionPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isUpgradeDialogOpen, setIsUpgradeDialogOpen] = useState(false);
  const [isCancelDialogOpen, setIsCancelDialogOpen] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<SubscriptionPlan | null>(null);

  // 自定义资源配置
  const [customResources, setCustomResources] = useState<PodResources>({
    cpu: 2,
    memory: 4,
    storage: 50,
    ipCount: 1,
  });

  // 计算自定义配置价格
  const calculatePrice = (resources: PodResources) => {
    return (
      resources.cpu * UNIT_PRICES.cpu +
      resources.memory * UNIT_PRICES.memory +
      resources.storage * UNIT_PRICES.storage +
      resources.ipCount * UNIT_PRICES.ip
    );
  };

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
    mutationFn: ({ planId, resources, autoRenew }: { planId: string; resources: PodResourcesInput; autoRenew: boolean }) =>
      subscribe(planId, autoRenew, resources),
    onSuccess: () => {
      toast({ title: '订阅成功', description: '您的矿工服务已开通！' });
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
      const resources = selectedPlan.id === 'custom'
        ? customResources
        : PRESET_CONFIGS[selectedPlan.id];
      subscribeMutation.mutate({
        planId: selectedPlan.id,
        resources,
        autoRenew: true
      });
    }
  };

  const handleCancel = () => {
    cancelMutation.mutate();
  };

  const handleSelectPlan = (plan: SubscriptionPlan) => {
    setSelectedPlan(plan);
    if (plan.id !== 'custom' && PRESET_CONFIGS[plan.id]) {
      setCustomResources(PRESET_CONFIGS[plan.id]);
    }
    setIsUpgradeDialogOpen(true);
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

  // 构建显示用的套餐列表（添加自定义配置选项）
  const displayPlans = [
    ...plans,
    {
      id: 'custom',
      name: '自定义配置',
      description: '根据需求灵活配置资源',
      price_monthly: calculatePrice(customResources),
      price_yearly: calculatePrice(customResources) * 10, // 年付优惠
      resources: {
        cpu: customResources.cpu,
        memory: customResources.memory,
        storage: customResources.storage,
        ip_count: customResources.ipCount,
      },
      is_custom: true,
    },
  ];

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
                  配置您的 Pod 资源和住宅 IP，按实际使用量付费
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
              <div className={`w-14 h-14 rounded-2xl bg-gradient-to-br ${planColors[currentPlan]?.gradient || 'from-blue-500 to-purple-500'} flex items-center justify-center`}>
                {planIcons[currentPlan] || <Server className="w-6 h-6" />}
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <h2 className="text-xl font-bold text-white">
                    {planNames[currentPlan] || '自定义配置'}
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

          {/* 资源使用情况 */}
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="bg-slate-800/50 rounded-xl p-4">
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400 flex items-center gap-1">
                  <Cpu className="w-4 h-4" /> CPU
                </span>
                <span className="text-sm text-white">
                  {subscription.resources?.cpu || 0} 核
                </span>
              </div>
              <Progress value={75} className="h-2 bg-slate-700" />
            </div>

            <div className="bg-slate-800/50 rounded-xl p-4">
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400 flex items-center gap-1">
                  <MemoryStick className="w-4 h-4" /> 内存
                </span>
                <span className="text-sm text-white">
                  {subscription.resources?.memory || 0} GB
                </span>
              </div>
              <Progress value={60} className="h-2 bg-slate-700" />
            </div>

            <div className="bg-slate-800/50 rounded-xl p-4">
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400 flex items-center gap-1">
                  <HardDrive className="w-4 h-4" /> 存储
                </span>
                <span className="text-sm text-white">
                  {subscription.resources?.storage || 0} GB
                </span>
              </div>
              <Progress value={45} className="h-2 bg-slate-700" />
            </div>

            <div className="bg-slate-800/50 rounded-xl p-4">
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-gray-400 flex items-center gap-1">
                  <Globe className="w-4 h-4" /> 住宅IP
                </span>
                <span className="text-sm text-white">
                  {subscription.resources?.ip_count || 0} 个
                </span>
              </div>
              <Progress value={30} className="h-2 bg-slate-700" />
            </div>
          </div>
        </GlassCard>
      )}

      {/* 套餐选择 */}
      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">选择配置</h2>
          <p className="text-sm text-gray-500">基于 Pod 资源和住宅 IP 数量计费</p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {plansLoading ? (
            <div className="col-span-4 flex items-center justify-center h-64">
              <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
            </div>
          ) : displayPlans.map((plan) => {
            const colors = planColors[plan.id] || { gradient: 'from-blue-500 to-purple-500', accent: 'text-blue-400' };
            const isCurrent = currentPlan === plan.id && subscription?.status === 'active';
            const isCustom = plan.id === 'custom';
            const price = isCustom ? calculatePrice(customResources) : plan.price_monthly;

            return (
              <GlassCard
                key={plan.id}
                className={`p-6 ${isCurrent ? 'border-purple-500/50' : ''} ${isCustom ? 'border-dashed border-blue-500/30' : ''}`}
              >
                <div className="flex items-center gap-3 mb-4">
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${colors.gradient} flex items-center justify-center`}>
                    {planIcons[plan.id] || <Server className="w-5 h-5" />}
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">{plan.name}</h3>
                    <p className="text-xs text-gray-500">{plan.description}</p>
                  </div>
                </div>

                <div className="mb-6">
                  <div className="flex items-baseline gap-1">
                    <span className="text-3xl font-bold text-white">
                      ${price.toFixed(0)}
                    </span>
                    <span className="text-gray-400">/月</span>
                  </div>
                  {!isCustom && (
                    <p className="text-sm text-gray-500">
                      年付 ${plan.price_yearly}/年 (省 {Math.round((1 - plan.price_yearly / (plan.price_monthly * 12)) * 100)}%)
                    </p>
                  )}
                </div>

                <div className="space-y-3 mb-6">
                  <div className="flex items-center gap-2 text-sm">
                    <Cpu className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">
                      {isCustom ? (
                        <span className="text-blue-400">{customResources.cpu} 核 CPU</span>
                      ) : (
                        `${plan.resources?.cpu || PRESET_CONFIGS[plan.id]?.cpu || 0} 核 CPU`
                      )}
                    </span>
                  </div>
                  <div className="flex items-center gap-2 text-sm">
                    <MemoryStick className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">
                      {isCustom ? (
                        <span className="text-blue-400">{customResources.memory} GB 内存</span>
                      ) : (
                        `${plan.resources?.memory || PRESET_CONFIGS[plan.id]?.memory || 0} GB 内存`
                      )}
                    </span>
                  </div>
                  <div className="flex items-center gap-2 text-sm">
                    <HardDrive className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">
                      {isCustom ? (
                        <span className="text-blue-400">{customResources.storage} GB 存储</span>
                      ) : (
                        `${plan.resources?.storage || PRESET_CONFIGS[plan.id]?.storage || 0} GB 存储`
                      )}
                    </span>
                  </div>
                  <div className="flex items-center gap-2 text-sm">
                    <Globe className="w-4 h-4 text-gray-400" />
                    <span className="text-gray-300">
                      {isCustom ? (
                        <span className="text-blue-400">{customResources.ipCount} 个住宅IP</span>
                      ) : (
                        `${plan.resources?.ip_count || PRESET_CONFIGS[plan.id]?.ipCount || 0} 个住宅IP`
                      )}
                    </span>
                  </div>
                </div>

                {isCustom && (
                  <div className="space-y-3 mb-4 p-3 bg-slate-800/50 rounded-lg">
                    <div>
                      <div className="flex justify-between text-xs mb-1">
                        <span className="text-gray-400">CPU</span>
                        <span className="text-white">{customResources.cpu} 核</span>
                      </div>
                      <Slider
                        value={[customResources.cpu]}
                        onValueChange={([v]) => setCustomResources(r => ({ ...r, cpu: v }))}
                        min={1}
                        max={16}
                        step={1}
                      />
                    </div>
                    <div>
                      <div className="flex justify-between text-xs mb-1">
                        <span className="text-gray-400">内存</span>
                        <span className="text-white">{customResources.memory} GB</span>
                      </div>
                      <Slider
                        value={[customResources.memory]}
                        onValueChange={([v]) => setCustomResources(r => ({ ...r, memory: v }))}
                        min={2}
                        max={32}
                        step={2}
                      />
                    </div>
                    <div>
                      <div className="flex justify-between text-xs mb-1">
                        <span className="text-gray-400">住宅IP</span>
                        <span className="text-white">{customResources.ipCount} 个</span>
                      </div>
                      <Slider
                        value={[customResources.ipCount]}
                        onValueChange={([v]) => setCustomResources(r => ({ ...r, ipCount: v }))}
                        min={1}
                        max={20}
                        step={1}
                      />
                    </div>
                  </div>
                )}

                <Button
                  className={`w-full ${
                    isCurrent
                      ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/50'
                      : `bg-gradient-to-r ${colors.gradient}`
                  }`}
                  disabled={isCurrent}
                  onClick={() => handleSelectPlan(plan as SubscriptionPlan)}
                >
                  {isCurrent ? (
                    <>
                      <Check className="w-4 h-4 mr-2" />
                      当前配置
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

      {/* 价格说明 */}
      <GlassCard className="p-6">
        <h2 className="text-lg font-semibold text-white mb-4">计费说明</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div className="flex items-center gap-3 p-4 bg-slate-800/30 rounded-xl">
            <Cpu className="w-8 h-8 text-blue-400" />
            <div>
              <p className="text-lg font-bold text-white">${UNIT_PRICES.cpu}/核</p>
              <p className="text-xs text-gray-500">每月每核 CPU</p>
            </div>
          </div>
          <div className="flex items-center gap-3 p-4 bg-slate-800/30 rounded-xl">
            <MemoryStick className="w-8 h-8 text-purple-400" />
            <div>
              <p className="text-lg font-bold text-white">${UNIT_PRICES.memory}/GB</p>
              <p className="text-xs text-gray-500">每月每GB内存</p>
            </div>
          </div>
          <div className="flex items-center gap-3 p-4 bg-slate-800/30 rounded-xl">
            <HardDrive className="w-8 h-8 text-green-400" />
            <div>
              <p className="text-lg font-bold text-white">${UNIT_PRICES.storage}/GB</p>
              <p className="text-xs text-gray-500">每月每GB存储</p>
            </div>
          </div>
          <div className="flex items-center gap-3 p-4 bg-slate-800/30 rounded-xl">
            <Globe className="w-8 h-8 text-amber-400" />
            <div>
              <p className="text-lg font-bold text-white">${UNIT_PRICES.ip}/个</p>
              <p className="text-xs text-gray-500">每月每个住宅IP</p>
            </div>
          </div>
        </div>
        <p className="text-xs text-gray-500 mt-4">
          * 按实际配置计费，可随时升级或降级。费用从AIT余额中扣除。
        </p>
      </GlassCard>

      {/* 升级/订阅对话框 */}
      <Dialog open={isUpgradeDialogOpen} onOpenChange={setIsUpgradeDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white max-w-lg">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Crown className="w-5 h-5 text-purple-400" />
              {currentPlan === 'basic' || !subscription || subscription.status !== 'active' ? '确认订阅' : '确认升级'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              您选择了 <strong>{selectedPlan?.name}</strong> 配置
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="grid grid-cols-2 gap-3">
              <div className="flex items-center gap-2 p-3 bg-slate-800/50 rounded-lg">
                <Cpu className="w-4 h-4 text-blue-400" />
                <span className="text-sm">{customResources.cpu} 核 CPU</span>
              </div>
              <div className="flex items-center gap-2 p-3 bg-slate-800/50 rounded-lg">
                <MemoryStick className="w-4 h-4 text-purple-400" />
                <span className="text-sm">{customResources.memory} GB 内存</span>
              </div>
              <div className="flex items-center gap-2 p-3 bg-slate-800/50 rounded-lg">
                <HardDrive className="w-4 h-4 text-green-400" />
                <span className="text-sm">{customResources.storage} GB 存储</span>
              </div>
              <div className="flex items-center gap-2 p-3 bg-slate-800/50 rounded-lg">
                <Globe className="w-4 h-4 text-amber-400" />
                <span className="text-sm">{customResources.ipCount} 个住宅IP</span>
              </div>
            </div>

            <div className="flex items-center justify-between p-4 rounded-lg bg-gradient-to-r from-purple-500/20 to-pink-500/20 border border-purple-500/30">
              <span className="text-gray-300">月付价格</span>
              <span className="text-2xl font-bold text-white">
                ${calculatePrice(customResources).toFixed(0)}
              </span>
            </div>

            <div className="p-3 rounded-lg bg-yellow-500/10 border border-yellow-500/20">
              <p className="text-xs text-yellow-400 flex items-start gap-2">
                <AlertCircle className="w-4 h-4 flex-shrink-0 mt-0.5" />
                订阅将立即生效，费用将从您的 AIT 余额中扣除。Pod将在1-2分钟内创建完成。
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
                取消后如需恢复服务，需要重新订阅。Pod实例将被删除。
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
