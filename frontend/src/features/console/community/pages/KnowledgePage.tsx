import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api-simple';
import { useToast } from '@/components/ui/use-toast';
import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  BookOpen,
  Search,
  Plus,
  Download,
  Share2,
  Bookmark,
  Star,
  Eye,
  Clock,
  Tag,
  FileText,
  Video,
  Image as ImageIcon,
  Code,
  Database,
  CheckCircle,
  Award,
  Sparkles,
  Filter,
  ChevronDown,
  Brain
} from 'lucide-react';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { useLanguage } from '@/context/LanguageContext';

interface KnowledgeItem {
  id: string;
  title: string;
  description: string;
  content: string;
  author: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator' | 'expert';
    isVerified: boolean;
    reputation: number;
  };
  type: 'document' | 'video' | 'tutorial' | 'api' | 'code' | 'image' | 'dataset';
  category: string;
  tags: string[];
  difficulty: 'beginner' | 'intermediate' | 'advanced' | 'expert';
  language: string;
  fileSize?: number;
  duration?: number;
  views: number;
  likes: number;
  downloads: number;
  isBookmarked: boolean;
  isLiked: boolean;
  isFeatured: boolean;
  isOfficial: boolean;
  createdAt: string;
  updatedAt: string;
  lastAccessed: string;
}

interface Category {
  id: string;
  name: string;
  nameEn: string;
  icon: string;
  gradient: string;
  count: number;
  description: string;
}

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component with glassmorphism
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

const typeIcons = {
  document: FileText,
  video: Video,
  tutorial: BookOpen,
  api: Code,
  code: Code,
  image: ImageIcon,
  dataset: Database,
};

const difficultyColors = {
  beginner: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  intermediate: 'bg-blue-500/10 text-blue-400 border-blue-500/20',
  advanced: 'bg-amber-500/10 text-amber-400 border-amber-500/20',
  expert: 'bg-rose-500/10 text-rose-400 border-rose-500/20',
};

const difficultyTexts: Record<string, string> = {
  beginner: '初级',
  intermediate: '中级',
  advanced: '高级',
  expert: '专家',
};

const difficultyTextsEn: Record<string, string> = {
  beginner: 'Beginner',
  intermediate: 'Intermediate',
  advanced: 'Advanced',
  expert: 'Expert',
};

