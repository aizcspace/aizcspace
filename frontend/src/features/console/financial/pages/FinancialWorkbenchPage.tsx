/**
 * 金融工作台主页面
 * 整合量化策略、回测、AI交易代理等所有功能
 */

import React, { useState } from 'react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { StrategyManager } from '../components/StrategyManager';
import { BacktestPanel } from '../components/BacktestPanel';
import { AgentManager } from '../components/AgentManager';
import {
  useStrategies,
  useAgents,
  useMarketData,
  usePortfolioSummary,
  type MarketData,
} from '../hooks/useFinancial';
import {
  TrendingUp,
  TrendingDown,
  Activity,
  Wallet,
  BarChart3,
  Bot,
  Target,
  Clock,
  RefreshCw,
  ArrowUpRight,
  ArrowDownRight,
} from 'lucide-react';
import { formatNumber, formatPercent, formatDateTime } from '@/lib/utils';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';

// 市场数据卡片
function MarketDataCard({ data }: { data: MarketData }) {
  const isPositive = data.change24h >= 0;

  return (
    <Card className="hover:shadow-md transition-shadow">
      <CardContent className="p-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-muted-foreground">{data.symbol}</p>
            <p className="text-xl font-bold">{formatNumber(data.price)}</p>
          </div>
          <div className={`flex items-center gap-1 ${isPositive ? 'text-green-500' : 'text-red-500'}`}>
            {isPositive ? <ArrowUpRight className="w-4 h-4" /> : <ArrowDownRight className="w-4 h-4" />}
            <span className="font-medium">{isPositive ? '+' : ''}{formatPercent(data.change24h / 100)}</span>
          </div>
        </div>
        <div className="mt-2 pt-2 border-t text-xs text-muted-foreground">
          <div className="flex justify-between">
            <span>24H 量: {formatNumber(data.volume24h)}</span>
            <span>高: {formatNumber(data.high24h)}</span>
          </div>
          <div className="flex justify-between mt-1">
            <span>低: {formatNumber(data.low24h)}</span>
            <span>{formatDateTime(data.timestamp)}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// 投资组合概览
function PortfolioOverview() {
  const { data: portfolio, isLoading } = usePortfolioSummary();

  if (isLoading || !portfolio) {
    return (
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        {[...Array(4)].map((_, i) => (
          <Card key={i} className="animate-pulse">
            <CardContent className="p-4">
              <div className="h-4 bg-muted rounded w-20 mb-2" />
              <div className="h-8 bg-muted rounded w-24" />
            </CardContent>
          </Card>
        ))}
      </div>
    );
  }

  const stats = [
    {
      label: '总资产',
      value: formatNumber(portfolio.totalValue),
      icon: Wallet,
      color: 'text-blue-500',
    },
    {
      label: '总盈亏',
      value: `${portfolio.totalPnl >= 0 ? '+' : ''}${formatNumber(portfolio.totalPnl)}`,
      valueClass: portfolio.totalPnl >= 0 ? 'text-green-500' : 'text-red-500',
      icon: portfolio.totalPnl >= 0 ? TrendingUp : TrendingDown,
      color: portfolio.totalPnl >= 0 ? 'text-green-500' : 'text-red-500',
    },
    {
      label: '可用余额',
      value: formatNumber(portfolio.availableBalance),
      icon: Target,
      color: 'text-purple-500',
    },
    {
      label: '保证金率',
      value: formatPercent(portfolio.marginRatio / 100),
      icon: Activity,
      color: 'text-orange-500',
    },
  ];

  return (
    <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
      {stats.map((stat) => (
        <Card key={stat.label}>
          <CardContent className="p-4">
            <div className="flex items-center justify-between">
              <stat.icon className={`w-5 h-5 ${stat.color}`} />
              <span className="text-xs text-muted-foreground">{stat.label}</span>
            </div>
            <p className={`text-xl font-bold mt-2 ${stat.valueClass || ''}`}>
              {stat.value}
            </p>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

// 盈亏趋势图
function PnLChart() {
  // 模拟盈亏数据
  const data = [
    { time: '00:00', pnl: 0 },
    { time: '04:00', pnl: 120 },
    { time: '08:00', pnl: -50 },
    { time: '12:00', pnl: 280 },
    { time: '16:00', pnl: 450 },
    { time: '20:00', pnl: 380 },
    { time: '23:59', pnl: 520 },
  ];

  return (
    <Card>
      <CardHeader className="pb-2">
        <div className="flex items-center justify-between">
          <CardTitle className="text-sm font-medium">24H 盈亏趋势</CardTitle>
          <Button variant="ghost" size="sm">
            <RefreshCw className="w-4 h-4" />
          </Button>
        </div>
      </CardHeader>
      <CardContent>
        <div className="h-[200px]">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data}>
              <defs>
                <linearGradient id="pnlGradient" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="#10b981" stopOpacity={0.3} />
                  <stop offset="95%" stopColor="#10b981" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
              <XAxis
                dataKey="time"
                tick={{ fontSize: 12 }}
                className="text-muted-foreground"
              />
              <YAxis
                tick={{ fontSize: 12 }}
                className="text-muted-foreground"
                tickFormatter={(v) => `$${v}`}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: 'hsl(var(--card))',
                  border: '1px solid hsl(var(--border))',
                  borderRadius: '6px',
                }}
                formatter={(v: number) => [`$${v}`, '盈亏']}
              />
              <Area
                type="monotone"
                dataKey="pnl"
                stroke="#10b981"
                fillOpacity={1}
                fill="url(#pnlGradient)"
              />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

// 快速操作面板
function QuickActions() {
  const actions = [
    { label: '创建策略', icon: Target, tab: 'strategies' },
    { label: '运行回测', icon: BarChart3, tab: 'backtest' },
    { label: '启动代理', icon: Bot, tab: 'agents' },
    { label: '查看报表', icon: Activity, tab: 'analytics' },
  ];

  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium">快速操作</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-2 gap-2">
          {actions.map((action) => (
            <Button
              key={action.label}
              variant="outline"
              className="justify-start gap-2 h-auto py-3"
            >
              <action.icon className="w-4 h-4" />
              <span className="text-sm">{action.label}</span>
            </Button>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

// 运行中状态概览
function RunningStatusOverview() {
  const { data: strategies = [] } = useStrategies();
  const { data: agents = [] } = useAgents();

  const activeStrategies = strategies.filter((s) => s.status === 'active').length;
  const runningAgents = agents.filter((a) => a.status === 'running').length;
  const totalAgents = agents.length;

  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium">运行状态</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 rounded-full bg-green-500" />
            <span className="text-sm">运行中策略</span>
          </div>
          <Badge variant="secondary">{activeStrategies} / {strategies.length}</Badge>
        </div>
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 rounded-full bg-blue-500" />
            <span className="text-sm">运行中代理</span>
          </div>
          <Badge variant="secondary">{runningAgents} / {totalAgents}</Badge>
        </div>
        <div className="pt-2 border-t">
          <div className="flex items-center gap-2 text-sm text-muted-foreground">
            <Clock className="w-4 h-4" />
            <span>上次更新: {formatDateTime(new Date().toISOString())}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// 主页面组件
export default function FinancialWorkbenchPage() {
  const [activeTab, setActiveTab] = useState('overview');
  const { data: marketData = [], isLoading: marketLoading } = useMarketData();

  return (
    <div className="space-y-6 p-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">金融工作台</h1>
          <p className="text-muted-foreground mt-1">
            量化策略、回测分析、AI 交易代理一站式管理
          </p>
        </div>
        <Button variant="outline" size="sm">
          <RefreshCw className="w-4 h-4 mr-2" />
          刷新数据
        </Button>
      </div>

      {/* 市场数据 */}
      <div>
        <h2 className="text-sm font-medium text-muted-foreground mb-3">市场行情</h2>
        {marketLoading ? (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {[...Array(4)].map((_, i) => (
              <Card key={i} className="animate-pulse">
                <CardContent className="p-4 h-24" />
              </Card>
            ))}
          </div>
        ) : marketData.length > 0 ? (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {marketData.slice(0, 4).map((data) => (
              <MarketDataCard key={data.symbol} data={data} />
            ))}
          </div>
        ) : (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {['BTC-USD', 'ETH-USD', 'SOL-USD', 'APT-USD'].map((symbol) => (
              <Card key={symbol} className="opacity-50">
                <CardContent className="p-4">
                  <p className="text-sm text-muted-foreground">{symbol}</p>
                  <p className="text-lg font-medium">--</p>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>

      {/* 主标签页 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
        <TabsList className="grid w-full grid-cols-5 lg:w-[600px]">
          <TabsTrigger value="overview">概览</TabsTrigger>
          <TabsTrigger value="strategies">量化策略</TabsTrigger>
          <TabsTrigger value="backtest">回测分析</TabsTrigger>
          <TabsTrigger value="agents">AI 代理</TabsTrigger>
          <TabsTrigger value="analytics">数据报表</TabsTrigger>
        </TabsList>

        {/* 概览标签 */}
        <TabsContent value="overview" className="space-y-6">
          {/* 投资组合概览 */}
          <PortfolioOverview />

          {/* 中间区域：图表 + 侧边栏 */}
          <div className="grid lg:grid-cols-3 gap-6">
            <div className="lg:col-span-2">
              <PnLChart />
            </div>
            <div className="space-y-4">
              <QuickActions />
              <RunningStatusOverview />
            </div>
          </div>

          {/* 最近活动 */}
          <Card>
            <CardHeader>
              <CardTitle>最近活动</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="flex items-center justify-between py-2 border-b">
                  <div className="flex items-center gap-3">
                    <div className="p-2 bg-green-100 rounded">
                      <TrendingUp className="w-4 h-4 text-green-600" />
                    </div>
                    <div>
                      <p className="font-medium">策略运行完成</p>
                      <p className="text-sm text-muted-foreground">趋势跟踪策略 #1</p>
                    </div>
                  </div>
                  <span className="text-sm text-muted-foreground">2分钟前</span>
                </div>
                <div className="flex items-center justify-between py-2 border-b">
                  <div className="flex items-center gap-3">
                    <div className="p-2 bg-blue-100 rounded">
                      <Bot className="w-4 h-4 text-blue-600" />
                    </div>
                    <div>
                      <p className="font-medium">代理启动</p>
                      <p className="text-sm text-muted-foreground">AI  scalp 代理</p>
                    </div>
                  </div>
                  <span className="text-sm text-muted-foreground">15分钟前</span>
                </div>
                <div className="flex items-center justify-between py-2">
                  <div className="flex items-center gap-3">
                    <div className="p-2 bg-purple-100 rounded">
                      <BarChart3 className="w-4 h-4 text-purple-600" />
                    </div>
                    <div>
                      <p className="font-medium">回测完成</p>
                      <p className="text-sm text-muted-foreground">网格策略回测 - 收益率 12.5%</p>
                    </div>
                  </div>
                  <span className="text-sm text-muted-foreground">1小时前</span>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* 量化策略标签 */}
        <TabsContent value="strategies">
          <StrategyManager />
        </TabsContent>

        {/* 回测分析标签 */}
        <TabsContent value="backtest">
          <BacktestPanel />
        </TabsContent>

        {/* AI 代理标签 */}
        <TabsContent value="agents">
          <AgentManager />
        </TabsContent>

        {/* 数据报表标签 */}
        <TabsContent value="analytics" className="space-y-6">
          <div className="grid lg:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle>策略表现对比</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-[300px] flex items-center justify-center text-muted-foreground">
                  策略表现图表开发中...
                </div>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle>月度收益统计</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-[300px] flex items-center justify-center text-muted-foreground">
                  月度收益图表开发中...
                </div>
              </CardContent>
            </Card>
          </div>
          <Card>
            <CardHeader>
              <CardTitle>交易历史分析</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="h-[300px] flex items-center justify-center text-muted-foreground">
                交易历史分析开发中...
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
