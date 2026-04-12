import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  DollarSign,
  TrendingUp,
  TrendingDown,
  Wallet,
  Lock,
  Unlock,
  Download,
  RefreshCw,
  ArrowUpRight,
  Calendar,
  Filter,
  Loader2,
  AlertCircle,
  Coins,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  AreaChart,
  Area,
} from 'recharts';
import { useToast } from '@/hooks/use-toast';
import { usePageVisible } from '@/hooks/usePageVisible';
import { useWalletStore } from '@/stores/walletStore';
import {
  fetchEarnings,
  fetchEarningsHistory,
  withdrawEarnings,
  type MinerEarnings,
  type EarningRecord,
} from '../api/minerV2Api';
import { MinerLayout } from '../components/MinerLayout';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 收益类型图标
const earningTypeIcons: Record<string, string> = {
  gpu: '⚡',
  cliproxy: '🔗',
  edge_server: '🖥️',
};

const earningTypeNames: Record<string, string> = {
  gpu: 'GPU算力',
  cliproxy: 'API代理',
  edge_server: '边缘服务器',
};

// 状态样式
const statusStyles: Record<string, { bg: string; text: string; label: string }> = {
  pending: { bg: 'bg-yellow-500/20', text: 'text-yellow-400', label: '待结算' },
  settled: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', label: '已结算' },
  withdrawn: { bg: 'bg-blue-500/20', text: 'text-blue-400', label: '已提现' },
};

