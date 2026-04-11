import React, { useEffect, useState } from 'react';
import { motion } from 'framer-motion';
import {
  Clock, CheckCircle, XCircle, AlertCircle, ExternalLink
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type { Trade, Order } from '../data';
import { MOCK_TRADE_HISTORY, MOCK_ORDERS, mockTokenMarketApi } from '../data';

interface TradeHistoryProps {
  formatNumber: (num: number, decimals?: number) => string;
  formatPrice: (price: number, decimals?: number) => string;
}

export const TradeHistory: React.FC<TradeHistoryProps> = ({ formatNumber, formatPrice }) => {
  const [tradeHistory, setTradeHistory] = useState<Trade[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [activeTab, setActiveTab] = useState('trades');
  const [isLoading, setIsLoading] = useState(false);

  useEffect(() => {
    const loadData = async () => {
      setIsLoading(true);
      try {
        const [tradesData, ordersData] = await Promise.all([
          mockTokenMarketApi.getTradeHistory(),
          mockTokenMarketApi.getOrders()
        ]);
        setTradeHistory(tradesData.items);
        setOrders(ordersData.items);
      } catch (error) {
        console.error('Error loading data:', error);
      } finally {
        setIsLoading(false);
      }
    };
    loadData();
  }, []);

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'completed':
        return <CheckCircle className="w-4 h-4 text-emerald-400" />;
      case 'pending':
        return <Clock className="w-4 h-4 text-amber-400" />;
      case 'cancelled':
        return <XCircle className="w-4 h-4 text-gray-400" />;
      case 'failed':
        return <AlertCircle className="w-4 h-4 text-red-400" />;
      default:
        return <Clock className="w-4 h-4 text-gray-400" />;
    }
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'completed':
        return <Badge className="bg-emerald-500/20 text-emerald-400 border-0">已完成</Badge>;
      case 'pending':
        return <Badge className="bg-amber-500/20 text-amber-400 border-0">处理中</Badge>;
      case 'cancelled':
        return <Badge className="bg-gray-500/20 text-gray-400 border-0">已取消</Badge>;
      case 'failed':
        return <Badge className="bg-red-500/20 text-red-400 border-0">失败</Badge>;
      default:
        return <Badge className="bg-gray-500/20 text-gray-400 border-0">{status}</Badge>;
    }
  };

  const formatDate = (timestamp: string) => {
    const date = new Date(timestamp);
    return date.toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">加载中...</div>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="bg-slate-800/50 p-1 rounded-xl border border-white/10">
          <TabsTrigger value="trades" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            成交记录
          </TabsTrigger>
          <TabsTrigger value="orders" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            委托记录
          </TabsTrigger>
        </TabsList>

        <TabsContent value="trades" className="mt-4">
          {tradeHistory.length > 0 ? (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-white/10">
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">时间</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">交易对</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">类型</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">价格</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">数量</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">金额</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">手续费</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">状态</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {tradeHistory.map((trade, index) => (
                    <motion.tr
                      key={trade.id}
                      initial={{ opacity: 0, y: 10 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ delay: index * 0.05 }}
                      className="border-b border-white/5 hover:bg-white/5 transition-colors"
                    >
                      <td className="py-4 px-4 text-sm text-gray-400">
                        {formatDate(trade.timestamp)}
                      </td>
                      <td className="py-4 px-4">
                        <span className="font-medium text-white">{trade.symbol}</span>
                      </td>
                      <td className="py-4 px-4">
                        <Badge className={`border-0 ${
                          trade.type === 'buy'
                            ? 'bg-emerald-500/20 text-emerald-400'
                            : 'bg-red-500/20 text-red-400'
                        }`}>
                          {trade.type === 'buy' ? '买入' : '卖出'}
                        </Badge>
                      </td>
                      <td className="py-4 px-4 text-sm text-white">
                        {formatPrice(trade.price)}
                      </td>
                      <td className="py-4 px-4 text-sm text-white">
                        {trade.amount.toLocaleString()}
                      </td>
                      <td className="py-4 px-4 text-sm text-white">
                        {formatNumber(trade.total)}
                      </td>
                      <td className="py-4 px-4 text-sm text-gray-400">
                        {trade.fee} {trade.feeCurrency}
                      </td>
                      <td className="py-4 px-4">
                        <div className="flex items-center gap-2">
                          {getStatusIcon(trade.status)}
                          {getStatusBadge(trade.status)}
                        </div>
                      </td>
                      <td className="py-4 px-4">
                        {trade.txHash && (
                          <Button
                            size="sm"
                            variant="ghost"
                            className="text-gray-400 hover:text-white"
                            onClick={() => window.open(`https://explorer.aptoslabs.com/txn/${trade.txHash}`, '_blank')}
                          >
                            <ExternalLink className="w-4 h-4" />
                          </Button>
                        )}
                      </td>
                    </motion.tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="text-center py-12">
              <Clock className="w-12 h-12 text-gray-600 mx-auto mb-4" />
              <p className="text-gray-500">暂无成交记录</p>
              <p className="text-sm text-gray-600 mt-1">开始交易后，您的成交记录将显示在这里</p>
            </div>
          )}
        </TabsContent>

        <TabsContent value="orders" className="mt-4">
          {orders.length > 0 ? (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-white/10">
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">时间</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">交易对</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">类型</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">方向</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">价格</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">数量</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">成交/剩余</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">状态</th>
                    <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {orders.map((order, index) => (
                    <motion.tr
                      key={order.id}
                      initial={{ opacity: 0, y: 10 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ delay: index * 0.05 }}
                      className="border-b border-white/5 hover:bg-white/5 transition-colors"
                    >
                      <td className="py-4 px-4 text-sm text-gray-400">
                        {formatDate(order.createdAt)}
                      </td>
                      <td className="py-4 px-4">
                        <span className="font-medium text-white">{order.symbol}</span>
                      </td>
                      <td className="py-4 px-4">
                        <Badge variant="outline" className="border-white/10 text-gray-400 capitalize">
                          {order.type === 'market' ? '市价' : order.type === 'limit' ? '限价' : '止损限价'}
                        </Badge>
                      </td>
                      <td className="py-4 px-4">
                        <Badge className={`border-0 ${
                          order.side === 'buy'
                            ? 'bg-emerald-500/20 text-emerald-400'
                            : 'bg-red-500/20 text-red-400'
                        }`}>
                          {order.side === 'buy' ? '买入' : '卖出'}
                        </Badge>
                      </td>
                      <td className="py-4 px-4 text-sm text-white">
                        {formatPrice(order.price)}
                      </td>
                      <td className="py-4 px-4 text-sm text-white">
                        {order.amount.toLocaleString()}
                      </td>
                      <td className="py-4 px-4 text-sm text-gray-400">
                        {order.filled.toLocaleString()} / {order.remaining.toLocaleString()}
                      </td>
                      <td className="py-4 px-4">
                        {order.status === 'open' && (
                          <Badge className="bg-blue-500/20 text-blue-400 border-0">未成交</Badge>
                        )}
                        {order.status === 'filled' && (
                          <Badge className="bg-emerald-500/20 text-emerald-400 border-0">已成交</Badge>
                        )}
                        {order.status === 'partially_filled' && (
                          <Badge className="bg-amber-500/20 text-amber-400 border-0">部分成交</Badge>
                        )}
                        {order.status === 'cancelled' && (
                          <Badge className="bg-gray-500/20 text-gray-400 border-0">已取消</Badge>
                        )}
                      </td>
                      <td className="py-4 px-4">
                        {order.status === 'open' && (
                          <Button
                            size="sm"
                            variant="outline"
                            className="rounded-lg border-red-500/50 text-red-400 hover:bg-red-500/10"
                          >
                            取消
                          </Button>
                        )}
                      </td>
                    </motion.tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="text-center py-12">
              <Clock className="w-12 h-12 text-gray-600 mx-auto mb-4" />
              <p className="text-gray-500">暂无委托记录</p>
              <p className="text-sm text-gray-600 mt-1">您的委托记录将显示在这里</p>
            </div>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default TradeHistory;
