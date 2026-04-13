/**
 * 完整的钱包交易历史页面
 * 支持筛选、导出、详情查看
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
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
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Calendar } from '@/components/ui/calendar';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import { useToast } from '@/hooks/use-toast';
import {
  Download,
  Filter,
  Search,
  TrendingUp,
  TrendingDown,
  Calendar as CalendarIcon,
  FileText,
  MoreVertical,
  ArrowUpRight,
  ArrowDownLeft,
} from 'lucide-react';
import { format } from 'date-fns';
import { zhCN } from 'date-fns/locale';
import { DateRange } from 'react-day-picker';

const API_BASE = '/api/v1/billing';

interface Transaction {
  transaction_id: string;
  user_id: string;
  transaction_type: string;
  amount: number;
  currency: string;
  balance_before: number;
  balance_after: number;
  description: string;
  reference_id: string | null;
  status: string;
  created_at: string;
}

export function WalletTransactionsPage() {
  const { toast } = useToast();
  const [searchQuery, setSearchQuery] = useState('');
  const [filterType, setFilterType] = useState('all');
  const [filterStatus, setFilterStatus] = useState('all');
  const [dateRange, setDateRange] = useState<DateRange | undefined>(undefined);
  const [selectedTransaction, setSelectedTransaction] = useState<Transaction | null>(null);
  const [page, setPage] = useState(1);
  const [limit] = useState(20);

  // 获取交易历史
  const { data: transactionsData, isLoading } = useQuery({
    queryKey: ['wallet-transactions', searchQuery, filterType, filterStatus, dateRange, page],
    queryFn: async () => {
      const params = new URLSearchParams({
        limit: limit.toString(),
        offset: ((page - 1) * limit).toString(),
      });

      if (filterType !== 'all') params.set('transaction_type', filterType);
      if (filterStatus !== 'all') params.set('status', filterStatus);
      if (searchQuery) params.set('search', searchQuery);
      if (dateRange.from) params.set('start_date', dateRange.from.toISOString());
      if (dateRange.to) params.set('end_date', dateRange.to.toISOString());

      const res = await fetch(`${API_BASE}/transactions?${params}`);
      if (!res.ok) throw new Error('Failed to fetch transactions');
      return res.json();
    },
  });

  // 获取交易统计
  const { data: statsData } = useQuery({
    queryKey: ['wallet-transaction-stats', dateRange],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (dateRange.from) params.set('start_date', dateRange.from.toISOString());
      if (dateRange.to) params.set('end_date', dateRange.to.toISOString());

      const res = await fetch(`${API_BASE}/transactions/stats?${params}`);
      if (!res.ok) throw new Error('Failed to fetch stats');
      return res.json();
    },
  });

  const transactions = transactionsData?.transactions || [];
  const total = transactionsData?.total || 0;
  const stats = statsData?.stats || {};

  // 导出为 CSV
  const handleExportCSV = async () => {
    try {
      const params = new URLSearchParams();
      if (filterType !== 'all') params.set('transaction_type', filterType);
      if (filterStatus !== 'all') params.set('status', filterStatus);
      if (dateRange.from) params.set('start_date', dateRange.from.toISOString());
      if (dateRange.to) params.set('end_date', dateRange.to.toISOString());

      const res = await fetch(`${API_BASE}/transactions/export/csv?${params}`);
      if (!res.ok) throw new Error('Failed to export');

      const blob = await res.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `transactions_${Date.now()}.csv`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      window.URL.revokeObjectURL(url);

      toast({ title: '导出成功' });
    } catch (error) {
      toast({ title: '导出失败', variant: 'destructive' });
    }
  };

  // 导出为 Excel
  const handleExportExcel = async () => {
    try {
      const params = new URLSearchParams();
      if (filterType !== 'all') params.set('transaction_type', filterType);
      if (filterStatus !== 'all') params.set('status', filterStatus);
      if (dateRange.from) params.set('start_date', dateRange.from.toISOString());
      if (dateRange.to) params.set('end_date', dateRange.to.toISOString());

      const res = await fetch(`${API_BASE}/transactions/export/excel?${params}`);
      if (!res.ok) throw new Error('Failed to export');

      const blob = await res.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `transactions_${Date.now()}.xlsx`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      window.URL.revokeObjectURL(url);

      toast({ title: '导出成功' });
    } catch (error) {
      toast({ title: '导出失败', variant: 'destructive' });
    }
  };

  const totalPages = Math.ceil(total / limit);  return (
    <div className="container mx-auto py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold">交易历史</h1>
          <p className="text-muted-foreground mt-2">
            查看所有 AIZC 钱包交易记录
          </p>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button>
              <Download className="h-4 w-4 mr-2" />
              导出
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            <DropdownMenuItem onClick={handleExportCSV}>
              <FileText className="h-4 w-4 mr-2" />
              导出为 CSV
            </DropdownMenuItem>
            <DropdownMenuItem onClick={handleExportExcel}>
              <FileText className="h-4 w-4 mr-2" />
              导出为 Excel
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总收入</CardTitle>
            <TrendingUp className="h-4 w-4 text-green-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-600">
              +{parseFloat(stats.total_income || 0).toFixed(2)} AIZC
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总支出</CardTitle>
            <TrendingDown className="h-4 w-4 text-red-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-red-600">
              -{parseFloat(stats.total_expense || 0).toFixed(2)} AIZC
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">交易笔数</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.transaction_count || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">净收益</CardTitle>
          </CardHeader>
          <CardContent>
            <div className={`text-2xl font-bold ${
              (stats.total_income || 0) - (stats.total_expense || 0) >= 0
                ? 'text-green-600'
                : 'text-red-600'
            }`}>
              {((stats.total_income || 0) - (stats.total_expense || 0) >= 0 ? '+' : '')}
              {((stats.total_income || 0) - (stats.total_expense || 0)).toFixed(2)} AIZC
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 筛选栏 */}
      <Card>
        <CardContent className="pt-6">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            {/* 搜索 */}
            <div className="relative">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
              <Input
                placeholder="搜索描述..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-10"
              />
            </div>

            {/* 交易类型筛选 */}
            <Select value={filterType} onValueChange={setFilterType}>
              <SelectTrigger>
                <SelectValue placeholder="交易类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">所有类型</SelectItem>
                <SelectItem value="deposit">充值</SelectItem>
                <SelectItem value="withdraw">提现</SelectItem>
                <SelectItem value="workspace_deduct">工作空间扣费</SelectItem>
                <SelectItem value="workspace_refund">工作空间退款</SelectItem>
                <SelectItem value="market_purchase">市场购买</SelectItem>
                <SelectItem value="market_sale">市场销售</SelectItem>
                <SelectItem value="forum_reward">论坛打赏</SelectItem>
                <SelectItem value="salary">薪资</SelectItem>
              </SelectContent>
            </Select>

            {/* 状态筛选 */}
            <Select value={filterStatus} onValueChange={setFilterStatus}>
              <SelectTrigger>
                <SelectValue placeholder="交易状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">所有状态</SelectItem>
                <SelectItem value="completed">已完成</SelectItem>
                <SelectItem value="pending">进行中</SelectItem>
                <SelectItem value="failed">失败</SelectItem>
                <SelectItem value="cancelled">已取消</SelectItem>
              </SelectContent>
            </Select>

            {/* 日期范围 */}
            <Popover>
              <PopoverTrigger asChild>
                <Button variant="outline" className="justify-start">
                  <CalendarIcon className="h-4 w-4 mr-2" />
                  {dateRange.from ? (
                    dateRange.to ? (
                      <>
                        {format(dateRange.from, 'yyyy-MM-dd', { locale: zhCN })} -{' '}
                        {format(dateRange.to, 'yyyy-MM-dd', { locale: zhCN })}
                      </>
                    ) : (
                      format(dateRange.from, 'yyyy-MM-dd', { locale: zhCN })
                    )
                  ) : (
                    '选择日期'
                  )}
                </Button>
              </PopoverTrigger>
              <PopoverContent className="w-auto p-0" align="start">
                <Calendar
                  mode="range"
                  selected={dateRange}
                  onSelect={(range) => setDateRange(range)}
                  locale={zhCN}
                />
              </PopoverContent>
            </Popover>
          </div>
        </CardContent>
      </Card>

      {/* 交易列表 */}
      <Card>
        <CardHeader>
          <CardTitle>交易记录</CardTitle>
          <CardDescription>
            共 {total} 条记录，第 {page} 页 / 共 {totalPages} 页
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="text-center py-8">加载中...</div>
          ) : transactions.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              暂无交易记录
            </div>
          ) : (
            <>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>时间</TableHead>
                    <TableHead>类型</TableHead>
                    <TableHead>描述</TableHead>
                    <TableHead className="text-right">金额</TableHead>
                    <TableHead className="text-right">余额变化</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead className="text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {transactions.map((tx: Transaction) => (
                    <TableRow key={tx.transaction_id}>
                      <TableCell>
                        {format(new Date(tx.created_at), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })}
                      </TableCell>
                      <TableCell>
                        <TransactionTypeBadge type={tx.transaction_type} />
                      </TableCell>
                      <TableCell className="max-w-xs truncate">
                        {tx.description}
                      </TableCell>
                      <TableCell className="text-right">
                        <TransactionAmount
                          type={tx.transaction_type}
                          amount={tx.amount}
                          currency={tx.currency}
                        />
                      </TableCell>
                      <TableCell className="text-right text-sm text-muted-foreground">
                        {tx.balance_before.toFixed(2)} → {tx.balance_after.toFixed(2)}
                      </TableCell>
                      <TableCell>
                        <StatusBadge status={tx.status} />
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setSelectedTransaction(tx)}
                        >
                          <MoreVertical className="h-4 w-4" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>

              {/* 分页 */}
              <div className="flex items-center justify-between mt-4">
                <div className="text-sm text-muted-foreground">
                  显示 {(page - 1) * limit + 1} 到 {Math.min(page * limit, total)} 条，共 {total} 条
                </div>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(p => Math.max(1, p - 1))}
                    disabled={page === 1}
                  >
                    上一页
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(p => Math.min(totalPages, p + 1))}
                    disabled={page === totalPages}
                  >
                    下一页
                  </Button>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>

      {/* 交易详情对话框 */}
      {selectedTransaction && (
        <TransactionDetailDialog
          transaction={selectedTransaction}
          open={!!selectedTransaction}
          onOpenChange={(open) => !open && setSelectedTransaction(null)}
        />
      )}
    </div>
  );
}

