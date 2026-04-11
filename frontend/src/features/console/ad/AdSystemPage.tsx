// Ad System Page - 项目推广/广告系统 - Redesigned with comprehensive demo data
import React, { useState, useMemo } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Megaphone,
  Target,
  TrendingUp,
  Users,
  DollarSign,
  Settings,
  BarChart3,
  PieChart,
  Eye,
  MousePointer,
  Zap,
  Calendar,
  MapPin,
  Globe,
  Smartphone,
  Monitor,
  Tablet,
  CheckCircle,
  XCircle,
  Pause,
  Play,
  MoreHorizontal,
  Plus,
  Filter,
  Search,
  ChevronDown,
  ArrowUpRight,
  ArrowDownRight,
  Image as ImageIcon,
  Video,
  Type,
  Layout,
  Clock,
  Award,
  Share2,
  Heart,
  MessageCircle,
  Repeat,
  Hash,
  Tag,
  CreditCard,
  Wallet,
  Receipt,
  Download,
  FileText,
  Bell
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useToast } from '@/hooks/use-toast';

// Demo Data Types
interface AdCampaign {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'paused' | 'ended' | 'scheduled';
  objective: 'awareness' | 'consideration' | 'conversion' | 'app_install';

  // Budget & Spending
  budget: number;
  spent: number;
  dailyBudget: number;
  currency: string;

  // Time
  startDate: string;
  endDate: string;
  createdAt: string;

  // Performance Metrics
  impressions: number;
  clicks: number;
  ctr: number;
  conversions: number;
  conversionRate: number;
  cpc: number;
  cpm: number;
  cpa: number;
  roas: number;

  // Engagement
  likes: number;
  shares: number;
  comments: number;
  saves: number;

  // Audience
  targetAudience: {
    ageRange: string;
    gender: string;
    locations: string[];
    interests: string[];
    languages: string[];
  };

  // Creative
  creatives: AdCreative[];

  // Platform
  platforms: string[];
  placements: string[];

  // Project being promoted
  projectId: string;
  projectName: string;
  projectType: string;

  // Owner
  ownerId: string;
  ownerName: string;
  ownerAvatar: string;

  // Stats
  reach: number;
  frequency: number;
}

interface AdCreative {
  id: string;
  type: 'image' | 'video' | 'carousel' | 'collection';
  name: string;
  status: 'active' | 'paused';
  headline: string;
  description: string;
  ctaText: string;

  // Performance
  impressions: number;
  clicks: number;
  ctr: number;
  spend: number;

  // Assets
  thumbnailUrl: string;
  aspectRatio: string;
  duration?: number;
}

interface AudienceSegment {
  id: string;
  name: string;
  size: number;
  description: string;
  demographics: {
    age: string;
    gender: string;
    location: string;
  };
  interests: string[];
  behaviors: string[];
  performance: {
    ctr: number;
    conversionRate: number;
    cpa: number;
  };
}

