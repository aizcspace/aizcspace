import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Coins,
  Zap,
  Users,
  TrendingUp,
  Activity,
  Award,
  Star,
  Shield,
  Lock,
  Gift,
  Crown,
  CheckCircle,
  PieChart,
  Pickaxe,
  Wallet,
  Eye,
  EyeOff,
  Code,
  BarChart3,
  ArrowUpRight,
  ChevronRight,
  Sparkles
} from 'lucide-react';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { Progress } from '../../../components/ui/progress';
import { useLanguage } from '../../../context/LanguageContext';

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

// KpiCard Component
const KpiCard = ({ kpi, isZh, index }: { kpi: any; isZh: boolean; index: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
  >
    <GlassCard className="p-6">
      <div className={`absolute top-0 right-0 w-40 h-40 bg-gradient-to-br ${kpi.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />

      <div className="flex items-start justify-between">
        <div>
          <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-4`}>
            {kpi.icon}
          </div>
          <p className="text-gray-400 text-sm mb-1">{isZh ? kpi.zh : kpi.en}</p>
          <div className="flex items-baseline gap-3">
            <span className="text-3xl font-bold text-white">{kpi.value}</span>
            {kpi.delta && (
              <span className="text-xs text-emerald-400 flex items-center">
                <TrendingUp className="w-3 h-3 mr-1" />
                {kpi.delta}
              </span>
            )}
          </div>
        </div>

        {/* Mini Chart */}
        <div className="flex items-end gap-1 h-12 w-24">
          {[40, 65, 45, 80, 55, 90, 70].map((h, i) => (
            <motion.div
              key={i}
              initial={{ height: 0 }}
              animate={{ height: `${h}%` }}
              transition={{ duration: 0.5, delay: 0.3 + i * 0.05 }}
              className={`flex-1 rounded-t bg-gradient-to-t ${kpi.accent} opacity-60 group-hover:opacity-100 transition-opacity`}
            />
          ))}
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

// Status Badge Component
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

// Earnings Chart Component
const EarningsChart: React.FC = () => {
  const earningsData = [
    { day: 1, amount: 1200 }, { day: 2, amount: 1350 }, { day: 3, amount: 1100 },
    { day: 4, amount: 1450 }, { day: 5, amount: 1600 }, { day: 6, amount: 1400 },
    { day: 7, amount: 1800 }, { day: 8, amount: 1750 }, { day: 9, amount: 1900 },
    { day: 10, amount: 2100 }, { day: 11, amount: 1950 }, { day: 12, amount: 2200 },
    { day: 13, amount: 2050 }, { day: 14, amount: 2400 }, { day: 15, amount: 2300 },
    { day: 16, amount: 2500 }, { day: 17, amount: 2350 }, { day: 18, amount: 2600 },
    { day: 19, amount: 2450 }, { day: 20, amount: 2700 }, { day: 21, amount: 2550 },
    { day: 22, amount: 2800 }, { day: 23, amount: 2650 }, { day: 24, amount: 2900 },
    { day: 25, amount: 2750 }, { day: 26, amount: 3000 }, { day: 27, amount: 2850 },
    { day: 28, amount: 3100 }, { day: 29, amount: 2950 }, { day: 30, amount: 3200 }
  ];

  const maxAmount = Math.max(...earningsData.map(d => d.amount));
  const minAmount = Math.min(...earningsData.map(d => d.amount));
  const range = maxAmount - minAmount;
  const width = 400;
  const height = 200;
  const padding = 20;
  const chartWidth = width - padding * 2;
  const chartHeight = height - padding * 2;

  const points = earningsData.map((point, index) => {
    const x = padding + (index / (earningsData.length - 1)) * chartWidth;
    const y = padding + ((maxAmount - point.amount) / range) * chartHeight;
    return `${x},${y}`;
  });

  const pathData = `M ${points.join(' L ')}`;
  const areaPath = `${pathData} L ${padding + chartWidth},${padding + chartHeight} L ${padding},${padding + chartHeight} Z`;

  return (
    <div className="w-full h-full">
      <svg width="100%" height="100%" viewBox="0 0 400 200" className="overflow-visible">
        <defs>
          <linearGradient id="earningsGradient" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stopColor="#3B82F6" stopOpacity="0.5" />
            <stop offset="100%" stopColor="#8B5CF6" stopOpacity="0.1" />
          </linearGradient>
        </defs>

        {/* Grid Lines */}
        <g stroke="#334155" strokeWidth="0.5" opacity="0.3">
          {[0, 1, 2, 3, 4].map(i => (
            <line key={i} x1={padding} y1={padding + i * chartHeight / 4} x2={padding + chartWidth} y2={padding + i * chartHeight / 4} />
          ))}
        </g>

        {/* Gradient Area */}
        <path d={areaPath} fill="url(#earningsGradient)" />

        {/* Line */}
        <path d={pathData} stroke="#3B82F6" strokeWidth="2" fill="none" />

        {/* Data Points */}
        {points.map((point, index) => (
          <circle key={index} cx={point.split(',')[0]} cy={point.split(',')[1]} r="3" fill="#3B82F6" />
        ))}
      </svg>
    </div>
  );
};

export function ConsoleTokenEconomyPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['consoletokeneconomys'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/consoletokeneconomys');
      return response.data;
    }
  });

  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('overview');
  const [showDetails, setShowDetails] = useState(false);

  // Token economy data
  const tokenEconomyData = {
    totalSupply: 1000000000,
    circulatingSupply: 750000000,
    marketCap: 187500000,
    currentPrice: 0.25,
    priceChange24h: 12.5,
    volume24h: 25000000,
    holders: 125000,
    stakingRate: 45.2,
    burnRate: 2.1
  };

  // KPI data
  const kpis = [
    {
      icon: <Coins className="h-6 w-6 text-white" />,
      zh: '当前价格',
      en: 'Current Price',
      value: `$${tokenEconomyData.currentPrice}`,
      delta: `+${tokenEconomyData.priceChange24h}%`,
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      icon: <BarChart3 className="h-6 w-6 text-white" />,
      zh: '市值',
      en: 'Market Cap',
      value: `$${(tokenEconomyData.marketCap / 1000000).toFixed(1)}M`,
      delta: `${(tokenEconomyData.circulatingSupply / 1000000).toFixed(0)}M ${isZh ? '流通' : 'Circulating'}`,
      accent: 'from-green-500 to-emerald-500'
    },
    {
      icon: <Activity className="h-6 w-6 text-white" />,
      zh: '24h交易量',
      en: '24h Volume',
      value: `$${(tokenEconomyData.volume24h / 1000000).toFixed(1)}M`,
      delta: `${tokenEconomyData.holders.toLocaleString()} ${isZh ? '持有者' : 'Holders'}`,
      accent: 'from-orange-500 to-red-500'
    },
    {
      icon: <Lock className="h-6 w-6 text-white" />,
      zh: '质押率',
      en: 'Staking Rate',
      value: `${tokenEconomyData.stakingRate}%`,
      delta: `${isZh ? '销毁率' : 'Burn Rate'} ${tokenEconomyData.burnRate}%`,
      accent: 'from-purple-500 to-pink-500'
    }
  ];

  // Mining mechanisms data
  const miningMechanisms = [
    {
      id: 'development',
      title: '开发贡献奖励',
      titleEn: 'Development Contribution Rewards',
      description: '参与项目开发获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for participating in project development',
      percentage: 25,
      color: 'from-blue-500 to-cyan-500',
      icon: Code,
      currentReward: 1250.50,
      totalReward: 5000.00,
      status: 'active',
      requirements: [
        '完成项目里程碑',
        '代码质量评分 > 80',
        '按时交付任务'
      ],
      requirementsEn: [
        'Complete project milestones',
        'Code quality score > 80',
        'Deliver tasks on time'
      ]
    },
    {
      id: 'collaboration',
      title: '服务贡献奖励',
      titleEn: 'Service Contribution Rewards',
      description: '发布工作流、API和MCP服务获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for publishing workflows, APIs and MCP services',
      percentage: 18,
      color: 'from-green-500 to-emerald-500',
      icon: Users,
      currentReward: 800.25,
      totalReward: 2000.00,
      status: 'active',
      requirements: [
        '发布工作流模板',
        '发布API服务',
        '发布MCP服务'
      ],
      requirementsEn: [
        'Publish workflow templates',
        'Publish API services',
        'Publish MCP services'
      ]
    },
    {
      id: 'promotion',
      title: '推广奖励',
      titleEn: 'Promotion Rewards',
      description: '推广平台和项目获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for promoting platform and projects',
      percentage: 10,
      color: 'from-pink-500 to-rose-500',
      icon: Star,
      currentReward: 650.00,
      totalReward: 1500.00,
      status: 'active',
      requirements: [
        '分享项目到社交媒体',
        '邀请新用户注册',
        '参与社区推广活动'
      ],
      requirementsEn: [
        'Share projects on social media',
        'Invite new users to register',
        'Participate in community promotion'
      ]
    },
    {
      id: 'talent-hiring',
      title: '人才雇佣奖励',
      titleEn: 'Talent Hiring Rewards',
      description: '通过平台雇佣人才获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for hiring talent through the platform',
      percentage: 8,
      color: 'from-cyan-500 to-teal-500',
      icon: Users,
      currentReward: 420.00,
      totalReward: 1000.00,
      status: 'active',
      requirements: [
        '通过平台成功雇佣人才',
        '完成雇佣流程',
        '提供雇佣反馈'
      ],
      requirementsEn: [
        'Successfully hire talent through platform',
        'Complete hiring process',
        'Provide hiring feedback'
      ]
    },
    {
      id: 'talent-publishing',
      title: '人才发布奖励',
      titleEn: 'Talent Publishing Rewards',
      description: '在平台发布人才信息获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for publishing talent information on platform',
      percentage: 6,
      color: 'from-violet-500 to-purple-500',
      icon: Award,
      currentReward: 280.00,
      totalReward: 800.00,
      status: 'active',
      requirements: [
        '完善个人资料信息',
        '通过技能认证',
        '保持资料更新'
      ],
      requirementsEn: [
        'Complete profile information',
        'Pass skill certification',
        'Keep profile updated'
      ]
    },
    {
      id: 'platform-usage',
      title: '平台服务奖励',
      titleEn: 'Platform Service Rewards',
      description: '消费工作流、API和MCP服务获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for consuming workflow, API and MCP services',
      percentage: 6,
      color: 'from-purple-500 to-violet-500',
      icon: Zap,
      currentReward: 450.75,
      totalReward: 1000.00,
      status: 'active',
      requirements: [
        '消费工作流服务',
        '消费API服务',
        '消费MCP服务'
      ],
      requirementsEn: [
        'Consume workflow services',
        'Consume API services',
        'Consume MCP services'
      ]
    },
    {
      id: 'bug-reporting',
      title: 'BUG提交奖励',
      titleEn: 'Bug Reporting Rewards',
      description: '在社区BUG区提交BUG获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for reporting bugs in community bug section',
      percentage: 4,
      color: 'from-red-500 to-pink-500',
      icon: Shield,
      currentReward: 120.00,
      totalReward: 500.00,
      status: 'active',
      requirements: [
        '在社区BUG区提交有效BUG',
        '提供详细的BUG描述',
        '协助开发者复现问题'
      ],
      requirementsEn: [
        'Submit valid bugs in community bug section',
        'Provide detailed bug descriptions',
        'Help developers reproduce issues'
      ]
    },
    {
      id: 'deployment',
      title: '应用部署奖励',
      titleEn: 'Application Deployment Rewards',
      description: '部署网关和K8S应用获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for deploying gateways and K8S applications',
      percentage: 6,
      color: 'from-indigo-500 to-blue-500',
      icon: Activity,
      currentReward: 180.00,
      totalReward: 800.00,
      status: 'active',
      requirements: [
        '部署网关服务',
        '部署K8S应用',
        '维护部署稳定性'
      ],
      requirementsEn: [
        'Deploy gateway services',
        'Deploy K8S applications',
        'Maintain deployment stability'
      ]
    },
    {
      id: 'token-issuance',
      title: '发行代币奖励',
      titleEn: 'Token Issuance Rewards',
      description: '在平台发行代币获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for issuing tokens on the platform',
      percentage: 6,
      color: 'from-yellow-500 to-orange-500',
      icon: Coins,
      currentReward: 350.00,
      totalReward: 1200.00,
      status: 'active',
      requirements: [
        '在平台发行代币',
        '完成代币经济设计',
        '通过代币审核'
      ],
      requirementsEn: [
        'Issue tokens on platform',
        'Complete token economy design',
        'Pass token review'
      ]
    },
    {
      id: 'investment',
      title: '投资项目奖励',
      titleEn: 'Investment Project Rewards',
      description: '投资平台项目获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for investing in platform projects',
      percentage: 5,
      color: 'from-emerald-500 to-green-500',
      icon: TrendingUp,
      currentReward: 200.00,
      totalReward: 800.00,
      status: 'active',
      requirements: [
        '投资平台项目',
        '完成投资流程',
        '提供投资反馈'
      ],
      requirementsEn: [
        'Invest in platform projects',
        'Complete investment process',
        'Provide investment feedback'
      ]
    },
    {
      id: 'governance',
      title: '治理参与奖励',
      titleEn: 'Governance Participation Rewards',
      description: '参与平台治理获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for participating in platform governance',
      percentage: 3,
      color: 'from-slate-500 to-gray-500',
      icon: Crown,
      currentReward: 150.00,
      totalReward: 500.00,
      status: 'active',
      requirements: [
        '参与治理投票',
        '提出治理提案',
        '参与治理讨论'
      ],
      requirementsEn: [
        'Participate in governance voting',
        'Submit governance proposals',
        'Participate in governance discussions'
      ]
    },
    {
      id: 'community',
      title: '社区贡献奖励',
      titleEn: 'Community Contribution Rewards',
      description: '参与社区建设获得的AIZC代币奖励',
      descriptionEn: 'AIZC token rewards for participating in community building',
      percentage: 3,
      color: 'from-amber-500 to-yellow-500',
      icon: Gift,
      currentReward: 100.00,
      totalReward: 300.00,
      status: 'active',
      requirements: [
        '参与社区讨论',
        '帮助新用户',
        '维护社区秩序'
      ],
      requirementsEn: [
        'Participate in community discussions',
        'Help new users',
        'Maintain community order'
      ]
    }
  ];

  // User earnings data
  const userEarnings = {
    totalEarned: 4500.25,
    totalStaked: 2000.00,
    availableBalance: 2500.25,
    stakingRewards: 150.75,
    miningRewards: 3200.50,
    referralRewards: 149.00,
    lastClaimed: '2024-01-15 14:30:00',
    nextClaim: '2024-01-16 14:30:00'
  };

  // Leaderboard data
  const leaderboard = [
    { rank: 1, username: 'CryptoMaster', earnings: 12500.50, avatar: '👑', isCurrentUser: false },
    { rank: 2, username: 'BlockchainDev', earnings: 11200.25, avatar: '🚀', isCurrentUser: false },
    { rank: 3, username: 'DeFiExpert', earnings: 9800.75, avatar: '💎', isCurrentUser: false },
    { rank: 4, username: 'SmartContract', earnings: 8750.00, avatar: '⚡', isCurrentUser: false },
    { rank: 5, username: 'Web3Builder', earnings: 8200.50, avatar: '🔧', isCurrentUser: false },
    { rank: 15, username: 'CurrentUser', earnings: 4500.25, avatar: '👤', isCurrentUser: true }
  ];

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 p-6">
      <div className="space-y-8">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                <Pickaxe className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? '代币经济生态' : 'Token Economy Ecosystem'}
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  {isZh ? 'AIZC代币挖矿机制与生态奖励' : 'AIZC Token Mining Mechanism and Ecosystem Rewards'}
                </p>
              </div>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
              >
                <Wallet className="w-4 h-4 mr-2" />
                {isZh ? '查看钱包' : 'View Wallet'}
              </Button>
              <Button
                className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
              >
                <Sparkles className="w-4 h-4 mr-2" />
                {isZh ? '领取奖励' : 'Claim Rewards'}
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* KPI Cards */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          {kpis.map((kpi, idx) => (
            <KpiCard key={idx} kpi={kpi} isZh={isZh} index={idx} />
          ))}
        </div>

        {/* Main Content */}
        <FadeIn delay={0.2}>
          <GlassCard className="p-6">
            <Tabs value={activeTab} onValueChange={setActiveTab}>
              <TabsList className="grid w-full grid-cols-4 bg-white/5 border border-white/10">
                <TabsTrigger value="overview" className="data-[state=active]:bg-white/10">
                  {isZh ? '概览' : 'Overview'}
                </TabsTrigger>
                <TabsTrigger value="mining" className="data-[state=active]:bg-white/10">
                  {isZh ? '挖矿机制' : 'Mining'}
                </TabsTrigger>
                <TabsTrigger value="earnings" className="data-[state=active]:bg-white/10">
                  {isZh ? '收益统计' : 'Earnings'}
                </TabsTrigger>
                <TabsTrigger value="leaderboard" className="data-[state=active]:bg-white/10">
                  {isZh ? '排行榜' : 'Leaderboard'}
                </TabsTrigger>
              </TabsList>

              {/* Overview Tab */}
              <TabsContent value="overview" className="mt-6">
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  {/* User Earnings Overview */}
                  <GlassCard className="p-6" hover>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                        <Wallet className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '我的收益概览' : 'My Earnings Overview'}</h3>
                      </div>
                    </div>

                    <div className="space-y-4">
                      <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                        <span className="text-gray-400">{isZh ? '总收益' : 'Total Earned'}</span>
                        <span className="text-2xl font-bold text-emerald-400">
                          {userEarnings.totalEarned.toLocaleString()} AIZC
                        </span>
                      </div>
                      <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                        <span className="text-gray-400">{isZh ? '可用余额' : 'Available Balance'}</span>
                        <span className="text-xl font-semibold text-blue-400">
                          {userEarnings.availableBalance.toLocaleString()} AIZC
                        </span>
                      </div>
                      <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                        <span className="text-gray-400">{isZh ? '质押中' : 'Staked'}</span>
                        <span className="text-xl font-semibold text-purple-400">
                          {userEarnings.totalStaked.toLocaleString()} AIZC
                        </span>
                      </div>

                      <div className="pt-4 border-t border-white/10">
                        <div className="flex items-center justify-between mb-2">
                          <span className="text-sm text-gray-500">{isZh ? '质押奖励' : 'Staking Rewards'}</span>
                          <span className="text-sm font-medium text-emerald-400">
                            +{userEarnings.stakingRewards} AIZC
                          </span>
                        </div>
                        <div className="flex items-center justify-between mb-2">
                          <span className="text-sm text-gray-500">{isZh ? '挖矿奖励' : 'Mining Rewards'}</span>
                          <span className="text-sm font-medium text-blue-400">
                            +{userEarnings.miningRewards} AIZC
                          </span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-gray-500">{isZh ? '推荐奖励' : 'Referral Rewards'}</span>
                          <span className="text-sm font-medium text-orange-400">
                            +{userEarnings.referralRewards} AIZC
                          </span>
                        </div>
                      </div>
                    </div>
                  </GlassCard>

                  {/* Earnings Trend Chart */}
                  <GlassCard className="p-6" hover>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-green-500 to-emerald-500 flex items-center justify-center">
                        <TrendingUp className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '30天收益趋势' : '30-Day Earnings Trend'}</h3>
                      </div>
                    </div>

                    <div className="h-64">
                      <EarningsChart />
                    </div>
                  </GlassCard>
                </div>
              </TabsContent>

              {/* Mining Tab */}
              <TabsContent value="mining" className="mt-6">
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                  {miningMechanisms.map((mechanism, index) => {
                    const Icon = mechanism.icon;
                    return (
                      <motion.div
                        key={mechanism.id}
                        initial={{ opacity: 0, y: 20 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.3, delay: index * 0.05 }}
                      >
                        <GlassCard className="p-6 h-full">
                          <div className="flex items-center gap-3 mb-4">
                            <div className={`w-12 h-12 bg-gradient-to-r ${mechanism.color} rounded-xl flex items-center justify-center`}>
                              <Icon className="w-6 h-6 text-white" />
                            </div>
                            <div className="flex-1">
                              <h3 className="font-bold text-white">
                                {isZh ? mechanism.title : mechanism.titleEn}
                              </h3>
                              <Badge variant="secondary" className="mt-1 bg-white/10 text-emerald-400 border-0">
                                {mechanism.percentage}%
                              </Badge>
                            </div>
                          </div>

                          <p className="text-sm text-gray-400 mb-4">
                            {isZh ? mechanism.description : mechanism.descriptionEn}
                          </p>

                          <div className="space-y-3">
                            <div className="flex items-center justify-between">
                              <span className="text-sm text-gray-500">{isZh ? '当前奖励' : 'Current Reward'}</span>
                              <span className="font-semibold text-blue-400">
                                {mechanism.currentReward.toLocaleString()} AIZC
                              </span>
                            </div>
                            <div className="flex items-center justify-between">
                              <span className="text-sm text-gray-500">{isZh ? '总奖励' : 'Total Reward'}</span>
                              <span className="font-semibold text-white">
                                {mechanism.totalReward.toLocaleString()} AIZC
                              </span>
                            </div>

                            <div className="pt-2">
                              <div className="flex items-center justify-between mb-1">
                                <span className="text-xs text-gray-500">{isZh ? '进度' : 'Progress'}</span>
                                <span className="text-xs text-gray-500">
                                  {((mechanism.currentReward / mechanism.totalReward) * 100).toFixed(1)}%
                                </span>
                              </div>
                              <div className="h-2 rounded-full bg-white/10 overflow-hidden">
                                <motion.div
                                  initial={{ width: 0 }}
                                  animate={{ width: `${(mechanism.currentReward / mechanism.totalReward) * 100}%` }}
                                  transition={{ duration: 0.8, delay: 0.2 + index * 0.05 }}
                                  className={`h-full bg-gradient-to-r ${mechanism.color} rounded-full`}
                                />
                              </div>
                            </div>
                          </div>

                          <div className="mt-4 pt-4 border-t border-white/10">
                            <div className="flex items-center justify-between">
                              <span className="text-xs text-gray-500">{isZh ? '要求' : 'Requirements'}</span>
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => setShowDetails(!showDetails)}
                                className="text-xs text-gray-400 hover:text-white"
                              >
                                {showDetails ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                              </Button>
                            </div>
                            {showDetails && (
                              <ul className="mt-2 space-y-1">
                                {(isZh ? mechanism.requirements : mechanism.requirementsEn).map((req, idx) => (
                                  <li key={idx} className="text-xs text-gray-400 flex items-center gap-1">
                                    <CheckCircle className="w-3 h-3 text-emerald-500" />
                                    {req}
                                  </li>
                                ))}
                              </ul>
                            )}
                          </div>
                        </GlassCard>
                      </motion.div>
                    );
                  })}
                </div>
              </TabsContent>

              {/* Earnings Tab */}
              <TabsContent value="earnings" className="mt-6">
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  {/* Detailed Earnings Statistics */}
                  <GlassCard className="p-6" hover>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                        <BarChart3 className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '详细收益统计' : 'Detailed Earnings Statistics'}</h3>
                      </div>
                    </div>

                    <div className="space-y-4">
                      <div className="grid grid-cols-2 gap-4">
                        <div className="text-center p-4 rounded-xl bg-blue-500/10 border border-blue-500/20">
                          <p className="text-sm text-gray-400 mb-1">{isZh ? '挖矿收益' : 'Mining Earnings'}</p>
                          <p className="text-xl font-bold text-blue-400">
                            {userEarnings.miningRewards.toLocaleString()}
                          </p>
                          <p className="text-xs text-gray-500">AIZC</p>
                        </div>
                        <div className="text-center p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20">
                          <p className="text-sm text-gray-400 mb-1">{isZh ? '质押收益' : 'Staking Earnings'}</p>
                          <p className="text-xl font-bold text-emerald-400">
                            {userEarnings.stakingRewards.toLocaleString()}
                          </p>
                          <p className="text-xs text-gray-500">AIZC</p>
                        </div>
                      </div>

                      <div className="pt-4 border-t border-white/10">
                        <div className="flex items-center justify-between mb-2">
                          <span className="text-sm text-gray-500">{isZh ? '最后领取' : 'Last Claimed'}</span>
                          <span className="text-sm font-medium text-white">
                            {userEarnings.lastClaimed}
                          </span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-gray-500">{isZh ? '下次领取' : 'Next Claim'}</span>
                          <span className="text-sm font-medium text-blue-400">
                            {userEarnings.nextClaim}
                          </span>
                        </div>
                      </div>
                    </div>
                  </GlassCard>

                  {/* Earnings Distribution */}
                  <GlassCard className="p-6" hover>
                    <div className="flex items-center gap-3 mb-6">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                        <PieChart className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-semibold text-white">{isZh ? '收益分布' : 'Earnings Distribution'}</h3>
                      </div>
                    </div>

                    <div className="space-y-4">
                      <div className="flex items-center justify-between p-3 rounded-xl bg-white/5">
                        <div className="flex items-center gap-2">
                          <div className="w-3 h-3 bg-blue-500 rounded-full"></div>
                          <span className="text-sm text-gray-400">{isZh ? '挖矿收益' : 'Mining'}</span>
                        </div>
                        <span className="text-sm font-medium text-white">
                          {((userEarnings.miningRewards / userEarnings.totalEarned) * 100).toFixed(1)}%
                        </span>
                      </div>
                      <div className="flex items-center justify-between p-3 rounded-xl bg-white/5">
                        <div className="flex items-center gap-2">
                          <div className="w-3 h-3 bg-emerald-500 rounded-full"></div>
                          <span className="text-sm text-gray-400">{isZh ? '质押收益' : 'Staking'}</span>
                        </div>
                        <span className="text-sm font-medium text-white">
                          {((userEarnings.stakingRewards / userEarnings.totalEarned) * 100).toFixed(1)}%
                        </span>
                      </div>
                      <div className="flex items-center justify-between p-3 rounded-xl bg-white/5">
                        <div className="flex items-center gap-2">
                          <div className="w-3 h-3 bg-orange-500 rounded-full"></div>
                          <span className="text-sm text-gray-400">{isZh ? '推荐收益' : 'Referral'}</span>
                        </div>
                        <span className="text-sm font-medium text-white">
                          {((userEarnings.referralRewards / userEarnings.totalEarned) * 100).toFixed(1)}%
                        </span>
                      </div>
                    </div>
                  </GlassCard>
                </div>
              </TabsContent>

              {/* Leaderboard Tab */}
              <TabsContent value="leaderboard" className="mt-6">
                <GlassCard className="p-6" hover>
                  <div className="flex items-center gap-3 mb-6">
                    <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-yellow-500 to-orange-500 flex items-center justify-center">
                      <Crown className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h3 className="text-lg font-semibold text-white">{isZh ? '收益排行榜' : 'Earnings Leaderboard'}</h3>
                    </div>
                  </div>

                  <div className="space-y-3">
                    {leaderboard.map((user, index) => (
                      <motion.div
                        key={user.rank}
                        initial={{ opacity: 0, x: -20 }}
                        animate={{ opacity: 1, x: 0 }}
                        transition={{ duration: 0.3, delay: index * 0.05 }}
                        className={`flex items-center justify-between p-4 rounded-xl ${
                          user.isCurrentUser
                            ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 border border-blue-500/30'
                            : 'bg-white/5'
                        }`}
                      >
                        <div className="flex items-center gap-3">
                          <div className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-bold ${
                            user.rank <= 3
                              ? 'bg-gradient-to-r from-yellow-400 to-orange-500 text-white'
                              : 'bg-white/10 text-gray-400'
                          }`}>
                            {user.rank <= 3 ? ['🥇', '🥈', '🥉'][user.rank - 1] : user.rank}
                          </div>
                          <div className="flex items-center gap-2">
                            <span className="text-lg">{user.avatar}</span>
                            <span className="font-medium text-white">{user.username}</span>
                            {user.isCurrentUser && (
                              <Badge variant="secondary" className="bg-blue-500/20 text-blue-400 border-0">
                                {isZh ? '我' : 'Me'}
                              </Badge>
                            )}
                          </div>
                        </div>
                        <div className="text-right">
                          <p className="font-bold text-white">
                            {user.earnings.toLocaleString()} AIZC
                          </p>
                          <p className="text-sm text-gray-500">
                            {isZh ? '总收益' : 'Total Earnings'}
                          </p>
                        </div>
                      </motion.div>
                    ))}
                  </div>
                </GlassCard>
              </TabsContent>
            </Tabs>
          </GlassCard>
        </FadeIn>

        {/* Footer Info */}
        <FadeIn delay={0.4}>
          <GlassCard className="p-6" hover={false}>
            <div className="text-center">
              <div className="flex items-center justify-center space-x-2 mb-2">
                <PieChart className="w-5 h-5 text-blue-400" />
                <h3 className="text-lg font-semibold text-white">
                  {isZh ? 'AIZC代币经济生态' : 'AIZC Token Economy Ecosystem'}
                </h3>
              </div>
              <p className="text-gray-400 mb-4">
                {isZh
                  ? '通过多种机制获得AIZC代币奖励，参与平台治理，享受生态红利'
                  : 'Earn AIZC token rewards through multiple mechanisms, participate in platform governance, and enjoy ecosystem benefits'
                }
              </p>
              <div className="flex justify-center space-x-6 text-sm text-gray-500">
                <div className="flex items-center">
                  <Shield className="w-4 h-4 mr-1" />
                  {isZh ? '安全透明' : 'Secure & Transparent'}
                </div>
                <div className="flex items-center">
                  <Activity className="w-4 h-4 mr-1" />
                  {isZh ? '实时更新' : 'Real-time Updates'}
                </div>
                <div className="flex items-center">
                  <Award className="w-4 h-4 mr-1" />
                  {isZh ? '公平奖励' : 'Fair Rewards'}
                </div>
              </div>
            </div>
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}
