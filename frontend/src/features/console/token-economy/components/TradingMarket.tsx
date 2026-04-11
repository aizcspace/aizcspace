import React from 'react';
import { TrendingUp, TrendingDown } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';

interface MarketData {
  [pair: string]: {
    price: number;
    change24h: number;
    volume24h: number;
    high: number;
    low: number;
  };
}

interface TradingPair {
  symbol: string;
  base: string;
  quote: string;
  price: number;
  change24h: number;
  volume24h: number;
  high: number;
  low: number;
}

interface TradingMarketProps {
  marketData: MarketData;
  selectedPair: string;
  onPairSelect: (pair: string) => void;
  tradingPairs: TradingPair[];
}

export const TradingMarket: React.FC<TradingMarketProps> = ({
  marketData,
  selectedPair,
  onPairSelect,
  tradingPairs
}) => {
  const { isZh } = useLanguage();

  const formatPrice = (price: number, pair: string) => {
    if (pair.includes('BTC')) return price.toFixed(2);
    return price.toFixed(4);
  };

  const formatVolume = (volume: number) => {
    if (volume >= 1000000) return `${(volume / 1000000).toFixed(1)}M`;
    if (volume >= 1000) return `${(volume / 1000).toFixed(1)}K`;
    return volume.toFixed(0);
  };

  return (
    <div className="p-4 flex flex-col" style={{ height: '60%' }}>
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-bold text-gray-900 flex items-center">
          <TrendingUp className="w-5 h-5 mr-2 text-blue-600" />
          {isZh ? '交易市场' : 'Markets'}
        </h3>
        <Badge className="bg-gradient-to-r from-blue-100 to-purple-100 text-blue-700 border-blue-200 px-2 py-1 rounded-full font-bold text-xs shadow-md">
          {Object.keys(marketData).length} {isZh ? '对' : 'Pairs'}
        </Badge>
      </div>
      
      <div className="flex-1 overflow-y-auto" style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' } as any}>
        <div className="space-y-1">
          {tradingPairs.map((pair) => {
            const data = (marketData as any)[pair.symbol];
            if (!data) return null;
            
            const isPositive = data.change24h >= 0;
            const isSelected = selectedPair === pair.symbol;
            
            return (
              <div
                key={pair.symbol}
                onClick={() => onPairSelect(pair.symbol)}
                className={`p-3 rounded-xl cursor-pointer transition-all duration-200 hover:shadow-md border ${
                  isSelected 
                    ? 'bg-gradient-to-r from-blue-50 to-purple-50 border-blue-200 shadow-lg' 
                    : 'bg-gradient-to-r from-gray-50 to-blue-50 border-gray-100 hover:border-blue-200'
                }`}
              >
                <div className="flex items-center justify-between mb-2">
                  <div className="flex items-center">
                    <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white text-sm font-bold mr-3 shadow-lg">
                      {pair.symbol.split('/')[0].slice(0, 2)}
                    </div>
                    <div>
                      <div className="font-bold text-gray-900 text-sm">{pair.symbol}</div>
                      <div className="text-xs text-gray-500">{pair.base}/{pair.quote}</div>
                    </div>
                  </div>
                  <div className="text-right">
                    <div className="font-mono font-bold text-sm text-gray-900">
                      ${formatPrice(data.price, pair.symbol)}
                    </div>
                    <div className={`text-xs font-medium flex items-center justify-end ${
                      isPositive ? 'text-green-600' : 'text-red-600'
                    }`}>
                      {isPositive ? (
                        <TrendingUp className="w-3 h-3 mr-1" />
                      ) : (
                        <TrendingDown className="w-3 h-3 mr-1" />
                      )}
                      {isPositive ? '+' : ''}{data.change24h.toFixed(2)}%
                    </div>
                  </div>
                </div>
                
                <div className="grid grid-cols-3 gap-2 text-xs">
                  <div className="text-center">
                    <div className="text-gray-500">{isZh ? '24h高' : '24h High'}</div>
                    <div className="font-mono font-medium text-gray-900">${formatPrice(data.high, pair.symbol)}</div>
                  </div>
                  <div className="text-center">
                    <div className="text-gray-500">{isZh ? '24h低' : '24h Low'}</div>
                    <div className="font-mono font-medium text-gray-900">${formatPrice(data.low, pair.symbol)}</div>
                  </div>
                  <div className="text-center">
                    <div className="text-gray-500">{isZh ? '24h量' : '24h Vol'}</div>
                    <div className="font-mono font-medium text-gray-900">{formatVolume(data.volume24h)}</div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};