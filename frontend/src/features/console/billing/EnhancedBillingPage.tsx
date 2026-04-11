import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../../components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { useLanguage } from '../../../context/LanguageContext';
import { CreditCard, Coins, ArrowUpDown, Download, Plus, TrendingUp, Wallet, DollarSign } from 'lucide-react';
import { apiClient } from '../../../services/api';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '../../../components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../components/ui/select';

interface TokenBalance {
  token: 'AIZC' | 'AIT' | 'USDC' | 'USDT';
  balance: number;
  usdValue: number;
  change24h: number;
}

interface Transaction {
  id: string;
  type: 'ai_model' | 'platform_service' | 'deposit' | 'withdraw' | 'exchange';
  token: string;
  amount: number;
  usdValue: number;
  status: 'completed' | 'pending' | 'failed';
  timestamp: string;
  description: string;
}

export default function EnhancedBillingPage() {
  const { isZh } = useLanguage();
  const [tab, setTab] = useState('overview');
  const [showDepositDialog, setShowDepositDialog] = useState(false);
  const [showExchangeDialog, setShowExchangeDialog] = useState(false);
  const [fromToken, setFromToken] = useState('AIZC');
  const [toToken, setToToken] = useState('AIT');
  const [exchangeAmount, setExchangeAmount] = useState('');

  // 获取多代币余额
  const { data: balances, isLoading: balancesLoading } = useQuery<TokenBalance[]>({
    queryKey: ['token-balances'],
    queryFn: async () => {
      const res = await apiClient.get('/v2/billing/balances');
      return res.data;
    },
  });

  // 获取交易历史
  const { data: transactions, isLoading: transactionsLoading } = useQuery<Transaction[]>({
    queryKey: ['billing-transactions'],
    queryFn: async () => {
      const res = await apiClient.get('/v2/billing/transactions');
      return res.data;
    },
  });

  // 获取汇率
  const { data: exchangeRates } = useQuery({
    queryKey: ['exchange-rates'],
    queryFn: async () => {
      const res = await apiClient.get('/v2/billing/exchange-rates');
      return res.data;
    },
  });

  const totalUsdValue = useMemo(() => {
    return balances?.reduce((sum, b) => sum + b.usdValue, 0) || 0;
  }, [balances]);

  const tokenColors = {
    AIZC: '#8b5cf6',
    AIT: '#3b82f6',
    USDC: '#10b981',
    USDT: '#22c55e',
  };

  const pieData = useMemo(() => {
    return balances?.map(b => ({ name: b.token, value: b.usdValue })) || [];
  }, [balances]);

  const handleExchange = async () => {
    await apiClient.post('/v2/billing/exchange', {
      fromToken,
      toToken,
      amount: parseFloat(exchangeAmount),
    });
    setShowExchangeDialog(false);
  };

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="flex items-center justify-between mb-4">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900">
              <Wallet className="w-6 h-6" />
              {isZh ? '多代币计费中心' : 'Multi-Token Billing'}
            </div>
            <div className="text-sm text-gray-600 mt-1">
              {isZh ? '管理您的 AIZC、AIT、USDC、USDT 资产' : 'Manage your AIZC, AIT, USDC, USDT assets'}
            </div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => setShowExchangeDialog(true)}>
              <ArrowUpDown className="w-4 h-4 mr-1" />
              {isZh ? '兑换' : 'Exchange'}
            </Button>
            <Button onClick={() => setShowDepositDialog(true)}>
              <Plus className="w-4 h-4 mr-1" />
              {isZh ? '充值' : 'Deposit'}
            </Button>
          </div>
        </div>

        {/* 总资产卡片 */}
        <Card className="mb-4 bg-gradient-to-r from-purple-500 to-blue-500 text-white">
          <CardContent className="p-6">
            <div className="text-sm opacity-90">{isZh ? '总资产价值' : 'Total Assets Value'}</div>
            <div className="text-4xl font-bold mt-2">${totalUsdValue.toFixed(2)}</div>
            <div className="text-sm opacity-90 mt-1">≈ {totalUsdValue.toFixed(2)} USD</div>
          </CardContent>
        </Card>

        {/* 代币余额卡片 */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {balancesLoading ? (
            [1, 2, 3, 4].map(i => (
              <Card key={i}>
                <CardContent className="p-4">
                  <div className="h-20 bg-gray-100 animate-pulse rounded" />
                </CardContent>
              </Card>
            ))
          ) : (
            balances?.map(balance => (
              <Card key={balance.token}>
                <CardContent className="p-4">
                  <div className="flex items-center justify-between mb-2">
                    <div className="flex items-center gap-2">
                      <Coins className="w-5 h-5" style={{ color: tokenColors[balance.token] }} />
                      <span className="font-semibold">{balance.token}</span>
                    </div>
                    <span className={`text-xs ${balance.change24h >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                      {balance.change24h >= 0 ? '+' : ''}{balance.change24h.toFixed(2)}%
                    </span>
                  </div>
                  <div className="text-2xl font-bold">{balance.balance.toFixed(2)}</div>
                  <div className="text-xs text-gray-500">≈ ${balance.usdValue.toFixed(2)}</div>
                </CardContent>
              </Card>
            ))
          )}
        </div>

        <Card>
          <CardContent className="p-4">
            <Tabs value={tab} onValueChange={setTab}>
              <TabsList className="grid grid-cols-4">
                <TabsTrigger value="overview">{isZh ? '概览' : 'Overview'}</TabsTrigger>
                <TabsTrigger value="transactions">{isZh ? '交易记录' : 'Transactions'}</TabsTrigger>
                <TabsTrigger value="analytics">{isZh ? '分析' : 'Analytics'}</TabsTrigger>
                <TabsTrigger value="settings">{isZh ? '设置' : 'Settings'}</TabsTrigger>
              </TabsList>

              {/* 概览 */}
              <TabsContent value="overview" className="mt-4 space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <Card>
                    <CardHeader>
                      <CardTitle className="text-sm">{isZh ? '资产分布' : 'Asset Distribution'}</CardTitle>
                    </CardHeader>
                    <CardContent>
                      <ResponsiveContainer width="100%" height={200}>
                        <PieChart>
                          <Pie data={pieData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80}>
                            {pieData.map((entry, index) => (
                              <Cell key={`cell-${index}`} fill={tokenColors[entry.name as keyof typeof tokenColors]} />
                            ))}
                          </Pie>
                          <Tooltip />
                        </PieChart>
                      </ResponsiveContainer>
                    </CardContent>
                  </Card>

                  <Card>
                    <CardHeader>
                      <CardTitle className="text-sm">{isZh ? '消费统计' : 'Spending Stats'}</CardTitle>
                    </CardHeader>
                    <CardContent>
                      <div className="space-y-3">
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-gray-600">{isZh ? 'AI 模型消费 (AIT)' : 'AI Model (AIT)'}</span>
                          <span className="font-semibold">1,234.56 AIT</span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-gray-600">{isZh ? '平台服务 (AIZC)' : 'Platform (AIZC)'}</span>
                          <span className="font-semibold">567.89 AIZC</span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-gray-600">{isZh ? '本月总计' : 'This Month'}</span>
                          <span className="font-semibold text-purple-600">$1,802.45</span>
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                </div>
              </TabsContent>

              {/* 交易记录 */}
              <TabsContent value="transactions" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b bg-gray-50">
                        <th className="text-left py-3 px-4">{isZh ? '时间' : 'Time'}</th>
                        <th className="text-left py-3 px-4">{isZh ? '类型' : 'Type'}</th>
                        <th className="text-left py-3 px-4">{isZh ? '代币' : 'Token'}</th>
                        <th className="text-right py-3 px-4">{isZh ? '数量' : 'Amount'}</th>
                        <th className="text-right py-3 px-4">{isZh ? '价值' : 'Value'}</th>
                        <th className="text-center py-3 px-4">{isZh ? '状态' : 'Status'}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {transactions?.map(tx => (
                        <tr key={tx.id} className="border-b hover:bg-gray-50">
                          <td className="py-3 px-4">{new Date(tx.timestamp).toLocaleString()}</td>
                          <td className="py-3 px-4">{tx.description}</td>
                          <td className="py-3 px-4">
                            <span className="font-mono font-semibold" style={{ color: tokenColors[tx.token as keyof typeof tokenColors] }}>
                              {tx.token}
                            </span>
                          </td>
                          <td className="text-right py-3 px-4">{tx.amount.toFixed(2)}</td>
                          <td className="text-right py-3 px-4">${tx.usdValue.toFixed(2)}</td>
                          <td className="text-center py-3 px-4">
                            <span className={`px-2 py-1 rounded-full text-xs ${
                              tx.status === 'completed' ? 'bg-green-100 text-green-800' :
                              tx.status === 'pending' ? 'bg-yellow-100 text-yellow-800' :
                              'bg-red-100 text-red-800'
                            }`}>
                              {tx.status}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              {/* 分析 */}
              <TabsContent value="analytics" className="mt-4">
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm">{isZh ? '消费趋势' : 'Spending Trend'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="h-64 bg-gray-50 rounded-md border border-dashed flex items-center justify-center">
                      <div className="text-gray-400">{isZh ? '图表开发中...' : 'Chart in development...'}</div>
                    </div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* 设置 */}
              <TabsContent value="settings" className="mt-4">
                <Card>
                  <CardHeader>
                    <CardTitle>{isZh ? '计费设置' : 'Billing Settings'}</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      <label className="text-sm font-medium">{isZh ? '默认支付代币' : 'Default Payment Token'}</label>
                      <Select defaultValue="AIT">
                        <SelectTrigger className="mt-1">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="AIZC">AIZC</SelectItem>
                          <SelectItem value="AIT">AIT</SelectItem>
                          <SelectItem value="USDC">USDC</SelectItem>
                          <SelectItem value="USDT">USDT</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                    <div>
                      <label className="text-sm font-medium">{isZh ? '余额预警阈值' : 'Low Balance Alert'}</label>
                      <Input type="number" placeholder="100" className="mt-1" />
                    </div>
                  </CardContent>
                </Card>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>

        {/* 兑换对话框 */}
        <Dialog open={showExchangeDialog} onOpenChange={setShowExchangeDialog}>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{isZh ? '代币兑换' : 'Token Exchange'}</DialogTitle>
            </DialogHeader>
            <div className="space-y-4">
              <div>
                <label className="text-sm">{isZh ? '从' : 'From'}</label>
                <Select value={fromToken} onValueChange={setFromToken}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="AIZC">AIZC</SelectItem>
                    <SelectItem value="AIT">AIT</SelectItem>
                    <SelectItem value="USDC">USDC</SelectItem>
                    <SelectItem value="USDT">USDT</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div>
                <label className="text-sm">{isZh ? '到' : 'To'}</label>
                <Select value={toToken} onValueChange={setToToken}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="AIZC">AIZC</SelectItem>
                    <SelectItem value="AIT">AIT</SelectItem>
                    <SelectItem value="USDC">USDC</SelectItem>
                    <SelectItem value="USDT">USDT</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div>
                <label className="text-sm">{isZh ? '数量' : 'Amount'}</label>
                <Input type="number" value={exchangeAmount} onChange={e => setExchangeAmount(e.target.value)} />
              </div>
              {exchangeRates && (
                <div className="text-sm text-gray-600">
                  {isZh ? '汇率' : 'Rate'}: 1 {fromToken} = {exchangeRates[`${fromToken}_${toToken}`]} {toToken}
                </div>
              )}
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setShowExchangeDialog(false)}>{isZh ? '取消' : 'Cancel'}</Button>
              <Button onClick={handleExchange}>{isZh ? '兑换' : 'Exchange'}</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>
    </div>
  );
}
