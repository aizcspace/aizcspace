/**
 * 矿工收益提现弹窗
 * 支持查看可提现金额、锁定金额，并执行提现操作
 */

import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { X, Wallet, Lock, Clock, TrendingUp, AlertCircle } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useWallet } from '../../../../hooks/useWallet';
import { useToast } from '@/hooks/use-toast';

// 使用环境变量配置API地址
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api';
const API_BASE = `${API_BASE_URL}/v2/miner`;

interface WithdrawableSummary {
  unlocked_amount: number;      // 可提现金额
  locked_amount: number;         // 锁定中金额
  pending_amount: number;        // 待锁定金额
  earliest_unlock_at?: string;   // 最早解锁时间
  total_locks_count: number;     // 总锁定记录数
}

interface WithdrawRequest {
  amount: number;
  wallet_address: string;
}

interface WithdrawModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function WithdrawModal({ isOpen, onClose }: WithdrawModalProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const wallet = useWallet();

  const [withdrawAmount, setWithdrawAmount] = useState<string>('');

  // 获取可提现金额汇总
  const { data: summary, isLoading } = useQuery<WithdrawableSummary>({
    queryKey: ['withdrawable-summary'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/withdrawable-summary`, {
        credentials: 'include',
      });
      if (!res.ok) throw new Error('Failed to fetch summary');
      const json = await res.json();
      return json.data;
    },
    enabled: isOpen,
  });

  // 提现mutation
  const withdrawMutation = useMutation({
    mutationFn: async (req: WithdrawRequest) => {
      const res = await fetch(`${API_BASE}/withdraw`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(req),
      });
      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.message || 'Withdraw failed');
      }
      return res.json();
    },
    onSuccess: (data) => {
      toast({
        title: isZh ? '提现成功' : 'Withdrawal Successful',
        description: isZh
          ? `已提交提现请求，交易哈希: ${data.data.tx_hash.slice(0, 10)}...`
          : `Withdrawal submitted, TX: ${data.data.tx_hash.slice(0, 10)}...`,
      });
      queryClient.invalidateQueries({ queryKey: ['withdrawable-summary'] });
      queryClient.invalidateQueries({ queryKey: ['miner-earnings-summary'] });
      setWithdrawAmount('');
      onClose();
    },
    onError: (error: Error) => {
      toast({
        title: isZh ? '提现失败' : 'Withdrawal Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleWithdraw = async () => {
    if (!wallet.connected || !wallet.address) {
      toast({
        title: isZh ? '请先连接钱包' : 'Please Connect Wallet',
        description: isZh ? '需要连接钱包才能提现' : 'Wallet connection required',
        variant: 'destructive',
      });
      return;
    }

    const amount = parseFloat(withdrawAmount);
    if (isNaN(amount) || amount <= 0) {
      toast({
        title: isZh ? '金额无效' : 'Invalid Amount',
        description: isZh ? '请输入有效的提现金额' : 'Please enter a valid amount',
        variant: 'destructive',
      });
      return;
    }

    if (summary && amount > summary.unlocked_amount) {
      toast({
        title: isZh ? '金额超出可提现余额' : 'Amount Exceeds Balance',
        description: isZh
          ? `最多可提现 ${summary.unlocked_amount.toFixed(2)} AIT`
          : `Maximum withdrawable: ${summary.unlocked_amount.toFixed(2)} AIT`,
        variant: 'destructive',
      });
      return;
    }

    withdrawMutation.mutate({
      amount,
      wallet_address: wallet.address,
    });
  };

  const handleMaxClick = () => {
    if (summary) {
      setWithdrawAmount(summary.unlocked_amount.toFixed(2));
    }
  };

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return '-';
    const date = new Date(dateStr);
    const now = new Date();
    const diffDays = Math.ceil((date.getTime() - now.getTime()) / (1000 * 60 * 60 * 24));
    return diffDays > 0 ? `${diffDays} ${isZh ? '天后' : 'days'}` : isZh ? '已解锁' : 'Unlocked';
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-lg mx-4 overflow-hidden">
        {/* Header */}
        <div className="bg-gradient-to-r from-green-600 to-emerald-600 px-6 py-4 text-white flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Wallet className="w-6 h-6" />
            <h2 className="text-xl font-bold">
              {isZh ? '提现收益' : 'Withdraw Earnings'}
            </h2>
          </div>
          <button
            onClick={onClose}
            className="text-white/80 hover:text-white transition-colors"
          >
            <X className="w-6 h-6" />
          </button>
        </div>

        {/* Content */}
        <div className="p-6">
          {isLoading ? (
            <div className="text-center py-8 text-slate-500">
              {isZh ? '加载中...' : 'Loading...'}
            </div>
          ) : (
            <>
              {/* 余额卡片 */}
              <div className="grid grid-cols-2 gap-4 mb-6">
                {/* 可提现 */}
                <div className="bg-green-50 rounded-xl p-4 border border-green-200">
                  <div className="flex items-center gap-2 mb-2">
                    <TrendingUp className="w-4 h-4 text-green-600" />
                    <span className="text-sm text-slate-600">
                      {isZh ? '可提现' : 'Available'}
                    </span>
                  </div>
                  <p className="text-2xl font-bold text-green-700">
                    {summary?.unlocked_amount.toFixed(2) || '0.00'}
                  </p>
                  <p className="text-xs text-slate-500 mt-1">AIT</p>
                </div>

                {/* 锁定中 */}
                <div className="bg-orange-50 rounded-xl p-4 border border-orange-200">
                  <div className="flex items-center gap-2 mb-2">
                    <Lock className="w-4 h-4 text-orange-600" />
                    <span className="text-sm text-slate-600">
                      {isZh ? '锁定中' : 'Locked'}
                    </span>
                  </div>
                  <p className="text-2xl font-bold text-orange-700">
                    {summary?.locked_amount.toFixed(2) || '0.00'}
                  </p>
                  <p className="text-xs text-slate-500 mt-1">AIT</p>
                </div>
              </div>

              {/* 解锁时间提示 */}
              {summary && summary.locked_amount > 0 && summary.earliest_unlock_at && (
                <div className="bg-blue-50 border border-blue-200 rounded-lg p-3 mb-6 flex items-start gap-3">
                  <Clock className="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" />
                  <div>
                    <p className="text-sm font-medium text-blue-900">
                      {isZh ? '下次解锁时间' : 'Next Unlock'}
                    </p>
                    <p className="text-sm text-blue-700 mt-1">
                      {formatDate(summary.earliest_unlock_at)} ({summary.total_locks_count}{' '}
                      {isZh ? '个锁定记录' : 'locks'})
                    </p>
                  </div>
                </div>
              )}

              {/* 钱包连接状态 */}
              {!wallet.connected ? (
                <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4 mb-6 flex items-start gap-3">
                  <AlertCircle className="w-5 h-5 text-yellow-600 flex-shrink-0 mt-0.5" />
                  <div className="flex-1">
                    <p className="text-sm font-medium text-yellow-900 mb-2">
                      {isZh ? '请先连接钱包' : 'Please Connect Your Wallet'}
                    </p>
                    <button
                      onClick={() => wallet.connect()}
                      className="px-4 py-2 bg-yellow-600 hover:bg-yellow-700 text-white text-sm font-medium rounded-lg transition-colors"
                    >
                      {isZh ? '连接钱包' : 'Connect Wallet'}
                    </button>
                  </div>
                </div>
              ) : (
                <div className="bg-slate-50 rounded-lg p-3 mb-6">
                  <p className="text-xs text-slate-600 mb-1">
                    {isZh ? '提现到钱包' : 'Withdraw to Wallet'}
                  </p>
                  <p className="text-sm font-mono text-slate-900 break-all">
                    {wallet.formattedAddress}
                  </p>
                </div>
              )}

              {/* 提现金额输入 */}
              <div className="mb-6">
                <label className="block text-sm font-medium text-slate-700 mb-2">
                  {isZh ? '提现金额 (AIT)' : 'Withdrawal Amount (AIT)'}
                </label>
                <div className="relative">
                  <input
                    type="number"
                    value={withdrawAmount}
                    onChange={(e) => setWithdrawAmount(e.target.value)}
                    placeholder="0.00"
                    className="w-full px-4 py-3 border border-slate-300 rounded-lg focus:ring-2 focus:ring-green-500 focus:border-green-500 outline-none"
                    disabled={!wallet.connected || withdrawMutation.isPending}
                  />
                  <button
                    onClick={handleMaxClick}
                    className="absolute right-3 top-1/2 -translate-y-1/2 px-3 py-1 bg-slate-100 hover:bg-slate-200 text-slate-700 text-sm font-medium rounded transition-colors"
                    disabled={!wallet.connected || withdrawMutation.isPending}
                  >
                    MAX
                  </button>
                </div>
              </div>

              {/* 按钮 */}
              <div className="flex gap-3">
                <button
                  onClick={onClose}
                  className="flex-1 px-4 py-3 border border-slate-300 text-slate-700 font-medium rounded-lg hover:bg-slate-50 transition-colors"
                  disabled={withdrawMutation.isPending}
                >
                  {isZh ? '取消' : 'Cancel'}
                </button>
                <button
                  onClick={handleWithdraw}
                  disabled={
                    !wallet.connected ||
                    withdrawMutation.isPending ||
                    !withdrawAmount ||
                    parseFloat(withdrawAmount) <= 0
                  }
                  className="flex-1 px-4 py-3 bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white font-semibold rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {withdrawMutation.isPending
                    ? isZh
                      ? '提现中...'
                      : 'Withdrawing...'
                    : isZh
                    ? '确认提现'
                    : 'Confirm Withdrawal'}
                </button>
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
