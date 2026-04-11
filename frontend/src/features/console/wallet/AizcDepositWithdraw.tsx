/**
 * AIZC 充值/提现页面 - 现代科技风格
 */

import React, { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useToast } from '@/hooks/use-toast';
import { useWallet } from '@/hooks/useWallet';
import { motion } from 'framer-motion';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Loader2,
  Wallet,
  CreditCard,
  Info,
  ArrowDownLeft,
  ArrowUpRight,
  ChevronRight,
  Sparkles,
  Shield,
  Clock,
  Coins,
  CheckCircle2,
} from 'lucide-react';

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

// KPI 卡片组件
const KpiCard = ({ label, value, icon: Icon, accent, delay = 0 }: { label: string; value: string; icon: any; accent: string; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay }}
  >
    <GlassCard className="p-4">
      <div className={`absolute top-0 right-0 w-20 h-20 bg-gradient-to-br ${accent} opacity-5 rounded-full blur-2xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-center gap-3">
        <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg`}>
          <Icon className="h-5 w-5 text-white" />
        </div>
        <div>
          <p className="text-xs text-gray-400">{label}</p>
          <p className="text-lg font-bold text-white">{value}</p>
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

export function AizcDepositPage() {
  const [amount, setAmount] = useState('');
  const [paymentMethod, setPaymentMethod] = useState('aptos');
  const { toast } = useToast();
  const { connected, address, connect } = useWallet();
  const queryClient = useQueryClient();

  const depositMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch('/api/v1/billing/wallets/deposit', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          amount: parseFloat(amount),
          payment_method: paymentMethod,
          wallet_address: address,
        }),
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.detail || '充值失败');
      }

      return res.json();
    },
    onSuccess: (data) => {
      toast({
        title: '充值成功！',
        description: `已充值 ${amount} AIZC`,
      });
      queryClient.invalidateQueries({ queryKey: ['aizc-balance'] });
      setAmount('');
    },
    onError: (error: Error) => {
      toast({
        title: '充值失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!connected) {
      toast({
        title: '请先连接钱包',
        variant: 'destructive',
      });
      return;
    }

    const amountNum = parseFloat(amount);
    if (isNaN(amountNum) || amountNum <= 0) {
      toast({
        title: '请输入有效金额',
        variant: 'destructive',
      });
      return;
    }

    depositMutation.mutate();
  };

  const presetAmounts = [100, 500, 1000, 5000];

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="container py-8 px-4">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-emerald-500 via-teal-500 to-cyan-500 shadow-lg shadow-emerald-500/25">
                <ArrowDownLeft className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  充值 AIZC
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  使用 Aptos 钱包充值 AIZC 代币
                </p>
              </div>
            </div>
          </div>
        </FadeIn>

        {/* KPI Cards */}
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
          <KpiCard label="汇率" value="$0.05" icon={Coins} accent="from-blue-500 to-cyan-500" delay={0.1} />
          <KpiCard label="Gas 费" value="~0.001 APT" icon={Sparkles} accent="from-purple-500 to-pink-500" delay={0.2} />
          <KpiCard label="处理时间" value="即时" icon={Clock} accent="from-amber-500 to-orange-500" delay={0.3} />
          <KpiCard label="安全等级" value="高" icon={Shield} accent="from-emerald-500 to-teal-500" delay={0.4} />
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* 主充值表单 */}
          <div className="lg:col-span-2">
            <FadeIn delay={0.2}>
              <GlassCard className="p-6">
                <div className="flex items-center gap-3 mb-6">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
                    <ArrowDownLeft className="h-5 w-5 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">充值金额</h3>
                    <p className="text-sm text-gray-500">选择或输入充值金额</p>
                  </div>
                </div>

                <form onSubmit={handleSubmit} className="space-y-6">
                  {/* 钱包连接状态 */}
                  {!connected ? (
                    <Alert className="border-amber-500/20 bg-amber-500/5">
                      <Wallet className="h-4 w-4 text-amber-400" />
                      <AlertDescription className="flex items-center justify-between">
                        <span className="text-amber-200">请先连接 Aptos 钱包</span>
                        <Button
                          size="sm"
                          onClick={connect}
                          className="rounded-lg bg-gradient-to-r from-amber-500 to-orange-500 text-white"
                        >
                          连接钱包
                        </Button>
                      </AlertDescription>
                    </Alert>
                  ) : (
                    <Alert className="border-emerald-500/20 bg-emerald-500/5">
                      <CheckCircle2 className="h-4 w-4 text-emerald-400" />
                      <AlertDescription className="text-emerald-200">
                        已连接钱包: <code className="text-xs bg-emerald-500/20 px-2 py-1 rounded">{address?.slice(0, 6)}...{address?.slice(-4)}</code>
                      </AlertDescription>
                    </Alert>
                  )}

                  {/* 快速选择金额 */}
                  <div className="space-y-2">
                    <Label className="text-gray-300">快速选择</Label>
                    <div className="grid grid-cols-4 gap-2">
                      {presetAmounts.map((preset) => (
                        <Button
                          key={preset}
                          type="button"
                          variant={amount === preset.toString() ? 'default' : 'outline'}
                          onClick={() => setAmount(preset.toString())}
                          className={`rounded-xl transition-all duration-300 ${
                            amount === preset.toString()
                              ? 'bg-gradient-to-r from-emerald-500 to-teal-500 text-white border-transparent'
                              : 'border-white/10 bg-white/5 hover:bg-white/10 text-gray-300'
                          }`}
                        >
                          {preset}
                        </Button>
                      ))}
                    </div>
                  </div>

                  {/* 自定义金额 */}
                  <div className="space-y-2">
                    <Label htmlFor="amount" className="text-gray-300">自定义金额</Label>
                    <div className="relative">
                      <Input
                        id="amount"
                        type="number"
                        placeholder="输入充值金额"
                        value={amount}
                        onChange={(e) => setAmount(e.target.value)}
                        min="0"
                        step="0.01"
                        className="h-12 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-emerald-500/50 focus:ring-emerald-500/20"
                      />
                      <span className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-400 font-medium">
                        AIZC
                      </span>
                    </div>
                  </div>

                  {/* 支付方式 */}
                  <div className="space-y-2">
                    <Label className="text-gray-300">支付方式</Label>
                    <RadioGroup value={paymentMethod} onValueChange={setPaymentMethod} className="space-y-2">
                      <div className={`flex items-center space-x-3 p-4 rounded-xl border transition-all duration-300 cursor-pointer ${
                        paymentMethod === 'aptos'
                          ? 'border-emerald-500/50 bg-emerald-500/10'
                          : 'border-white/10 bg-white/5 hover:border-white/20'
                      }`}>
                        <RadioGroupItem value="aptos" id="aptos" />
                        <Label htmlFor="aptos" className="flex-1 cursor-pointer flex items-center gap-3">
                          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                            <Wallet className="h-5 w-5 text-white" />
                          </div>
                          <div>
                            <div className="font-medium text-white">Aptos 钱包支付</div>
                            <p className="text-xs text-gray-500">使用 APT 代币支付</p>
                          </div>
                        </Label>
                      </div>

                      <div className="flex items-center space-x-3 p-4 rounded-xl border border-white/10 bg-white/5 opacity-50">
                        <RadioGroupItem value="card" id="card" disabled />
                        <Label htmlFor="card" className="flex-1 flex items-center gap-3">
                          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-gray-500 to-gray-600 flex items-center justify-center">
                            <CreditCard className="h-5 w-5 text-white" />
                          </div>
                          <div>
                            <div className="font-medium text-gray-400">信用卡支付</div>
                            <p className="text-xs text-gray-500">即将推出</p>
                          </div>
                        </Label>
                      </div>
                    </RadioGroup>
                  </div>

                  {/* 费用预估 */}
                  {amount && parseFloat(amount) > 0 && (
                    <Alert className="border-blue-500/20 bg-blue-500/5">
                      <Info className="h-4 w-4 text-blue-400" />
                      <AlertDescription>
                        <div className="space-y-2 text-sm">
                          <div className="flex justify-between">
                            <span className="text-gray-400">充值金额:</span>
                            <span className="font-medium text-white">{parseFloat(amount).toFixed(2)} AIZC</span>
                          </div>
                          <div className="flex justify-between">
                            <span className="text-gray-400">汇率:</span>
                            <span className="font-medium text-white">1 AIZC = $0.05 USD</span>
                          </div>
                          <div className="flex justify-between">
                            <span className="text-gray-400">需支付:</span>
                            <span className="font-medium text-emerald-400">${(parseFloat(amount) * 0.05).toFixed(2)} USD</span>
                          </div>
                          <div className="flex justify-between text-gray-500">
                            <span>Gas 费:</span>
                            <span>~ 0.001 APT</span>
                          </div>
                          <div className="border-t border-white/10 pt-2 mt-2">
                            <div className="flex justify-between">
                              <span className="text-gray-300">实际到账:</span>
                              <span className="font-bold text-white text-lg">{parseFloat(amount).toFixed(2)} AIZC</span>
                            </div>
                          </div>
                        </div>
                      </AlertDescription>
                    </Alert>
                  )}

                  {/* 提交按钮 */}
                  <Button
                    type="submit"
                    className="w-full h-12 rounded-xl bg-gradient-to-r from-emerald-500 via-teal-500 to-cyan-500 hover:from-emerald-600 hover:via-teal-600 hover:to-cyan-600 text-white shadow-lg shadow-emerald-500/25 transition-all duration-300"
                    disabled={!connected || depositMutation.isPending || !amount || parseFloat(amount) <= 0}
                  >
                    {depositMutation.isPending && <Loader2 className="h-5 w-5 mr-2 animate-spin" />}
                    确认充值
                  </Button>
                </form>
              </GlassCard>
            </FadeIn>
          </div>

          {/* 侧边栏信息 */}
          <div className="space-y-4">
            <FadeIn delay={0.3}>
              <GlassCard className="p-6">
                <div className="flex items-center gap-3 mb-4">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
                    <Sparkles className="h-5 w-5 text-white" />
                  </div>
                  <h3 className="text-lg font-semibold text-white">充值说明</h3>
                </div>
                <div className="space-y-4 text-sm">
                  {[
                    { step: '1', title: '连接钱包', desc: '使用 Petra Wallet 连接到平台', color: 'from-blue-500 to-cyan-500' },
                    { step: '2', title: '输入金额', desc: '选择或输入充值金额', color: 'from-purple-500 to-pink-500' },
                    { step: '3', title: '确认支付', desc: '在钱包中确认交易', color: 'from-amber-500 to-orange-500' },
                    { step: '4', title: '等待确认', desc: '区块链确认后 AIZC 即时到账', color: 'from-emerald-500 to-teal-500' },
                  ].map((item) => (
                    <div
                      key={item.step}
                      className="flex gap-3"
                    >
                      <div className={`w-6 h-6 rounded-lg bg-gradient-to-br ${item.color} flex items-center justify-center text-xs font-bold text-white flex-shrink-0`}>
                        {item.step}
                      </div>
                      <div>
                        <h4 className="font-medium text-white">{item.title}</h4>
                        <p className="text-xs text-gray-500">{item.desc}</p>
                      </div>
                    </div>
                  ))}
                </div>
              </GlassCard>
            </FadeIn>

            <FadeIn delay={0.5}>
              <GlassCard className="p-6">
                <div className="flex items-center gap-3 mb-4">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
                    <Coins className="h-5 w-5 text-white" />
                  </div>
                  <h3 className="text-lg font-semibold text-white">汇率信息</h3>
                </div>
                <div className="space-y-3 text-sm">
                  <div className="flex items-center justify-between p-3 rounded-xl bg-white/5 border border-white/10">
                    <div className="flex items-center gap-2">
                      <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                        <span className="text-xs font-bold text-white">AIZC</span>
                      </div>
                      <span className="text-gray-400">AIZC</span>
                    </div>
                    <span className="font-medium text-white">$0.05 USD</span>
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-xl bg-white/5 border border-white/10">
                    <div className="flex items-center gap-2">
                      <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                        <span className="text-xs font-bold text-white">APT</span>
                      </div>
                      <span className="text-gray-400">APT</span>
                    </div>
                    <span className="font-medium text-white">$10.00 USD</span>
                  </div>
                  <p className="text-xs text-gray-500 text-center pt-2">
                    汇率每分钟更新
                  </p>
                </div>
              </GlassCard>
            </FadeIn>
          </div>
        </div>
      </div>
    </div>
  );
}

