/**
 * 汇率中心页面
 * 显示实时汇率、代币兑换计算器和汇率历史图表
 */

import React, { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useLanguage } from '@/context/LanguageContext';
import { usePageVisible } from '@/hooks/usePageVisible';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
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
import { Badge } from '@/components/ui/badge';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Area,
  AreaChart,
} from 'recharts';
import {
  TrendingUp,
  TrendingDown,
  RefreshCw,
  ArrowRightLeft,
  DollarSign,
  Clock,
  Activity,
  AlertCircle,
  Info,
} from 'lucide-react';

// 汇率接口定义
interface ExchangeRate {
  token_symbol: string;
  token_name: string;
  usd_price: number;
  price_change_24h: number;
  last_updated: string;
  is_supported: boolean;
}

interface TokenPair {
  from_token: string;
  to_token: string;
  rate: number;
  reverse_rate: number;
  last_updated: string;
}

interface ExchangeHistory {
  timestamp: string;
  token_symbol: string;
  usd_price: number;
}

interface CalculateRequest {
  from_token: string;
  to_token: string;
  amount: number;
}

interface CalculateResponse {
  from_token: string;
  to_token: string;
  from_amount: number;
  to_amount: number;
  rate: number;
  fee_percentage: number;
  fee_amount: number;
  final_amount: number;
  timestamp: string;
}

