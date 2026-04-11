import { Link } from 'react-router-dom';
import { useEffect, useRef, useState } from 'react';
import {
  Brain,
  DollarSign,
  Activity,
  ArrowRight,
  Server,
  Cloud,
  TrendingUp,
  CheckCircle,
  Zap,
  Rocket,
  BookOpen,
  FileText,
  Star,
  Cpu,
  Gauge,
  Target,
  Sparkles,
  Shield,
  Globe,
  Clock,
  BarChart3,
  Award,
  Layers,
  Search,
  Filter,
  ChevronDown,
  TrendingDown,
  RefreshCw,
  CheckCircle2,
  AlertCircle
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

// Demo AI模型数据
const demoModels = [
  {
    id: 'gpt-4o',
    name: 'GPT-4o',
    provider: 'OpenAI',
    description: '最先进的语言模型，支持文本、图像和音频的多模态理解，具备卓越的推理能力和创作能力。',
    category: 'multimodal',
    status: 'active',
    icon: '🧠',
    color: 'from-emerald-500 to-teal-500',
    officialPrice: '$0.03 / 1K tokens',
    platformPrice: '$0.021 / 1K tokens',
    discount: '30%',
    latency: '320ms',
    accuracy: '96.8%',
    usage: '2.4M',
    contextWindow: '128K',
    features: ['多模态输入', '函数调用', 'JSON模式', '流式输出'],
    rating: 4.9,
    reviews: 3420,
    providers: 12
  },
  {
    id: 'claude-3.5-sonnet',
    name: 'Claude 3.5 Sonnet',
    provider: 'Anthropic',
    description: '具有卓越推理能力的AI助手，在复杂任务处理、代码编写和创意写作方面表现出色。',
    category: 'llm',
    status: 'active',
    icon: '🎭',
    color: 'from-orange-500 to-amber-500',
    officialPrice: '$0.015 / 1K tokens',
    platformPrice: '$0.0105 / 1K tokens',
    discount: '30%',
    latency: '280ms',
    accuracy: '95.2%',
    usage: '1.9M',
    contextWindow: '200K',
    features: ['超长上下文', '工具使用', '视觉理解', '高安全性'],
    rating: 4.8,
    reviews: 2890,
    providers: 8
  },
  {
    id: 'gemini-1.5-pro',
    name: 'Gemini 1.5 Pro',
    provider: 'Google',
    description: 'Google最新多模态大模型，支持百万级上下文窗口，在代码理解和长文档处理方面领先。',
    category: 'multimodal',
    status: 'active',
    icon: '💎',
    color: 'from-blue-500 to-indigo-500',
    officialPrice: '$0.007 / 1K tokens',
    platformPrice: '$0.0049 / 1K tokens',
    discount: '30%',
    latency: '350ms',
    accuracy: '94.5%',
    usage: '1.6M',
    contextWindow: '2M',
    features: ['百万上下文', '视频理解', '音频处理', '代码生成'],
    rating: 4.7,
    reviews: 2150,
    providers: 10
  },
  {
    id: 'llama-3.1-405b',
    name: 'Llama 3.1 405B',
    provider: 'Meta',
    description: '开源大模型的巅峰之作，4050亿参数带来接近闭源模型的性能，支持商业用途。',
    category: 'llm',
    status: 'active',
    icon: '🦙',
    color: 'from-purple-500 to-violet-500',
    officialPrice: '$0.005 / 1K tokens',
    platformPrice: '$0.0035 / 1K tokens',
    discount: '30%',
    latency: '520ms',
    accuracy: '93.8%',
    usage: '980K',
    contextWindow: '128K',
    features: ['开源可商用', '工具调用', '多语言', '安全对齐'],
    rating: 4.6,
    reviews: 1780,
    providers: 25
  },
  {
    id: 'dall-e-3',
    name: 'DALL-E 3',
    provider: 'OpenAI',
    description: '顶级图像生成模型，根据文本描述生成高质量、细节丰富的图像，支持多种艺术风格。',
    category: 'image',
    status: 'active',
    icon: '🎨',
    color: 'from-pink-500 to-rose-500',
    officialPrice: '$0.04 / image',
    platformPrice: '$0.028 / image',
    discount: '30%',
    latency: '8.5s',
    accuracy: '92.3%',
    usage: '456K',
    contextWindow: '-',
    features: ['高清输出', '风格控制', '构图理解', '细节修复'],
    rating: 4.8,
    reviews: 2340,
    providers: 6
  },
  {
    id: 'gpt-4o-mini',
    name: 'GPT-4o Mini',
    provider: 'OpenAI',
    description: '高性价比的小型多模态模型，速度快成本低，适合大规模部署和边缘计算场景。',
    category: 'multimodal',
    status: 'active',
    icon: '⚡',
    color: 'from-green-500 to-emerald-500',
    officialPrice: '$0.0006 / 1K tokens',
    platformPrice: '$0.00042 / 1K tokens',
    discount: '30%',
    latency: '120ms',
    accuracy: '89.8%',
    usage: '3.9M',
    contextWindow: '128K',
    features: ['极速响应', '低成本', '多模态', '函数调用'],
    rating: 4.5,
    reviews: 4250,
    providers: 15
  }
];

// KPI 数据
const kpiData = [
  { label: '24小时调用量', value: '12.5M+', change: '+18%', icon: Activity },
  { label: 'AIT消耗量', value: '2.8M', change: '+25%', icon: DollarSign },
  { label: '官方模型数量', value: '45+', change: '+5', icon: Cloud },
  { label: '平均节省', value: '30%', change: '稳定', icon: TrendingUp }
];

// 分类
const categories = [
  { id: 'all', name: '全部模型', icon: '🤖' },
  { id: 'llm', name: '大语言模型', icon: '💬' },
  { id: 'multimodal', name: '多模态', icon: '✨' },
  { id: 'image', name: '图像生成', icon: '🎨' },
  { id: 'code', name: '代码生成', icon: '💻' },
  { id: 'audio', name: '语音处理', icon: '🎤' }
];

export function AIModelMarketPreview() {
  const { isZh } = useLanguage();
  const visibleSections = useScrollAnimation();
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [searchTerm, setSearchTerm] = useState('');

  const features = [
    {
      icon: Brain,
      title: isZh ? '模型聚合' : 'Model Aggregation',
      desc: isZh ? '汇聚全球顶级AI模型，一站式接入' : 'Aggregate world-class AI models, one-stop access',
      color: 'from-blue-500 to-cyan-500'
    },
    {
      icon: DollarSign,
      title: isZh ? '价格优势' : 'Price Advantage',
      desc: isZh ? '平台专属30%优惠，1:1官方价格' : '30% platform discount, 1:1 official price',
      color: 'from-green-500 to-emerald-500'
    },
    {
      icon: Server,
      title: isZh ? '智能路由' : 'Smart Routing',
      desc: isZh ? '预言机自动路由最优价格和最低延迟' : 'Oracle auto-routing to best price and lowest latency',
      color: 'from-purple-500 to-pink-500'
    },
    {
      icon: Activity,
      title: isZh ? '实时监控' : 'Real-time Monitoring',
      desc: isZh ? '实时价格更新和性能监控' : 'Real-time price updates and performance monitoring',
      color: 'from-orange-500 to-red-500'
    }
  ];

  const filteredModels = demoModels.filter(model => {
    const matchesCategory = selectedCategory === 'all' || model.category === selectedCategory;
    const matchesSearch = model.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         model.provider.toLowerCase().includes(searchTerm.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <ParticleBackground />

      <div className="relative z-10 py-12 sm:py-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Header */}
          <div className="text-center mb-10 sm:mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-blue-500/10 border border-blue-500/20 mb-4 sm:mb-6">
              <Brain className="w-3 h-3 sm:w-4 sm:h-4 text-blue-400" />
              <span className="text-xs sm:text-sm text-blue-400">
                {isZh ? 'AI模型市场' : 'AI Model Market'}
              </span>
            </div>
            <h1 className="text-2xl sm:text-4xl md:text-6xl font-bold text-white mb-4 sm:mb-6">
              {isZh ? 'AI模型市场' : 'AI Model Market'}
            </h1>
            <p className="text-base sm:text-xl text-slate-400 max-w-3xl mx-auto px-2 sm:px-0">
              {isZh
                ? '基于区块链预言机的去中心化AI模型市场，享受30%平台专属优惠'
                : 'Blockchain oracle-based decentralized AI model market with 30% platform discount'}
            </p>

            {/* CTA Buttons */}
            <div className="flex flex-col sm:flex-row flex-wrap items-center justify-center gap-3 sm:gap-4 mt-6 sm:mt-8 px-4 sm:px-0">
              <a href="#models" className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-blue-600 to-indigo-600 text-white hover:from-blue-700 hover:to-indigo-700 transition-all shadow-lg shadow-blue-500/25">
                <Zap className="w-4 h-4 sm:w-5 sm:h-5" />
                {isZh ? '浏览模型' : 'Browse Models'}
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
                  <div className="absolute inset-0 bg-gradient-to-br from-blue-500/10 to-indigo-500/10 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
                  <CardContent className="p-3 sm:p-5">
                    <div className="flex items-center justify-between mb-2 sm:mb-3">
                      <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 p-1.5 sm:p-2">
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
                {isZh ? '核心优势' : 'Advantages'}
              </Badge>
              <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                {isZh ? '为什么选择我们' : 'Why Choose Us'}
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
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2 group-hover:text-blue-400 transition-colors">{feature.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Category Filter */}
          <section className="mb-6 sm:mb-8">
            <div className="flex flex-wrap gap-2 justify-center">
              {categories.map((cat) => (
                <button
                  key={cat.id}
                  onClick={() => setSelectedCategory(cat.id)}
                  className={`flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg transition-all text-xs sm:text-sm ${
                    selectedCategory === cat.id
                      ? 'bg-gradient-to-r from-blue-600 to-indigo-600 text-white'
                      : 'bg-slate-800/60 text-slate-300 hover:bg-slate-700/60'
                  }`}
                >
                  <span>{cat.icon}</span>
                  <span>{cat.name}</span>
                </button>
              ))}
            </div>
          </section>

          {/* Search */}
          <section className="mb-6 sm:mb-8 px-2 sm:px-0">
            <div className="max-w-xl mx-auto">
              <div className="relative">
                <Search className="absolute left-3 sm:left-4 top-1/2 -translate-y-1/2 w-4 h-4 sm:w-5 sm:h-5 text-slate-400" />
                <input
                  type="text"
                  placeholder={isZh ? '搜索模型...' : 'Search models...'}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="w-full pl-10 sm:pl-12 pr-4 py-2.5 sm:py-3 bg-slate-900/60 backdrop-blur-xl border border-slate-700/50 rounded-xl text-white placeholder-slate-400 focus:outline-none focus:border-blue-500/50 text-sm sm:text-base"
                />
              </div>
            </div>
          </section>

          {/* Models Grid */}
          <section id="models" data-animate className="mb-12 sm:mb-20">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 mb-6 sm:mb-8 px-2 sm:px-0">
              <div>
                <Badge className="bg-green-500/20 text-green-400 border-green-500/30 mb-2 text-xs sm:text-sm">
                  {isZh ? '热门模型' : 'Popular Models'}
                </Badge>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white">
                  {isZh ? '支持的AI模型' : 'Supported AI Models'}
                </h2>
              </div>
              <div className="flex items-center gap-2 text-xs sm:text-sm text-slate-400">
                <RefreshCw className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                <span>最后更新: 2分钟前</span>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
              {filteredModels.map((model, index) => (
                <Card
                  key={model.id}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('models') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${model.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-4 sm:p-6">
                    {/* Header */}
                    <div className="flex items-start justify-between mb-3 sm:mb-4">
                      <div className="flex items-center gap-2 sm:gap-3">
                        <div className="w-10 h-10 sm:w-14 sm:h-14 rounded-xl sm:rounded-2xl bg-gradient-to-br from-slate-700 to-slate-600 flex items-center justify-center text-2xl sm:text-3xl shrink-0">
                          {model.icon}
                        </div>
                        <div className="min-w-0">
                          <h3 className="text-sm sm:text-lg font-bold text-white group-hover:text-blue-400 transition-colors truncate">{model.name}</h3>
                          <p className="text-xs sm:text-sm text-slate-400">{model.provider}</p>
                        </div>
                      </div>
                      <div className="flex items-center gap-1 shrink-0">
                        <Star className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-amber-400 fill-amber-400" />
                        <span className="text-white font-semibold text-sm sm:text-base">{model.rating}</span>
                      </div>
                    </div>

                    <p className="text-xs sm:text-sm text-slate-400 mb-3 sm:mb-4 line-clamp-2">{model.description}</p>

                    {/* Features */}
                    <div className="flex flex-wrap gap-1 mb-3 sm:mb-4">
                      {model.features.slice(0, 3).map((feature, i) => (
                        <Badge key={i} variant="secondary" className="bg-slate-800/80 text-slate-300 border-slate-700/50 text-xs">
                          {feature}
                        </Badge>
                      ))}
                      {model.features.length > 3 && (
                        <Badge variant="secondary" className="bg-slate-800/80 text-slate-500 text-xs">
                          +{model.features.length - 3}
                        </Badge>
                      )}
                    </div>

                    {/* Stats */}
                    <div className="grid grid-cols-2 gap-2 mb-3 sm:mb-4 text-xs sm:text-sm">
                      <div className="bg-slate-800/50 rounded-lg p-2">
                        <p className="text-slate-400">延迟</p>
                        <p className="text-white font-semibold">{model.latency}</p>
                      </div>
                      <div className="bg-slate-800/50 rounded-lg p-2">
                        <p className="text-slate-400">准确率</p>
                        <p className="text-white font-semibold">{model.accuracy}</p>
                      </div>
                      <div className="bg-slate-800/50 rounded-lg p-2">
                        <p className="text-slate-400">上下文</p>
                        <p className="text-white font-semibold">{model.contextWindow}</p>
                      </div>
                      <div className="bg-slate-800/50 rounded-lg p-2">
                        <p className="text-slate-400">提供商</p>
                        <p className="text-white font-semibold">{model.providers}</p>
                      </div>
                    </div>

                    {/* Pricing */}
                    <div className="bg-gradient-to-r from-slate-800/50 to-slate-800/30 rounded-xl p-2.5 sm:p-3 mb-3 sm:mb-4">
                      <div className="flex items-center justify-between mb-1">
                        <span className="text-xs text-slate-400">官方价格</span>
                        <span className="text-xs text-slate-500 line-through">{model.officialPrice}</span>
                      </div>
                      <div className="flex items-center justify-between">
                        <span className="text-xs sm:text-sm text-slate-300">平台价格</span>
                        <div className="flex items-center gap-1.5 sm:gap-2">
                          <span className="text-sm sm:text-lg font-bold text-blue-400">{model.platformPrice}</span>
                          <Badge className="bg-green-500/20 text-green-400 border-0 text-xs">
                            省 {model.discount}
                          </Badge>
                        </div>
                      </div>
                    </div>

                    {/* Footer */}
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-2 sm:gap-3 text-xs sm:text-sm text-slate-400">
                        <span className="flex items-center gap-1">
                          <Activity className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          {model.usage}
                        </span>
                        <span className="flex items-center gap-1">
                          <Star className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
                          {model.reviews}
                        </span>
                      </div>
                      <Button size="sm" className="bg-gradient-to-r from-blue-600 to-indigo-600 px-3 sm:px-4 text-xs sm:text-sm">
                        使用
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* CTA */}
          <section className="text-center px-2 sm:px-0">
            <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 to-purple-500/5" />
              <div className="absolute top-0 right-0 w-32 sm:w-64 h-32 sm:h-64 bg-blue-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-32 sm:w-64 h-32 sm:h-64 bg-purple-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-4 sm:mb-6">
                  <Rocket className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                </div>
                <h2 className="text-xl sm:text-2xl md:text-3xl font-bold text-white mb-3 sm:mb-4">
                  {isZh ? '开始使用AI模型' : 'Start Using AI Models'}
                </h2>
                <p className="text-sm sm:text-base text-slate-400 mb-6 sm:mb-8 max-w-2xl mx-auto px-2 sm:px-0">
                  {isZh ? '加入AI孵化器，以最优价格使用全球顶级AI模型' : 'Join AI Incubator to use world-class AI models at the best prices'}
                </p>
                <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4">
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white px-6 sm:px-8">
                      {isZh ? '立即体验' : 'Get Started'}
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
