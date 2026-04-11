import { useState, useEffect } from 'react';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Brain,
  Factory,
  Wallet,
  CheckCircle,
  Activity,
  TrendingUp,
  Shield,
  Zap,
  Users,
  Globe,
  Clock,
  ArrowRight,
  Lock,
  Cpu,
  Server,
} from 'lucide-react';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  AreaChart,
  Area,
} from 'recharts';
import { cn } from '@/lib/utils';

// 类型定义
interface DemandSignal {
  id: string;
  source: string;
  sourceType: 'smart_home' | 'wearable' | 'vehicle' | 'industrial';
  category: string;
  subCategory: string;
  confidence: number;
  urgency: 'low' | 'medium' | 'high';
  timestamp: number;
  status: 'new' | 'matching' | 'negotiating' | 'confirmed' | 'production';
  predictedValue: number;
  consumerDID: string;
}

interface FactoryMatch {
  did: string;
  name: string;
  reputationScore: number;
  reputationTier: 'legendary' | 'epic' | 'rare' | 'common';
  capabilities: string[];
  capacity: {
    current: number;
    total: number;
    unit: string;
  };
  location: string;
  matchScore: number;
  agentVerified: boolean;
  responseTime: number;
}

interface NegotiationOffer {
  factoryDID: string;
  factoryName: string;
  price: number;
  currency: string;
  deliveryDays: number;
  qualityScore: number;
  milestones: {
    percent: number;
    description: string;
  }[];
  score: number;
  meetsRequirements: boolean;
}

interface PaymentStream {
  id: string;
  type: 'escrow' | 'milestone' | 'streaming';
  amount: number;
  status: 'pending' | 'completed' | 'failed';
  from: string;
  to: string;
  timestamp: number;
}

// 模拟数据
const mockDemandSignals: DemandSignal[] = [
  {
    id: 'demand_001',
    source: '北京智能家居网络',
    sourceType: 'smart_home',
    category: 'furniture',
    subCategory: 'sofa',
    confidence: 0.89,
    urgency: 'medium',
    timestamp: Date.now() - 3600000,
    status: 'matching',
    predictedValue: 6500,
    consumerDID: 'did:gaas:0xConsumer123...',
  },
  {
    id: 'demand_002',
    source: '上海车载系统',
    sourceType: 'vehicle',
    category: 'auto_parts',
    subCategory: 'sensor',
    confidence: 0.94,
    urgency: 'high',
    timestamp: Date.now() - 1800000,
    status: 'negotiating',
    predictedValue: 12000,
    consumerDID: 'did:gaas:0xConsumer456...',
  },
  {
    id: 'demand_003',
    source: '深圳穿戴设备',
    sourceType: 'wearable',
    category: 'electronics',
    subCategory: 'charging_dock',
    confidence: 0.78,
    urgency: 'low',
    timestamp: Date.now() - 7200000,
    status: 'new',
    predictedValue: 300,
    consumerDID: 'did:gaas:0xConsumer789...',
  },
];

const mockFactories: FactoryMatch[] = [
  {
    did: 'did:gaas:0xFactory001...',
    name: '智能家具制造工厂A',
    reputationScore: 9200,
    reputationTier: 'legendary',
    capabilities: ['furniture', 'sofa', 'minimalist', 'leather_processing'],
    capacity: { current: 120, total: 500, unit: '件/月' },
    location: '广东佛山',
    matchScore: 96,
    agentVerified: true,
    responseTime: 2.3,
  },
  {
    did: 'did:gaas:0xFactory002...',
    name: '精密零部件工厂B',
    reputationScore: 8500,
    reputationTier: 'epic',
    capabilities: ['auto_parts', 'sensor', 'cnc', 'quality_inspection'],
    capacity: { current: 800, total: 2000, unit: '件/月' },
    location: '江苏苏州',
    matchScore: 91,
    agentVerified: true,
    responseTime: 1.8,
  },
  {
    did: 'did:gaas:0xFactory003...',
    name: '电子产品组装中心C',
    reputationScore: 7800,
    reputationTier: 'rare',
    capabilities: ['electronics', 'charging_dock', 'assembly', 'testing'],
    capacity: { current: 5000, total: 10000, unit: '件/月' },
    location: '浙江杭州',
    matchScore: 85,
    agentVerified: true,
    responseTime: 3.2,
  },
];

