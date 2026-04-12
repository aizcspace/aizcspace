// AI Model Market Page - Redesigned with comprehensive demo data
import { useState, useMemo } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Brain,
  Zap,
  DollarSign,
  Activity,
  Server,
  Cloud,
  BarChart3,
  RefreshCw,
  CheckCircle,
  Cpu,
  TrendingUp,
  Star,
  Users,
  Award,
  Clock,
  Globe,
  Shield,
  Sparkles,
  Layers,
  MessageSquare,
  Image as ImageIcon,
  Code,
  Music,
  Video,
  Search,
  Filter,
  ChevronDown,
  ArrowUpRight,
  Terminal,
  Database,
  Gauge,
  Target
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Input } from '@/components/ui/input';
import { useToast } from '@/hooks/use-toast';
import { MinerSelector } from '@/features/console/ai-models/components/MinerSelector';

// Demo AI Model Types
interface AIModel {
  id: string;
  name: string;
  provider: string;
  description: string;
  category: 'llm' | 'image' | 'code' | 'audio' | 'video' | 'embedding' | 'multimodal';
  status: 'active' | 'maintenance' | 'beta';
  type: 'online' | 'local';
  icon: string;
  color: string;

  // Pricing
  officialPrice: string;
  platformPrice: string;
  discount: string;
  tokenPrice: number;

  // Performance
  latency: string;
  latencyMs: number;
  accuracy: string;
  accuracyScore: number;
  throughput: string;

  // Usage Stats
  usage: number;
  totalCalls: number;
  dailyCalls: number;

  // Capabilities
  contextWindow: number;
  maxTokens: number;
  supportedLanguages: string[];
  features: string[];

  // Provider Info
  providerCount: {
    total: number;
    official: number;
    community: number;
  };

  // Ratings
  rating: number;
  reviewCount: number;

  // Technical Specs
  modelSize: string;
  quantization: string;
  hardware: string[];

  // Use Cases
  useCases: string[];

  // Release Info
  releaseDate: string;
  version: string;
  lastUpdated: string;
}

