import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Progress } from '@/components/ui/progress';
import {
  Megaphone,
  TrendingUp,
  Users,
  DollarSign,
  MousePointer,
  Target,
  Calendar,
  ArrowRight,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { useDashboardStats, useListCampaigns } from '../hooks/useMarketing';
import useMarketingStore from '../store/marketingStore';

export function MarketingDashboard() {
  const { isZh } = useLanguage();
  const stats = useMarketingStore((state) => state.dashboardStats);
  const statsLoading = useMarketingStore((state) => state.statsLoading);
  const campaigns = useMarketingStore((state) => state.campaigns) || [];

  const { data: statsData } = useDashboardStats();
  const { data: campaignsData } = useListCampaigns({ status: 'active', limit: 5 });

  const formatNumber = (num: number) => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
    }).format(amount);
  };

  const StatCard = ({
    title,
    value,
    change,
    icon: Icon,
    color,
  }: {
    title: string;
    value: string;
    change?: string;
    icon: React.ElementType;
    color: string;
  }) => (
    <Card className="bg-slate-900/50 border-white/10 hover:border-purple-500/30 transition-all">
      <CardContent className="p-6">
        <div className="flex items-start justify-between">
          <div className="p-3 rounded-xl bg-gradient-to-br" style={{ background: color }}>
            <Icon className="w-5 h-5 text-white" />
          </div>
          {change && (
            <Badge
              variant="secondary"
              className={change.startsWith('+') ? 'bg-green-500/20 text-green-300' : 'bg-red-500/20 text-red-300'}
            >
              {change}
            </Badge>
          )}
        </div>
        <div className="mt-4">
          <p className="text-sm text-gray-400">{title}</p>
          <p className="text-2xl font-bold text-white mt-1">{value}</p>
        </div>
      </CardContent>
    </Card>
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">
            {isZh ? '营销仪表板' : 'Marketing Dashboard'}
          </h2>
          <p className="text-gray-400 mt-1">
            {isZh ? '实时查看营销数据和活动表现' : 'Real-time marketing data and campaign performance'}
          </p>
        </div>
        <div className="flex gap-2">
          <Select defaultValue="7d">
            <SelectTrigger className="w-32 bg-slate-800/50 border-white/10 text-white">
              <Calendar className="w-4 h-4 mr-2" />
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="24h">24小时</SelectItem>
              <SelectItem value="7d">7天</SelectItem>
              <SelectItem value="30d">30天</SelectItem>
              <SelectItem value="90d">90天</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '总曝光量' : 'Total Impressions'}
          value={statsLoading ? '-' : formatNumber(stats?.total_impressions || 0)}
          change="+12.5%"
          icon={Megaphone}
          color="linear-gradient(135deg, #8b5cf6, #a78bfa)"
        />
        <StatCard
          title={isZh ? '点击量' : 'Clicks'}
          value={statsLoading ? '-' : formatNumber(stats?.total_clicks || 0)}
          change="+8.3%"
          icon={MousePointer}
          color="linear-gradient(135deg, #ec4899, #f472b6)"
        />
        <StatCard
          title={isZh ? '转化率' : 'Conversion Rate'}
          value={`${(stats?.avg_cvr || 0).toFixed(2)}%`}
          change="+2.1%"
          icon={Target}
          color="linear-gradient(135deg, #10b981, #34d399)"
        />
        <StatCard
          title={isZh ? '广告花费' : 'Ad Spend'}
          value={formatCurrency(stats?.total_spent || 0)}
          icon={DollarSign}
          color="linear-gradient(135deg, #f59e0b, #fbbf24)"
        />
      </div>

      {/* Main Content */}
      <Tabs defaultValue="overview" className="space-y-4">
        <TabsList className="bg-slate-800/50 border-white/10">
          <TabsTrigger value="overview" className="data-[state=active]:bg-purple-500">
            {isZh ? '概览' : 'Overview'}
          </TabsTrigger>
          <TabsTrigger value="campaigns" className="data-[state=active]:bg-purple-500">
            {isZh ? '活动' : 'Campaigns'}
          </TabsTrigger>
          <TabsTrigger value="audience" className="data-[state=active]:bg-purple-500">
            {isZh ? '受众' : 'Audience'}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="space-y-4">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Performance Chart */}
            <Card className="bg-slate-900/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white flex items-center gap-2">
                  <TrendingUp className="w-5 h-5 text-purple-400" />
                  {isZh ? '表现趋势' : 'Performance Trends'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-64 flex items-end justify-between gap-2">
                  {[65, 78, 52, 89, 73, 95, 81].map((value, i) => (
                    <motion.div
                      key={i}
                      initial={{ height: 0 }}
                      animate={{ height: `${value}%` }}
                      transition={{ delay: i * 0.1, duration: 0.5 }}
                      className="flex-1 bg-gradient-to-t from-purple-500/50 to-pink-500/50 rounded-t-lg relative group"
                    >
                      <div className="absolute -top-8 left-1/2 -translate-x-1/2 opacity-0 group-hover:opacity-100 transition-opacity">
                        <span className="text-xs text-white bg-slate-800 px-2 py-1 rounded">{value}</span>
                      </div>
                    </motion.div>
                  ))}
                </div>
                <div className="flex justify-between mt-2 text-xs text-gray-500">
                  <span>Mon</span>
                  <span>Tue</span>
                  <span>Wed</span>
                  <span>Thu</span>
                  <span>Fri</span>
                  <span>Sat</span>
                  <span>Sun</span>
                </div>
              </CardContent>
            </Card>

            {/* ROI Analysis */}
            <Card className="bg-slate-900/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white flex items-center gap-2">
                  <DollarSign className="w-5 h-5 text-green-400" />
                  {isZh ? 'ROI 分析' : 'ROI Analysis'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-6">
                <div className="space-y-2">
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-400">{isZh ? '广告支出回报率' : 'ROAS'}</span>
                    <span className="text-white font-medium">{stats?.roas?.toFixed(2) || '0.00'}x</span>
                  </div>
                  <Progress value={Math.min((stats?.roas || 0) * 10, 100)} className="h-2" />
                </div>

                <div className="space-y-2">
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-400">{isZh ? '平均点击成本' : 'Avg CPC'}</span>
                    <span className="text-white font-medium">${((stats?.total_spent || 0) / (stats?.total_clicks || 1)).toFixed(2)}</span>
                  </div>
                  <Progress value={30} className="h-2" />
                </div>

                <div className="space-y-2">
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-400">{isZh ? '平均转化成本' : 'Avg CPA'}</span>
                    <span className="text-white font-medium">${((stats?.total_spent || 0) / (stats?.total_conversions || 1)).toFixed(2)}</span>
                  </div>
                  <Progress value={45} className="h-2" />
                </div>

                <div className="pt-4 border-t border-white/10">
                  <div className="flex justify-between">
                    <span className="text-gray-400">{isZh ? '总收益' : 'Total Revenue'}</span>
                    <span className="text-green-400 font-medium">
                      {formatCurrency(stats?.total_revenue || 0)}
                    </span>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="campaigns">
          <Card className="bg-slate-900/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white">{isZh ? '活跃活动' : 'Active Campaigns'}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {campaigns.slice(0, 5).map((campaign) => (
                  <div
                    key={campaign.id}
                    className="flex items-center justify-between p-4 rounded-lg bg-slate-800/50 hover:bg-slate-800 transition-colors"
                  >
                    <div className="flex items-center gap-4">
                      <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                        <Megaphone className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <p className="text-white font-medium">{campaign.name}</p>
                        <p className="text-sm text-gray-400">{campaign.platform}</p>
                      </div>
                    </div>
                    <div className="flex items-center gap-6">
                      <div className="text-right">
                        <p className="text-white font-medium">{formatCurrency(campaign.budget)}</p>
                        <p className="text-sm text-gray-400">{isZh ? '预算' : 'Budget'}</p>
                      </div>
                      <div className="text-right">
                        <p className="text-white font-medium">{campaign.metrics?.ctr?.toFixed(2)}%</p>
                        <p className="text-sm text-gray-400">{isZh ? 'CTR' : 'CTR'}</p>
                      </div>
                      <Badge
                        variant="secondary"
                        className={
                          campaign.status === 'active'
                            ? 'bg-green-500/20 text-green-300'
                            : 'bg-yellow-500/20 text-yellow-300'
                        }
                      >
                        {campaign.status}
                      </Badge>
                      <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white">
                        <ArrowRight className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="audience">
          <Card className="bg-slate-900/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <Users className="w-5 h-5 text-purple-400" />
                {isZh ? '受众洞察' : 'Audience Insights'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="p-4 rounded-lg bg-slate-800/50">
                  <p className="text-sm text-gray-400">{isZh ? '总触达' : 'Total Reach'}</p>
                  <p className="text-2xl font-bold text-white mt-1">
                    {formatNumber(stats?.total_impressions || 0)}
                  </p>
                </div>
                <div className="p-4 rounded-lg bg-slate-800/50">
                  <p className="text-sm text-gray-400">{isZh ? '独立访客' : 'Unique Visitors'}</p>
                  <p className="text-2xl font-bold text-white mt-1">
                    {formatNumber(Math.floor((stats?.total_impressions || 0) * 0.6))}
                  </p>
                </div>
                <div className="p-4 rounded-lg bg-slate-800/50">
                  <p className="text-sm text-gray-400">{isZh ? '回访率' : 'Return Rate'}</p>
                  <p className="text-2xl font-bold text-white mt-1">42.8%</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
