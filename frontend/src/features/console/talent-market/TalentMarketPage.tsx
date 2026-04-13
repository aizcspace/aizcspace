import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState, useEffect } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  Search,
  Filter,
  Users,
  Briefcase,
  Award,
  Code,
  Database,
  Cpu,
  Shield,
  TrendingUp,
  Plus,
  ChevronDown,
  ChevronUp,
  MapPin,
  DollarSign,
  BarChart3,
  Sparkles,
  Zap,
  Target,
  Globe,
  ArrowUpRight,
  Clock,
  ChevronRight,
  Star,
  Heart,
  Share2,
  MessageCircle,
  CheckCircle,
  Building2,
  Clock4,
  Wallet,
  Layers,
  Brain,
  Rocket,
} from 'lucide-react';
import { useLanguage } from '../../../context/LanguageContext';
import { Badge } from '../../../components/ui/badge';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../components/ui/select';
import { Label } from '../../../components/ui/label';
import { Avatar, AvatarFallback, AvatarImage } from '../../../components/ui/avatar';
import { Progress } from '../../../components/ui/progress';
import { JobDetailModal } from './components/JobDetailModal';
import { TalentDetailModal } from './components/TalentDetailModal';
import { PostJobModal } from './components/PostJobModal';
import type { Job, Talent } from './types';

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
const GlassCard = ({ children, className = '', hover = true, onClick }: { children: React.ReactNode; className?: string; hover?: boolean; onClick?: () => void }) => (
  <div onClick={onClick} className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 演示职位数据
const demoJobs: Job[] = [
  {
    id: 'j1',
    title: '高级智能合约工程师',
    company: 'DeFi Protocol Labs',
    location: '远程',
    salary: '8000-15000',
    aizcSalary: '8000-15000',
    projectTokenSalary: '2000-4000',
    projectTokenStakeDuration: '项目完成释放',
    type: 'full-time',
    experience: '3-5年',
    skills: ['Solidity', 'Rust', 'Move', 'DeFi', 'Security'],
    description: '负责设计和开发去中心化金融协议的智能合约，包括流动性池、借贷协议和衍生品交易。',
    requirements: ['精通Solidity和智能合约安全', '有DeFi协议开发经验', '熟悉形式化验证工具'],
    benefits: ['代币激励', '远程办公', '弹性工作时间'],
    postedAt: '2天前',
    deadline: '2026-04-30',
    applicants: 12,
    views: 456,
    isRemote: true,
    isUrgent: true,
    isFeatured: true,
    project: {
      id: 'p1',
      name: 'Aptos DEX协议',
      description: '下一代去中心化交易所'
    },
    employer: {
      id: 'e1',
      name: 'DeFi Protocol Labs',
      avatar: '',
      rating: 4.9,
      verified: true
    }
  },
  {
    id: 'j2',
    title: 'AI Agent开发工程师',
    company: 'AI Innovation Studio',
    location: '北京/远程',
    salary: '6000-12000',
    aizcSalary: '6000-12000',
    projectTokenSalary: '1500-3000',
    projectTokenStakeDuration: '里程碑释放',
    type: 'full-time',
    experience: '2-4年',
    skills: ['Python', 'LangChain', 'LLM', 'RAG', 'Vector DB'],
    description: '开发基于大语言模型的AI Agent，实现自动化任务执行和知识库问答。',
    requirements: ['熟悉LLM和Prompt Engineering', '有AI Agent开发经验', '了解RAG架构'],
    benefits: ['股票期权', 'AI工具补贴', '技术分享'],
    postedAt: '3天前',
    applicants: 8,
    views: 323,
    isRemote: true,
    isUrgent: false,
    isFeatured: true,
    employer: {
      id: 'e2',
      name: 'AI Innovation Studio',
      avatar: '',
      rating: 4.7,
      verified: true
    }
  },
  {
    id: 'j3',
    title: '全栈Web3开发者',
    company: 'NFT Marketplace Team',
    location: '上海',
    salary: '5000-10000',
    aizcSalary: '5000-10000',
    projectTokenSalary: '1000-2500',
    projectTokenStakeDuration: '季度释放',
    type: 'contract',
    experience: '2-3年',
    skills: ['React', 'TypeScript', 'Ethers.js', 'Node.js', 'PostgreSQL'],
    description: '开发NFT交易平台的前后端功能，包括市场、钱包集成和交易功能。',
    requirements: ['熟悉React和TypeScript', '有Web3开发经验', '了解NFT标准'],
    benefits: ['项目代币', '远程可选', '绩效奖金'],
    postedAt: '5天前',
    deadline: '2026-04-15',
    applicants: 15,
    views: 678,
    isRemote: false,
    isUrgent: false,
    isFeatured: false,
    project: {
      id: 'p3',
      name: 'NFT Market',
      description: '多链NFT交易平台'
    },
    employer: {
      id: 'e3',
      name: 'NFT Marketplace Team',
      avatar: '',
      rating: 4.5,
      verified: true
    }
  },
  {
    id: 'j4',
    title: '量化交易策略师',
    company: 'Quant Trading Group',
    location: '远程',
    salary: '10000-20000',
    aizcSalary: '10000-20000',
    projectTokenSalary: '3000-5000',
    projectTokenStakeDuration: '月度释放',
    type: 'freelance',
    experience: '5年以上',
    skills: ['Python', 'Pandas', 'Backtesting', 'Statistics', 'Risk Management'],
    description: '设计和实现加密货币量化交易策略，包括套利、做市和趋势跟踪策略。',
    requirements: ['有量化交易经验', '熟悉Python数据分析', '了解风险管理'],
    benefits: ['高绩效分成', '灵活工作', '策略所有权'],
    postedAt: '1天前',
    applicants: 6,
    views: 234,
    isRemote: true,
    isUrgent: true,
    isFeatured: true,
    employer: {
      id: 'e4',
      name: 'Quant Trading Group',
      avatar: '',
      rating: 4.8,
      verified: true
    }
  },
  {
    id: 'j5',
    title: '产品经理 (Web3)',
    company: 'DAO Governance Team',
    location: '杭州/远程',
    salary: '7000-13000',
    aizcSalary: '7000-13000',
    projectTokenSalary: '2000-3500',
    projectTokenStakeDuration: '项目完成释放',
    type: 'full-time',
    experience: '3-5年',
    skills: ['Product Management', 'Web3', 'DeFi', 'UX Design', 'Data Analysis'],
    description: '负责DAO治理平台的产品规划和设计，协调开发团队推进产品迭代。',
    requirements: ['有Web3产品经验', '熟悉DAO治理机制', '良好的沟通能力'],
    benefits: ['治理代币', '远程优先', 'DAO分红'],
    postedAt: '4天前',
    applicants: 9,
    views: 445,
    isRemote: true,
    isUrgent: false,
    isFeatured: false,
    project: {
      id: 'p5',
      name: 'DAO Governance',
      description: '去中心化治理平台'
    },
    employer: {
      id: 'e5',
      name: 'DAO Governance Team',
      avatar: '',
      rating: 4.6,
      verified: false
    }
  },
  {
    id: 'j6',
    title: '区块链安全审计师',
    company: 'Security Audit Firm',
    location: '远程',
    salary: '12000-25000',
    aizcSalary: '12000-25000',
    projectTokenSalary: '4000-8000',
    projectTokenStakeDuration: '审计完成后释放',
    type: 'contract',
    experience: '4年以上',
    skills: ['Security Audit', 'Solidity', 'Rust', 'Formal Verification', 'CTF'],
    description: '对智能合约进行安全审计，发现潜在漏洞并提供修复建议。',
    requirements: ['有安全审计经验', '熟悉常见漏洞模式', '有CTF经验优先'],
    benefits: ['按审计付费', '声誉系统', '保险保障'],
    postedAt: '6天前',
    deadline: '2026-04-20',
    applicants: 4,
    views: 189,
    isRemote: true,
    isUrgent: false,
    isFeatured: true,
    employer: {
      id: 'e6',
      name: 'Security Audit Firm',
      avatar: '',
      rating: 5.0,
      verified: true
    }
  }
];

// 演示人才数据
const demoTalents: Talent[] = [
  {
    id: 't1',
    name: '张明',
    title: '高级智能合约工程师',
    avatar: '',
    location: '北京',
    experience: 5,
    skills: ['Solidity', 'Move', 'Rust', 'DeFi', 'Security Audit'],
    hourlyRate: '150-200',
    availability: '可兼职',
    rating: 4.9,
    completedJobs: 23,
    successRate: 98,
    bio: '5年区块链开发经验，主导过多个DeFi协议的设计与开发。专注于智能合约安全和Gas优化。',
    portfolio: ['https://github.com/example1', 'https://defiprotocol.io'],
    participatedProjects: [],
    verified: true,
    isOnline: true
  },
  {
    id: 't2',
    name: '李雪',
    title: 'AI/ML工程师',
    avatar: '',
    location: '上海',
    experience: 4,
    skills: ['Python', 'PyTorch', 'LangChain', 'LLM', 'Vector DB'],
    hourlyRate: '120-180',
    availability: '全职',
    rating: 4.8,
    completedJobs: 18,
    successRate: 95,
    bio: '前大厂AI研究员，专注于大语言模型应用开发。擅长构建RAG系统和AI Agent。',
    portfolio: ['https://github.com/example2'],
    participatedProjects: [],
    verified: true,
    isOnline: true
  },
  {
    id: 't3',
    name: '王强',
    title: '全栈Web3开发者',
    avatar: '',
    location: '深圳',
    experience: 6,
    skills: ['React', 'TypeScript', 'Node.js', 'Ethers.js', 'PostgreSQL'],
    hourlyRate: '100-150',
    availability: '可兼职',
    rating: 4.7,
    completedJobs: 31,
    successRate: 92,
    bio: '全栈开发者，6年Web开发经验，3年Web3经验。熟悉多种区块链平台和开发工具。',
    portfolio: ['https://github.com/example3', 'https://web3portfolio.io'],
    participatedProjects: [],
    verified: true,
    isOnline: false
  },
  {
    id: 't4',
    name: '陈芳',
    title: '量化交易策略师',
    avatar: '',
    location: '杭州',
    experience: 7,
    skills: ['Python', 'Quantitative Analysis', 'Backtesting', 'Risk Management'],
    hourlyRate: '200-300',
    availability: '项目制',
    rating: 4.9,
    completedJobs: 15,
    successRate: 96,
    bio: '前对冲基金量化研究员，7年量化交易经验。专注于加密货币套利和高频交易策略。',
    portfolio: [],
    participatedProjects: [],
    verified: true,
    isOnline: true
  },
  {
    id: 't5',
    name: '刘洋',
    title: '产品经理 (Web3)',
    avatar: '',
    location: '远程',
    experience: 5,
    skills: ['Product Management', 'DeFi', 'DAO', 'User Research', 'Data Analysis'],
    hourlyRate: '80-120',
    availability: '全职',
    rating: 4.6,
    completedJobs: 12,
    successRate: 90,
    bio: '5年产品经验，3年Web3产品经验。主导过多个DeFi和DAO产品的从0到1。',
    portfolio: ['https://productfolio.io'],
    participatedProjects: [],
    verified: false,
    isOnline: false
  },
  {
    id: 't6',
    name: '赵伟',
    title: '区块链安全专家',
    avatar: '',
    location: '成都',
    experience: 6,
    skills: ['Security Audit', 'Solidity', 'Rust', 'Formal Verification'],
    hourlyRate: '250-400',
    availability: '项目制',
    rating: 5.0,
    completedJobs: 28,
    successRate: 100,
    bio: '安全研究员，多个CTF比赛获奖者。审计过50+智能合约，发现多个高危漏洞。',
    portfolio: ['https://securityblog.io'],
    participatedProjects: [],
    verified: true,
    isOnline: true
  }
];

export function TalentMarketPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();

  const [activeTab, setActiveTab] = useState('jobs');
  const [showFilters, setShowFilters] = useState(false);
  const [showPostJobModal, setShowPostJobModal] = useState(false);
  const [selectedJob, setSelectedJob] = useState<Job | null>(null);
  const [selectedTalent, setSelectedTalent] = useState<Talent | null>(null);

  // 筛选状态
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedType, setSelectedType] = useState('all');
  const [selectedLocation, setSelectedLocation] = useState('all');
  const [selectedCategory, setSelectedCategory] = useState('all');

  const skillCategories = [
    { name: isZh ? 'AI/机器学习' : 'AI/ML', nameEn: 'AI/ML', icon: Brain, count: 156, color: 'from-blue-500 to-cyan-500' },
    { name: isZh ? '区块链开发' : 'Blockchain', nameEn: 'Blockchain', icon: Shield, count: 89, color: 'from-purple-500 to-fuchsia-500' },
    { name: isZh ? '智能合约' : 'Smart Contract', nameEn: 'Smart Contract', icon: Code, count: 234, color: 'from-pink-500 to-rose-500' },
    { name: isZh ? '量化交易' : 'Quant Trading', nameEn: 'Quant', icon: TrendingUp, count: 78, color: 'from-emerald-500 to-teal-500' },
    { name: isZh ? '产品设计' : 'Product Design', nameEn: 'Product', icon: Award, count: 145, color: 'from-amber-500 to-orange-500' },
    { name: isZh ? '安全审计' : 'Security Audit', nameEn: 'Security', icon: Shield, count: 45, color: 'from-indigo-500 to-violet-500' }
  ];

  const jobTypes = [
    { value: 'all', label: isZh ? '全部类型' : 'All Types' },
    { value: 'full-time', label: isZh ? '全职' : 'Full-time' },
    { value: 'part-time', label: isZh ? '兼职' : 'Part-time' },
    { value: 'contract', label: isZh ? '合同工' : 'Contract' },
    { value: 'freelance', label: isZh ? '自由职业' : 'Freelance' }
  ];

  const locations = [
    { value: 'all', label: isZh ? '全部地区' : 'All Locations' },
    { value: 'remote', label: isZh ? '远程工作' : 'Remote' },
    { value: 'beijing', label: isZh ? '北京' : 'Beijing' },
    { value: 'shanghai', label: isZh ? '上海' : 'Shanghai' },
    { value: 'shenzhen', label: isZh ? '深圳' : 'Shenzhen' },
    { value: 'hangzhou', label: isZh ? '杭州' : 'Hangzhou' }
  ];

  // 筛选职位
  const filteredJobs = demoJobs.filter(job => {
    const matchesSearch = job.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         job.company.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         job.skills.some(s => s.toLowerCase().includes(searchQuery.toLowerCase()));
    const matchesType = selectedType === 'all' || job.type === selectedType;
    const matchesLocation = selectedLocation === 'all' ||
                           (selectedLocation === 'remote' && job.isRemote) ||
                           job.location.toLowerCase().includes(selectedLocation);
    return matchesSearch && matchesType && matchesLocation;
  });

  // 筛选人才
  const filteredTalents = demoTalents.filter(talent => {
    const matchesSearch = talent.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         talent.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         talent.skills.some(s => s.toLowerCase().includes(searchQuery.toLowerCase()));
    return matchesSearch;
  });

  // KPI Data
  const kpis = [
    {
      icon: <Users className="h-6 w-6 text-white" />,
      zh: '活跃人才',
      en: 'Talents',
      value: '456',
      delta: '+12%',
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      icon: <Briefcase className="h-6 w-6 text-white" />,
      zh: '开放职位',
      en: 'Jobs',
      value: '128',
      delta: '+8%',
      accent: 'from-purple-500 to-fuchsia-500'
    },
    {
      icon: <Target className="h-6 w-6 text-white" />,
      zh: '匹配成功率',
      en: 'Match Rate',
      value: '89%',
      delta: '+5%',
      accent: 'from-emerald-500 to-teal-500'
    },
    {
      icon: <Zap className="h-6 w-6 text-white" />,
      zh: '今日新增',
      en: 'New Today',
      value: '24',
      delta: '+15%',
      accent: 'from-amber-500 to-orange-500'
    },
  ];

  // 处理申请职位
  const handleApplyJob = (jobId: string) => {
    setSelectedJob(null);
    // 实际应用中会调用API
  };

  // 处理保存职位
  const handleSaveJob = (jobId: string) => {
    // 实际应用中会调用API
  };

  // 处理联系人才
  const handleContactTalent = (talentId: string) => {
    setSelectedTalent(null);
    // 实际应用中会调用API
  };

  return (
    <div className="min-h-screen bg-slate-950 space-y-8 pb-8">
      {/* Header Section */}
      <FadeIn>
        <div className="relative overflow-hidden rounded-3xl bg-gradient-to-br from-indigo-950 via-purple-950 to-slate-950">
          <div className="absolute inset-0">
            <div className="absolute top-0 left-1/4 w-96 h-96 bg-blue-500/10 rounded-full blur-3xl" />
            <div className="absolute top-1/2 right-1/4 w-80 h-80 bg-purple-500/10 rounded-full blur-3xl" />
            <div className="absolute bottom-0 left-1/2 w-72 h-72 bg-pink-500/10 rounded-full blur-3xl" />
          </div>

          <div className="relative z-10 text-white py-16 px-8">
            {/* Title Section */}
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-6 mb-12">
              <div className="flex items-center gap-4">
                <div className="p-3 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <Users className="w-8 h-8 text-white" />
                </div>
                <div>
                  <h1 className="text-4xl font-bold bg-gradient-to-r from-white via-blue-100 to-purple-200 bg-clip-text text-transparent">
                    {isZh ? '人才市场' : 'Talent Market'}
                  </h1>
                  <div className="flex items-center gap-2 mt-1">
                    <div className="w-2 h-2 bg-emerald-400 rounded-full animate-pulse" />
                    <span className="text-sm text-slate-400">
                      {isZh ? '实时更新 · 全球人才 · 智能匹配' : 'Live Updates · Global Talent · Smart Match'}
                    </span>
                  </div>
                </div>
              </div>
              <div className="flex gap-3">
                <Button
                  variant="outline"
                  onClick={() => navigation.push('/console/talent-market/profile')}
                  className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-slate-300 hover:text-white"
                >
                  <Award className="w-4 h-4 mr-2" />
                  {isZh ? '我的档案' : 'My Profile'}
                </Button>
                <Button
                  onClick={() => setShowPostJobModal(true)}
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
                >
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '发布职位' : 'Post Job'}
                </Button>
              </div>
            </div>

            {/* Search Section */}
            <div className="w-full">
              <div className="flex flex-col lg:flex-row gap-4 mb-8">
                <div className="flex-1 relative group">
                  <div className="absolute inset-0 bg-gradient-to-r from-blue-500/20 to-purple-500/20 rounded-2xl blur-xl group-hover:blur-2xl transition-all duration-300" />
                  <div className="relative">
                    <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 text-slate-500 w-5 h-5 z-10" />
                    <Input
                      placeholder={isZh ? '搜索职位、技能或关键词...' : 'Search jobs, skills or keywords...'}
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      className="pl-12 h-14 text-lg rounded-2xl border-white/10 bg-slate-900/80 backdrop-blur-sm text-white placeholder:text-slate-500 focus:bg-slate-900 focus:ring-2 focus:ring-blue-500/50 transition-all duration-300"
                    />
                  </div>
                </div>
                <Button
                  variant="outline"
                  className="h-14 px-8 bg-white/5 border-white/10 text-white hover:bg-white/10 hover:border-white/20 rounded-2xl font-medium backdrop-blur-sm transition-all duration-300"
                  onClick={() => setShowFilters(!showFilters)}
                >
                  <Filter className="w-5 h-5 mr-2" />
                  {isZh ? '筛选' : 'Filter'}
                  {showFilters ? <ChevronUp className="w-4 h-4 ml-2" /> : <ChevronDown className="w-4 h-4 ml-2" />}
                </Button>
              </div>

              {/* Skill Categories */}
              <div className="flex flex-wrap gap-3 justify-center">
                {skillCategories.map((category, idx) => (
                  <motion.button
                    key={category.nameEn}
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.3, delay: idx * 0.05 }}
                    onClick={() => setSelectedCategory(selectedCategory === category.nameEn ? 'all' : category.nameEn)}
                    className={`group relative h-12 px-5 rounded-xl font-medium transition-all duration-300 ${
                      selectedCategory === category.nameEn
                        ? 'bg-white text-slate-900 shadow-lg scale-105'
                        : 'bg-white/5 border border-white/10 text-slate-300 hover:bg-white/10 hover:border-white/20 backdrop-blur-sm'
                    }`}
                  >
                    <div className="flex items-center gap-3">
                      <div className={`p-1.5 rounded-lg transition-all duration-300 ${
                        selectedCategory === category.nameEn
                          ? `bg-gradient-to-br ${category.color} text-white`
                          : 'bg-white/10 text-slate-400 group-hover:text-white'
                      }`}>
                        <category.icon className="w-4 h-4" />
                      </div>
                      <span className="text-sm">{isZh ? category.name : category.nameEn}</span>
                      <Badge
                        variant="secondary"
                        className={`px-2 py-0.5 text-xs font-medium rounded-full ${
                          selectedCategory === category.nameEn
                            ? 'bg-slate-100 text-slate-700'
                            : 'bg-white/10 text-slate-400'
                        }`}
                      >
                        {category.count}
                      </Badge>
                    </div>
                  </motion.button>
                ))}
              </div>
            </div>
          </div>
        </div>
      </FadeIn>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        {kpis.map((kpi, idx) => (
          <motion.div
            key={idx}
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: idx * 0.1 }}
          >
            <GlassCard className="p-6">
              <div className={`absolute top-0 right-0 w-40 h-40 bg-gradient-to-br ${kpi.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
              <div className="flex items-start justify-between">
                <div>
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-3`}>
                    {kpi.icon}
                  </div>
                  <p className="text-slate-400 text-sm mb-1">{isZh ? kpi.zh : kpi.en}</p>
                  <div className="flex items-baseline gap-2">
                    <span className="text-2xl font-bold text-white">{kpi.value}</span>
                    <span className="text-xs text-emerald-400 flex items-center">
                      <TrendingUp className="w-3 h-3 mr-0.5" />
                      {kpi.delta}
                    </span>
                  </div>
                </div>
              </div>
            </GlassCard>
          </motion.div>
        ))}
      </div>

      {/* Filter Panel */}
      {showFilters && (
        <FadeIn>
          <GlassCard className="p-6" hover={false}>
            <div className="flex items-center justify-between mb-6">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                  <Filter className="w-5 h-5 text-white" />
                </div>
                <h3 className="text-lg font-semibold text-white">{isZh ? '筛选条件' : 'Filter Options'}</h3>
              </div>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => {
                  setSelectedType('all');
                  setSelectedLocation('all');
                  setSearchQuery('');
                }}
                className="text-slate-400 hover:text-white hover:bg-white/5"
              >
                {isZh ? '重置' : 'Reset'}
              </Button>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div className="space-y-2">
                <Label className="text-sm font-medium text-slate-300 flex items-center gap-2">
                  <Briefcase className="w-4 h-4 text-blue-500" />
                  {isZh ? '工作类型' : 'Job Type'}
                </Label>
                <Select value={selectedType} onValueChange={setSelectedType}>
                  <SelectTrigger className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white focus:ring-2 focus:ring-blue-500/50">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-900 border-white/10">
                    {jobTypes.map((type) => (
                      <SelectItem key={type.value} value={type.value} className="text-slate-300 focus:bg-white/10 focus:text-white">
                        {type.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label className="text-sm font-medium text-slate-300 flex items-center gap-2">
                  <MapPin className="w-4 h-4 text-emerald-500" />
                  {isZh ? '工作地点' : 'Location'}
                </Label>
                <Select value={selectedLocation} onValueChange={setSelectedLocation}>
                  <SelectTrigger className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white focus:ring-2 focus:ring-emerald-500/50">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-900 border-white/10">
                    {locations.map((location) => (
                      <SelectItem key={location.value} value={location.value} className="text-slate-300 focus:bg-white/10 focus:text-white">
                        {location.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label className="text-sm font-medium text-slate-300 flex items-center gap-2">
                  <DollarSign className="w-4 h-4 text-amber-500" />
                  {isZh ? '薪资范围' : 'Salary Range'}
                </Label>
                <Select defaultValue="all">
                  <SelectTrigger className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white focus:ring-2 focus:ring-amber-500/50">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-900 border-white/10">
                    <SelectItem value="all" className="text-slate-300">{isZh ? '不限' : 'Any'}</SelectItem>
                    <SelectItem value="0-5000" className="text-slate-300">0-5,000 AIZC</SelectItem>
                    <SelectItem value="5000-10000" className="text-slate-300">5,000-10,000 AIZC</SelectItem>
                    <SelectItem value="10000-20000" className="text-slate-300">10,000-20,000 AIZC</SelectItem>
                    <SelectItem value="20000+" className="text-slate-300">20,000+ AIZC</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </GlassCard>
        </FadeIn>
      )}

      {/* Main Content Tabs */}
      <div>
        <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-6">
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <TabsList className="inline-flex h-auto bg-slate-800/50 p-1.5 rounded-xl border border-white/10">
              <TabsTrigger
                value="jobs"
                className="flex items-center gap-2 px-4 sm:px-6 py-2.5 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white data-[state=active]:shadow-lg transition-all duration-200 text-gray-400 hover:text-white"
              >
                <Briefcase className="w-4 h-4" />
                <span className="font-medium whitespace-nowrap">{isZh ? '职位' : 'Jobs'}</span>
                <Badge variant="secondary" className="ml-1 bg-white/10 text-gray-300 font-medium text-xs border-0">
                  {filteredJobs.length}
                </Badge>
              </TabsTrigger>
              <TabsTrigger
                value="talents"
                className="flex items-center gap-2 px-4 sm:px-6 py-2.5 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-emerald-500 data-[state=active]:to-teal-500 data-[state=active]:text-white data-[state=active]:shadow-lg transition-all duration-200 text-gray-400 hover:text-white"
              >
                <Users className="w-4 h-4" />
                <span className="font-medium whitespace-nowrap">{isZh ? '人才' : 'Talents'}</span>
                <Badge variant="secondary" className="ml-1 bg-white/10 text-gray-300 font-medium text-xs border-0">
                  {filteredTalents.length}
                </Badge>
              </TabsTrigger>
            </TabsList>

            <div className="text-sm text-slate-500">
              {isZh ? `共 ${filteredJobs.length + filteredTalents.length} 个结果` : `${filteredJobs.length + filteredTalents.length} results`}
            </div>
          </div>

          {/* Jobs Tab */}
          <TabsContent value="jobs" className="space-y-6">
            <FadeIn>
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                    <Briefcase className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">{isZh ? '最新职位' : 'Latest Jobs'}</h3>
                    <p className="text-sm text-slate-400">{isZh ? '发现适合您的机会' : 'Discover opportunities for you'}</p>
                  </div>
                </div>
              </div>
            </FadeIn>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {filteredJobs.map((job, idx) => (
                <motion.div
                  key={job.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: idx * 0.05 }}
                >
                  <GlassCard className="h-full cursor-pointer" onClick={() => setSelectedJob(job)}>
                    <div className="p-6">
                      {/* Header */}
                      <div className="flex items-start justify-between gap-4 mb-4">
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2 mb-1">
                            <h3 className="text-lg font-bold text-white group-hover:text-blue-400 transition-colors truncate">
                              {job.title}
                            </h3>
                            {job.employer.verified && (
                              <CheckCircle className="w-4 h-4 text-emerald-500 flex-shrink-0" />
                            )}
                          </div>
                          <div className="flex items-center gap-2 text-sm text-slate-400">
                            <Building2 className="w-3.5 h-3.5" />
                            <span>{job.company}</span>
                          </div>
                        </div>
                        <div className="flex flex-col gap-1.5 flex-shrink-0">
                          {job.isFeatured && (
                            <Badge className="bg-gradient-to-r from-amber-500/20 to-orange-500/20 text-amber-300 border-amber-500/30 text-xs">
                              <Sparkles className="w-3 h-3 mr-1" />
                              {isZh ? '推荐' : 'Featured'}
                            </Badge>
                          )}
                          {job.isUrgent && (
                            <Badge className="bg-gradient-to-r from-red-500/20 to-pink-500/20 text-red-300 border-red-500/30 text-xs">
                              <Zap className="w-3 h-3 mr-1" />
                              {isZh ? '紧急' : 'Urgent'}
                            </Badge>
                          )}
                        </div>
                      </div>

                      {/* 薪资信息 */}
                      <div className="grid grid-cols-2 gap-3 mb-4">
                        <div className="p-3 rounded-xl bg-blue-500/10 border border-blue-500/20">
                          <div className="flex items-center gap-1.5 text-blue-400 text-xs mb-1">
                            <Wallet className="w-3.5 h-3.5" />
                            <span>AIZC</span>
                          </div>
                          <div className="text-white font-semibold">{job.aizcSalary}</div>
                        </div>
                        <div className="p-3 rounded-xl bg-purple-500/10 border border-purple-500/20">
                          <div className="flex items-center gap-1.5 text-purple-400 text-xs mb-1">
                            <Layers className="w-3.5 h-3.5" />
                            <span>{isZh ? '代币' : 'Token'}</span>
                          </div>
                          <div className="text-white font-semibold">{job.projectTokenSalary}</div>
                        </div>
                      </div>

                      {/* 技能和标签 */}
                      <div className="flex flex-wrap gap-1.5 mb-4">
                        {job.skills.slice(0, 4).map((skill) => (
                          <Badge
                            key={skill}
                            variant="secondary"
                            className="text-[11px] px-2 py-0.5 bg-white/5 text-slate-300 border-white/10 rounded-full"
                          >
                            {skill}
                          </Badge>
                        ))}
                        {job.skills.length > 4 && (
                          <Badge variant="outline" className="text-[11px] border-slate-600 text-slate-400 rounded-full">
                            +{job.skills.length - 4}
                          </Badge>
                        )}
                      </div>

                      {/* 底部信息 */}
                      <div className="flex items-center justify-between pt-4 border-t border-white/5">
                        <div className="flex items-center gap-4 text-xs text-slate-400">
                          <span className="flex items-center gap-1">
                            <MapPin className="w-3.5 h-3.5" />
                            {job.location}
                          </span>
                          <span className="flex items-center gap-1">
                            <Clock4 className="w-3.5 h-3.5" />
                            {job.experience}
                          </span>
                          <span className="flex items-center gap-1">
                            <Users className="w-3.5 h-3.5" />
                            {job.applicants} {isZh ? '申请' : 'apps'}
                          </span>
                        </div>
                        <Button size="sm" className="bg-blue-500 hover:bg-blue-600 text-white rounded-lg">
                          {isZh ? '查看详情' : 'Details'}
                        </Button>
                      </div>
                    </div>
                  </GlassCard>
                </motion.div>
              ))}
            </div>
          </TabsContent>

          {/* Talents Tab */}
          <TabsContent value="talents" className="space-y-6">
            <FadeIn>
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                    <Users className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="text-lg font-semibold text-white">{isZh ? '优秀人才' : 'Top Talents'}</h3>
                    <p className="text-sm text-slate-400">{isZh ? '寻找专业合作伙伴' : 'Find professional partners'}</p>
                  </div>
                </div>
              </div>
            </FadeIn>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {filteredTalents.map((talent, idx) => (
                <motion.div
                  key={talent.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: idx * 0.05 }}
                >
                  <GlassCard className="h-full cursor-pointer" onClick={() => setSelectedTalent(talent)}>
                    <div className="p-6">
                      {/* Header */}
                      <div className="flex items-start gap-4 mb-4">
                        <div className="relative">
                          <Avatar className="w-14 h-14 ring-2 ring-white/10">
                            <AvatarImage src={talent.avatar} />
                            <AvatarFallback className="text-lg font-bold bg-gradient-to-br from-blue-500 to-purple-600 text-white">
                              {talent.name.charAt(0)}
                            </AvatarFallback>
                          </Avatar>
                          {talent.isOnline && (
                            <div className="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 bg-emerald-500 border-2 border-slate-900 rounded-full" />
                          )}
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2 mb-1">
                            <h3 className="font-bold text-white truncate">{talent.name}</h3>
                            {talent.verified && (
                              <CheckCircle className="w-4 h-4 text-emerald-500" />
                            )}
                          </div>
                          <p className="text-sm text-slate-400 truncate">{talent.title}</p>
                          <div className="flex items-center gap-1 text-xs text-slate-500 mt-1">
                            <MapPin className="w-3 h-3" />
                            <span>{talent.location}</span>
                          </div>
                        </div>
                      </div>

                      {/* 评分和时薪 */}
                      <div className="grid grid-cols-2 gap-3 mb-4">
                        <div className="p-3 rounded-xl bg-amber-500/10 border border-amber-500/20">
                          <div className="flex items-center gap-1 text-amber-400 mb-1">
                            <Star className="w-4 h-4 fill-amber-400" />
                            <span className="font-bold">{talent.rating}</span>
                          </div>
                          <div className="text-[10px] text-amber-400/70">
                            {talent.completedJobs} {isZh ? '个项目' : 'projects'}
                          </div>
                        </div>
                        <div className="p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/20">
                          <div className="flex items-center gap-1 text-emerald-400 mb-1">
                            <DollarSign className="w-4 h-4" />
                            <span className="font-bold">{talent.hourlyRate}</span>
                          </div>
                          <div className="text-[10px] text-emerald-400/70">
                            AIZC/{isZh ? '小时' : 'hr'}
                          </div>
                        </div>
                      </div>

                      {/* 技能 */}
                      <div className="flex flex-wrap gap-1.5 mb-4">
                        {talent.skills.slice(0, 4).map((skill) => (
                          <Badge
                            key={skill}
                            variant="secondary"
                            className="text-[10px] px-2 py-0.5 bg-white/5 text-slate-300 border-white/10 rounded-full"
                          >
                            {skill}
                          </Badge>
                        ))}
                        {talent.skills.length > 4 && (
                          <Badge variant="outline" className="text-[10px] border-slate-600 text-slate-400 rounded-full">
                            +{talent.skills.length - 4}
                          </Badge>
                        )}
                      </div>

                      {/* 简介 */}
                      <p className="text-xs text-slate-400 line-clamp-2 mb-4">
                        {talent.bio}
                      </p>

                      {/* 按钮 */}
                      <div className="flex gap-2">
                        <Button size="sm" className="flex-1 bg-emerald-500 hover:bg-emerald-600 text-white rounded-lg">
                          <MessageCircle className="w-4 h-4 mr-1.5" />
                          {isZh ? '联系' : 'Contact'}
                        </Button>
                        <Button size="sm" variant="outline" className="border-white/10 bg-white/5 hover:bg-white/10 text-slate-300">
                          <Heart className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  </GlassCard>
                </motion.div>
              ))}
            </div>
          </TabsContent>
        </Tabs>
      </div>

      {/* Modals */}
      <JobDetailModal
        job={selectedJob}
        isOpen={!!selectedJob}
        onClose={() => setSelectedJob(null)}
        onApply={handleApplyJob}
        onSave={handleSaveJob}
        onShare={(job) => console.log('share job', job)}
      />

      <TalentDetailModal
        talent={selectedTalent}
        isOpen={!!selectedTalent}
        onClose={() => setSelectedTalent(null)}
        onContact={handleContactTalent}
        onFollow={(talentId) => console.log('follow talent', talentId)}
        onShare={(talent) => console.log('share talent', talent)}
      />

      <PostJobModal
        isOpen={showPostJobModal}
        onClose={() => setShowPostJobModal(false)}
        onSubmit={() => setShowPostJobModal(false)}
      />
    </div>
  );
}

export default TalentMarketPage;
