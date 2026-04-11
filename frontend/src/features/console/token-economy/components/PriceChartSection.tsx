import React from 'react';
import { BarChart3, TrendingUp, TrendingDown } from 'lucide-react';
import { PriceChart } from '../PriceChart';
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

interface PriceDataPoint {
  timestamp: number;
  price: number;
  volume: number;
}

interface PriceChartSectionProps {
  selectedPair: string;
  marketData: MarketData;
  priceHistory: PriceDataPoint[];
}

export const PriceChartSection: React.FC<PriceChartSectionProps> = ({
  selectedPair,
  marketData,
  priceHistory
}) => {
  const { isZh } = useLanguage();

  const currentData = (marketData as any)[selectedPair];
  if (!currentData) return null;

  const isPositive = currentData.change24h >= 0;
  const formatPrice = (price: number) => {
    return selectedPair.includes('BTC') ? price.toFixed(2) : price.toFixed(4);
  };

  const chartConfig = {
    width: 800,
    height: 300,
    showGrid: true,
    showVolume: true,
    timeRange: '1d' as const
  };

  return (
    <div className="bg-white border-b border-gray-200 p-4 flex-shrink-0">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center">
          <BarChart3 className="w-6 h-6 mr-3 text-blue-600" />
          <div>
            <h2 className="text-xl font-bold text-gray-900">{selectedPair}</h2>
            <div className="flex items-center text-sm text-gray-600">
              <span className="mr-2">{isZh ? '实时价格' : 'Live Price'}</span>
              <div className={`flex items-center ${isPositive ? 'text-green-600' : 'text-red-600'}`}>
                {isPositive ? (
                  <TrendingUp className="w-4 h-4 mr-1" />
                ) : (
                  <TrendingDown className="w-4 h-4 mr-1" />
                )}
                <span className="font-mono font-bold">
                  ${formatPrice(currentData.price)}
                </span>
                <span className="ml-2 text-xs">
                  {isPositive ? '+' : ''}{currentData.change24h.toFixed(2)}%
                </span>
              </div>
            </div>
          </div>
        </div>
        
        <div className="flex items-center space-x-6 text-sm">
          <div className="text-center">
            <div className="text-gray-500">{isZh ? '24h高' : '24h High'}</div>
            <div className="font-mono font-bold text-gray-900">
              ${formatPrice(currentData.high)}
            </div>
          </div>
          <div className="text-center">
            <div className="text-gray-500">{isZh ? '24h低' : '24h Low'}</div>
            <div className="font-mono font-bold text-gray-900">
              ${formatPrice(currentData.low)}
            </div>
          </div>
          <div className="text-center">
            <div className="text-gray-500">{isZh ? '24h量' : '24h Volume'}</div>
            <div className="font-mono font-bold text-gray-900">
              {currentData.volume24h >= 1000000 
                ? `${(currentData.volume24h / 1000000).toFixed(1)}M`
                : `${(currentData.volume24h / 1000).toFixed(1)}K`
              }
            </div>
          </div>
        </div>
      </div>
      
      <div className="relative" style={{ minHeight: '300px' }}>
        <PriceChart 
          pair={selectedPair}
          data={priceHistory} 
          config={chartConfig}
        />
      </div>
    </div>
  );
};