export default function MinerEarningsV2Page() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const isVisible = usePageVisible();
  const { address: walletAddress } = useWalletStore();
  const [isWithdrawDialogOpen, setIsWithdrawDialogOpen] = useState(false);
  const [withdrawAmount, setWithdrawAmount] = useState('');
  const [timeRange, setTimeRange] = useState('7');
  const [page, setPage] = useState(1);
  const pageSize = 10;

  // 查询收益概览
  const { data: earnings, isLoading: earningsLoading, error: earningsError } = useQuery({
    queryKey: ['miner-earnings-v2'],
    queryFn: fetchEarnings,
    enabled: isVisible,
    refetchInterval: 5000, // 5秒刷新一次，保证实时性
  });

  // 查询收益历史
  const { data: historyData, isLoading: historyLoading } = useQuery({
    queryKey: ['miner-earnings-history', page, timeRange],
    queryFn: () => fetchEarningsHistory(page, pageSize),
  });

  // 提现
  const withdrawMutation = useMutation({
    mutationFn: withdrawEarnings,
    onSuccess: (result) => {
      toast({
        title: '提现申请已提交',
        description: `交易ID: ${result.transaction_id}，预计${result.estimated_time}完成`,
      });
      setIsWithdrawDialogOpen(false);
      setWithdrawAmount('');
      queryClient.invalidateQueries({ queryKey: ['miner-earnings-v2'] });
      queryClient.invalidateQueries({ queryKey: ['miner-earnings-history'] });
    },
    onError: (err: Error) => {
      toast({
        title: '提现失败',
        description: err.message,
        variant: 'destructive',
      });
    },
  });

  const handleWithdraw = () => {
    const amount = parseFloat(withdrawAmount);
    if (!amount || amount <= 0) {
      toast({ title: '请输入有效金额', variant: 'destructive' });
      return;
    }
    if (!walletAddress) {
      toast({ title: '请先连接钱包', variant: 'destructive' });
      return;
    }

    withdrawMutation.mutate({
      amount_ait: amount,
      wallet_address: walletAddress,
    });
  };

  // 格式化金额
  const formatAmount = (amount: number) => {
    return amount.toLocaleString('zh-CN', { maximumFractionDigits: 4 });
  };

  // 生成模拟图表数据（实际应从API获取）
  const chartData = [
    { date: '周一', earnings: 120 },
    { date: '周二', earnings: 150 },
    { date: '周三', earnings: 180 },
    { date: '周四', earnings: 140 },
    { date: '周五', earnings: 200 },
    { date: '周六', earnings: 250 },
    { date: '周日', earnings: 180 },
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
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-purple-500 via-pink-500 to-rose-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                <Coins className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  AIT 收益
                </h1>
                <p className="text-gray-400">
                  查看您的挖矿收益，支持提现到钱包
                </p>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <Button variant="outline" size="sm">
                <Download className="w-4 h-4 mr-2" />
                导出报表
              </Button>
              <Button
                onClick={() => setIsWithdrawDialogOpen(true)}
                className="bg-gradient-to-r from-purple-500 to-pink-500"
                disabled={!earnings || earnings.available_ait <= 0}
              >
                <Wallet className="w-4 h-4 mr-2" />
                提现
              </Button>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* 总收益 */}
        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">总收益</p>
              <div className="flex items-baseline gap-2 mt-1">
                <p className="text-2xl font-bold text-white">
                  {earningsLoading ? '-' : formatAmount(earnings?.total_earnings_ait || 0)}
                </p>
                <span className="text-sm text-purple-400">AIT</span>
              </div>
              <p className="text-xs text-gray-500 mt-1">
                ≈ ${earningsLoading ? '-' : formatAmount(earnings?.total_earnings_usd || 0)}
              </p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-purple-500/20 flex items-center justify-center">
              <DollarSign className="w-5 h-5 text-purple-400" />
            </div>
          </div>
        </GlassCard>

        {/* 可提现 */}
        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">可提现</p>
              <div className="flex items-baseline gap-2 mt-1">
                <p className="text-2xl font-bold text-emerald-400">
                  {earningsLoading ? '-' : formatAmount(earnings?.available_ait || 0)}
                </p>
                <span className="text-sm text-emerald-400">AIT</span>
              </div>
              <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                <Unlock className="w-3 h-3" />
                已解锁
              </p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center">
              <Unlock className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </GlassCard>

        {/* 锁定中 */}
        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">锁定中</p>
              <div className="flex items-baseline gap-2 mt-1">
                <p className="text-2xl font-bold text-yellow-400">
                  {earningsLoading ? '-' : formatAmount(earnings?.locked_ait || 0)}
                </p>
                <span className="text-sm text-yellow-400">AIT</span>
              </div>
              <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                <Lock className="w-3 h-3" />
                30天后解锁
              </p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-yellow-500/20 flex items-center justify-center">
              <Lock className="w-5 h-5 text-yellow-400" />
            </div>
          </div>
        </GlassCard>

        {/* 今日收益 */}
        <GlassCard className="p-5">
          <div className="flex items-start justify-between">
            <div>
              <p className="text-sm text-gray-400">今日收益</p>
              <div className="flex items-baseline gap-2 mt-1">
                <p className="text-2xl font-bold text-blue-400">
                  {earningsLoading ? '-' : formatAmount(earnings?.today_earnings_ait || 0)}
                </p>
                <span className="text-sm text-blue-400">AIT</span>
              </div>
              <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                <TrendingUp className="w-3 h-3 text-emerald-400" />
                +12.5%
              </p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center">
              <TrendingUp className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 收益趋势图表 */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <GlassCard className="p-6 lg:col-span-2">
          <div className="flex items-center justify-between mb-6">
            <div>
              <h3 className="text-lg font-semibold text-white">收益趋势</h3>
              <p className="text-sm text-gray-500">最近7天收益变化</p>
            </div>
            <Select value={timeRange} onValueChange={setTimeRange}>
              <SelectTrigger className="w-32 bg-slate-800 border-white/10">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-white/10">
                <SelectItem value="7">近7天</SelectItem>
                <SelectItem value="30">近30天</SelectItem>
                <SelectItem value="90">近3个月</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={chartData}>
                <defs>
                  <linearGradient id="colorEarnings" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#a855f7" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#a855f7" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="date" stroke="#64748b" />
                <YAxis stroke="#64748b" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#1e293b',
                    border: '1px solid rgba(255,255,255,0.1)',
                    borderRadius: '8px',
                  }}
                  labelStyle={{ color: '#94a3b8' }}
                  itemStyle={{ color: '#a855f7' }}
                />
                <Area
                  type="monotone"
                  dataKey="earnings"
                  stroke="#a855f7"
                  fillOpacity={1}
                  fill="url(#colorEarnings)"
                  strokeWidth={2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </GlassCard>

        {/* 收益构成 */}
        <GlassCard className="p-6">
          <h3 className="text-lg font-semibold text-white mb-4">收益构成</h3>
          <div className="space-y-4">
            <div className="flex items-center justify-between p-3 rounded-lg bg-slate-800/50">
              <div className="flex items-center gap-3">
                <span className="text-2xl">⚡</span>
                <div>
                  <p className="text-white font-medium">GPU算力</p>
                  <p className="text-xs text-gray-500">模型推理服务</p>
                </div>
              </div>
              <span className="text-purple-400 font-semibold">45%</span>
            </div>

            <div className="flex items-center justify-between p-3 rounded-lg bg-slate-800/50">
              <div className="flex items-center gap-3">
                <span className="text-2xl">🔗</span>
                <div>
                  <p className="text-white font-medium">API代理</p>
                  <p className="text-xs text-gray-500">CLIPROXY服务</p>
                </div>
              </div>
              <span className="text-blue-400 font-semibold">35%</span>
            </div>

            <div className="flex items-center justify-between p-3 rounded-lg bg-slate-800/50">
              <div className="flex items-center gap-3">
                <span className="text-2xl">🖥️</span>
                <div>
                  <p className="text-white font-medium">边缘服务器</p>
                  <p className="text-xs text-gray-500">ARM设备</p>
                </div>
              </div>
              <span className="text-emerald-400 font-semibold">20%</span>
            </div>
          </div>

          <div className="mt-6 pt-6 border-t border-white/10">
            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-400">预计月收益</span>
              <span className="text-white font-semibold">~2,500 AIT</span>
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 收益历史 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h3 className="text-lg font-semibold text-white">收益记录</h3>
            <p className="text-sm text-gray-500">最近收益明细</p>
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" size="sm">
              <Filter className="w-4 h-4 mr-2" />
              筛选
            </Button>
            <Button variant="outline" size="sm" onClick={() => queryClient.invalidateQueries({ queryKey: ['miner-earnings-history'] })}>
              <RefreshCw className="w-4 h-4 mr-2" />
              刷新
            </Button>
          </div>
        </div>

        {historyLoading ? (
          <div className="flex items-center justify-center h-48">
            <Loader2 className="w-8 h-8 animate-spin text-purple-500" />
          </div>
        ) : !historyData?.records?.length ? (
          <div className="flex flex-col items-center justify-center h-48 text-center">
            <Coins className="w-12 h-12 text-gray-500 mb-4" />
            <p className="text-gray-400">暂无收益记录</p>
            <p className="text-sm text-gray-500 mt-1">开始挖矿后将显示收益明细</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow className="border-white/10">
                  <TableHead className="text-gray-400">类型</TableHead>
                  <TableHead className="text-gray-400">来源</TableHead>
                  <TableHead className="text-gray-400">指标</TableHead>
                  <TableHead className="text-gray-400">AIT数量</TableHead>
                  <TableHead className="text-gray-400">USD价值</TableHead>
                  <TableHead className="text-gray-400">状态</TableHead>
                  <TableHead className="text-gray-400">时间</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {historyData.records.map((record: EarningRecord) => {
                  const statusStyle = statusStyles[record.status];
                  return (
                    <TableRow key={record.id} className="border-white/10">
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <span>{earningTypeIcons[record.earning_type]}</span>
                          <span className="text-white">{earningTypeNames[record.earning_type]}</span>
                        </div>
                      </TableCell>
                      <TableCell className="text-white">{record.source_name}</TableCell>
                      <TableCell className="text-gray-400">
                        {record.metric}: {record.metric_value.toLocaleString()}
                      </TableCell>
                      <TableCell className="text-purple-400 font-medium">
                        +{formatAmount(record.amount_ait)} AIT
                      </TableCell>
                      <TableCell className="text-gray-400">
                        ${formatAmount(record.amount_usd)}
                      </TableCell>
                      <TableCell>
                        <span className={`px-2 py-1 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                          {statusStyle.label}
                        </span>
                      </TableCell>
                      <TableCell className="text-gray-400">
                        {new Date(record.earned_at).toLocaleString('zh-CN')}
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          </div>
        )}

        {/* 分页 */}
        {historyData && historyData.total > pageSize && (
          <div className="flex items-center justify-between mt-4 pt-4 border-t border-white/10">
            <p className="text-sm text-gray-400">
              共 {historyData.total} 条记录
            </p>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={page <= 1}
                onClick={() => setPage(p => p - 1)}
              >
                上一页
              </Button>
              <span className="text-sm text-gray-400">第 {page} 页</span>
              <Button
                variant="outline"
                size="sm"
                disabled={page * pageSize >= historyData.total}
                onClick={() => setPage(p => p + 1)}
              >
                下一页
              </Button>
            </div>
          </div>
        )}
      </GlassCard>

      {/* 提现对话框 */}
      <Dialog open={isWithdrawDialogOpen} onOpenChange={setIsWithdrawDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Wallet className="w-5 h-5 text-purple-400" />
              提现 AIT
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              将可提现的 AIT 代币转入您的钱包
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="flex items-center justify-between p-3 rounded-lg bg-slate-800/50">
              <span className="text-gray-400">可提现余额</span>
              <span className="text-emerald-400 font-semibold">
                {formatAmount(earnings?.available_ait || 0)} AIT
              </span>
            </div>

            <div className="space-y-2">
              <Label>提现金额 (AIT)</Label>
              <Input
                type="number"
                placeholder="输入提现金额"
                value={withdrawAmount}
                onChange={(e) => setWithdrawAmount(e.target.value)}
                className="bg-slate-800 border-white/10"
              />
              <p className="text-xs text-gray-500">
                最小提现金额: 100 AIT | 提现手续费: 1%
              </p>
            </div>

            <div className="space-y-2">
              <Label>目标钱包</Label>
              <div className="p-3 rounded-lg bg-slate-800/50 border border-white/10">
                {walletAddress ? (
                  <div className="flex items-center justify-between">
                    <span className="text-white font-mono text-sm">
                      {walletAddress.slice(0, 8)}...{walletAddress.slice(-8)}
                    </span>
                    <Badge variant="outline" className="text-emerald-400 border-emerald-400/50">
                      已连接
                    </Badge>
                  </div>
                ) : (
                  <div className="flex items-center justify-between">
                    <span className="text-gray-400">未连接钱包</span>
                    <Badge variant="outline" className="text-yellow-400 border-yellow-400/50">
                      未连接
                    </Badge>
                  </div>
                )}
              </div>
            </div>

            <div className="p-3 rounded-lg bg-yellow-500/10 border border-yellow-500/20">
              <p className="text-xs text-yellow-400 flex items-start gap-2">
                <AlertCircle className="w-4 h-4 flex-shrink-0 mt-0.5" />
                提现后需要等待区块链确认，通常需要 5-30 分钟。提现金额将扣除 1% 手续费。
              </p>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setIsWithdrawDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleWithdraw}
              disabled={!withdrawAmount || !walletAddress || withdrawMutation.isPending}
              className="bg-gradient-to-r from-purple-500 to-pink-500"
            >
              {withdrawMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <ArrowUpRight className="w-4 h-4 mr-2" />
              )}
              确认提现
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
    </MinerLayout>
  );
}