const mockNegotiations: NegotiationOffer[] = [
  {
    factoryDID: 'did:gaas:0xFactory001...',
    factoryName: '智能家具制造工厂A',
    price: 6800,
    currency: 'CNY',
    deliveryDays: 25,
    qualityScore: 95,
    milestones: [
      { percent: 30, description: '设计确认' },
      { percent: 40, description: '生产完成' },
      { percent: 30, description: '交付验收' },
    ],
    score: 94,
    meetsRequirements: true,
  },
  {
    factoryDID: 'did:gaas:0xFactory002...',
    factoryName: '精密零部件工厂B',
    price: 11500,
    currency: 'CNY',
    deliveryDays: 20,
    qualityScore: 98,
    milestones: [
      { percent: 50, description: '原型确认' },
      { percent: 50, description: '批量交付' },
    ],
    score: 88,
    meetsRequirements: true,
  },
];

const paymentData = [
  { time: '08:00', escrow: 1200, milestone: 800, streaming: 200 },
  { time: '09:00', escrow: 1500, milestone: 1200, streaming: 350 },
  { time: '10:00', escrow: 1800, milestone: 1500, streaming: 500 },
  { time: '11:00', escrow: 2200, milestone: 1800, streaming: 650 },
  { time: '12:00', escrow: 2500, milestone: 2100, streaming: 800 },
];