// Demo Data - Comprehensive AI Models
const demoModels: AIModel[] = [
  {
    id: 'gpt-4o',
    name: 'GPT-4o',
    provider: 'OpenAI',
    description: '最先进的语言模型，支持文本、图像和音频的多模态理解，具备卓越的推理能力和创作能力。',
    category: 'multimodal',
    status: 'active',
    type: 'online',
    icon: '🧠',
    color: 'from-emerald-500 to-teal-500',
    officialPrice: '$0.03 / 1K tokens',
    platformPrice: '$0.021 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.021,
    latency: '320ms',
    latencyMs: 320,
    accuracy: '96.8%',
    accuracyScore: 96.8,
    throughput: '2,500 TPM',
    usage: 2450000,
    totalCalls: 2450000,
    dailyCalls: 89000,
    contextWindow: 128000,
    maxTokens: 4096,
    supportedLanguages: ['中文', 'English', '日本語', 'Español', 'Français', 'Deutsch'],
    features: ['多模态输入', '函数调用', 'JSON模式', '流式输出', '代码解释器'],
    providerCount: { total: 12, official: 3, community: 9 },
    rating: 4.9,
    reviewCount: 3420,
    modelSize: '未知',
    quantization: 'FP16',
    hardware: ['GPU Cluster', 'TPU'],
    useCases: ['智能客服', '内容创作', '代码生成', '数据分析', '教育培训'],
    releaseDate: '2024-05',
    version: '2024-08-06',
    lastUpdated: '2024-08-06'
  },
  {
    id: 'claude-3-5-sonnet',
    name: 'Claude 3.5 Sonnet',
    provider: 'Anthropic',
    description: '具有卓越推理能力的AI助手，在复杂任务处理、代码编写和创意写作方面表现出色。',
    category: 'llm',
    status: 'active',
    type: 'online',
    icon: '🎭',
    color: 'from-orange-500 to-amber-500',
    officialPrice: '$0.015 / 1K tokens',
    platformPrice: '$0.0105 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.0105,
    latency: '280ms',
    latencyMs: 280,
    accuracy: '95.2%',
    accuracyScore: 95.2,
    throughput: '3,000 TPM',
    usage: 1890000,
    totalCalls: 1890000,
    dailyCalls: 67000,
    contextWindow: 200000,
    maxTokens: 8192,
    supportedLanguages: ['中文', 'English', '日本語', '한국어', 'Español'],
    features: ['超长上下文', '工具使用', '视觉理解', '高安全性', '思维链'],
    providerCount: { total: 8, official: 2, community: 6 },
    rating: 4.8,
    reviewCount: 2890,
    modelSize: '未知',
    quantization: 'FP16',
    hardware: ['GPU Cluster'],
    useCases: ['学术研究', '商业分析', '法律文档', '医疗咨询', '创意写作'],
    releaseDate: '2024-06',
    version: '3.5-20241022',
    lastUpdated: '2024-10-22'
  },
  {
    id: 'gemini-1-5-pro',
    name: 'Gemini 1.5 Pro',
    provider: 'Google',
    description: 'Google最新多模态大模型，支持百万级上下文窗口，在代码理解和长文档处理方面领先。',
    category: 'multimodal',
    status: 'active',
    type: 'online',
    icon: '💎',
    color: 'from-blue-500 to-indigo-500',
    officialPrice: '$0.007 / 1K tokens',
    platformPrice: '$0.0049 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.0049,
    latency: '350ms',
    latencyMs: 350,
    accuracy: '94.5%',
    accuracyScore: 94.5,
    throughput: '2,000 TPM',
    usage: 1560000,
    totalCalls: 1560000,
    dailyCalls: 52000,
    contextWindow: 2000000,
    maxTokens: 8192,
    supportedLanguages: ['中文', 'English', '日本語', 'Español', 'Français', 'العربية'],
    features: ['百万上下文', '视频理解', '音频处理', '代码生成', '多语言'],
    providerCount: { total: 10, official: 2, community: 8 },
    rating: 4.7,
    reviewCount: 2150,
    modelSize: '未知',
    quantization: 'FP8/FP16',
    hardware: ['TPU v5', 'GPU Cluster'],
    useCases: ['视频分析', '长文档处理', '代码审查', '多模态AI', '知识库问答'],
    releaseDate: '2024-02',
    version: '001',
    lastUpdated: '2024-09-15'
  },
  {
    id: 'llama-3-1-405b',
    name: 'Llama 3.1 405B',
    provider: 'Meta',
    description: '开源大模型的巅峰之作，4050亿参数带来接近闭源模型的性能，支持商业用途。',
    category: 'llm',
    status: 'active',
    type: 'local',
    icon: '🦙',
    color: 'from-purple-500 to-violet-500',
    officialPrice: '$0.005 / 1K tokens',
    platformPrice: '$0.0035 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.0035,
    latency: '520ms',
    latencyMs: 520,
    accuracy: '93.8%',
    accuracyScore: 93.8,
    throughput: '1,200 TPM',
    usage: 980000,
    totalCalls: 980000,
    dailyCalls: 31000,
    contextWindow: 128000,
    maxTokens: 4096,
    supportedLanguages: ['中文', 'English', '日本語', 'Español', 'Français', 'Deutsch', 'Italiano'],
    features: ['开源可商用', '工具调用', '多语言', '安全对齐', '长上下文'],
    providerCount: { total: 25, official: 1, community: 24 },
    rating: 4.6,
    reviewCount: 1780,
    modelSize: '405B',
    quantization: 'FP8/FP16',
    hardware: ['H100 x8', 'A100 x16'],
    useCases: ['企业部署', '私有化方案', '研究实验', '成本控制', '数据安全'],
    releaseDate: '2024-07',
    version: '3.1-405B-Instruct',
    lastUpdated: '2024-07-23'
  },
  {
    id: 'dall-e-3',
    name: 'DALL-E 3',
    provider: 'OpenAI',
    description: '顶级图像生成模型，根据文本描述生成高质量、细节丰富的图像，支持多种艺术风格。',
    category: 'image',
    status: 'active',
    type: 'online',
    icon: '🎨',
    color: 'from-pink-500 to-rose-500',
    officialPrice: '$0.04 / image',
    platformPrice: '$0.028 / image',
    discount: '30%',
    tokenPrice: 0.028,
    latency: '8.5s',
    latencyMs: 8500,
    accuracy: '92.3%',
    accuracyScore: 92.3,
    throughput: '60 IPM',
    usage: 456000,
    totalCalls: 456000,
    dailyCalls: 15000,
    contextWindow: 0,
    maxTokens: 0,
    supportedLanguages: ['中文', 'English', '日本語', 'Español'],
    features: ['高清输出', '风格控制', '构图理解', '细节修复', '批量生成'],
    providerCount: { total: 6, official: 1, community: 5 },
    rating: 4.8,
    reviewCount: 2340,
    modelSize: '未知',
    quantization: 'N/A',
    hardware: ['GPU Cluster'],
    useCases: ['广告设计', '游戏美术', '电商图片', '概念艺术', '社交媒体'],
    releaseDate: '2023-10',
    version: 'dall-e-3',
    lastUpdated: '2024-01-15'
  },
  {
    id: 'stable-diffusion-xl',
    name: 'Stable Diffusion XL',
    provider: 'Stability AI',
    description: '开源图像生成模型，支持自定义模型和LoRA，社区生态丰富，可本地部署。',
    category: 'image',
    status: 'active',
    type: 'local',
    icon: '🖼️',
    color: 'from-cyan-500 to-blue-500',
    officialPrice: '$0.008 / image',
    platformPrice: '$0.0056 / image',
    discount: '30%',
    tokenPrice: 0.0056,
    latency: '3.2s',
    latencyMs: 3200,
    accuracy: '89.5%',
    accuracyScore: 89.5,
    throughput: '200 IPM',
    usage: 723000,
    totalCalls: 723000,
    dailyCalls: 24000,
    contextWindow: 0,
    maxTokens: 77,
    supportedLanguages: ['English', '中文', '日本語'],
    features: ['开源免费', 'LoRA支持', 'ControlNet', 'Inpainting', '高清修复'],
    providerCount: { total: 35, official: 1, community: 34 },
    rating: 4.5,
    reviewCount: 3120,
    modelSize: '3.5B',
    quantization: 'FP16',
    hardware: ['RTX 4090', 'A100', 'H100'],
    useCases: ['AI绘画', '头像生成', '产品渲染', '建筑设计', '室内设计'],
    releaseDate: '2023-07',
    version: 'SDXL 1.0',
    lastUpdated: '2024-03-20'
  },
  {
    id: 'codellama-70b',
    name: 'CodeLlama 70B',
    provider: 'Meta',
    description: '专为代码生成优化的开源模型，支持多种编程语言，代码补全和解释能力出色。',
    category: 'code',
    status: 'active',
    type: 'local',
    icon: '💻',
    color: 'from-indigo-500 to-purple-500',
    officialPrice: '$0.003 / 1K tokens',
    platformPrice: '$0.0021 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.0021,
    latency: '180ms',
    latencyMs: 180,
    accuracy: '91.2%',
    accuracyScore: 91.2,
    throughput: '4,000 TPM',
    usage: 1120000,
    totalCalls: 1120000,
    dailyCalls: 38000,
    contextWindow: 16384,
    maxTokens: 4096,
    supportedLanguages: ['Python', 'JavaScript', 'TypeScript', 'Java', 'C++', 'Go', 'Rust', 'SQL'],
    features: ['代码补全', '代码解释', 'Bug修复', '重构建议', '单元测试生成'],
    providerCount: { total: 18, official: 1, community: 17 },
    rating: 4.6,
    reviewCount: 1980,
    modelSize: '70B',
    quantization: 'FP16',
    hardware: ['A100 x2', 'H100'],
    useCases: ['软件开发', '代码审查', '自动化测试', '技术文档', '编程教学'],
    releaseDate: '2023-08',
    version: 'CodeLlama-70b-Instruct',
    lastUpdated: '2024-02-28'
  },
  {
    id: 'gpt-4o-mini',
    name: 'GPT-4o Mini',
    provider: 'OpenAI',
    description: '高性价比的小型多模态模型，速度快成本低，适合大规模部署和边缘计算场景。',
    category: 'multimodal',
    status: 'active',
    type: 'online',
    icon: '⚡',
    color: 'from-green-500 to-emerald-500',
    officialPrice: '$0.0006 / 1K tokens',
    platformPrice: '$0.00042 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.00042,
    latency: '120ms',
    latencyMs: 120,
    accuracy: '89.8%',
    accuracyScore: 89.8,
    throughput: '10,000 TPM',
    usage: 3890000,
    totalCalls: 3890000,
    dailyCalls: 130000,
    contextWindow: 128000,
    maxTokens: 4096,
    supportedLanguages: ['中文', 'English', '日本語', 'Español', 'Français'],
    features: ['极速响应', '低成本', '多模态', '函数调用', '流式输出'],
    providerCount: { total: 15, official: 3, community: 12 },
    rating: 4.5,
    reviewCount: 4250,
    modelSize: '8B',
    quantization: 'FP16',
    hardware: ['GPU Cluster'],
    useCases: ['聊天机器人', '实时翻译', '内容审核', '快速原型', '批量处理'],
    releaseDate: '2024-07',
    version: 'gpt-4o-mini-2024-07-18',
    lastUpdated: '2024-07-18'
  },
  {
    id: 'whisper-large-v3',
    name: 'Whisper Large v3',
    provider: 'OpenAI',
    description: '顶级语音识别模型，支持99种语言，在转写准确率和鲁棒性方面业界领先。',
    category: 'audio',
    status: 'active',
    type: 'local',
    icon: '🎤',
    color: 'from-amber-500 to-orange-500',
    officialPrice: '$0.006 / minute',
    platformPrice: '$0.0042 / minute',
    discount: '30%',
    tokenPrice: 0.0042,
    latency: '0.3x real-time',
    latencyMs: 300,
    accuracy: '94.2%',
    accuracyScore: 94.2,
    throughput: '10 hours/min',
    usage: 567000,
    totalCalls: 567000,
    dailyCalls: 19000,
    contextWindow: 0,
    maxTokens: 0,
    supportedLanguages: ['99种语言', '中文', 'English', '日本語', 'Español'],
    features: ['多语言支持', '时间戳', '说话人分离', '翻译功能', '噪音抑制'],
    providerCount: { total: 12, official: 1, community: 11 },
    rating: 4.7,
    reviewCount: 1560,
    modelSize: '1.5B',
    quantization: 'FP16',
    hardware: ['GPU', 'CPU优化'],
    useCases: ['会议记录', '字幕生成', '客服质检', '语音助手', '播客转写'],
    releaseDate: '2023-11',
    version: 'large-v3',
    lastUpdated: '2024-01-10'
  },
  {
    id: 'text-embedding-3-large',
    name: 'Text Embedding 3 Large',
    provider: 'OpenAI',
    description: '最先进的文本嵌入模型，3072维向量表示，在语义搜索和聚类任务上表现卓越。',
    category: 'embedding',
    status: 'active',
    type: 'online',
    icon: '🔢',
    color: 'from-teal-500 to-cyan-500',
    officialPrice: '$0.00013 / 1K tokens',
    platformPrice: '$0.000091 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.000091,
    latency: '45ms',
    latencyMs: 45,
    accuracy: '96.5%',
    accuracyScore: 96.5,
    throughput: '50,000 TPM',
    usage: 5230000,
    totalCalls: 5230000,
    dailyCalls: 175000,
    contextWindow: 8191,
    maxTokens: 1,
    supportedLanguages: ['中文', 'English', '日本語', 'Español', 'Français'],
    features: ['高维向量', '语义搜索', 'RAG增强', '聚类分析', '相似度计算'],
    providerCount: { total: 8, official: 1, community: 7 },
    rating: 4.8,
    reviewCount: 980,
    modelSize: '未知',
    quantization: 'FP16',
    hardware: ['GPU Cluster'],
    useCases: ['知识库检索', '语义搜索', '推荐系统', '重复检测', '文档分类'],
    releaseDate: '2024-01',
    version: 'text-embedding-3-large',
    lastUpdated: '2024-01-25'
  },
  {
    id: 'mistral-large-2',
    name: 'Mistral Large 2',
    provider: 'Mistral AI',
    description: '欧洲顶级大模型，1230亿参数，在多语言理解和代码生成方面表现优异。',
    category: 'llm',
    status: 'active',
    type: 'online',
    icon: '🌊',
    color: 'from-sky-500 to-blue-600',
    officialPrice: '$0.008 / 1K tokens',
    platformPrice: '$0.0056 / 1K tokens',
    discount: '30%',
    tokenPrice: 0.0056,
    latency: '290ms',
    latencyMs: 290,
    accuracy: '93.5%',
    accuracyScore: 93.5,
    throughput: '2,800 TPM',
    usage: 678000,
    totalCalls: 678000,
    dailyCalls: 22600,
    contextWindow: 128000,
    maxTokens: 4096,
    supportedLanguages: ['中文', 'English', 'Français', 'Deutsch', 'Español', 'Italiano'],
    features: ['欧洲制造', '多语言', '代码专家', '函数调用', 'JSON模式'],
    providerCount: { total: 10, official: 2, community: 8 },
    rating: 4.6,
    reviewCount: 1420,
    modelSize: '123B',
    quantization: 'FP16',
    hardware: ['GPU Cluster'],
    useCases: ['欧洲企业', '多语言应用', '代码开发', '数据分析', '内容生成'],
    releaseDate: '2024-07',
    version: 'mistral-large-2407',
    lastUpdated: '2024-07-24'
  },
  {
    id: 'sora',
    name: 'Sora',
    provider: 'OpenAI',
    description: '革命性的视频生成模型，根据文本描述生成高质量、连贯的短视频内容。',
    category: 'video',
    status: 'beta',
    type: 'online',
    icon: '🎬',
    color: 'from-red-500 to-pink-600',
    officialPrice: '$0.50 / video',
    platformPrice: '$0.35 / video',
    discount: '30%',
    tokenPrice: 0.35,
    latency: '60s',
    latencyMs: 60000,
    accuracy: '88.9%',
    accuracyScore: 88.9,
    throughput: '5 VPM',
    usage: 45000,
    totalCalls: 45000,
    dailyCalls: 1500,
    contextWindow: 0,
    maxTokens: 0,
    supportedLanguages: ['English', '中文'],
    features: ['视频生成', '物理模拟', '多镜头', '角色一致性', '高清输出'],
    providerCount: { total: 3, official: 1, community: 2 },
    rating: 4.9,
    reviewCount: 680,
    modelSize: '未知',
    quantization: 'N/A',
    hardware: ['GPU Cluster'],
    useCases: ['影视制作', '广告创意', '游戏过场', '教育培训', '社交媒体'],
    releaseDate: '2024-02',
    version: 'sora-1.0',
    lastUpdated: '2024-12-01'
  }
];

