import React, { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import {
  Cpu,
  Globe,
  Zap,
  Shield,
  Users,
  Workflow,
  Brain,
  Coins,
  ArrowRight,
  Play,
  Pause,
  Sparkles,
  Server,
  Code,
  TrendingUp,
  ShoppingCart,
  Video,
  Briefcase,
  MessageSquare,
  ChevronDown,
  Star,
  Activity,
  Layers,
  Box,
  BookOpen,
  FileText,
  Github,
  Twitter,
  MessageCircle,
  ChevronRight,
  Target,
  Rocket,
  Lightbulb,
  Heart,
  BarChart3,
  Megaphone,
  Factory,
  Target as TargetIcon,
  Wifi,
  Database,
  Fan,
  Hexagon,
  Atom,
  Orbit,
  Radio,
  Satellite,
  Network,
  Terminal,
  Copy,
  CheckCircle,
  Truck,
  Wallet,
  Mail,
  Send,
} from 'lucide-react';

// 多语言文本
const texts = {
  zh: {
    brand: 'AI孵化器',
    hero: {
      badge: '下一代 AI 孵化平台',
      title1: '孵化',
      titleHighlight: 'AI 创新项目',
      title2: '的未来',
      subtitle: 'AI孵化器是一个专注于人工智能项目的孵化平台，连接创业者、开发者与投资人，\n提供从技术开发到商业落地的全方位支持，助力 AI 项目从 0 到 1 快速成长。',
      cta1: '探索项目',
      cta2: '阅读白皮书'
    },
    features: {
      title: '核心服务',
      subtitle: '从技术孵化到商业加速，为 AI 项目提供全生命周期支持',
      aiMarket: { title: '项目孵化', desc: '专业的 AI 项目孵化服务，从技术验证到产品落地全流程支持' },
      hub: { title: '技术支持', desc: '顶级 AI 工程师团队提供技术咨询、架构设计和代码审查' },
      identity: { title: '资源对接', desc: '连接算力资源、数据资源和云服务，降低项目启动成本' },
      token: { title: '融资服务', desc: '对接投资机构和天使投资人，提供融资咨询和路演支持' },
      mining: { title: '市场推广', desc: '多渠道推广服务，帮助项目获取早期用户和市场关注' },
      openclaw: { title: '生态网络', desc: '加入 AI 创新者社区，与行业领袖和同行深度交流' }
    },
    workbenches: {
      title: '孵化领域',
      subtitle: '覆盖 AI 核心应用领域，专注前沿技术方向',
      financial: { name: 'AI 金融', desc: '量化交易、风控模型、智能投顾', features: ['量化策略', '风险评估', '智能投顾'] },
      video: { name: 'AI 视频', desc: '内容生成、智能剪辑、特效合成', features: ['AI 生成', '智能剪辑', '特效合成'] },
      ecommerce: { name: 'AI 电商', desc: '智能选品、动态定价、客服自动化', features: ['智能选品', '动态定价', '自动客服'] },
      marketing: { name: 'AI 营销', desc: '内容创作、社媒管理、数据洞察', features: ['内容生成', '社媒管理', '数据追踪'] },
      dev: { name: 'AI 开发', desc: '代码生成、自动化测试、DevOps', features: ['AI 编程', '代码审查', 'CI/CD'] },
      vphone: { name: 'AI 硬件', desc: '边缘计算、智能终端、IoT 设备', features: ['边缘计算', '智能终端', 'IoT'] }
    },
    aizcCoder: {
      title: 'AIZC Coder 接入',
      subtitle: '开发者首选，功能完整的 CLI 工具',
      installDesc: '安装 AIZC Coder CLI，通过命令行操作云平台：',
      command: 'npm install -g @aizc/coder && aizc login',
      cta: '查看文档'
    },
    openclaw: {
      title: 'OpenClaw 接入',
      subtitle: '轻量级接入，快速部署边缘设备',
      installDesc: '在终端运行以下命令，快速接入平台：',
      command: 'curl -fsSL https://openclaw.aizcspace.com/install.sh | bash',
      cta: '查看文档'
    },
    vision: {
      title: '我们的愿景',
      subtitle: '成为全球领先的 AI 项目孵化平台',
      items: [
        { icon: Target, title: '发现潜力', desc: '发掘具有创新潜力的 AI 项目，提供早期支持和资源' },
        { icon: Globe, title: '连接生态', desc: '构建完整的 AI 创新生态，连接技术、资本与市场' },
        { icon: Coins, title: '价值创造', desc: '帮助优秀 AI 项目实现商业价值，推动技术进步' },
        { icon: Heart, title: '共同成长', desc: '与创业者和开发者共同成长，打造 AI 时代的独角兽' }
      ]
    },
    process: {
      title: '孵化流程',
      subtitle: '从项目申请到成功孵化，全程专业陪伴',
      steps: [
        { step: '01', title: '项目申请', desc: '提交项目计划书，通过初步筛选' },
        { step: '02', title: '评估审核', desc: '专家团队评估技术可行性和商业前景' },
        { step: '03', title: '孵化启动', desc: '签订孵化协议，配置专属资源' },
        { step: '04', title: '加速成长', desc: '全方位支持，助力项目快速发展' }
      ]
    },
    cta: {
      title: '准备好启动您的 AI 项目了吗？',
      subtitle: '加入 AI孵化器，让创新从这里开始',
      button: '申请孵化',
      hint: '免费申请，专业评估'
    },
    footer: {
      product: '产品',
      developers: '开发者',
      community: '社区',
      about: '关于',
      links: {
        dashboard: '项目仪表板',
        talent: '人才市场',
        aiMarket: 'AI模型市场',
        token: '代币经济',
        promotion: '项目推广',
        workbenches: '工作台',
        marketplace: '模型市场',
        mining: '算力市场',
        docs: '文档',
        api: 'API',
        sdk: 'SDK',
        github: 'GitHub',
        forum: '论坛',
        discord: 'Discord',
        twitter: 'Twitter',
        blog: '博客',
        team: '团队',
        whitepaper: '白皮书',
        contact: '联系我们'
      },
      copyright: '© 2026 AI孵化器. All rights reserved.'
    }
  },
  en: {
    brand: 'AI Incubator',
    hero: {
      badge: 'Next-Gen AI Incubation Platform',
      title1: 'The Future of',
      titleHighlight: 'AI Innovation',
      title2: 'Incubation',
      subtitle: 'AI Incubator is a platform focused on AI project incubation, connecting entrepreneurs, developers, and investors, providing comprehensive support from tech development to commercialization.',
      cta1: 'Explore Projects',
      cta2: 'Read Whitepaper'
    },
    features: {
      title: 'Core Services',
      subtitle: 'Full lifecycle support for AI projects from incubation to acceleration',
      aiMarket: { title: 'Project Incubation', desc: 'Professional AI project incubation services with full support from validation to launch' },
      hub: { title: 'Tech Support', desc: 'Top AI engineers provide consulting, architecture design, and code review' },
      identity: { title: 'Resource Matching', desc: 'Connect compute, data, and cloud resources to reduce startup costs' },
      token: { title: 'Funding Services', desc: 'Connect with VCs and angel investors, provide fundraising consulting' },
      mining: { title: 'Marketing', desc: 'Multi-channel promotion to help projects gain users and attention' },
      openclaw: { title: 'Ecosystem Network', desc: 'Join AI innovator community for deep networking with industry leaders' }
    },
    workbenches: {
      title: 'Incubation Areas',
      subtitle: 'Covering core AI application areas, focusing on cutting-edge tech',
      financial: { name: 'AI Finance', desc: 'Quant trading, risk models, robo-advisory', features: ['Quant Strategy', 'Risk Assessment', 'Robo-Advisory'] },
      video: { name: 'AI Video', desc: 'Content generation, smart editing, effects', features: ['AI Generate', 'Smart Edit', 'Effects'] },
      ecommerce: { name: 'AI E-commerce', desc: 'Product selection, pricing, auto CS', features: ['Selection', 'Pricing', 'Auto-CS'] },
      marketing: { name: 'AI Marketing', desc: 'Content creation, social management', features: ['Content', 'Social', 'Analytics'] },
      dev: { name: 'AI Dev', desc: 'Code generation, testing, DevOps', features: ['AI Coding', 'Review', 'CI/CD'] },
      vphone: { name: 'AI Hardware', desc: 'Edge computing, smart devices, IoT', features: ['Edge AI', 'Smart Devices', 'IoT'] }
    },
    aizcCoder: {
      title: 'AIZC Coder Access',
      subtitle: 'Developer preferred, full-featured CLI tool',
      installDesc: 'Install AIZC Coder CLI to operate cloud platform:',
      command: 'npm install -g @aizc/coder && aizc login',
      cta: 'View Docs'
    },
    openclaw: {
      title: 'OpenClaw Access',
      subtitle: 'Lightweight access for quick edge deployment',
      installDesc: 'Run this command in your terminal to connect:',
      command: 'curl -fsSL https://openclaw.aizcspace.com/install.sh | bash',
      cta: 'View Docs'
    },
    vision: {
      title: 'Our Vision',
      subtitle: 'Become the world\'s leading AI project incubation platform',
      items: [
        { icon: Target, title: 'Discover Potential', desc: 'Identify innovative AI projects and provide early support and resources' },
        { icon: Globe, title: 'Connect Ecosystem', desc: 'Build complete AI innovation ecosystem connecting tech, capital, and market' },
        { icon: Coins, title: 'Create Value', desc: 'Help excellent AI projects achieve commercial success and drive tech progress' },
        { icon: Heart, title: 'Grow Together', desc: 'Grow together with entrepreneurs and developers, building unicorns of AI era' }
      ]
    },
    process: {
      title: 'Incubation Process',
      subtitle: 'From application to success, professional support throughout',
      steps: [
        { step: '01', title: 'Apply', desc: 'Submit project proposal and pass initial screening' },
        { step: '02', title: 'Evaluation', desc: 'Expert team evaluates technical feasibility and business potential' },
        { step: '03', title: 'Launch', desc: 'Sign incubation agreement and allocate dedicated resources' },
        { step: '04', title: 'Accelerate', desc: 'Full support to help project grow rapidly' }
      ]
    },
    cta: {
      title: 'Ready to Launch Your AI Project?',
      subtitle: 'Join AI Incubator, let innovation start here',
      button: 'Apply for Incubation',
      hint: 'Free application, professional evaluation'
    },
    footer: {
      product: 'Product',
      developers: 'Developers',
      community: 'Community',
      about: 'About',
      links: {
        dashboard: 'Project Dashboard',
        talent: 'Talent Market',
        aiMarket: 'AI Model Market',
        token: 'Token Economy',
        promotion: 'Promotion',
        workbenches: 'Workbenches',
        marketplace: 'Model Market',
        mining: 'Compute Market',
        docs: 'Docs',
        api: 'API',
        sdk: 'SDK',
        github: 'GitHub',
        forum: 'Forum',
        discord: 'Discord',
        twitter: 'Twitter',
        blog: 'Blog',
        team: 'Team',
        whitepaper: 'Whitepaper',
        contact: 'Contact'
      },
      copyright: '© 2026 AI Incubator. All rights reserved.'
    }
  }
};

// 粒子背景组件
const ParticleBackground: React.FC = () => {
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

    const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4', '#f59e0b'];

    const resize = () => {
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;
    };

    const createParticles = () => {
      particles = [];
      const count = Math.min(60, Math.floor(window.innerWidth / 30));
      for (let i = 0; i < count; i++) {
        particles.push({
          x: Math.random() * canvas.width,
          y: Math.random() * canvas.height,
          vx: (Math.random() - 0.5) * 0.4,
          vy: (Math.random() - 0.5) * 0.4,
          size: Math.random() * 2 + 1,
          opacity: Math.random() * 0.5 + 0.2,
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

        // 连接线
        particles.slice(i + 1).forEach((p2) => {
          const dx = p.x - p2.x;
          const dy = p.y - p2.y;
          const dist = Math.sqrt(dx * dx + dy * dy);
          if (dist < 150) {
            ctx.beginPath();
            ctx.moveTo(p.x, p.y);
            ctx.lineTo(p2.x, p2.y);
            ctx.strokeStyle = `rgba(59, 130, 246, ${0.1 * (1 - dist / 150)})`;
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

    return () => {
      cancelAnimationFrame(animationId);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      className="fixed inset-0 pointer-events-none z-0"
      style={{ background: 'linear-gradient(135deg, #020617 0%, #0f172a 50%, #1e1b4b 100%)' }}
    />
  );
};

// 自动播放背景音乐组件
const BackgroundMusic: React.FC = () => {
  const [isPlaying, setIsPlaying] = useState(false);
  const [hasInteracted, setHasInteracted] = useState(false);
  const audioRef = useRef<HTMLAudioElement | null>(null);

  useEffect(() => {
    audioRef.current = new Audio('/victory.mp3');
    audioRef.current.loop = true;
    audioRef.current.volume = 0.2;

    const attemptAutoplay = () => {
      if (audioRef.current && !hasInteracted) {
        audioRef.current.play().then(() => {
          setIsPlaying(true);
        }).catch(() => {});
      }
    };

    attemptAutoplay();

    const handleInteraction = () => {
      if (!hasInteracted && audioRef.current) {
        setHasInteracted(true);
        audioRef.current.play().then(() => {
          setIsPlaying(true);
        }).catch(() => {});
      }
    };

    document.addEventListener('click', handleInteraction, { once: true });
    document.addEventListener('scroll', handleInteraction, { once: true });

    return () => {
      document.removeEventListener('click', handleInteraction);
      document.removeEventListener('scroll', handleInteraction);
      if (audioRef.current) {
        audioRef.current.pause();
        audioRef.current = null;
      }
    };
  }, [hasInteracted]);

  const togglePlay = () => {
    if (!audioRef.current) return;
    if (isPlaying) {
      audioRef.current.pause();
    } else {
      audioRef.current.play().catch(() => {});
    }
    setIsPlaying(!isPlaying);
  };

  return (
    <button
      onClick={togglePlay}
      className={`fixed bottom-6 right-6 z-50 p-3 rounded-full backdrop-blur-md border transition-all duration-300 group ${
        isPlaying
          ? 'bg-blue-500/20 border-blue-500/30 hover:bg-blue-500/30'
          : 'bg-slate-800/50 border-slate-600/30 hover:bg-slate-700/50'
      }`}
      title={isPlaying ? 'Pause Music' : 'Play Music'}
    >
      {isPlaying ? (
        <Pause className="w-5 h-5 text-blue-400 group-hover:scale-110 transition-transform" />
      ) : (
        <Play className="w-5 h-5 text-slate-400 group-hover:scale-110 transition-transform" />
      )}
    </button>
  );
};

// 接入方式 Hero 组件 - 支持 AIZC Coder 和 OpenClaw 左右并排
const AccessMethodsHero: React.FC<{ t: typeof texts.zh; isZh: boolean }> = ({ t, isZh }) => {
  const [copiedAizc, setCopiedAizc] = useState(false);
  const [copiedOpenclaw, setCopiedOpenclaw] = useState(false);

  const copyToClipboard = (text: string, type: 'aizc' | 'openclaw') => {
    navigator.clipboard.writeText(text);
    if (type === 'aizc') {
      setCopiedAizc(true);
      setTimeout(() => setCopiedAizc(false), 2000);
    } else {
      setCopiedOpenclaw(true);
      setTimeout(() => setCopiedOpenclaw(false), 2000);
    }
  };

  const aizcCommand = 'npm install -g @aizc/coder && aizc login';
  const openclawCommand = t.openclaw.command;

  return (
    <div className="w-full max-w-5xl mx-auto">
      {/* 标题 */}
      <div className="text-center mb-4 sm:mb-6">
        <h3 className="text-white font-semibold text-base sm:text-lg">
          {isZh ? '选择接入方式' : 'Choose Access Method'}
        </h3>
        <p className="text-slate-400 text-xs sm:text-sm">
          {isZh ? '两种方式接入 AI孵化器云平台' : 'Two ways to connect to AI Incubator Cloud'}
        </p>
      </div>

      {/* 左右并排布局 - 移动端堆叠 */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 sm:gap-6">
        {/* AIZC Coder 卡片 */}
        <div className="bg-slate-900/60 backdrop-blur-xl rounded-2xl border border-slate-700/50 p-4 sm:p-6 hover:border-blue-500/30 transition-all">
          <div className="flex items-center gap-3 mb-3 sm:mb-4">
            <div className="w-10 h-10 sm:w-12 sm:h-12 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center shadow-lg shadow-blue-500/20">
              <Code className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
            </div>
            <div className="flex-1 min-w-0">
              <h3 className="text-white font-semibold text-base sm:text-lg">
                {isZh ? 'AIZC Coder' : 'AIZC Coder'}
              </h3>
              <p className="text-slate-400 text-xs sm:text-sm">
                {isZh ? '开发者首选 CLI' : 'Developer CLI'}
              </p>
            </div>
            <Button
              size="sm"
              variant="outline"
              className="border-slate-600 text-slate-300 hover:bg-slate-800 px-2 sm:px-3"
              onClick={() => window.open('/docs/aizc-coder', '_blank')}
            >
              <BookOpen className="w-3 h-3 sm:w-4 sm:h-4 sm:mr-1" />
              <span className="hidden sm:inline">{isZh ? '文档' : 'Docs'}</span>
            </Button>
          </div>

          <p className="text-slate-400 text-xs sm:text-sm mb-3 sm:mb-4">
            {isZh ? '功能完整的命令行工具，适合开发者深度集成' : 'Full-featured CLI tool for deep developer integration'}
          </p>

          {/* 安装命令 */}
          <div className="relative">
            <code className="block bg-slate-950 rounded-xl p-2 sm:p-3 pr-16 sm:pr-20 text-xs sm:text-sm font-mono text-blue-400 overflow-x-auto whitespace-nowrap scrollbar-hide">
              {aizcCommand}
            </code>
            <button
              onClick={() => copyToClipboard(aizcCommand, 'aizc')}
              className="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1 px-1.5 sm:px-2 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs text-slate-300 transition-colors"
            >
              {copiedAizc ? <CheckCircle className="w-3 h-3 sm:w-3.5 sm:h-3.5" /> : <Copy className="w-3 h-3 sm:w-3.5 sm:h-3.5" />}
              <span className="hidden sm:inline">{copiedAizc ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy')}</span>
            </button>
          </div>
        </div>

        {/* OpenClaw 卡片 */}
        <div className="bg-slate-900/60 backdrop-blur-xl rounded-2xl border border-slate-700/50 p-4 sm:p-6 hover:border-green-500/30 transition-all">
          <div className="flex items-center gap-3 mb-3 sm:mb-4">
            <div className="w-10 h-10 sm:w-12 sm:h-12 rounded-xl bg-gradient-to-br from-green-500 to-emerald-500 flex items-center justify-center shadow-lg shadow-green-500/20">
              <Terminal className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
            </div>
            <div className="flex-1 min-w-0">
              <h3 className="text-white font-semibold text-base sm:text-lg">OpenClaw</h3>
              <p className="text-slate-400 text-xs sm:text-sm">
                {isZh ? '轻量级接入' : 'Lightweight Access'}
              </p>
            </div>
            <Button
              size="sm"
              variant="outline"
              className="border-slate-600 text-slate-300 hover:bg-slate-800 px-2 sm:px-3"
              onClick={() => window.open('/docs/openclaw', '_blank')}
            >
              <BookOpen className="w-3 h-3 sm:w-4 sm:h-4 sm:mr-1" />
              <span className="hidden sm:inline">{isZh ? '文档' : 'Docs'}</span>
            </Button>
          </div>

          <p className="text-slate-400 text-xs sm:text-sm mb-3 sm:mb-4">
            {isZh ? '一键安装脚本，快速部署边缘设备和轻量级场景' : 'One-click install script for quick edge deployment'}
          </p>

          {/* 安装命令 */}
          <div className="relative">
            <code className="block bg-slate-950 rounded-xl p-2 sm:p-3 pr-16 sm:pr-20 text-xs sm:text-sm font-mono text-green-400 overflow-x-auto whitespace-nowrap scrollbar-hide">
              {openclawCommand}
            </code>
            <button
              onClick={() => copyToClipboard(openclawCommand, 'openclaw')}
              className="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1 px-1.5 sm:px-2 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs text-slate-300 transition-colors"
            >
              {copiedOpenclaw ? <CheckCircle className="w-3 h-3 sm:w-3.5 sm:h-3.5" /> : <Copy className="w-3 h-3 sm:w-3.5 sm:h-3.5" />}
              <span className="hidden sm:inline">{copiedOpenclaw ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy')}</span>
            </button>
          </div>
        </div>
      </div>
    </div>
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

// 功能特性展示
const FeaturesSection: React.FC<{ t: typeof texts.zh; visible: boolean }> = ({ t, visible }) => {
  const features = [
    { icon: Brain, title: t.features.aiMarket.title, desc: t.features.aiMarket.desc, color: 'from-blue-500 to-cyan-500' },
    { icon: Layers, title: t.features.hub.title, desc: t.features.hub.desc, color: 'from-purple-500 to-pink-500' },
    { icon: Shield, title: t.features.identity.title, desc: t.features.identity.desc, color: 'from-green-500 to-emerald-500' },
    { icon: Coins, title: t.features.token.title, desc: t.features.token.desc, color: 'from-yellow-500 to-orange-500' },
    { icon: Activity, title: t.features.mining.title, desc: t.features.mining.desc, color: 'from-red-500 to-pink-500' },
    { icon: Box, title: t.features.openclaw.title, desc: t.features.openclaw.desc, color: 'from-indigo-500 to-purple-500' },
  ];

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
      {features.map((feature, index) => (
        <Card
          key={index}
          className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
            visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
          }`}
          style={{ transitionDelay: `${index * 100}ms` }}
        >
          <div className={`absolute inset-0 bg-gradient-to-br ${feature.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
          <div className="relative p-4 sm:p-6">
            <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-xl bg-gradient-to-br ${feature.color} p-2 sm:p-3 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
              <feature.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
            </div>
            <h3 className="text-base sm:text-lg font-bold text-white mb-2 group-hover:text-blue-400 transition-colors">{feature.title}</h3>
            <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
          </div>
        </Card>
      ))}
    </div>
  );
};

// 工作台展示
const WorkbenchesSection: React.FC<{ t: typeof texts.zh; visible: boolean }> = ({ t, visible }) => {
  const workbenches = [
    { icon: TrendingUp, name: t.workbenches.financial.name, desc: t.workbenches.financial.desc, color: 'from-green-500 to-emerald-500', features: t.workbenches.financial.features },
    { icon: Video, name: t.workbenches.video.name, desc: t.workbenches.video.desc, color: 'from-purple-500 to-pink-500', features: t.workbenches.video.features },
    { icon: ShoppingCart, name: t.workbenches.ecommerce.name, desc: t.workbenches.ecommerce.desc, color: 'from-orange-500 to-red-500', features: t.workbenches.ecommerce.features },
    { icon: Briefcase, name: t.workbenches.marketing.name, desc: t.workbenches.marketing.desc, color: 'from-blue-500 to-cyan-500', features: t.workbenches.marketing.features },
    { icon: Code, name: t.workbenches.dev.name, desc: t.workbenches.dev.desc, color: 'from-indigo-500 to-purple-500', features: t.workbenches.dev.features },
    { icon: Cpu, name: t.workbenches.vphone.name, desc: t.workbenches.vphone.desc, color: 'from-pink-500 to-rose-500', features: t.workbenches.vphone.features },
  ];

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
      {workbenches.map((wb, index) => (
        <Card
          key={index}
          className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
            visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
          }`}
          style={{ transitionDelay: `${index * 100}ms` }}
        >
          <div className={`absolute inset-0 bg-gradient-to-br ${wb.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
          <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-to-br from-white/5 to-transparent rounded-bl-full opacity-0 group-hover:opacity-100 transition-opacity" />
          <div className="relative p-4 sm:p-6">
            <div className={`w-12 h-12 sm:w-14 sm:h-14 rounded-xl bg-gradient-to-br ${wb.color} p-2.5 sm:p-3 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300 shadow-lg`}>
              <wb.icon className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
            </div>
            <h3 className="text-lg sm:text-xl font-bold text-white mb-2 group-hover:text-blue-400 transition-colors">{wb.name}</h3>
            <p className="text-slate-400 text-xs sm:text-sm mb-3 sm:mb-4">{wb.desc}</p>
            <div className="flex flex-wrap gap-1.5 sm:gap-2">
              {wb.features.map((feature, i) => (
                <Badge key={i} variant="secondary" className="bg-slate-800/80 text-slate-300 border-slate-700/50 text-xs px-2 py-0.5">
                  {feature}
                </Badge>
              ))}
            </div>
          </div>
        </Card>
      ))}
    </div>
  );
};

// 愿景展示
const VisionSection: React.FC<{ t: typeof texts.zh; visible: boolean }> = ({ t, visible }) => {
  const items = t.vision.items;

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
      {items.map((item, index) => (
        <div
          key={index}
          className={`group p-4 sm:p-6 rounded-xl sm:rounded-2xl bg-slate-900/40 backdrop-blur-sm border border-slate-700/30 hover:bg-slate-800/50 hover:border-slate-600/50 transition-all duration-700 text-center ${
            visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
          }`}
          style={{ transitionDelay: `${index * 100}ms` }}
        >
          <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300">
            <item.icon className="w-6 h-6 sm:w-8 sm:h-8 text-blue-400" />
          </div>
          <h3 className="text-base sm:text-lg font-bold text-white mb-2">{item.title}</h3>
          <p className="text-slate-400 text-xs sm:text-sm">{item.desc}</p>
        </div>
      ))}
    </div>
  );
};

// 孵化流程
const ProcessSection: React.FC<{ t: typeof texts.zh; visible: boolean }> = ({ t, visible }) => {
  return (
    <div className="relative">
      {/* 连接线 - 桌面端显示 */}
      <div className="hidden lg:block absolute top-24 left-0 right-0 h-0.5 bg-gradient-to-r from-blue-500/0 via-blue-500/50 to-blue-500/0" />

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 sm:gap-8">
        {t.process.steps.map((step, index) => (
          <div
            key={index}
            className={`relative group ${
              visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
            }`}
            style={{ transitionDelay: `${index * 150}ms`, transition: 'all 0.7s ease-out' }}
          >
            <div className="text-center">
              <div className="relative inline-flex items-center justify-center w-16 h-16 sm:w-20 sm:h-20 mb-4 sm:mb-6">
                <div className="absolute inset-0 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 opacity-20 group-hover:opacity-40 transition-opacity" />
                <div className="relative w-12 h-12 sm:w-16 sm:h-16 rounded-full bg-slate-900 border border-slate-700 flex items-center justify-center group-hover:border-blue-500/50 transition-colors">
                  <span className="text-lg sm:text-2xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-blue-400 to-purple-400">
                    {step.step}
                  </span>
                </div>
              </div>
              <h3 className="text-lg sm:text-xl font-bold text-white mb-2 sm:mb-3 group-hover:text-blue-400 transition-colors">{step.title}</h3>
              <p className="text-slate-400 text-xs sm:text-sm">{step.desc}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

// 主页面组件
export const HomePage: React.FC = () => {
  const { language, isZh } = useLanguage();
  const t = texts[language];
  const visibleSections = useScrollAnimation();
  const containerRef = useRef<HTMLDivElement>(null);

  // 全页滚动处理
  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    let isScrolling = false;
    let touchStartY = 0;

    const handleWheel = (e: WheelEvent) => {
      if (isScrolling) return;

      const sections = container.querySelectorAll('.snap-section');
      const currentScroll = window.scrollY;

      let currentSectionIndex = 0;
      sections.forEach((section, index) => {
        const rect = section.getBoundingClientRect();
        if (rect.top <= 100) {
          currentSectionIndex = index;
        }
      });

      if (e.deltaY > 0 && currentSectionIndex < sections.length - 1) {
        // 向下滚动
        isScrolling = true;
        e.preventDefault();
        sections[currentSectionIndex + 1].scrollIntoView({ behavior: 'smooth' });
        setTimeout(() => { isScrolling = false; }, 800);
      } else if (e.deltaY < 0 && currentSectionIndex > 0) {
        // 向上滚动
        isScrolling = true;
        e.preventDefault();
        sections[currentSectionIndex - 1].scrollIntoView({ behavior: 'smooth' });
        setTimeout(() => { isScrolling = false; }, 800);
      }
    };

    const handleTouchStart = (e: TouchEvent) => {
      touchStartY = e.touches[0].clientY;
    };

    const handleTouchEnd = (e: TouchEvent) => {
      if (isScrolling) return;

      const touchEndY = e.changedTouches[0].clientY;
      const deltaY = touchStartY - touchEndY;

      const sections = container.querySelectorAll('.snap-section');
      let currentSectionIndex = 0;
      sections.forEach((section, index) => {
        const rect = section.getBoundingClientRect();
        if (rect.top <= 100) {
          currentSectionIndex = index;
        }
      });

      if (deltaY > 50 && currentSectionIndex < sections.length - 1) {
        isScrolling = true;
        sections[currentSectionIndex + 1].scrollIntoView({ behavior: 'smooth' });
        setTimeout(() => { isScrolling = false; }, 800);
      } else if (deltaY < -50 && currentSectionIndex > 0) {
        isScrolling = true;
        sections[currentSectionIndex - 1].scrollIntoView({ behavior: 'smooth' });
        setTimeout(() => { isScrolling = false; }, 800);
      }
    };

    window.addEventListener('wheel', handleWheel, { passive: false });
    window.addEventListener('touchstart', handleTouchStart, { passive: true });
    window.addEventListener('touchend', handleTouchEnd, { passive: true });

    return () => {
      window.removeEventListener('wheel', handleWheel);
      window.removeEventListener('touchstart', handleTouchStart);
      window.removeEventListener('touchend', handleTouchEnd);
    };
  }, []);

  return (
    <div ref={containerRef} className="relative min-h-screen overflow-x-hidden">
      {/* 粒子背景 */}
      <ParticleBackground />

      {/* 背景音乐播放器 */}
      <BackgroundMusic />

      {/* Hero Section */}
      <section className="snap-section relative min-h-screen flex items-center justify-center px-4 sm:px-6 lg:px-8 pt-20 sm:pt-0">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-blue-500/10 border border-blue-500/20 mb-6 sm:mb-8 animate-fade-in">
              <Star className="w-3 h-3 sm:w-4 sm:h-4 text-blue-400" />
              <span className="text-xs sm:text-sm text-blue-400">{t.hero.badge}</span>
            </div>
            <h1 className="text-3xl sm:text-5xl lg:text-7xl font-bold text-white mb-6 sm:mb-8 leading-tight animate-fade-in" style={{ animationDelay: '100ms' }}>
              {t.hero.title1}
              <span className="text-transparent bg-clip-text bg-gradient-to-r from-blue-400 via-purple-400 to-pink-400"> {t.hero.titleHighlight}</span>
              {t.hero.title2}
            </h1>
            <p className="text-base sm:text-lg lg:text-xl text-slate-400 max-w-3xl mx-auto mb-8 sm:mb-12 whitespace-pre-line px-2 sm:px-0 animate-fade-in" style={{ animationDelay: '200ms' }}>
              {t.hero.subtitle}
            </p>

            {/* CTA 按钮 */}
            <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4 px-4 sm:px-0 animate-fade-in" style={{ animationDelay: '300ms' }}>
              <Button
                size="lg"
                onClick={() => window.location.href = '/auth/login'}
                className="w-full sm:w-auto bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl shadow-lg shadow-purple-500/25 hover:shadow-purple-500/40 transition-all"
              >
                <Rocket className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                {t.hero.cta1}
              </Button>
              <Button
                size="lg"
                variant="outline"
                onClick={() => window.location.href = '/whitepaper'}
                className="w-full sm:w-auto border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl"
              >
                <FileText className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                {t.hero.cta2}
              </Button>
              <Button
                size="lg"
                variant="outline"
                onClick={() => window.open('https://github.com/aizcspace', '_blank')}
                className="w-full sm:w-auto border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl"
              >
                <Github className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                GitHub
              </Button>
            </div>

            {/* 接入方式选择 - AIZC Coder + OpenClaw - 移动端优化 */}
            <div className="mt-8 sm:mt-12 px-2 sm:px-0">
              <AccessMethodsHero t={t} isZh={isZh} />
            </div>
          </div>
        </div>

        {/* 向下滚动提示 */}
        <div className="absolute bottom-8 left-1/2 -translate-x-1/2 animate-bounce">
          <ChevronDown className="w-6 h-6 text-slate-500" />
        </div>
      </section>

      {/* 功能特性 Section */}
      <section id="features" data-animate className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center mb-10 sm:mb-16">
            <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
              {isZh ? '核心服务' : 'Services'}
            </Badge>
            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
              {t.features.title}
            </h2>
            <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
              {t.features.subtitle}
            </p>
          </div>
          <FeaturesSection t={t} visible={visibleSections.has('features')} />
        </div>
      </section>

      {/* 工作台 Section */}
      <section id="workbenches" data-animate className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center mb-10 sm:mb-16">
            <Badge className="bg-cyan-500/20 text-cyan-400 border-cyan-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
              {isZh ? '孵化领域' : 'Workbenches'}
            </Badge>
            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
              {t.workbenches.title}
            </h2>
            <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
              {t.workbenches.subtitle}
            </p>
          </div>
          <WorkbenchesSection t={t} visible={visibleSections.has('workbenches')} />
        </div>
      </section>

      {/* AI智创工厂 Section */}
      <section id="aifactory" data-animate className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8 bg-slate-950/50">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center mb-10 sm:mb-16">
            <Badge className="bg-blue-500/20 text-blue-400 border-blue-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
              {isZh ? '制造+服务' : 'Manufacturing + Service'}
            </Badge>
            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
              {isZh ? 'AI智创工厂' : 'AI Intelligent Factory'}
            </h2>
            <p className="text-slate-400 max-w-3xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
              {isZh
                ? '联邦学习驱动的C2M供需撮合平台，连接消费者与AI智能工厂、服务商，实现端到端闭环'
                : 'Federated Learning powered C2M platform connecting consumers with AI factories and service providers'}
            </p>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-8 mb-8 sm:mb-12">
            {/* C2M Matching Card */}
            <Card className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 overflow-hidden ${
              visibleSections.has('aifactory') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
            }`} style={{ transition: 'all 0.7s ease-out' }}
            >
              <div className="p-4 sm:p-8">
                <div className="flex items-center gap-3 sm:gap-4 mb-4 sm:mb-6">
                  <div className="w-10 h-10 sm:w-14 sm:h-14 rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center flex-shrink-0">
                    <Factory className="w-5 h-5 sm:w-7 sm:h-7 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg sm:text-2xl font-bold text-white">{isZh ? 'C2M供需撮合' : 'C2M Matching'}</h3>
                  </div>
                </div>
                <p className="text-slate-400 text-sm sm:text-base mb-4 sm:mb-6">
                  {isZh
                    ? '消费者AGENT直连工厂AGENT和服务商AGENT，去除中间环节，工厂降价15%，消费者节省20%'
                    : 'Consumer AGENT directly connects to Factory and Service AGENTs, removing intermediaries'}
                </p>
                <div className="grid grid-cols-2 gap-2 sm:gap-3">
                  <div className="flex items-center gap-2 p-2 rounded-lg bg-slate-800/50">
                    <Factory className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-blue-400 flex-shrink-0" />
                    <span className="text-xs text-white truncate">{isZh ? '生产型企业' : 'Manufacturing'}</span>
                  </div>
                  <div className="flex items-center gap-2 p-2 rounded-lg bg-slate-800/50">
                    <Code className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-purple-400 flex-shrink-0" />
                    <span className="text-xs text-white truncate">{isZh ? '开发服务商' : 'Developers'}</span>
                  </div>
                  <div className="flex items-center gap-2 p-2 rounded-lg bg-slate-800/50">
                    <Truck className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-green-400 flex-shrink-0" />
                    <span className="text-xs text-white truncate">{isZh ? '物流服务商' : 'Logistics'}</span>
                  </div>
                  <div className="flex items-center gap-2 p-2 rounded-lg bg-slate-800/50">
                    <Shield className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-amber-400 flex-shrink-0" />
                    <span className="text-xs text-white truncate">{isZh ? '金融保险' : 'Finance'}</span>
                  </div>
                </div>
              </div>
            </Card>

            {/* Ad Matching Card */}
            <Card className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 overflow-hidden ${
              visibleSections.has('aifactory') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
            }`} style={{ transition: 'all 0.7s ease-out', transitionDelay: '150ms' }}
            >
              <div className="p-4 sm:p-8">
                <div className="flex items-center gap-3 sm:gap-4 mb-4 sm:mb-6">
                  <div className="w-10 h-10 sm:w-14 sm:h-14 rounded-xl sm:rounded-2xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center flex-shrink-0">
                    <Megaphone className="w-5 h-5 sm:w-7 sm:h-7 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg sm:text-2xl font-bold text-white">{isZh ? '广告撮合引擎' : 'Ad Matching'}</h3>
                  </div>
                </div>
                <p className="text-slate-400 text-sm sm:text-base mb-4 sm:mb-6">
                  {isZh
                    ? '精准需求匹配投放，90%广告收益归用户AGENT所有，用户看广告赚钱，广告主精准触达'
                    : 'Precision targeting with 90% ad revenue to user AGENTs'}
                </p>
                <div className="flex items-center justify-between p-3 sm:p-4 rounded-xl bg-slate-800/50">
                  <span className="text-slate-400 text-xs sm:text-sm">{isZh ? '平台收益分成' : 'Platform Share'}</span>
                  <Badge variant="secondary" className="bg-purple-500/20 text-purple-400 text-xs">
                    {isZh ? '仅收取 10%' : 'Only 10%'}
                  </Badge>
                </div>
              </div>
            </Card>
          </div>

          {/* 7-Step Process Preview */}
          <div className={`grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-3 sm:gap-4 ${
            visibleSections.has('aifactory') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
          }`} style={{ transition: 'all 0.7s ease-out', transitionDelay: '300ms' }}
          >
            {[
              { icon: Radio, title: isZh ? '需求感知' : 'Sensing', color: 'from-blue-500 to-cyan-500' },
              { icon: Users, title: isZh ? 'AGENT注册' : 'Register', color: 'from-green-500 to-emerald-500' },
              { icon: Brain, title: isZh ? '智能撮合' : 'Matching', color: 'from-purple-500 to-pink-500' },
              { icon: FileText, title: isZh ? '合约签署' : 'Contract', color: 'from-orange-500 to-red-500' },
              { icon: Wallet, title: isZh ? '资金质押' : 'Escrow', color: 'from-amber-500 to-yellow-500' },
              { icon: Factory, title: isZh ? '履约交付' : 'Delivery', color: 'from-indigo-500 to-violet-500' },
              { icon: CheckCircle, title: isZh ? '确认释放' : 'Release', color: 'from-teal-500 to-cyan-500' },
            ].map((step, index) => (
              <div key={index} className="flex flex-col items-center text-center group">
                <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-lg sm:rounded-xl bg-gradient-to-br ${step.color} flex items-center justify-center mb-1.5 sm:mb-2 group-hover:scale-110 transition-transform`}>
                  <step.icon className="w-4 h-4 sm:w-5 sm:h-5 text-white" />
                </div>
                <span className="text-white text-[10px] sm:text-xs font-medium truncate w-full px-1">{step.title}</span>
                <span className="text-slate-500 text-[9px] sm:text-[10px]">{isZh ? `步骤 ${index + 1}` : `Step ${index + 1}`}</span>
              </div>
            ))}
          </div>

          {/* CTA */}
          <div className="text-center mt-8 sm:mt-12">
            <Button
              size="lg"
              className="bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl w-full sm:w-auto"
              onClick={() => window.location.href = '/aifactory'}
            >
              <Factory className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
              {isZh ? '了解更多' : 'Learn More'}
              <ChevronRight className="w-4 h-4 sm:w-5 sm:h-5 ml-2" />
            </Button>
          </div>
        </div>
      </section>

      {/* 孵化流程 Section */}
      <section id="process" data-animate className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center mb-10 sm:mb-16">
            <Badge className="bg-orange-500/20 text-orange-400 border-orange-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
              {isZh ? '孵化流程' : 'Process'}
            </Badge>
            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
              {t.process.title}
            </h2>
            <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
              {t.process.subtitle}
            </p>
          </div>
          <ProcessSection t={t} visible={visibleSections.has('process')} />
        </div>
      </section>

      {/* 愿景 Section */}
      <section id="vision" data-animate className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto w-full">
          <div className="text-center mb-10 sm:mb-16">
            <Badge className="bg-pink-500/20 text-pink-400 border-pink-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
              {isZh ? '愿景' : 'Vision'}
            </Badge>
            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
              {t.vision.title}
            </h2>
            <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
              {t.vision.subtitle}
            </p>
          </div>
          <VisionSection t={t} visible={visibleSections.has('vision')} />
        </div>
      </section>

      {/* CTA Section */}
      <section className="snap-section relative min-h-screen flex items-center py-16 sm:py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-4xl mx-auto text-center w-full px-2 sm:px-0">
          <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
            <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 to-purple-500/5" />
            <div className="absolute top-0 right-0 w-32 h-32 sm:w-64 sm:h-64 bg-blue-500/10 rounded-full blur-3xl" />
            <div className="absolute bottom-0 left-0 w-32 h-32 sm:w-64 sm:h-64 bg-purple-500/10 rounded-full blur-3xl" />
            <div className="relative">
              <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-4 sm:mb-6">
                <Lightbulb className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
              </div>
              <h2 className="text-xl sm:text-3xl lg:text-4xl font-bold text-white mb-4 sm:mb-6 px-2">
                {t.cta.title}
              </h2>
              <p className="text-slate-400 text-sm sm:text-lg mb-6 sm:mb-8 max-w-2xl mx-auto px-2">
                {t.cta.subtitle}
              </p>
              <Link to="/auth/login" className="w-full sm:w-auto">
                <Button
                  size="lg"
                  className="bg-white text-slate-900 hover:bg-slate-100 px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl shadow-xl w-full sm:w-auto"
                >
                  <Rocket className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                  {t.cta.button}
                </Button>
              </Link>
              <p className="mt-3 sm:mt-4 text-xs sm:text-sm text-slate-500">
                {t.cta.hint}
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Footer - 紧凑版本 */}
      <footer className="relative py-6 sm:py-8 px-4 sm:px-6 lg:px-8 border-t border-slate-800/50">
        <div className="max-w-7xl mx-auto">
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 sm:gap-6 mb-6 sm:mb-8">
            <div>
              <h4 className="text-white font-semibold mb-2 sm:mb-3 text-xs sm:text-sm">{t.footer.product}</h4>
              <ul className="space-y-1.5 sm:space-y-2">
                <li><a href="/preview/dashboard" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><TargetIcon className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.dashboard}</a></li>
                <li><a href="/preview/talent" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Users className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.talent}</a></li>
                <li><a href="/preview/ai-model-market" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Brain className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.aiMarket}</a></li>
                <li><a href="/preview/promotion" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Megaphone className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.promotion}</a></li>
                <li><a href="/aifactory" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Factory className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{isZh ? 'AI智创工厂' : 'AI Factory'}</a></li>
              </ul>
            </div>
            <div>
              <h4 className="text-white font-semibold mb-2 sm:mb-3 text-xs sm:text-sm">{t.footer.developers}</h4>
              <ul className="space-y-1.5 sm:space-y-2">
                <li><a href="#" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><BookOpen className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.docs}</a></li>
                <li><a href="#" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs truncate">{t.footer.links.api}</a></li>
                <li><a href="#" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs truncate">{t.footer.links.sdk}</a></li>
                <li><a href="https://github.com/aizcspace" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Github className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.github}</a></li>
              </ul>
            </div>
            <div>
              <h4 className="text-white font-semibold mb-2 sm:mb-3 text-xs sm:text-sm">{t.footer.community}</h4>
              <ul className="space-y-1.5 sm:space-y-2">
                <li><a href="https://discord.gg/UcdmwYkem" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><MessageCircle className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.discord}</a></li>
                <li><a href="https://t.me/aizcspace" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Send className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />Telegram</a></li>
                <li><a href="https://twitter.com/anzhe85" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Twitter className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />Twitter (@anzhe85)</a></li>
                <li><a href="#" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs truncate">{t.footer.links.blog}</a></li>
              </ul>
            </div>
            <div>
              <h4 className="text-white font-semibold mb-2 sm:mb-3 text-xs sm:text-sm">{t.footer.about}</h4>
              <ul className="space-y-1.5 sm:space-y-2">
                <li><a href="https://www.aizcspace.com" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Globe className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.whitepaper}</a></li>
                <li><a href="mailto:admin@aizcspace.com" className="text-slate-400 hover:text-white transition-colors text-[10px] sm:text-xs flex items-center gap-1 truncate"><Mail className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />{t.footer.links.contact}</a></li>
                <li><span className="text-slate-500 text-[10px] sm:text-xs flex items-center gap-1 truncate"><Send className="w-2.5 h-2.5 sm:w-3 sm:h-3 flex-shrink-0" />@Anzhe85</span></li>
              </ul>
            </div>
          </div>
          <div className="flex flex-col md:flex-row items-center justify-between pt-4 sm:pt-6 border-t border-slate-800/50 gap-3 md:gap-0">
            <div className="flex items-center gap-2">
              <div className="w-6 h-6 sm:w-7 sm:h-7 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                <Sparkles className="w-3 h-3 sm:w-3.5 sm:h-3.5 text-white" />
              </div>
              <span className="text-white font-semibold text-xs sm:text-sm">{t.brand}</span>
            </div>
            <div className="flex items-center gap-3">
              <a href="https://github.com/aizcspace" target="_blank" rel="noopener noreferrer" className="text-slate-500 hover:text-white transition-colors" title="GitHub">
                <Github className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
              <a href="https://twitter.com/anzhe85" target="_blank" rel="noopener noreferrer" className="text-slate-500 hover:text-white transition-colors" title="Twitter @anzhe85">
                <Twitter className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
              <a href="https://discord.gg/UcdmwYkem" target="_blank" rel="noopener noreferrer" className="text-slate-500 hover:text-white transition-colors" title="Discord">
                <MessageCircle className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
              <a href="https://t.me/aizcspace" target="_blank" rel="noopener noreferrer" className="text-slate-500 hover:text-white transition-colors" title="Telegram @aizcspace">
                <Send className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
              <a href="mailto:admin@aizcspace.com" className="text-slate-500 hover:text-white transition-colors" title="Email: admin@aizcspace.com">
                <Mail className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
              <a href="https://www.aizcspace.com" target="_blank" rel="noopener noreferrer" className="text-slate-500 hover:text-white transition-colors" title="Website">
                <Globe className="w-3.5 h-3.5 sm:w-4 sm:h-4" />
              </a>
            </div>
            <p className="text-slate-500 text-[10px] sm:text-xs">
              {t.footer.copyright}
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
};

export default HomePage;
