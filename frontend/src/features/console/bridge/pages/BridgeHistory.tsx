import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Search,
  Filter,
  Download,
  Clock,
  CheckCircle,
  XCircle,
  ArrowRight,
  ExternalLink,
  ChevronDown,
  ChevronUp,
  RefreshCw,
  Shield,
  AlertCircle,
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

interface BridgeTransaction {
  id: string;
  date: string;
  fromChain: string;
  toChain: string;
  token: string;
  amount: number;
  status: 'pending' | 'completed' | 'failed';
  txHash: string;
  fee: number;
  duration: string;
}

interface BridgeHistoryProps {
  transactions?: BridgeTransaction[];
}

export function BridgeHistory({
  transactions = [
    { id: '1', date: '2026-03-30 14:30', fromChain: 'Ethereum', toChain: 'Aptos', token: 'USDC', amount: 1000, status: 'completed', txHash: '0xabc...def', fee: 2.5, duration: '15 min' },
    { id: '2', date: '2026-03-29 10:15', fromChain: 'BSC', toChain: 'Ethereum', token: 'USDT', amount: 500, status: 'completed', txHash: '0xdef...ghi', fee: 1.8, duration: '22 min' },
    { id: '3', date: '2026-03-28 16:45', fromChain: 'Ethereum', toChain: 'Aptos', token: 'ETH', amount: 0.5, status: 'pending', txHash: '0xghi...jkl', fee: 3.2, duration: '-' },
    { id: '4', date: '2026-03-28 09:20', fromChain: 'Arbitrum', toChain: 'BSC', token: 'USDC', amount: 2000, status: 'completed', txHash: '0xjkl...mno', fee: 2.1, duration: '18 min' },
    { id: '5', date: '2026-03-27 22:10', fromChain: 'Aptos', toChain: 'Ethereum', token: 'APT', amount: 100, status: 'failed', txHash: '0xmno...pqr', fee: 0, duration: '-' },
    { id: '6', date: '2026-03-27 14:00', fromChain: 'Ethereum', toChain: 'Arbitrum', token: 'WBTC', amount: 0.1, status: 'completed', txHash: '0xpqr...stu', fee: 4.5, duration: '12 min' },
  ],
}: BridgeHistoryProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedStatus, setSelectedStatus] = useState<string>('all');
  const [selectedChain, setSelectedChain] = useState<string>('all');
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const filteredTransactions = transactions.filter((tx) => {
    const matchesSearch = tx.token.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         tx.txHash.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = selectedStatus === 'all' || tx.status === selectedStatus;
    const matchesChain = selectedChain === 'all' || tx.fromChain === selectedChain || tx.toChain === selectedChain;
    return matchesSearch && matchesStatus && matchesChain;
  });

  const chains = ['Ethereum', 'Aptos', 'BSC', 'Arbitrum'];

  const getStatusIcon = (status: BridgeTransaction['status']) => {
    switch (status) {
      case 'completed':
        return CheckCircle;
      case 'pending':
        return Clock;
      case 'failed':
        return XCircle;
      default:
        return Clock;
    }
  };

  const getChainColor = (chain: string) => {
    const colors: Record<string, string> = {
      'Ethereum': 'from-blue-500 to-cyan-500',
      'Aptos': 'from-emerald-500 to-teal-500',
      'BSC': 'from-amber-500 to-orange-500',
      'Arbitrum': 'from-purple-500 to-pink-500',
    };
    return colors[chain] || 'from-slate-500 to-slate-600';
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '桥接历史' : 'Bridge History'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '查看您的所有跨链交易记录' : 'View all your cross-chain transaction records'}
            </p>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" className="border-slate-700 text-slate-300">
              <RefreshCw className="w-4 h-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button variant="outline" className="border-slate-700 text-slate-300">
              <Download className="w-4 h-4 mr-2" />
              {isZh ? '导出' : 'Export'}
            </Button>
          </div>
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
              label: isZh ? '已完成' : 'Completed',
              value: String(transactions.filter(t => t.status === 'completed').length),
              icon: CheckCircle,
              color: 'from-emerald-500 to-teal-500',
            },
            {
              label: isZh ? '处理中' : 'Pending',
              value: String(transactions.filter(t => t.status === 'pending').length),
              icon: RefreshCw,
              color: 'from-amber-500 to-orange-500',
            },
            {
              label: isZh ? '总费用' : 'Total Fees',
              value: `$${transactions.reduce((sum, t) => sum + t.fee, 0).toFixed(2)}`,
              icon: Shield,
              color: 'from-purple-500 to-pink-500',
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
                placeholder={isZh ? '搜索代币或交易哈希...' : 'Search token or transaction hash...'}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-10 bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500"
              />
            </div>
            <Select value={selectedChain} onValueChange={setSelectedChain}>
              <SelectTrigger className="w-[180px] bg-slate-800/50 border-slate-700 text-white">
                <Filter className="w-4 h-4 mr-2" />
                <SelectValue placeholder={isZh ? '区块链' : 'Chain'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-slate-700">
                <SelectItem value="all">{isZh ? '全部链' : 'All Chains'}</SelectItem>
                {chains.map((chain) => (
                  <SelectItem key={chain} value={chain}>{chain}</SelectItem>
                ))}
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
                <TableHead className="text-slate-400">{isZh ? '从' : 'From'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '到' : 'To'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '代币' : 'Token'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '金额' : 'Amount'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead className="text-slate-400 w-10"></TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredTransactions.map((tx) => {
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
                          'w-6 h-6 rounded-full bg-gradient-to-br flex items-center justify-center text-xs',
                          getChainColor(tx.fromChain)
                        )}>
                          {tx.fromChain.slice(0, 2)}
                        </div>
                        <span className="text-white">{tx.fromChain}</span>
                      </div>
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <ArrowRight className="w-4 h-4 text-slate-500" />
                        <div className={cn(
                          'w-6 h-6 rounded-full bg-gradient-to-br flex items-center justify-center text-xs',
                          getChainColor(tx.toChain)
                        )}>
                          {tx.toChain.slice(0, 2)}
                        </div>
                        <span className="text-white">{tx.toChain}</span>
                      </div>
                    </TableCell>
                    <TableCell>
                      <Badge variant="secondary" className="bg-slate-700 text-white">
                        {tx.token}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-white font-medium">
                      {tx.amount} {tx.token}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <StatusIcon className={cn(
                          'w-4 h-4',
                          tx.status === 'completed' && 'text-emerald-400',
                          tx.status === 'pending' && 'text-amber-400',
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

export default BridgeHistory;
