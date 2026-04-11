import React from 'react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';

interface Position {
  id: number;
  pair: string;
  side: 'long' | 'short';
  size: number;
  entryPrice: number;
  currentPrice: number;
  pnl: number;
  pnlPercent: number;
  margin: number;
  leverage: number;
  status: 'open' | 'closed';
}

interface TradeHistory {
  id: string;
  pair: string;
  type: 'buy' | 'sell';
  size: number;
  price: number;
  total: number;
  fee: number;
  timestamp: string;
  status: 'completed' | 'pending' | 'cancelled';
}

interface PositionsHistoryProps {
  positions: Position[];
  history: TradeHistory[];
}

export const PositionsHistory: React.FC<PositionsHistoryProps> = ({
  positions,
  history
}) => {
  const { isZh } = useLanguage();

  const scrollbarHide = {
    scrollbarWidth: 'none' as const,
    msOverflowStyle: 'none' as const,
    '&::-webkit-scrollbar': {
      display: 'none'
    }
  };

  const formatPrice = (price: number) => {
    return price.toFixed(4);
  };

  const formatAmount = (amount: number) => {
    return amount.toLocaleString();
  };

  const formatPnl = (pnl: number) => {
    const isPositive = pnl >= 0;
    return {
      value: `${isPositive ? '+' : ''}${pnl.toFixed(2)}`,
      percent: `${isPositive ? '+' : ''}${((pnl / Math.abs(pnl)) * 100).toFixed(2)}%`,
      isPositive
    };
  };

  return (
    <div className="bg-white border-b border-gray-200 p-2 flex-1 relative" style={{ height: '350px' }}>
      {/* 固定悬浮切换按钮 */}
      <div className="absolute top-4 left-1/2 transform -translate-x-1/2 z-10">
        <Tabs defaultValue="positions" className="w-full">
          <TabsList className="grid grid-cols-2 w-full bg-white/80 backdrop-blur-md shadow-xl rounded-xl p-1 border border-gray-200">
            <TabsTrigger 
              value="positions" 
              className="rounded-lg font-bold text-sm py-2 px-4 transition-all duration-200 hover:scale-105"
            >
              {isZh ? '持仓' : 'Positions'}
            </TabsTrigger>
            <TabsTrigger 
              value="history" 
              className="rounded-lg font-bold text-sm py-2 px-4 transition-all duration-200 hover:scale-105"
            >
              {isZh ? '历史' : 'History'}
            </TabsTrigger>
          </TabsList>
          
          <TabsContent value="positions" className="mt-16 flex-1 flex flex-col min-h-0">
            <div className="flex-1 flex flex-col min-h-0" style={{ paddingTop: '60px' }}>
              <div className="flex-1 overflow-y-auto min-h-0" style={scrollbarHide}>
                <div className="px-4">
                  {/* 持仓列表头部 */}
                  <div className="grid grid-cols-6 gap-4 text-xs text-gray-600 font-bold mb-3 px-4 py-3 bg-gradient-to-r from-gray-50 to-blue-50 rounded-xl border">
                    <div>{isZh ? '交易对' : 'Pair'}</div>
                    <div className="text-center">{isZh ? '方向' : 'Side'}</div>
                    <div className="text-center">{isZh ? '数量' : 'Size'}</div>
                    <div className="text-center">{isZh ? '入场价' : 'Entry'}</div>
                    <div className="text-center">{isZh ? '当前价' : 'Current'}</div>
                    <div className="text-right">{isZh ? '盈亏' : 'P&L'}</div>
                  </div>
                  
                  {/* 持仓数据 */}
                  <div className="space-y-2">
                    {positions.map((position) => {
                      const pnl = formatPnl(position.pnl);
                      return (
                        <div key={position.id} className={`grid grid-cols-6 gap-4 text-sm py-4 px-4 rounded-lg cursor-pointer transition-all duration-200 hover:shadow-md border ${
                          position.side === 'long' 
                            ? 'bg-gradient-to-r from-green-50 to-emerald-50 border-green-200 hover:border-green-300' 
                            : 'bg-gradient-to-r from-red-50 to-pink-50 border-red-200 hover:border-red-300'
                        }`}>
                          <div className="font-bold text-gray-900">{position.pair}</div>
                          <div className={`text-center font-bold ${
                            position.side === 'long' ? 'text-green-600' : 'text-red-600'
                          }`}>
                            {position.side === 'long' ? (isZh ? '多头' : 'Long') : (isZh ? '空头' : 'Short')}
                          </div>
                          <div className="text-center font-mono text-gray-900">{formatAmount(position.size)}</div>
                          <div className="text-center font-mono text-gray-900">${formatPrice(position.entryPrice)}</div>
                          <div className="text-center font-mono text-gray-900">${formatPrice(position.currentPrice)}</div>
                          <div className={`text-right font-mono font-bold ${
                            pnl.isPositive ? 'text-green-600' : 'text-red-600'
                          }`}>
                            <div>{pnl.value}</div>
                            <div className="text-xs">{pnl.percent}</div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>
              </div>
            </div>
          </TabsContent>
          
          <TabsContent value="history" className="mt-16 flex-1 flex flex-col min-h-0">
            <div className="flex-1 flex flex-col min-h-0" style={{ paddingTop: '60px' }}>
              <div className="flex-1 overflow-y-auto min-h-0" style={scrollbarHide}>
                <div className="px-4">
                  {/* 历史记录头部 */}
                  <div className="grid grid-cols-5 gap-4 text-xs text-gray-600 font-bold mb-3 px-4 py-3 bg-gradient-to-r from-gray-50 to-purple-50 rounded-xl border">
                    <div>{isZh ? '交易对' : 'Pair'}</div>
                    <div className="text-center">{isZh ? '类型' : 'Type'}</div>
                    <div className="text-center">{isZh ? '数量' : 'Amount'}</div>
                    <div className="text-center">{isZh ? '价格' : 'Price'}</div>
                    <div className="text-right">{isZh ? '时间' : 'Time'}</div>
                  </div>
                  
                  {/* 历史记录数据 */}
                  <div className="space-y-2">
                    {history.map((trade) => (
                      <div key={trade.id} className={`grid grid-cols-5 gap-4 text-sm py-3 px-4 rounded-lg cursor-pointer transition-all duration-200 hover:shadow-md border ${
                        trade.type === 'buy' 
                          ? 'bg-gradient-to-r from-green-50 to-emerald-50 border-green-200 hover:border-green-300' 
                          : 'bg-gradient-to-r from-red-50 to-pink-50 border-red-200 hover:border-red-300'
                      }`}>
                        <div className="font-bold text-gray-900">{trade.pair}</div>
                        <div className={`text-center font-bold ${
                          trade.type === 'buy' ? 'text-green-600' : 'text-red-600'
                        }`}>
                          {trade.type === 'buy' ? (isZh ? '买入' : 'Buy') : (isZh ? '卖出' : 'Sell')}
                        </div>
                        <div className="text-center font-mono text-gray-900">{formatAmount(trade.size)}</div>
                        <div className="text-center font-mono text-gray-900">${formatPrice(trade.price)}</div>
                        <div className="text-right text-xs text-gray-500">{trade.timestamp}</div>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
};