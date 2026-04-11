import { useNavigate } from 'react-router-dom';
import { useLanguage } from '../context/LanguageContext';
import {
  Brain,
  Workflow,
  Coins,
  Users,
  Zap,
  Shield,
  Globe,
  ArrowRight,
  CheckCircle,
  Star,
  TrendingUp,
  Code,
  Video,
  LineChart,
  Database,
  Bot,
  Puzzle,
  Wallet,
  Pickaxe,
  Building2,
  MessageSquare,
  FileText,
  Settings,
  Rocket,
  AlertTriangle,
  RotateCcw,
  Bug,
  Layers,
  Target,
  GitMerge,
  Cpu,
  Search,
  Network,
  GitBranch,
  BarChart3,
  Server,
  Package,
} from 'lucide-react';
import { Button } from '../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';

// 双语言文本
const TEXT = {
  hero: {
    title: { zh: 'AI 智创空间', en: 'AI Innovation Hub' },
    subtitle: { zh: '下一代 AI 驱动的创新平台', en: 'Next-Gen AI-Powered Innovation Platform' },
    description: {
      zh: '连接 AI 模型、人才、项目与资本，构建开放的智能创新生态系统',
      en: 'Connecting AI models, talent, projects and capital to build an open intelligent innovation ecosystem'
    },
    startButton: { zh: '开始使用', en: 'Get Started' },
    loginButton: { zh: '登录', en: 'Sign In' },
    demoButton: { zh: '观看演示', en: 'Watch Demo' },
  },
  stats: {
    users: { zh: '活跃用户', en: 'Active Users' },
    models: { zh: 'AI 模型', en: 'AI Models' },
    projects: { zh: '项目', en: 'Projects' },
    transactions: { zh: '交易', en: 'Transactions' },
  },
  featuresSection: {
    title: { zh: '核心功能', en: 'Core Features' },
    subtitle: { zh: '一站式 AI 创新平台', en: 'All-in-One AI Innovation Platform' },
  },
  features: {
    aiMarket: {
      title: { zh: 'AI 模型市场', en: 'AI Model Market' },
      desc: { zh: '发现和部署最先进的 AI 模型', en: 'Discover and deploy cutting-edge AI models' },
    },
    apiMarket: {
      title: { zh: 'API 市场', en: 'API Market' },
      desc: { zh: '接入丰富的 AI API 服务', en: 'Access rich AI API services' },
    },
    talentMarket: {
      title: { zh: '人才市场', en: 'Talent Market' },
      desc: { zh: '连接全球 AI 开发者和专家', en: 'Connect with global AI developers and experts' },
    },
    projectHub: {
      title: { zh: '项目中心', en: 'Project Hub' },
      desc: { zh: '管理和协作您的 AI 项目', en: 'Manage and collaborate on your AI projects' },
    },
    workspaces: {
      title: { zh: '专业工作台', en: 'Professional Workspaces' },
      desc: { zh: '开发、量化、视频制作工具', en: 'Development, quant, and video production tools' },
    },
    blockchain: {
      title: { zh: '区块链集成', en: 'Blockchain Integration' },
      desc: { zh: '代币经济、钱包、跨链桥', en: 'Token economy, wallet, and cross-chain bridge' },
    },
  },
  markets: {
    title: { zh: '多元化市场', en: 'Diverse Marketplaces' },
    subtitle: { zh: '满足您的所有 AI 需求', en: 'Meet All Your AI Needs' },
    aiModels: { zh: 'AI 模型', en: 'AI Models' },
    apis: { zh: 'API 服务', en: 'API Services' },
    skills: { zh: '技能工具', en: 'Skill Tools' },
    mcp: { zh: 'MCP 服务', en: 'MCP Services' },
    talent: { zh: '人才服务', en: 'Talent Services' },
  },
  workbenchesSection: {
    title: { zh: '专业工作台', en: 'Professional Workbenches' },
    subtitle: { zh: '为专业人士打造的工具集', en: 'Toolsets Built for Professionals' },
  },
  workbenches: {
    dev: {
      title: { zh: '开发工作台', en: 'Dev Workbench' },
      desc: { zh: '代码编辑、调试、部署一站式解决方案', en: 'One-stop solution for coding, debugging, and deployment' },
    },
    quant: {
      title: { zh: '量化工作台', en: 'Quant Workbench' },
      desc: { zh: '策略回测、实时交易、风险管理', en: 'Strategy backtesting, live trading, risk management' },
    },
    video: {
      title: { zh: '视频工作台', en: 'Video Workbench' },
      desc: { zh: 'AI 驱动的视频编辑和生成', en: 'AI-powered video editing and generation' },
    },
  },
  blockchain: {
    title: { zh: 'Web3 集成', en: 'Web3 Integration' },
    subtitle: { zh: '去中心化的价值交换', en: 'Decentralized Value Exchange' },
    wallet: { zh: '多链钱包', en: 'Multi-Chain Wallet' },
    token: { zh: '代币经济', en: 'Token Economy' },
    bridge: { zh: '跨链桥接', en: 'Cross-Chain Bridge' },
    investment: { zh: '投资管理', en: 'Investment' },
    mining: { zh: '矿工中心', en: 'Miner Center' },
  },
  testimonials: {
    title: { zh: '用户评价', en: 'User Testimonials' },
    subtitle: { zh: '来自社区的声音', en: 'Voices from the Community' },
  },
  cta: {
    title: { zh: '准备好开始了吗？', en: 'Ready to Get Started?' },
    subtitle: {
      zh: '加入数千名创新者，开启您的 AI 之旅',
      en: 'Join thousands of innovators and start your AI journey'
    },
    button: { zh: '免费注册', en: 'Sign Up Free' },
  },
  footer: {
    product: { zh: '产品', en: 'Product' },
    resources: { zh: '资源', en: 'Resources' },
    company: { zh: '公司', en: 'Company' },
    legal: { zh: '法律', en: 'Legal' },
    rights: { zh: '保留所有权利', en: 'All rights reserved' },
  },
  // 新增区块
  heroNew: {
    badge: { zh: '区块链1:1价格 + 预言机自动路由', en: 'Blockchain 1:1 Pricing + Oracle Auto Routing' },
    mainTitle: { zh: '从DEMO到生产级的', en: 'From DEMO to Production Level' },
    highlightTitle: { zh: 'AI自动化桥梁', en: 'AI Automation Bridge' },
    subTitle: { zh: '全球首个区块链1:1对标官方API价格的AI工作平台', en: 'World\'s First AI Work Platform with Blockchain 1:1 Official API Pricing' },
    description: {
      zh: '通过区块链预言机自动路由最低价格AI模型，实现在线RAG检索、知识图谱构建、AI多代理协同工具，支持自定义工作流配置，集成丰富的MCP市场和API市场，实现最大化自定义开发',
      en: 'Through blockchain oracle auto-routing to lowest price AI models, enabling online RAG retrieval, knowledge graph construction, AI multi-agent collaboration tools, supporting custom workflow configuration, integrating rich MCP and API markets for maximum custom development'
    },
    futureNote: { zh: '未来将扩展至AI视频制作和AI游戏制作工作台', en: 'Future expansion to AI video production and AI game development workbenches' },
    startGo: { zh: '开始 GO', en: 'Start GO' },
    viewCases: { zh: '查看成功案例', en: 'View Success Cases' },
    applyProject: { zh: '申请项目', en: 'Apply for Project' },
  },
  statsNew: {
    pricing: {
      label: { zh: '区块链1:1价格', en: 'Blockchain 1:1 Pricing' },
      value: { zh: '零加价零手续费', en: 'Zero Markup Zero Fees' },
      desc: { zh: '全球首个区块链定价平台', en: 'World\'s first blockchain pricing platform' },
    },
    routing: {
      label: { zh: '预言机自动路由', en: 'Oracle Auto Routing' },
      value: { zh: '最低价格模型', en: 'Lowest Price Models' },
      desc: { zh: '智能选择最优方案', en: 'Intelligently select optimal solutions' },
    },
    microservices: {
      label: { zh: '15个专业微服务', en: '15 Professional Microservices' },
      value: { zh: '在线开发平台', en: 'Online Development Platform' },
      desc: { zh: '企业级AI能力', en: 'Enterprise-level AI capabilities' },
    },
  },
  modelProviders: {
    sectionTitle: { zh: 'AI模型市场', en: 'AI Model Market' },
    title: { zh: '主流大模型一键接入', en: 'One-Click Access to Mainstream Large Models' },
    subtitle: { zh: '支持企业级多云与多厂商模型，统一鉴权与路由，开箱即用', en: 'Support enterprise-level multi-cloud and multi-vendor models, unified authentication and routing, ready to use out of the box' },
    priceAdvantage: {
      official: { zh: '1:1官方价格计算', en: '1:1 Official Price Calculation' },
      oracle: { zh: '预言机自动路由最低价', en: 'Oracle Auto Route to Lowest Price' },
      zero: { zh: '零加价零手续费', en: 'Zero Markup Zero Fees' },
    },
    coreCapabilities: { zh: '核心能力', en: 'Core Capabilities' },
  },
  multiAgent: {
    sectionTitle: { zh: 'AI多代理协作', en: 'AI Multi-Agent Collaboration' },
    title: { zh: '智能代理团队协作', en: 'Intelligent Agent Team Collaboration' },
    subtitle: { zh: '多个AI代理协同工作，各司其职，实现复杂任务的自动化处理和智能决策', en: 'Multiple AI agents work together, each with their own responsibilities, enabling automated processing of complex tasks and intelligent decision-making' },
    advantages: {
      division: { zh: '智能分工协作', en: 'Intelligent Task Division' },
      workflow: { zh: '可配置工作流', en: 'Configurable Workflows' },
      communication: { zh: '实时沟通协调', en: 'Real-time Communication' },
    },
    agentType: { zh: '智能代理', en: 'Smart Agent' },
    coreCapabilities: { zh: