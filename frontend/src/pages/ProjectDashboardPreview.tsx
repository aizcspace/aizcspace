import { Link } from 'react-router-dom';
import { useEffect, useRef, useState } from 'react';
import {
  Target,
  TrendingUp,
  Users,
  ArrowRight,
  BarChart3,
  Rocket,
  Activity,
  Zap,
  Clock,
  BookOpen,
  FileText,
  CheckCircle,
  Globe,
  Shield,
  Lightbulb,
  GitBranch,
  Star,
  Code2,
  Cpu,
  Database,
  Video,
  ShoppingBag,
  Monitor,
  Wallet,
  LineChart,
  PieChart,
  MoreHorizontal,
  ExternalLink,
  Play,
  Pause,
  Settings,
  Filter,
  Search,
  Plus,
  Flame,
  Award,
  TrendingDown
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

    const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4'];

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

// Demo 工作台项目数据
const demoProjects = [
  {
    id: 1,
    name: 'AI 智能量化交易系统',
    workbench: '量化工作台',
    category: '金融量化',
    description: '基于深度学习的量化交易策略研究与回测平台',
    progress: 78,
    status: 'active',
    updatedAt: '2小时前',
    color: 'from-emerald-500 to-teal-500',
    icon: LineChart,
    metrics: {
      pnl: '+23.5%',
      sharpe: 2.34,
      trades: 1258
    },
    contributors: 5,
    stars: 128,
    forks: 32,
    tags: ['Python', 'PyTorch', '量化交易']
  },
  {
    id: 2,
    name: '智能视频剪辑助手',
    workbench: '视频工作台',
    category: '视频处理',
    description: 'AI驱动的自动化视频剪辑和内容生成工具',
    progress: 65,
    status: 'active',
    updatedAt: '5小时前',
    color: 'from-purple-500 to-pink-500',
    icon: Video,
    metrics: {
      videos: 256,
      views: '1.2M',
      renderTime: '-60%'
    },
    contributors: 3,
    stars: 89,
    forks: 18,
    tags: ['React', 'FFmpeg', 'AI生成']
  },
  {
    id: 3,
    name: '跨境电商智能运营平台',
    workbench: '电商工作台',
    category: '电商运营',
    description: '多渠道电商数据整合与智能运营决策系统',
    progress: 92,
    status: 'deployed',
    updatedAt: '1天前',
    color: 'from-orange-500 to-red-500',
    icon: ShoppingBag,
    metrics: {
      revenue: '¥2.5M',
      orders: 8500,
      conversion: '4.2%'
    },
    contributors: 8,
    stars: 215,
    forks: 56,
    tags: ['Node.js', 'MongoDB', '数据分析']
  },
  {
    id: 4,
    name: 'AIZC 智能代码助手',
    workbench: '开发工作台',
    category: '开发工具',
    description: '基于Claude API的智能代码生成与辅助开发工具',
    progress: 85,
    status: 'active',
    updatedAt: '3小时前',
    color: 'from-blue-500 to-cyan-500',
    icon: Code2,
    metrics: {
      loc: '50K+',
      accuracy: '94%',
      users: 1200
    },
    contributors: 12,
    stars: 456,
    forks: 128,
    tags: ['TypeScript', 'Vite', 'AI助手']
  },
  {
    id: 5,
    name: '智能营销内容生成器',
    workbench: '营销工作台',
    category: '内容营销',
    description: 'AI驱动的多平台营销内容自动化生成与发布',
    progress: 45,
    status: 'beta',
    updatedAt: '2天前',
    color: 'from-amber-500 to-yellow-500',
    icon: Target,
    metrics: {
      posts: 3200,
      engagement: '8.5%',
      reach: '5M+'
    },
    contributors: 4,
    stars: 67,
    forks: 12,
    tags: ['GPT-4', '社交媒体', '自动化']
  },
  {
    id: 6,
    name: '去中心化数据存储网络',
    workbench: '开发工作台',
    category: '区块链',
    description: '基于IPFS和区块链的分布式数据存储解决方案',
    progress: 55,
    status: 'active',
    updatedAt: '12小时前',
    color: 'from-indigo-500 to-purple-500',
    icon: Database,
    metrics: {
      nodes: 256,
      storage: '1.2PB',
      uptime: '99.9%'
    },
    contributors: 15,
    stars: 334,
    forks: 89,
    tags: ['IPFS', '区块链', 'Go']
  }
];

// KPI 数据
const kpiData = [
  { label: '活跃项目', value: 24, change: '+12%', icon: Rocket, color: 'from-blue-500 to-cyan-500' },
  { label: '总代码量', value: '2.5M', change: '+8%', icon: Code2, color: 'from-green-500 to-emerald-500' },
  { label: '团队成员', value: 68, change: '+5', icon: Users, color: 'from-purple-500 to-pink-500' },
  { label: '部署次数', value: '1,280', change: '+23%', icon: Activity, color: 'from-orange-500 to-red-500' }
];

// 工作台类型
const workbenchTypes = [
  { id: 'all', name: '全部', icon: Target, color: 'bg-slate-700' },
  { id: 'quant', name: '量化工作台', icon: LineChart, color: 'bg-emerald-600' },
  { id: 'video', name: '视频工作台', icon: Video, color: 'bg-purple-600' },
  { id: 'ecommerce', name: '电商工作台', icon: ShoppingBag, color: 'bg-orange-600' },
  { id: 'dev', name: '开发工作台', icon: Code2, color: 'bg-blue-600' },
  { id: 'marketing', name: '营销工作台', icon: Target, color: 'bg-amber-600' }
];

// 最近活动
const recentActivities = [
  { id: 1, user: '张三', action: '推送代码到', target: 'AI交易系统', time: '5分钟前', type: 'code' },
  { id: 2, user: '李四', action: '部署了', target: '视频剪辑助手', time: '15分钟前', type: 'deploy' },
  { id: 3, user: '王五', action: '创建了 PR', target: '#234 - 优化性能', time: '1小时前', type: 'pr' },
  { id: 4, user: '赵六', action: '发布了版本', target: 'v2.1.0', time: '2小时前', type: 'release' }
];

export function ProjectDashboardPreview() {
  const { isZh } = useLanguage();
  const visibleSections = useScrollAnimation();
  const [selectedWorkbench, setSelectedWorkbench] = useState('all');
  const [searchTerm, setSearchTerm] = useState('');

  const features = [
    {
      icon: Target,
      title: isZh ? '多工作台管理' : 'Multi-Workbench Management',
      desc: isZh ? '统一管理5大工作台，覆盖金融、视频、电商、开发、营销' : 'Manage 5 workbenches covering finance, video, ecommerce, dev, marketing',
      color: 'from-blue-500 to-cyan-500'
    },
    {
      icon: BarChart3,
      title: isZh ? '实时数据分析' : 'Real-time Analytics',
      desc: isZh ? '深度项目数据分析，洞察业务趋势和关键指标' : 'Deep project data analysis, insight into business trends and KPIs',
      color: 'from-purple-500 to-pink-500'
    },
    {
      icon: Users,
      title: isZh ? '团队协作' : 'Team Collaboration',
      desc: isZh ? '高效团队协作，代码审查、任务分配、进度追踪' : 'Efficient team collaboration, code review, task assignment, progress tracking',
      color: 'from-green-500 to-emerald-500'
    },
    {
      icon: Zap,
      title: isZh ? 'AI智能助手' : 'AI Smart Assistant',
      desc: isZh ? 'AI驱动的代码生成、内容创作、数据分析' : 'AI-driven code generation, content creation, data analysis',
      color: 'from-orange-500 to-red-500'
    }
  ];

  const filteredProjects = demoProjects.filter(project => {
    const matchesWorkbench = selectedWorkbench === 'all' ||
      (selectedWorkbench === 'quant' && project.workbench === '量化工作台') ||
      (selectedWorkbench === 'video' && project.workbench === '视频工作台') ||
      (selectedWorkbench === 'ecommerce' && project.workbench === '电商工作台') ||
      (selectedWorkbench === 'dev' && project.workbench === '开发工作台') ||
      (selectedWorkbench === 'marketing' && project.workbench === '营销工作台');
    const matchesSearch = project.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         project.description.toLowerCase().includes(searchTerm.toLowerCase());
    return matchesWorkbench && matchesSearch;
  });

  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <ParticleBackground />

      <div className="relative z-10 py-12 sm:py-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Header */}
          <div className="text-center mb-10 sm:mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-blue-500/10 border border-blue-500/20 mb-4 sm:mb-6">
              <Target className="w-3 h-3 sm:w-4 sm:h-4 text-blue-400" />
              <span className="text-xs sm:text-sm text-blue-400">
                {isZh ? '项目仪表板' : 'Project Dashboard'}
              </span>
            </div>
            <h1 className="text-2xl sm:text-4xl md:text-6xl font-bold text-white mb-4 sm:mb-6">
              {isZh ? '工作台项目仪表板' : 'Workbench Project Dashboard'}
            </h1>
            <p className="text-base sm:text-xl text-slate-400 max-w-3xl mx-auto px-2 sm:px-0">
              {isZh
                ? '一站式多工作台项目管理平台，量化、视频、电商、开发、营销全覆盖'
                : 'One-stop multi-workbench project management platform covering quant, video, ecommerce, dev, and marketing'}
            </p>

            {/* CTA Buttons */}
            <div className="flex flex-col sm:flex-row flex-wrap items-center justify-center gap-3 sm:gap-4 mt-6 sm:mt-8 px-4 sm:px-0">
              <a href="#projects" className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-blue-600 to-cyan-600 text-white hover:from-blue-700 hover:to-cyan-700 transition-all shadow-lg shadow-blue-500/25">
                <Rocket className="w-4 h-4 sm:w-5 sm:h-5" />
                {isZh ? '浏览项目' : 'Browse Projects'}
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
                  <div className={`absolute inset-0 bg-gradient-to-br ${stat.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-3 sm:p-5">
                    <div className="flex items-center justify-between mb-2 sm:mb-3">
                      <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-gradient-to-br ${stat.color} p-1.5 sm:p-2`}>
                        <stat.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                      </div>
                      <span className="text-[10px] sm:text-xs text-green-400 flex items-center gap-0.5 sm:gap-1">
                        <TrendingUp className="w-2.5 h-2.5 sm:w-3 sm:h-3" />
                        {stat.change}
                      </span>
                    </div>
                    <p className="text-xl sm:text-2xl font-bold text-white">{stat.value}</p>
                    <p className="text-xs sm:text-sm text-slate-400 truncate">{stat.label}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Features */}
          <section id="features" data-animate className="mb-16 sm:mb-20">
            <div className="text-center mb-8 sm:mb-12">
              <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                {isZh ? '核心功能' : 'Features'}
              </Badge>
              <h2 className="text-2xl sm:text-3xl font-bold text-white">
                {isZh ? '强大的项目管理能力' : 'Powerful Project Management'}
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
                    <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-lg sm:rounded-xl bg-gradient-to-br ${feature.color} p-2.5 sm:p-3 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <feature.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                    </div>
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2 group-hover:text-blue-400 transition-colors">{feature.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Workbench Filter */}
          <section id="workbenches" data-animate className="mb-8">
            <div className="flex flex-wrap gap-2 justify-center">
              {workbenchTypes.map((wb) => {
                const Icon = wb.icon;
                return (
                  <button
                    key={wb.id}
                    onClick={() => setSelectedWorkbench(wb.id)}
                    className={`flex items-center gap-2 px-4 py-2 rounded-lg transition-all ${
                      selectedWorkbench === wb.id
                        ? 'bg-gradient-to-r from-blue-600 to-cyan-600 text-white'
                        : 'bg-slate-800/60 text-slate-300 hover:bg-slate-700/60'
                    }`}
                  >
                    <Icon className="w-4 h-4" />
                    <span className="text-sm">{wb.name}</span>
                  </button>
                );
              })}
            </div>
          </section>

          {/* Search */}
          <section className="mb-8">
            <div className="max-w-xl mx-auto">
              <div className="relative">
                <Search className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
                <input
                  type="text"
                  placeholder={isZh ? '搜索项目...' : 'Search projects...'}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="w-full pl-12 pr-4 py-3 bg-slate-900/60 backdrop-blur-xl border border-slate-700/50 rounded-xl text-white placeholder-slate-400 focus:outline-none focus:border-blue-500/50"
                />
              </div>
            </div>
          </section>

          {/* Projects Grid */}
          <section id="projects" data-animate className="mb-16 sm:mb-20">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 mb-6 sm:mb-8">
              <div>
                <Badge className="bg-green-500/20 text-green-400 border-green-500/30 mb-2 text-xs sm:text-sm">
                  {isZh ? '工作台项目' : 'Workbench Projects'}
                </Badge>
                <h2 className="text-xl sm:text-3xl font-bold text-white">
                  {isZh ? '正在进行的项目' : 'Active Projects'}
                </h2>
              </div>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" className="border-slate-600 text-slate-300">
                  <Filter className="w-4 h-4 mr-2" />
                  筛选
                </Button>
                <Button variant="outline" size="sm" className="border-slate-600 text-slate-300">
                  <Plus className="w-4 h-4 mr-2" />
                  新建
                </Button>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {filteredProjects.map((project, index) => (
                <Card
                  key={project.id}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('projects') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${project.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  {/* Gradient Header */}
                  <div className={`h-2 bg-gradient-to-r ${project.color}`} />
                  <CardContent className="p-6">
                    <div className="flex items-start justify-between mb-4">
                      <div className="flex items-center gap-3">
                        <div className={`w-10 h-10 rounded-lg bg-gradient-to-br ${project.color} p-2`}>
                          <project.icon className="w-6 h-6 text-white" />
                        </div>
                        <div>
                          <Badge className={`bg-gradient-to-r ${project.color} text-white border-0 text-xs`}>
                            {project.workbench}
                          </Badge>
                          <p className="text-xs text-slate-400 mt-1">{project.category}</p>
                        </div>
                      </div>
                      <div className={`px-2 py-1 rounded text-xs font-medium ${
                        project.status === 'active' ? 'bg-green-500/20 text-green-400' :
                        project.status === 'beta' ? 'bg-amber-500/20 text-amber-400' :
                        'bg-blue-500/20 text-blue-400'
                      }`}>
                        {project.status === 'active' ? '进行中' : project.status === 'beta' ? '测试中' : '已部署'}
                      </div>
                    </div>

                    <h3 className="text-lg font-bold text-white mb-2 group-hover:text-blue-400 transition-colors">{project.name}</h3>
                    <p className="text-slate-400 text-sm mb-4 line-clamp-2">{project.description}</p>

                    {/* Metrics */}
                    <div className="grid grid-cols-3 gap-2 mb-4">
                      {Object.entries(project.metrics).map(([key, value], i) => (
                        <div key={i} className="bg-slate-800/50 rounded-lg p-2 text-center">
                          <p className="text-sm font-bold text-white">{value}</p>
                          <p className="text-xs text-slate-500">
                            {key === 'pnl' ? '收益率' :
                             key === 'sharpe' ? '夏普比' :
                             key === 'trades' ? '交易数' :
                             key === 'videos' ? '视频数' :
                             key === 'views' ? '播放量' :
                             key === 'renderTime' ? '渲染时间' :
                             key === 'revenue' ? '营收' :
                             key === 'orders' ? '订单数' :
                             key === 'conversion' ? '转化率' :
                             key === 'loc' ? '代码行' :
                             key === 'accuracy' ? '准确率' :
                             key === 'users' ? '用户数' :
                             key === 'posts' ? '帖子数' :
                             key === 'engagement' ? '互动率' :
                             key === 'reach' ? '触达' :
                             key === 'nodes' ? '节点数' :
                             key === 'storage' ? '存储' :
                             key === 'uptime' ? '可用性' : key}
                          </p>
                        </div>
                      ))}
                    </div>

                    {/* Progress */}
                    <div className="space-y-2 mb-4">
                      <div className="flex items-center justify-between text-sm">
                        <span className="text-slate-400">{isZh ? '进度' : 'Progress'}</span>
                        <span className="text-white font-semibold">{project.progress}%</span>
                      </div>
                      <div className="h-2 bg-slate-700 rounded-full overflow-hidden">
                        <div
                          className={`h-full bg-gradient-to-r ${project.color} rounded-full transition-all duration-1000`}
                          style={{ width: `${project.progress}%` }}
                        />
                      </div>
                    </div>

                    {/* Footer */}
                    <div className="flex items-center justify-between text-sm text-slate-400">
                      <div className="flex items-center gap-3">
                        <span className="flex items-center gap-1">
                          <Users className="w-4 h-4" />
                          {project.contributors}
                        </span>
                        <span className="flex items-center gap-1">
                          <Star className="w-4 h-4" />
                          {project.stars}
                        </span>
                      </div>
                      <span>{project.updatedAt}</span>
                    </div>

                    {/* Tags */}
                    <div className="flex flex-wrap gap-1 mt-3">
                      {project.tags.map((tag, i) => (
                        <span key={i} className="text-xs px-2 py-1 bg-slate-800/50 text-slate-300 rounded">
                          {tag}
                        </span>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Recent Activity */}
          <section id="activity" data-animate className="mb-20">
            <Card className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50">
              <CardHeader>
                <CardTitle className="text-white flex items-center gap-2">
                  <Activity className="w-5 h-5 text-blue-400" />
                  {isZh ? '最近活动' : 'Recent Activity'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {recentActivities.map((activity) => (
                    <div key={activity.id} className="flex items-center gap-4 p-3 bg-slate-800/30 rounded-lg">
                      <div className={`w-8 h-8 rounded-full flex items-center justify-center ${
                        activity.type === 'code' ? 'bg-blue-500/20' :
                        activity.type === 'deploy' ? 'bg-green-500/20' :
                        activity.type === 'pr' ? 'bg-purple-500/20' :
                        'bg-orange-500/20'
                      }`}>
                        {activity.type === 'code' ? <Code2 className="w-4 h-4 text-blue-400" /> :
                         activity.type === 'deploy' ? <Rocket className="w-4 h-4 text-green-400" /> :
                         activity.type === 'pr' ? <GitBranch className="w-4 h-4 text-purple-400" /> :
                         <Award className="w-4 h-4 text-orange-400" />}
                      </div>
                      <div className="flex-1">
                        <p className="text-sm text-white">
                          <span className="font-medium">{activity.user}</span>
                          {' '}{activity.action}{' '}
                          <span className="text-blue-400">{activity.target}</span>
                        </p>
                      </div>
                      <span className="text-xs text-slate-400">{activity.time}</span>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          </section>

          {/* CTA */}
          <section className="text-center px-2 sm:px-0">
            <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 to-purple-500/5" />
              <div className="absolute top-0 right-0 w-32 h-32 sm:w-64 sm:h-64 bg-blue-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-32 h-32 sm:w-64 sm:h-64 bg-purple-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-4 sm:mb-6">
                  <Rocket className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                </div>
                <h2 className="text-xl sm:text-3xl font-bold text-white mb-3 sm:mb-4">
                  {isZh ? '开始您的项目' : 'Start Your Project'}
                </h2>
                <p className="text-slate-400 text-sm sm:text-base mb-6 sm:mb-8 max-w-2xl mx-auto px-2">
                  {isZh ? '加入 AI孵化器，获得专业的项目孵化支持，使用5大工作台加速开发' : 'Join AI Incubator for professional project support with 5 powerful workbenches'}
                </p>
                <div className="flex flex-col sm:flex-row flex-wrap items-center justify-center gap-3 sm:gap-4">
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white px-6 sm:px-8">
                      {isZh ? '申请孵化' : 'Apply for Incubation'}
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