export function ExchangeRatesPage() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const [selectedToken, setSelectedToken] = useState<string>('AIT');
  const [historyPeriod, setHistoryPeriod] = useState<'24h' | '7d' | '30d' | '90d'>('7d');

  // 计算器状态
  const [fromToken, setFromToken] = useState<string>('AIT');
  const [toToken, setToToken] = useState<string>('USDT');
  const [amount, setAmount] = useState<string>('100');
  const [calculatedResult, setCalculatedResult] = useState<CalculateResponse | null>(null);

  // 获取所有支持的汇率
  const { data: ratesData, isLoading: ratesLoading, refetch: refetchRates } = useQuery({
    queryKey: ['exchange-rates'],
    queryFn: async () => {
      const res = await apiClient.get('/api/v1/exchange/rates');
      return res.data;
    },
    enabled: isVisible,
    refetchInterval: 5000, // 每5秒刷新一次，实现实时数据
  });

  // 获取特定交易对汇率
  const { data: pairData } = useQuery({
    queryKey: ['exchange-pair', fromToken, toToken],
    queryFn: async () => {
      const res = await apiClient.get('/api/v1/exchange/pair', {
        params: { from: fromToken, to: toToken },
      });
      return res.data;
    },
    enabled: isVisible && fromToken !== toToken,
  });

  // 获取汇率历史
  const { data: historyData, isLoading: historyLoading } = useQuery({
    queryKey: ['exchange-history', selectedToken, historyPeriod],
    queryFn: async () => {
      const res = await apiClient.get('/api/v1/exchange/history', {
        params: {
          token: selectedToken,
          period: historyPeriod,
        },
      });
      return res.data;
    },
    enabled: isVisible,
    refetchInterval: 10000, // 历史数据每10秒刷新一次
  });

  // 获取汇率统计
  const { data: statsData } = useQuery({
    queryKey: ['exchange-stats'],
    queryFn: async () => {
      const res = await apiClient.get('/api/v1/exchange/stats');
      return res.data;
    },
    enabled: isVisible,
    refetchInterval: 5000, // 每5秒刷新一次
  });

  const rates: ExchangeRate[] = ratesData?.rates || [];
  const pair: TokenPair | undefined = pairData?.pair;
  const history: ExchangeHistory[] = historyData?.history || [];
  const stats = statsData?.stats || {};

  // 计算汇率
  const handleCalculate = async () => {
    if (!amount || parseFloat(amount) <= 0) return;

    try {
      const res = await apiClient.post('/api/v1/exchange/calculate', {
        from_token: fromToken,
        to_token: toToken,
        amount: parseFloat(amount),
      });
      setCalculatedResult(res.data);
    } catch (error) {
      console.error('Calculate exchange failed:', error);
    }
  };

  // 计算价格变化的颜色
  const getPriceChangeColor = (change: number) => {
    if (change > 0) return 'text-emerald-400';
    if (change < 0) return 'text-red-400';
    return 'text-gray-400';
  };

  // 计算价格变化的图标
  const getPriceChangeIcon = (change: number) => {
    if (change > 0) return <TrendingUp className="w-4 h-4" />;
    if (change < 0) return <TrendingDown className="w-4 h-4" />;
    return null;
  };

  // 格式化价格
  const formatPrice = (price: number) => {
    if (price >= 1) return `$${price.toFixed(4)}`;
    if (price >= 0.01) return `$${price.toFixed(6)}`;
    return `$${price.toFixed(8)}`;
  };

  // 格式化百分比
  const formatPercentage = (value: number) => {
    const sign = value > 0 ? '+' : '';
    return `${sign}${value.toFixed(2)}%`;
  };

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full px-4 sm:px-6 lg:px-8 py-6 space-y-6">
        {/* 页面标题 */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-white">
              {isZh ? '汇率中心' : 'Exchange Rates Center'}
            </h1>
            <p className="text-gray-400 mt-2">
              {isZh
                ? '查看实时汇率、计算代币兑换和查看历史趋势'
                : 'View live rates, calculate token exchanges and check historical trends'}
            </p>
          </div>
          <Button
            onClick={() => refetchRates()}
            variant="outline"
            className="border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
          >
            <RefreshCw className="h-4 w-4 mr-2" />
            {isZh ? '刷新汇率' : 'Refresh Rates'}
          </Button>
        </div>

        {/* 统计卡片 - 玻璃态效果 */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-gray-300">
                {isZh ? '支持代币' : 'Supported Tokens'}
              </CardTitle>
              <DollarSign className="h-4 w-4 text-gray-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-white">{stats.total_tokens || rates.length}</div>
            </CardContent>
          </Card>

          <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-gray-300">
                {isZh ? '交易对数' : 'Trading Pairs'}
              </CardTitle>
              <ArrowRightLeft className="h-4 w-4 text-gray-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-white">{stats.total_pairs || 0}</div>
            </CardContent>
          </Card>

          <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-gray-300">
                {isZh ? '更新频率' : 'Update Frequency'}
              </CardTitle>
              <Clock className="h-4 w-4 text-gray-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-white">30s</div>
            </CardContent>
          </Card>

          <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium text-gray-300">
                {isZh ? '数据来源' : 'Data Source'}
              </CardTitle>
              <Activity className="h-4 w-4 text-gray-500" />
            </CardHeader>
            <CardContent>
              <div className="text-sm font-semibold text-white">CoinGecko</div>
              <p className="text-xs text-gray-500">{isZh ? '实时价格' : 'Live Prices'}</p>
            </CardContent>
          </Card>
        </div>

        {/* 主内容标签页 */}
        <Tabs defaultValue="rates" className="space-y-4">
          <TabsList className="bg-slate-900/50 border-white/10">
            <TabsTrigger value="rates" className="data-[state=active]:bg-white/10 data-[state=active]:text-white">{isZh ? '实时汇率' : 'Live Rates'}</TabsTrigger>
            <TabsTrigger value="calculator" className="data-[state=active]:bg-white/10 data-[state=active]:text-white">{isZh ? '兑换计算器' : 'Calculator'}</TabsTrigger>
            <TabsTrigger value="history" className="data-[state=active]:bg-white/10 data-[state=active]:text-white">{isZh ? '历史趋势' : 'History'}</TabsTrigger>
          </TabsList>

          {/* 实时汇率 */}
          <TabsContent value="rates" className="space-y-4">
            <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
              <CardHeader>
                <CardTitle className="text-white">{isZh ? '支持的代币汇率' : 'Supported Token Rates'}</CardTitle>
                <CardDescription className="text-gray-400">
                  {isZh ? '所有代币对美元的实时汇率' : 'Real-time USD exchange rates for all tokens'}
                </CardDescription>
              </CardHeader>
              <CardContent>
                {ratesLoading ? (
                  <div className="text-center py-8 text-gray-400">{isZh ? '加载中...' : 'Loading...'}</div>
                ) : rates.length === 0 ? (
                  <div className="text-center py-8 text-gray-400">
                    {isZh ? '暂无汇率数据' : 'No exchange rates available'}
                  </div>
                ) : (
                  <Table>
                    <TableHeader>
                      <TableRow className="border-white/10">
                        <TableHead className="text-gray-400">{isZh ? '代币' : 'Token'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '名称' : 'Name'}</TableHead>
                        <TableHead className="text-right text-gray-400">{isZh ? 'USD价格' : 'USD Price'}</TableHead>
                        <TableHead className="text-right text-gray-400">{isZh ? '24h变化' : '24h Change'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '更新时间' : 'Last Update'}</TableHead>
                        <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {rates.map((rate) => (
                        <TableRow key={rate.token_symbol} className="border-white/10 hover:bg-white/5">
                          <TableCell className="font-medium">
                            <div className="flex items-center space-x-2">
                              <div className="w-8 h-8 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white text-xs font-bold">
                                {rate.token_symbol.slice(0, 2)}
                              </div>
                              <span className="text-white">{rate.token_symbol}</span>
                            </div>
                          </TableCell>
                          <TableCell className="text-gray-400">{rate.token_name}</TableCell>
                          <TableCell className="text-right font-mono text-white">
                            {formatPrice(rate.usd_price)}
                          </TableCell>
                          <TableCell className="text-right">
                            <div className={`flex items-center justify-end space-x-1 ${getPriceChangeColor(rate.price_change_24h)}`}>
                              {getPriceChangeIcon(rate.price_change_24h)}
                              <span className="font-medium">
                                {formatPercentage(rate.price_change_24h)}
                              </span>
                            </div>
                          </TableCell>
                          <TableCell className="text-sm text-gray-400">
                            {new Date(rate.last_updated).toLocaleString(isZh ? 'zh-CN' : 'en-US')}
                          </TableCell>
                          <TableCell>
                            {rate.is_supported ? (
                              <Badge className="bg-emerald-500/20 text-emerald-400 border-emerald-500/30">
                                {isZh ? '支持' : 'Supported'}
                              </Badge>
                            ) : (
                              <Badge variant="secondary" className="bg-gray-500/20 text-gray-400 border-gray-500/30">{isZh ? '不支持' : 'Unsupported'}</Badge>
                            )}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 兑换计算器 */}
          <TabsContent value="calculator" className="space-y-4">
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {/* 计算器输入 */}
              <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
                <CardHeader>
                  <CardTitle className="flex items-center text-white">
                    <ArrowRightLeft className="w-5 h-5 mr-2" />
                    {isZh ? '代币兑换计算器' : 'Token Exchange Calculator'}
                  </CardTitle>
                  <CardDescription className="text-gray-400">
                    {isZh ? '计算代币之间的兑换金额' : 'Calculate exchange amounts between tokens'}
                  </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="space-y-2">
                    <Label className="text-gray-300">{isZh ? '从' : 'From'}</Label>
                    <div className="flex space-x-2">
                      <Select value={fromToken} onValueChange={setFromToken}>
                        <SelectTrigger className="w-[180px] bg-slate-800/50 border-white/10 text-white">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent className="bg-slate-900 border-white/10">
                          {rates.filter(r => r.is_supported).map((rate) => (
                            <SelectItem key={rate.token_symbol} value={rate.token_symbol} className="text-white focus:bg-white/10 focus:text-white">
                              {rate.token_symbol} - {rate.token_name}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <Input
                        type="number"
                        placeholder={isZh ? '输入金额' : 'Enter amount'}
                        value={amount}
                        onChange={(e) => setAmount(e.target.value)}
                        className="flex-1 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500"
                      />
                    </div>
                  </div>

                  <div className="flex justify-center">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        const temp = fromToken;
                        setFromToken(toToken);
                        setToToken(temp);
                      }}
                      className="text-gray-400 hover:text-white hover:bg-white/10"
                    >
                      <ArrowRightLeft className="w-4 h-4" />
                    </Button>
                  </div>

                  <div className="space-y-2">
                    <Label className="text-gray-300">{isZh ? '到' : 'To'}</Label>
                    <Select value={toToken} onValueChange={setToToken}>
                      <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent className="bg-slate-900 border-white/10">
                        {rates.filter(r => r.is_supported).map((rate) => (
                          <SelectItem key={rate.token_symbol} value={rate.token_symbol} className="text-white focus:bg-white/10 focus:text-white">
                            {rate.token_symbol} - {rate.token_name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>

                  {pair && (
                    <div className="p-3 bg-slate-800/50 rounded-lg space-y-1 border border-white/10">
                      <div className="text-sm text-gray-400">
                        {isZh ? '当前汇率' : 'Current Rate'}
                      </div>
                      <div className="font-mono font-semibold text-white">
                        1 {fromToken} = {pair.rate.toFixed(6)} {toToken}
                      </div>
                      <div className="text-xs text-gray-500">
                        {isZh ? '更新于' : 'Updated at'}: {new Date(pair.last_updated).toLocaleString(isZh ? 'zh-CN' : 'en-US')}
                      </div>
                    </div>
                  )}

                  <Button
                    onClick={handleCalculate}
                    className="w-full bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white"
                    disabled={!amount || parseFloat(amount) <= 0}
                  >
                    {isZh ? '计算兑换金额' : 'Calculate Exchange'}
                  </Button>
                </CardContent>
              </Card>

              {/* 计算结果 */}
              <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
                <CardHeader>
                  <CardTitle className="text-white">{isZh ? '兑换结果' : 'Exchange Result'}</CardTitle>
                  <CardDescription className="text-gray-400">
                    {isZh ? '包含手续费的详细兑换明细' : 'Detailed breakdown including fees'}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {calculatedResult ? (
                    <div className="space-y-4">
                      <div className="p-4 bg-blue-500/10 rounded-lg border-2 border-blue-500/30">
                        <div className="text-sm text-blue-400 mb-2">
                          {isZh ? '您将支付' : 'You will pay'}
                        </div>
                        <div className="text-3xl font-bold text-white">
                          {calculatedResult.from_amount.toLocaleString()} {calculatedResult.from_token}
                        </div>
                      </div>

                      <div className="flex items-center justify-center">
                        <ArrowRightLeft className="w-6 h-6 text-gray-500" />
                      </div>

                      <div className="p-4 bg-emerald-500/10 rounded-lg border-2 border-emerald-500/30">
                        <div className="text-sm text-emerald-400 mb-2">
                          {isZh ? '您将收到' : 'You will receive'}
                        </div>
                        <div className="text-3xl font-bold text-white">
                          {calculatedResult.final_amount.toLocaleString()} {calculatedResult.to_token}
                        </div>
                      </div>

                      <div className="space-y-2 p-4 bg-slate-800/50 rounded-lg border border-white/10">
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{isZh ? '汇率' : 'Exchange Rate'}:</span>
                          <span className="font-mono text-white">
                            1 {calculatedResult.from_token} = {calculatedResult.rate.toFixed(6)} {calculatedResult.to_token}
                          </span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{isZh ? '手续费率' : 'Fee Rate'}:</span>
                          <span className="text-white">{calculatedResult.fee_percentage}%</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{isZh ? '手续费' : 'Fee Amount'}:</span>
                          <span className="text-red-400">
                            {calculatedResult.fee_amount.toFixed(6)} {calculatedResult.to_token}
                          </span>
                        </div>
                        <div className="flex justify-between text-sm border-t border-white/10 pt-2">
                          <span className="text-gray-400">{isZh ? '实际到账' : 'Final Amount'}:</span>
                          <span className="font-semibold text-white">
                            {calculatedResult.final_amount.toLocaleString()} {calculatedResult.to_token}
                          </span>
                        </div>
                      </div>

                      <div className="flex items-start space-x-2 p-3 bg-amber-500/10 rounded-lg border border-amber-500/30">
                        <Info className="w-4 h-4 text-amber-400 mt-0.5" />
                        <div className="text-xs text-amber-300">
                          {isZh
                            ? '汇率会实时波动，实际兑换金额以交易时的汇率为准。'
                            : 'Exchange rates fluctuate in real-time. The actual amount will be based on the rate at the time of transaction.'}
                        </div>
                      </div>
                    </div>
                  ) : (
                    <div className="h-full flex flex-col items-center justify-center py-12 text-center">
                      <div className="w-16 h-16 bg-slate-800/50 rounded-full flex items-center justify-center mb-4 border border-white/10">
                        <ArrowRightLeft className="w-8 h-8 text-gray-500" />
                      </div>
                      <div className="text-gray-400">
                        {isZh ? '请在左侧输入兑换金额并点击计算' : 'Enter amount on the left and click calculate'}
                      </div>
                    </div>
                  )}
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          {/* 历史趋势 */}
          <TabsContent value="history" className="space-y-4">
            <Card className="bg-slate-900/50 border-white/10 backdrop-blur-xl">
              <CardHeader>
                <div className="flex items-center justify-between">
                  <div>
                    <CardTitle className="text-white">{isZh ? '汇率历史趋势' : 'Exchange Rate History'}</CardTitle>
                    <CardDescription className="text-gray-400">
                      {isZh ? '查看代币价格的历史走势' : 'View historical price trends for tokens'}
                    </CardDescription>
                  </div>
                  <div className="flex items-center space-x-2">
                    <Select value={selectedToken} onValueChange={setSelectedToken}>
                      <SelectTrigger className="w-[180px] bg-slate-800/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent className="bg-slate-900 border-white/10">
                        {rates.map((rate) => (
                          <SelectItem key={rate.token_symbol} value={rate.token_symbol} className="text-white focus:bg-white/10 focus:text-white">
                            {rate.token_symbol}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <Select value={historyPeriod} onValueChange={(v: any) => setHistoryPeriod(v)}>
                      <SelectTrigger className="w-[120px] bg-slate-800/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent className="bg-slate-900 border-white/10">
                        <SelectItem value="24h" className="text-white focus:bg-white/10 focus:text-white">{isZh ? '24小时' : '24 Hours'}</SelectItem>
                        <SelectItem value="7d" className="text-white focus:bg-white/10 focus:text-white">{isZh ? '7天' : '7 Days'}</SelectItem>
                        <SelectItem value="30d" className="text-white focus:bg-white/10 focus:text-white">{isZh ? '30天' : '30 Days'}</SelectItem>
                        <SelectItem value="90d" className="text-white focus:bg-white/10 focus:text-white">{isZh ? '90天' : '90 Days'}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </CardHeader>
              <CardContent>
                {historyLoading ? (
                  <div className="h-80 flex items-center justify-center">
                    <div className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</div>
                  </div>
                ) : history.length === 0 ? (
                  <div className="h-80 flex flex-col items-center justify-center text-center">
                    <AlertCircle className="w-12 h-12 text-gray-500 mb-4" />
                    <div className="text-gray-400">
                      {isZh ? '暂无历史数据' : 'No historical data available'}
                    </div>
                  </div>
                ) : (
                  <ResponsiveContainer width="100%" height={400}>
                    <AreaChart data={history}>
                      <defs>
                        <linearGradient id="colorPrice" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.3} />
                          <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0} />
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                      <XAxis
                        dataKey="timestamp"
                        tick={{ fill: '#94a3b8', fontSize: 12 }}
                        tickFormatter={(value) => {
                          const date = new Date(value);
                          if (historyPeriod === '24h') {
                            return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', { hour: '2-digit', minute: '2-digit' });
                          }
                          return date.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', { month: 'short', day: 'numeric' });
                        }}
                      />
                      <YAxis
                        tick={{ fill: '#94a3b8', fontSize: 12 }}
                        tickFormatter={(value) => `$${value.toFixed(4)}`}
                      />
                      <Tooltip
                        contentStyle={{
                          backgroundColor: '#1e293b',
                          border: '1px solid rgba(255,255,255,0.1)',
                          borderRadius: '8px',
                        }}
                        labelStyle={{ color: '#94a3b8' }}
                        itemStyle={{ color: '#fff' }}
                        labelFormatter={(value) => {
                          const date = new Date(value);
                          return date.toLocaleString(isZh ? 'zh-CN' : 'en-US');
                        }}
                        formatter={(value: any) => [`$${value.toFixed(6)}`, isZh ? 'USD价格' : 'USD Price']}
                      />
                      <Area
                        type="monotone"
                        dataKey="usd_price"
                        stroke="#8b5cf6"
                        strokeWidth={2}
                        fillOpacity={1}
                        fill="url(#colorPrice)"
                      />
                    </AreaChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

export default ExchangeRatesPage;
