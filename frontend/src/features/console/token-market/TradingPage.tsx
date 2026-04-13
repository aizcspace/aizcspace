import React, { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  TrendingUp, TrendingDown, ChevronLeft, BarChart3, Activity,
  RefreshCw, ArrowUpRight, ArrowDownRight, Clock, Wallet
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useToast } from '@/hooks/use-toast';
import TradingPanel from './components/TradingPanel';
import MarketDepth from './components/MarketDepth';
import TradeHistory from './components/TradeHistory';
import {
  TradingPair, MOCK_TRADING_PAIRS, MOCK_USER_BALANCES,
  generateOrderBook, generateKlineData, mockTokenMarketApi
} from './data';

// Animation Components
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

const formatNumber = (num: number, decimals = 2) => {
  if (num >= 1e12) return `$${(num / 1e12).toFixed(decimals)}T`;
  if (num >= 1e9) return `$${(num / 1e9).toFixed(decimals)}B`;
  if (num >= 1e6) return `$${(num / 1e6).toFixed(decimals)}M`;
  if (num >= 1e3) return `$${(num / 1e3).toFixed(decimals)}K`;
  return `$${num.toFixed(decimals)}`;
};

const formatPrice = (price: number, decimals = 4) => {
  if (price >= 1000) return price.toFixed(2);
  if (price >= 1) return price.toFixed(decimals);
  return price.toFixed(6);
};

