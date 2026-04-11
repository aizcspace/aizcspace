import React, { useState, useEffect } from 'react';
import { useAccount } from 'wagmi';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { 
  TrendingUp, 
  DollarSign, 
  PieChart,
  ArrowUpRight,
  ArrowDownRight,
  Eye,
  EyeOff,
  Loader2,
  Wallet as WalletIcon,
  Copy,
  ExternalLink
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { walletApi } from '@/services/walletApi';
import type { TokenBalance as TokenBalanceType, PortfolioOverview as PortfolioOverviewType } from '@/services/walletApi';

// remove local TokenBalance interface; use API types

type PortfolioOverviewMode = 'full' | 'tab';

interface PortfolioOverviewProps {
  mode?: PortfolioOverviewMode; // full: 左列完整页; tab: 右侧“组合”紧凑视图
}

const PortfolioOverview: React.FC<PortfolioOverviewProps> = ({ mode = 'full' }) => {
  const { isZh } = useLanguage();
  const { address } = useAccount();
  // balance not used here
  const [showValues, setShowValues] = useState(true);
  const [totalValue, setTotalValue] = useState(0);
  const [change24h, setChange24h] = useState(0);
  const [tokens, setTokens] = useState<TokenBalanceType[]>([]);
  const [, setPortfolioData] = useState<PortfolioOverviewType | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      // 当没有地址时注入演示数据
      if (!address) {
        try {
          const demoTokens: TokenBalanceType[] = [
            { 
              symbol: 'ARB', 
              name: 'Arbitrum', 
              balance: '12345.678', 
              usd_value: 24567.89, 
              change_24h: 1.82,
              change_7d: 5.2,
              address: '0x1234567890123456789012345678901234567890',
              decimals: 18,
              is_verified: true,
              logo_url: '',
              is_favorite: false,
              category: 'Layer 2'
            },
            { 
              symbol: 'ETH', 
              name: 'Ether', 
              balance: '2.3456', 
              usd_value: 7800.12, 
              change_24h: -0.94,
              change_7d: 2.1,
              address: '0x0000000000000000000000000000000000000000',
              decimals: 18,
              is_verified: true,
              logo_url: '',
              is_favorite: true,
              category: 'Ethereum'
            },
            { 
              symbol: 'USDC', 
              name: 'USD Coin', 
              balance: '1500', 
              usd_value: 1500.0, 
              change_24h: 0.01,
              change_7d: 0.05,
              address: '0x1234567890123456789012345678901234567891',
              decimals: 6,
              is_verified: true,
              logo_url: '',
              is_favorite: false,
              category: 'Stablecoin'
            },
          ];
          setTokens(demoTokens);
          const total = demoTokens.reduce((sum, token) => sum + token.usd_value, 0);
          setTotalValue(total);
          const weightedChange = demoTokens.reduce((sum, token) => sum + (token.change_24h * token.usd_value), 0) / total;
          setChange24h(weightedChange);
        } finally {
          setLoading(false);
        }
        return;
      }

      try {
        setLoading(true);
        const [tokensData, portfolioData] = await Promise.all([
          walletApi.getTokenBalances(address),
          walletApi.getPortfolioOverview(address)
        ]);
        
        setTokens(tokensData);
        setPortfolioData(portfolioData);
        
        // 计算总价值和变化
        const total = tokensData.reduce((sum, token) => sum + token.usd_value, 0);
        setTotalValue(total);
        
        const weightedChange = tokensData.reduce((sum, token) => {
          return sum + (token.change_24h * token.usd_value);
        }, 0) / total;
        setChange24h(weightedChange);
      } catch (err) {
        console.error('Failed to fetch portfolio data:', err);
        setError('Failed to load portfolio data');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [address]);

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };


  if (loading) {
    return (
      <div className="space-y-6">
        <Card>
          <CardHeader>
            <div className="flex items-center justify-center">
              <Loader2 className="h-6 w-6 animate-spin mr-2" />
              <span>{isZh ? '加载中...' : 'Loading...'}</span>
            </div>
          </CardHeader>
        </Card>
      </div>
    );
  }

  if (error) {
    return (
      <div className="space-y-6">
        <Card>
          <CardContent className="text-center py-8">
            <p className="text-muted-foreground">{error}</p>
          </CardContent>
        </Card>
      </div>
    );
  }

  // 计算配置占比（用于 tab 模式展示）
  const allocations = tokens.map((t) => ({
    symbol: t.symbol,
    name: t.name,
    value: t.usd_value,
  }));
  const total = allocations.reduce((s, a) => s + a.value, 0);
  const sortedAlloc = allocations
    .map((a) => ({ ...a, percent: total > 0 ? (a.value / total) * 100 : 0 }))
    .sort((a, b) => b.percent - a.percent)
    .slice(0, 5);

  return (
    <div className="space-y-5">
      {/* 钱包地址信息 - 仅 full 模式显示 */}
      {mode === 'full' && (
      <Card className="rounded-xl border border-gray-200 shadow-sm">
        <CardHeader className="py-3 px-4">
          <CardTitle className="flex items-center space-x-2 text-base font-medium">
            <WalletIcon className="h-4 w-4" />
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
      )}

      {/* 快速操作（移至总价值上方） - 仅 full 模式显示 */}
      {mode === 'full' && (
      <Card className="rounded-xl border border-gray-200 shadow-sm">
        <CardHeader className="py-3 px-4">
          <CardTitle className="text-base font-medium">{isZh ? '快速操作' : 'Quick Actions'}</CardTitle>
        </CardHeader>
        <CardContent className="p-4 pt-0">
          {/* 恢复四个图标入口，加入轻动画 */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            <Button variant="outline" className="h-16 flex flex-col items-center justify-center space-y-1.5 transition-transform hover:scale-[1.02] active:scale-[0.98]">
              <TrendingUp className="h-5 w-5" />
              <span className="text-sm">{isZh ? '交易' : 'Trade'}</span>
            </Button>
            <Button variant="outline" className="h-16 flex flex-col items-center justify-center space-y-1.5 transition-transform hover:scale-[1.02] active:scale-[0.98]">
              <PieChart className="h-5 w-5" />
              <span className="text-sm">{isZh ? '投资组合' : 'Portfolio'}</span>
            </Button>
            <Button variant="outline" className="h-16 flex flex-col items-center justify-center space-y-1.5 transition-transform hover:scale-[1.02] active:scale-[0.98]">
              <DollarSign className="h-5 w-5" />
              <span className="text-sm">{isZh ? '质押' : 'Stake'}</span>
            </Button>
            <Button variant="outline" className="h-16 flex flex-col items-center justify-center space-y-1.5 transition-transform hover:scale-[1.02] active:scale-[0.98]">
              <ArrowUpRight className="h-5 w-5" />
              <span className="text-sm">{isZh ? '发射' : 'Launch'}</span>
            </Button>
          </div>
        </CardContent>
      </Card>
      )}

      {/* 总价值卡片 */}
      <Card className="rounded-xl border border-gray-200 shadow-sm">
        <CardHeader className="py-2 px-3">
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center space-x-2 text-base font-medium">
              <PieChart className="h-4 w-4" />
              <span>{isZh ? '投资组合总价值' : 'Portfolio Value'}</span>
            </CardTitle>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setShowValues(!showValues)}
            >
              {showValues ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
            </Button>
          </div>
        </CardHeader>
        <CardContent className="p-3 pt-0">
          <div className="text-center">
            <div className="text-2xl font-semibold text-gray-900 mb-1">
              {showValues ? formatCurrency(totalValue) : '••••••'}
            </div>
            <div className={`flex items-center justify-center space-x-2 ${
              change24h >= 0 ? 'text-green-600' : 'text-red-600'
            }`}>
              {change24h >= 0 ? (
                <ArrowUpRight className="h-3.5 w-3.5" />
              ) : (
                <ArrowDownRight className="h-3.5 w-3.5" />
              )}
              <span className="text-xs font-medium">
                {showValues ? `${change24h >= 0 ? '+' : ''}${change24h.toFixed(2)}%` : '•••'}
              </span>
              <span className="text-xs text-gray-500">
                {isZh ? '24小时' : '24h'}
              </span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 资产配置（紧凑版，仅 tab 模式显示） */}
      {mode === 'tab' && (
        <Card className="rounded-xl border border-gray-200 shadow-sm">
          <CardHeader className="py-3 px-4">
            <CardTitle className="text-base font-medium">{isZh ? '资产配置' : 'Allocation'}</CardTitle>
          </CardHeader>
          <CardContent className="p-4 pt-0">
            <div className="space-y-3">
              {sortedAlloc.map((a) => (
                <div key={a.symbol} className="space-y-1">
                  <div className="flex items-center justify-between text-sm">
                    <span className="text-gray-700 font-medium">{a.symbol}</span>
                    <span className="text-gray-600">{a.percent.toFixed(2)}%</span>
                  </div>
                  <div className="w-full h-2 bg-gray-100 rounded">
                    <div className="h-2 rounded bg-blue-500" style={{ width: `${Math.max(2, a.percent)}%` }} />
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* 持有代币列表在右侧“我的代币概览”中展示，这里不再重复 */}

      {/* 快速操作 - 已上移 */}
    </div>
  );
};

export default PortfolioOverview;