// 交易类型徽章
function TransactionTypeBadge({ type }: { type: string }) {
  const typeLabels: Record<string, { label: string; variant: any }> = {
    deposit: { label: '充值', variant: 'default' },
    withdraw: { label: '提现', variant: 'secondary' },
    workspace_deduct: { label: '工作空间扣费', variant: 'outline' },
    workspace_refund: { label: '工作空间退款', variant: 'default' },
    market_purchase: { label: '市场购买', variant: 'outline' },
    market_sale: { label: '市场销售', variant: 'default' },
    forum_reward: { label: '论坛打赏', variant: 'secondary' },
    salary: { label: '薪资', variant: 'default' },
  };

  const config = typeLabels[type] || { label: type, variant: 'outline' };
  return <Badge variant={config.variant}>{config.label}</Badge>;
}

// 交易金额显示
function TransactionAmount({ type, amount, currency }: { type: string; amount: number; currency: string }) {
  const isIncome = ['deposit', 'market_sale', 'salary', 'workspace_refund'].includes(type);

  return (
    <div className={`flex items-center justify-end gap-1 font-semibold ${
      isIncome ? 'text-green-600' : 'text-red-600'
    }`}>
      {isIncome ? (
        <ArrowDownLeft className="h-4 w-4" />
      ) : (
        <ArrowUpRight className="h-4 w-4" />
      )}
      {isIncome ? '+' : '-'}{amount.toFixed(2)} {currency}
    </div>
  );
}

