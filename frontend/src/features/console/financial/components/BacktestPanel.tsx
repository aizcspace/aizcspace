/**
 * 回测面板组件
 * 展示回测结果和性能分析
 */

import { useState, useEffect } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { useQuery, useMutation } from '@tanstack/react-query';
import {
  listBacktests,
  createBacktest,
  getBacktest,
  deleteBacktest,
  type Backtest,
  type CreateBacktestRequest,
  type QuantStrategy,
} from '@/services/financial';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog';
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
  BarChart,
  Bar,
} from 'recharts';
import {
  Play,
  RotateCcw,
  Trash2,
  Loader2,
  TrendingUp,
  TrendingDown,
  Target,
  Shield,
  BarChart3,
  Calendar,
  Clock,
  ChevronRight,
  AlertCircle,
  CheckCircle,
  XCircle,
} from 'lucide-react';

interface BacktestPanelProps {
  strategy?: QuantStrategy;
  strategyId?: string;
}

export function BacktestPanel({ strategy, strategyId }: BacktestPanelProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [selectedBacktest, setSelectedBacktest] = useState<Backtest | null>(null);
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [detailDialogOpen, setDetailDialogOpen] = useState(false);

  // 回测表单
  const [backtestForm, setBacktestForm] = useState<Partial<CreateBacktestRequest>>({
    strategyId: strategy?.id || strategyId,
    config: {
      startDate: new Date(Date.now() - 90 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      endDate: new Date().toISOString().split('T')[0],
      symbols: strategy?.config?.symbols || ['BTC/USDT'],
      timeframe: strategy?.config?.timeframe || '1h',
      initialCapital: strategy?.config?.initialCapital || 10000,
      feeRate: 0.001,
      slippage: 0.001,
    },
  });

  // 获取回测列表
  const {
    data: backtests,
    isLoading: backtestsLoading,
    refetch: refetchBacktests,
  } = useQuery({
    queryKey: ['backtests', strategy?.id || strategyId],
    queryFn: () => listBacktests({ strategyId: strategy?.id || strategyId }),
  });

  // 获取回测详情
  const { data: backtestDetail, isLoading: detailLoading } = useQuery({
    queryKey: ['backtest-detail', selectedBacktest?.id],
    queryFn: () => getBacktest(selectedBacktest!.id),
    enabled: !!selectedBacktest?.id && detailDialogOpen,
  });

  // 创建回测
  const createMutation = useMutation({
    mutationFn: createBacktest,
    onSuccess: (data) => {
      toast({
        title: isZh ? '回测已启动' : 'Backtest started',
        description: isZh ? '回测任务已添加到队列' : 'Backtest task added to queue',
      });
      setCreateDialogOpen(false);
      refetchBacktests();
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '启动失败' : 'Failed to start',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 删除回测
  const deleteMutation = useMutation({
    mutationFn: deleteBacktest,
    onSuccess: () => {
      toast({
        title: isZh ? '回测已删除' : 'Backtest deleted',
      });
      refetchBacktests();
    },
  });

  const handleCreateBacktest = () => {
    if (!backtestForm.strategyId) {
      toast({
        title: isZh ? '请选择策略' : 'Please select a strategy',
        variant: 'destructive',
      });
      return;
    }
    createMutation.mutate(backtestForm as CreateBacktestRequest);
  };

  const getStatusBadge = (status: Backtest['status']) => {
    switch (status) {
      case 'pending':
        return (
          <Badge variant="secondary" className="bg-yellow-500/20 text-yellow-400">
            <Clock className="w-3 h-3 mr-1" />
            {isZh ? '等待中' : 'Pending'}
          </Badge>
        );
      case 'running':
        return (
          <Badge variant="secondary" className="bg-blue-500/20 text-blue-400">
            <Loader2 className="w-3 h-3 mr-1 animate-spin" />
            {isZh ? '运行中' : 'Running'}
          </Badge>
        );
      case 'completed':
        return (
          <Badge variant="secondary" className="bg-green-500/20 text-green-400">
            <CheckCircle className="w-3 h-3 mr-1" />
            {isZh ? '已完成' : 'Completed'}
          </Badge>
        );
      case 'failed':
        return (
          <Badge variant="secondary" className="bg-red-500/20 text-red-400">
            <XCircle className="w-3 h-3 mr-1" />
            {isZh ? '失败' : 'Failed'}
          </Badge>
        );
    }
  };

  const formatNumber = (num?: number) => {
    if (num === undefined || num === null) return '-';
    return num.toFixed(2);
  };

  const formatPercent = (num?: number) => {
    if (num === undefined || num === null) return '-';
    return `${num >= 0 ? '+' : ''}${num.toFixed(2)}%`;
  };

  return (
    <div className="h-full flex flex-col">
      {/* 头部 */}
      <div className="flex items-center justify-between p-4 border-b border-slate-800">
        <div>
          <h2 className="text-xl font-semibold text-white">
            {isZh ? '回测中心' : 'Backtest Center'}
          </h2>
          <p className="text-sm text-slate-400">
            {strategy
              ? `${isZh ? '策略' : 'Strategy'}: ${strategy.name}`
              : isZh
              ? '管理和分析策略回测'
              : 'Manage and analyze strategy backtests'}
          </p>
        </div>
        <Button
          onClick={() => setCreateDialogOpen(true)}
          className="bg-gradient-to-r from-green-500 to-emerald-500"
        >
          <Play className="w-4 h-4 mr-2" />
          {isZh ? '新建回测' : 'New Backtest'}
        </Button>
      </div>

      {/* 回测列表 */}
      <div className="flex-1 overflow-auto p-4">
        {backtestsLoading ? (
          <div className="flex items-center justify-center h-64">
            <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
          </div>
        ) : !backtests?.length ? (
          <div className="text-center py-16 text-slate-500">
            <BarChart3 className="w-16 h-16 mx-auto mb-4 opacity-50" />
            <p className="text-lg">{isZh ? '暂无回测记录' : 'No backtests'}</p>
            <p className="text-sm mt-2">
              {isZh ? '点击上方按钮开始回测' : 'Click the button above to start backtesting'}
            </p>
          </div>
        ) : (
          <div className="space-y-3">
            {backtests.map((backtest) => (
              <Card
                key={backtest.id}
                className="bg-slate-900 border-slate-800 hover:border-slate-700 cursor-pointer transition-all"
                onClick={() => {
                  setSelectedBacktest(backtest);
                  setDetailDialogOpen(true);
                }}
              >
                <CardContent className="p-4">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-4">
                      {getStatusBadge(backtest.status)}
                      <div>
                        <div className="font-medium text-white">
                          {isZh ? '回测' : 'Backtest'} #{backtest.id.slice(-6)}
                        </div>
                        <div className="text-sm text-slate-400">
                          {new Date(backtest.createdAt).toLocaleString()}
                        </div>
                      </div>
                    </div>

                    {backtest.status === 'running' && (
                      <div className="w-32">
                        <Progress value={backtest.progress || 0} className="h-2" />
                        <div className="text-xs text-center mt-1 text-slate-400">
                          {backtest.progress || 0}%
                        </div>
                      </div>
                    )}

                    {backtest.status === 'completed' && backtest.results && (
                      <div className="flex items-center gap-6">
                        <div className="text-right">
                          <div className="text-xs text-slate-400">
                            {isZh ? '总收益' : 'Total Return'}
                          </div>
                          <div
                            className={`font-semibold ${
                              backtest.results.totalReturn >= 0
                                ? 'text-green-400'
                                : 'text-red-400'
                            }`}
                          >
                            {formatPercent(backtest.results.totalReturn)}
                          </div>
                        </div>
                        <div className="text-right">
                          <div className="text-xs text-slate-400">
                            {isZh ? '夏普比率' : 'Sharpe'}
                          </div>
                          <div className="font-semibold text-blue-400">
                            {formatNumber(backtest.results.sharpeRatio)}
                          </div>
                        </div>
                        <div className="text-right">
                          <div className="text-xs text-slate-400">
                            {isZh ? '最大回撤' : 'Max DD'}
                          </div>
                          <div className="font-semibold text-red-400">
                            {formatPercent(-backtest.results.maxDrawdown)}
                          </div>
                        </div>
                        <ChevronRight className="w-5 h-5 text-slate-500" />
                      </div>
                    )}

                    <Button
                      variant="ghost"
                      size="sm"
                      className="text-red-500 hover:text-red-600"
                      onClick={(e) => {
                        e.stopPropagation();
                        if (confirm(isZh ? '确定删除?' : 'Delete?')) {
                          deleteMutation.mutate(backtest.id);
                        }
                      }}
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>

      {/* 创建回测对话框 */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>{isZh ? '新建回测' : 'New Backtest'}</DialogTitle>
            <DialogDescription>
              {isZh ? '配置回测参数' : 'Configure backtest parameters'}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium mb-2 block">
                  {isZh ? '开始日期' : 'Start Date'}
                </label>
                <Input
                  type="date"
                  value={backtestForm.config?.startDate}
                  onChange={(e) =>
                    setBacktestForm({
                      ...backtestForm,
                      config: { ...backtestForm.config, startDate: e.target.value },
                    })
                  }
                />
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">
                  {isZh ? '结束日期' : 'End Date'}
                </label>
                <Input
                  type="date"
                  value={backtestForm.config?.endDate}
                  onChange={(e) =>
                    setBacktestForm({
                      ...backtestForm,
                      config: { ...backtestForm.config, endDate: e.target.value },
                    })
                  }
                />
              </div>
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">
                {isZh ? '初始资金' : 'Initial Capital'}
              </label>
              <Input
                type="number"
                value={backtestForm.config?.initialCapital}
                onChange={(e) =>
                  setBacktestForm({
                    ...backtestForm,
                    config: {
                      ...backtestForm.config,
                      initialCapital: Number(e.target.value),
                    },
                  })
                }
              />
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium mb-2 block">
                  {isZh ? '手续费率' : 'Fee Rate'}
                </label>
                <Input
                  type="number"
                  step="0.0001"
                  value={backtestForm.config?.feeRate}
                  onChange={(e) =>
                    setBacktestForm({
                      ...backtestForm,
                      config: { ...backtestForm.config, feeRate: Number(e.target.value) },
                    })
                  }
                />
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">
                  {isZh ? '滑点' : 'Slippage'}
                </label>
                <Input
                  type="number"
                  step="0.0001"
                  value={backtestForm.config?.slippage}
                  onChange={(e) =>
                    setBacktestForm({
                      ...backtestForm,
                      config: { ...backtestForm.config, slippage: Number(e.target.value) },
                    })
                  }
                />
              </div>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleCreateBacktest}
              disabled={createMutation.isPending}
              className="bg-gradient-to-r from-green-500 to-emerald-500"
            >
              {createMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <Play className="w-4 h-4 mr-2" />
              )}
              {isZh ? '开始回测' : 'Start Backtest'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 回测详情对话框 */}
      <Dialog open={detailDialogOpen} onOpenChange={setDetailDialogOpen}>
        <DialogContent className="max-w-5xl max-h-[90vh] overflow-auto">
          <DialogHeader>
            <DialogTitle>
              {isZh ? '回测详情' : 'Backtest Details'} #{selectedBacktest?.id.slice(-6)}
            </DialogTitle>
          </DialogHeader>

          {detailLoading ? (
            <div className="flex items-center justify-center h-64">
              <Loader2 className="w-8 h-8 animate-spin" />
            </div>
          ) : backtestDetail?.results ? (
            <div className="space-y-6">
              {/* 关键指标 */}
              <div className="grid grid-cols-4 gap-4">
                <Card className="bg-slate-900 border-slate-800">
                  <CardContent className="p-4">
                    <div className="text-sm text-slate-400">{isZh ? '总收益' : 'Total Return'}</div>
                    <div
                      className={`text-2xl font-bold ${
                        backtestDetail.results.totalReturn >= 0 ? 'text-green-400' : 'text-red-400'
                      }`}
                    >
                      {formatPercent(backtestDetail.results.totalReturn)}
                    </div>
                  </CardContent>
                </Card>
                <Card className="bg-slate-900 border-slate-800">
                  <CardContent className="p-4">
                    <div className="text-sm text-slate-400">
                      {isZh ? '年化收益' : 'Annualized Return'}
                    </div>
                    <div className="text-2xl font-bold text-blue-400">
                      {formatPercent(backtestDetail.results.annualizedReturn)}
                    </div>
                  </CardContent>
                </Card>
                <Card className="bg-slate-900 border-slate-800">
                  <CardContent className="p-4">
                    <div className="text-sm text-slate-400">{isZh ? '夏普比率' : 'Sharpe Ratio'}</div>
                    <div className="text-2xl font-bold text-cyan-400">
                      {formatNumber(backtestDetail.results.sharpeRatio)}
                    </div>
                  </CardContent>
                </Card>
                <Card className="bg-slate-900 border-slate-800">
                  <CardContent className="p-4">
                    <div className="text-sm text-slate-400">
                      {isZh ? '最大回撤' : 'Max Drawdown'}
                    </div>
                    <div className="text-2xl font-bold text-red-400">
                      {formatPercent(-backtestDetail.results.maxDrawdown)}
                    </div>
                  </CardContent>
                </Card>
              </div>

              {/* 收益曲线 */}
              {backtestDetail.results.equityCurve?.length > 0 && (
                <Card className="bg-slate-900 border-slate-800">
                  <CardHeader>
                    <CardTitle className="text-lg">{isZh ? '收益曲线' : 'Equity Curve'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="h-64">
                      <ResponsiveContainer width="100%" height="100%">
                        <AreaChart data={backtestDetail.results.equityCurve}>
                          <defs>
                            <linearGradient id="colorEquity" x1="0" y1="0" x2="0" y2="1">
                              <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3} />
                              <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                            </linearGradient>
                          </defs>
                          <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                          <XAxis
                            dataKey="timestamp"
                            tickFormatter={(value) => new Date(value).toLocaleDateString()}
                            stroke="#64748b"
                          />
                          <YAxis stroke="#64748b" />
                          <Tooltip
                            contentStyle={{ backgroundColor: '#1e293b', border: 'none' }}
                            labelFormatter={(value) => new Date(value).toLocaleString()}
                          />
                          <Area
                            type="monotone"
                            dataKey="equity"
                            stroke="#3b82f6"
                            fillOpacity={1}
                            fill="url(#colorEquity)"
                          />
                        </AreaChart>
                      </ResponsiveContainer>
                    </div>
                  </CardContent>
                </Card>
              )}

              {/* 交易统计 */}
              <div className="grid grid-cols-2 gap-4">
                <Card className="bg-slate-900 border-slate-800">
                  <CardHeader>
                    <CardTitle className="text-lg">{isZh ? '交易统计' : 'Trade Statistics'}</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-2">
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '总交易数' : 'Total Trades'}</span>
                      <span className="font-medium">{backtestDetail.results.totalTrades}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '盈利交易' : 'Winning Trades'}</span>
                      <span className="font-medium text-green-400">
                        {backtestDetail.results.winningTrades}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '亏损交易' : 'Losing Trades'}</span>
                      <span className="font-medium text-red-400">
                        {backtestDetail.results.losingTrades}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '胜率' : 'Win Rate'}</span>
                      <span className="font-medium">
                        {(backtestDetail.results.winRate * 100).toFixed(1)}%
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '盈亏比' : 'Profit Factor'}</span>
                      <span className="font-medium">
                        {backtestDetail.results.profitFactor.toFixed(2)}
                      </span>
                    </div>
                  </CardContent>
                </Card>

                <Card className="bg-slate-900 border-slate-800">
                  <CardHeader>
                    <CardTitle className="text-lg">{isZh ? '风险指标' : 'Risk Metrics'}</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-2">
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '波动率' : 'Volatility'}</span>
                      <span className="font-medium">
                        {(backtestDetail.results.volatility * 100).toFixed(2)}%
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '索提诺比率' : 'Sortino Ratio'}</span>
                      <span className="font-medium">
                        {backtestDetail.results.sortinoRatio?.toFixed(2) || '-'}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? '卡尔玛比率' : 'Calmar Ratio'}</span>
                      <span className="font-medium">
                        {backtestDetail.results.calmarRatio?.toFixed(2) || '-'}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? 'Alpha' : 'Alpha'}</span>
                      <span className="font-medium">
                        {backtestDetail.results.alpha?.toFixed(4) || '-'}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">{isZh ? 'Beta' : 'Beta'}</span>
                      <span className="font-medium">
                        {backtestDetail.results.beta?.toFixed(4) || '-'}
                      </span>
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          ) : (
            <div className="text-center py-8 text-slate-500">
              {isZh ? '暂无回测结果' : 'No backtest results available'}
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default BacktestPanel;
