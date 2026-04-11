import { Link } from 'react-router-dom';
import { useEffect, useRef, useState } from 'react';
import {
  Coins,
  TrendingUp,
  PieChart,
  Zap,
  Users,
  Star,
  Shield,
  Award,
  Activity,
  Crown,
  Gift,
  CheckCircle,
  BarChart3,
  Lock,
  Pickaxe,
  Code,
  ArrowRight,
  Rocket,
  BookOpen,
  FileText
} from 'lucide-react';
import { Card, CardContent } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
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

    const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4', '#f59e0b'];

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

export function TokenEconomyPreview() {
  const { isZh } = useLanguage();
  const visibleSections = useScrollAnimation();

  const features = [
    {
      icon: Pickaxe,
      title: isZh ? '开发贡献' : 'Development',
      desc: isZh ? '参与项目开发获得代币奖励' : 'Earn tokens by contributing to projects',
      color: 'from-blue-500 to-cyan-500'
    },
    {
      icon: Users,
      title: isZh ? '服务贡献' : 'Services',
      desc: isZh ? '发布工作流和API服务获得奖励' : 'Earn by publishing workflows and APIs',
      color: 'from-green-500 to-emerald-500'
    },
    {
      icon: Star,
      title: isZh ? '推广奖励' : 'Promotion',
      desc: isZh ? '推广平台获得代币奖励' : 'Earn tokens by promoting the platform',
      color: 'from-pink-500 to-rose-500'
    },
    {
      icon: Award,
      title: isZh ? '人才奖励' : 'Talent',
      desc: isZh ? '发布人才信息获得奖励' : 'Earn by publishing talent profiles',
      color: 'from-purple-500 to-violet-500'
    }
  ];

  const mechanisms = [
    { icon: Code, title: isZh ? '开发贡献' : 'Development', color: 'from-blue-500 to-cyan-500' },
    { icon: Zap, title: isZh ? '服务消费' : 'Service Usage', color: 'from-green-500 to-emerald-500' },
    { icon: Shield, title: isZh ? 'BUG提交' : 'Bug Reports', color: 'from-red-500 to-pink-500' },
    { icon: Activity, title: isZh ? '应用部署' : 'Deployment', color: 'from-indigo-500 to-blue-500' },
    { icon: Crown, title: isZh ? '治理参与' : 'Governance', color: 'from-slate-500 to-gray-500' },
    { icon: Gift, title: isZh ? '社区贡献' : 'Community', color: 'from-amber-500 to-yellow-500' }
  ];

  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <ParticleBackground />

      <div className="relative z-10 py-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Header */}
          <div className="text-center mb-16">
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-yellow-500/10 border border-yellow-500/20 mb-6">
              <Coins className="w-4 h-4 text-yellow-400" />
              <span className="text-sm text-yellow-400">
                {isZh ? '代币经济' : 'Token Economy'}
              </span>
            </div>
            <h1 className="text-4xl md:text-6xl font-bold text-white mb-6">
              {isZh ? '代币经济生态' : 'Token Economy Ecosystem'}
            </h1>
            <p className="text-xl text-slate-400 max-w-3xl mx-auto">
              {isZh
                ? '通过多种方式参与生态建设，获得AIZC代币奖励'
                : 'Participate in ecosystem building in multiple ways and earn AIZC token rewards'}
            </p>

            {/* 文档和白皮书按钮 */}
            <div className="flex flex-wrap items-center justify-center gap-4 mt-8">
              <a href="#docs" className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-slate-800/80 border border-slate-700/50 text-slate-300 hover:bg-slate-700/80 hover:text-white transition-all">
                <BookOpen className="w-5 h-5" />
                {isZh ? '查看文档' : 'Documentation'}
              </a>
              <a href="#whitepaper" className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-slate-800/80 border border-slate-700/50 text-slate-300 hover:bg-slate-700/80 hover:text-white transition-all">
                <FileText className="w-5 h-5" />
                {isZh ? '白皮书' : 'Whitepaper'}
              </a>
            </div>
          </div>

          {/* Features */}
          <section id="features" data-animate className="mb-20">
            <div className="text-center mb-12">
              <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-4">
                {isZh ? '奖励机制' : 'Reward Mechanisms'}
              </Badge>
              <h2 className="text-3xl font-bold text-white">
                {isZh ? '获得代币的方式' : 'Ways to Earn Tokens'}
              </h2>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
              {features.map((feature, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('features') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${feature.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-6">
                    <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${feature.color} p-3 mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <feature.icon className="w-6 h-6 text-white" />
                    </div>
                    <h3 className="text-lg font-bold text-white mb-2 group-hover:text-yellow-400 transition-colors">{feature.title}</h3>
                    <p className="text-slate-400 text-sm">{feature.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* Mechanisms */}
          <section id="mechanisms" data-animate className="mb-20">
            <div className="text-center mb-12">
              <Badge className="bg-yellow-500/20 text-yellow-400 border-yellow-500/30 mb-4">
                {isZh ? '挖矿机制' : 'Mining Mechanisms'}
              </Badge>
              <h2 className="text-3xl font-bold text-white">
                {isZh ? '生态挖矿' : 'Ecosystem Mining'}
              </h2>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {mechanisms.map((mechanism, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-700 hover:-translate-y-2 ${
                    visibleSections.has('mechanisms') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${mechanism.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-6">
                    <div className="flex items-center gap-4">
                      <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${mechanism.color} p-3 group-hover:scale-110 transition-transform duration-300`}>
                        <mechanism.icon className="w-6 h-6 text-white" />
                      </div>
                      <h3 className="text-lg font-bold text-white group-hover:text-yellow-400 transition-colors">{mechanism.title}</h3>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          </section>

          {/* CTA */}
          <section className="text-center">
            <div className="relative p-12 rounded-3xl bg-gradient-to-br from-yellow-500/10 via-orange-500/10 to-amber-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-yellow-500/5 to-orange-500/5" />
              <div className="absolute top-0 right-0 w-64 h-64 bg-yellow-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-64 h-64 bg-orange-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-16 h-16 mx-auto rounded-2xl bg-gradient-to-br from-yellow-500 to-orange-500 flex items-center justify-center mb-6">
                  <Rocket className="w-8 h-8 text-white" />
                </div>
                <h2 className="text-3xl font-bold text-white mb-4">
                  {isZh ? '开始赚取AIZC' : 'Start Earning AIZC'}
                </h2>
                <p className="text-slate-400 mb-8 max-w-2xl mx-auto">
                  {isZh ? '加入AI孵化器生态，通过贡献获得代币奖励' : 'Join AI Incubator ecosystem and earn tokens through contributions'}
                </p>
                <div className="flex flex-wrap items-center justify-center gap-4">
                  <Link to="/auth/login">
                    <Button size="lg" className="bg-gradient-to-r from-yellow-500 to-orange-500 hover:from-yellow-600 hover:to-orange-600 text-white px-8">
                      {isZh ? '立即参与' : 'Get Started'}
                      <ArrowRight className="w-4 h-4 ml-2" />
                    </Button>
                  </Link>
                  <Link to="/docs">
                    <Button size="lg" variant="outline" className="border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white px-8">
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
