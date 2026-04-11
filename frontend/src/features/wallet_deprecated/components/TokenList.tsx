import React, { useMemo, useState, useEffect } from 'react';
import { useAccount, useBalance } from 'wagmi';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  TrendingUp,
  TrendingDown,
  BarChart3,
  List,
  PieChart,
  Trophy,
  KeyRound,
  RefreshCw
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { WALLET_TEXT } from '@/texts/wallet';
import { formatEther } from 'viem';
import { Copy, ExternalLink } from 'lucide-react';
import { apiClient } from '@/services/api';

interface Token {
  id: string;
  symbol: string;
  name: string;
  balance: string;
  usdValue: number;
  change24h: number;
  change7d: number;
  address: string;
  decimals: number;
  logo?: string;
  isFavorite: boolean;
  isVerified: boolean;
  category: 'native' | 'erc20' | 'nft' | 'defi';
}

const TokenList: React.FC = () => {
  const { isZh } = useLanguage();
  const { address } = useAccount();
  const { data: ethBalance } = useBalance({ address });

  const [tokens, setTokens] = useState<Token[]>([]);
  const [loading, setLoading] = useState(false);
  const [totalValue, setTotalValue] = useState(0);
  const [totalChange24h, setTotalChange24h] = useState(0);

  // 获取真实代币余额
  const fetchTokenBalances = async () => {
    setLoading(true);
    try {
      const response = await apiClient.get('/v2/token-economy/wallet/balances');
      const data = response.data;

      if (data.balances && Array.isArray(data.balances)) {
        const mappedTokens: Token[] = data.balances.map((b: any, idx: number) => ({
          id: String(idx + 1),
          symbol: b.symbol,
          name: b.symbol,
          balance: String(b.balance || 0),
          usdValue: b.usdValue || 0,
          change24h: b.changePercent24h || 0,
          change7d: 0,
          address: '',
          decimals: 18,
          isFavorite: false,
          isVerified: true,
          category: 'erc20' as const,
        }));
        setTokens(mappedTokens);
        setTotalValue(data.stats?.totalValue || 0);
        setTotalChange24h(data.stats?.totalChangePercent24h || 0);
      }
    } catch (error) {
      console.error('Failed to fetch token balances:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchTokenBalances();
  }, [address]);

  const change24h = useMemo(() => {
    if (totalValue === 0) return 0;
    return totalChange24h;
  }, [totalValue, totalChange24h]);

  const allocation = useMemo(() => {
    return tokens.map(t => ({
      id: t.id,
      symbol: t.symbol,
      name: t.name,
      value: t.usdValue,
      percent: totalValue === 0 ? 0 : (t.usdValue / totalValue) * 100,
      change24h: t.change24h,
      color: t.category === 'native' ? 'bg-blue-500' : t.category === 'erc20' ? 'bg-green-500' : 'bg-purple-500',
    }));
  }, [tokens, totalValue]);

  const topGainers = useMemo(() => [...tokens].sort((a,b)=>b.change24h-a.change24h).slice(0,3), [tokens]);
  const topLosers  = useMemo(() => [...tokens].sort((a,b)=>a.change24h-b.change24h).slice(0,3), [tokens]);

  // 重新设计：不显示代币列表，改为总览 + 配置 + 涨跌榜

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };

  const formatBalance = (balance: string, _decimals: number) => {
    const num = parseFloat(balance);
    if (num >= 1000000) {
      return (num / 1000000).toFixed(2) + 'M';
    } else if (num >= 1000) {
      return (num / 1000).toFixed(2) + 'K';
    } else {
      return num.toFixed(4);
    }
  };

  const getCategoryColor = (category: string) => {
    switch (category) {
      case 'native':
        return 'bg-blue-100 text-blue-800';
      case 'erc20':
        return 'bg-green-100 text-green-800';
      case 'defi':
        return 'bg-purple-100 text-purple-800';
      case 'nft':
        return 'bg-pink-100 text-pink-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  return (
    <div className="space-y-6">
      {/* 钱包地址（左列加上地址） */}
      <Card className="rounded-xl border border-gray-200 shadow-sm">
        <CardHeader className="py-3 px-4">
          <CardTitle className="flex items-center space-x-2 text-base font-medium">
            <div className="w-6 h-6 bg-gradient-to-r from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
              <KeyRound className="h-3 w-3 text-white" />
            </div>
            <span>{isZh ? '钱包地址' : 'Wallet Address'}</span>
          </CardTitle>
        </CardHeader>
        <CardContent className="p-4 pt-0">
          <div className="flex items-center gap-2">
            <code className="font-mono text-sm bg-gray-50 border rounded-md px-3 py-2 flex-1 select-all">
              {address || (isZh ? '未连接' : 'Not connected')}
            </code>
            <Button
              variant="outline"
              size="sm"
              className="hover:scale-105 active:scale-95 transition-transform"
              onClick={() => address && navigator.clipboard.writeText(address)}
            >
              <Copy className="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="sm"
              className="hover:scale-105 active:scale-95 transition-transform"
              onClick={() => address && window.open(`https://arbiscan.io/address/${address}`, '_blank')}
            >
              <ExternalLink className="h-4 w-4" />
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 汇总 */}
      <Card>
        <CardHeader>
          <div className="flex items-center space-x-2">
            <BarChart3 className="w-4 h-4 text-blue-600" />
            <CardTitle className="text-base font-medium">{isZh ? WALLET_TEXT.overview.zh : WALLET_TEXT.overview.en}</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="p-4 border rounded-lg">
              <div className="text-xs text-gray-500 mb-1">{isZh ? WALLET_TEXT.totalValue.zh : WALLET_TEXT.totalValue.en}</div>
              <div className="text-xl font-semibold">{formatCurrency(totalValue)}</div>
            </div>
            <div className="p-4 border rounded-lg">
              <div className="text-xs text-gray-500 mb-1">{isZh ? WALLET_TEXT.tokensHeld.zh : WALLET_TEXT.tokensHeld.en}</div>
              <div className="text-xl font-semibold">{tokens.length}</div>
            </div>
            <div className="p-4 border rounded-lg">
              <div className="text-xs text-gray-500 mb-1">{isZh ? WALLET_TEXT.change24h.zh : WALLET_TEXT.change24h.en}</div>
              <div className={`text-xl font-semibold ${change24h>=0?'text-green-600':'text-red-600'}`}>
                {change24h>=0?'+':''}{change24h.toFixed(2)}%
              </div>
            </div>
            {/* 第4项改为独立清单，下方单独展示，这里不再放 */}
          </div>
        </CardContent>
      </Card>

      {/* 我的代币清单：符号/持币量/当前价格 */}
      <Card>
        <CardHeader>
          <div className="flex items-center space-x-2">
            <List className="w-4 h-4 text-green-600" />
            <CardTitle className="text-base font-medium">{isZh ? WALLET_TEXT.myTokensList.zh : WALLET_TEXT.myTokensList.en}</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-3 text-xs text-gray-500 px-2 pb-2">
            <div>{isZh ? WALLET_TEXT.token.zh : WALLET_TEXT.token.en}</div>
            <div className="text-right">{isZh ? WALLET_TEXT.balance.zh : WALLET_TEXT.balance.en}</div>
            <div className="text-right">{isZh ? WALLET_TEXT.price.zh : WALLET_TEXT.price.en}</div>
          </div>
          <div className="divide-y">
            {tokens.map(t => {
              const bal = parseFloat(t.balance || '0');
              const price = bal > 0 ? t.usdValue / bal : (t.usdValue > 0 ? t.usdValue : 0);
              const priceStr = bal > 0 ? `$${price.toFixed(4)}` : '-';
              return (
                <div key={t.id} className="grid grid-cols-3 items-center py-2 px-2">
                  <div className="flex items-center gap-2">
                    <Badge className={getCategoryColor(t.category)}>{t.symbol}</Badge>
                    <span className="text-sm text-gray-600">{t.name}</span>
                  </div>
                  <div className="text-right text-sm font-medium">{formatBalance(t.balance, t.decimals)}</div>
                  <div className="text-right text-sm">{priceStr}</div>
                </div>
              );
            })}
          </div>
        </CardContent>
      </Card>

      {/* 配置占比 */}
      <Card>
        <CardHeader>
          <div className="flex items-center space-x-2">
            <PieChart className="w-4 h-4 text-purple-600" />
            <CardTitle className="text-base font-medium">{isZh ? '资产配置' : 'Allocation'}</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            {allocation.map(item => (
              <div key={item.id} className="space-y-1">
                <div className="flex items-center justify-between text-sm">
                  <div className="flex items-center gap-2">
                    <span className={`inline-block w-2 h-2 rounded-full ${item.color}`} />
                    <span className="font-medium">{item.symbol}</span>
                    <span className="text-gray-500">{item.name}</span>
                  </div>
                  <div className="text-gray-700 font-medium">{item.percent.toFixed(2)}%</div>
                </div>
                <div className="w-full h-2 bg-gray-100 rounded">
                  <div className={`h-2 rounded ${item.color}`} style={{ width: `${Math.max(2, item.percent)}%` }} />
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 涨跌榜 */}
      <Card>
        <CardHeader>
          <div className="flex items-center space-x-2">
            <Trophy className="w-4 h-4 text-yellow-600" />
            <CardTitle className="text-base font-medium">{isZh ? '涨跌榜' : 'Top Movers'}</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="p-4 border rounded-lg">
              <div className="text-sm font-medium mb-2 flex items-center gap-1 text-green-600"><TrendingUp className="h-4 w-4" />{isZh ? '涨幅前三' : 'Top Gainers'}</div>
              <div className="space-y-2">
                {topGainers.map(t => (
                  <div key={t.id} className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <Badge className={getCategoryColor(t.category)}>{t.symbol}</Badge>
                      <span className="text-gray-500 text-sm">{t.name}</span>
                    </div>
                    <div className="text-sm font-medium text-green-600">+{t.change24h.toFixed(2)}%</div>
                  </div>
                ))}
              </div>
            </div>
            <div className="p-4 border rounded-lg">
              <div className="text-sm font-medium mb-2 flex items-center gap-1 text-red-600"><TrendingDown className="h-4 w-4" />{isZh ? '跌幅前三' : 'Top Losers'}</div>
              <div className="space-y-2">
                {topLosers.map(t => (
                  <div key={t.id} className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <Badge className={getCategoryColor(t.category)}>{t.symbol}</Badge>
                      <span className="text-gray-500 text-sm">{t.name}</span>
                    </div>
                    <div className="text-sm font-medium text-red-600">{t.change24h.toFixed(2)}%</div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default TokenList;
