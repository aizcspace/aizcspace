import React, { useState, useEffect } from 'react';
import { useAccount } from 'wagmi';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Search,
  Download,
  ExternalLink,
  ArrowUpRight,
  ArrowDownLeft,
  RefreshCw,
  Clock,
  CheckCircle,
  XCircle,
  AlertCircle
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';

interface Transaction {
  id: string;
  pair?: string;
  type: 'send' | 'receive' | 'swap' | 'stake' | 'unstake' | 'contract' | 'buy' | 'sell';
  size?: number;
  price?: number;
  total?: number;
  fee?: number;
  feeCurrency?: string;
  timestamp: string;
  status: 'pending' | 'confirmed' | 'failed' | 'completed';
}

const TransactionHistory: React.FC = () => {
  const { isZh } = useLanguage();
  const { address } = useAccount();
  const [searchTerm, setSearchTerm] = useState('');
  const [filterType, setFilterType] = useState<string>('all');
  const [filterStatus, setFilterStatus] = useState<string>('all');
  const [isLoading, setIsLoading] = useState(false);
  const [transactions, setTransactions] = useState<Transaction[]>([]);

  // 获取真实交易历史
  const fetchTransactions = async () => {
    setIsLoading(true);
    try {
      const response = await apiClient.get('/v2/token-economy/history', { limit: 50, offset: 0 });
      const data = response.data;

      if (data.history && Array.isArray(data.history)) {
        setTransactions(data.history);
      }
    } catch (error) {
      console.error('Failed to fetch transaction history:', error);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchTransactions();
  }, [address]);

  const filteredTransactions = transactions.filter(tx => {
    const matchesSearch = tx.pair?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         tx.id?.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesType = filterType === 'all' || tx.type === filterType;
    const matchesStatus = filterStatus === 'all' || tx.status === filterStatus ||
                         (filterStatus === 'confirmed' && tx.status === 'completed');
    return matchesSearch && matchesType && matchesStatus;
  });

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'confirmed':
        return <CheckCircle className="h-4 w-4 text-green-500" />;
      case 'pending':
        return <Clock className="h-4 w-4 text-yellow-500" />;
      case 'failed':
        return <XCircle className="h-4 w-4 text-red-500" />;
      default:
        return <AlertCircle className="h-4 w-4 text-gray-500" />;
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'confirmed':
        return 'bg-green-100 text-green-800';
      case 'pending':
        return 'bg-yellow-100 text-yellow-800';
      case 'failed':
        return 'bg-red-100 text-red-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'send':
        return <ArrowUpRight className="h-4 w-4 text-red-500" />;
      case 'receive':
        return <ArrowDownLeft className="h-4 w-4 text-green-500" />;
      case 'swap':
        return <RefreshCw className="h-4 w-4 text-blue-500" />;
      case 'stake':
        return <ArrowUpRight className="h-4 w-4 text-purple-500" />;
      case 'unstake':
        return <ArrowDownLeft className="h-4 w-4 text-purple-500" />;
      case 'contract':
        return <ExternalLink className="h-4 w-4 text-gray-500" />;
      default:
        return <ExternalLink className="h-4 w-4 text-gray-500" />;
    }
  };

  const formatTime = (timestamp: number) => {
    const now = Date.now();
    const diff = now - timestamp;
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (minutes < 60) {
      return `${minutes}${isZh ? '分钟前' : 'm ago'}`;
    } else if (hours < 24) {
      return `${hours}${isZh ? '小时前' : 'h ago'}`;
    } else {
      return `${days}${isZh ? '天前' : 'd ago'}`;
    }
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };

  const handleRefresh = async () => {
    await fetchTransactions();
  };

  const handleExport = () => {
    // 导出交易历史为CSV
    const csvContent = [
      ['Hash', 'Type', 'From', 'To', 'Amount', 'Token', 'USD Value', 'Status', 'Timestamp', 'Block Number', 'Gas Used', 'Fee'],
      ...filteredTransactions.map(tx => [
        tx.hash,
        tx.type,
        tx.from,
        tx.to,
        tx.amount,
        tx.token,
        tx.usdValue.toString(),
        tx.status,
        new Date(tx.timestamp).toISOString(),
        tx.blockNumber.toString(),
        tx.gasUsed,
        tx.fee,
      ])
    ].map(row => row.join(',')).join('\n');

    const blob = new Blob([csvContent], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `transactions-${new Date().toISOString().split('T')[0]}.csv`;
    a.click();
    window.URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-6">
      {/* 搜索和过滤 */}
      <Card>
        <CardContent className="p-6">
          <div className="flex flex-col md:flex-row gap-4">
            <div className="flex-1">
              <div className="relative">
                <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 h-4 w-4" />
                <Input
                  placeholder={isZh ? '搜索交易哈希或方法...' : 'Search transaction hash or method...'}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="pl-10"
                />
              </div>
            </div>
            
            <div className="flex gap-2">
              <select
                value={filterType}
                onChange={(e) => setFilterType(e.target.value)}
                className="px-3 py-2 border border-gray-300 rounded-md text-sm"
              >
                <option value="all">{isZh ? '所有类型' : 'All Types'}</option>
                <option value="send">{isZh ? '发送' : 'Send'}</option>
                <option value="receive">{isZh ? '接收' : 'Receive'}</option>
                <option value="swap">{isZh ? '交换' : 'Swap'}</option>
                <option value="stake">{isZh ? '质押' : 'Stake'}</option>
                <option value="unstake">{isZh ? '解质押' : 'Unstake'}</option>
                <option value="contract">{isZh ? '合约' : 'Contract'}</option>
              </select>
              
              <select
                value={filterStatus}
                onChange={(e) => setFilterStatus(e.target.value)}
                className="px-3 py-2 border border-gray-300 rounded-md text-sm"
              >
                <option value="all">{isZh ? '所有状态' : 'All Status'}</option>
                <option value="confirmed">{isZh ? '已确认' : 'Confirmed'}</option>
                <option value="pending">{isZh ? '待确认' : 'Pending'}</option>
                <option value="failed">{isZh ? '失败' : 'Failed'}</option>
              </select>
              
              <Button variant="outline" size="sm" onClick={handleRefresh} disabled={isLoading}>
                <RefreshCw className={`h-4 w-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              
              <Button variant="outline" size="sm" onClick={handleExport}>
                <Download className="h-4 w-4 mr-2" />
                {isZh ? '导出' : 'Export'}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 交易列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">
            {isZh ? '交易历史' : 'Transaction History'} ({filteredTransactions.length})
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-2">
            {filteredTransactions.map((tx) => (
              <div key={tx.id} className="flex items-center justify-between p-4 border rounded-lg hover:bg-gray-50">
                <div className="flex items-center space-x-4 flex-1">
                  <div className="flex items-center space-x-2">
                    {getTypeIcon(tx.type)}
                    {getStatusIcon(tx.status)}
                  </div>
                  
                  <div className="flex-1">
                    <div className="flex items-center space-x-2 mb-1">
                      <span className="font-mono text-sm text-gray-600">
                        {tx.hash.slice(0, 10)}...{tx.hash.slice(-8)}
                      </span>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => window.open(`https://arbiscan.io/tx/${tx.hash}`, '_blank')}
                      >
                        <ExternalLink className="h-3 w-3" />
                      </Button>
                    </div>
                    <div className="text-xs text-gray-500">
                      {tx.method && (
                        <span className="mr-2">{tx.method}</span>
                      )}
                      <span>{formatTime(tx.timestamp)}</span>
                      {tx.blockNumber > 0 && (
                        <span className="ml-2">Block #{tx.blockNumber}</span>
                      )}
                    </div>
                  </div>
                </div>
                
                <div className="text-right">
                  <div className="font-medium">
                    {tx.amount} {tx.token}
                  </div>
                  <div className="text-sm text-gray-500">
                    {formatCurrency(tx.usdValue)}
                  </div>
                  <div className="text-xs text-gray-400">
                    Fee: {tx.fee} ETH
                  </div>
                </div>
                
                <div className="ml-4">
                  <Badge className={getStatusColor(tx.status)}>
                    {isZh ? 
                      (tx.status === 'confirmed' ? '已确认' : 
                       tx.status === 'pending' ? '待确认' : '失败') :
                      tx.status.charAt(0).toUpperCase() + tx.status.slice(1)
                    }
                  </Badge>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default TransactionHistory;
