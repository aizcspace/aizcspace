import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Factory,
  Brain,
  Users,
  Shield,
  Zap,
  ArrowRight,
  Cpu,
  Network,
  Lock,
  Workflow,
  Coins,
  Globe,
  Megaphone,
  Gift,
  TrendingUp,
  CheckCircle,
  Server,
  Radio,
  Box,
  Target,
  Sparkles,
  ChevronDown,
  Wallet,
  Clock,
  RefreshCw,
  AlertCircle,
  Layers,
  Database,
  FileText,
  ArrowDown,
  Package,
  Truck,
  Star,
  MessageSquare,
  Scale,
  Code,
  ShoppingBag,
  Handshake,
  Percent,
  Play,
  Pause,
  RotateCcw,
  ChevronRight,
  Terminal,
} from 'lucide-react';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';

/**
 * AI智创工厂 - 联邦学习驱动的C2M供需撮合平台
 *
 * 核心理念：
 * 1. 联邦学习隐私保护 - 原始数据不出设备
 * 2. ERC 8004 AGENT身份 - 链上可验证信誉
 * 3. X402无感支付 - 里程碑担保释放
 * 4. C2M直连制造与服务 - 去中介化
 */

// 多语言文本
const texts = {
  zh: {
    brand: 'AI智创工厂',
    hero: {
      badge: '联邦学习驱动的C2M制造+服务平台',
      title1: '从',
      titleHighlight: '隐私感知',
      title2: '到智能交付',
      subtitle: 'AI智创工厂是Web3原生的C2M（Consumer-to-Manufacturer/Service）平台\n通过联邦学习聚合分布式需求，AGENT自主谈判，担保交易保障\n实现消费者直连AI智能工厂和服务商的端到端闭环',
      cta1: '进入控制台',
      cta2: '一键接入',
      quickStart: '快速开始',
      installCommand: 'npm install -g @aizc/coder && aizc login',
    },
    business: {
      title: '双轮驱动商业模式',
      subtitle: 'C2M直连制造/服务 + 广告收益分成，创造多方共赢生态',
      models: [
        {
          icon: Network,
          name: 'C2M供需撮合',
          desc: '消费者AGENT直连工厂AGENT和服务商AGENT，去除中间环节',
          revenue: '平台收取交易手续费 2%',
          highlight: '工厂/服务商降价15%，消费者节省20%',
          participants: [
            { icon: Factory, name: '生产型企业', desc: '智能制造工厂' },
            { icon: Code, name: '开发服务商', desc: '软件开发/AI训练' },
            { icon: Truck, name: '物流服务商', desc: '仓储/配送/货运' },
            { icon: Shield, name: '金融保险', desc: '供应链金融/保险' },
          ],
        },
        {
          icon: Megaphone,
          name: '广告撮合引擎',
          desc: '精准需求匹配投放，90%广告收益归用户AGENT所有',
          revenue: '平台收取广告费分成 10%',
          highlight: '用户看广告赚钱，广告主精准触达',
          participants: [
            { icon: Users, name: '用户AGENT', desc: '看广告获得收益' },
            { icon: Target, name: '广告主', desc: '精准投放需求方' },
            { icon: Brain, name: 'AI匹配', desc: '联邦学习推荐' },
            { icon: Coins, name: '收益分成', desc: '用户拿90%' },
          ],
        },
      ],
    },
    process: {
      title: '七步业务流程',
      subtitle: '从需求感知到智能交付的完整闭环（支持实体商品+数字服务）',
      steps: [
        {
          icon: Radio,
          title: '需求感知',
          desc: 'OpenClaw设备本地训练，只上传模型梯度',
          detail: '智能家居/可穿戴/车载/工业IoT',
          type: 'privacy',
          examples: ['智能冰箱感知食材需求', '可穿戴设备感知健康需求', '工业设备感知备件需求']
        },
        {
          icon: Users,
          title: 'AGENT注册',
          desc: 'ERC 8004身份验证，链上信誉评分',
          detail: 'Consumer/Factory/Developer/Service',
          type: 'identity',
          examples: ['消费者AGENT', '工厂AGENT', '开发者AGENT', '服务商AGENT']
        },
        {
          icon: Brain,
          title: '智能撮合',
          desc: 'AGENT自主谈判价格、交期、质量标准',
          detail: 'AI匹配算法 + 信誉加权排序',
          type: 'matching',
          examples: ['价格谈判', '交付周期协商', '质量标准确认']
        },
        {
          icon: FileText,
          title: '合约签署',
          desc: '双方AGENT数字签名，上链存证',
          detail: '不可篡改的链上智能合约',
          type: 'contract',
          examples: ['服务条款确认', '里程碑定义', '交付标准约定']
        },
        {
          icon: Wallet,
          title: '资金质押',
          desc: '用户付款进入智能合约托管（X402协议）',
          detail: '确认收货/交付前资金锁定',
          type: 'escrow',
          examples: ['全额托管', '里程碑分期', '流式支付']
        },
        {
          icon: Factory,
          title: '履约交付',
          desc: '生产企业/服务商按合约执行',
          detail: '实体商品生产发货 or 数字服务交付',
          type: 'execution',
          examples: ['工厂生产发货', '软件开发交付', '咨询报告提交']
        },
        {
          icon: Package,
          title: '确认释放',
          desc: '用户确认收货/服务验收，资金释放',
          detail: '7天申诉期保障消费者权益',
          type: 'release',
          examples: ['商品签收确认', '服务验收通过', '自动释放机制']
        },
      ],
    },
    escrow: {
      title: 'X402担保支付',
      subtitle: '基于X402协议的无感支付，支持三种支付模式',
      intro: 'X402是一种无感支付协议，支持预付款托管、里程碑支付、流式支付三种模式。资金由智能合约托管，确认收货后自动释放，全程无需人工干预。',
      modes: [
        {
          icon: Lock,
          name: '预付款托管',
          desc: '适用于实体商品交易，用户付款后资金锁定，工厂开始生产',
          color: 'blue',
          useCase: '实体商品制造'
        },
        {
          icon: CheckCircle,
          name: '里程碑支付',
          desc: '按项目阶段分批释放：30%设计确认、40%生产完成、30%交付验收',
          color: 'green',
          useCase: '软件开发/定制服务'
        },
        {
          icon: RefreshCw,
          name: '流式支付',
          desc: '按时间/用量计费，实时结算，适用于持续服务',
          color: 'purple',
          useCase: '算力租赁/持续咨询'
        },
      ],
      flow: {
        title: '资金流转',
        steps: [
          { name: '付款质押', icon: Wallet, desc: '用户付款到合约' },
          { name: '工厂生产', icon: Factory, desc: '企业开始履约' },
          { name: '发货交付', icon: Truck, desc: '商品/服务交付' },
          { name: '确认收货', icon: CheckCircle, desc: '用户验收确认' },
          { name: '资金释放', icon: Unlock, desc: '合约自动释放' },
          { name: '企业提现', icon: Coins, desc: '资金到账' },
        ],
      },
      states: [
        { name: '已质押', desc: '资金锁定在智能合约', color: 'yellow' },
        { name: '生产中', desc: '企业开始履约生产', color: 'blue' },
        { name: '已发货', desc: '物流运输中/服务执行', color: 'purple' },
        { name: '已送达', desc: '等待用户确认', color: 'orange' },
        { name: '已完成', desc: '资金释放可提现', color: 'green' },
      ],
      rules: [
        { icon: Clock, title: '7天申诉期', desc: '确认收货后7天内可发起申诉' },
        { icon: Scale, title: 'DAO+AI仲裁', desc: '争议由平台DAO+AI辅助裁决' },
        { icon: Shield, title: '资金托管', desc: '平台无法挪用，合约自动执行' },
        { icon: AlertCircle, title: '自动释放', desc: '7天无申诉自动释放给企业' },
      ],
      code: {
        title: 'X402支付头示例',
        content: `{
  "scheme": "escrow",
  "network": "base",
  "token": "USDC",
  "amount": "1000000",
  "recipient": "0xFactoryAgent...",
  "agentDID": "did:gaas:0xConsumer...",
  "milestones": [
    { "percent": 30, "trigger": "design_approved" },
    { "percent": 40, "trigger": "production_done" },
    { "percent": 30, "trigger": "delivery_confirmed" }
  ]
}`,
      },
    },
    architecture: {
      title: '五层技术架构',
      subtitle: '从感知到支付的完整技术栈',
      layers: [
        { icon: Radio, title: '感知层', desc: 'OpenClaw设备网络\n本地训练，梯度聚合', color: 'from-blue-500 to-cyan-500' },
        { icon: Brain, title: '联邦学习层', desc: 'FedAvg算法\n全局需求模型聚合', color: 'from-purple-500 to-pink-500' },
        { icon: Users, title: 'AGENT层', desc: 'ERC 8004身份\n自主谈判，信誉评分', color: 'from-green-500 to-emerald-500' },
        { icon: Workflow, title: '撮合引擎', desc: '智能匹配\n价格/交期/质量谈判', color: 'from-orange-500 to-red-500' },
        { icon: Shield, title: '合约层', desc: 'C2MEscrow担保\n里程碑释放，纠纷仲裁', color: 'from-indigo-500 to-violet-500' },
      ],
    },
    agents: {
      title: '四类AGENT协同',
      subtitle: '生产+服务双生态，构建完整供需网络',
      types: [
        { icon: Users, name: 'Consumer AGENT', role: '需求方', desc: '个人用户设备代理，发布需求，参与联邦学习', color: 'from-blue-500 to-cyan-500' },
        { icon: Factory, name: 'Factory AGENT', role: '生产供给方', desc: '智能制造工厂代理，提供实体商品产能', color: 'from-green-500 to-emerald-500' },
        { icon: Code, name: 'Developer AGENT', role: '服务供给方', desc: '开发者代理，提供软件开发、AI训练等数字服务', color: 'from-purple-500 to-pink-500' },
        { icon: Truck, name: 'Service AGENT', role: '配套服务商', desc: '物流/金融/保险/咨询等配套服务代理', color: 'from-orange-500 to-red-500' },
      ],
    },
    privacy: {
      title: '隐私保护',
      subtitle: '联邦学习确保原始数据永不离开设备',
      features: [
        { icon: Lock, title: '本地训练', desc: '原始数据在设备本地处理，不上传云端' },
        { icon: Database, title: '梯度聚合', desc: '只上传模型梯度，无法反推原始数据' },
        { icon: Shield, title: '差分隐私', desc: '添加噪声保护个体隐私' },
        { icon: Server, title: '全局模型', desc: '聚合后分发全局需求预测模型' },
      ],
    },
    features: {
      title: '平台核心特性',
      subtitle: 'Join early ecosystem, become a founding AGENT',
      items: [
        { label: '联邦学习', value: 'Privacy First', desc: 'Raw data never leaves device' },
        { label: 'AGENT身份', value: 'ERC 8004', desc: 'On-chain verifiable reputation' },
        { label: '担保交易', value: 'X402', desc: 'Milestone fund release' },
        { label: '收益分成', value: '90%', desc: 'Ad revenue to users' },
        { label: '角色类型', value: '4 Types', desc: 'Consumer/Factory/Dev/Service' },
        { label: '支付模式', value: '3 Modes', desc: 'Escrow/Milestone/Streaming' },
      ],
    },
    advantages: {
      title: '核心优势',
      subtitle: '相比传统制造与电商平台',
      items: [
        { icon: Lock, title: '隐私保护', desc: '联邦学习，原始数据不出设备' },
        { icon: Coins, title: '成本降低', desc: '去中介化，直连生产/服务商' },
        { icon: Shield, title: '交易安全', desc: '智能合约担保，确认后付款' },
        { icon: Zap, title: '响应快速', desc: 'AGENT 7×24小时自动谈判' },
        { icon: Gift, title: '用户收益', desc: '看广告赚收益，90%归用户' },
        { icon: Globe, title: '全球网络', desc: '连接全球AI工厂与服务商' },
      ],
    },
    cta: {
      title: '准备好加入AI智创工厂了吗？',
      subtitle: '选择您的角色，加入去中心化制造+服务网络',
      consumer: '我是消费者',
      factory: '我是生产企业',
      developer: '我是服务商',
    },
    footer: {
      docs: '技术文档',
      whitepaper: '白皮书',
      github: 'GitHub',
      console: '进入控制台',
    },
  },
  en: {
    brand: 'AI Intelligent Factory',
    hero: {
      badge: 'Federated Learning Powered C2M Manufacturing + Service Platform',
      title1: 'From',
      titleHighlight: 'Privacy Sensing',
      title2: 'to Smart Delivery',
      subtitle: 'AI Intelligent Factory is a Web3-native C2M platform\nAggregating distributed demand via federated learning\nAGENT autonomous negotiation with escrow transaction protection',
      cta1: 'Enter Console',
      cta2: 'Quick Start',
      quickStart: 'Quick Start',
      installCommand: 'npm install -g @aizc/coder && aizc login',
    },
    business: {
      title: 'Dual-Wheel Business Model',
      subtitle: 'C2M Direct Manufacturing/Service + Ad Revenue Share',
      models: [
        {
          icon: Network,
          name: 'C2M Matching',
          desc: 'Consumer AGENT directly connects to Factory/Service AGENT',
          revenue: 'Platform Transaction Fee 2%',
          highlight: 'Factory saves 15%, Consumer saves 20%',
          participants: [
            { icon: Factory, name: 'Manufacturing', desc: 'Smart factories' },
            { icon: Code, name: 'Developers', desc: 'Software/AI services' },
            { icon: Truck, name: 'Logistics', desc: 'Warehousing/Delivery' },
            { icon: Shield, name: 'Finance', desc: 'Supply chain finance' },
          ],
        },
        {
          icon: Megaphone,
          name: 'Ad Matching',
          desc: 'Precision targeting, 90% revenue to user AGENTs',
          revenue: 'Platform Ad Fee Share 10%',
          highlight: 'Users earn by viewing ads',
          participants: [
            { icon: Users, name: 'User AGENT', desc: 'Earn by viewing ads' },
            { icon: Target, name: 'Advertisers', desc: 'Precise targeting' },
            { icon: Brain, name: 'AI Matching', desc: 'Federated learning' },
            { icon: Coins, name: 'Revenue Share', desc: 'Users get 90%' },
          ],
        },
      ],
    },
    process: {
      title: 'Seven-Step Process',
      subtitle: 'Complete cycle from demand sensing to smart delivery',
      steps: [
        { icon: Radio, title: 'Demand Sensing', desc: 'OpenClaw local training, only gradients uploaded', detail: 'Smart home/Wearable/Vehicle/Industrial IoT', type: 'privacy', examples: ['Smart fridge senses food needs', 'Wearable senses health needs', 'Industrial equipment senses spare parts needs'] },
        { icon: Users, title: 'AGENT Registration', desc: 'ERC 8004 identity, on-chain reputation', detail: 'Consumer/Factory/Developer/Service', type: 'identity', examples: ['Consumer AGENT', 'Factory AGENT', 'Developer AGENT', 'Service AGENT'] },
        { icon: Brain, title: 'Smart Matching', desc: 'AGENT autonomously negotiates price/delivery/quality', detail: 'AI matching + reputation weighting', type: 'matching', examples: ['Price negotiation', 'Delivery schedule', 'Quality standards'] },
        { icon: FileText, title: 'Contract Signing', desc: 'Both AGENTs digitally sign, on-chain evidence', detail: 'Immutable on-chain contract', type: 'contract', examples: ['Service terms', 'Milestones', 'Delivery standards'] },
        { icon: Wallet, title: 'Fund Staking', desc: 'User payment locked in smart contract escrow', detail: 'Funds locked until confirmation', type: 'escrow', examples: ['Full escrow', 'Milestone payments', 'Streaming payment'] },
        { icon: Factory, title: 'Fulfillment', desc: 'Factory/Service provider executes contract', detail: 'Physical goods or digital services', type: 'execution', examples: ['Factory production', 'Software delivery', 'Consulting report'] },
        { icon: Package, title: 'Confirmation', desc: 'User confirms receipt/service acceptance', detail: '7-day dispute window', type: 'release', examples: ['Goods receipt', 'Service acceptance', 'Auto release'] },
      ],
    },
    escrow: {
      title: 'X402 Escrow Payment',
      subtitle: 'Seamless payment with three modes',
      intro: 'X402 is a seamless payment protocol supporting three modes: escrow prepayment, milestone payment, and streaming payment.',
      modes: [
        { icon: Lock, name: 'Escrow', desc: 'For physical goods, funds locked after payment', color: 'blue', useCase: 'Physical Manufacturing' },
        { icon: CheckCircle, name: 'Milestone', desc: 'Release by stages: 30% design, 40% production, 30% delivery', color: 'green', useCase: 'Software/Custom Service' },
        { icon: RefreshCw, name: 'Streaming', desc: 'Per-second billing for continuous services', color: 'purple', useCase: 'Compute/Consulting' },
      ],
      flow: {
        title: 'Fund Flow',
        steps: [
          { name: 'Stake', icon: Wallet, desc: 'User pays to contract' },
          { name: 'Produce', icon: Factory, desc: 'Provider starts work' },
          { name: 'Deliver', icon: Truck, desc: 'Goods/Services delivered' },
          { name: 'Confirm', icon: CheckCircle, desc: 'User confirms receipt' },
          { name: 'Release', icon: Unlock, desc: 'Auto release by contract' },
          { name: 'Withdraw', icon: Coins, desc: 'Funds available' },
        ],
      },
      states: [
        { name: 'Staked', desc: 'Funds locked in smart contract', color: 'yellow' },
        { name: 'Producing', desc: 'Provider starts production', color: 'blue' },
        { name: 'Shipped', desc: 'In transit/Executing', color: 'purple' },
        { name: 'Delivered', desc: 'Awaiting confirmation', color: 'orange' },
        { name: 'Completed', desc: 'Funds released', color: 'green' },
      ],
      rules: [
        { icon: Clock, title: '7-Day Window', desc: 'Dispute can be filed within 7 days' },
        { icon: Scale, title: 'DAO+AI Arbitration', desc: 'Disputes resolved by DAO + AI' },
        { icon: Shield, title: 'Escrow', desc: 'Platform cannot access funds' },
        { icon: AlertCircle, title: 'Auto Release', desc: 'Auto release after 7 days' },
      ],
      code: {
        title: 'X402 Payment Header Example',
        content: `{
  "scheme": "escrow",
  "network": "base",
  "token": "USDC",
  "amount": "1000000",
  "recipient": "0xFactoryAgent...",
  "agentDID": "did:gaas:0xConsumer...",
  "milestones": [
    { "percent": 30, "trigger": "design_approved" },
    { "percent": 40, "trigger": "production_done" },
    { "percent": 30, "trigger": "delivery_confirmed" }
  ]
}`,
      },
    },
    architecture: {
      title: 'Five-Layer Architecture',
      subtitle: 'Complete stack from sensing to payment',
      layers: [
        { icon: Radio, title: 'Perception', desc: 'OpenClaw device network\nLocal training, gradient aggregation', color: 'from-blue-500 to-cyan-500' },
        { icon: Brain, title: 'Federated', desc: 'FedAvg algorithm\nGlobal demand model', color: 'from-purple-500 to-pink-500' },
        { icon: Users, title: 'AGENT', desc: 'ERC 8004 identity\nAutonomous negotiation', color: 'from-green-500 to-emerald-500' },
        { icon: Workflow, title: 'Matching', desc: 'Smart matching\nPrice/delivery/quality', color: 'from-orange-500 to-red-500' },
        { icon: Shield, title: 'Contract', desc: 'C2MEscrow guarantee\nMilestone release', color: 'from-indigo-500 to-violet-500' },
      ],
    },
    agents: {
      title: 'Four AGENT Types',
      subtitle: 'Manufacturing + Service dual ecosystem',
      types: [
        { icon: Users, name: 'Consumer AGENT', role: 'Demand', desc: 'Personal device agent, publishes demands', color: 'from-blue-500 to-cyan-500' },
        { icon: Factory, name: 'Factory AGENT', role: 'Manufacturing', desc: 'Smart factory agent, provides physical goods', color: 'from-green-500 to-emerald-500' },
        { icon: Code, name: 'Developer AGENT', role: 'Service', desc: 'Developer agent, software/AI services', color: 'from-purple-500 to-pink-500' },
        { icon: Truck, name: 'Service AGENT', role: 'Support', desc: 'Logistics/finance/insurance/consulting', color: 'from-orange-500 to-red-500' },
      ],
    },
    privacy: {
      title: 'Privacy Protection',
      subtitle: 'Federated learning ensures raw data never leaves devices',
      features: [
        { icon: Lock, title: 'Local Training', desc: 'Raw data processed locally' },
        { icon: Database, title: 'Gradient Only', desc: 'Only model gradients uploaded' },
        { icon: Shield, title: 'Differential Privacy', desc: 'Noise added for privacy' },
        { icon: Server, title: 'Global Model', desc: 'Aggregated demand model' },
      ],
    },
    features: {
      title: 'Platform Features',
      subtitle: 'Join early ecosystem',
      items: [
        { label: 'Federated Learning', value: 'Privacy First', desc: 'Raw data never leaves' },
        { label: 'AGENT Identity', value: 'ERC 8004', desc: 'On-chain reputation' },
        { label: 'Escrow', value: 'X402', desc: 'Milestone release' },
        { label: 'Revenue Share', value: '90%', desc: 'Ad revenue to users' },
        { label: 'Role Types', value: '4 Types', desc: 'Consumer/Factory/Dev/Service' },
        { label: 'Payment Modes', value: '3 Modes', desc: 'Escrow/Milestone/Streaming' },
      ],
    },
    advantages: {
      title: 'Advantages',
      subtitle: 'Compared to traditional platforms',
      items: [
        { icon: Lock, title: 'Privacy', desc: 'Federated learning' },
        { icon: Coins, title: 'Lower Cost', desc: 'Disintermediation' },
        { icon: Shield, title: 'Security', desc: 'Smart contract escrow' },
        { icon: Zap, title: 'Fast', desc: 'AGENT 24/7 auto negotiation' },
        { icon: Gift, title: 'Revenue', desc: 'Earn viewing ads, 90% to users' },
        { icon: Globe, title: 'Global', desc: 'Connect global AI factories' },
      ],
    },
    cta: {
      title: 'Ready to join AI Intelligent Factory?',
      subtitle: 'Choose your role',
      consumer: 'I am Consumer',
      factory: 'I am Factory',
      developer: 'I am Service Provider',
    },
    footer: {
      docs: 'Documentation',
      whitepaper: 'Whitepaper',
      github: 'GitHub',
      console: 'Enter Console',
    },
  },
};

