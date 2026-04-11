import { Link } from 'react-router-dom';
import { useEffect, useRef, useState } from 'react';
import {
  Users,
  Star,
  MapPin,
  Clock,
  ArrowRight,
  Zap,
  Rocket,
  Code,
  Brain,
  Briefcase,
  Award,
  BookOpen,
  FileText,
  TrendingUp,
  Globe,
  Shield,
  Search,
  Filter,
  DollarSign,
  CheckCircle,
  MessageSquare,
  Heart,
  Share2,
  Bookmark,
  Verified,
  BadgeCheck,
  Sparkles,
  Target,
  BarChart3,
  Wallet
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { Progress } from '../components/ui/progress';
import { useLanguage } from '../context/LanguageContext';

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

    const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4', '#22c55e'];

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

// Demo 人才数据
const demoTalents = [
  {
    id: 1,
    name: 'Alex Chen',
    title: '高级AI工程师',
    avatar: '👨‍💻',
    rating: 4.9,
    reviews: 128,
    hourlyRate: 150,
    currency: 'USD',
    location: '新加坡',
    timezone: 'UTC+8',
    skills: ['Python', 'PyTorch', 'TensorFlow', 'NLP', 'Computer Vision', 'MLOps'],
    color: 'from-blue-500 to-cyan-500',
    icon: Brain,
    verified: true,
    completedProjects: 45,
    availability: '全职',
    bio: '10年AI开发经验，专注于大语言模型和计算机视觉，曾任职Google、OpenAI',
    tags: ['AI专家', '全栈开发', '技术Lead']
  },
  {
    id: 2,
    name: 'Sarah Zhang',
    title: '区块链架构师',
    avatar: '👩‍💻',
    rating: 4.8,
    reviews: 96,
    hourlyRate: 180,
    currency: 'USD',
    location: '上海',
    timezone: 'UTC+8',
    skills: ['Solidity', 'Ethereum', 'Rust', 'Web3.js', 'Smart Contracts', 'DeFi'],
    color: 'from-green-500 to-emerald-500',
    icon: Code,
    verified: true,
    completedProjects: 38,
    availability: '兼职',
    bio: '区块链领域8年经验，主导过多个DeFi和NFT项目，精通多链开发',
    tags: ['区块链', '智能合约', 'DeFi专家']
  },
  {
    id: 3,
    name: 'Mike Johnson',
    title: '全栈开发工程师',
    avatar: '👨‍🚀',
    rating: 4.7,
    reviews: 84,
    hourlyRate: 120,
    currency: 'USD',
    location: '旧金山',
    timezone: 'UTC-8',
    skills: ['React', 'Node.js', 'TypeScript', 'PostgreSQL', 'AWS', 'Docker'],
    color: 'from-purple-500 to-pink-500',
    icon: Zap,
    verified: true,
    completedProjects: 62,
    availability: '全职',
    bio: '全栈开发专家，专注于SaaS产品和云原生应用开发，React核心贡献者',
    tags: ['全栈', 'React专家', '云原生']
  },
  {
    id: 4,
    name: 'Emma Liu',
    title: '数据科学家',
    avatar: '👩‍🔬',
    rating: 4.9,
    reviews: 72,
    hourlyRate: 140,
    currency: 'USD',
    location: '北京',
    timezone: 'UTC+8',
    skills: ['Python', 'R', 'SQL', 'Machine Learning', 'Data Visualization', 'Statistics'],
    color: 'from-amber-500 to-orange-500',
    icon: Target,
    verified: false,
    completedProjects: 28,
    availability: '兼职',
    bio: '数据科学博士，专注于金融风控和用户行为分析，Kaggle Grandmaster',
    tags: ['数据科学', '机器学习', '量化分析']
  },
  {
    id: 5,
    name: 'David Kim',
    title: '产品设计师',
    avatar: '🎨',
    rating: 4.8,
    reviews: 156,
    hourlyRate: 110,
    currency: 'USD',
    location: '首尔',
    timezone: 'UTC+9',
    skills: ['Figma', 'UI/UX', 'Design Systems', 'Prototyping', 'User Research', 'Branding'],
    color: 'from-pink-500 to-rose-500',
    icon: Sparkles,
    verified: true,
    completedProjects: 89,
    availability: '全职',
    bio: '10年产品设计经验，曾主导多个千万级用户产品的设计，Awwwards获奖者',
    tags: ['UI/UX', '设计系统', '产品设计师']
  },
  {
    id: 6,
    name: 'Lisa Wang',
    title: '量化交易员',
    avatar: '📊',
    rating: 4.9,
    reviews: 45,
    hourlyRate: 200,
    currency: 'USD',
    location: '香港',
    timezone: 'UTC+8',
    skills: ['Python', 'Quant Trading', 'Risk Management', 'Portfolio Optimization', 'Options', 'Futures'],
    color: 'from-emerald-500 to-teal-500',
    icon: BarChart3,
    verified: true,
    completedProjects: 22,
    availability: '兼职',
    bio: '前华尔街量化分析师，15年量化交易经验，管理资产规模超10亿美元',
    tags: ['量化交易', '风险管理', '投资组合']
  }
];

// Demo 职位数据
const demoJobs = [
  {
    id: 1,
    title: '高级AI工程师',
    company: 'AI创新实验室',
    logo: '🤖',
    type: '全职',
    location: '远程',
    salary: '$150k - $200k',
    aizcSalary: '15000-20000 AIZC',
    skills: ['Python', 'PyTorch', 'LLM'],
    postedAt: '2天前',
    color: 'from-blue-500 to-cyan-500'
  },
  {
    id: 2,
    title: '智能合约开发',
    company: 'DeFi协议',
    logo: '⛓️',
    type: '兼职',
    location: '远程',
    salary: '$100 - $150/小时',
    aizcSalary: '10000-15000 AIZC',
    skills: ['Solidity', 'Rust', 'DeFi'],
    postedAt: '1天前',
    color: 'from-green-500 to-emerald-500'
  },
  {
    id: 3,
    title: '全栈开发工程师',
    company: 'Web3社交平台',
    logo: '🌐',
    type: '全职',
    location: '新加坡',
    salary: '$120k - $160k',
    aizcSalary: '12000-16000 AIZC',
    skills: ['React', 'Node.js', 'Web3'],
    postedAt: '3天前',
    color: 'from-purple-500 to-pink-500'
  }
];

// KPI 数据
const kpiData = [
  { label: '活跃人才', value: '2,580+', change: '+15%', icon: Users },
  { label: '成功匹配', value: '1,240+', change: '+23%', icon: CheckCircle },
  { label: '平均评分', value: '4.8', change: '+0.2', icon: Star },
  { label: '活跃职位', value: '380+', change: '+12%', icon: Briefcase }
];

// 技能分类
const skillCategories = [
  { id: 'all', name: '全部' },
  { id: 'ai', name: 'AI/ML' },
  { id: 'blockchain', name: '区块链' },
  { id: 'frontend', name: '前端' },
  { id: 'backend', name: '后端' },
  { id: 'design', name: '设计' },
  { id: 'quant', name: '量化' }
];

export function TalentMarketPreview() {
  const { isZh } = useLanguage();
  const visibleSections = useScrollAnimation();
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [activeTab, setActiveTab] = useState<'talents' | 'jobs'>('talents');
  const [searchTerm, setSearchTerm] = useState('');

  const features = [
    {
      icon: Brain,
      title: isZh ? 'AI专家' : 'AI Experts',
      desc: isZh ? '机器学习、深度学习、NLP领域专家' : 'Machine learning, deep learning, NLP experts',
      color: 'from-blue-500 to-cyan-500'
    },
    {
      icon: Code,
      title: isZh ? '区块链开发' : 'Blockchain Dev',
      desc: isZh ? '智能合约、DApp、Web3开发' : 'Smart contracts, DApps, Web3 development',
      color: 'from-green-500 to-emerald-500'
    },
    {
      icon: Briefcase,
      title: isZh ? '产品经理' : 'Product Managers',
      desc: isZh ? 'AI产品规划、需求分析、项目管理' : 'AI product planning, requirements analysis',
      color: 'from-purple-500 to-pink-500'
    },
    {
      icon: Award,
      title: isZh ? '技术顾问' : 'Tech Advisors',
      desc: isZh ? '架构设计、技术选型、方案评审' : 'Architecture design, tech selection, reviews',
      color: 'from-orange-500 to-red-500'
    }
  ];

  const filteredTalents = demoTalents.filter(talent => {
    const matchesSearch = talent.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         talent.skills.some(s => s.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesCategory = selectedCategory === 'all' ||
      (selectedCategory === 'ai' && talent.skills.some(s => ['Python', 'PyTorch', 'TensorFlow', 'NLP'].includes(s))) ||
      (selectedCategory === 'blockchain' && talent.skills.some(s => ['Solidity', 'Ethereum', 'Web3'].includes(s))) ||
      (selectedCategory === 'frontend' && talent.skills.includes('React')) ||
      (selectedCategory === 'backend' && talent.skills.includes('Node.js')) ||
      (selectedCategory === 'design' && talent.skills.includes('Figma')) ||
      (selectedCategory === 'quant' && talent.skills.includes('Quant Trading'));
    return matchesSearch && matchesCategory;
  });

  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <ParticleBackground />

      <div className="relative z-10 py-12 sm:py-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Header */}
          <div className="text-center mb-10 sm:mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-green-500/10 border border-green-500/20 mb-4 sm:mb-6">
              <Users className="w-3 h-3 sm:w-4 sm:h-4 text-green-400" />
              <span className="text-xs sm:text-sm text-green-400">
                {isZh ? '人才市场' : 'Talent Market'}
              </span>
            </div>
            <h1 className="text-2xl sm:text-4xl md:text-6xl font-bold text-white mb-4 sm:mb-6">
              {isZh ? '去中心化人才市场' : 'Decentralized Talent Market'}
            </h1>
            <p className="text-base sm:text-xl text-slate-400 max-w-3xl mx-auto px-2 sm:px-0">
              {isZh
                ? '连接全球顶尖AI和区块链人才，支持加密货币支付，智能合约保障'
                : 'Connect with top AI and blockchain talent worldwide, crypto payments, smart contract protection'}
            </p>

            {/* CTA Buttons */}
            <div className="flex flex-col sm:flex-row flex-wrap items-center justify-center gap-3 sm:gap-4 mt-6 sm:mt-8 px-4 sm:px-0">
              <a href="#talents" className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-green-600 to-emerald-600 text-white hover:from-green-700 hover:to-emerald-700 transition-all shadow-lg shadow-green-500/25">
                <Users className="w-4 h-4 sm:w-5 sm:h-5" />
                {isZh ? '浏览人才' : 'Browse Talent'}
              </a>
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

          {/* KPI Stats */}
          <section id="stats" data-animate className="mb-10 sm:mb-16">
            <div className="grid grid-cols-2 md:grid-cols-4 gap-3 sm:gap-4">
              {kpiData.map((stat, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-500 hover:-translate-y-1 ${
                    visibleSections.has('stats') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className="absolute inset-0 bg-gradient-to-br from-green-500/10 to-emerald-500/10 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
                  <CardContent className="p-3 sm:p-5">
                    <div className="flex items-center justify-between mb-2 sm:mb-3">
                      <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-gradient-to-br from-green-500 to-emerald-500 p-1.5 sm:p-2">
                        <stat.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                      </div>
                      <span className="text-xs text-green-400 flex items-center gap-1">
                        <TrendingUp className="w-3 h-3" />
                        {stat.change}
                      </span>
                    </div>
                    <p className="text-xl sm:text-2xl font-bold text-white">{stat.value}</p>
                    <p className="text-xs sm:text-sm text-slate-400">{stat.label}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Features */}
          <section id="features" data-animate className="mb-12 sm:mb-20">
            <div className="text-center mb-8 sm:mb-12 px-4 sm:px-0">
              <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                {isZh ? '人才类型' : 'Talent Types'}
              </Badge>
              <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                {isZh ? '多元化人才库' : 'Diverse Talent Pool'}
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
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2 group-hover:text-green-400 transition-colors">{feature.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Tab Navigation */}
          <section className="mb-6 sm:mb-8">
            <div className="flex flex-col md:flex-row items-stretch md:items-center justify-between gap-4">
              <div className="flex gap-2 bg-slate-900/60 backdrop-blur-xl p-1 rounded-xl border border-slate-700/50">
                <button
                  onClick={() => setActiveTab('talents')}
                  className={`flex-1 md:flex-none px-4 sm:px-6 py-2 rounded-lg transition-all text-sm sm:text-base ${
                    activeTab === 'talents'
                      ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  {isZh ? '人才' : 'Talent'}
                </button>
                <button
                  onClick={() => setActiveTab('jobs')}
                  className={`flex-1 md:flex-none px-4 sm:px-6 py-2 rounded-lg transition-all text-sm sm:text-base ${
                    activeTab === 'jobs'
                      ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  {isZh ? '职位' : 'Jobs'}
                </button>
              </div>

              <div className="flex gap-2">
                <div className="relative flex-1 md:flex-none">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                  <input
                    type="text"
                    placeholder={isZh ? '搜索人才或技能...' : 'Search talent or skills...'}
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                    className="w-full md:w-auto pl-10 pr-4 py-2 bg-slate-900/60 border border-slate-700/50 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:border-green-500/50 text-sm sm:text-base"
                  />
                </div>
                <Button variant="outline" size="icon" className="border-slate-600 text-slate-300 shrink-0">
                  <Filter className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </section>

          {/* Skill Categories */}
          {activeTab === 'talents' && (
            <section className="mb-6 sm:mb-8">
              <div className="flex flex-wrap gap-2">
                {skillCategories.map((cat) => (
                  <button
                    key={cat.id}
                    onClick={() => setSelectedCategory(cat.id)}
                    className={`px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg text-xs sm:text-sm transition-all ${
                      selectedCategory === cat.id
                        ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white'
                        : 'bg-slate-800/60 text-slate-300 hover:bg-slate-700/60'
                    }`}
                  >
                    {cat.name}
                  </button>
                ))}
              </div>
            </section>
          )}

          {/* Talents Grid */}
          {activeTab === 'talents' && (
            <section id="talents" data-animate className="mb-12 sm:mb-20">
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
                {filteredTalents.map((talent, index) => (
                  <Card
                    key={talent.id}
                    className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                      visibleSections.has('talents') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                    }`}
                    style={{ transitionDelay: `${index * 100}ms` }}
                  >
                    <div className={`absolute inset-0 bg-gradient-to-br ${talent.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                    <CardContent className="p-4 sm:p-6">
                      {/* Header */}
                      <div className="flex items-start justify-between mb-3 sm:mb-4">
                        <div className="flex items-center gap-2 sm:gap-3">
                          <div className="w-10 h-10 sm:w-14 sm:h-14 rounded-full bg-gradient-to-br from-slate-700 to-slate-600 flex items-center justify-center text-xl sm:text-2xl shrink-0">
                            {talent.avatar}
                          </div>
                          <div className="min-w-0">
                            <div className="flex items-center gap-1.5">
                              <h3 className="font-bold text-white text-sm sm:text-base truncate">{talent.name}</h3>
                              {talent.verified && (
                                <BadgeCheck className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-blue-400 shrink-0" />
                              )}
                            </div>
                            <p className="text-xs sm:text-sm text-slate-400 truncate">{talent.title}</p>
                          </div>
                        </div>
                        <div className="text-right shrink-0">
                          <div className="flex items-center gap-1">
                            <Star className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-amber-400 fill-amber-400" />
                            <span className="text-white font-semibold text-sm sm:text-base">{talent.rating}</span>
                          </div>
                          <p className="text-xs text-slate-500">{talent.reviews} 评价</p>
                        </div>
                      </div>

                      {/* Bio */}
                      <p className="text-xs sm:text-sm text-slate-400 mb-3 sm:mb-4 line-clamp-2">{talent.bio}</p>

                      {/* Skills */}
                      <div className="flex flex-wrap gap-1 mb-3 sm:mb-4">
                        {talent.skills.slice(0, 3).map((skill, i) => (
                          <Badge key={i} variant="secondary" className="bg-slate-800/80 text-slate-300 border-slate-700/50 text-xs">
                            {skill}
                          </Badge>
                        ))}
                        {talent.skills.length > 3 && (
                          <Badge variant="secondary" className="bg-slate-800/80 text-slate-500 text-xs">
                            +{talent.skills.length - 3}
                          </Badge>
                        )}
                      </div>

                      {/* Stats */}
                      <div className="grid grid-cols-2 gap-2 mb-3 sm:mb-4 text-xs sm:text-sm">
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <p className="text-slate-400">时薪</p>
                          <p className="text-white font-semibold">${talent.hourlyRate}/h</p>
                        </div>
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <p className="text-slate-400">完成项目</p>
                          <p className="text-white font-semibold">{talent.completedProjects}</p>
                        </div>
                      </div>

                      {/* Footer */}
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-1 text-xs sm:text-sm text-slate-400">
                          <MapPin className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          <span className="truncate">{talent.location}</span>
                        </div>
                        <div className="flex gap-1.5 sm:gap-2">
                          <Button size="sm" variant="outline" className="border-slate-600 text-slate-300 px-2 sm:px-3">
                            <MessageSquare className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          </Button>
                          <Button size="sm" className="bg-gradient-to-r from-green-600 to-emerald-600 px-3 sm:px-4 text-xs sm:text-sm">
                            雇佣
                          </Button>
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            </section>
          )}

          {/* Jobs Grid */}
          {activeTab === 'jobs' && (
            <section id="jobs" data-animate className="mb-12 sm:mb-20">
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
                {demoJobs.map((job, index) => (
                  <Card
                    key={job.id}
                    className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                      visibleSections.has('jobs') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                    }`}
                    style={{ transitionDelay: `${index * 100}ms` }}
                  >
                    <div className={`absolute inset-0 bg-gradient-to-br ${job.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                    <CardContent className="p-4 sm:p-6">
                      <div className="flex items-start justify-between mb-3 sm:mb-4">
                        <div className="flex items-center gap-2 sm:gap-3">
                          <div className="w-10 h-10 sm:w-12 sm:h-12 rounded-xl bg-gradient-to-br from-slate-700 to-slate-600 flex items-center justify-center text-xl sm:text-2xl shrink-0">
                            {job.logo}
                          </div>
                          <div className="min-w-0">
                            <h3 className="font-bold text-white text-sm sm:text-base truncate">{job.title}</h3>
                            <p className="text-xs sm:text-sm text-slate-400 truncate">{job.company}</p>
                          </div>
                        </div>
                      </div>

                      <div className="space-y-1.5 sm:space-y-2 mb-3 sm:mb-4">
                        <div className="flex items-center gap-2 text-xs sm:text-sm text-slate-400">
                          <Briefcase className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          {job.type}
                        </div>
                        <div className="flex items-center gap-2 text-xs sm:text-sm text-slate-400">
                          <MapPin className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          {job.location}
                        </div>
                        <div className="flex items-center gap-2 text-xs sm:text-sm">
                          <Wallet className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-green-400" />
                          <span className="text-green-400">{job.salary}</span>
                        </div>
                      </div>

                      <div className="flex flex-wrap gap-1 mb-3 sm:mb-4">
                        {job.skills.map((skill, i) => (
                          <Badge key={i} variant="secondary" className="bg-slate-800/80 text-slate-300 text-xs">
                            {skill}
                          </Badge>
                        ))}
                      </div>

                      <div className="flex items-center justify-between">
                        <span className="text-xs text-slate-500">{job.postedAt}</span>
                        <Button size="sm" className="bg-gradient-to-r from-green-600 to-emerald-600 px-3 sm:px-4 text-xs sm:text-sm">
                          申请
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            </section>
          )}

          {/* CTA */}
          <section className="text-center px-2 sm:px-0">
            <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-green-500/10 via-emerald-500/10 to-teal-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-green-500/5 to-emerald-500/5" />
              <div className="absolute top-0 right-0 w-32 sm:w-64 h-32 sm:h-64 bg-green-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-32 sm:w-64 h-32 sm:h-64 bg-emerald-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-green-500 to-emerald-500 flex items-center justify-center mb-4 sm:mb-6">
                  <Rocket className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                </div>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white mb-3 sm:mb-4">
                  {isZh ? '寻找合适的人才' : 'Find the Right Talent'}
                </h2>
                <p className="text-sm sm:text-base text-slate-400 mb-6 sm:mb-8 max-w-2xl mx-auto px-2 sm:px-0">
                  {isZh ? '加入 AI孵化器人才网络，找到您的理想团队成员' : 'Join AI Incubator talent network to find your ideal team members'}
                </p>
                <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4">
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-gradient-to-r from-green-500 to-emerald-500 hover:from-green-600 hover:to-emerald-600 text-white px-6 sm:px-8">
                      {isZh ? '加入人才网络' : 'Join Talent Network'}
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
