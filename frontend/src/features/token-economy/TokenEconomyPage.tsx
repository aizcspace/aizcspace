/**
 * Token Economy 页面 - 代币经济系统
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  TrendingUp,
  TrendingDown,
  Wallet,
  Star,
  BarChart3,
  Clock,
  ArrowUpRight,
  ArrowDownRight,
  DollarSign,
  Activity
} from 'lucide-react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Skeleton } from '@/components/ui/skeleton';
import { useToast } from '@/hooks/use-toast';
import { useNavigationAdapter } from '@/packages/core/platform';

const API_BASE = '/api/v1/token-economy';

export function TokenEconomyPage() {
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const [activeTab, setActiveTab] = useState('overview');
  const [selectedToken, setSelectedToken] = useState('AIZC');

  const { data, isLoading, error } = useQuery({
    queryKey: ['token-economy'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/stats`);
      if (!res.ok) throw new Error('Failed to fetch token economy stats');
      return res.json();
    }
  });

  const { data: tokensData } = useQuery({
    queryKey: ['tokens'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/tokens`);
      if (!res.ok) throw new Error('Failed to fetch tokens');
      return res.json();
    }
  });

  if (isLoading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-8">
          {[...Array(4)].map((_, i) => (
            <Skeleton key={i} className="h-32" />
          ))}
        </div>
        <Skeleton className="h-96" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center text-red-600">
          <p>加载失败，请稍后重试</p>
          <Button onClick={() => window.location.reload()} className="mt-4">
            重新加载
          </Button>
        </div>
      </div>
    );
  }

  const stats = data?.stats || {};
  const tokens = tokensData?.tokens || [
    { symbol: 'AIZC', name: 'AIZC Token', price: 1.25, change24h: 5.2, volume: 1250000 },
    { symbol: 'AIT', name: 'AIT Token', price: 0.85, change24h: -2.1, volume: 850000 },
    { symbol: 'GAAS', name: 'GAAS Token', price: 2.15, change24h: 8.5, volume: 2100000 },
  ];

  return (
    <div className="container mx-auto py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold flex items-center gap-2">
            <Wallet className="h-8 w-8" />
            代币经济
          </h1>
          <p className="text-muted-foreground mt-2">
            管理您的代币资产、查看市场行情
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={() => navigation.push('/token-economy/wallet')}>
            <Wallet className="h-4 w-4 mr-2" />
            钱包
          </Button>
          <Button onClick={() => navigation.push('/token-economy/trade')}>
            <TrendingUp className="h-4 w-4 mr-2" />
            交易
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总资产</CardTitle>
            <Wallet className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total_balance || '0.00'} AIZC</div>
            <p className="text-xs text-muted-foreground">
              ≈ ${stats.total_balance_usd || '0.00'} USD
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">24h 交易量</CardTitle>
            <BarChart3 className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.volume_24h || '0.00'}</div>
            <p className="text-xs text-muted-foreground">
              {stats.volume_change_24h > 0 ? '+' : ''}{stats.volume_change_24h || 0}%
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">AIZC 价格</CardTitle>
            <DollarSign className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">${stats.aizc_price || '1.25'}</div>
            <p className={`text-xs ${(stats.aizc_change_24h || 5.2) >= 0 ? 'text-green-600' : 'text-red-600'}`}>
              {(stats.aizc_change_24h || 5.2) >= 0 ? '+' : ''}{stats.aizc_change_24h || 5.2}%
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">活跃地址</CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.active_addresses || '1,234'}</div>
            <p className="text-xs text-muted-foreground">
              +{stats.new_addresses_24h || 56} 新增
            </p>
          </CardContent>
        </Card>
      </div>

      {/* 内容标签 */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="overview">
            <BarChart3 className="h-4 w-4 mr-2" />
            概览
          </TabsTrigger>
          <TabsTrigger value="tokens">
            <Star className="h-4 w-4 mr-2" />
            代币列表
          </TabsTrigger>
          <TabsTrigger value="history">
            <Clock className="h-4 w-4 mr-2" />
            交易历史
          </TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>市场概览</CardTitle>
              <CardDescription>代币市场表现和趋势</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {/* 代币列表 */}
                <div className="space-y-4">
                  <h3 className="font-semibold">热门代币</h3>
                  {tokens.map((token: any) => (
                    <div
                      key={token.symbol}
                      className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50 cursor-pointer"
                      onClick={() => setSelectedToken(token.symbol)}
                    >
                      <div className="flex items-center gap-4">
                        <div className="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                          <span className="font-bold text-primary">{token.symbol[0]}</span>
                        </div>
                        <div>
                          <h4 className="font-medium">{token.name}</h4>
                          <p className="text-sm text-muted-foreground">{token.symbol}</p>
                        </div>
                      </div>
                      <div className="text-right">
                        <p className="font-medium">${token.price}</p>
                        <p className={`text-sm ${token.change24h >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                          {token.change24h >= 0 ? '+' : ''}{token.change24h}%
                        </p>
                      </div>
                    </div>
                  ))}
                </div>

                {/* 图表占位 */}
                <div className="flex items-center justify-center border rounded-lg bg-muted/30 min-h-[300px]">
                  <div className="text-center text-muted-foreground">
                    <BarChart3 className="h-12 w-12 mx-auto mb-4" />
                    <p>价格图表</p>
                    <p className="text-sm">功能开发中...</p>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="tokens">
          <Card>
            <CardHeader>
              <CardTitle>代币列表</CardTitle>
              <CardDescription>所有支持的代币</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {tokens.map((token: any) => (
                  <div
                    key={token.symbol}
                    className="flex items-center justify-between p-4 border rounded-lg"
                  >
                    <div className="flex items-center gap-4">
                      <div className="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                        <span className="font-bold text-primary">{token.symbol[0]}</span>
                      </div>
                      <div>
                        <h4 className="font-medium">{token.name}</h4>
                        <p className="text-sm text-muted-foreground">{token.symbol}</p>
                      </div>
                    </div>
                    <div className="flex items-center gap-8">
                      <div className="text-right">
                        <p className="font-medium">${token.price}</p>
                        <p className={`text-sm ${token.change24h >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                          {token.change24h >= 0 ? '+' : ''}{token.change24h}%
                        </p>
                      </div>
                      <div className="text-right">
                        <p className="font-medium">${(token.volume / 1000000).toFixed(2)}M</p>
                        <p className="text-sm text-muted-foreground">24h 交易量</p>
                      </div>
                      <Button variant="outline" size="sm">
                        交易
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="history">
          <Card>
            <CardHeader>
              <CardTitle>交易历史</CardTitle>
              <CardDescription>您的近期交易记录</CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-muted-foreground text-center py-8">
                暂无交易记录
              </p>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default TokenEconomyPage;