export function SupplyDemandMatchingPanel() {
  const [activeTab, setActiveTab] = useState('demands');
  const [federatedStats, setFederatedStats] = useState({
    activeDevices: 125847,
    privacyPreserved: true,
    globalModelVersion: 'v2.4.1',
    lastUpdate: Date.now() - 300000,
  });
  const [selectedDemand, setSelectedDemand] = useState<DemandSignal | null>(null);
  const [matchingProgress, setMatchingProgress] = useState(65);

  // 自动更新匹配进度
  useEffect(() => {
    const interval = setInterval(() => {
      setMatchingProgress((prev) => {
        if (prev >= 100) return 0;
        return prev + Math.random() * 10;
      });
    }, 3000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="space-y-6 p-6">
      {/* 标题区 */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-slate-200 flex items-center gap-2">
            <Brain className="w-6 h-6 text-purple-400" />
            AI供需撮合中心
          </h2>
          <p className="text-slate-500 mt-1">
            联邦学习驱动的C2M（Customer-to-Manufacturer）智能匹配平台
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Badge variant="outline" className="bg-green-500/10 text-green-400 border-green-500/30">
            <div className="w-2 h-2 rounded-full bg-green-400 mr-2 animate-pulse" />
            系统正常
          </Badge>
          <Button variant="outline" size="sm">
            <Globe className="w-4 h-4 mr-2" />
            全球视图
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-4 gap-4">
        <StatCard
          icon={Brain}
          label="联邦设备"
          value={federatedStats.activeDevices.toLocaleString()}
          subtext="原始数据永不离开设备"
          gradient="from-purple-900/50 to-blue-900/50"
          borderColor="border-purple-500/30"
          iconColor="text-purple-400"
        />
        <StatCard
          icon={Factory}
          label="认证工厂"
          value="156"
          subtext="ERC 8004身份验证通过"
          gradient="from-green-900/50 to-emerald-900/50"
          borderColor="border-green-500/30"
          iconColor="text-green-400"
        />
        <StatCard
          icon={Zap}
          label="今日撮合"
          value="1,284"
          subtext="担保交易，确认后释放"
          gradient="from-blue-900/50 to-cyan-900/50"
          borderColor="border-blue-500/30"
          iconColor="text-blue-400"
        />
        <StatCard
          icon={Wallet}
          label="交易总额"
          value="$2.4M"
          subtext="USDC/USDT/AIT"
          gradient="from-amber-900/50 to-orange-900/50"
          borderColor="border-amber-500/30"
          iconColor="text-amber-400"
        />
      </div>

      {/* 主内容区 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
        <TabsList className="bg-slate-800/50 p-1">
          <TabsTrigger value="demands" className="data-[state=active]:bg-slate-700">
            <Activity className="w-4 h-4 mr-2" />
            实时需求流
            <Badge variant="secondary" className="ml-2 bg-red-500/20 text-red-400 text-xs">
              Live
            </Badge>
          </TabsTrigger>
          <TabsTrigger value="matching" className="data-[state=active]:bg-slate-700">
            <Brain className="w-4 h-4 mr-2" />
            智能匹配
          </TabsTrigger>
          <TabsTrigger value="factories" className="data-[state=active]:bg-slate-700">
            <Factory className="w-4 h-4 mr-2" />
            工厂网络
          </TabsTrigger>
          <TabsTrigger value="payments" className="data-[state=active]:bg-slate-700">
            <Wallet className="w-4 h-4 mr-2" />
            担保支付
            <Badge variant="secondary" className="ml-2 bg-green-500/20 text-green-400 text-xs">
              安全
            </Badge>
          </TabsTrigger>
        </TabsList>

        {/* 实时需求流 */}
        <TabsContent value="demands" className="space-y-4">
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <div className="flex items-center justify-between">
                <div>
                  <CardTitle className="flex items-center text-slate-200">
                    <Shield className="w-5 h-5 mr-2 text-green-400" />
                    联邦学习需求感知
                  </CardTitle>
                  <CardDescription className="mt-1">
                    从 {federatedStats.activeDevices.toLocaleString()} 台设备聚合的需求信号
                  </CardDescription>
                </div>
                <Badge className="bg-green-500/20 text-green-400 border-green-500/30">
                  <Lock className="w-3 h-3 mr-1" />
                  隐私保护已启用
                </Badge>
              </div>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {mockDemandSignals.map((signal) => (
                  <DemandSignalCard
                    key={signal.id}
                    signal={signal}
                    onClick={() => setSelectedDemand(signal)}
                    isSelected={selectedDemand?.id === signal.id}
                  />
                ))}
              </div>
            </CardContent>
          </Card>

          {/* 联邦学习架构说明 */}
          <Card className="bg-gradient-to-r from-purple-900/20 to-blue-900/20 border-purple-500/20">
            <CardContent className="p-6">
              <div className="flex items-start gap-4">
                <div className="w-12 h-12 rounded-xl bg-purple-500/20 flex items-center justify-center flex-shrink-0">
                  <Cpu className="w-6 h-6 text-purple-400" />
                </div>
                <div className="flex-1">
                  <h4 className="font-semibold text-slate-200 mb-2">联邦学习工作原理</h4>
                  <div className="grid grid-cols-3 gap-4 text-sm">
                    <div className="space-y-2">
                      <div className="flex items-center gap-2 text-slate-300">
                        <div className="w-6 h-6 rounded-full bg-blue-500/20 flex items-center justify-center text-xs text-blue-400">1</div>
                        本地训练
                      </div>
                      <p className="text-slate-500 text-xs pl-8">
                        每台设备本地训练个性化模型，原始数据永不离开设备
                      </p>
                    </div>
                    <div className="space-y-2">
                      <div className="flex items-center gap-2 text-slate-300">
                        <div className="w-6 h-6 rounded-full bg-blue-500/20 flex items-center justify-center text-xs text-blue-400">2</div>
                        梯度聚合
                      </div>
                      <p className="text-slate-500 text-xs pl-8">
                        仅上传模型梯度到云端，使用FedAvg算法聚合
                      </p>
                    </div>
                    <div className="space-y-2">
                      <div className="flex items-center gap-2 text-slate-300">
                        <div className="w-6 h-6 rounded-full bg-blue-500/20 flex items-center justify-center text-xs text-blue-400">3</div>
                        全局模型
                      </div>
                      <p className="text-slate-500 text-xs pl-8">
                        生成全局需求预测模型，分发回各设备
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* 智能匹配 */}
        <TabsContent value="matching" className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            {/* 匹配进度 */}
            <Card className="bg-slate-900/50 border-slate-700">
              <CardHeader>
                <CardTitle className="text-slate-200">AGENT自主谈判进度</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-6">
                  {[
                    { stage: '需求解析', status: 'completed', icon: Brain, desc: '联邦学习模型分析完成' },
                    { stage: '身份验证', status: 'completed', icon: Shield, desc: 'ERC 8004验证通过' },
                    { stage: '产能匹配', status: 'in_progress', icon: Factory, desc: '匹配3家合格工厂' },
                    { stage: 'AGENT谈判', status: 'pending', icon: Users, desc: '等待双方AGENT协商' },
                    { stage: '担保支付', status: 'pending', icon: Wallet, desc: '资金质押，确认收货后释放' },
                  ].map((step, index) => (
                    <div key={step.stage} className="flex items-start gap-4">
                      <div
                        className={cn(
                          'w-10 h-10 rounded-full flex items-center justify-center flex-shrink-0',
                          step.status === 'completed' && 'bg-green-500/30',
                          step.status === 'in_progress' && 'bg-blue-500/30 animate-pulse',
                          step.status === 'pending' && 'bg-slate-700/30'
                        )}
                      >
                        <step.icon
                          className={cn(
                            'w-5 h-5',
                            step.status === 'completed' && 'text-green-400',
                            step.status === 'in_progress' && 'text-blue-400',
                            step.status === 'pending' && 'text-slate-500'
                          )}
                        />
                      </div>
                      <div className="flex-1">
                        <div className="flex items-center justify-between">
                          <p className={cn(
                            'font-medium',
                            step.status === 'pending' ? 'text-slate-500' : 'text-slate-200'
                          )}>
                            {step.stage}
                          </p>
                          {step.status === 'completed' && (
                            <CheckCircle className="w-4 h-4 text-green-400" />
                          )}
                        </div>
                        <p className="text-sm text-slate-500">{step.desc}</p>
                        {step.status === 'in_progress' && (
                          <Progress value={matchingProgress} className="mt-2 h-1" />
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>

            {/* 谈判结果 */}
            <Card className="bg-slate-900/50 border-slate-700">
              <CardHeader>
                <CardTitle className="text-slate-200">AGENT谈判结果</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  {mockNegotiations.map((offer, index) => (
                    <div
                      key={offer.factoryDID}
                      className={cn(
                        'p-4 rounded-lg border',
                        index === 0
                          ? 'bg-gradient-to-r from-amber-500/10 to-yellow-500/10 border-amber-500/30'
                          : 'bg-slate-800/50 border-slate-700'
                      )}
                    >
                      <div className="flex items-start justify-between">
                        <div>
                          <div className="flex items-center gap-2">
                            <p className="font-semibold text-slate-200">{offer.factoryName}</p>
                            {index === 0 && (
                              <Badge className="bg-amber-500/20 text-amber-400">最优报价</Badge>
                            )}
                          </div>
                          <p className="text-sm text-slate-500 mt-1">
                            交付周期: {offer.deliveryDays}天 • 质量评分: {offer.qualityScore}
                          </p>
                        </div>
                        <div className="text-right">
                          <p className="text-xl font-bold text-slate-200">
                            ¥{offer.price.toLocaleString()}
                          </p>
                          <p className="text-sm text-green-400">匹配度 {offer.score}%</p>
                        </div>
                      </div>
                      <div className="mt-3 flex items-center gap-2">
                        {offer.milestones.map((m, i) => (
                          <div key={i} className="flex items-center">
                            <Badge variant="outline" className="text-xs">
                              {m.percent}% {m.description}
                            </Badge>
                            {i < offer.milestones.length - 1 && (
                              <ArrowRight className="w-3 h-3 text-slate-600 mx-1" />
                            )}
                          </div>
                        ))}
                      </div>
                    </div>
                  ))}
                </div>
                <Button className="w-full mt-4" disabled={matchingProgress < 100}>
                  确认选择最优报价
                </Button>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        {/* 工厂网络 */}
        <TabsContent value="factories">
          <div className="grid grid-cols-2 gap-4">
            {mockFactories.map((factory) => (
              <FactoryCard key={factory.did} factory={factory} />
            ))}
          </div>
        </TabsContent>

        {/* 担保支付 */}
        <TabsContent value="payments" className="space-y-4">
          {/* 资金状态总览 */}
          <div className="grid grid-cols-3 gap-4">
            <Card className="bg-gradient-to-br from-green-900/30 to-emerald-900/30 border-green-500/30">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-green-400">可提取余额</p>
                    <p className="text-2xl font-bold text-white">$45,200</p>
                  </div>
                  <div className="w-10 h-10 rounded-full bg-green-500/20 flex items-center justify-center">
                    <CheckCircle className="w-5 h-5 text-green-400" />
                  </div>
                </div>
                <p className="text-xs text-slate-500 mt-2">已完成订单，随时可提现</p>
              </CardContent>
            </Card>

            <Card className="bg-gradient-to-br from-yellow-900/30 to-amber-900/30 border-yellow-500/30">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-yellow-400">质押中</p>
                    <p className="text-2xl font-bold text-white">$128,500</p>
                  </div>
                  <div className="w-10 h-10 rounded-full bg-yellow-500/20 flex items-center justify-center">
                    <Lock className="w-5 h-5 text-yellow-400" />
                  </div>
                </div>
                <p className="text-xs text-slate-500 mt-2">确认收货后可提取</p>
              </CardContent>
            </Card>

            <Card className="bg-gradient-to-br from-blue-900/30 to-cyan-900/30 border-blue-500/30">
              <CardContent className="p-4">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-blue-400">待释放</p>
                    <p className="text-2xl font-bold text-white">$23,800</p>
                  </div>
                  <div className="w-10 h-10 rounded-full bg-blue-500/20 flex items-center justify-center">
                    <Clock className="w-5 h-5 text-blue-400" />
                  </div>
                </div>
                <p className="text-xs text-slate-500 mt-2">已确认收货，链上确认中</p>
              </CardContent>
            </Card>
          </div>

          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle className="text-slate-200 flex items-center">
                  <Shield className="w-5 h-5 mr-2 text-green-400" />
                  担保交易资金流
                </CardTitle>
                <div className="flex items-center gap-2">
                  <Badge className="bg-green-500/20 text-green-400">
                    <Lock className="w-3 h-3 mr-1" />
                    资金托管中
                  </Badge>
                  <Badge className="bg-amber-500/20 text-amber-400">实时</Badge>
                </div>
              </div>
              <CardDescription className="text-slate-500">
                用户确认收货后资金才释放，全程保障交易安全
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={paymentData}>
                    <defs>
                      <linearGradient id="colorEscrow" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#f59e0b" stopOpacity={0.3} />
                        <stop offset="95%" stopColor="#f59e0b" stopOpacity={0} />
                      </linearGradient>
                      <linearGradient id="colorMilestone" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3} />
                        <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                      </linearGradient>
                      <linearGradient id="colorStreaming" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#a855f7" stopOpacity={0.3} />
                        <stop offset="95%" stopColor="#a855f7" stopOpacity={0} />
                      </linearGradient>
                    </defs>
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                    <XAxis dataKey="time" stroke="#64748b" />
                    <YAxis stroke="#64748b" />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: '#1e293b',
                        border: '1px solid #334155',
                        borderRadius: '8px',
                      }}
                    />
                    <Area
                      type="monotone"
                      dataKey="escrow"
                      name="预付款托管"
                      stroke="#f59e0b"
                      fillOpacity={1}
                      fill="url(#colorEscrow)"
                    />
                    <Area
                      type="monotone"
                      dataKey="milestone"
                      name="里程碑支付"
                      stroke="#3b82f6"
                      fillOpacity={1}
                      fill="url(#colorMilestone)"
                    />
                    <Area
                      type="monotone"
                      dataKey="streaming"
                      name="流式支付"
                      stroke="#a855f7"
                      fillOpacity={1}
                      fill="url(#colorStreaming)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              </div>

              <div className="mt-6 grid grid-cols-3 gap-4">
                <PaymentStatCard
                  title="预付款托管"
                  amount="$45.2K"
                  count={128}
                  color="amber"
                />
                <PaymentStatCard
                  title="里程碑支付"
                  amount="$28.6K"
                  count={64}
                  color="blue"
                />
                <PaymentStatCard
                  title="流式支付"
                  amount="$12.3K"
                  count={32}
                  color="purple"
                />
              </div>
            </CardContent>
          </Card>

          {/* 最近交易记录 */}
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <CardTitle className="text-slate-200">最近交易记录</CardTitle>
              <CardDescription className="text-slate-500">
                仅显示用户确认收货或申诉期结束后的交易
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow className="border-slate-700">
                    <TableHead className="text-slate-400">时间</TableHead>
                    <TableHead className="text-slate-400">订单号</TableHead>
                    <TableHead className="text-slate-400">工厂</TableHead>
                    <TableHead className="text-slate-400 text-right">金额</TableHead>
                    <TableHead className="text-slate-400">资金状态</TableHead>
                    <TableHead className="text-slate-400">交易状态</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {[
                    { time: '10:23:45', orderId: 'ORD-2024001', factory: '智能家具工厂A', amount: 6800, fundStatus: 'released', status: 'completed', rating: 5 },
                    { time: '10:18:12', orderId: 'ORD-2024002', factory: '精密零部件工厂B', amount: 11500, fundStatus: 'staked', status: 'delivered', rating: null },
                    { time: '10:05:33', orderId: 'ORD-2024003', factory: '电子产品中心C', amount: 3200, fundStatus: 'released', status: 'completed', rating: 4 },
                    { time: '09:52:18', orderId: 'ORD-2024004', factory: '自动化工厂D', amount: 8500, fundStatus: 'releasing', status: 'pending_confirm', rating: null },
                  ].map((tx, i) => (
                    <TableRow key={i} className="border-slate-700">
                      <TableCell className="text-slate-300">{tx.time}</TableCell>
                      <TableCell className="text-slate-300 font-mono text-xs">{tx.orderId}</TableCell>
                      <TableCell className="text-slate-300">{tx.factory}</TableCell>
                      <TableCell className="text-right text-slate-300">
                        ${tx.amount.toLocaleString()}
                      </TableCell>
                      <TableCell>
                        {tx.fundStatus === 'released' && (
                          <Badge className="bg-green-500/20 text-green-400">
                            <CheckCircle className="w-3 h-3 mr-1" />
                            已释放
                          </Badge>
                        )}
                        {tx.fundStatus === 'releasing' && (
                          <Badge className="bg-blue-500/20 text-blue-400">
                            <Clock className="w-3 h-3 mr-1 animate-spin" />
                            释放中
                          </Badge>
                        )}
                        {tx.fundStatus === 'staked' && (
                          <Badge className="bg-yellow-500/20 text-yellow-400">
                            <Lock className="w-3 h-3 mr-1" />
                            质押中
                          </Badge>
                        )}
                      </TableCell>
                      <TableCell>
                        {tx.status === 'completed' && (
                          <div className="flex items-center gap-2">
                            <Badge className="bg-green-500/20 text-green-400">已完成</Badge>
                            {tx.rating && (
                              <span className="text-yellow-400 text-xs">{'★'.repeat(tx.rating)}</span>
                            )}
                          </div>
                        )}
                        {tx.status === 'delivered' && (
                          <Badge className="bg-blue-500/20 text-blue-400">待确认</Badge>
                        )}
                        {tx.status === 'pending_confirm' && (
                          <Badge className="bg-amber-500/20 text-amber-400">确认中</Badge>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

// 统计卡片组件
function StatCard({
  icon: Icon,
  label,
  value,
  subtext,
  gradient,
  borderColor,
  iconColor,
}: {
  icon: typeof Brain;
  label: string;
  value: string;
  subtext: string;
  gradient: string;
  borderColor: string;
  iconColor: string;
}) {
  return (
    <Card className={cn('bg-gradient-to-br border', gradient, borderColor)}>
      <CardContent className="p-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-slate-400">{label}</p>
            <p className="text-2xl font-bold text-white">{value}</p>
          </div>
          <Icon className={cn('w-8 h-8', iconColor)} />
        </div>
        <p className="text-xs text-slate-500 mt-2">{subtext}</p>
      </CardContent>
    </Card>
  );
}

// 需求信号卡片
function DemandSignalCard({
  signal,
  onClick,
  isSelected,
}: {
  signal: DemandSignal;
  onClick: () => void;
  isSelected: boolean;
}) {
  const statusConfig = {
    new: { label: '新需求', color: 'bg-blue-500/20 text-blue-400' },
    matching: { label: '匹配中', color: 'bg-yellow-500/20 text-yellow-400' },
    negotiating: { label: '谈判中', color: 'bg-purple-500/20 text-purple-400' },
    confirmed: { label: '已确认', color: 'bg-green-500/20 text-green-400' },
    production: { label: '生产中', color: 'bg-cyan-500/20 text-cyan-400' },
  };

  const urgencyColors = {
    low: 'text-slate-400',
    medium: 'text-yellow-400',
    high: 'text-red-400',
  };

  const sourceTypeIcons = {
    smart_home: Server,
    wearable: Activity,
    vehicle: Globe,
    industrial: Cpu,
  };

  const SourceIcon = sourceTypeIcons[signal.sourceType];

  return (
    <div
      onClick={onClick}
      className={cn(
        'flex items-center justify-between p-4 rounded-lg border cursor-pointer transition-all',
        isSelected
          ? 'bg-slate-700/50 border-purple-500/50'
          : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
      )}
    >
      <div className="flex items-center gap-4">
        <div className="w-10 h-10 rounded-full bg-gradient-to-br from-purple-500/30 to-blue-500/30 flex items-center justify-center">
          <SourceIcon className="w-5 h-5 text-purple-400" />
        </div>
        <div>
          <div className="flex items-center gap-2">
            <p className="font-medium text-slate-200">
              {signal.category} / {signal.subCategory}
            </p>
            <span className={cn('text-xs', urgencyColors[signal.urgency])}>
              {signal.urgency === 'high' && '!! '}
              紧急度: {signal.urgency}
            </span>
          </div>
          <p className="text-sm text-slate-500">
            来源: {signal.source} • 置信度: {(signal.confidence * 100).toFixed(1)}%
          </p>
          <p className="text-xs text-slate-600 mt-1">
            DID: {signal.consumerDID.slice(0, 20)}...
          </p>
        </div>
      </div>
      <div className="flex items-center gap-3">
        <div className="text-right mr-4">
          <p className="text-sm text-slate-400">预测价值</p>
          <p className="text-lg font-semibold text-slate-200">
            ¥{signal.predictedValue.toLocaleString()}
          </p>
        </div>
        <Badge className={statusConfig[signal.status].color}>
          {statusConfig[signal.status].label}
        </Badge>
        <Button size="sm" variant="outline">
          处理
        </Button>
      </div>
    </div>
  );
}

// 工厂卡片
function FactoryCard({ factory }: { factory: FactoryMatch }) {
  const tierConfig = {
    legendary: { gradient: 'from-yellow-500/30 to-amber-500/30', border: 'border-yellow-500/50', badge: '传说' },
    epic: { gradient: 'from-purple-500/30 to-pink-500/30', border: 'border-purple-500/50', badge: '史诗' },
    rare: { gradient: 'from-blue-500/30 to-cyan-500/30', border: 'border-blue-500/50', badge: '稀有' },
    common: { gradient: 'from-slate-500/30 to-gray-500/30', border: 'border-slate-500/50', badge: '普通' },
  };

  const config = tierConfig[factory.reputationTier];

  return (
    <Card className={cn('bg-gradient-to-br border', config.gradient, config.border)}>
      <CardContent className="p-4">
        <div className="flex items-start justify-between">
          <div>
            <div className="flex items-center gap-2">
              <h4 className="font-semibold text-slate-200">{factory.name}</h4>
              <Badge className="bg-slate-800/80 text-slate-300 text-xs">{config.badge}</Badge>
            </div>
            <p className="text-sm text-slate-400 flex items-center gap-1 mt-1">
              <Globe className="w-3 h-3" />
              {factory.location}
            </p>
          </div>
          <div className="text-right">
            <p className="text-2xl font-bold text-slate-200">
              {(factory.reputationScore / 100).toFixed(0)}
            </p>
            <p className="text-xs text-slate-500">信誉分</p>
          </div>
        </div>

        <div className="mt-3 flex flex-wrap gap-2">
          {factory.capabilities.slice(0, 4).map((cap) => (
            <Badge key={cap} variant="outline" className="text-xs bg-slate-800/50">
              {cap}
            </Badge>
          ))}
        </div>

        <div className="mt-4 space-y-2">
          <div className="flex items-center justify-between text-sm">
            <span className="text-slate-400">产能利用率</span>
            <span className="text-slate-200">
              {((factory.capacity.current / factory.capacity.total) * 100).toFixed(0)}%
            </span>
          </div>
          <Progress
            value={(factory.capacity.current / factory.capacity.total) * 100}
            className="h-1.5"
          />
          <p className="text-xs text-slate-500">
            {factory.capacity.current} / {factory.capacity.total} {factory.capacity.unit}
          </p>
        </div>

        <div className="mt-4 pt-3 border-t border-slate-700/50 flex items-center justify-between">
          <div className="flex items-center gap-2 text-xs text-slate-500">
            <CheckCircle className="w-3 h-3 text-green-400" />
            ERC 8004验证
            <Clock className="w-3 h-3 ml-2" />
            响应{factory.responseTime}s
          </div>
          <div className="flex items-center gap-1">
            <TrendingUp className="w-4 h-4 text-green-400" />
            <span className="text-green-400 font-medium">{factory.matchScore}%</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// 支付统计卡片
function PaymentStatCard({
  title,
  amount,
  count,
  color,
}: {
  title: string;
  amount: string;
  count: number;
  color: 'amber' | 'blue' | 'purple';
}) {
  const colorClasses = {
    amber: 'from-amber-500/20 to-yellow-500/20 border-amber-500/30',
    blue: 'from-blue-500/20 to-cyan-500/20 border-blue-500/30',
    purple: 'from-purple-500/20 to-pink-500/20 border-purple-500/30',
  };

  return (
    <Card className={cn('bg-gradient-to-br border', colorClasses[color])}>
      <CardContent className="p-4 text-center">
        <p className="text-2xl font-bold text-slate-200">{amount}</p>
        <p className="text-xs text-slate-500 mt-1">{title}</p>
        <p className="text-sm text-slate-400 mt-2">{count}笔交易</p>
      </CardContent>
    </Card>
  );
}