function formatTimeAgo(dateString: string, isZh: boolean): string {
  const date = new Date(dateString);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const minutes = Math.floor(diff / 60000);
  const hours = Math.floor(diff / 3600000);
  const days = Math.floor(diff / 86400000);

  if (isZh) {
    if (minutes < 1) return '刚刚';
    if (minutes < 60) return `${minutes}分钟前`;
    if (hours < 24) return `${hours}小时前`;
    if (days < 30) return `${days}天前`;
    return date.toLocaleDateString('zh-CN');
  } else {
    if (minutes < 1) return 'just now';
    if (minutes < 60) return `${minutes}m ago`;
    if (hours < 24) return `${hours}h ago`;
    if (days < 30) return `${days}d ago`;
    return date.toLocaleDateString('en-US');
  }
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`;
}

function formatDuration(seconds: number, isZh: boolean): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);

  if (isZh) {
    if (hours > 0) return `${hours}小时${minutes}分钟`;
    return `${minutes}分钟`;
  } else {
    if (hours > 0) return `${hours}h ${minutes}m`;
    return `${minutes}m`;
  }
}

// Mock data for demonstration
const mockKnowledgeItems: KnowledgeItem[] = [
  {
    id: '1',
    title: 'R2R 框架完整集成指南',
    description: '详细介绍了如何将 R2R (Retrieval-to-Retrieval) 框架集成到现有项目中，包含最佳实践和常见问题解决方案。',
    content: '',
    author: {
      id: 'u1',
      name: 'TechExpert',
      role: 'expert',
      isVerified: true,
      reputation: 2580,
    },
    type: 'document',
    category: 'r2r',
    tags: ['R2R', 'AI', '集成', '教程'],
    difficulty: 'advanced',
    language: '中文',
    fileSize: 2.5 * 1024 * 1024,
    views: 1250,
    likes: 89,
    downloads: 456,
    isBookmarked: false,
    isLiked: false,
    isFeatured: true,
    isOfficial: true,
    createdAt: '2024-03-20T10:00:00Z',
    updatedAt: '2024-03-21T15:00:00Z',
    lastAccessed: '2024-03-22T08:00:00Z',
  },
  {
    id: '2',
    title: 'OpenHands 开发环境搭建教程',
    description: '从零开始搭建 OpenHands 开发环境的完整教程，包含 Docker 配置、依赖安装和调试技巧。',
    content: '',
    author: {
      id: 'u2',
      name: 'DevMaster',
      role: 'admin',
      isVerified: true,
      reputation: 1890,
    },
    type: 'tutorial',
    category: 'openhands',
    tags: ['OpenHands', 'Docker', '开发环境'],
    difficulty: 'intermediate',
    language: '中文',
    fileSize: 1.8 * 1024 * 1024,
    views: 980,
    likes: 67,
    downloads: 234,
    isBookmarked: true,
    isLiked: true,
    isFeatured: false,
    isOfficial: false,
    createdAt: '2024-03-18T14:00:00Z',
    updatedAt: '2024-03-19T10:00:00Z',
    lastAccessed: '2024-03-21T16:00:00Z',
  },
  {
    id: '3',
    title: 'Aptos 智能合约开发入门',
    description: 'Move 语言基础、智能合约编写、测试和部署的完整指南。',
    content: '',
    author: {
      id: 'u3',
      name: 'BlockchainDev',
      role: 'expert',
      isVerified: true,
      reputation: 3200,
    },
    type: 'code',
    category: 'blockchain',
    tags: ['Aptos', 'Move', '智能合约', '区块链'],
    difficulty: 'beginner',
    language: '中文',
    views: 1560,
    likes: 124,
    downloads: 678,
    isBookmarked: false,
    isLiked: false,
    isFeatured: true,
    isOfficial: true,
    createdAt: '2024-03-15T09:00:00Z',
    updatedAt: '2024-03-20T12:00:00Z',
    lastAccessed: '2024-03-22T10:00:00Z',
  },
];

export function KnowledgePage() {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [selectedType, setSelectedType] = useState('all');
  const [selectedDifficulty, setSelectedDifficulty] = useState('all');
  const [sortBy, setSortBy] = useState('latest');
  const [knowledgeItems, setKnowledgeItems] = useState<KnowledgeItem[]>(mockKnowledgeItems);

  const { data, isLoading: loading, error } = useQuery({
    queryKey: ['knowledge', sortBy, searchQuery, selectedCategory, selectedType, selectedDifficulty],
    queryFn: async () => {
      try {
        const res = await apiClient.get<any>('/v2/community/knowledge', {
          params: {
            category: selectedCategory !== 'all' ? selectedCategory : undefined,
            type: selectedType !== 'all' ? selectedType : undefined,
            difficulty: selectedDifficulty !== 'all' ? selectedDifficulty : undefined,
            sortBy,
            search: searchQuery || undefined
          }
        });
        return res.data?.data || mockKnowledgeItems;
      } catch (err) {
        return mockKnowledgeItems;
      }
    },
    retry: 1,
  });

  const categories: Category[] = [
    { id: 'r2r', name: 'R2R集成指南', nameEn: 'R2R Integration Guide', icon: '🔧', gradient: 'from-blue-500 to-cyan-500', count: 15, description: 'R2R框架集成、配置和最佳实践' },
    { id: 'openhands', name: 'OpenHands开发', nameEn: 'OpenHands Development', icon: '🤖', gradient: 'from-purple-500 to-pink-500', count: 12, description: 'OpenHands环境搭建和开发指南' },
    { id: 'blockchain', name: '区块链技术', nameEn: 'Blockchain Technology', icon: '⛓️', gradient: 'from-green-500 to-emerald-500', count: 18, description: '智能合约、DeFi和区块链开发' },
    { id: 'ai', name: 'AI模型训练', nameEn: 'AI Model Training', icon: '🧠', gradient: 'from-orange-500 to-red-500', count: 20, description: 'AI模型训练、微调和部署' },
    { id: 'api', name: 'API文档', nameEn: 'API Documentation', icon: '📚', gradient: 'from-indigo-500 to-blue-500', count: 25, description: 'API接口文档和使用指南' },
    { id: 'tutorial', name: '教程指南', nameEn: 'Tutorials', icon: '📖', gradient: 'from-pink-500 to-rose-500', count: 30, description: '详细的教程和实战指南' }
  ];

  const getCategoryInfo = (categoryId: string): Category => {
    return categories.find(cat => cat.id === categoryId) || {
      id: categoryId,
      name: categoryId,
      nameEn: categoryId,
      icon: '📄',
      gradient: 'from-gray-500 to-gray-600',
      count: 0,
      description: ''
    };
  };

  const getTypeIcon = (type: string) => {
    const IconComponent = typeIcons[type as keyof typeof typeIcons] || FileText;
    return <IconComponent className="w-4 h-4" />;
  };

  const handleBookmark = (itemId: string) => {
    setKnowledgeItems(prev => prev.map(item =>
      item.id === itemId
        ? { ...item, isBookmarked: !item.isBookmarked }
        : item
    ));
  };

  const handleLike = (itemId: string) => {
    setKnowledgeItems(prev => prev.map(item =>
      item.id === itemId
        ? {
            ...item,
            isLiked: !item.isLiked,
            likes: item.isLiked ? item.likes - 1 : item.likes + 1
          }
        : item
    ));
  };

  if (error) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center p-6">
        <GlassCard className="p-8 text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-red-500 to-rose-500 flex items-center justify-center">
            <BookOpen className="w-8 h-8 text-white" />
          </div>
          <h3 className="text-xl font-bold text-white mb-2">{isZh ? '加载失败' : 'Load Failed'}</h3>
          <p className="text-gray-400 mb-6">{(error as Error)?.message || (isZh ? '未知错误' : 'Unknown error')}</p>
          <Button
            onClick={() => window.location.reload()}
            className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white"
          >
            {isZh ? '重试' : 'Retry'}
          </Button>
        </GlassCard>
      </div>
    );
  }

  const displayItems = data || knowledgeItems;

  return (
    <div className="min-h-screen bg-slate-950 p-0">
      <div className="w-full p-6 space-y-6">
        {/* Header */}
        <FadeIn>
          <GlassCard className="p-6">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                  <Brain className="w-6 h-6 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {isZh ? '社区知识库' : 'Community Knowledge'}
                  </h1>
                  <p className="text-sm text-gray-500 mt-1">
                    {isZh ? '分享技术文档、最佳实践和解决方案' : 'Share technical docs, best practices and solutions'}
                  </p>
                </div>
              </div>
              <Button
                onClick={() => {}}
                className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
              >
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '上传文档' : 'Upload Document'}
              </Button>
            </div>
          </GlassCard>
        </FadeIn>

        <div className="flex gap-6">
          {/* Sidebar */}
          <div className="w-72 flex-shrink-0 space-y-4">
            {/* Search */}
            <FadeIn delay={0.1}>
              <GlassCard className="p-4">
                <h3 className="text-sm font-semibold text-white mb-3 flex items-center gap-2">
                  <Search className="w-4 h-4" />
                  {isZh ? '搜索' : 'Search'}
                </h3>
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                  <Input
                    placeholder={isZh ? '搜索文档...' : 'Search documents...'}
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="w-full pl-10 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-blue-500/50"
                  />
                </div>
              </GlassCard>
            </FadeIn>

            {/* Categories */}
            <FadeIn delay={0.15}>
              <GlassCard className="p-4">
                <h3 className="text-sm font-semibold text-white mb-3 flex items-center gap-2">
                  <Filter className="w-4 h-4" />
                  {isZh ? '分类' : 'Categories'}
                </h3>
                <div className="space-y-2">
                  <button
                    onClick={() => setSelectedCategory('all')}
                    className={`w-full text-left px-3 py-2 rounded-xl text-sm transition-all ${
                      selectedCategory === 'all'
                        ? 'bg-blue-500/20 text-blue-400 border border-blue-500/30'
                        : 'text-gray-400 hover:bg-white/5 hover:text-white'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span>{isZh ? '全部' : 'All'}</span>
                      <Badge variant="outline" className="text-xs bg-white/5 border-white/10 text-gray-400">
                        {displayItems.length}
                      </Badge>
                    </div>
                  </button>
                  {categories.map((category) => (
                    <button
                      key={category.id}
                      onClick={() => setSelectedCategory(category.id)}
                      className={`w-full text-left px-3 py-2 rounded-xl text-sm transition-all ${
                        selectedCategory === category.id
                          ? 'bg-blue-500/20 text-blue-400 border border-blue-500/30'
                          : 'text-gray-400 hover:bg-white/5 hover:text-white'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-2">
                          <span>{category.icon}</span>
                          <span className="truncate">{isZh ? category.name : category.nameEn}</span>
                        </div>
                        <Badge variant="outline" className="text-xs bg-white/5 border-white/10 text-gray-400">
                          {category.count}
                        </Badge>
                      </div>
                    </button>
                  ))}
                </div>
              </GlassCard>
            </FadeIn>

            {/* Type Filter */}
            <FadeIn delay={0.2}>
              <GlassCard className="p-4">
                <h3 className="text-sm font-semibold text-white mb-3">{isZh ? '类型' : 'Type'}</h3>
                <Select value={selectedType} onValueChange={setSelectedType}>
                  <SelectTrigger className="w-full rounded-xl border-white/10 bg-white/5 text-white">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-900 border-white/10">
                    <SelectItem value="all" className="text-white hover:bg-white/10">{isZh ? '全部' : 'All'}</SelectItem>
                    <SelectItem value="document" className="text-white hover:bg-white/10">{isZh ? '文档' : 'Document'}</SelectItem>
                    <SelectItem value="video" className="text-white hover:bg-white/10">{isZh ? '视频' : 'Video'}</SelectItem>
                    <SelectItem value="tutorial" className="text-white hover:bg-white/10">{isZh ? '教程' : 'Tutorial'}</SelectItem>
                    <SelectItem value="code" className="text-white hover:bg-white/10">{isZh ? '代码' : 'Code'}</SelectItem>
                    <SelectItem value="api" className="text-white hover:bg-white/10">{isZh ? 'API' : 'API'}</SelectItem>
                    <SelectItem value="dataset" className="text-white hover:bg-white/10">{isZh ? '数据集' : 'Dataset'}</SelectItem>
                  </SelectContent>
                </Select>
              </GlassCard>
            </FadeIn>

            {/* Difficulty Filter */}
            <FadeIn delay={0.25}>
              <GlassCard className="p-4">
                <h3 className="text-sm font-semibold text-white mb-3">{isZh ? '难度' : 'Difficulty'}</h3>
                <Select value={selectedDifficulty} onValueChange={setSelectedDifficulty}>
                  <SelectTrigger className="w-full rounded-xl border-white/10 bg-white/5 text-white">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-900 border-white/10">
                    <SelectItem value="all" className="text-white hover:bg-white/10">{isZh ? '全部' : 'All'}</SelectItem>
                    <SelectItem value="beginner" className="text-white hover:bg-white/10">{isZh ? '初级' : 'Beginner'}</SelectItem>
                    <SelectItem value="intermediate" className="text-white hover:bg-white/10">{isZh ? '中级' : 'Intermediate'}</SelectItem>
                    <SelectItem value="advanced" className="text-white hover:bg-white/10">{isZh ? '高级' : 'Advanced'}</SelectItem>
                    <SelectItem value="expert" className="text-white hover:bg-white/10">{isZh ? '专家' : 'Expert'}</SelectItem>
                  </SelectContent>
                </Select>
              </GlassCard>
            </FadeIn>

            {/* Sort */}
            <FadeIn delay={0.3}>
              <GlassCard className="p-4">
                <h3 className="text-sm font-semibold text-white mb-3">{isZh ? '排序' : 'Sort By'}</h3>
                <div className="space-y-2">
                  {[
                    { value: 'latest', label: isZh ? '最新' : 'Latest' },
                    { value: 'popular', label: isZh ? '最热' : 'Popular' },
                    { value: 'views', label: isZh ? '浏览量' : 'Views' },
                    { value: 'downloads', label: isZh ? '下载量' : 'Downloads' }
                  ].map((option) => (
                    <button
                      key={option.value}
                      onClick={() => setSortBy(option.value)}
                      className={`w-full text-left px-3 py-2 rounded-xl text-sm transition-all flex items-center justify-between ${
                        sortBy === option.value
                          ? 'bg-purple-500/20 text-purple-400 border border-purple-500/30'
                          : 'text-gray-400 hover:bg-white/5 hover:text-white'
                      }`}
                    >
                      {option.label}
                      {sortBy === option.value && <ChevronDown className="w-4 h-4" />}
                    </button>
                  ))}
                </div>
              </GlassCard>
            </FadeIn>
          </div>

          {/* Main Content */}
          <div className="flex-1">
            {loading ? (
              <div className="flex items-center justify-center py-16">
                <div className="text-center">
                  <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center animate-pulse">
                    <BookOpen className="w-8 h-8 text-blue-400" />
                  </div>
                  <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
                </div>
              </div>
            ) : displayItems.length === 0 ? (
              <GlassCard className="p-12 text-center">
                <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                  <BookOpen className="w-10 h-10 text-blue-400" />
                </div>
                <h3 className="text-xl font-bold text-white mb-2">
                  {isZh ? '暂无文档' : 'No documents yet'}
                </h3>
                <p className="text-gray-400 mb-6">
                  {isZh ? '成为第一个分享知识的人' : 'Be the first to share knowledge'}
                </p>
                <Button
                  onClick={() => {}}
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white"
                >
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '上传文档' : 'Upload Document'}
                </Button>
              </GlassCard>
            ) : (
              <div className="space-y-4">
                {displayItems.map((item, index) => {
                  const categoryInfo = getCategoryInfo(item.category);
                  const Icon = getTypeIcon(item.type);
                  return (
                    <FadeIn key={item.id} delay={index * 0.05}>
                      <GlassCard className="p-6">
                        <div className="flex items-start justify-between mb-4">
                          <div className="flex items-center gap-3">
                            <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                              <span className="text-lg font-bold text-white">
                                {item.author.name.charAt(0)}
                              </span>
                            </div>
                            <div>
                              <div className="flex items-center gap-2">
                                <span className="font-medium text-white">{item.author.name}</span>
                                {item.author.isVerified && (
                                  <CheckCircle className="w-4 h-4 text-blue-400" />
                                )}
                                <Badge variant="outline" className="text-xs bg-white/5 border-white/10 text-gray-400">
                                  {isZh
                                    ? (item.author.role === 'expert' ? '专家' : item.author.role === 'admin' ? '管理员' : item.author.role === 'moderator' ? '版主' : '用户')
                                    : item.author.role}
                                </Badge>
                                <div className="flex items-center text-xs text-gray-500">
                                  <Award className="w-3 h-3 mr-1" />
                                  {item.author.reputation}
                                </div>
                              </div>
                              <p className="text-sm text-gray-500 flex items-center gap-2">
                                <Clock className="w-3 h-3" />
                                {formatTimeAgo(item.createdAt, isZh)}
                              </p>
                            </div>
                          </div>
                          <div className="flex items-center gap-2">
                            {item.isOfficial && (
                              <Badge className="bg-blue-500/10 text-blue-400 border-blue-500/20">
                                {isZh ? '官方' : 'Official'}
                              </Badge>
                            )}
                            {item.isFeatured && (
                              <Badge className="bg-amber-500/10 text-amber-400 border-amber-500/20">
                                <Sparkles className="w-3 h-3 mr-1" />
                                {isZh ? '精选' : 'Featured'}
                              </Badge>
                            )}
                            <Badge variant="outline" className={difficultyColors[item.difficulty]}>
                              {isZh ? difficultyTexts[item.difficulty] : difficultyTextsEn[item.difficulty]}
                            </Badge>
                          </div>
                        </div>

                        <div className="flex items-start gap-4">
                          <div className="flex-shrink-0">
                            <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500/10 to-purple-500/10 border border-white/10 flex items-center justify-center">
                              {Icon}
                            </div>
                          </div>
                          <div className="flex-1 min-w-0">
                            <h3 className="text-xl font-semibold text-white mb-2 hover:text-blue-400 cursor-pointer transition-colors">
                              {item.title}
                            </h3>
                            <p className="text-gray-400 mb-4 line-clamp-2">{item.description}</p>

                            <div className="flex items-center gap-4 mb-4">
                              <Badge className={`bg-gradient-to-r ${categoryInfo.gradient} text-white border-0`}>
                                {isZh ? categoryInfo.name : categoryInfo.nameEn}
                              </Badge>
                              <div className="flex items-center text-sm text-gray-500">
                                {Icon}
                                <span className="ml-1 capitalize">{item.type}</span>
                              </div>
                              {item.fileSize && (
                                <div className="text-sm text-gray-500">
                                  {formatFileSize(item.fileSize)}
                                </div>
                              )}
                              {item.duration && (
                                <div className="text-sm text-gray-500">
                                  {formatDuration(item.duration, isZh)}
                                </div>
                              )}
                              <div className="text-sm text-gray-500">
                                {item.language}
                              </div>
                            </div>

                            <div className="flex items-center justify-between pt-4 border-t border-white/10">
                              <div className="flex items-center gap-4 text-sm text-gray-500">
                                <div className="flex items-center">
                                  <Eye className="w-4 h-4 mr-1" />
                                  {item.views}
                                </div>
                                <div className="flex items-center">
                                  <Star className="w-4 h-4 mr-1" />
                                  {item.likes}
                                </div>
                                <div className="flex items-center">
                                  <Download className="w-4 h-4 mr-1" />
                                  {item.downloads}
                                </div>
                              </div>
                              <div className="flex items-center gap-1">
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => handleBookmark(item.id)}
                                  className={item.isBookmarked ? 'text-blue-400' : 'text-gray-500 hover:text-white'}
                                >
                                  <Bookmark className={`w-4 h-4 ${item.isBookmarked ? 'fill-current' : ''}`} />
                                </Button>
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => handleLike(item.id)}
                                  className={item.isLiked ? 'text-amber-400' : 'text-gray-500 hover:text-white'}
                                >
                                  <Star className={`w-4 h-4 ${item.isLiked ? 'fill-current' : ''}`} />
                                </Button>
                                <Button variant="ghost" size="sm" className="text-gray-500 hover:text-white">
                                  <Share2 className="w-4 h-4" />
                                </Button>
                                <Button variant="ghost" size="sm" className="text-gray-500 hover:text-white">
                                  <Download className="w-4 h-4" />
                                </Button>
                              </div>
                            </div>

                            {item.tags.length > 0 && (
                              <div className="mt-4 flex flex-wrap gap-2">
                                {item.tags.map((tag) => (
                                  <Badge key={tag} variant="outline" className="text-xs bg-white/5 border-white/10 text-gray-400">
                                    <Tag className="w-3 h-3 mr-1" />
                                    {tag}
                                  </Badge>
                                ))}
                              </div>
                            )}
                          </div>
                        </div>
                      </GlassCard>
                    </FadeIn>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