// Particle Background Component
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

    const colors = ['#3b82f6', '#8b5cf6', '#10b981', '#f59e0b', '#ec4899'];

    const resize = () => {
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;
    };

    const createParticles = () => {
      particles = [];
      const count = Math.min(50, Math.floor(window.innerWidth / 30));
      for (let i = 0; i < count; i++) {
        particles.push({
          x: Math.random() * canvas.width,
          y: Math.random() * canvas.height,
          vx: (Math.random() - 0.5) * 0.3,
          vy: (Math.random() - 0.5) * 0.3,
          size: Math.random() * 2 + 1,
          opacity: Math.random() * 0.4 + 0.1,
          color: colors[Math.floor(Math.random() * colors.length)],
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

// Scroll Animation Hook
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

// Process Step Connector
const ProcessConnector = ({ index, total }: { index: number; total: number }) => {
  if (index >= total - 1) return null;
  return (
    <div className="hidden lg:flex flex-col items-center justify-center py-2">
      <ArrowDown className="w-6 h-6 text-slate-600 animate-bounce" />
      <div className="w-0.5 h-8 bg-gradient-to-b from-slate-700 to-slate-600" />
    </div>
  );
};

// Business Model Card with Participants
const BusinessModelCard = ({ model, index, isVisible }: { model: any; index: number; isVisible: boolean }) => {
  const { isZh } = useLanguage();
  return (
    <Card
      className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 overflow-hidden h-full ${
        isVisible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
      }`}
      style={{ transition: 'all 0.7s ease-out', transitionDelay: `${index * 150}ms` }}
    >
      <CardContent className="p-4 sm:p-8">
        <div className="flex items-center gap-3 sm:gap-4 mb-4 sm:mb-6">
          <div className="w-10 h-10 sm:w-14 sm:h-14 rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center flex-shrink-0">
            <model.icon className="w-5 h-5 sm:w-7 sm:h-7 text-white" />
          </div>
          <div className="min-w-0">
            <h3 className="text-lg sm:text-2xl font-bold text-white truncate">{model.name}</h3>
          </div>
        </div>

        <p className="text-slate-400 text-sm sm:text-base mb-4 sm:mb-6">{model.desc}</p>

        {/* Participants Grid */}
        <div className="grid grid-cols-2 gap-2 sm:gap-3 mb-4 sm:mb-6">
          {model.participants.map((p: any, idx: number) => (
            <div key={idx} className="flex items-center gap-1.5 sm:gap-2 p-1.5 sm:p-2 rounded-lg bg-slate-800/50 min-w-0">
              <p.icon className="w-3 h-3 sm:w-4 sm:h-4 text-blue-400 flex-shrink-0" />
              <div className="min-w-0 overflow-hidden">
                <p className="text-[10px] sm:text-xs text-white font-medium truncate">{p.name}</p>
                <p className="text-[9px] sm:text-[10px] text-slate-500 truncate">{p.desc}</p>
              </div>
            </div>
          ))}
        </div>

        <div className="bg-slate-800/50 rounded-lg sm:rounded-xl p-3 sm:p-4 mb-3 sm:mb-4">
          <div className="flex items-center justify-between">
            <span className="text-slate-400 text-xs sm:text-sm">{isZh ? '平台收益' : 'Platform Revenue'}</span>
            <Badge variant="secondary" className="bg-blue-500/20 text-blue-400 text-xs">
              {model.revenue}
            </Badge>
          </div>
        </div>

        <div className="flex items-center gap-2 text-green-400">
          <TrendingUp className="w-4 h-4 sm:w-5 sm:h-5 flex-shrink-0" />
          <span className="text-xs sm:text-sm">{model.highlight}</span>
        </div>
      </CardContent>
    </Card>
  );
};

// Process Step Card with Timeline Layout
const ProcessStepCard = ({ step, index, isVisible, isLeft }: { step: any; index: number; isVisible: boolean; isLeft: boolean }) => {
  const typeColors: Record<string, string> = {
    privacy: 'from-blue-500 to-cyan-500',
    identity: 'from-green-500 to-emerald-500',
    matching: 'from-purple-500 to-pink-500',
    contract: 'from-orange-500 to-red-500',
    escrow: 'from-amber-500 to-yellow-500',
    execution: 'from-indigo-500 to-violet-500',
    release: 'from-teal-500 to-cyan-500',
  };

  return (
    <div className={`relative flex flex-col lg:flex-row items-center gap-3 sm:gap-4 lg:gap-8 ${
      isVisible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
    }`}
    style={{ transition: 'all 0.7s ease-out', transitionDelay: `${index * 100}ms` }}
    >
      {/* Mobile: show normal card */}
      <div className="lg:hidden w-full">
        <Card className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-500">
          <CardContent className="p-3 sm:p-5">
            <div className="flex items-start gap-3 sm:gap-4">
              <div className="relative flex-shrink-0">
                <div className={`w-10 h-10 sm:w-14 sm:h-14 rounded-lg sm:rounded-xl bg-gradient-to-br ${typeColors[step.type] || 'from-blue-500 to-purple-500'} flex items-center justify-center`}>
                  <step.icon className="w-4 h-4 sm:w-6 sm:h-6 text-white" />
                </div>
                <div className="absolute -top-1.5 -right-1.5 sm:-top-2 sm:-right-2 w-5 h-5 sm:w-6 sm:h-6 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-[10px] sm:text-xs font-bold text-white">
                  {index + 1}
                </div>
              </div>
              <div className="flex-1 min-w-0">
                <h3 className="text-sm sm:text-lg font-bold text-white mb-0.5 sm:mb-1">{step.title}</h3>
                <p className="text-slate-400 text-xs sm:text-sm mb-0.5 sm:mb-1">{step.desc}</p>
                <p className="text-[10px] sm:text-xs text-slate-500 mb-1.5 sm:mb-2">{step.detail}</p>
                {step.examples && (
                  <div className="flex flex-wrap gap-1">
                    {step.examples.slice(0, 2).map((ex: string, idx: number) => (
                      <span key={idx} className="text-[9px] sm:text-[10px] px-1.5 sm:px-2 py-0.5 rounded-full bg-slate-800 text-slate-400 truncate max-w-[100px]">
                        {ex}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Desktop: alternating timeline layout */}
      <div className={`hidden lg:flex w-full items-center ${isLeft ? 'flex-row' : 'flex-row-reverse'}`}>
        {/* Content side */}
        <div className="w-[calc(50%-40px)]">
          <Card className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-500 ${
            isLeft ? 'mr-auto' : 'ml-auto'
          }`}>
            <CardContent className="p-4 sm:p-6">
              <div className="flex items-start gap-3 sm:gap-4">
                <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-lg sm:rounded-xl bg-gradient-to-br ${typeColors[step.type] || 'from-blue-500 to-purple-500'} flex items-center justify-center flex-shrink-0`}>
                  <step.icon className="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1.5 sm:mb-2">
                    <span className="w-5 h-5 sm:w-6 sm:h-6 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-[10px] sm:text-xs font-bold text-white">
                      {index + 1}
                    </span>
                    <h3 className="text-base sm:text-lg font-bold text-white">{step.title}</h3>
                  </div>
                  <p className="text-slate-400 text-xs sm:text-sm mb-0.5 sm:mb-1">{step.desc}</p>
                  <p className="text-[10px] sm:text-xs text-slate-500 mb-2 sm:mb-3">{step.detail}</p>
                  {step.examples && (
                    <div className="flex flex-wrap gap-1 sm:gap-1.5">
                      {step.examples.map((ex: string, idx: number) => (
                        <span key={idx} className="text-[9px] sm:text-[10px] px-1.5 sm:px-2 py-0.5 rounded-full bg-slate-800 text-slate-400 truncate max-w-[120px]">
                          {ex}
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Center node */}
        <div className="w-16 sm:w-20 flex-shrink-0 flex justify-center">
          <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-full bg-gradient-to-br ${typeColors[step.type] || 'from-blue-500 to-purple-500'} flex items-center justify-center shadow-lg shadow-purple-500/30 z-10`}>
            <span className="text-white font-bold text-xs sm:text-sm">{index + 1}</span>
          </div>
        </div>

        {/* Empty side for balance */}
        <div className="w-[calc(50%-40px)]" />
      </div>
    </div>
  );
};

// Payment Mode Card
const PaymentModeCard = ({ mode, index }: { mode: any; index: number }) => {
  const colorClasses: Record<string, { bg: string; text: string; border: string }> = {
    blue: { bg: 'bg-blue-500/20', text: 'text-blue-400', border: 'border-blue-500/30' },
    green: { bg: 'bg-green-500/20', text: 'text-green-400', border: 'border-green-500/30' },
    purple: { bg: 'bg-purple-500/20', text: 'text-purple-400', border: 'border-purple-500/30' },
  };
  const colors = colorClasses[mode.color] || colorClasses.blue;

  return (
    <Card className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:${colors.border} transition-all duration-500 h-full`}>
      <CardContent className="p-6">
        <div className={`w-12 h-12 rounded-xl ${colors.bg} flex items-center justify-center mb-4`}>
          <mode.icon className={`w-6 h-6 ${colors.text}`} />
        </div>
        <Badge className={`mb-2 ${colors.bg} ${colors.text} border-0`}>{mode.useCase}</Badge>
        <h3 className="text-lg font-bold text-white mb-2">{mode.name}</h3>
        <p className="text-slate-400 text-sm">{mode.desc}</p>
      </CardContent>
    </Card>
  );
};

// Fund Flow Visualization - Timeline Style
const FundFlowVisualization = ({ steps }: { steps: any[] }) => {
  return (
    <div className="relative">
      {/* Progress line background */}
      <div className="hidden md:block absolute top-[28px] left-0 right-0 h-1 bg-slate-800 rounded-full" />
      <div className="hidden md:block absolute top-[28px] left-0 h-1 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 rounded-full" style={{ width: '100%' }} />

      <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
        {steps.map((step, index) => (
          <div key={index} className="relative flex flex-col items-center text-center group">
            {/* Step node */}
            <div className="relative z-10 w-14 h-14 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-3 shadow-lg shadow-purple-500/20 group-hover:scale-110 transition-transform duration-300">
              <step.icon className="w-6 h-6 text-white" />
            </div>

            {/* Step number badge */}
            <div className="absolute -top-1 -right-1 w-5 h-5 rounded-full bg-slate-800 border border-slate-600 flex items-center justify-center text-[10px] font-bold text-slate-400">
              {index + 1}
            </div>

            {/* Step content */}
            <h4 className="text-white font-semibold text-sm mb-1">{step.name}</h4>
            <p className="text-slate-500 text-xs">{step.desc}</p>
          </div>
        ))}
      </div>
    </div>
  );
};

// Import missing icon
import { Unlock } from 'lucide-react';

export function AIFactoryPage() {
  const { language, isZh } = useLanguage();
  const t = texts[language];
  const visibleSections = useScrollAnimation();

  return (
    <div className="relative h-screen overflow-y-auto snap-y snap-mandatory scroll-smooth" id="aifactory-page">
      <ParticleBackground />

      <div className="relative z-10">
        {/* Navigation */}
        <nav className="fixed top-0 left-0 right-0 z-50 bg-slate-950/80 backdrop-blur-md border-b border-slate-800/50">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div className="flex items-center justify-between h-16">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                  <Factory className="w-5 h-5 text-white" />
                </div>
                <span className="text-white font-bold text-lg">{t.brand}</span>
              </div>
              <div className="flex items-center gap-4">
                <Link to="/docs" className="text-slate-400 hover:text-white transition-colors text-sm">
                  {t.footer.docs}
                </Link>
                <Link to="/whitepaper" className="text-slate-400 hover:text-white transition-colors text-sm">
                  {t.footer.whitepaper}
                </Link>
                <Link to="/console">
                  <Button size="sm" className="bg-gradient-to-r from-blue-500 to-purple-500 text-white">
                    {t.footer.console}
                    <ArrowRight className="w-4 h-4 ml-1" />
                  </Button>
                </Link>
              </div>
            </div>
          </div>
        </nav>

        {/* Hero Section */}
        <section className="min-h-screen flex items-center justify-center pt-20 sm:pt-16 px-4 sm:px-6 lg:px-8 snap-start">
          <div className="max-w-5xl mx-auto text-center">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 sm:px-4 sm:py-2 rounded-full bg-blue-500/10 border border-blue-500/20 mb-6 sm:mb-8">
              <Sparkles className="w-3 h-3 sm:w-4 sm:h-4 text-blue-400" />
              <span className="text-xs sm:text-sm text-blue-400">{t.hero.badge}</span>
            </div>
            <h1 className="text-2xl sm:text-4xl lg:text-6xl font-bold text-white mb-6 sm:mb-8 leading-tight">
              {t.hero.title1}
              <span className="text-transparent bg-clip-text bg-gradient-to-r from-blue-400 via-purple-400 to-pink-400">
                {' '}{t.hero.titleHighlight}{' '}
              </span>
              {t.hero.title2}
            </h1>
            <p className="text-sm sm:text-lg lg:text-xl text-slate-400 max-w-3xl mx-auto mb-8 sm:mb-12 whitespace-pre-line px-2 sm:px-0">
              {t.hero.subtitle}
            </p>
            <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4 mb-6 sm:mb-8 px-4 sm:px-0">
              <Link to="/console" className="w-full sm:w-auto">
                <Button
                  size="lg"
                  className="w-full sm:w-auto bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl shadow-lg shadow-purple-500/25"
                >
                  <Factory className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                  {t.hero.cta1}
                </Button>
              </Link>
              <Button
                size="lg"
                variant="outline"
                className="w-full sm:w-auto border-slate-600 text-slate-300 hover:bg-slate-800 hover:text-white px-6 sm:px-8 py-5 sm:py-6 text-base sm:text-lg rounded-xl"
                onClick={() => document.getElementById('quick-start')?.scrollIntoView({ behavior: 'smooth' })}
              >
                <Code className="w-4 h-4 sm:w-5 sm:h-5 mr-2" />
                {t.hero.cta2}
              </Button>
            </div>

            {/* Quick Start Command */}
            <div id="quick-start" className="max-w-2xl mx-auto px-2 sm:px-0">
              <Card className="bg-slate-950/80 border-slate-700/50 backdrop-blur-xl overflow-hidden">
                <CardContent className="p-0">
                  <div className="flex items-center justify-between px-3 sm:px-4 py-2.5 sm:py-3 bg-slate-900/80 border-b border-slate-800">
                    <div className="flex items-center gap-2">
                      <Terminal className="w-3.5 h-3.5 sm:w-4 sm:h-4 text-green-400" />
                      <span className="text-xs sm:text-sm text-slate-300">{t.hero.quickStart}</span>
                    </div>
                    <button
                      onClick={() => {
                        navigator.clipboard.writeText(t.hero.installCommand);
                        alert('已复制到剪贴板');
                      }}
                      className="text-[10px] sm:text-xs px-2 sm:px-3 py-1 rounded bg-slate-800 text-slate-400 hover:text-white hover:bg-slate-700 transition-colors"
                    >
                      复制
                    </button>
                  </div>
                  <pre className="p-3 sm:p-4 text-xs sm:text-sm text-green-400 font-mono overflow-x-auto bg-slate-950">
                    <code>$ {t.hero.installCommand}</code>
                  </pre>
                </CardContent>
              </Card>
            </div>

            {/* Scroll hint */}
            <div className="absolute bottom-6 sm:bottom-8 left-1/2 -translate-x-1/2 animate-bounce cursor-pointer" onClick={() => document.getElementById('business')?.scrollIntoView({ behavior: 'smooth' })}>
              <ChevronDown className="w-5 h-5 sm:w-6 sm:h-6 text-slate-500" />
            </div>
          </div>
        </section>

        {/* Business Model Section */}
        <section id="business" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 bg-slate-950/50 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-green-500/20 text-green-400 border-green-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Business Model
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.business.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.business.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-8">
              {t.business.models.map((model, index) => (
                <BusinessModelCard
                  key={index}
                  model={model}
                  index={index}
                  isVisible={visibleSections.has('business')}
                />
              ))}
            </div>
          </div>
        </section>

        {/* Business Process Section */}
        <section id="process" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-purple-500/20 text-purple-400 border-purple-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Process
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.process.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.process.subtitle}
              </p>
            </div>

            {/* Process Flow - Vertical timeline layout */}
            <div className="relative">
              {/* Timeline line - hidden on mobile */}
              <div className="hidden lg:block absolute left-1/2 transform -translate-x-1/2 top-0 bottom-0 w-1 bg-gradient-to-b from-blue-500/50 via-purple-500/50 to-pink-500/50" />

              <div className="space-y-6 sm:space-y-8 lg:space-y-12">
                {t.process.steps.map((step, index) => (
                  <ProcessStepCard
                    key={index}
                    step={step}
                    index={index}
                    isVisible={visibleSections.has('process')}
                    isLeft={index % 2 === 0}
                  />
                ))}
              </div>
            </div>
          </div>
        </section>

        {/* Escrow Payment Section */}
        <section id="escrow" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 bg-slate-950/50 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-amber-500/20 text-amber-400 border-amber-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Escrow
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.escrow.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.escrow.subtitle}
              </p>
            </div>

            {/* X402 Intro */}
            <p className="text-slate-300 text-center max-w-3xl mx-auto mb-12">
              {t.escrow.intro}
            </p>

            {/* Three Payment Modes */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
              {t.escrow.modes.map((mode, index) => (
                <PaymentModeCard key={index} mode={mode} index={index} />
              ))}
            </div>

            {/* Fund Flow */}
            <Card className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50 mb-12">
              <CardContent className="p-8">
                <h3 className="text-xl font-bold text-white mb-8 text-center">
                  {t.escrow.flow.title}
                </h3>
                <FundFlowVisualization steps={t.escrow.flow.steps} />
              </CardContent>
            </Card>

            {/* Transaction States */}
            <div className="grid grid-cols-2 md:grid-cols-5 gap-4 mb-12">
              {t.escrow.states.map((state, index) => (
                <div
                  key={index}
                  className={`p-4 rounded-xl bg-slate-800/50 border border-slate-700 text-center ${
                    visibleSections.has('escrow') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`w-3 h-3 rounded-full mx-auto mb-3 bg-${state.color}-500`} />
                  <p className="text-white font-medium mb-1">{state.name}</p>
                  <p className="text-xs text-slate-400">{state.desc}</p>
                </div>
              ))}
            </div>

            {/* Rules */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-12">
              {t.escrow.rules.map((rule, index) => (
                <Card key={index} className="bg-slate-900/60 backdrop-blur-xl border-slate-700/50">
                  <CardContent className="p-6 text-center">
                    <div className="w-12 h-12 mx-auto rounded-xl bg-gradient-to-br from-amber-500/20 to-orange-500/20 flex items-center justify-center mb-4">
                      <rule.icon className="w-6 h-6 text-amber-400" />
                    </div>
                    <h4 className="text-white font-semibold mb-2">{rule.title}</h4>
                    <p className="text-sm text-slate-400">{rule.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>

            {/* X402 Code Example */}
            <Card className="bg-slate-950 border-slate-800 overflow-hidden">
              <CardContent className="p-0">
                <div className="flex items-center justify-between px-6 py-4 bg-slate-900 border-b border-slate-800">
                  <div className="flex items-center gap-2">
                    <Code className="w-5 h-5 text-blue-400" />
                    <span className="text-white font-medium">{t.escrow.code.title}</span>
                  </div>
                  <Badge variant="secondary" className="bg-slate-800 text-slate-400">JSON</Badge>
                </div>
                <pre className="p-6 text-sm text-slate-300 overflow-x-auto">
                  <code>{t.escrow.code.content}</code>
                </pre>
              </CardContent>
            </Card>
          </div>
        </section>

        {/* Architecture Section */}
        <section id="architecture" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-cyan-500/20 text-cyan-400 border-cyan-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Architecture
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.architecture.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.architecture.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4 sm:gap-6">
              {t.architecture.layers.map((layer, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-500 hover:-translate-y-2 ${
                    visibleSections.has('architecture') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${layer.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-4 sm:p-6 text-center">
                    <div className={`w-12 h-12 sm:w-14 sm:h-14 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br ${layer.color} p-2.5 sm:p-3 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <layer.icon className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                    </div>
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2">{layer.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm whitespace-pre-line">{layer.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* AGENT Ecosystem Section */}
        <section id="agents" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 bg-slate-950/50 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-orange-500/20 text-orange-400 border-orange-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                AGENT Ecosystem
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.agents.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.agents.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
              {t.agents.types.map((agent, index) => (
                <Card
                  key={index}
                  className={`group relative overflow-hidden bg-slate-900/60 backdrop-blur-xl border-slate-700/50 hover:border-slate-500/50 transition-all duration-500 hover:-translate-y-2 ${
                    visibleSections.has('agents') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className={`absolute inset-0 bg-gradient-to-br ${agent.color} opacity-0 group-hover:opacity-10 transition-opacity duration-500`} />
                  <CardContent className="p-4 sm:p-6">
                    <div className={`w-12 h-12 sm:w-16 sm:h-16 rounded-xl sm:rounded-2xl bg-gradient-to-br ${agent.color} p-3 sm:p-4 mb-3 sm:mb-4 group-hover:scale-110 transition-transform duration-300`}>
                      <agent.icon className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                    </div>
                    <Badge className="mb-1.5 sm:mb-2 bg-slate-800 text-slate-300 text-xs">{agent.role}</Badge>
                    <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2">{agent.name}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{agent.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* Privacy Section */}
        <section id="privacy" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-indigo-500/20 text-indigo-400 border-indigo-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Privacy
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.privacy.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.privacy.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
              {t.privacy.features.map((feature, index) => (
                <div
                  key={index}
                  className={`p-4 sm:p-6 rounded-xl sm:rounded-2xl bg-slate-900/40 backdrop-blur-sm border border-slate-700/30 hover:bg-slate-800/50 transition-all duration-500 ${
                    visibleSections.has('privacy') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className="w-10 h-10 sm:w-12 sm:h-12 rounded-lg sm:rounded-xl bg-gradient-to-br from-indigo-500/20 to-purple-500/20 flex items-center justify-center mb-3 sm:mb-4">
                    <feature.icon className="w-5 h-5 sm:w-6 sm:h-6 text-indigo-400" />
                  </div>
                  <h3 className="text-base sm:text-lg font-bold text-white mb-1.5 sm:mb-2">{feature.title}</h3>
                  <p className="text-slate-400 text-xs sm:text-sm">{feature.desc}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Platform Features Section */}
        <section id="features" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 bg-slate-950/50 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-pink-500/20 text-pink-400 border-pink-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Features
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.features.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.features.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 sm:gap-4">
              {t.features.items.map((item, index) => (
                <Card
                  key={index}
                  className={`bg-slate-900/60 backdrop-blur-xl border-slate-700/50 text-center ${
                    visibleSections.has('features') ? 'opacity-100 scale-100' : 'opacity-0 scale-95'
                  }`}
                  style={{ transitionDelay: `${index * 50}ms` }}
                >
                  <CardContent className="p-3 sm:p-4">
                    <p className="text-lg sm:text-2xl font-bold text-white mb-0.5 sm:mb-1">{item.value}</p>
                    <p className="text-xs sm:text-sm text-slate-400 mb-0.5 sm:mb-1">{item.label}</p>
                    <p className="text-[10px] sm:text-xs text-slate-500">{item.desc}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* Advantages Section */}
        <section id="advantages" data-animate className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 snap-start">
          <div className="max-w-7xl mx-auto">
            <div className="text-center mb-10 sm:mb-16">
              <Badge className="bg-rose-500/20 text-rose-400 border-rose-500/30 mb-3 sm:mb-4 text-xs sm:text-sm">
                Advantages
              </Badge>
              <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold text-white mb-4 sm:mb-6">
                {t.advantages.title}
              </h2>
              <p className="text-slate-400 max-w-2xl mx-auto text-sm sm:text-lg px-2 sm:px-0">
                {t.advantages.subtitle}
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
              {t.advantages.items.map((item, index) => (
                <div
                  key={index}
                  className={`flex items-start gap-3 sm:gap-4 p-4 sm:p-6 rounded-xl sm:rounded-2xl bg-slate-900/40 backdrop-blur-sm border border-slate-700/30 hover:bg-slate-800/50 transition-all duration-500 ${
                    visibleSections.has('advantages') ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-8'
                  }`}
                  style={{ transitionDelay: `${index * 100}ms` }}
                >
                  <div className="w-10 h-10 sm:w-12 sm:h-12 rounded-lg sm:rounded-xl bg-gradient-to-br from-rose-500/20 to-pink-500/20 flex items-center justify-center flex-shrink-0">
                    <item.icon className="w-5 h-5 sm:w-6 sm:h-6 text-rose-400" />
                  </div>
                  <div>
                    <h3 className="text-base sm:text-lg font-bold text-white mb-0.5 sm:mb-1">{item.title}</h3>
                    <p className="text-slate-400 text-xs sm:text-sm">{item.desc}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* CTA Section */}
        <section className="min-h-screen flex items-center py-16 sm:py-24 px-4 sm:px-6 lg:px-8 bg-slate-950/50 snap-start">
          <div className="max-w-4xl mx-auto text-center w-full">
            <div className="relative p-6 sm:p-12 rounded-2xl sm:rounded-3xl bg-gradient-to-br from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-slate-700/50 backdrop-blur-xl overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 to-purple-500/5" />
              <div className="absolute top-0 right-0 w-32 h-32 sm:w-64 sm:h-64 bg-blue-500/10 rounded-full blur-3xl" />
              <div className="absolute bottom-0 left-0 w-32 h-32 sm:w-64 sm:h-64 bg-purple-500/10 rounded-full blur-3xl" />
              <div className="relative">
                <div className="w-12 h-12 sm:w-16 sm:h-16 mx-auto rounded-xl sm:rounded-2xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-4 sm:mb-6">
                  <Factory className="w-6 h-6 sm:w-8 sm:h-8 text-white" />
                </div>
                <h2 className="text-xl sm:text-3xl lg:text-4xl font-bold text-white mb-4 sm:mb-6 px-2">
                  {t.cta.title}
                </h2>
                <p className="text-slate-400 text-sm sm:text-lg mb-6 sm:mb-8 px-2">
                  {t.cta.subtitle}
                </p>
                <div className="flex flex-col sm:flex-row items-center justify-center gap-3 sm:gap-4">
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-blue-500 hover:bg-blue-600 text-white px-4 sm:px-6">
                      <Users className="w-4 h-4 mr-2" />
                      {t.cta.consumer}
                    </Button>
                  </Link>
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-green-500 hover:bg-green-600 text-white px-4 sm:px-6">
                      <Factory className="w-4 h-4 mr-2" />
                      {t.cta.factory}
                    </Button>
                  </Link>
                  <Link to="/auth/login" className="w-full sm:w-auto">
                    <Button size="lg" className="w-full sm:w-auto bg-purple-500 hover:bg-purple-600 text-white px-4 sm:px-6">
                      <Code className="w-4 h-4 mr-2" />
                      {t.cta.developer}
                    </Button>
                  </Link>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Footer */}
        <footer className="py-8 sm:py-12 px-4 sm:px-6 lg:px-8 border-t border-slate-800/50">
          <div className="max-w-7xl mx-auto">
            <div className="flex flex-col items-center md:flex-row md:items-center justify-between gap-4 sm:gap-6">
              <div className="flex items-center gap-2 sm:gap-3">
                <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg sm:rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                  <Factory className="w-4 h-4 sm:w-5 sm:h-5 text-white" />
                </div>
                <span className="text-white font-bold text-base sm:text-lg">{t.brand}</span>
              </div>
              <div className="flex flex-wrap items-center justify-center gap-4 sm:gap-6">
                <Link to="/docs" className="text-slate-400 hover:text-white transition-colors text-xs sm:text-sm">
                  {t.footer.docs}
                </Link>
                <Link to="/whitepaper" className="text-slate-400 hover:text-white transition-colors text-xs sm:text-sm">
                  {t.footer.whitepaper}
                </Link>
                <a href="https://github.com" target="_blank" rel="noopener noreferrer" className="text-slate-400 hover:text-white transition-colors text-xs sm:text-sm">
                  {t.footer.github}
                </a>
                <Link to="/console" className="text-slate-400 hover:text-white transition-colors text-xs sm:text-sm">
                  {t.footer.console}
                </Link>
              </div>
              <p className="text-slate-500 text-xs sm:text-sm">
                © 2026 {t.brand}. All rights reserved.
              </p>
            </div>
          </div>
        </footer>
      </div>
    </div>
  );
}

export default AIFactoryPage;
