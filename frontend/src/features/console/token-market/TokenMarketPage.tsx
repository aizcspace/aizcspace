import React, { useState, useEffect, useMemo } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import {
  TrendingUp, TrendingDown, BarChart3, ArrowUpRight, ArrowDownRight,
  RefreshCw, Search, Star, ChevronLeft, ChevronRight, Filter,
  Activity, DollarSign, PieChart, Wallet, Clock, Zap
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue
} from '@/components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useToast } from '@/hooks/use-toast';
import {
  Token, TradingPair, MOCK_TOKENS, MOCK_TRADING_PAIRS,
  MOCK_USER_BALANCES, MOCK_MARKET_STATS, mockTokenMarketApi
} from './data';
import TokenList from './components/TokenList';
import TradingPairs from './components/TradingPairs';
import MarketDepth from './components/MarketDepth';
import TradingPanel from './components/TradingPanel';
import TradeHistory from './components/TradeHistory';
import TokenDetail from './components/TokenDetail';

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

// Format number helper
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

export const TokenMarketPage: React.FC = () => {
  const { toast } = useToast();
  const navigate = useNavigate();
  const { tokenId } = useParams<{ tokenId: string }>();

  const [activeTab, setActiveTab] = useState('market');
  const [selectedPair, setSelectedPair] = useState<TradingPair>(MOCK_TRADING_PAIRS[0]);
  const [selectedToken, setSelectedToken] = useState<Token | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [sortBy, setSortBy] = useState('marketCap');
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
  const [isLoading, setIsLoading] = useState(false);
  const [marketStats, setMarketStats] = useState(MOCK_MARKET_STATS);
  const [userBalances, setUserBalances] = useState(MOCK_USER_BALANCES);
  const [tokens, setTokens] = useState<Token[]>(MOCK_TOKENS);
  const [tradingPairs, setTradingPairs] = useState<TradingPair[]>(MOCK_TRADING_PAIRS);

  // Load data
  useEffect(() => {
    const loadData = async () => {
      setIsLoading(true);
      try {
        const [stats, balances, tokensData, pairsData] = await Promise.all([
          mockTokenMarketApi.getMarketStats(),
          mockTokenMarketApi.getUserBalances(),
          mockTokenMarketApi.getTokens(),
          mockTokenMarketApi.getTradingPairs()
        ]);
        setMarketStats(stats);
        setUserBalances(balances);
        setTokens(tokensData.items);
        setTradingPairs(pairsData.items);
      } catch (error) {
        console.error('Error loading data:', error);
      } finally {
        setIsLoading(false);
      }
    };
    loadData();
  }, []);

  // Filtered and sorted tokens
  const filteredTokens = useMemo(() => {
    let result = tokens.filter(token =>
      token.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      token.symbol.toLowerCase().includes(searchQuery.toLowerCase())
    );

    result = result.sort((a, b) => {
      let aValue: number, bValue: number;
      switch (sortBy) {
        case 'price': aValue = a.price; bValue = b.price; break;
        case 'marketCap': aValue = a.marketCap; bValue = b.marketCap; break;
        case 'volume24h': aValue = a.volume24h; bValue = b.volume24h; break;
        case 'priceChange24h': aValue = a.priceChange24h; bValue = b.priceChange24h; break;
        default: aValue = a.marketCap; bValue = b.marketCap;
      }
      return sortOrder === 'asc' ? aValue - bValue : bValue - aValue;
    });

    return result;
  }, [tokens, searchQuery, sortBy, sortOrder]);

  // Handle refresh
  const handleRefresh = async () => {
    setIsLoading(true);
    toast({ title: '刷新数据中...' });
    try {
      const [tokensData, pairsData] = await Promise.all([
        mockTokenMarketApi.getTokens(),
        mockTokenMarketApi.getTradingPairs()
      ]);
      setTokens(tokensData.items);
      setTradingPairs(pairsData.items);
      toast({ title: '数据已刷新' });
    } catch (error) {
      toast({ title: '刷新失败', variant: 'destructive' });
    } finally {
      setIsLoading(false);
    }
  };

  // Handle token select
  const handleTokenSelect = (token: Token) => {
    setSelectedToken(token);
    setActiveTab('token');
  };

  // Handle pair select
  const handlePairSelect = (pair: TradingPair) => {
    setSelectedPair(pair);
    setActiveTab('trade');
  };

  // Calculate total balance
  const totalBalance = useMemo(() => {
    let total = userBalances.USDT;
    tokens.forEach(token => {
      const balance = userBalances[token.symbol as keyof typeof userBalances] || 0;
      total += balance * token.price;
    });
    return total;
  }, [userBalances, tokens]);

  // View token detail
  if (tokenId || selectedToken) {
    const token = tokens.find(t => t.id === tokenId) || selectedToken;
    if (token) {
      return (
        <TokenDetail
          token={token}
          onBack={() => {
            setSelectedToken(null);
            setActiveTab('market');
          }}
          userBalance={userBalances[token.symbol as keyof typeof userBalances] || 0}
        />
      );
    }
  }

  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
              <BarChart3 className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                代币市场
              </h1>
              <p className="text-sm text-gray-500 mt-1">交易、分析和资产管理</p>
            </div>
          </div>
          <div className="flex items-center gap-3">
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

      {/* Market Stats */}
      <FadeIn delay={0.1}>
        <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4">
          {[
            { label: '总市值', value: formatNumber(marketStats.totalMarketCap), icon: PieChart, color: 'from-blue-500 to-cyan-500' },
            { label: '24h成交量', value: formatNumber(marketStats.totalVolume24h), icon: Activity, color: 'from-purple-500 to-fuchsia-500' },
            { label: 'BTC主导率', value: `${marketStats.btcDominance}%`, icon: TrendingUp, color: 'from-amber-500 to-orange-500' },
            { label: 'ETH主导率', value: `${marketStats.ethDominance}%`, icon: Zap, color: 'from-emerald-500 to-teal-500' },
            { label: '恐惧贪婪', value: marketStats.fearGreedLabel, icon: Activity, color: 'from-pink-500 to-rose-500' },
            { label: '活跃币种', value: marketStats.activeCryptocurrencies.toLocaleString(), icon: DollarSign, color: 'from-indigo-500 to-violet-500' },
          ].map((stat, idx) => (
            <GlassCard key={stat.label} className="p-4">
              <div className={`absolute top-0 right-0 w-24 h-24 bg-gradient-to-br ${stat.color} opacity-5 rounded-full blur-2xl group-hover:opacity-10 transition-opacity`} />
              <div className="flex items-center gap-2 mb-2">
                <div className={`w-8 h-8 rounded-lg bg-gradient-to-br ${stat.color} flex items-center justify-center`}>
                  <stat.icon className="w-4 h-4 text-white" />
                </div>
                <span className="text-xs text-gray-400">{stat.label}</span>
              </div>
              <div className="text-lg font-bold text-white">{stat.value}</div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>

      {/* Portfolio Summary */}
      <FadeIn delay={0.15}>
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-6">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                <Wallet className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="text-lg font-semibold text-white">资产概览</h3>
                <p className="text-sm text-gray-500">当前账户总资产</p>
              </div>
            </div>
            <div className="text-right">
              <div className="text-2xl font-bold text-white">{formatNumber(totalBalance)}</div>
              <div className="flex items-center gap-2 text-sm">
                <span className="text-emerald-400 flex items-center">
                  <ArrowUpRight className="w-4 h-4" />
                  +5.23%
                </span>
                <span className="text-gray-500">24h</span>
              </div>
            </div>
          </div>
          <div className="grid grid-cols-4 gap-4">
            {Object.entries(userBalances).slice(0, 4).map(([symbol, balance]) => {
              const token = tokens.find(t => t.symbol === symbol);
              const value = balance * (token?.price || 1);
              return (
                <div key={symbol} className="p-3 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-2 mb-1">
                    <span className="text-xs text-gray-400">{symbol}</span>
                  </div>
                  <div className="text-sm font-medium text-white">{formatNumber(value)}</div>
                  <div className="text-xs text-gray-500">{balance.toLocaleString()} {symbol}</div>
                </div>
              );
            })}
          </div>
        </GlassCard>
      </FadeIn>

      {/* Main Content Tabs */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-0">
          <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
            <div className="border-b border-white/10 px-6">
              <TabsList className="bg-transparent h-14 w-full justify-start gap-6">
                <TabsTrigger value="market" className="data-[state=active]:bg-transparent data-[state=active]:text-white data-[state=active]:border-b-2 data-[state=active]:border-blue-500 data-[state=active]:shadow-none rounded-none px-0 text-gray-400 hover:text-white transition-colors">
                  <TrendingUp className="w-4 h-4 mr-2" />
                  市场行情
                </TabsTrigger>
                <TabsTrigger value="trade" className="data-[state=active]:bg-transparent data-[state=active]:text-white data-[state=active]:border-b-2 data-[state=active]:border-blue-500 data-[state=active]:shadow-none rounded-none px-0 text-gray-400 hover:text-white transition-colors">
                  <BarChart3 className="w-4 h-4 mr-2" />
                  交易
                </TabsTrigger>
                <TabsTrigger value="depth" className="data-[state=active]:bg-transparent data-[state=active]:text-white data-[state=active]:border-b-2 data-[state=active]:border-blue-500 data-[state=active]:shadow-none rounded-none px-0 text-gray-400 hover:text-white transition-colors">
                  <Activity className="w-4 h-4 mr-2" />
                  深度图
                </TabsTrigger>
                <TabsTrigger value="history" className="data-[state=active]:bg-transparent data-[state=active]:text-white data-[state=active]:border-b-2 data-[state=active]:border-blue-500 data-[state=active]:shadow-none rounded-none px-0 text-gray-400 hover:text-white transition-colors">
                  <Clock className="w-4 h-4 mr-2" />
                  交易历史
                </TabsTrigger>
              </TabsList>
            </div>

            <TabsContent value="market" className="p-6 m-0">
              {/* Search and Filter */}
              <div className="flex flex-col sm:flex-row gap-4 mb-6">
                <div className="relative flex-1">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
                  <Input
                    placeholder="搜索代币..."
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-10 h-11 rounded-xl border-white/10 bg-slate-900/50 text-white placeholder:text-gray-500"
                  />
                </div>
                <div className="flex gap-3">
                  <Select value={sortBy} onValueChange={setSortBy}>
                    <SelectTrigger className="w-40 h-11 rounded-xl border-white/10 bg-slate-900/50 text-white">
                      <Filter className="w-4 h-4 mr-2 text-gray-500" />
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-900 border-white/10">
                      <SelectItem value="marketCap">市值</SelectItem>
                      <SelectItem value="price">价格</SelectItem>
                      <SelectItem value="volume24h">24h成交量</SelectItem>
                      <SelectItem value="priceChange24h">24h涨跌</SelectItem>
                    </SelectContent>
                  </Select>
                  <Button
                    variant="outline"
                    onClick={() => setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc')}
                    className="h-11 px-3 rounded-xl border-white/10 bg-slate-900/50 text-gray-300 hover:text-white"
                  >
                    {sortOrder === 'asc' ? '↑' : '↓'}
                  </Button>
                </div>
              </div>

              {/* Token List */}
              <TokenList
                tokens={filteredTokens}
                onSelect={handleTokenSelect}
                formatNumber={formatNumber}
                formatPrice={formatPrice}
              />
            </TabsContent>

            <TabsContent value="trade" className="p-6 m-0">
              <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-1">
                  <TradingPairs
                    pairs={tradingPairs}
                    selectedPair={selectedPair}
                    onSelect={handlePairSelect}
                    formatNumber={formatNumber}
                    formatPrice={formatPrice}
                  />
                </div>
                <div className="lg:col-span-2">
                  <TradingPanel
                    pair={selectedPair}
                    userBalances={userBalances}
                    onOrderSuccess={handleRefresh}
                    formatNumber={formatNumber}
                    formatPrice={formatPrice}
                  />
                </div>
              </div>
            </TabsContent>

            <TabsContent value="depth" className="p-6 m-0">
              <MarketDepth
                pair={selectedPair}
                formatNumber={formatNumber}
                formatPrice={formatPrice}
              />
            </TabsContent>

            <TabsContent value="history" className="p-6 m-0">
              <TradeHistory
                formatNumber={formatNumber}
                formatPrice={formatPrice}
              />
            </TabsContent>
          </Tabs>
        </GlassCard>
      </FadeIn>
    </div>
  );
};

export default TokenMarketPage;
