import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Search,
  Filter,
  Download,
  ArrowUpRight,
  ArrowDownLeft,
  ExternalLink,
  ChevronDown,
  ChevronUp,
  Clock,
  CheckCircle,
  XCircle,
  Loader2,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface Transaction {
  id: string;
  date: string;
  type: 'send' | 'receive' | 'swap' | 'stake';
  token: string;
  amount: number;
  value: number;
  from: string;
  to: string;
  status: 'completed' | 'pending' | 'failed';
  fee: number;
  hash: string;
}

interface TransactionHistoryProps {
  transactions?: Transaction[];
}

export function TransactionHistory({
  transactions = [
    { id: '1', date: '2026-03-30 14:30', type: 'send', token: 'ETH', amount: 0.5, value: 1750, from: '0x1234...5678', to: '0xabcd...efgh', status: 'completed', fee: 0.001, hash: '0xabc...' },
    { id: '2', date: '2026-03-30 12:15', type: 'receive', token: 'USDC', amount: 1000, value: 1000, from: '0x9876...5432', to: '0x1234...5678', status: 'completed', fee: 0, hash: '0xdef...' },
    { id: '3', date: '2026-03-29 18:45', type: 'swap', token: 'GAAS', amount: 500, value: 375, from: '0x1234...5678', to: '0xswap...pool', status: 'pending', fee: 0.002, hash: '0xghi...' },
    { id: '4', date: '2026-03-29 10:20', type: 'stake', token: 'ETH', amount: 2, value: 7000, from: '0x1234...5678', to: '0xstake...contract', status: 'completed', fee: 0.001, hash: '0xjkl...' },
    { id: '5', date: '2026-03-28 16:00', type: 'send', token: 'USDT', amount: 500, value: 500, from: '0x1234...5678', to: '0xmnop...qrst', status: 'failed', fee: 0.001, hash: '0xmno...' },
    { id: '6', date: '2026-03-28 09:30', type: 'receive', token: 'GAAS', amount: 2000, value: 1500, from: '0xuvwx...yzab', to: '0x1234...5678', status: 'completed', fee: 0, hash: '0xpqr...' },
  ],
}: TransactionHistoryProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedType, setSelectedType] = useState<string>('all');
  const [selectedStatus, setSelectedStatus] = useState<string>('all');
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const filteredTransactions = transactions.filter((tx) => {
    const matchesSearch = tx.token.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         tx.hash.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         tx.from.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         tx.to.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesType = selectedType === 'all' || tx.type === selectedType;
    const matchesStatus = selectedStatus === 'all' || tx.status === selectedStatus;
    return matchesSearch && matchesType && matchesStatus;
  });

  const getTypeIcon = (type: Transaction['type']) => {
    switch (type) {
      case 'send':
        return ArrowUpRight;
      case 'receive':
        return ArrowDownLeft;
      case 'swap':
        return ExternalLink;
      case 'stake':
        return CheckCircle;
      default:
        return ExternalLink;
    }
  };

  const getTypeColor = (type: Transaction['type']) => {
    switch (type) {
      case 'send':
        return 'text-red-400 bg-red-500/10';
      case 'receive':
        return 'text-emerald-400 bg-emerald-500/10';
      case 'swap':
        return 'text-blue-400 bg-blue-500/10';
      case 'stake':
        return 'text-purple-400 bg-purple-500/10';
      default:
        return 'text-slate-400 bg-slate-500/10';
    }
  };

  const getStatusIcon = (status: Transaction['status']) => {
    switch (status) {
      case 'completed':
        return CheckCircle;
      case 'pending':
        return Loader2;
      case 'failed':
        return XCircle;
      default:
        return Clock;
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '交易历史' : 'Transaction History'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '查看您的所有交易记录' : 'View all your transaction records'}
            </p>
          </div>
          <Button variant="outline" className="border-slate-700 text-slate-300">
            <Download className="w-4 h-4 mr-2" />
            {isZh ? '导出记录' : 'Export Records'}
          </Button>
        </div>
      </FadeIn>

      {/* Summary Cards */}
      <FadeIn delay={0.1}>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          {[
            {
              label: isZh ? '总交易' : 'Total Transactions',
              value: String(transactions.length),
              icon: Clock,
              color: 'from-blue-500 to-cyan-500',
            },
            {
              label: isZh ? '发送金额' : 'Total Sent',
              value: `$${transactions
                .filter(t => t.type === 'send')
                .reduce((sum, t) => sum + t.value, 0)
                .toLocaleString()}`,
              icon: ArrowUpRight,
              color: 'from-red-500 to-pink-500',
            },
            {
              label: isZh ? '接收金额' : 'Total Received',
              value: `$${transactions
                .filter(t => t.type === 'receive')
                .reduce((sum, t) => sum + t.value, 0)
                .toLocaleString()}`,
              icon: ArrowDownLeft,
              color: 'from-emerald-500 to-teal-500',
            },
            {
              label: isZh ? '网络费用' : 'Total Fees',
              value: `$${transactions
                .reduce((sum, t) => sum + t.fee, 0)
                .toFixed(3)} ETH`,
              icon: ExternalLink,
              color: 'from-amber-500 to-orange-500',
            },
          ].map((stat) => (
            <GlassCard key={stat.label} className="p-4">
              <div className="flex items-center gap-3">
                <div className={cn(
                  'w-10 h-10 rounded-lg bg-gradient-to-br flex items-center justify-center',
                  stat.color
                )}>
                  <stat.icon className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{stat.label}</p>
                  <p className="text-white font-semibold text-lg">{stat.value}</p>
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>

      {/* Filters */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-4">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
              <Input
                placeholder={isZh ? '搜索交易哈希或代币...' : 'Search by hash or token...'}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-10 bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500"
              />
            </div>
            <Select value={selectedType} onValueChange={setSelectedType}>
              <SelectTrigger className="w-[180px] bg-slate-800/50 border-slate-700 text-white">
                <Filter className="w-4 h-4 mr-2" />
                <SelectValue placeholder={isZh ? '交易类型' : 'Type'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-slate-700">
                <SelectItem value="all">{isZh ? '全部类型' : 'All Types'}</SelectItem>
                <SelectItem value="send">{isZh ? '发送' : 'Send'}</SelectItem>
                <SelectItem value="receive">{isZh ? '接收' : 'Receive'}</SelectItem>
                <SelectItem value="swap">{isZh ? '兑换' : 'Swap'}</SelectItem>
                <SelectItem value="stake">{isZh ? '质押' : 'Stake'}</SelectItem>
              </SelectContent>
            </Select>
            <Select value={selectedStatus} onValueChange={setSelectedStatus}>
              <SelectTrigger className="w-[180px] bg-slate-800/50 border-slate-700 text-white">
                <Filter className="w-4 h-4 mr-2" />
                <SelectValue placeholder={isZh ? '状态' : 'Status'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-slate-700">
                <SelectItem value="all">{isZh ? '全部状态' : 'All Status'}</SelectItem>
                <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
                <SelectItem value="pending">{isZh ? '处理中' : 'Pending'}</SelectItem>
                <SelectItem value="failed">{isZh ? '失败' : 'Failed'}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Transaction Table */}
      <FadeIn delay={0.3}>
        <GlassCard className="overflow-hidden" hover={false}>
          <Table>
            <TableHeader>
              <TableRow className="border-slate-700/50 hover:bg-transparent">
                <TableHead className="text-slate-400">{isZh ? '日期' : 'Date'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '类型' : 'Type'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '代币' : 'Token'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '金额' : 'Amount'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '价值' : 'Value'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead className="text-slate-400 w-10"></TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredTransactions.map((tx) => {
                const Icon = getTypeIcon(tx.type);
                const StatusIcon = getStatusIcon(tx.status);
                const isExpanded = expandedRow === tx.id;
                return (
                  <TableRow
                    key={tx.id}
                    className="border-slate-700/50 hover:bg-slate-800/50 cursor-pointer"
                    onClick={() => setExpandedRow(isExpanded ? null : tx.id)}
                  >
                    <TableCell className="text-slate-300">{tx.date}</TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <div className={cn(
                          'w-8 h-8 rounded-lg flex items-center justify-center',
                          getTypeColor(tx.type)
                        )}>
                          <Icon className="w-4 h-4" />
                        </div>
                        <span className="text-white capitalize">{tx.type}</span>
                      </div>
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <div className="w-8 h-8 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                          <span className="text-white text-xs font-bold">{tx.token.slice(0, 2)}</span>
                        </div>
                        <span className="text-white">{tx.token}</span>
                      </div>
                    </TableCell>
                    <TableCell className={cn(
                      'font-medium',
                      tx.type === 'send' || tx.type === 'swap' || tx.type === 'stake'
                        ? 'text-red-400'
                        : 'text-emerald-400'
                    )}>
                      {tx.type === 'send' || tx.type === 'swap' || tx.type === 'stake' ? '-' : '+'}{tx.amount} {tx.token}
                    </TableCell>
                    <TableCell className="text-white">${tx.value.toLocaleString()}</TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <StatusIcon className={cn(
                          'w-4 h-4',
                          tx.status === 'completed' && 'text-emerald-400',
                          tx.status === 'pending' && 'text-amber-400 animate-spin',
                          tx.status === 'failed' && 'text-red-400'
                        )} />
                        <Badge
                          variant="secondary"
                          className={cn(
                            tx.status === 'completed' && 'bg-emerald-500/10 text-emerald-400',
                            tx.status === 'pending' && 'bg-amber-500/10 text-amber-400',
                            tx.status === 'failed' && 'bg-red-500/10 text-red-400'
                          )}
                        >
                          {tx.status === 'completed'
                            ? (isZh ? '已完成' : 'Completed')
                            : tx.status === 'pending'
                            ? (isZh ? '处理中' : 'Pending')
                            : (isZh ? '失败' : 'Failed')}
                        </Badge>
                      </div>
                    </TableCell>
                    <TableCell>
                      {isExpanded ? (
                        <ChevronUp className="w-4 h-4 text-slate-500" />
                      ) : (
                        <ChevronDown className="w-4 h-4 text-slate-500" />
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        </GlassCard>
      </FadeIn>
    </div>
  );
}

export default TransactionHistory;
