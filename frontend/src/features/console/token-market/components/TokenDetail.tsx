import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  TrendingUp, TrendingDown, Star, ExternalLink, ChevronLeft
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type { Token } from '../data';

interface TokenDetailProps {
  token: Token;
  onBack: () => void;
  userBalance: number;
}

const formatNumber = (num: number, decimals = 2) => {
  if (num >= 1e12) return `$${(num / 1e12).toFixed(decimals)}T`;
  if (num >= 1e9) return `$${(num / 1e9).toFixed(decimals)}B`;
  if (num >= 1e6) return `$${(num / 1e6).toFixed(decimals)}M`;
  if (num >= 1e3) return `$${(num / 1e3).toFixed(decimals)}K`;
  return `$${num.toFixed(decimals)}`;
};

export const TokenDetail: React.FC<TokenDetailProps> = ({ token, onBack, userBalance }) => {
  const [activeTab, setActiveTab] = useState('overview');
  const [isFavorite, setIsFavorite] = useState(false);

  const priceChangeColor = token.priceChange24h >= 0 ? 'text-emerald-400' : 'text-red-400';
  const PriceIcon = token.priceChange24h >= 0 ? TrendingUp : TrendingDown;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <Button
          variant="outline"
          onClick={onBack}
          className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
        >
          <ChevronLeft className="w-4 h-4 mr-2" />
          返回市场
        </Button>
        <div className="flex gap-2">
          <Button
            variant="outline"
            onClick={() => setIsFavorite(!isFavorite)}
            className={`rounded-xl border-white/10 ${isFavorite ? 'bg-yellow-500/20 text-yellow-400' : 'bg-white/5 text-gray-400'} hover:bg-white/10`}
          >
            <Star className={`w-4 h-4 ${isFavorite ? 'fill-current' : ''}`} />
          </Button>
        </div>
      </div>

      {/* Token Header */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl p-6"
      >
        <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
        <div className="relative z-10">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-4">
              <img src={token.logo} alt={token.name} className="w-16 h-16 rounded-full" />
              <div>
                <h1 className="text-2xl font-bold text-white">{token.name}</h1>
                <div className="flex items-center gap-2 mt-1">
                  <span className="text-lg text-gray-400">{token.symbol}</span>
                  <Badge variant="secondary" className="bg-blue-500/20 text-blue-400 border-0">
                    排名 #{token.rank}
                  </Badge>
                </div>
              </div>
            </div>
            <div className="text-right">
              <div className="text-3xl font-bold text-white">{formatNumber(token.price)}</div>
              <div className={`flex items-center justify-end gap-1 ${priceChangeColor}`}>
                <PriceIcon className="w-4 h-4" />
                <span>{token.priceChange24h >= 0 ? '+' : ''}{token.priceChange24h.toFixed(2)}%</span>
              </div>
            </div>
          </div>

          {/* Tags */}
          <div className="flex flex-wrap gap-2 mt-6">
            {token.tags.map(tag => (
              <Badge key={tag} variant="outline" className="border-white/10 text-gray-400">
                {tag}
              </Badge>
            ))}
          </div>
        </div>
      </motion.div>

      {/* Stats Grid */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        {[
          { label: '市值', value: formatNumber(token.marketCap) },
          { label: '24h成交量', value: formatNumber(token.volume24h) },
          { label: '流通供应量', value: `${(token.circulatingSupply / 1e6).toFixed(2)}M ${token.symbol}` },
          { label: '完全稀释估值', value: formatNumber(token.fullyDilutedValuation) },
        ].map(stat => (
          <div key={stat.label} className="p-4 rounded-xl border border-white/10 bg-slate-900/50">
            <div className="text-xs text-gray-500 mb-1">{stat.label}</div>
            <div className="text-lg font-semibold text-white">{stat.value}</div>
          </div>
        ))}
      </div>

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="bg-slate-800/50 p-1 rounded-xl border border-white/10">
          <TabsTrigger value="overview" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            概览
          </TabsTrigger>
          <TabsTrigger value="chart" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            价格图表
          </TabsTrigger>
          <TabsTrigger value="wallet" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            我的资产
          </TabsTrigger>
          <TabsTrigger value="about" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            关于
          </TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="p-6 rounded-2xl border border-white/10 bg-slate-900/50">
              <h3 className="text-lg font-semibold text-white mb-4">价格统计</h3>
              <div className="space-y-3">
                <div className="flex justify-between">
                  <span className="text-gray-400">24h最高</span>
                  <span className="text-white">{formatNumber(token.price * 1.05)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-400">24h最低</span>
                  <span className="text-white">{formatNumber(token.price * 0.95)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-400">7天涨跌</span>
                  <span className={token.priceChange7d >= 0 ? 'text-emerald-400' : 'text-red-400'}>
                    {token.priceChange7d >= 0 ? '+' : ''}{token.priceChange7d.toFixed(2)}%
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-400">总供应量</span>
                  <span className="text-white">{token.totalSupply.toLocaleString()} {token.symbol}</span>
                </div>
                {token.maxSupply && (
                  <div className="flex justify-between">
                    <span className="text-gray-400">最大供应量</span>
                    <span className="text-white">{token.maxSupply.toLocaleString()} {token.symbol}</span>
                  </div>
                )}
              </div>
            </div>

            <div className="p-6 rounded-2xl border border-white/10 bg-slate-900/50">
              <h3 className="text-lg font-semibold text-white mb-4">快速操作</h3>
              <div className="grid grid-cols-2 gap-3">
                <Button className="h-12 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white font-medium">
                  买入 {token.symbol}
                </Button>
                <Button className="h-12 rounded-xl bg-gradient-to-r from-red-500 to-rose-500 hover:from-red-600 hover:to-rose-600 text-white font-medium">
                  卖出 {token.symbol}
                </Button>
                <Button variant="outline" className="h-12 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                  转账
                </Button>
                <Button variant="outline" className="h-12 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                  质押
                </Button>
              </div>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="chart" className="mt-6">
          <div className="p-6 rounded-2xl border border-white/10 bg-slate-900/50">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-lg font-semibold text-white">价格走势</h3>
              <div className="flex gap-2">
                {['1H', '1D', '1W', '1M', '1Y'].map(tf => (
                  <Button
                    key={tf}
                    size="sm"
                    variant="outline"
                    className="rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                  >
                    {tf}
                  </Button>
                ))}
              </div>
            </div>
            <div className="h-96 flex items-center justify-center bg-slate-800/30 rounded-xl">
              <div className="text-center">
                <div className="w-16 h-16 rounded-full bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 mx-auto mb-4" />
                <p className="text-gray-400">K线图表区域</p>
                <p className="text-sm text-gray-500 mt-1">集成 ECharts</p>
              </div>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="wallet" className="mt-6">
          <div className="p-6 rounded-2xl border border-white/10 bg-slate-900/50">
            <div className="flex items-center justify-between mb-6">
              <h3 className="text-lg font-semibold text-white">我的 {token.symbol}</h3>
              <div className="text-right">
                <div className="text-2xl font-bold text-white">{userBalance.toLocaleString()} {token.symbol}</div>
                <div className="text-sm text-gray-400">≈ {formatNumber(userBalance * token.price)}</div>
              </div>
            </div>
            <div className="grid grid-cols-4 gap-3">
              <Button className="h-12 rounded-xl bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white font-medium">
                充值
              </Button>
              <Button variant="outline" className="h-12 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                提现
              </Button>
              <Button variant="outline" className="h-12 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                转账
              </Button>
              <Button variant="outline" className="h-12 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                交易
              </Button>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="about" className="mt-6">
          <div className="p-6 rounded-2xl border border-white/10 bg-slate-900/50">
            <h3 className="text-lg font-semibold text-white mb-4">关于 {token.name}</h3>
            <p className="text-gray-400 mb-6">{token.description}</p>
            <div className="flex flex-wrap gap-3">
              {token.website && (
                <a href={token.website} target="_blank" rel="noopener noreferrer">
                  <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                    <ExternalLink className="w-4 h-4 mr-2" />
                    官方网站
                  </Button>
                </a>
              )}
              {token.twitter && (
                <a href={token.twitter} target="_blank" rel="noopener noreferrer">
                  <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                    Twitter
                  </Button>
                </a>
              )}
              {token.github && (
                <a href={token.github} target="_blank" rel="noopener noreferrer">
                  <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white">
                    GitHub
                  </Button>
                </a>
              )}
            </div>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default TokenDetail;
