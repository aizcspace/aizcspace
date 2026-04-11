import { Link } from 'react-router-dom';
import { useEffect, useRef, useState } from 'react';
import {
  Megaphone,
  Target,
  TrendingUp,
  Users,
  ArrowRight,
  Zap,
  Rocket,
  Globe,
  Star,
  Award,
  BookOpen,
  FileText,
  Play,
  BarChart3,
  Eye,
  MousePointer,
  Wallet,
  Calendar,
  CheckCircle,
  Clock,
  AlertCircle,
  BarChart2,
  PieChart,
  LineChart,
  Filter,
  Search,
  ChevronDown,
  MoreHorizontal,
  Share2,
  Copy,
  ExternalLink,
  Image as ImageIcon,
  Video,
  Layers,
  MapPin,
  Smartphone,
  Monitor
} from 'lucide-react';
import { Card, CardContent, CardHeader } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { Input } from '../components/ui/input';
import { useLanguage } from '../context/LanguageContext';
import { Progress } from '../components/ui/progress';
import { Tabs, TabsList, TabsTrigger } from '../components/ui/tabs';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../components/ui/select';

// 粒子背景组件
const ParticleBackground = () => {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    let animationId: number;
    let particles: Array<{
      x: number;
      y: number;
      vx: number;
      vy: number;
      size: number;
      opacity: number;
      color: string;
    }> = [];

    const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4', '#f97316'];

    const resize = () => {
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;
    };

    const createParticles = () => {
      particles = [];
      const count = Math.min(40, Math.floor(window.innerWidth / 40));
      for (let i = 0; i < count; i++) {
        particles.push({
          x: Math.random() * canvas.width,
          y: Math.random() * canvas.height,
          vx: (Math.random() - 0.5) * 0.3,
          vy: (Math.random() - 0.5) * 0.3,
          size: Math.random() * 2 + 1,
          opacity: Math.random() * 0.4 + 0.1,
          color: colors[Math.floor(Math.random() * colors.length)]
        });
      }
    };

    const draw = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height);

      particles.forEach((p, i) => {
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        ctx.fillStyle = p.color;
        ctx.globalAlpha = p.opacity;
        ctx.fill();
        ctx.globalAlpha = 1;

        particles.slice(i + 1).forEach((p2) => {
          const dx = p.x - p2.x;
          const dy = p.y - p2.y;
          const dist = Math.sqrt(dx * dx + dy * dy);
          if (dist < 120) {
            ctx.beginPath();
            ctx.moveTo(p.x, p.y);
            ctx.lineTo(p2.x, p2.y);
            ctx.strokeStyle = `rgba(59, 130, 246, ${0.08 * (1 - dist / 120)})`;
            ctx.stroke();
          }
        });

        p.x += p.vx;
        p.y += p.vy;

        if (p.x < 0 || p.x > canvas.width) p.vx *= -1;
        if (p.y < 0 || p.y > canvas.height) p.vy *= -1;
      });

      animationId = requestAnimationFrame(draw);
    };

    resize();
    createParticles();
    draw();

    window.addEventListener('resize', () => {
      resize();
      createParticles();
    });

    return () => cancelAnimationFrame(animationId);
  }, []);

  return (
    <canvas
      ref={canvasRef}
      className="fixed inset-0 pointer-events-none z-0"
      style={{ background: 'linear-gradient(135deg, #020617 0%, #0f172a 50%, #1e1b4b 100%)' }}
    />
  );
};

// 滚动动画 Hook
const useScrollAnimation = () => {
  const [visibleSections, setVisibleSections] = useState<Set<string>>(new Set());

  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            setVisibleSections((prev) => new Set(prev).add(entry.target.id));
          }
        });
      },
      { threshold: 0.1, rootMargin: '0px 0px -50px 0px' }
    );

    document.querySelectorAll('[data-animate]').forEach((el) => {
      observer.observe(el);
    });

    return () => observer.disconnect();
  }, []);

  return visibleSections;
};

// 广告活动类型
interface AdCampaign {
  id: string;
  name: string;
  status: 'active' | 'paused' | 'scheduled' | 'completed';
  type: 'video' | 'image' | 'carousel';
  budget: number;
  spent: number;
  impressions: number;
  clicks: number;
  conversions: number;
  ctr: number;
  cpc: number;
  roas: number;
  startDate: string;
  endDate: string;
  targetAudience: {
    age: string;
    gender: string;
    location: string[];
    interests: string[];
  };
  platforms: string[];
  creative: {
    title: string;
    description: string;
    images?: string[];
    videoUrl?: string;
    cta: string;
  };
  dailyStats: {
    date: string;
    impressions: number;
    clicks: number;
    spent: number;
  }[];
}