// Demo Campaigns
const demoCampaigns: AdCampaign[] = [
  {
    id: 'camp-001',
    name: 'AIZC 工作空间 - 开发者推广',
    description: '针对AI开发者的AIZC工作空间功能推广，强调自动化工作流和智能代码辅助',
    status: 'active',
    objective: 'conversion',
    budget: 50000,
    spent: 32580,
    dailyBudget: 2000,
    currency: 'USD',
    startDate: '2024-12-01',
    endDate: '2025-03-01',
    createdAt: '2024-11-28',
    impressions: 2450000,
    clicks: 58700,
    ctr: 2.4,
    conversions: 2348,
    conversionRate: 4.0,
    cpc: 0.55,
    cpm: 13.3,
    cpa: 13.88,
    roas: 3.2,
    likes: 12400,
    shares: 3450,
    comments: 1890,
    saves: 2100,
    targetAudience: {
      ageRange: '25-45',
      gender: 'All',
      locations: ['China', 'USA', 'Singapore', 'Japan'],
      interests: ['AI Development', 'Machine Learning', 'Python', 'Software Engineering', 'Automation'],
      languages: ['Chinese', 'English']
    },
    creatives: [
      {
        id: 'cr-001',
        type: 'video',
        name: 'AIZC Demo Video',
        status: 'active',
        headline: 'AI驱动的开发工作流',
        description: '自动化你的开发流程，提升10倍效率',
        ctaText: '免费试用',
        impressions: 980000,
        clicks: 26460,
        ctr: 2.7,
        spend: 14553,
        thumbnailUrl: '/demos/aizc-video-thumb.jpg',
        aspectRatio: '16:9',
        duration: 45
      },
      {
        id: 'cr-002',
        type: 'image',
        name: 'Feature Showcase',
        status: 'active',
        headline: '智能代码助手',
        description: 'AI实时辅助编程，错误自动修复',
        ctaText: '了解更多',
        impressions: 850000,
        clicks: 17850,
        ctr: 2.1,
        spend: 9817,
        thumbnailUrl: '/demos/feature-showcase.jpg',
        aspectRatio: '1:1'
      },
      {
        id: 'cr-003',
        type: 'carousel',
        name: 'Use Cases Carousel',
        status: 'active',
        headline: '多场景应用',
        description: '从数据科学到Web开发，全覆盖',
        ctaText: '查看案例',
        impressions: 620000,
        clicks: 14390,
        ctr: 2.3,
        spend: 8210,
        thumbnailUrl: '/demos/carousel-thumb.jpg',
        aspectRatio: '4:5'
      }
    ],
    platforms: ['Web', 'Mobile App', 'Telegram'],
    placements: ['Feed', 'Sidebar', 'Banner'],
    projectId: 'proj-aizc-001',
    projectName: 'AIZC Workspace',
    projectType: 'AI Development',
    ownerId: 'user-001',
    ownerName: 'Alex Chen',
    ownerAvatar: '/avatars/alex.jpg',
    reach: 1560000,
    frequency: 1.6
  },
  {
    id: 'camp-002',
    name: '矿工中心 - 算力市场拓展',
    description: '推广矿工中心算力交易市场，吸引更多矿工加入平台',
    status: 'active',
    objective: 'conversion',
    budget: 80000,
    spent: 45600,
    dailyBudget: 3000,
    currency: 'USD',
    startDate: '2024-11-15',
    endDate: '2025-02-15',
    createdAt: '2024-11-10',
    impressions: 4120000,
    clicks: 98800,
    ctr: 2.4,
    conversions: 3952,
    conversionRate: 4.0,
    cpc: 0.46,
    cpm: 11.1,
    cpa: 11.54,
    roas: 4.5,
    likes: 28500,
    shares: 8900,
    comments: 4200,
    saves: 5600,
    targetAudience: {
      ageRange: '30-55',
      gender: 'All',
      locations: ['China', 'Russia', 'Kazakhstan', 'USA', 'Canada'],
      interests: ['Cryptocurrency Mining', 'GPU Hardware', 'DeFi', 'Blockchain', 'Passive Income'],
      languages: ['Chinese', 'English', 'Russian']
    },
    creatives: [
      {
        id: 'cr-004',
        type: 'video',
        name: 'Mining Tutorial',
        status: 'active',
        headline: '闲置算力变现金',
        description: '24/7自动运行，月入过万不是梦',
        ctaText: '立即开始',
        impressions: 1850000,
        clicks: 44400,
        ctr: 2.4,
        spend: 20424,
        thumbnailUrl: '/demos/mining-tutorial.jpg',
        aspectRatio: '16:9',
        duration: 60
      }
    ],
    platforms: ['Web', 'Mobile App', 'Telegram', 'Discord'],
    placements: ['Feed', 'Popup', 'Interstitial'],
    projectId: 'proj-miner-001',
    projectName: 'Miner Center',
    projectType: 'Compute Marketplace',
    ownerId: 'user-002',
    ownerName: 'Sarah Zhang',
    ownerAvatar: '/avatars/sarah.jpg',
    reach: 2580000,
    frequency: 1.6
  },
  {
    id: 'camp-003',
    name: 'DEX 交易平台 - 品牌认知',
    description: '提升DEX交易平台的品牌知名度，强调低手续费和高安全性',
    status: 'paused',
    objective: 'awareness',
    budget: 30000,
    spent: 21800,
    dailyBudget: 1000,
    currency: 'USD',
    startDate: '2024-10-01',
    endDate: '2025-01-01',
    createdAt: '2024-09-25',
    impressions: 8900000,
    clicks: 178000,
    ctr: 2.0,
    conversions: 3560,
    conversionRate: 2.0,
    cpc: 0.12,
    cpm: 2.45,
    cpa: 6.12,
    roas: 2.8,
    likes: 45200,
    shares: 12800,
    comments: 6800,
    saves: 8900,
    targetAudience: {
      ageRange: '25-50',
      gender: 'All',
      locations: ['Global'],
      interests: ['Cryptocurrency Trading', 'DeFi', 'Investment', 'Finance', 'Blockchain'],
      languages: ['English', 'Chinese', 'Spanish', 'Korean']
    },
    creatives: [
      {
        id: 'cr-005',
        type: 'image',
        name: 'Zero Fee Promo',
        status: 'active',
        headline: '零手续费交易',
        description: '行业最低费率，最高安全保障',
        ctaText: '立即交易',
        impressions: 4200000,
        clicks: 84000,
        ctr: 2.0,
        spend: 10200,
        thumbnailUrl: '/demos/zero-fee.jpg',
        aspectRatio: '16:9'
      }
    ],
    platforms: ['Web', 'Twitter', 'Discord'],
    placements: ['Banner', 'Sidebar'],
    projectId: 'proj-dex-001',
    projectName: 'GAAS DEX',
    projectType: 'Decentralized Exchange',
    ownerId: 'user-003',
    ownerName: 'Mike Wang',
    ownerAvatar: '/avatars/mike.jpg',
    reach: 5230000,
    frequency: 1.7
  },
  {
    id: 'camp-004',
    name: '人才市场 -  freelancers招募',
    description: '推广去中心化人才市场，吸引全球自由职业者加入',
    status: 'active',
    objective: 'app_install',
    budget: 25000,
    spent: 12800,
    dailyBudget: 800,
    currency: 'USD',
    startDate: '2024-12-15',
    endDate: '2025-03-15',
    createdAt: '2024-12-10',
    impressions: 1560000,
    clicks: 39000,
    ctr: 2.5,
    conversions: 1560,
    conversionRate: 4.0,
    cpc: 0.33,
    cpm: 8.2,
    cpa: 8.21,
    roas: 2.5,
    likes: 8900,
    shares: 2100,
    comments: 980,
    saves: 1800,
    targetAudience: {
      ageRange: '22-40',
      gender: 'All',
      locations: ['Global'],
      interests: ['Freelancing', 'Remote Work', 'Web3', 'Digital Nomad', 'Programming'],
      languages: ['English', 'Chinese', 'Spanish']
    },
    creatives: [
      {
        id: 'cr-006',
        type: 'video',
        name: 'Freelancer Success Story',
        status: 'active',
        headline: 'Web3自由职业新机遇',
        description: '技能变现，全球接单，加密货币结算',
        ctaText: '立即加入',
        impressions: 780000,
        clicks: 19500,
        ctr: 2.5,
        spend: 6435,
        thumbnailUrl: '/demos/freelancer-story.jpg',
        aspectRatio: '9:16',
        duration: 30
      }
    ],
    platforms: ['Mobile App', 'Telegram', 'Twitter'],
    placements: ['Stories', 'Feed', 'In-stream'],
    projectId: 'proj-talent-001',
    projectName: 'Talent Market',
    projectType: 'Freelance Marketplace',
    ownerId: 'user-004',
    ownerName: 'Emma Liu',
    ownerAvatar: '/avatars/emma.jpg',
    reach: 980000,
    frequency: 1.6
  },
  {
    id: 'camp-005',
    name: 'Launchpad - 新币发行推广',
    description: '推广Launchpad平台新币发行功能，吸引投资者关注',
    status: 'scheduled',
    objective: 'consideration',
    budget: 60000,
    spent: 0,
    dailyBudget: 2500,
    currency: 'USD',
    startDate: '2025-01-01',
    endDate: '2025-04-01',
    createdAt: '2024-12-20',
    impressions: 0,
    clicks: 0,
    ctr: 0,
    conversions: 0,
    conversionRate: 0,
    cpc: 0,
    cpm: 0,
    cpa: 0,
    roas: 0,
    likes: 0,
    shares: 0,
    comments: 0,
    saves: 0,
    targetAudience: {
      ageRange: '25-45',
      gender: 'All',
      locations: ['Global'],
      interests: ['Crypto Investment', 'IDO', 'Token Launch', 'Early Stage Investing'],
      languages: ['English', 'Chinese', 'Korean', 'Japanese']
    },
    creatives: [
      {
        id: 'cr-007',
        type: 'carousel',
        name: 'Upcoming Projects',
        status: 'active',
        headline: '2025潜力项目首发',
        description: '早期投资机会，百倍潜力代币',
        ctaText: '查看项目',
        impressions: 0,
        clicks: 0,
        ctr: 0,
        spend: 0,
        thumbnailUrl: '/demos/launchpad-upcoming.jpg',
        aspectRatio: '1:1'
      }
    ],
    platforms: ['Web', 'Mobile App', 'Twitter', 'Telegram'],
    placements: ['Feed', 'Banner', 'Notification'],
    projectId: 'proj-launchpad-001',
    projectName: 'GAAS Launchpad',
    projectType: 'Token Launch Platform',
    ownerId: 'user-005',
    ownerName: 'David Kim',
    ownerAvatar: '/avatars/david.jpg',
    reach: 0,
    frequency: 0
  },
  {
    id: 'camp-006',
    name: 'AI模型市场 - 开发者获取',
    description: '推广AI模型API市场，吸引更多开发者使用平台API服务',
    status: 'active',
    objective: 'conversion',
    budget: 35000,
    spent: 24150,
    dailyBudget: 1200,
    currency: 'USD',
    startDate: '2024-11-20',
    endDate: '2025-02-20',
    createdAt: '2024-11-15',
    impressions: 3120000,
    clicks: 78000,
    ctr: 2.5,
    conversions: 3120,
    conversionRate: 4.0,
    cpc: 0.31,
    cpm: 7.7,
    cpa: 7.74,
    roas: 3.8,
    likes: 18700,
    shares: 5400,
    comments: 2800,
    saves: 4200,
    targetAudience: {
      ageRange: '24-45',
      gender: 'All',
      locations: ['USA', 'China', 'India', 'UK', 'Germany'],
      interests: ['AI/ML', 'API Development', 'SaaS', 'Startup', 'Product Development'],
      languages: ['English', 'Chinese']
    },
    creatives: [
      {
        id: 'cr-008',
        type: 'image',
        name: 'API Integration',
        status: 'active',
        headline: '一键接入顶级AI模型',
        description: '30%价格优惠，稳定高速API服务',
        ctaText: '获取API Key',
        impressions: 1560000,
        clicks: 39000,
        ctr: 2.5,
        spend: 12090,
        thumbnailUrl: '/demos/api-integration.jpg',
        aspectRatio: '16:9'
      },
      {
        id: 'cr-009',
        type: 'video',
        name: 'Model Comparison',
        status: 'active',
        headline: 'GPT-4 vs Claude vs Gemini',
        description: '真实性能对比，选择最适合你的模型',
        ctaText: '开始对比',
        impressions: 1560000,
        clicks: 39000,
        ctr: 2.5,
        spend: 12060,
        thumbnailUrl: '/demos/model-compare.jpg',
        aspectRatio: '16:9',
        duration: 90
      }
    ],
    platforms: ['Web', 'Developer Forums', 'GitHub', 'StackOverflow'],
    placements: ['Banner', 'Sidebar', 'Sponsored'],
    projectId: 'proj-model-001',
    projectName: 'AI Model Market',
    projectType: 'AI API Marketplace',
    ownerId: 'user-001',
    ownerName: 'Alex Chen',
    ownerAvatar: '/avatars/alex.jpg',
    reach: 1950000,
    frequency: 1.6
  }
];