// Category definitions
const categories = [
  { id: 'all', name: '全部模型', icon: Layers, color: 'bg-slate-100 text-slate-700' },
  { id: 'llm', name: '大语言模型', icon: MessageSquare, color: 'bg-blue-100 text-blue-700' },
  { id: 'multimodal', name: '多模态', icon: Sparkles, color: 'bg-purple-100 text-purple-700' },
  { id: 'image', name: '图像生成', icon: ImageIcon, color: 'bg-pink-100 text-pink-700' },
  { id: 'code', name: '代码生成', icon: Code, color: 'bg-indigo-100 text-indigo-700' },
  { id: 'audio', name: '语音处理', icon: Music, color: 'bg-amber-100 text-amber-700' },
  { id: 'video', name: '视频生成', icon: Video, color: 'bg-red-100 text-red-700' },
  { id: 'embedding', name: '文本嵌入', icon: Database, color: 'bg-teal-100 text-teal-700' },
];

// Animation wrapper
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

export function AIModelMarketPage() {
  const { toast } = useToast();
  const [selectedModel, setSelectedModel] = useState<string | null>(null);
  const [selectedModelData, setSelectedModelData] = useState<AIModel | null>(null);
  const [activeTab, setActiveTab] = useState<'models' | 'comparison' | 'trending'>('models');
  const [search, setSearch] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [sortBy, setSortBy] = useState<'rating' | 'price' | 'latency' | 'usage'>('rating');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');

  // Filter and sort models
  const filteredModels = useMemo(() => {
    let result = [...demoModels];

    // Search filter
    if (search) {
      const searchLower = search.toLowerCase();
      result = result.filter(m =>
        m.name.toLowerCase().includes(searchLower) ||
        m.provider.toLowerCase().includes(searchLower) ||
        m.description.toLowerCase().includes(searchLower)
      );
    }

    // Category filter
    if (selectedCategory !== 'all') {
      result = result.filter(m => m.category === selectedCategory);
    }

    // Sort
    result.sort((a, b) => {
      switch (sortBy) {
        case 'rating':
          return b.rating - a.rating;
        case 'price':
          return a.tokenPrice - b.tokenPrice;
        case 'latency':
          return a.latencyMs - b.latencyMs;
        case 'usage':
          return b.usage - a.usage;
        default:
          return 0;
      }
    });

    return result;
  }, [search, selectedCategory, sortBy]);

  // Stats calculations
  const stats = useMemo(() => {
    const totalModels = demoModels.length;
    const totalCalls = demoModels.reduce((sum, m) => sum + m.totalCalls, 0);
    const avgRating = demoModels.reduce((sum, m) => sum + m.rating, 0) / totalModels;
    const activeProviders = demoModels.reduce((sum, m) => sum + m.providerCount.total, 0);

    return {
      totalModels,
      totalCalls,
      avgRating: avgRating.toFixed(1),
      activeProviders,
      savings: '30%'
    };
  }, []);

  const formatNumber = (num: number) => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  };

  const handleUseModel = (model: AIModel) => {
    if (selectedModel === model.id) {
      setSelectedModel(null);
      setSelectedModelData(null);
      toast({ title: '已取消选择', description: `已取消选择 ${model.name}` });
    } else {
      setSelectedModel(model.id);
      setSelectedModelData(model);
      toast({ title: '模型已选择', description: `已选择 ${model.name}，请选择一个矿工来提供服务` });
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50/30 to-indigo-50/30 py-6 px-4 sm:px-6 lg:px-8">
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <FadeIn>
          <div className="text-center mb-10">
            <motion.div
              className="inline-flex items-center gap-3 px-6 py-3 bg-gradient-to-r from-blue-600 to-indigo-600 text-white rounded-full text-sm font-semibold mb-6 shadow-lg shadow-blue-500/25"
              whileHover={{ scale: 1.02 }}
              whileTap={{ scale: 0.98 }}
            >
              <Brain className="w-5 h-5" />
              AI 模型市场
              <Badge variant="secondary" className="bg-white/20 text-white border-0">
                {stats.totalModels} 模型
              </Badge>
            </motion.div>
            <h1 className="text-4xl md:text-5xl font-bold mb-4 bg-gradient-to-r from-slate-900 via-blue-900 to-indigo-900 bg-clip-text text-transparent">
              发现顶尖 AI 模型
            </h1>
            <p className="text-lg text-slate-600 max-w-2xl mx-auto">
              基于区块链预言机的去中心化 AI 模型市场，享受 <span className="text-blue-600 font-semibold">{stats.savings}</span> 平台专属优惠
            </p>
          </div>
        </FadeIn>

        {/* Selected Model & Miner Selection */}
        <AnimatePresence>
          {selectedModelData && (
            <motion.div
              initial={{ opacity: 0, y: -20 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -20 }}
              className="mb-6"
            >
              <GlassCard className="border-2 border-blue-500/50 bg-blue-50/30">
                <div className="p-6">
                  <div className="flex items-start justify-between mb-4">
                    <div className="flex items-center gap-4">
                      <div className={`w-16 h-16 bg-gradient-to-r ${selectedModelData.color} rounded-2xl flex items-center justify-center text-3xl shadow-lg`}>
                        {selectedModelData.icon}
                      </div>
                      <div>
                        <h2 className="text-xl font-bold text-slate-900">{selectedModelData.name}</h2>
                        <p className="text-slate-500">{selectedModelData.provider} • {selectedModelData.description.slice(0, 60)}...</p>
                        <div className="flex items-center gap-2 mt-1">
                          <Badge className="bg-green-100 text-green-700">{selectedModelData.discount} 优惠</Badge>
                          <Badge variant="outline">{selectedModelData.latency}</Badge>
                        </div>
                      </div>
                    </div>
                    <Button variant="ghost" size="sm" onClick={() => handleUseModel(selectedModelData)}>
                      清除选择
                    </Button>
                  </div>

                  {/* Miner Selection */}
                  <div className="border-t border-slate-200 pt-4">
                    <h3 className="text-sm font-semibold text-slate-700 mb-3 flex items-center gap-2">
                      <Server className="w-4 h-4" />
                      选择矿工
                    </h3>
                    <MinerSelector
                      provider={selectedModelData.provider.toLowerCase()}
                      modelId={selectedModelData.id}
                      onMinerChange={(miner) => {
                        if (miner) {
                          toast({
                            title: '矿工已选择',
                            description: `请求将通过矿工 ${miner.miner_id} 转发，延迟 ${miner.latency_ms}ms`,
                          });
                        }
                      }}
                    />
                    <p className="text-xs text-slate-500 mt-2">
                      选择一个矿工来提供模型服务。矿工的延迟和价格可能不同。
                    </p>
                  </div>
                </div>
              </GlassCard>
            </motion.div>
          )}
        </AnimatePresence>

        {/* Stats Overview */}
        <FadeIn delay={0.1}>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
            {[
              { label: '总调用量', value: formatNumber(stats.totalCalls), icon: Activity, color: 'from-blue-500 to-cyan-500' },
              { label: '平均评分', value: stats.avgRating, icon: Star, color: 'from-amber-500 to-orange-500', suffix: '/5' },
              { label: '活跃提供商', value: stats.activeProviders, icon: Globe, color: 'from-emerald-500 to-teal-500' },
              { label: '平台优惠', value: stats.savings, icon: TrendingUp, color: 'from-purple-500 to-pink-500' },
            ].map((stat, idx) => (
              <GlassCard key={idx} delay={idx * 0.05}>
                <CardContent className="p-5">
                  <div className="flex items-center gap-3">
                    <div className={`w-10 h-10 bg-gradient-to-r ${stat.color} rounded-xl flex items-center justify-center`}>
                      <stat.icon className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <p className="text-2xl font-bold text-slate-900">{stat.value}{stat.suffix || ''}</p>
                      <p className="text-xs text-slate-500">{stat.label}</p>
                    </div>
                  </div>
                </CardContent>
              </GlassCard>
            ))}
          </div>
        </FadeIn>

        {/* Tab Navigation */}
        <FadeIn delay={0.2}>
          <div className="flex flex-col sm:flex-row items-center justify-between gap-4 mb-6">
            <div className="inline-flex bg-white/80 backdrop-blur-sm rounded-xl p-1 shadow-lg">
              {[
                { id: 'models', label: '模型列表', icon: Brain },
                { id: 'comparison', label: '价格对比', icon: BarChart3 },
                { id: 'trending', label: '热门趋势', icon: TrendingUp },
              ].map((tab) => {
                const Icon = tab.icon;
                return (
                  <Button
                    key={tab.id}
                    variant={activeTab === tab.id ? 'default' : 'ghost'}
                    onClick={() => setActiveTab(tab.id as any)}
                    className={`flex items-center gap-2 px-4 py-2 rounded-lg transition-all ${
                      activeTab === tab.id
                        ? 'bg-gradient-to-r from-blue-600 to-indigo-600 text-white shadow-md'
                        : 'hover:bg-slate-100'
                    }`}
                  >
                    <Icon className="w-4 h-4" />
                    {tab.label}
                  </Button>
                );
              })}
            </div>

            <div className="flex items-center gap-2">
              <Button
                variant={viewMode === 'grid' ? 'default' : 'outline'}
                size="sm"
                onClick={() => setViewMode('grid')}
                className={viewMode === 'grid' ? 'bg-blue-600' : ''}
              >
                <Layers className="w-4 h-4" />
              </Button>
              <Button
                variant={viewMode === 'list' ? 'default' : 'outline'}
                size="sm"
                onClick={() => setViewMode('list')}
                className={viewMode === 'list' ? 'bg-blue-600' : ''}
              >
                <Terminal className="w-4 h-4" />
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* Filters */}
        <FadeIn delay={0.25}>
          <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-4 shadow-lg mb-6">
            <div className="flex flex-col lg:flex-row gap-4">
              {/* Search */}
              <div className="relative flex-1">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                <Input
                  placeholder="搜索模型名称、提供商..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="pl-10 bg-white border-slate-200"
                />
              </div>

              {/* Category Filter */}
              <div className="flex flex-wrap gap-2">
                {categories.map((cat) => {
                  const Icon = cat.icon;
                  return (
                    <Button
                      key={cat.id}
                      variant={selectedCategory === cat.id ? 'default' : 'outline'}
                      size="sm"
                      onClick={() => setSelectedCategory(cat.id)}
                      className={`flex items-center gap-1.5 ${
                        selectedCategory === cat.id
                          ? 'bg-slate-900 text-white'
                          : 'bg-white hover:bg-slate-50'
                      }`}
                    >
                      <Icon className="w-3.5 h-3.5" />
                      {cat.name}
                    </Button>
                  );
                })}
              </div>

              {/* Sort */}
              <div className="flex items-center gap-2">
                <Filter className="w-4 h-4 text-slate-400" />
                <select
                  value={sortBy}
                  onChange={(e) => setSortBy(e.target.value as any)}
                  className="bg-white border border-slate-200 rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  <option value="rating">按评分排序</option>
                  <option value="price">按价格排序</option>
                  <option value="latency">按延迟排序</option>
                  <option value="usage">按热度排序</option>
                </select>
              </div>
            </div>
          </div>
        </FadeIn>

        {/* Results Count */}
        <div className="mb-4 text-sm text-slate-600">
          找到 <span className="font-bold text-slate-900">{filteredModels.length}</span> 个模型
        </div>

        {/* Models Grid/List */}
        <AnimatePresence mode="wait">
          {activeTab === 'models' && (
            <motion.div
              key="models"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              className={viewMode === 'grid'
                ? 'grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6'
                : 'space-y-4'
              }
            >
              {filteredModels.map((model, idx) => (
                <GlassCard key={model.id} delay={idx * 0.05} className="group">
                  <div className="p-6">
                    {/* Header */}
                    <div className="flex items-start justify-between mb-4">
                      <div className="flex items-center gap-3">
                        <div className={`w-14 h-14 bg-gradient-to-r ${model.color} rounded-2xl flex items-center justify-center text-3xl shadow-lg`}>
                          {model.icon}
                        </div>
                        <div>
                          <h3 className="font-bold text-lg text-slate-900">{model.name}</h3>
                          <p className="text-sm text-slate-500">{model.provider}</p>
                        </div>
                      </div>
                      <div className="flex flex-col items-end gap-1">
                        <Badge
                          variant={model.status === 'active' ? 'default' : model.status === 'beta' ? 'secondary' : 'outline'}
                          className={model.status === 'active' ? 'bg-green-100 text-green-700 hover:bg-green-100' : ''}
                        >
                          {model.status === 'active' ? '运行中' : model.status === 'beta' ? '测试中' : '维护中'}
                        </Badge>
                        {model.type === 'local' && (
                          <Badge variant="outline" className="text-xs bg-purple-50 text-purple-700 border-purple-200">
                            本地部署
                          </Badge>
                        )}
                      </div>
                    </div>

                    {/* Description */}
                    <p className="text-sm text-slate-600 mb-4 line-clamp-2">{model.description}</p>

                    {/* Rating & Stats */}
                    <div className="flex items-center gap-4 mb-4 text-sm">
                      <div className="flex items-center gap-1">
                        <Star className="w-4 h-4 text-amber-500 fill-amber-500" />
                        <span className="font-semibold">{model.rating}</span>
                        <span className="text-slate-400">({formatNumber(model.reviewCount)})</span>
                      </div>
                      <div className="flex items-center gap-1 text-slate-500">
                        <Users className="w-4 h-4" />
                        <span>{model.providerCount.total} 提供商</span>
                      </div>
                    </div>

                    {/* Key Specs */}
                    <div className="grid grid-cols-3 gap-2 mb-4">
                      <div className="bg-slate-50 rounded-lg p-2 text-center">
                        <Clock className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                        <p className="text-xs text-slate-500">延迟</p>
                        <p className="font-semibold text-sm">{model.latency}</p>
                      </div>
                      <div className="bg-slate-50 rounded-lg p-2 text-center">
                        <Target className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                        <p className="text-xs text-slate-500">准确率</p>
                        <p className="font-semibold text-sm">{model.accuracy}</p>
                      </div>
                      <div className="bg-slate-50 rounded-lg p-2 text-center">
                        <Activity className="w-4 h-4 mx-auto mb-1 text-slate-400" />
                        <p className="text-xs text-slate-500">调用量</p>
                        <p className="font-semibold text-sm">{formatNumber(model.usage)}</p>
                      </div>
                    </div>

                    {/* Features */}
                    <div className="flex flex-wrap gap-1 mb-4">
                      {model.features.slice(0, 3).map((feature, i) => (
                        <Badge key={i} variant="secondary" className="text-xs bg-slate-100">
                          {feature}
                        </Badge>
                      ))}
                      {model.features.length > 3 && (
                        <Badge variant="secondary" className="text-xs bg-slate-100">
                          +{model.features.length - 3}
                        </Badge>
                      )}
                    </div>

                    {/* Pricing */}
                    <div className="bg-gradient-to-r from-slate-50 to-slate-100 rounded-xl p-4 mb-4">
                      <div className="flex items-center justify-between mb-2">
                        <span className="text-sm text-slate-500">官方价格</span>
                        <span className="text-sm text-slate-400 line-through">{model.officialPrice}</span>
                      </div>
                      <div className="flex items-center justify-between">
                        <span className="text-sm font-medium text-slate-700">平台价格</span>
                        <div className="flex items-center gap-2">
                          <span className="text-lg font-bold text-blue-600">{model.platformPrice}</span>
                          <Badge className="bg-green-100 text-green-700 border-0 text-xs">
                            省 {model.discount}
                          </Badge>
                        </div>
                      </div>
                    </div>

                    {/* Action Button */}
                    <Button
                      onClick={() => handleUseModel(model)}
                      className={`w-full transition-all ${
                        selectedModel === model.id
                          ? 'bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700'
                          : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                      }`}
                    >
                      {selectedModel === model.id ? (
                        <><CheckCircle className="w-4 h-4 mr-2" /> 已选择</>
                      ) : (
                        <><Zap className="w-4 h-4 mr-2" /> 使用模型</>
                      )}
                    </Button>
                  </div>
                </GlassCard>
              ))}
            </motion.div>
          )}

          {activeTab === 'comparison' && (
            <motion.div
              key="comparison"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
            >
              <GlassCard>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <BarChart3 className="w-5 h-5" />
                    模型价格对比
                  </CardTitle>
                  <CardDescription>平台价格 vs 官方价格，平均节省 30%</CardDescription>
                </CardHeader>
                <CardContent>
                  <div className="space-y-4">
                    {filteredModels.slice(0, 8).map((model, idx) => (
                      <div key={model.id} className="flex items-center gap-4 p-4 bg-slate-50 rounded-xl">
                        <div className={`w-10 h-10 bg-gradient-to-r ${model.color} rounded-lg flex items-center justify-center text-lg`}>
                          {model.icon}
                        </div>
                        <div className="flex-1">
                          <div className="flex items-center gap-2 mb-1">
                            <span className="font-semibold">{model.name}</span>
                            <Badge variant="outline" className="text-xs">{model.provider}</Badge>
                          </div>
                          <div className="flex items-center gap-4 text-sm text-slate-500">
                            <span>评分: {model.rating}</span>
                            <span>延迟: {model.latency}</span>
                            <span>准确率: {model.accuracy}</span>
                          </div>
                        </div>
                        <div className="text-right">
                          <p className="text-sm text-slate-400 line-through">{model.officialPrice}</p>
                          <p className="text-lg font-bold text-blue-600">{model.platformPrice}</p>
                          <Badge className="bg-green-100 text-green-700 border-0 text-xs">
                            节省 {model.discount}
                          </Badge>
                        </div>
                      </div>
                    ))}
                  </div>
                </CardContent>
              </GlassCard>
            </motion.div>
          )}

          {activeTab === 'trending' && (
            <motion.div
              key="trending"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
            >
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <GlassCard>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <TrendingUp className="w-5 h-5" />
                      热门模型排行
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3">
                      {demoModels
                        .sort((a, b) => b.usage - a.usage)
                        .slice(0, 5)
                        .map((model, idx) => (
                          <div key={model.id} className="flex items-center gap-3 p-3 bg-slate-50 rounded-xl">
                            <div className="w-8 h-8 bg-gradient-to-r from-amber-500 to-orange-500 rounded-lg flex items-center justify-center text-white font-bold text-sm">
                              {idx + 1}
                            </div>
                            <div className={`w-10 h-10 bg-gradient-to-r ${model.color} rounded-lg flex items-center justify-center text-lg`}>
                              {model.icon}
                            </div>
                            <div className="flex-1">
                              <p className="font-medium">{model.name}</p>
                              <p className="text-xs text-slate-500">{model.provider}</p>
                            </div>
                            <div className="text-right">
                              <p className="font-semibold">{formatNumber(model.usage)}</p>
                              <p className="text-xs text-slate-500">次调用</p>
                            </div>
                          </div>
                        ))}
                    </div>
                  </CardContent>
                </GlassCard>

                <GlassCard>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <Award className="w-5 h-5" />
                      最高评分模型
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3">
                      {demoModels
                        .sort((a, b) => b.rating - a.rating)
                        .slice(0, 5)
                        .map((model, idx) => (
                          <div key={model.id} className="flex items-center gap-3 p-3 bg-slate-50 rounded-xl">
                            <div className="w-8 h-8 bg-gradient-to-r from-emerald-500 to-teal-500 rounded-lg flex items-center justify-center text-white font-bold text-sm">
                              {idx + 1}
                            </div>
                            <div className={`w-10 h-10 bg-gradient-to-r ${model.color} rounded-lg flex items-center justify-center text-lg`}>
                              {model.icon}
                            </div>
                            <div className="flex-1">
                              <p className="font-medium">{model.name}</p>
                              <p className="text-xs text-slate-500">{model.provider}</p>
                            </div>
                            <div className="text-right">
                              <div className="flex items-center gap-1">
                                <Star className="w-4 h-4 text-amber-500 fill-amber-500" />
                                <span className="font-semibold">{model.rating}</span>
                              </div>
                              <p className="text-xs text-slate-500">{formatNumber(model.reviewCount)} 评价</p>
                            </div>
                          </div>
                        ))}
                    </div>
                  </CardContent>
                </GlassCard>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
}
