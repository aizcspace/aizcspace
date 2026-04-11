import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  TrendingUp, TrendingDown, Star, Search
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import type { TradingPair } from '../data';

interface TradingPairsProps {
  pairs: TradingPair[];
  selectedPair: TradingPair;
  onSelect: (pair: TradingPair) => void;
  formatNumber: (num: number, decimals?: number) => string;
  formatPrice: (price: number, decimals?: number) => string;
}

export const TradingPairs: React.FC<TradingPairsProps> = ({
  pairs,
  selectedPair,
  onSelect,
  formatNumber,
  formatPrice
}) => {
  const [searchQuery, setSearchQuery] = useState('');
  const [activeFilter, setActiveFilter] = useState<'all' | 'favorite'>('all');
  const [favorites, setFavorites] = useState<Set<string>>(new Set(
    pairs.filter(p => p.isFavorite).map(p => p.id)
  ));

  const filteredPairs = pairs.filter(pair => {
    const matchesSearch = pair.symbol.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         pair.baseToken.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesFilter = activeFilter === 'all' || favorites.has(pair.id);
    return matchesSearch && matchesFilter;
  });

  const toggleFavorite = (pairId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    setFavorites(prev => {
      const newFavorites = new Set(prev);
      if (newFavorites.has(pairId)) {
        newFavorites.delete(pairId);
      } else {
        newFavorites.add(pairId);
      }
      return newFavorites;
    });
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-white">交易对</h3>
        <div className="flex gap-2">
          <Button
            size="sm"
            variant={activeFilter === 'all' ? 'default' : 'outline'}
            onClick={() => setActiveFilter('all')}
            className={`rounded-lg ${activeFilter === 'all' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white' : 'border-white/10 bg-white/5 text-gray-400'}`}
          >
            全部
          </Button>
          <Button
            size="sm"
            variant={activeFilter === 'favorite' ? 'default' : 'outline'}
            onClick={() => setActiveFilter('favorite')}
            className={`rounded-lg ${activeFilter === 'favorite' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white' : 'border-white/10 bg-white/5 text-gray-400'}`}
          >
            <Star className="w-4 h-4 mr-1" />
            自选
          </Button>
        </div>
      </div>

      {/* Search */}
      <div className="relative">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
        <Input
          placeholder="搜索交易对..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="pl-10 h-10 rounded-xl border-white/10 bg-slate-900/50 text-white placeholder:text-gray-500"
        />
      </div>

      {/* Pairs List */}
      <div className="space-y-2 max-h-[600px] overflow-y-auto">
        {filteredPairs.map((pair, index) => {
          const isSelected = selectedPair.id === pair.id;
          const isPositive = pair.priceChange24h >= 0;

          return (
            <motion.div
              key={pair.id}
              initial={{ opacity: 0, x: -10 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ delay: index * 0.05 }}
              onClick={() => onSelect(pair)}
              className={`p-3 rounded-xl border cursor-pointer transition-all ${
                isSelected
                  ? 'bg-blue-500/10 border-blue-500/50'
                  : 'bg-white/5 border-white/10 hover:bg-white/10 hover:border-white/20'
              }`}
            >
              <div className="flex items-center justify-between mb-2">
                <div className="flex items-center gap-2">
                  <button
                    onClick={(e) => toggleFavorite(pair.id, e)}
                    className="p-1 hover:bg-white/10 rounded transition-colors"
                  >
                    <Star
                      className={`w-4 h-4 ${
                        favorites.has(pair.id)
                          ? 'fill-yellow-400 text-yellow-400'
                          : 'text-gray-600'
                      }`}
                    />
                  </button>
                  <span className="font-medium text-white">{pair.symbol}</span>
                </div>
                <div className={`text-sm font-medium ${isPositive ? 'text-emerald-400' : 'text-red-400'}`}>
                  {isPositive ? '+' : ''}{pair.priceChange24h.toFixed(2)}%
                </div>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-lg font-bold text-white">{formatPrice(pair.price)}</span>
                <div className="text-right">
                  <div className="text-xs text-gray-500">24h成交量</div>
                  <div className="text-sm text-gray-400">{formatNumber(pair.volume24hQuote)}</div>
                </div>
              </div>
              <div className="flex gap-2 mt-2">
                <Badge variant="outline" className="text-xs border-white/10 text-gray-500">
                  买 {pair.bidPrice.toFixed(pair.price < 1 ? 6 : 4)}
                </Badge>
                <Badge variant="outline" className="text-xs border-white/10 text-gray-500">
                  卖 {pair.askPrice.toFixed(pair.price < 1 ? 6 : 4)}
                </Badge>
              </div>
            </motion.div>
          );
        })}
        {filteredPairs.length === 0 && (
          <div className="text-center py-8">
            <div className="text-gray-500">没有找到交易对</div>
          </div>
        )}
      </div>
    </div>
  );
};

export default TradingPairs;