// Demo Audience Segments
const demoAudienceSegments: AudienceSegment[] = [
  {
    id: 'seg-001',
    name: 'AI开发者',
    size: 2450000,
    description: '对人工智能和机器学习感兴趣的软件开发者',
    demographics: { age: '25-45', gender: 'All', location: 'Global' },
    interests: ['Machine Learning', 'Python', 'Deep Learning', 'Data Science', 'Neural Networks'],
    behaviors: ['Code Repository Contributors', 'Tech Blog Readers', 'Online Course Takers'],
    performance: { ctr: 2.8, conversionRate: 4.5, cpa: 12.5 }
  },
  {
    id: 'seg-002',
    name: '加密货币矿工',
    size: 1890000,
    description: '拥有GPU设备或ASIC矿机的加密货币挖矿爱好者',
    demographics: { age: '30-55', gender: 'Male 80%', location: 'Asia, Eastern Europe' },
    interests: ['Cryptocurrency Mining', 'GPU Hardware', 'DeFi', 'Blockchain Technology'],
    behaviors: ['Hardware Purchasers', 'Mining Pool Members', 'Crypto Forum Users'],
    performance: { ctr: 2.4, conversionRate: 4.0, cpa: 11.2 }
  },
  {
    id: 'seg-003',
    name: 'Web3投资者',
    size: 3200000,
    description: '活跃在去中心化金融和加密货币投资领域的用户',
    demographics: { age: '25-50', gender: 'All', location: 'Global' },
    interests: ['DeFi', 'NFT', 'Token Trading', 'Web3', 'DAO'],
    behaviors: ['DEX Traders', 'Yield Farmers', 'IDO Participants'],
    performance: { ctr: 2.1, conversionRate: 3.2, cpa: 8.8 }
  },
  {
    id: 'seg-004',
    name: '自由职业者',
    size: 1560000,
    description: '寻求远程工作机会的独立专业人士',
    demographics: { age: '22-40', gender: 'All', location: 'Global' },
    interests: ['Freelancing', 'Remote Work', 'Digital Nomad', 'Online Business'],
    behaviors: ['Job Platform Users', 'Skill Marketplace Members', 'Gig Economy Workers'],
    performance: { ctr: 2.5, conversionRate: 4.2, cpa: 9.5 }
  },
  {
    id: 'seg-005',
    name: '企业决策者',
    size: 890000,
    description: '负责技术采购和数字化转型的企业管理层',
    demographics: { age: '35-55', gender: 'All', location: 'North America, Europe, Asia' },
    interests: ['Enterprise Software', 'Digital Transformation', 'Cloud Computing', 'AI Adoption'],
    behaviors: ['B2B Content Consumers', 'Conference Attendees', 'Decision Makers'],
    performance: { ctr: 1.8, conversionRate: 2.5, cpa: 45.0 }
  }
];