// 演示数据 - 广告活动
const demoCampaigns: AdCampaign[] = [
  {
    id: 'camp-001',
    name: 'AI Model Launch Campaign',
    status: 'active',
    type: 'video',
    budget: 50000,
    spent: 32450,
    impressions: 2450000,
    clicks: 85750,
    conversions: 3420,
    ctr: 3.5,
    cpc: 0.38,
    roas: 4.2,
    startDate: '2026-03-01',
    endDate: '2026-04-30',
    targetAudience: {
      age: '25-45',
      gender: 'All',
      location: ['US', 'CA', 'UK', 'DE', 'SG'],
      interests: ['AI', 'Machine Learning', 'Blockchain', 'Trading']
    },
    platforms: ['YouTube', 'Twitter', 'LinkedIn'],
    creative: {
      title: 'Unleash AI Trading Power',
      description: 'Experience the next generation of AI-powered quantitative trading with AIZC',
      videoUrl: 'https://cdn.aizcspace.com/promo/ai-trading.mp4',
      cta: 'Start Free Trial'
    },
    dailyStats: [
      { date: '2026-04-01', impressions: 82000, clicks: 2870, spent: 1085 },
      { date: '2026-04-02', impressions: 78000, clicks: 2730, spent: 1035 },
      { date: '2026-04-03', impressions: 95000, clicks: 3325, spent: 1265 },
      { date: '2026-04-04', impressions: 88000, clicks: 3080, spent: 1170 },
      { date: '2026-04-05', impressions: 92000, clicks: 3220, spent: 1225 },
    ]
  },
  {
    id: 'camp-002',
    name: 'Miner Center Promotion',
    status: 'active',
    type: 'carousel',
    budget: 30000,
    spent: 18750,
    impressions: 1580000,
    clicks: 47400,
    conversions: 1896,
    ctr: 3.0,
    cpc: 0.40,
    roas: 3.8,
    startDate: '2026-03-15',
    endDate: '2026-05-15',
    targetAudience: {
      age: '28-50',
      gender: 'All',
      location: ['CN', 'JP', 'KR', 'VN', 'TH'],
      interests: ['Crypto Mining', 'GPU Computing', 'DeFi', 'Passive Income']
    },
    platforms: ['WeChat', 'Weibo', 'Bilibili'],
    creative: {
      title: 'Maximize Your GPU Returns',
      description: 'Join the AI computing revolution and earn passive income',
      images: ['https://cdn.aizcspace.com/promo/miner-1.jpg', 'https://cdn.aizcspace.com/promo/miner-2.jpg'],
      cta: 'Become a Miner'
    },
    dailyStats: [
      { date: '2026-04-01', impressions: 53000, clicks: 1590, spent: 625 },
      { date: '2026-04-02', impressions: 48000, clicks: 1440, spent: 565 },
      { date: '2026-04-03', impressions: 62000, clicks: 1860, spent: 730 },
      { date: '2026-04-04', impressions: 58000, clicks: 1740, spent: 680 },
      { date: '2026-04-05', impressions: 55000, clicks: 1650, spent: 650 },
    ]
  },
  {
    id: 'camp-003',
    name: 'DEX Trading Contest',
    status: 'scheduled',
    type: 'image',
    budget: 80000,
    spent: 0,
    impressions: 0,
    clicks: 0,
    conversions: 0,
    ctr: 0,
    cpc: 0,
    roas: 0,
    startDate: '2026-04-15',
    endDate: '2026-05-31',
    targetAudience: {
      age: '22-40',
      gender: 'All',
      location: ['Global'],
      interests: ['Trading', 'DEX', 'Perpetual Contracts', 'Competition']
    },
    platforms: ['Twitter', 'Discord', 'Telegram', 'Reddit'],
    creative: {
      title: '$100K Trading Competition',
      description: 'Trade perpetual contracts and win from a $100,000 prize pool',
      images: ['https://cdn.aizcspace.com/promo/dex-contest.jpg'],
      cta: 'Register Now'
    },
    dailyStats: []
  },
  {
    id: 'camp-004',
    name: 'Talent Marketplace Launch',
    status: 'active',
    type: 'video',
    budget: 25000,
    spent: 14200,
    impressions: 890000,
    clicks: 26700,
    conversions: 1068,
    ctr: 3.0,
    cpc: 0.53,
    roas: 3.2,
    startDate: '2026-02-20',
    endDate: '2026-04-20',
    targetAudience: {
      age: '22-35',
      gender: 'All',
      location: ['IN', 'PH', 'UA', 'PL', 'BR'],
      interests: ['Freelancing', 'Web3', 'Remote Work', 'Tech Jobs']
    },
    platforms: ['LinkedIn', 'Instagram', 'TikTok'],
    creative: {
      title: 'Find Top AI Talent',
      description: 'Connect with world-class AI developers and researchers',
      videoUrl: 'https://cdn.aizcspace.com/promo/talent.mp4',
      cta: 'Post a Job'
    },
    dailyStats: [
      { date: '2026-04-01', impressions: 30000, clicks: 900, spent: 470 },
      { date: '2026-04-02', impressions: 28000, clicks: 840, spent: 440 },
      { date: '2026-04-03', impressions: 35000, clicks: 1050, spent: 550 },
      { date: '2026-04-04', impressions: 32000, clicks: 960, spent: 500 },
      { date: '2026-04-05', impressions: 31000, clicks: 930, spent: 485 },
    ]
  },
  {
    id: 'camp-005',
    name: 'AIZC Workspace Beta',
    status: 'paused',
    type: 'image',
    budget: 15000,
    spent: 12500,
    impressions: 625000,
    clicks: 15625,
    conversions: 625,
    ctr: 2.5,
    cpc: 0.80,
    roas: 2.8,
    startDate: '2026-01-10',
    endDate: '2026-03-10',
    targetAudience: {
      age: '24-42',
      gender: 'All',
      location: ['US', 'CA', 'AU', 'NZ'],
      interests: ['AI Tools', 'Productivity', 'Workflow Automation', 'Development']
    },
    platforms: ['Product Hunt', 'Hacker News', 'GitHub'],
    creative: {
      title: 'Your AI Command Center',
      description: 'Build, deploy, and monetize AI agents in one unified workspace',
      images: ['https://cdn.aizcspace.com/promo/aizc-beta.jpg'],
      cta: 'Join Beta'
    },
    dailyStats: [
      { date: '2026-04-01', impressions: 0, clicks: 0, spent: 0 },
      { date: '2026-04-02', impressions: 0, clicks: 0, spent: 0 },
      { date: '2026-04-03', impressions: 0, clicks: 0, spent: 0 },
    ]
  },
  {
    id: 'camp-006',
    name: 'AIT Token Awareness',
    status: 'completed',
    type: 'carousel',
    budget: 45000,
    spent: 45000,
    impressions: 3200000,
    clicks: 96000,
    conversions: 3840,
    ctr: 3.0,
    cpc: 0.47,
    roas: 3.5,
    startDate: '2026-01-01',
    endDate: '2026-03-01',
    targetAudience: {
      age: '20-50',
      gender: 'All',
      location: ['Global'],
      interests: ['Cryptocurrency', 'AI Tokens', 'DeFi', 'Staking']
    },
    platforms: ['CoinGecko', 'CoinMarketCap', 'Crypto Twitter'],
    creative: {
      title: 'AIT: The Fuel of AI Economy',
      description: 'Stake AIT to access premium AI services and earn rewards',
      images: ['https://cdn.aizcspace.com/promo/ait-1.jpg', 'https://cdn.aizcspace.com/promo/ait-2.jpg', 'https://cdn.aizcspace.com/promo/ait-3.jpg'],
      cta: 'Buy AIT'
    },
    dailyStats: [
      { date: '2026-04-01', impressions: 0, clicks: 0, spent: 0 },
      { date: '2026-04-02', impressions: 0, clicks: 0, spent: 0 },
      { date: '2026-04-03', impressions: 0, clicks: 0, spent: 0 },
    ]
  }
];

