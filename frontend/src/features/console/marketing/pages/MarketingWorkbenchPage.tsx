import { useState } from 'react';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Megaphone,
  BarChart3,
  Users,
  Target,
  Sparkles,
  Brain,
  Factory,
  Wallet,
} from 'lucide-react';
import { SupplyDemandMatchingPanel } from '../components/SupplyDemandMatching';
import { AdMatchingPanel } from '../components/AdMatchingPanel';

/**
 * 营销工作台主页
 *
 * 核心功能：
 * 1. 供需撮合 - 连接OpenClaw需求感知与AI智能工厂产能
 * 2. 联邦学习 - 隐私保护的需求分析
 * 3. ERC 8004 - AGENT身份验证
 * 4. X402 - 无感支付结算
 * 5. AI助手 - 代码和内容生成
 */
export function MarketingWorkbenchPage() {
  const [activeTab, setActiveTab] = useState('overview');

  return (
    <div className="h-full flex flex-col bg-slate-950"
>
      {/* 页面头部 */}
      <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800 bg-slate-900/50"
>
        <div>
          <h1 className="text-2xl font-bold text-slate-200 flex items-center gap-2"
>
            <Megaphone className="w-6 h-6 text-purple-400" />
            营销工作台
          </h1>
          <p className="text-slate-500 text-sm mt-1"
>
            AI驱动的C2M供需撮合与智能营销平台
          </p>
        </div>
        <div className="flex items-center gap-3"
>
          <Badge variant="outline" className="bg-purple-500/10 text-purple-400 border-purple-500/30"
>
            <Brain className="w-3 h-3 mr-1" />
            AI增强模式
          </Badge>
          <Button variant="outline" size="sm"
>
            <Sparkles className="w-4 h-4 mr-2" />
            智能推荐
          </Button>
        </div>
      </div>

      {/* 主内容区 */}
      <div className="flex-1 overflow-hidden"
>
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col"
>
          <TabsList className="mx-6 mt-4 bg-slate-800/50 w-fit"
>
            <TabsTrigger value="overview" className="data-[state=active]:bg-slate-700"
>
              <BarChart3 className="w-4 h-4 mr-2" />
              概览
            </TabsTrigger>
            <TabsTrigger value="matching" className="data-[state=active]:bg-slate-700"
>
              <Factory className="w-4 h-4 mr-2" />
              供需撮合
              <Badge variant="secondary" className="ml-2 bg-red-500/20 text-red-400 text-xs"
>
                NEW
              </Badge>
            </TabsTrigger>
            <TabsTrigger value="campaigns" className="data-[state=active]:bg-slate-700"
>
              <Target className="w-4 h-4 mr-2" />
              营销活动
            </TabsTrigger>
            <TabsTrigger value="audience" className="data-[state=active]:bg-slate-700"
>
              <Users className="w-4 h-4 mr-2" />
              受众分析
            </TabsTrigger>
          </TabsList>

          <div className="flex-1 overflow-auto p-6"
>
            <TabsContent value="overview" className="mt-0 h-full"
>
              <OverviewTab />
            </TabsContent>

            <TabsContent value="matching" className="mt-0 h-full"
>
              <SupplyDemandMatchingPanel />
            </TabsContent>

            <TabsContent value="campaigns" className="mt-0 h-full overflow-auto"
>
              <AdMatchingPanel />
            </TabsContent>

            <TabsContent value="audience" className="mt-0 h-full"
>
              <AudienceTab />
            </TabsContent>
          </div>
        </Tabs>
      </div>
    </div>
  );
}

// 概览标签
function OverviewTab() {
  const features = [
    {
      icon: Brain,
      title: '联邦学习需求感知',
      description: '从OpenClaw设备网络聚合需求信号，原始数据永不离开设备，仅上传模型梯度',
      status: 'active',
      stats: '125K+ 设备在线',
    },
    {
      icon: Factory,
      title: 'AI智能工厂匹配',
      description: '连接6G+机器人工厂、无人机编队、自动化产线，ERC 8004身份验证',
      status: 'active',
      stats: '156 家认证工厂',
    },
    {
      icon: Wallet,
      title: 'X402无感支付',
      description: '支持预付款托管、里程碑支付、流式支付三种模式，USDC/USDT/AIT结算',
      status: 'active',
      stats: '$2.4M 日交易额',
    },
    {
      icon: Users,
      title: 'AGENT自主谈判',
      description: 'Consumer AGENT与Factory AGENT自主协商价格、交期、质量条款',
      status: 'beta',
      stats: '1,284 今日撮合',
    },
  ];

  return (
    <div className="space-y-6"
>
      <div className="grid grid-cols-2 gap-6"
>
        {features.map((feature) => (
          <Card
            key={feature.title}
            className="bg-slate-900/50 border-slate-700 hover:border-slate-600 transition-colors cursor-pointer group"
          >
            <CardContent className="p-6"
>
              <div className="flex items-start gap-4"
>
                <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-purple-500/20 to-blue-500/20 flex items-center justify-center group-hover:from-purple-500/30 group-hover:to-blue-500/30 transition-all"
>
                  <feature.icon className="w-6 h-6 text-purple-400" />
                </div>
                <div className="flex-1"
>
                  <div className="flex items-center gap-2"
>
                    <h3 className="font-semibold text-slate-200"
>{feature.title}</h3>
                    {feature.status === 'beta' && (
                      <Badge variant="outline" className="text-xs border-yellow-500/30 text-yellow-400"
>
                        BETA
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-slate-500 mt-1"
>{feature.description}</p>
                  <p className="text-sm text-purple-400 mt-3"
>{feature.stats}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* 快速入口 */}
      <Card className="bg-slate-900/50 border-slate-700"
>
        <CardHeader
>
          <CardTitle className="text-slate-200"
>快速入口</CardTitle>
          <CardDescription
>常用功能和操作</CardDescription>
        </CardHeader>
        <CardContent
>
          <div className="grid grid-cols-4 gap-4"
>
            <Button variant="outline" className="h-auto py-4 flex flex-col items-center gap-2"
>
              <Brain className="w-6 h-6" />
              <span className="text-xs"
>查看需求流</span>
            </Button>
            <Button variant="outline" className="h-auto py-4 flex flex-col items-center gap-2"
>
              <Factory className="w-6 h-6" />
              <span className="text-xs"
>工厂管理</span>
            </Button>
            <Button variant="outline" className="h-auto py-4 flex flex-col items-center gap-2"
>
              <Wallet className="w-6 h-6" />
              <span className="text-xs"
>支付设置</span>
            </Button>
            <Button variant="outline" className="h-auto py-4 flex flex-col items-center gap-2"
>
              <Target className="w-6 h-6" />
              <span className="text-xs"
>创建活动</span>
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

// 受众分析标签
function AudienceTab() {
  return (
    <Card className="bg-slate-900/50 border-slate-700 h-full"
>
      <CardHeader
>
        <CardTitle className="text-slate-200"
>受众分析</CardTitle>
        <CardDescription
>基于联邦学习的受众画像分析</CardDescription>
      </CardHeader>
      <CardContent
>
        <div className="text-center py-12 text-slate-500"
>
          <Users className="w-12 h-12 mx-auto mb-4 opacity-50" />
          <p
>受众分析功能开发中...</p>
        </div>
      </CardContent>
    </Card>
  );
}