export const TradingPage: React.FC = () => {
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { pairSymbol } = useParams<{ pairSymbol: string }>();

  const [activeTab, setActiveTab] = useState('chart');
  const [pair, setPair] = useState<TradingPair>(MOCK_TRADING_PAIRS[0]);
  const [isLoading, setIsLoading] = useState(false);
  const [userBalances, setUserBalances] = useState(MOCK_USER_BALANCES);

  useEffect(() => {
    // Find pair from URL parameter
    if (pairSymbol) {
      const foundPair = MOCK_TRADING_PAIRS.find(p => p.symbol === pairSymbol);
      if (foundPair) {
        setPair(foundPair);
      }
    }

    // Load data
    const loadData = async () => {
      try {
        const balances = await mockTokenMarketApi.getUserBalances();
        setUserBalances(balances);
      } catch (error) {
        console.error('Error loading data:', error);
      }
    };
    loadData();
  }, [pairSymbol]);

  const handleRefresh = () => {
    setIsLoading(true);
    toast({ title: '刷新数据中...' });
    setTimeout(() => {
      setIsLoading(false);
      toast({ title: '数据已刷新' });
    }, 1000);
  };

  const isPriceUp = pair.priceChange24h >= 0;

  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <Button
              variant="outline"
              onClick={() => navigation.back()}
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
            >
              <ChevronLeft className="w-4 h-4 mr-2" />
              返回市场
            </Button>
            <div>
              <div className="flex items-center gap-3">
                <h1 className="text-2xl font-bold text-white">{pair.symbol}</h1>
                <Badge
                  variant="outline"
                  className={`border-0 ${
                    isPriceUp
                      ? 'bg-emerald-500/20 text-emerald-400'
                      : 'bg-red-500/20 text-red-400'
                  }`}
                >
                  {isPriceUp ? (
                    <ArrowUpRight className="w-3 h-3 mr-1" />
                  ) : (
                    <ArrowDownRight className="w-3 h-3 mr-1" />
                  )}
                  {isPriceUp ? '+' : ''}{pair.priceChange24h.toFixed(2)}%
                </Badge>
              </div>
              <div className="flex items-center gap-4 mt-1">
                <span className="text-2xl font-bold text-white">{formatPrice(pair.price)}</span>
                <span className="text-sm text-gray-500">{pair.quoteToken}</span>
              </div>
            </div>
          </div>
          <div className="flex gap-3">
            <Button
              variant="outline"
              onClick={handleRefresh}
              disabled={isLoading}
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
            >
              <RefreshCw className={`w-4 h-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
              刷新
            </Button>
          </div>
        </div>
      </FadeIn>

      {/* Stats Grid */}
      <FadeIn delay={0.1}>
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
          {[
            { label: '24h最高', value: formatPrice(pair.high24h), change: null },
            { label: '24h最低', value: formatPrice(pair.low24h), change: null },
            { label: '24h成交量', value: formatNumber(pair.volume24h), change: pair.baseToken },
            { label: '24h成交额', value: formatNumber(pair.volume24hQuote), change: pair.quoteToken },
          ].map((stat, idx) => (
            <GlassCard key={stat.label} className="p-4">
              <div className="text-xs text-gray-500 mb-1">{stat.label}</div>
              <div className="flex items-baseline gap-2">
                <span className="text-lg font-semibold text-white">{stat.value}</span>
                {stat.change && <span className="text-xs text-gray-400">{stat.change}</span>}
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left - Chart & Info */}
        <div className="lg:col-span-2 space-y-6">
          {/* Chart Area */}
          <FadeIn delay={0.2}>
            <GlassCard className="p-6">
              <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
                <div className="flex items-center justify-between">
                  <TabsList className="bg-slate-800/50 p-1 rounded-xl border border-white/10">
                    <TabsTrigger value="chart" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
                      <BarChart3 className="w-4 h-4 mr-2" />
                      K线图
                    </TabsTrigger>
                    <TabsTrigger value="depth" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
                      <Activity className="w-4 h-4 mr-2" />
                      深度图
                    </TabsTrigger>
                    <TabsTrigger value="history" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
                      <Clock className="w-4 h-4 mr-2" />
                      历史成交
                    </TabsTrigger>
                  </TabsList>

                  {/* Timeframe selector */}
                  <div className="flex gap-1">
                    {['1m', '5m', '15m', '1h', '4h', '1d', '1w'].map(tf => (
                      <Button
                        key={tf}
                        size="sm"
                        variant="outline"
                        className="text-xs rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                      >
                        {tf}
                      </Button>
                    ))}
                  </div>
                </div>

                <TabsContent value="chart" className="m-0">
                  <div className="h-96 rounded-xl bg-gradient-to-b from-slate-800/50 to-slate-900/50 border border-white/10 flex items-center justify-center relative overflow-hidden">
                    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
                    <div className="text-center">
                      <div className="w-20 h-20 rounded-full bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 mx-auto mb-4 shadow-lg shadow-purple-500/25" />
                      <p className="text-gray-400 font-medium">K线图表区域</p>
                      <p className="text-sm text-gray-500 mt-1">集成 ECharts Trading View</p>
                      <div className="mt-4 flex gap-2 justify-center">
                        <Badge variant="outline" className="border-white/10 text-gray-400">蜡烛图</Badge>
                        <Badge variant="outline" className="border-white/10 text-gray-400">成交量</Badge>
                        <Badge variant="outline" className="border-white/10 text-gray-400">指标</Badge>
                      </div>
                    </div>
                  </div>
                </TabsContent>

                <TabsContent value="depth" className="m-0">
                  <div className="h-96">
                    <MarketDepth
                      pair={pair}
                      formatNumber={formatNumber}
                      formatPrice={formatPrice}
                    />
                  </div>
                </TabsContent>

                <TabsContent value="history" className="m-0">
                  <div className="h-96 overflow-auto">
                    <TradeHistory
                      formatNumber={formatNumber}
                      formatPrice={formatPrice}
                    />
                  </div>
                </TabsContent>
              </Tabs>
            </GlassCard>
          </FadeIn>

          {/* Order Book */}
          <FadeIn delay={0.3}>
            <GlassCard className="p-6">
              <div className="flex items-center gap-3 mb-6">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                  <TrendingUp className="w-5 h-5 text-white" />
                </div>
                <h3 className="text-lg font-semibold text-white">订单簿</h3>
              </div>
              <div className="grid grid-cols-2 gap-6">
                {/* Asks */}
                <div>
                  <div className="flex items-center justify-between mb-2 text-xs text-gray-500">
                    <span>价格 ({pair.quoteToken})</span>
                    <span>数量 ({pair.baseToken})</span>
                  </div>
                  <div className="space-y-1">
                    {[...Array(10)].map((_, i) => {
                      const price = pair.price * (1 + (10 - i) * 0.001);
                      const amount = Math.random() * 10000 + 1000;
                      const percentage = Math.random() * 100;
                      return (
                        <div key={`ask-${i}`} className="flex items-center gap-2 text-sm py-1">
                          <div className="w-full flex items-center">
                            <div
                              className="absolute right-0 h-6 bg-red-500/20"
                              style={{ width: `${percentage}%` }}
                            />
                            <span className="relative z-10 w-32 text-red-400">{formatPrice(price)}</span>
                            <span className="relative z-10 flex-1 text-right text-gray-400">{amount.toFixed(2)}</span>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>

                {/* Bids */}
                <div>
                  <div className="flex items-center justify-between mb-2 text-xs text-gray-500">
                    <span>价格 ({pair.quoteToken})</span>
                    <span>数量 ({pair.baseToken})</span>
                  </div>
                  <div className="space-y-1">
                    {[...Array(10)].map((_, i) => {
                      const price = pair.price * (1 - (i + 1) * 0.001);
                      const amount = Math.random() * 10000 + 1000;
                      const percentage = Math.random() * 100;
                      return (
                        <div key={`bid-${i}`} className="flex items-center gap-2 text-sm py-1">
                          <div className="w-full flex items-center">
                            <div
                              className="absolute right-0 h-6 bg-emerald-500/20"
                              style={{ width: `${percentage}%` }}
                            />
                            <span className="relative z-10 w-32 text-emerald-400">{formatPrice(price)}</span>
                            <span className="relative z-10 flex-1 text-right text-gray-400">{amount.toFixed(2)}</span>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>
              </div>

              {/* Current Price */}
              <div className="py-4 text-center border-y border-white/10 my-4">
                <span className="text-2xl font-bold text-white">{formatPrice(pair.price)}</span>
                <span className="text-lg text-emerald-400 ml-2">↑ {pair.priceChange24h.toFixed(2)}%</span>
              </div>
            </GlassCard>
          </FadeIn>
        </div>

        {/* Right - Trading Panel */}
        <div className="lg:col-span-1">
          <FadeIn delay={0.2}>
            <GlassCard className="p-6 sticky top-4">
              <TradingPanel
                pair={pair}
                userBalances={userBalances}
                onOrderSuccess={handleRefresh}
                formatNumber={formatNumber}
                formatPrice={formatPrice}
              />
            </GlassCard>
          </FadeIn>
        </div>
      </div>
    </div>
  );
};

export default TradingPage;