// Helper functions
const formatCurrency = (value: number, currency = 'USD') => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(value);
};

const formatNumber = (num: number) => {
  if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
  if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
  return num.toString();
};

const getStatusBadge = (status: string) => {
  const configs: Record<string, { variant: any; className: string; label: string }> = {
    active: { variant: 'default', className: 'bg-green-100 text-green-700 hover:bg-green-100', label: '投放中' },
    paused: { variant: 'secondary', className: 'bg-amber-100 text-amber-700', label: '已暂停' },
    ended: { variant: 'outline', className: 'bg-slate-100 text-slate-600', label: '已结束' },
    scheduled: { variant: 'secondary', className: 'bg-blue-100 text-blue-700', label: '待开始' }
  };
  return configs[status] || configs.paused;
};

const getObjectiveIcon = (objective: string) => {
  switch (objective) {
    case 'awareness': return Eye;
    case 'consideration': return Target;
    case 'conversion': return Zap;
    case 'app_install': return Smartphone;
    default: return Target;
  }
};

const getObjectiveLabel = (objective: string) => {
  const labels: Record<string, string> = {
    awareness: '品牌认知',
    consideration: '意向培养',
    conversion: '转化获取',
    app_install: '应用安装'
  };
  return labels[objective] || objective;
};

// Animation components
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

