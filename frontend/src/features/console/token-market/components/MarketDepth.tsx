import React, { useEffect, useState } from 'react';
import { motion } from 'framer-motion';
import { BarChart3 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { generateOrderBook } from '../data';
import type { TradingPair, OrderBook as OrderBookType, OrderBookEntry } from '../data';

interface MarketDepthProps {
  pair: TradingPair;
  formatNumber: (num: number, decimals?: number) => string;
  formatPrice: (price: number, decimals?: number) => string;
}

export const MarketDepth: React.FC<MarketDepthProps> = ({ pair, formatNumber, formatPrice }) => {
  const [orderBook, setOrderBook] = useState<OrderBookType | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [depthView, setDepthView] = useState<'both' | 'bids' | 'asks'>('both');

  useEffect(() => {
    const loadOrderBook = async () => {
      setIsLoading(true);
      try {
        const book = generateOrderBook(pair.symbol, pair.price);
        setOrderBook(book);
      } catch (error) {
        console.error('Error loading order book:', error);
      } finally {
        setIsLoading(false);
      }
    };
    loadOrderBook();

    // Refresh every 5 seconds
    const interval = setInterval(loadOrderBook, 5000);
    return () => clearInterval(interval);
  }, [pair]);

  const maxBidTotal = orderBook?.bids.reduce((max, bid) => Math.max(max, bid.total), 0) || 1;
  const maxAskTotal = orderBook?.asks.reduce((max, ask) => Math.max(max, ask.total), 0) || 1;

  const renderOrderRow = (entry: OrderBookEntry, type: 'bid' | 'ask', maxTotal: number) => {
    const percentage = (entry.total / maxTotal) * 100;
    const bgColor = type === 'bid' ? 'bg-emerald-500/20' : 'bg-red-500/20';
    const textColor = type === 'bid' ? 'text-emerald-400' : 'text-red-400';

    return (
      <div key={`${type}-${entry.price}`} className="relative flex items-center py-1 text-sm">
        <div
          className={`absolute ${type === 'bid' ? 'right-0' : 'left-0'} h-full ${bgColor} transition-all duration-300`}
          style={{ width: `${percentage}%` }}
        />
        <span className={`relative z-10 w-24 ${textColor}`}>
          {formatPrice(entry.price)}
        </span>
        <span className="relative z-10 flex-1 text-gray-400 text-right">
          {entry.amount.toFixed(2)}
        </span>
        <span className="relative z-10 w-24 text-right text-gray-500">
          {formatNumber(entry.total)}
        </span>
      </div>
    );
  };

  if (!orderBook) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="text-gray-500">加载中...</div>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
            <BarChart3 className="w-5 h-5 text-white" />
          </div>
          <div>
            <h3 className="text-lg font-semibold text-white">{pair.symbol} 深度图</h3>
            <p className="text-sm text-gray-500">实时订单簿</p>
          </div>
        </div>
        <div className="flex gap-2">
          <Button
            size="sm"
            variant={depthView === 'both' ? 'default' : 'outline'}
            onClick={() => setDepthView('both')}
            className={`rounded-lg ${depthView === 'both' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white' : 'border-white/10 bg-white/5 text-gray-400'}`}
          >
            全部
          </Button>
          <Button
            size="sm"
            variant={depthView === 'bids' ? 'default' : 'outline'}
            onClick={() => setDepthView('bids')}
            className={`rounded-lg ${depthView === 'bids' ? 'bg-gradient-to-r from-emerald-500 to-teal-500 text-white' : 'border-white/10 bg-white/5 text-gray-400'}`}
          >
            买盘
          </Button>
          <Button
            size="sm"
            variant={depthView === 'asks' ? 'default' : 'outline'}
            onClick={() => setDepthView('asks')}
            className={`rounded-lg ${depthView === 'asks' ? 'bg-gradient-to-r from-red-500 to-rose-500 text-white' : 'border-white/10 bg-white/5 text-gray-400'}`}
          >
            卖盘
          </Button>
        </div>
      </div>

      {/* Current Price */}
      <div className="text-center py-4 border-y border-white/10">
        <div className="text-2xl font-bold text-white">{formatPrice(pair.price)}</div>
        <div className={`text-sm ${pair.priceChange24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>
          {pair.priceChange24h >= 0 ? '↑' : '↓'} {Math.abs(pair.priceChange24h).toFixed(2)}%
        </div>
      </div>

      {/* Order Book Headers */}
      <div className="flex text-xs text-gray-500 px-2">
        <span className="w-24">价格</span>
        <span className="flex-1 text-right">数量</span>
        <span className="w-24 text-right">累计</span>
      </div>

      {/* Asks */}
      {(depthView === 'both' || depthView === 'asks') && (
        <div className="space-y-0.5">
          {orderBook.asks.slice(0, depthView === 'both' ? 8 : 15).reverse().map(entry =>
            renderOrderRow(entry, 'ask', maxAskTotal)
          )}
        </div>
      )}

      {/* Bids */}
      {(depthView === 'both' || depthView === 'bids') && (
        <div className="space-y-0.5">
          {orderBook.bids.slice(0, depthView === 'both' ? 8 : 15).map(entry =>
            renderOrderRow(entry, 'bid', maxBidTotal)
          )}
        </div>
      )}

      {/* Stats */}
      <div className="grid grid-cols-2 gap-4 pt-4 border-t border-white/10">
        <div className="p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/20">
          <div className="text-xs text-emerald-400 mb-1">买盘总量</div>
          <div className="text-lg font-semibold text-white">
            {formatNumber(orderBook.bids.reduce((sum, bid) => sum + bid.amount, 0))}
          </div>
        </div>
        <div className="p-3 rounded-xl bg-red-500/10 border border-red-500/20">
          <div className="text-xs text-red-400 mb-1">卖盘总量</div>
          <div className="text-lg font-semibold text-white">
            {formatNumber(orderBook.asks.reduce((sum, ask) => sum + ask.amount, 0))}
          </div>
        </div>
      </div>
    </div>
  );
};

export default MarketDepth;