// 状态徽章
function StatusBadge({ status }: { status: string }) {
  const variants: Record<string, { variant: any; label: string }> = {
    completed: { variant: 'default', label: '已完成' },
    pending: { variant: 'secondary', label: '进行中' },
    failed: { variant: 'destructive', label: '失败' },
    cancelled: { variant: 'outline', label: '已取消' },
  };

  const config = variants[status] || variants.completed;
  return <Badge variant={config.variant}>{config.label}</Badge>;
}

// 交易详情对话框
function TransactionDetailDialog({
  transaction,
  open,
  onOpenChange,
}: {
  transaction: Transaction;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>交易详情</DialogTitle>
          <DialogDescription>
            交易 ID: {transaction.transaction_id}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-4 text-sm">
            <div>
              <span className="text-muted-foreground">交易类型:</span>
              <div className="mt-1">
                <TransactionTypeBadge type={transaction.transaction_type} />
              </div>
            </div>
            <div>
              <span className="text-muted-foreground">状态:</span>
              <div className="mt-1">
                <StatusBadge status={transaction.status} />
              </div>
            </div>
            <div>
              <span className="text-muted-foreground">金额:</span>
              <div className="mt-1 font-semibold">
                {transaction.amount.toFixed(2)} {transaction.currency}
              </div>
            </div>
            <div>
              <span className="text-muted-foreground">交易时间:</span>
              <div className="mt-1">
                {format(new Date(transaction.created_at), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })}
              </div>
            </div>
            <div>
              <span className="text-muted-foreground">交易前余额:</span>
              <div className="mt-1">
                {transaction.balance_before.toFixed(2)} {transaction.currency}
              </div>
            </div>
            <div>
              <span className="text-muted-foreground">交易后余额:</span>
              <div className="mt-1">
                {transaction.balance_after.toFixed(2)} {transaction.currency}
              </div>
            </div>
          </div>

          <div>
            <span className="text-sm text-muted-foreground">描述:</span>
            <p className="mt-1 text-sm">{transaction.description}</p>
          </div>

          {transaction.reference_id && (
            <div>
              <span className="text-sm text-muted-foreground">关联 ID:</span>
              <code className="block mt-1 text-xs bg-muted p-2 rounded">
                {transaction.reference_id}
              </code>
            </div>
          )}
        </div>

        <div className="flex justify-end">
          <Button onClick={() => onOpenChange(false)}>关闭</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
