/**
 * 结算页面
 * Settlement Page
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DollarSign,
  Download,
  Calendar,
  CheckCircle,
  Clock,
  AlertCircle,
  ArrowUpRight,
  ArrowDownRight,
  Wallet,
  CreditCard,
  TrendingUp,
  FileText,
  MoreHorizontal,
} from 'lucide-react';
import { motion } from 'framer-motion';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  LineChart,
  Line,
} from 'recharts';

interface SettlementRecord {
  id: string;
  period: string;
  amount: number;
  orders: number;
  status: 'pending' | 'processing' | 'completed';
  createdAt: string;
  settledAt?: string;
  method: string;
  transactionId?: string;
}

const mockSettlements: SettlementRecord[] = [
  {
    id: 'SET-2026-03',
    period: '2026年3月',
    amount: 12580,
    orders: 156,
    status: 'completed',
    createdAt: '2026-03-01',
    settledAt: '2026-04-05',
    method: 'AIZC',
    transactionId: '0x1234...5678',
  },
  {
    id: 'SET-2026-02',
    period: '2026年2月',
    amount: 9850,
    orders: 128,
    status: 'completed',
    createdAt: '2026-02-01',
    settledAt: '2026-03-05',
    method: 'AIZC',
    transactionId: '0xabcd...efgh',
  },
  {
    id: 'SET-2026-01',
    period: '2026年1月',
    amount: 8200,
    orders: 98,
    status: 'completed',
    createdAt: '2026-01-01',
    settledAt: '2026-02-05',
    method: 'AIZC',
    transactionId: '0xwxyz...1234',
  },
];

const monthlyData = [
  { month: '1月', revenue: 8200, settlement: 8200 },
  { month: '2月', revenue: 9850, settlement: 9850 },
  { month: '3月', revenue: 12580, settlement: 0 },
];

export function Settlement() {
  const { isZh } = useLanguage();
  const [selectedSettlement, setSelectedSettlement] = useState<SettlementRecord | null>(null);
  const [showDetailDialog, setShowDetailDialog] = useState(false);
  const [timeRange, setTimeRange] = useState('3m');

  const totalRevenue = mockSettlements.reduce((sum, s) => sum + s.amount, 0);
  const pendingAmount = mockSettlements
    .filter((s) => s.status === 'pending')
    .reduce((sum, s) => sum + s.amount, 0);

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const getStatusConfig = (status: string) => {
    switch (status) {
      case 'completed':
        return {
          label: isZh ? '已结算' : 'Completed',
          color: 'bg-green-500/20 text-green-400',
          icon: CheckCircle,
        };
      case 'processing':
        return {
          label: isZh ? '处理中' : 'Processing',
          color: 'bg-blue-500/20 text-blue-400',
          icon: Clock,
        };
      case 'pending':
        return {
          label: isZh ? '待结算' : 'Pending',
          color: 'bg-amber-500/20 text-amber-400',
          icon: AlertCircle,
        };
      default:
        return {
          label: status,
          color: 'bg-slate-500/20 text-slate-400',
          icon: AlertCircle,
        };
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white mb-2 flex items-center gap-3">
            <DollarSign className="w-8 h-8 text-orange-400" />
            {isZh ? '结算管理' : 'Settlement'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '查看您的销售结算记录和收款情况' : 'View your sales settlement records and payment status'}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {['1m', '3m', '6m', '1y'].map((range) => (
            <Button
              key={range}
              variant={timeRange === range ? 'default' : 'outline'}
              size="sm"
              onClick={() => setTimeRange(range)}
              className={
                timeRange === range
                  ? 'bg-orange-500 hover:bg-orange-600'
                  : 'border-white/10 text-white hover:bg-white/10'
              }
            >
              {range === '1m' && (isZh ? '1个月' : '1 Month')}
              {range === '3m' && (isZh ? '3个月' : '3 Months')}
              {range === '6m' && (isZh ? '6个月' : '6 Months')}
              {range === '1y' && (isZh ? '1年' : '1 Year')}
            </Button>
          ))}
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
        >
          <Card className="bg-slate-800/50 border-white/5">
            <CardContent className="p-6">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-lg bg-green-500/20 flex items-center justify-center">
                  <Wallet className="w-6 h-6 text-green-400" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{isZh ? '累计结算' : 'Total Settled'}</p>
                  <p className="text-2xl font-bold text-white">{formatPrice(totalRevenue)}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
        >
          <Card className="bg-slate-800/50 border-white/5">
            <CardContent className="p-6">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-lg bg-amber-500/20 flex items-center justify-center">
                  <Clock className="w-6 h-6 text-amber-400" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{isZh ? '待结算' : 'Pending'}</p>
                  <p className="text-2xl font-bold text-white">{formatPrice(pendingAmount)}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
        >
          <Card className="bg-slate-800/50 border-white/5">
            <CardContent className="p-6">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-lg bg-blue-500/20 flex items-center justify-center">
                  <TrendingUp className="w-6 h-6 text-blue-400" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{isZh ? '本月增长' : 'This Month Growth'}</p>
                  <p className="text-2xl font-bold text-white flex items-center gap-2">
                    +27.7%
                    <ArrowUpRight className="w-5 h-5 text-green-400" />
                  </p>
                </div>
              </div>
            </CardContent>
          </Card>
        </motion.div>
      </div>

      {/* Chart */}
      <Card className="bg-slate-800/50 border-white/5">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2">
            <TrendingUp className="w-5 h-5 text-orange-400" />
            {isZh ? '结算趋势' : 'Settlement Trend'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="h-[300px]">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={monthlyData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="month" stroke="#64748b" />
                <YAxis stroke="#64748b" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#1e293b',
                    border: '1px solid #334155',
                    borderRadius: '8px',
                  }}
                  labelStyle={{ color: '#94a3b8' }}
                />
                <Bar dataKey="revenue" fill="#f97316" radius={[4, 4, 0, 0]} />
                <Bar dataKey="settlement" fill="#10b981" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </CardContent>
      </Card>

      {/* Settlement History */}
      <Card className="bg-slate-800/50 border-white/5">
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-white flex items-center gap-2">
            <FileText className="w-5 h-5 text-orange-400" />
            {isZh ? '结算记录' : 'Settlement History'}
          </CardTitle>
          <Button variant="ghost" size="sm" className="text-slate-400 hover:text-white">
            <Download className="w-4 h-4 mr-2" />
            {isZh ? '导出' : 'Export'}
          </Button>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow className="border-white/5">
                <TableHead className="text-slate-400">{isZh ? '结算周期' : 'Period'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '订单数' : 'Orders'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '金额' : 'Amount'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '结算方式' : 'Method'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '结算日期' : 'Settled Date'}</TableHead>
                <TableHead className="text-slate-400 text-right">{isZh ? '操作' : 'Action'}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {mockSettlements.map((settlement) => {
                const status = getStatusConfig(settlement.status);
                const StatusIcon = status.icon;

                return (
                  <TableRow key={settlement.id} className="border-white/5">
                    <TableCell className="font-medium text-white">
                      {settlement.period}
                    </TableCell>
                    <TableCell className="text-slate-400">
                      {settlement.orders} {isZh ? '笔' : 'orders'}
                    </TableCell>
                    <TableCell className="text-white font-medium">
                      {formatPrice(settlement.amount)}
                    </TableCell>
                    <TableCell>
                      <Badge variant="secondary" className="bg-slate-700 text-slate-300">
                        {settlement.method}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Badge className={status.color}>
                        <StatusIcon className="w-3 h-3 mr-1" />
                        {status.label}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-slate-400">
                      {settlement.settledAt || '-'}
                    </TableCell>
                    <TableCell className="text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                          setSelectedSettlement(settlement);
                          setShowDetailDialog(true);
                        }}
                        className="text-orange-400 hover:text-orange-300"
                      >
                        {isZh ? '详情' : 'Details'}
                      </Button>
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* Settlement Rules */}
      <Card className="bg-slate-800/50 border-white/5">
        <CardContent className="p-6">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <AlertCircle className="w-5 h-5 text-orange-400" />
            {isZh ? '结算规则' : 'Settlement Rules'}
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="space-y-3">
              <div className="flex items-start gap-3">
                <div className="w-6 h-6 rounded-full bg-orange-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <span className="text-xs text-orange-400 font-medium">1</span>
                </div>
                <p className="text-slate-400 text-sm">
                  {isZh
                    ? '每月5日自动结算上个月的销售额'
                    : 'Automatic settlement on the 5th of each month for the previous month'}
                </p>
              </div>
              <div className="flex items-start gap-3">
                <div className="w-6 h-6 rounded-full bg-orange-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <span className="text-xs text-orange-400 font-medium">2</span>
                </div>
                <p className="text-slate-400 text-sm">
                  {isZh
                    ? '平台收取10%服务费，剩余90%结算给商家'
                    : 'Platform charges 10% service fee, 90% settled to merchant'}
                </p>
              </div>
              <div className="flex items-start gap-3">
                <div className="w-6 h-6 rounded-full bg-orange-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <span className="text-xs text-orange-400 font-medium">3</span>
                </div>
                <p className="text-slate-400 text-sm">
                  {isZh
                    ? '支持AIZC、AIT代币结算'
                    : 'Support AIZC, AIT token settlement'}
                </p>
              </div>
            </div>
            <div className="space-y-3">
              <div className="flex items-start gap-3">
                <div className="w-6 h-6 rounded-full bg-orange-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <span className="text-xs text-orange-400 font-medium">4</span>
                </div>
                <p className="text-slate-400 text-sm">
                  {isZh
                    ? '退款订单将自动从结算金额中扣除'
                    : 'Refund orders will be automatically deducted from settlement amount'}
                </p>
              </div>
              <div className="flex items-start gap-3">
                <div className="w-6 h-6 rounded-full bg-orange-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <span className="text-xs text-orange-400 font-medium">5</span>
                </div>
                <p className="text-slate-400 text-sm">
                  {isZh
                    ? '结算完成后可在钱包中查看余额'
                    : 'View balance in wallet after settlement completes'}
                </p>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Detail Dialog */}
      <Dialog open={showDetailDialog} onOpenChange={setShowDetailDialog}>
        <DialogContent className="bg-slate-800 border-white/10 max-w-lg">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-2">
              <FileText className="w-5 h-5 text-orange-400" />
              {isZh ? '结算详情' : 'Settlement Details'}
            </DialogTitle>
          </DialogHeader>

          {selectedSettlement && (
            <div className="space-y-4 mt-4">
              <div className="p-4 bg-slate-700/30 rounded-lg">
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '结算编号' : 'Settlement ID'}</span>
                  <span className="font-mono text-white">{selectedSettlement.id}</span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '结算周期' : 'Period'}</span>
                  <span className="text-white">{selectedSettlement.period}</span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '订单数量' : 'Orders'}</span>
                  <span className="text-white">{selectedSettlement.orders} {isZh ? '笔' : 'orders'}</span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '结算金额' : 'Amount'}</span>
                  <span className="text-xl font-bold text-white">
                    {formatPrice(selectedSettlement.amount)}
                  </span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '结算方式' : 'Method'}</span>
                  <Badge variant="secondary" className="bg-slate-700 text-slate-300">
                    {selectedSettlement.method}
                  </Badge>
                </div>
                {selectedSettlement.transactionId && (
                  <div className="flex items-center justify-between">
                    <span className="text-slate-400">{isZh ? '交易哈希' : 'Transaction Hash'}</span>
                    <span className="font-mono text-sm text-slate-300">
                      {selectedSettlement.transactionId}
                    </span>
                  </div>
                )}
              </div>

              <div className="flex gap-3">
                <Button
                  variant="outline"
                  className="flex-1 border-white/10 text-white hover:bg-white/10"
                >
                  <Download className="w-4 h-4 mr-2" />
                  {isZh ? '下载凭证' : 'Download Receipt'}
                </Button>
                <Button className="flex-1 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90">
                  {isZh ? '查看交易' : 'View Transaction'}
                </Button>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}
