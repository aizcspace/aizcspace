import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  TrendingUp, TrendingDown, Star, ChevronRight
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import type { Token } from '../data';

interface TokenListProps {
  tokens: Token[];
  onSelect: (token: Token) => void;
  formatNumber: (num: number, decimals?: number) => string;
  formatPrice: (price: number, decimals?: number) => string;
}

export const TokenList: React.FC<TokenListProps> = ({ tokens, onSelect, formatNumber, formatPrice }) => {
  const [favorites, setFavorites] = useState<Set<string>>(new Set());
  const [hoveredToken, setHoveredToken] = useState<string | null>(null);

  const toggleFavorite = (tokenId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    setFavorites(prev => {
      const newFavorites = new Set(prev);
      if (newFavorites.has(tokenId)) {
        newFavorites.delete(tokenId);
      } else {
        newFavorites.add(tokenId);
      }
      return newFavorites;
    });
  };

  return (
    <div className="overflow-x-auto">
      <table className="w-full">
        <thead>
          <tr className="border-b border-white/10">
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">#</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">代币</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">价格</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">24h涨跌</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">24h成交量</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">市值</th>
            <th className="text-left py-3 px-4 text-xs font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody>
          {tokens.map((token, index) => {
            const isPositive = token.priceChange24h >= 0;
            const isHovered = hoveredToken === token.id;

            return (
              <motion.tr
                key={token.id}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: index * 0.05 }}
                onMouseEnter={() => setHoveredToken(token.id)}
                onMouseLeave={() => setHoveredToken(null)}
                onClick={() => onSelect(token)}
                className={`border-b border-white/5 cursor-pointer transition-colors ${
                  isHovered ? 'bg-white/5' : ''
                }`}
              >
                <td className="py-4 px-4">
                  <div className="flex items-center gap-2">
                    <button
                      onClick={(e) => toggleFavorite(token.id, e)}
                      className="p-1 hover:bg-white/10 rounded transition-colors"
                    >
                      <Star
                        className={`w-4 h-4 ${
                          favorites.has(token.id)
                            ? 'fill-yellow-400 text-yellow-400'
                            : 'text-gray-600'
                        }`}
                      />
                    </button>
                    <span className="text-gray-500">{token.rank}</span>
                  </div>
                </td>
                <td className="py-4 px-4">
                  <div className="flex items-center gap-3">
                    <img
                      src={token.logo}
                      alt={token.symbol}
                      className="w-8 h-8 rounded-full"
                    />
                    <div>
                      <div className="font-medium text-white">{token.name}</div>
                      <div className="text-sm text-gray-500">{token.symbol}</div>
                    </div>
                  </div>
                </td>
                <td className="py-4 px-4">
                  <div className="font-medium text-white">
                    {formatPrice(token.price)}
                  </div>
                </td>
                <td className="py-4 px-4">
                  <div className={`flex items-center gap-1 ${isPositive ? 'text-emerald-400' : 'text-red-400'}`}>
                    {isPositive ? (
                      <TrendingUp className="w-4 h-4" />
                    ) : (
                      <TrendingDown className="w-4 h-4" />
                    )}
                    <span>
                      {isPositive ? '+' : ''}{token.priceChange24h.toFixed(2)}%
                    </span>
                  </div>
                </td>
                <td className="py-4 px-4">
                  <div className="text-gray-300">{formatNumber(token.volume24h)}</div>
                </td>
                <td className="py-4 px-4">
                  <div className="text-gray-300">{formatNumber(token.marketCap)}</div>
                </td>
                <td className="py-4 px-4">
                  <Button
                    size="sm"
                    variant="ghost"
                    className="text-gray-400 hover:text-white hover:bg-white/10"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSelect(token);
                    }}
                  >
                    交易
                    <ChevronRight className="w-4 h-4 ml-1" />
                  </Button>
                </td>
              </motion.tr>
            );
          })}
        </tbody>
      </table>
      {tokens.length === 0 && (
        <div className="text-center py-12">
          <div className="text-gray-500">没有找到匹配的代币</div>
        </div>
      )}
    </div>
  );
};

export default TokenList;