// 格式化数字
const formatNumber = (num: number) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M';
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K';
  }
  return num.toString();
};

// 格式化货币
const formatCurrency = (num: number) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(num);
};

// 状态徽章
const StatusBadge = ({ status, isZh }: { status: string; isZh: boolean }) => {
  const statusConfig = {
    active: {
      color: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30',
      icon: CheckCircle,
      label: isZh ? '投放中' : 'Active'
    },
    paused: {
      color: 'bg-amber-500/20 text-amber-400 border-amber-500/30',
      icon: Clock,
      label: isZh ? '已暂停' : 'Paused'
    },
    scheduled: {
      color: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
      icon: Calendar,
      label: isZh ? '待投放' : 'Scheduled'
    },
    completed: {
      color: 'bg-slate-500/20 text-slate-400 border-slate-500/30',
      icon: CheckCircle,
      label: isZh ? '已完成' : 'Completed'
    }
  };

  const config = statusConfig[status as keyof typeof statusConfig] || statusConfig.active;
  const Icon = config.icon;

  return (
    <Badge className={`${config.color} border flex items-center gap-1`}>
      <Icon className="w-3 h-3" />
      {config.label}
    </Badge>
  );
};

// 创意类型图标
const CreativeTypeIcon = ({ type }: { type: string }) => {
  switch (type) {
    case 'video':
      return <Video className="w-4 h-4" />;
    case 'carousel':
      return <Layers className="w-4 h-4" />;
    default:
      return <ImageIcon className="w-4 h-4" />;
  }
};