/**
 * AIZC 提现页面 - 现代科技风格
 */
export function AizcWithdrawPage() {
  const [amount, setAmount] = useState('');
  const [withdrawAddress, setWithdrawAddress] = useState('');
  const { toast } = useToast();
  const { connected, address: connectedAddress } = useWallet();
  const queryClient = useQueryClient();

  const withdrawMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch('/api/v1/billing/wallets/withdraw', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          amount: parseFloat(amount),
          withdraw_address: withdrawAddress || connectedAddress,
        }),
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.detail || '提现失败');
      }

      return res.json();
    },
    onSuccess: (data) => {
      toast({
        title: '提现成功！',
        description: `已提现 ${amount} AIZC`,
      });
      queryClient.invalidateQueries({ queryKey: ['aizc-balance'] });
      setAmount('');
      setWithdrawAddress('');
    },
    onError: (error: Error) => {
      toast({
        title: '提现失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    const amountNum = parseFloat(amount);
    if (isNaN(amountNum) || amountNum <= 0) {
      toast({
        title: '请输入有效金额',
        variant: 'destructive',
      });
      return;
    }

    const targetAddress = withdrawAddress || connectedAddress;
    if (!targetAddress) {
      toast({
        title: '请输入提现地址或连接钱包',
        variant: 'destructive',
      });
      return;
    }

    withdrawMutation.mutate();
  };

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full px-4 sm:px-6 lg:px-8 py-8">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-rose-500 via-pink-500 to-purple-500 shadow-lg shadow-rose-500/25">
                <ArrowUpRight className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  提现 AIZC
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  将 AIZC 提现到您的 Aptos 钱包
                </p>
              </div>
            </div>
          </div>
        </FadeIn>

        {/* KPI Cards */}
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
          <KpiCard label="手续费" value="2%" icon={Coins} accent="from-rose-500 to-pink-500" delay={0.1} />
          <KpiCard label="处理时间" value="24h" icon={Clock} accent="from-amber-500 to-orange-500" delay={0.2} />
          <KpiCard label="最小提现" value="10" icon={Sparkles} accent="from-purple-500 to-indigo-500" delay={0.3} />
          <KpiCard label="安全验证" value="双重" icon={Shield} accent="from-blue-500 to-cyan-500" delay={0.4} />
        </div>

        <FadeIn delay={0.2}>
          <GlassCard className="p-6">
            <div className="flex items-center gap-3 mb-6">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-rose-500 to-pink-500 flex items-center justify-center shadow-lg shadow-rose-500/25">
                <ArrowUpRight className="h-5 w-5 text-white" />
              </div>
              <div>
                <h3 className="text-lg font-semibold text-white">提现申请</h3>
                <p className="text-sm text-gray-500">提现将在 24 小时内处理</p>
              </div>
            </div>

            <form onSubmit={handleSubmit} className="space-y-6">
              {/* 提现金额 */}
              <div className="space-y-2">
                <Label htmlFor="withdraw-amount" className="text-gray-300">提现金额</Label>
                <div className="relative">
                  <Input
                    id="withdraw-amount"
                    type="number"
                    placeholder="输入提现金额"
                    value={amount}
                    onChange={(e) => setAmount(e.target.value)}
                    min="0"
                    step="0.01"
                    className="h-12 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-rose-500/50 focus:ring-rose-500/20"
                  />
                  <span className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-400 font-medium">
                    AIZC
                  </span>
                </div>
              </div>

              {/* 提现地址 */}
              <div className="space-y-2">
                <Label htmlFor="address" className="text-gray-300">提现地址</Label>
                <Input
                  id="address"
                  placeholder={connectedAddress || "输入 Aptos 钱包地址"}
                  value={withdrawAddress}
                  onChange={(e) => setWithdrawAddress(e.target.value)}
                  className="h-12 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-rose-500/50 focus:ring-rose-500/20"
                />
                {connected && !withdrawAddress && (
                  <p className="text-xs text-gray-500 flex items-center gap-1">
                    <Info className="h-3 w-3" />
                    留空将提现到已连接的钱包地址
                  </p>
                )}
              </div>

              {/* 费用说明 */}
              {amount && parseFloat(amount) > 0 && (
                <Alert className="border-rose-500/20 bg-rose-500/5">
                  <Info className="h-4 w-4 text-rose-400" />
                  <AlertDescription>
                    <div className="space-y-2 text-sm">
                      <div className="flex justify-between">
                        <span className="text-gray-400">提现金额:</span>
                        <span className="font-medium text-white">{parseFloat(amount).toFixed(2)} AIZC</span>
                      </div>
                      <div className="flex justify-between text-rose-400">
                        <span>手续费 (2%):</span>
                        <span className="font-medium">{(parseFloat(amount) * 0.02).toFixed(2)} AIZC</span>
                      </div>
                      <div className="border-t border-white/10 pt-2 mt-2">
                        <div className="flex justify-between">
                          <span className="text-gray-300 font-medium">实际到账:</span>
                          <span className="font-bold text-emerald-400 text-lg">{(parseFloat(amount) * 0.98).toFixed(2)} AIZC</span>
                        </div>
                      </div>
                    </div>
                  </AlertDescription>
                </Alert>
              )}

              {/* 安全提示 */}
              <Alert className="border-amber-500/20 bg-amber-500/5">
                <Shield className="h-4 w-4 text-amber-400" />
                <AlertDescription className="text-amber-200 text-sm">
                  请确保提现地址正确，提现到错误地址将无法找回。大额提现建议先进行小额测试。
                </AlertDescription>
              </Alert>

              <Button
                type="submit"
                className="w-full h-12 rounded-xl bg-gradient-to-r from-rose-500 via-pink-500 to-purple-500 hover:from-rose-600 hover:via-pink-600 hover:to-purple-600 text-white shadow-lg shadow-rose-500/25 transition-all duration-300"
                disabled={withdrawMutation.isPending || !amount || parseFloat(amount) <= 0}
              >
                {withdrawMutation.isPending && <Loader2 className="h-5 w-5 mr-2 animate-spin" />}
                确认提现
              </Button>
            </form>
          </GlassCard>
        </FadeIn>

        {/* 最近提现记录 */}
        <FadeIn delay={0.3}>
          <GlassCard className="p-6 mt-6">
            <div className="flex items-center justify-between mb-6">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-indigo-500 to-purple-500 flex items-center justify-center">
                  <Clock className="h-5 w-5 text-white" />
                </div>
                <div>
                  <h3 className="text-lg font-semibold text-white">最近提现</h3>
                  <p className="text-sm text-gray-500">最近 5 笔提现记录</p>
                </div>
              </div>
              <Button variant="ghost" size="sm" className="text-gray-400 hover:text-white hover:bg-white/5">
                查看全部
                <ChevronRight className="w-4 h-4 ml-1" />
              </Button>
            </div>

            <div className="text-center py-8 text-gray-500">
              <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-gray-500/20 to-gray-600/20 flex items-center justify-center">
                <ArrowUpRight className="w-8 h-8 text-gray-500" />
              </div>
              <p>暂无提现记录</p>
              <p className="text-sm text-gray-600 mt-1">发起您的第一笔提现</p>
            </div>
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}