const GlassCard = ({ children, className = '', delay = 0 }: { children: React.ReactNode; className?: string; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, scale: 0.95 }}
    animate={{ opacity: 1, scale: 1 }}
    transition={{ duration: 0.4, delay, ease: 'easeOut' }}
    className={`bg-white/80 backdrop-blur-xl border border-white/50 shadow-xl rounded-2xl overflow-hidden ${className}`}
  >
    {children}
  </motion.div>
);

export default function AdSystemPage() {
  const { toast } = useToast();
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [selectedCampaign, setSelectedCampaign] = useState<string | null>(null);

  // Calculate overall stats
  const overallStats = useMemo(() => {
    const activeCampaigns = demoCampaigns.filter(c => c.status === 'active');
    const totalBudget = demoCampaigns.reduce((sum, c) => sum + c.budget, 0);
    const totalSpent = demoCampaigns.reduce((sum, c) => sum + c.spent, 0);
    const totalImpressions = demoCampaigns.reduce((sum, c) => sum + c.impressions, 0);
    const totalClicks = demoCampaigns.reduce((sum, c) => sum + c.clicks, 0);
    const totalConversions = demoCampaigns.reduce((sum, c) => sum + c.conversions, 0);
    const avgCtr = totalClicks / totalImpressions * 100;

    return {
      activeCampaigns: activeCampaigns.length,
      totalBudget,
      totalSpent,
      totalImpressions,
      totalClicks,
      totalConversions,
      avgCtr,
      remainingBudget: totalBudget - totalSpent
    };
  }, []);

  // Filter campaigns
  const filteredCampaigns = useMemo(() => {
    return demoCampaigns.filter(c => {
      const matchesSearch = c.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                           c.projectName.toLowerCase().includes(searchTerm.toLowerCase());
      const matchesStatus = statusFilter === 'all' || c.status === statusFilter;
      return matchesSearch && matchesStatus;
    });
  }, [searchTerm, statusFilter]);

  const handleCampaignAction = (campaign: AdCampaign, action: 'pause' | 'resume' | 'edit' | 'delete') => {
    const actionLabels: Record<string, string> = {
      pause: '暂停',
      resume: '恢复',
      edit: '编辑',
      delete: '删除'
    };
    toast({
      title: `${actionLabels[action]}活动`,
      description: `已${actionLabels[action]}推广活动: ${campaign.name}`
    });
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-indigo-50/30 to-purple-50/30 py-6 px-4 sm:px-6 lg:px-8">
      <div className="max-w-7xl mx-auto space-y-6">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div>
              <div className="inline-flex items-center gap-2 px-4 py-2 bg-gradient-to-r from-indigo-600 to-purple-600 text-white rounded-full text-sm font-semibold mb-3 shadow-lg shadow-indigo-500/25">
                <Megaphone className="w-4 h-4" />
                项目推广中心
              </div>
              <h1 className="text-3xl md:text-4xl font-bold text-slate-900">广告系统</h1>
              <p className="text-slate-600 mt-1">联邦学习驱动的精准广告投放平台</p>
            </div>
            <div className="flex gap-3">
              <Button variant="outline" className="gap-2">
                <Settings className="w-4 h-4" />
                设置
              </Button>
              <Button className="gap-2 bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700">
                <Plus className="w-4 h-4" />
                新建推广活动
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* Stats Overview */}
        <FadeIn delay={0.1}>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {[
              { label: '总消耗', value: formatCurrency(overallStats.totalSpent), change: '+12.5%', icon: DollarSign, color: 'from-indigo-500 to-purple-500' },
              { label: '展示次数', value: formatNumber(overallStats.totalImpressions), change: '+8.2%', icon: Eye, color: 'from-blue-500 to-cyan-500' },
              { label: '点击次数', value: formatNumber(overallStats.totalClicks), change: '+15.3%', icon: MousePointer, color: 'from-emerald-500 to-teal-500' },
              { label: '平均CTR', value: `${overallStats.avgCtr.toFixed(2)}%`, change: '+0.3%', icon: TrendingUp, color: 'from-amber-500 to-orange-500' },
            ].map((stat, idx) => (
              <GlassCard key={idx} delay={idx * 0.05}>
                <CardContent className="p-5">
                  <div className="flex items-center gap-3">
                    <div className={`w-10 h-10 bg-gradient-to-r ${stat.color} rounded-xl flex items-center justify-center`}>
                      <stat.icon className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <p className="text-xs text-slate-500">{stat.label}</p>
                      <p className="text-xl font-bold text-slate-900">{stat.value}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-1 mt-2">
                    <ArrowUpRight className="w-3 h-3 text-green-500" />
                    <span className="text-xs text-green-600">{stat.change}</span>
                    <span className="text-xs text-slate-400">较上月</span>
                  </div>
                </CardContent>
              </GlassCard>
            ))}
          </div>
        </FadeIn>

        {/* Budget Overview */}
        <FadeIn delay={0.15}>
          <GlassCard>
            <CardContent className="p-6">
              <div className="flex flex-col md:flex-row items-center justify-between gap-6">
                <div className="flex-1">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-sm text-slate-500">总预算使用</span>
                    <span className="text-sm font-semibold">{((overallStats.totalSpent / overallStats.totalBudget) * 100).toFixed(1)}%</span>
                  </div>
                  <Progress value={(overallStats.totalSpent / overallStats.totalBudget) * 100} className="h-3" />
                  <div className="flex items-center justify-between mt-2 text-sm">
                    <span className="text-slate-600">已消耗: <span className="font-semibold">{formatCurrency(overallStats.totalSpent)}</span></span>
                    <span className="text-slate-600">剩余: <span className="font-semibold text-green-600">{formatCurrency(overallStats.remainingBudget)}</span></span>
                  </div>
                </div>
                <div className="flex gap-6 text-center">
                  <div>
                    <p className="text-2xl font-bold text-slate-900">{overallStats.activeCampaigns}</p>
                    <p className="text-xs text-slate-500">活跃活动</p>
                  </div>
                  <div>
                    <p className="text-2xl font-bold text-slate-900">{formatNumber(overallStats.totalConversions)}</p>
                    <p className="text-xs text-slate-500">总转化</p>
                  </div>
                  <div>
                    <p className="text-2xl font-bold text-slate-900">3.2x</p>
                    <p className="text-xs text-slate-500">平均ROAS</p>
                  </div>
                </div>
              </div>
            </CardContent>
          </GlassCard>
        </FadeIn>

        {/* Main Content Tabs */}
        <FadeIn delay={0.2}>
          <Tabs defaultValue="campaigns" className="space-y-6">
            <TabsList className="bg-white/80 backdrop-blur-sm p-1 rounded-xl">
              <TabsTrigger value="campaigns" className="rounded-lg">推广活动</TabsTrigger>
              <TabsTrigger value="audience" className="rounded-lg">受众管理</TabsTrigger>
              <TabsTrigger value="creatives" className="rounded-lg">创意库</TabsTrigger>
              <TabsTrigger value="analytics" className="rounded-lg">数据分析</TabsTrigger>
            </TabsList>

            {/* Campaigns Tab */}
            <TabsContent value="campaigns" className="space-y-6">
              {/* Filters */}
              <div className="bg-white/80 backdrop-blur-sm rounded-xl p-4 shadow-lg">
                <div className="flex flex-col md:flex-row gap-4">
                  <div className="relative flex-1">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                    <Input
                      placeholder="搜索活动名称或项目..."
                      value={searchTerm}
                      onChange={(e) => setSearchTerm(e.target.value)}
                      className="pl-10"
                    />
                  </div>
                  <div className="flex gap-2">
                    {['all', 'active', 'paused', 'scheduled'].map((status) => (
                      <Button
                        key={status}
                        variant={statusFilter === status ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setStatusFilter(status)}
                        className={statusFilter === status ? 'bg-slate-900' : ''}
                      >
                        {status === 'all' ? '全部' : status === 'active' ? '投放中' : status === 'paused' ? '已暂停' : '待开始'}
                      </Button>
                    ))}
                  </div>
                </div>
              </div>

              {/* Campaign Cards */}
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {filteredCampaigns.map((campaign, idx) => (
                  <GlassCard key={campaign.id} delay={idx * 0.05}>
                    <div className="p-6">
                      {/* Header */}
                      <div className="flex items-start justify-between mb-4">
                        <div className="flex items-center gap-3">
                          <div className={`w-12 h-12 bg-gradient-to-r from-indigo-500 to-purple-500 rounded-xl flex items-center justify-center`}>
                            <Megaphone className="w-6 h-6 text-white" />
                          </div>
                          <div>
                            <h3 className="font-bold text-lg text-slate-900">{campaign.name}</h3>
                            <p className="text-sm text-slate-500">{campaign.projectName}</p>
                          </div>
                        </div>
                        <div className="flex items-center gap-2">
                          <Badge className={getStatusBadge(campaign.status).className}>
                            {getStatusBadge(campaign.status).label}
                          </Badge>
                          <Button variant="ghost" size="icon" className="h-8 w-8">
                            <MoreHorizontal className="w-4 h-4" />
                          </Button>
                        </div>
                      </div>

                      {/* Description */}
                      <p className="text-sm text-slate-600 mb-4 line-clamp-2">{campaign.description}</p>

                      {/* Metrics */}
                      <div className="grid grid-cols-4 gap-3 mb-4">
                        <div className="bg-slate-50 rounded-lg p-3 text-center">
                          <Eye className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                          <p className="text-xs text-slate-500">展示</p>
                          <p className="font-semibold text-sm">{formatNumber(campaign.impressions)}</p>
                        </div>
                        <div className="bg-slate-50 rounded-lg p-3 text-center">
                          <MousePointer className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                          <p className="text-xs text-slate-500">点击</p>
                          <p className="font-semibold text-sm">{formatNumber(campaign.clicks)}</p>
                        </div>
                        <div className="bg-slate-50 rounded-lg p-3 text-center">
                          <Target className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                          <p className="text-xs text-slate-500">转化</p>
                          <p className="font-semibold text-sm">{formatNumber(campaign.conversions)}</p>
                        </div>
                        <div className="bg-slate-50 rounded-lg p-3 text-center">
                          <TrendingUp className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                          <p className="text-xs text-slate-500">CTR</p>
                          <p className="font-semibold text-sm">{campaign.ctr}%</p>
                        </div>
                      </div>

                      {/* Budget Progress */}
                      <div className="mb-4">
                        <div className="flex items-center justify-between text-sm mb-1">
                          <span className="text-slate-500">预算消耗</span>
                          <span className="font-medium">{formatCurrency(campaign.spent)} / {formatCurrency(campaign.budget)}</span>
                        </div>
                        <Progress value={(campaign.spent / campaign.budget) * 100} className="h-2" />
                      </div>

                      {/* Target Info */}
                      <div className="flex flex-wrap gap-2 mb-4">
                        <Badge variant="outline" className="text-xs">
                          <MapPin className="w-3 h-3 mr-1" />
                          {campaign.targetAudience.locations.slice(0, 2).join(', ')}
                          {campaign.targetAudience.locations.length > 2 && ` +${campaign.targetAudience.locations.length - 2}`}
                        </Badge>
                        <Badge variant="outline" className="text-xs">
                          <Users className="w-3 h-3 mr-1" />
                          {campaign.targetAudience.ageRange}
                        </Badge>
                        <Badge variant="outline" className="text-xs">
                          <Globe className="w-3 h-3 mr-1" />
                          {campaign.platforms.slice(0, 2).join(', ')}
                        </Badge>
                      </div>

                      {/* Actions */}
                      <div className="flex gap-2">
                        <Button variant="default" size="sm" className="flex-1">
                          查看详情
                        </Button>
                        {campaign.status === 'active' ? (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleCampaignAction(campaign, 'pause')}
                          >
                            <Pause className="w-4 h-4" />
                          </Button>
                        ) : campaign.status === 'paused' ? (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleCampaignAction(campaign, 'resume')}
                          >
                            <Play className="w-4 h-4" />
                          </Button>
                        ) : null}
                      </div>
                    </div>
                  </GlassCard>
                ))}
              </div>

              {/* Create New Campaign Card */}
              <GlassCard className="border-dashed border-2 border-slate-300">
                <CardContent className="flex flex-col items-center justify-center py-12">
                  <div className="w-16 h-16 bg-gradient-to-r from-indigo-500 to-purple-500 rounded-2xl flex items-center justify-center mb-4 shadow-lg">
                    <Plus className="w-8 h-8 text-white" />
                  </div>
                  <h3 className="text-lg font-semibold text-slate-900">创建新推广活动</h3>
                  <p className="text-sm text-slate-500 mt-1 mb-4">开始精准投放，触达目标用户</p>
                  <Button className="bg-gradient-to-r from-indigo-600 to-purple-600">
                    <Megaphone className="w-4 h-4 mr-2" />
                    创建活动
                  </Button>
                </CardContent>
              </GlassCard>
            </TabsContent>

            {/* Audience Tab */}
            <TabsContent value="audience" className="space-y-6">
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {demoAudienceSegments.map((segment, idx) => (
                  <GlassCard key={segment.id} delay={idx * 0.05}>
                    <CardContent className="p-5">
                      <div className="flex items-center gap-3 mb-3">
                        <div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-indigo-500 rounded-xl flex items-center justify-center">
                          <Users className="w-5 h-5 text-white" />
                        </div>
                        <div>
                          <h3 className="font-semibold text-slate-900">{segment.name}</h3>
                          <p className="text-xs text-slate-500">{formatNumber(segment.size)} 人</p>
                        </div>
                      </div>
                      <p className="text-sm text-slate-600 mb-3">{segment.description}</p>

                      <div className="space-y-2 mb-4">
                        <div className="flex items-center justify-between text-sm">
                          <span className="text-slate-500">CTR</span>
                          <span className="font-semibold">{segment.performance.ctr}%</span>
                        </div>
                        <div className="flex items-center justify-between text-sm">
                          <span className="text-slate-500">转化率</span>
                          <span className="font-semibold">{segment.performance.conversionRate}%</span>
                        </div>
                        <div className="flex items-center justify-between text-sm">
                          <span className="text-slate-500">CPA</span>
                          <span className="font-semibold">${segment.performance.cpa}</span>
                        </div>
                      </div>

                      <div className="flex flex-wrap gap-1">
                        {segment.interests.slice(0, 3).map((interest, i) => (
                          <Badge key={i} variant="secondary" className="text-xs">
                            {interest}
                          </Badge>
                        ))}
                      </div>
                    </CardContent>
                  </GlassCard>
                ))}
              </div>
            </TabsContent>

            {/* Creatives Tab */}
            <TabsContent value="creatives" className="space-y-6">
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {demoCampaigns.flatMap(c => c.creatives).map((creative, idx) => (
                  <GlassCard key={creative.id} delay={idx * 0.05}>
                    <div className="aspect-video bg-gradient-to-br from-slate-100 to-slate-200 flex items-center justify-center">
                      {creative.type === 'video' ? (
                        <Video className="w-12 h-12 text-slate-400" />
                      ) : creative.type === 'image' ? (
                        <ImageIcon className="w-12 h-12 text-slate-400" />
                      ) : (
                        <Layout className="w-12 h-12 text-slate-400" />
                      )}
                    </div>
                    <CardContent className="p-4">
                      <div className="flex items-center gap-2 mb-2">
                        <Badge variant="outline" className="text-xs">
                          {creative.type === 'video' ? '视频' : creative.type === 'image' ? '图片' : '轮播'}
                        </Badge>
                        <Badge className={creative.status === 'active' ? 'bg-green-100 text-green-700' : 'bg-amber-100 text-amber-700'}>
                          {creative.status === 'active' ? '投放中' : '已暂停'}
                        </Badge>
                      </div>
                      <h4 className="font-semibold text-slate-900 mb-1">{creative.name}</h4>
                      <p className="text-sm text-slate-600 line-clamp-2 mb-3">{creative.headline}</p>

                      <div className="grid grid-cols-3 gap-2 text-center text-xs">
                        <div className="bg-slate-50 rounded p-2">
                          <p className="font-semibold">{formatNumber(creative.impressions)}</p>
                          <p className="text-slate-500">展示</p>
                        </div>
                        <div className="bg-slate-50 rounded p-2">
                          <p className="font-semibold">{creative.ctr}%</p>
                          <p className="text-slate-500">CTR</p>
                        </div>
                        <div className="bg-slate-50 rounded p-2">
                          <p className="font-semibold">{formatCurrency(creative.spend)}</p>
                          <p className="text-slate-500">消耗</p>
                        </div>
                      </div>
                    </CardContent>
                  </GlassCard>
                ))}
              </div>
            </TabsContent>

            {/* Analytics Tab */}
            <TabsContent value="analytics" className="space-y-6">
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                <GlassCard>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <BarChart3 className="w-5 h-5" />
                      投放趋势
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="h-64 flex items-end justify-between gap-2">
                      {[65, 78, 52, 89, 95, 72, 88, 91, 85, 96, 102, 110].map((height, i) => (
                        <div key={i} className="flex-1 flex flex-col items-center gap-1">
                          <div
                            className="w-full bg-gradient-to-t from-indigo-500 to-purple-500 rounded-t"
                            style={{ height: `${height * 1.5}px` }}
                          />
                          <span className="text-xs text-slate-400">{i + 1}月</span>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </GlassCard>

                <GlassCard>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <PieChart className="w-5 h-5" />
                      平台分布
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      {[
                        { platform: 'Web', percentage: 45, color: 'bg-indigo-500' },
                        { platform: 'Mobile App', percentage: 30, color: 'bg-purple-500' },
                        { platform: 'Telegram', percentage: 15, color: 'bg-blue-500' },
                        { platform: 'Twitter', percentage: 10, color: 'bg-cyan-500' },
                      ].map((item) => (
                        <div key={item.platform}>
                          <div className="flex items-center justify-between text-sm mb-1">
                            <span>{item.platform}</span>
                            <span className="font-semibold">{item.percentage}%</span>
                          </div>
                          <div className="h-2 bg-slate-100 rounded-full overflow-hidden">
                            <div className={`h-full ${item.color} rounded-full`} style={{ width: `${item.percentage}%` }} />
                          </div>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </GlassCard>
              </div>
            </TabsContent>
          </Tabs>
        </FadeIn>
      </div>
    </div>
  );
}