// 平台图标
const PlatformIcon = ({ platform }: { platform: string }) => {
  const platformLower = platform.toLowerCase();
  if (platformLower.includes('youtube')) return <Play className="w-4 h-4" />;
  if (platformLower.includes('twitter')) return <ExternalLink className="w-4 h-4" />;
  if (platformLower.includes('mobile')) return <Smartphone className="w-4 h-4" />;
  if (platformLower.includes('desktop')) return <Monitor className="w-4 h-4" />;
  return <Globe className="w-4 h-4" />;
};

// 广告活动卡片
const CampaignCard = ({ campaign, isZh, index, visible }: { campaign: AdCampaign; isZh: boolean; index: number; visible: boolean }) => {
  const progress = (campaign.spent / campaign.budget) * 100;

  return (
    <Card
      className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
        visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
      }`}
      style={{ transitionDelay: `${index * 100}ms` }}
    >
      {/* 渐变背景 */}
      <div className="absolute inset-0 bg-gradient-to-br from-orange-500/5 via-red-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />

      <CardHeader className="p-4 pb-0">
        <div className="flex items-start justify-between gap-3">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 mb-2">
              <StatusBadge status={campaign.status} isZh={isZh} />
              <div className="flex items-center gap-1 text-xs text-slate-400">
                <CreativeTypeIcon type={campaign.type} />
                <span className="capitalize">{campaign.type}</span>
              </div>
            </div>
            <h3 className="text-lg font-bold text-white truncate group-hover:text-orange-400 transition-colors">
              {campaign.name}
            </h3>
            <p className="text-sm text-slate-400 line-clamp-2 mt-1">
              {campaign.creative.description}
            </p>
          </div>
          <Button variant="ghost" size="icon" className="h-8 w-8 text-slate-400 hover:text-white shrink-0">
            <MoreHorizontal className="w-4 h-4" />
          </Button>
        </div>
      </CardHeader>

      <CardContent className="p-4 pt-4">
        {/* 预算进度 */}
        <div className="mb-4">
          <div className="flex justify-between text-sm mb-2">
            <span className="text-slate-400">{isZh ? '预算使用' : 'Budget Used'}</span>
            <span className="text-white font-medium">
              {formatCurrency(campaign.spent)} / {formatCurrency(campaign.budget)}
            </span>
          </div>
          <Progress value={progress} className="h-2" />
          <div className="flex justify-between text-xs mt-1">
            <span className="text-slate-500">{progress.toFixed(1)}%</span>
            <span className="text-slate-500">{isZh ? '剩余' : 'Left'}: {formatCurrency(campaign.budget - campaign.spent)}</span>
          </div>
        </div>

        {/* 核心指标 */}
        <div className="grid grid-cols-2 gap-3 mb-4">
          <div className="bg-slate-800/50 rounded-lg p-3">
            <div className="flex items-center gap-2 text-slate-400 text-xs mb-1">
              <Eye className="w-3 h-3" />
              {isZh ? '展示次数' : 'Impressions'}
            </div>
            <div className="text-white font-bold">{formatNumber(campaign.impressions)}</div>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-3">
            <div className="flex items-center gap-2 text-slate-400 text-xs mb-1">
              <MousePointer className="w-3 h-3" />
              {isZh ? '点击次数' : 'Clicks'}
            </div>
            <div className="text-white font-bold">{formatNumber(campaign.clicks)}</div>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-3">
            <div className="flex items-center gap-2 text-slate-400 text-xs mb-1">
              <TrendingUp className="w-3 h-3" />
              CTR
            </div>
            <div className={`font-bold ${campaign.ctr >= 3 ? 'text-emerald-400' : 'text-white'}`}>
              {campaign.ctr.toFixed(2)}%
            </div>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-3">
            <div className="flex items-center gap-2 text-slate-400 text-xs mb-1">
              <Zap className="w-3 h-3" />
              {isZh ? '转化率' : 'Conv. Rate'}
            </div>
            <div className="text-white font-bold">
              {campaign.clicks > 0 ? ((campaign.conversions / campaign.clicks) * 100).toFixed(2) : 0}%
            </div>
          </div>
        </div>

        {/* 投放平台 */}
        <div className="flex items-center gap-2 mb-3">
          {campaign.platforms.slice(0, 4).map((platform, i) => (
            <div
              key={i}
              className="w-8 h-8 rounded-lg bg-slate-800 flex items-center justify-center text-slate-400 hover:bg-slate-700 hover:text-white transition-colors"
              title={platform}
            >
              <PlatformIcon platform={platform} />
            </div>
          ))}
          {campaign.platforms.length > 4 && (
            <div className="w-8 h-8 rounded-lg bg-slate-800 flex items-center justify-center text-xs text-slate-400">
              +{campaign.platforms.length - 4}
            </div>
          )}
        </div>

        {/* 日期范围 */}
        <div className="flex items-center gap-2 text-xs text-slate-500 mb-4">
          <Calendar className="w-3 h-3" />
          <span>{campaign.startDate}</span>
          <span>→</span>
          <span>{campaign.endDate}</span>
        </div>

        {/* CTA按钮 */}
        <div className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            className="flex-1 border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white"
          >
            <BarChart2 className="w-4 h-4 mr-1" />
            {isZh ? '查看报告' : 'View Report'}
          </Button>
          <Button
            size="sm"
            className="flex-1 bg-gradient-to-r from-orange-500 to-red-500 hover:from-orange-600 hover:to-red-600 text-white"
          >
            <ExternalLink className="w-4 h-4 mr-1" />
            {isZh ? '管理' : 'Manage'}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
};

// 性能图表组件
const PerformanceChart = ({ isZh }: { isZh: boolean }) => {
  const data = [
    { label: 'Mon', impressions: 65, clicks: 40, conversions: 25 },
    { label: 'Tue', impressions: 80, clicks: 55, conversions: 35 },
    { label: 'Wed', impressions: 90, clicks: 65, conversions: 40 },
    { label: 'Thu', impressions: 75, clicks: 50, conversions: 30 },
    { label: 'Fri', impressions: 85, clicks: 60, conversions: 38 },
    { label: 'Sat', impressions: 95, clicks: 70, conversions: 45 },
    { label: 'Sun', impressions: 100, clicks: 75, conversions: 50 },
  ];

  return (
    <Card className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50">
      <CardHeader className="p-4">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-lg font-bold text-white">
              {isZh ? '投放效果趋势' : 'Campaign Performance'}
            </h3>
            <p className="text-sm text-slate-400">
              {isZh ? '过去7天数据' : 'Last 7 days'}
            </p>
          </div>
          <Select defaultValue="impressions">
            <SelectTrigger className="w-[140px] bg-slate-800 border-slate-600">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="impressions">{isZh ? '展示' : 'Impressions'}</SelectItem>
              <SelectItem value="clicks">{isZh ? '点击' : 'Clicks'}</SelectItem>
              <SelectItem value="conversions">{isZh ? '转化' : 'Conversions'}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </CardHeader>
      <CardContent className="p-4 pt-0">
        <div className="h-48 flex items-end gap-3">
          {data.map((item, index) => (
            <div key={index} className="flex-1 flex flex-col items-center gap-2">
              <div className="w-full flex flex-col gap-1">
                <div
                  className="w-full bg-blue-500/30 rounded-t hover:bg-blue-500/50 transition-colors"
                  style={{ height: `${item.impressions * 1.5}px` }}
                />
                <div
                  className="w-full bg-orange-500/50 rounded-t hover:bg-orange-500/70 transition-colors"
                  style={{ height: `${item.clicks * 1.5}px` }}
                />
              </div>
              <span className="text-xs text-slate-500">{item.label}</span>
            </div>
          ))}
        </div>
        <div className="flex items-center justify-center gap-6 mt-4">
          <div className="flex items-center gap-2">
            <div className="w-3 h-3 bg-blue-500/50 rounded" />
            <span className="text-xs text-slate-400">{isZh ? '展示' : 'Impressions'}</span>
          </div>
          <div className="flex items-center gap-2">
            <div className="w-3 h-3 bg-orange-500/50 rounded" />
            <span className="text-xs text-slate-400">{isZh ? '点击' : 'Clicks'}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
};

// 受众分析组件
const AudienceInsights = ({ isZh }: { isZh: boolean }) => {
  const demographics = [
    { label: isZh ? '18-24岁' : '18-24', value: 25, color: 'bg-blue-500' },
    { label: isZh ? '25-34岁' : '25-34', value: 35, color: 'bg-purple-500' },
    { label: isZh ? '35-44岁' : '35-44', value: 25, color: 'bg-pink-500' },
    { label: isZh ? '45+岁' : '45+', value: 15, color: 'bg-orange-500' },
  ];

  const interests = [
    { name: 'AI & ML', score: 92 },
    { name: 'Blockchain', score: 88 },
    { name: 'Trading', score: 85 },
    { name: 'DeFi', score: 78 },
    { name: 'Web3', score: 75 },
  ];

  return (
    <Card className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50">
      <CardHeader className="p-4">
        <h3 className="text-lg font-bold text-white">
          {isZh ? '受众洞察' : 'Audience Insights'}
        </h3>
        <p className="text-sm text-slate-400">
          {isZh ? '了解您的目标受众' : 'Understand your target audience'}
        </p>
      </CardHeader>
      <CardContent className="p-4 pt-0">
        {/* 年龄分布 */}
        <div className="mb-6">
          <h4 className="text-sm font-medium text-slate-300 mb-3">
            {isZh ? '年龄分布' : 'Age Distribution'}
          </h4>
          <div className="flex gap-2 h-4 rounded-full overflow-hidden">
            {demographics.map((demo, index) => (
              <div
                key={index}
                className={`${demo.color} hover:opacity-80 transition-opacity`}
                style={{ width: `${demo.value}%` }}
                title={`${demo.label}: ${demo.value}%`}
              />
            ))}
          </div>
          <div className="flex flex-wrap gap-3 mt-3">
            {demographics.map((demo, index) => (
              <div key={index} className="flex items-center gap-1.5">
                <div className={`w-2 h-2 rounded-full ${demo.color}`} />
                <span className="text-xs text-slate-400">{demo.label}</span>
                <span className="text-xs text-white font-medium">{demo.value}%</span>
              </div>
            ))}
          </div>
        </div>

        {/* 兴趣标签 */}
        <div>
          <h4 className="text-sm font-medium text-slate-300 mb-3">
            {isZh ? '热门兴趣' : 'Top Interests'}
          </h4>
          <div className="space-y-2">
            {interests.map((interest, index) => (
              <div key={index} className="flex items-center gap-3">
                <span className="text-xs text-slate-400 w-20">{interest.name}</span>
                <div className="flex-1 h-2 bg-slate-800 rounded-full overflow-hidden">
                  <div
                    className="h-full bg-gradient-to-r from-orange-500 to-red-500 rounded-full"
                    style={{ width: `${interest.score}%` }}
                  />
                </div>
                <span className="text-xs text-white font-medium w-8 text-right">
                  {interest.score}
                </span>
              </div>
            ))}
          </div>
        </div>
      </CardContent>
    </Card>
  );
};

export function ProjectPromotionPreview() {
  const { isZh } = useLanguage();
  const visibleSections = useScrollAnimation();
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');

  // 筛选活动
  const filteredCampaigns = demoCampaigns.filter(campaign => {
    const matchesSearch = campaign.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         campaign.creative.description.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = statusFilter === 'all' || campaign.status === statusFilter;
    return matchesSearch && matchesStatus;
  });

  // 计算汇总数据
  const totalStats = demoCampaigns.reduce((acc, campaign) => ({
    budget: acc.budget + campaign.budget,
    spent: acc.spent + campaign.spent,
    impressions: acc.impressions + campaign.impressions,
    clicks: acc.clicks + campaign.clicks,
    conversions: acc.conversions + campaign.conversions,
  }), { budget: 0, spent: 0, impressions: 0, clicks: 0, conversions: 0 });

  const features = [
    {
      icon: Globe,
      title: isZh ? '社交媒体' : 'Social Media',
      desc: isZh ? '多平台社交媒体推广' : 'Multi-platform social media promotion',
      color: 'from-blue-500 to-cyan-500'
    },
    {
      icon: Users,
      title: isZh ? 'KOL合作' : 'KOL Collaboration',
      desc: isZh ? '与行业意见领袖合作' : 'Collaborate with industry leaders',
      color: 'from-green-500 to-emerald-500'
    },
    {
      icon: Target,
      title: isZh ? '精准投放' : 'Targeted Ads',
      desc: isZh ? '精准用户群体投放' : 'Targeted user group advertising',
      color: 'from-purple-500 to-pink-500'
    },
    {
      icon: Award,
      title: isZh ? '品牌建设' : 'Brand Building',
      desc: isZh ? '全方位品牌形象塑造' : 'Comprehensive brand image building',
      color: 'from-orange-500 to-red-500'
    }
  ];

  const channels = [
    { icon: Megaphone, title: isZh ? '社区推广' : 'Community', color: 'from-blue-500 to-cyan-500' },
    { icon: Star, title: isZh ? '媒体发布' : 'Media Release', color: 'from-green-500 to-emerald-500' },
    { icon: Zap, title: isZh ? '活动营销' : 'Event Marketing', color: 'from-purple-500 to-pink-500' },
    { icon: TrendingUp, title: isZh ? '增长黑客' : 'Growth Hacking', color: 'from-orange-500 to-red-500' }
  ];

  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <ParticleBackground />

      <div className="relative z-10 py-12 sm:py-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Header */}
          <div className="text-center mb-10 sm:mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-orange-500/10 border border-orange-500/20 mb-4 sm:mb-6">
              <Megaphone className="w-3 h-3 sm:w-4 sm:h-4 text-orange-400" />
              <span className="text-xs sm:text-sm text-orange-400">
                {isZh ? '项目推广' : 'Project Promotion'}
              </span>
            </div>
            <h1 className="text-2xl sm:text-4xl md:text-6xl font-bold text-white mb-4 sm:mb-6">
              {isZh ? '广告投放平台' : 'Ad Campaign Platform'}
            </h1>
            <p className="text-base sm:text-xl text-slate-400 max-w-3xl mx-auto px-2 sm:px-0">
              {isZh
                ? '专业的AI项目推广解决方案，精准触达目标受众，最大化广告投资回报率'
                : 'Professional AI project promotion solution with precise audience targeting and maximum ROI'}
            </p>

            {/* 文档和白皮书按钮 */}
            <div className="flex flex-col sm:flex-row flex-wrap items-center justify-center gap-3 sm:gap-4 mt-6 sm:mt-8 px-4 sm:px-0">
              <a href="#docs" className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-slate-800/80 border border-slate-700/50 text-slate-300 hover:bg-slate-700/80 hover:text-white transition-all">
                <BookOpen className="w-4 h-4 sm:w-5 sm:h-5" />
                {isZh ? '查看文档' : 'Documentation'}
              </a>
              <a href="#whitepaper" className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-slate-800/80 border border-slate-700/50 text-slate-300 hover:bg-slate-700/80 hover:text-white transition-all">
                <FileText className="w-4 h-4 sm:w-5 sm:h-5" />
                {isZh ? '白皮书' : 'Whitepaper'}
              </a>
            </div>
          </div>

          {/* KPI 统计卡片 */}
          <section id="stats" data-animate className="mb-10 sm:mb-16">
            <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
              {[
                {
                  icon: Wallet,
                  label: isZh ? '总预算' : 'Total Budget',
                  value: formatCurrency(totalStats.budget),
                  color: 'from-blue-500 to-cyan-500'
                },
                {
                  icon: TrendingUp,
                  label: isZh ? '已投放' : 'Total Spent',
                  value: formatCurrency(totalStats.spent),
                  color: 'from-orange-500 to-red-500'
                },
                {
                  icon: Eye,
                  label: isZh ? '总展示' : 'Total Impressions',
                  value: formatNumber(totalStats.impressions),
                  color: 'from-purple-500 to-pink-500'
                },
                {
                  icon: MousePointer,
                  label: isZh ? '总点击' : 'Total Clicks',
                  value: formatNumber(totalStats.clicks),
                  color: 'from-green-500 to-emerald-500'
                }
              ].map((stat, index) => (
                <Card
                  key={index}
                  className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 ${
                    visibleSections.has('stats') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <CardContent className="p-3 sm:p-4">
                    <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-gradient-to-br ${stat.color} p-1.5 sm:p-2 mb-2 sm:mb-3`}>
                      <stat.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                    </div>
                    <div className="text-lg sm:text-2xl font-bold text-white mb-0.5 sm:mb-1 truncate">{stat.value}</div>
                    <div className="text-xs sm:text-sm text-slate-400">{stat.label}</div>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* 广告活动列表 */}
          <section id="campaigns" data-animate className="mb-12 sm:mb-16">
            <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 mb-6 sm:mb-8 px-2 sm:px-0">
              <div>
                <Badge className="bg-orange-500/20 text-orange-400 border-orange-500/30 mb-2 sm:mb-3 text-xs sm:text-sm">
                  {isZh ? '广告活动' : 'Ad Campaigns'}
                </Badge>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                  {isZh ? '我的广告活动' : 'My Campaigns'}
                </h2>
              </div>
              <div className="flex flex-col sm:flex-row gap-2 sm:gap-3">
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                  <Input
                    placeholder={isZh ? '搜索活动...' : 'Search campaigns...'}
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-10 w-full sm:w-64 bg-slate-800/50 border-slate-700 text-sm sm:text-base"
                  />
                </div>
                <Select value={statusFilter} onValueChange={setStatusFilter}>
                  <SelectTrigger className="w-full sm:w-40 bg-slate-800/50 border-slate-700 text-sm sm:text-base">
                    <Filter className="w-4 h-4 mr-2" />
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{isZh ? '全部状态' : 'All Status'}</SelectItem>
                    <SelectItem value="active">{isZh ? '投放中' : 'Active'}</SelectItem>
                    <SelectItem value="paused">{isZh ? '已暂停' : 'Paused'}</SelectItem>
                    <SelectItem value="scheduled">{isZh ? '待投放' : 'Scheduled'}</SelectItem>
                    <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
                  </SelectContent>
                </Select>
                <Button className="bg-gradient-to-r from-orange-500 to-red-500 hover:from-orange-600 hover:to-red-600 text-white text-sm sm:text-base">
                  <Rocket className="w-4 h-4 mr-2" />
                  {isZh ? '新建活动' : 'New Campaign'}
                </Button>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4 sm:gap-6">
              {filteredCampaigns.map((campaign, index) => (
                <CampaignCard
                  key={campaign.id}
                  campaign={campaign}
                  isZh={isZh}
                  index={index}
                  visible={visibleSections.has('campaigns')}
                />
              ))}
            </div>

            {filteredCampaigns.length === 0 && (
              <div className="text-center py-16">
                <AlertCircle className="w-12 h-12 text-slate-500 mx-auto mb-4" />
                <p className="text-slate-400">{isZh ? '未找到符合条件的广告活动' : 'No campaigns found'}</p>
              </div>
            )}
          </section>

          {/* 分析和洞察 */}
          <section id="analytics" data-animate className="mb-12 sm:mb-16 px-2 sm:px-0">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6 sm:mb-8">
              <div>
                <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-2 sm:mb-3 text-xs sm:text-sm">
                  {isZh ? '数据分析' : 'Analytics'}
                </Badge>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                  {isZh ? '投放洞察' : 'Campaign Insights'}
                </h2>
              </div>
              <Tabs defaultValue="7d" className="w-full sm:w-auto">
                <TabsList className="bg-slate-800 w-full sm:w-auto">
                  <TabsTrigger value="24h" className="text-xs sm:text-sm flex-1 sm:flex-none">24h</TabsTrigger>
                  <TabsTrigger value="7d" className="text-xs sm:text-sm flex-1 sm:flex-none">7d</TabsTrigger>
                  <TabsTrigger value="30d" className="text-xs sm:text-sm flex-1 sm:flex-none">30d</TabsTrigger>
                  <TabsTrigger value="90d" className="text-xs sm:text-sm flex-1 sm:flex-none">90d</TabsTrigger>
                </TabsList>
              </Tabs>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-4 sm:gap-6">
              <div className="lg:col-span-2">
                <PerformanceChart isZh={isZh} />
              </div>
              <div>
                <AudienceInsights isZh={isZh} />
              </div>
            </div>
          </section>

          {/* 推广服务特性 */}
          <section id="features" data-animate className="mb-12 sm:mb-16 px-2 sm:px-0">
            <div className="text-center mb-8 sm:mb-12">
              <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                {isZh ? '推广服务' : 'Promotion Services'}
              </Badge>
              <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                {isZh ? '全方位推广方案' : 'Comprehensive Promotion Solutions'}
              </h2>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
              {features.map((feature, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('features') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${feature.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-4 sm:p-6">
                    <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-xl bg-gradient-to-br ${feature.color} p-2.5 sm:p-3 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <feature.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                    </div>
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2 group-hover:text-orange-400 transition-colors">{feature.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* 推广渠道 */}
          <section id="channels" data-animate className="mb-12 sm:mb-16 px-2 sm:px-0">
            <div className="text-center mb-8 sm:mb-12">
              <Badge className="bg-orange-500/20 text-orange-400 border-orange-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                {isZh ? '推广渠道' : 'Promotion Channels'}
              </Badge>
              <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                {isZh ? '多渠道覆盖' : 'Multi-Channel Coverage'}
              </h2>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
              {channels.map((channel, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('channels') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${channel.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-4 sm:p-6 text-center">
                    <div className={`w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br ${channel.color} p-3 sm:p-4 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <channel.icon className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                    </div>
                    <h3 className="text-base sm:text-lg font-bold text-white group-hover:text-orange-400 transition-colors">{channel.title}</h3>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* CTA */}
          <section className="text-center px-2 sm:px-0">
            <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-orange-500/10 via-red-500/10 to-pink-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-orange-500/5 to-red-500/5" />
              <div className="absolute top-0 right-0 w-32 sm:w-64 h-32 sm:h-64 bg-orange-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-32 sm:w-64 h-32 sm:h-64 bg-red-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-orange-500 to-red-500 flex items-center justify-center mb-4 sm:mb-6">
                  <Rocket className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                </div>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white mb-3 sm:mb-4">
                  {isZh ? '开始您的推广之旅' : 'Start Your Promotion Journey'}
                </h2>
                <p className="text-sm sm:text-base text-slate-400 mb-6 sm:mb-8 max-w-2xl mx-auto px-2 sm:px-0">
                  {isZh ? '创建您的第一个广告活动，让千万用户发现您的AI项目' : 'Create your first campaign and let millions discover your AI project'}
                </p>
                <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4">
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-gradient-to-r from-orange-500 to-red-500 hover:from-orange-600 hover:to-red-600 text-white px-6 sm:px-8">
                      {isZh ? '立即开始' : 'Get Started'}
                      <ArrowRight className="w-4 h-4 ml-2" />
                    </Button>
                  </Link>
                  <Link to="/docs" className="w-full sm:w-auto">
                    <Button size="lg" variant="outline" className="w-full sm:w-auto border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white px-6 sm:px-8">
                      <BookOpen className="w-4 h-4 mr-2" />
                      {isZh ? '查看文档' : 'View Docs'}
                    </Button>
                  </Link>
                </div>
              </div>
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}
