import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/hooks/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState, useEffect } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  MessageSquare,
  Search,
  Plus,
  Star,
  Eye,
  Reply,
  Share2,
  Bookmark,
  Pin,
  Lock,
  CheckCircle,
  Heart,
  TrendingUp,
  Users,
  Flame,
  ChevronRight,
  Sparkles,
  Globe,
  ThumbsUp
} from 'lucide-react';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';
import { CreatePostModal } from './components/CreatePostModal';
import { PostDetailModal } from './components/PostDetailModal';
import { QAPage } from './pages/QAPage';
import { EventsPage } from './pages/EventsPage';
import { KnowledgePage } from './pages/KnowledgePage';
import type { Post, Category, CommunityStats } from './api/communityApi';

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true, onClick }: { children: React.ReactNode; className?: string; hover?: boolean; onClick?: () => void }) => (
  <div onClick={onClick} className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    {/* 发光边框 */}
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 状态徽章
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

// 模拟分类数据
const MOCK_CATEGORIES: Category[] = [
  { id: 'general', name: '综合讨论', nameEn: 'General', icon: '💬', color: 'from-blue-500 to-cyan-500', postCount: 156 },
  { id: 'ai', name: '人工智能', nameEn: 'AI', icon: '🤖', color: 'from-purple-500 to-pink-500', postCount: 89 },
  { id: 'blockchain', name: '区块链', nameEn: 'Blockchain', icon: '⛓️', color: 'from-orange-500 to-amber-500', postCount: 67 },
  { id: 'development', name: '开发技术', nameEn: 'Development', icon: '💻', color: 'from-emerald-500 to-teal-500', postCount: 134 },
  { id: 'showcase', name: '项目展示', nameEn: 'Showcase', icon: '🚀', color: 'from-red-500 to-rose-500', postCount: 45 },
  { id: 'help', name: '求助问答', nameEn: 'Help', icon: '❓', color: 'from-indigo-500 to-violet-500', postCount: 78 },
];

// 模拟帖子数据
const MOCK_POSTS: Post[] = [
  {
    id: 'post_1',
    title: '如何优化R2R检索性能？分享我的经验',
    content: '在使用R2R进行知识库检索时，发现响应速度较慢。经过一段时间的优化，我总结了几点经验：首先，合理设置分块大小很重要；其次，使用合适的嵌入模型可以显著提升准确性；最后，缓存策略的优化也很关键...',
    author: {
      id: 'user_1',
      name: '张开发者',
      role: 'user',
      isVerified: true
    },
    category: 'ai',
    tags: ['R2R', 'RAG', '性能优化'],
    createdAt: '2026-03-22T08:30:00Z',
    updatedAt: '2026-03-22T10:15:00Z',
    views: 328,
    replies: 24,
    likes: 56,
    isPinned: true,
    isLocked: false,
    isFeatured: true,
    lastReplyAt: '2026-03-22T14:20:00Z',
    lastReplyBy: '李工程师'
  },
  {
    id: 'post_2',
    title: 'Aptos智能合约开发最佳实践',
    content: '最近在学习Aptos的Move语言，整理了一些开发经验分享给大家。包括资源模型、访问控制、事件日志等方面的最佳实践...',
    author: {
      id: 'user_2',
      name: '链上开发者',
      role: 'moderator',
      isVerified: true
    },
    category: 'blockchain',
    tags: ['Aptos', 'Move', '智能合约'],
    createdAt: '2026-03-21T16:45:00Z',
    updatedAt: '2026-03-21T16:45:00Z',
    views: 215,
    replies: 18,
    likes: 42,
    isPinned: false,
    isLocked: false,
    isFeatured: true,
    lastReplyAt: '2026-03-22T09:10:00Z',
    lastReplyBy: '小王'
  },
  {
    id: 'post_3',
    title: 'React 19 + Vite 7 项目搭建指南',
    content: '分享一个基于React 19和Vite 7的现代前端项目模板，包含完整的TypeScript配置、Tailwind CSS、路由和状态管理...',
    author: {
      id: 'user_3',
      name: '前端达人',
      role: 'user',
      isVerified: false
    },
    category: 'development',
    tags: ['React', 'Vite', 'TypeScript'],
    createdAt: '2026-03-21T10:20:00Z',
    updatedAt: '2026-03-21T10:20:00Z',
    views: 189,
    replies: 12,
    likes: 35,
    isPinned: false,
    isLocked: false,
    isFeatured: false,
    lastReplyAt: '2026-03-21T18:30:00Z',
    lastReplyBy: '前端新手'
  },
  {
    id: 'post_4',
    title: '我们的AI项目上线了！欢迎大家体验',
    content: '经过三个月的开发，我们的AI智能助手项目终于上线了。项目基于最新的LLM技术，支持多轮对话和知识库检索...',
    author: {
      id: 'user_4',
      name: '创业团队',
      role: 'admin',
      isVerified: true
    },
    category: 'showcase',
    projectId: 'proj_1',
    tags: ['AI助手', '产品发布', 'LLM'],
    createdAt: '2026-03-20T14:00:00Z',
    updatedAt: '2026-03-20T14:00:00Z',
    views: 567,
    replies: 45,
    likes: 128,
    isPinned: true,
    isLocked: false,
    isFeatured: true,
    lastReplyAt: '2026-03-22T11:00:00Z',
    lastReplyBy: '产品爱好者'
  },
  {
    id: 'post_5',
    title: '求助：部署时遇到CORS问题怎么解决？',
    content: '在将前端应用部署到生产环境后，调用API时出现CORS错误。已经检查了后端配置，但还是无法解决...',
    author: {
      id: 'user_5',
      name: '新手程序员',
      role: 'user',
      isVerified: false
    },
    category: 'help',
    tags: ['部署', 'CORS', '求助'],
    createdAt: '2026-03-22T06:15:00Z',
    updatedAt: '2026-03-22T06:15:00Z',
    views: 78,
    replies: 6,
    likes: 3,
    isPinned: false,
    isLocked: false,
    isFeatured: false,
    lastReplyAt: '2026-03-22T12:30:00Z',
    lastReplyBy: '后端专家'
  },
  {
    id: 'post_6',
    title: '社区活动：本周五线上技术分享会',
    content: '本周五晚上8点，我们将举办一场关于AI Agent的技术分享会。主讲人是业内资深专家，欢迎大家报名参加...',
    author: {
      id: 'user_6',
      name: '社区运营',
      role: 'admin',
      isVerified: true
    },
    category: 'general',
    tags: ['活动', '技术分享', 'AI Agent'],
    createdAt: '2026-03-19T09:00:00Z',
    updatedAt: '2026-03-19T09:00:00Z',
    views: 423,
    replies: 32,
    likes: 89,
    isPinned: true,
    isLocked: true,
    isFeatured: true,
    lastReplyAt: '2026-03-21T20:00:00Z',
    lastReplyBy: '活动助手'
  }
];

// 模拟统计数据
const MOCK_STATS: CommunityStats = {
  totalUsers: 1247,
  totalPosts: 569,
  totalReplies: 3421,
  onlineUsers: 89,
  postsToday: 24,
  activeProjects: 15
};

export function CommunityPage() {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();

  const [activeTab, setActiveTab] = useState('discussions');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [sortBy, setSortBy] = useState('latest');
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showPostDetail, setShowPostDetail] = useState(false);
  const [selectedPost, setSelectedPost] = useState<Post | null>(null);

  // 使用模拟数据
  const [posts, setPosts] = useState<Post[]>(MOCK_POSTS);
  const [categories] = useState<Category[]>(MOCK_CATEGORIES);
  const [stats] = useState<CommunityStats>(MOCK_STATS);
  const [loading, setLoading] = useState(false);

  // 处理搜索
  const handleSearch = (query: string) => {
    setSearchQuery(query);
    if (query.trim()) {
      const filtered = MOCK_POSTS.filter(post =>
        post.title.toLowerCase().includes(query.toLowerCase()) ||
        post.content.toLowerCase().includes(query.toLowerCase()) ||
        post.tags.some(tag => tag.toLowerCase().includes(query.toLowerCase()))
      );
      setPosts(filtered);
    } else {
      setPosts(MOCK_POSTS);
    }
  };

  // 处理分类筛选
  const handleCategoryChange = (category: string) => {
    setSelectedCategory(category);
    if (category === 'all') {
      setPosts(MOCK_POSTS);
    } else {
      const filtered = MOCK_POSTS.filter(post => post.category === category);
      setPosts(filtered);
    }
  };

  // 处理排序
  const handleSortChange = (newSortBy: string) => {
    setSortBy(newSortBy);
    let sorted = [...posts];
    switch (newSortBy) {
      case 'latest':
        sorted.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
        break;
      case 'popular':
        sorted.sort((a, b) => b.likes - a.likes);
        break;
      case 'replies':
        sorted.sort((a, b) => b.replies - a.replies);
        break;
      case 'views':
        sorted.sort((a, b) => b.views - a.views);
        break;
    }
    setPosts(sorted);
  };

  // 处理创建帖子
  const handleCreatePost = async (postData: {
    title: string;
    content: string;
    category: string;
    tags: string[];
  }) => {
    setLoading(true);
    // 模拟创建帖子
    await new Promise(resolve => setTimeout(resolve, 1000));

    const newPost: Post = {
      id: `post_${Date.now()}`,
      ...postData,
      author: {
        id: 'current_user',
        name: '当前用户',
        role: 'user',
        isVerified: false
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      views: 0,
      replies: 0,
      likes: 0,
      isPinned: false,
      isLocked: false,
      isFeatured: false,
      lastReplyAt: new Date().toISOString(),
      lastReplyBy: '当前用户'
    };

    setPosts([newPost, ...posts]);
    setShowCreateModal(false);
    toast({
      title: isZh ? '发布成功' : 'Post created',
      description: isZh ? '你的话题已发布' : 'Your topic has been published',
    });
    setLoading(false);
  };

  // 处理帖子点击
  const handlePostClick = (post: Post) => {
    setSelectedPost(post);
    setShowPostDetail(true);
  };

  // 处理点赞
  const handleLike = async (postId: string) => {
    setPosts(posts.map(post =>
      post.id === postId ? { ...post, likes: post.likes + 1 } : post
    ));
  };

  // 处理收藏
  const handleBookmark = async (postId: string) => {
    toast({
      title: isZh ? '收藏成功' : 'Bookmarked',
      description: isZh ? '帖子已添加到收藏' : 'Post added to bookmarks',
    });
  };

  // 处理回复
  const handleReply = (postId: string, content: string) => {
    console.log('Reply to post:', postId, content);
    setPosts(posts.map(post =>
      post.id === postId
        ? { ...post, replies: post.replies + 1, lastReplyAt: new Date().toISOString(), lastReplyBy: '当前用户' }
        : post
    ));
  };

  // 处理进入项目论坛
  const handleEnterProjectForum = (projectId: string) => {
    navigation.push(`/console/community/project/${projectId}`);
  };

  // 处理创建项目论坛
  const handleCreateProjectForum = () => {
    navigation.replace('/console/projects');
  };

  // 帖子已经通过API过滤和排序，直接使用
  const displayPosts = posts;

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInHours = Math.floor((now.getTime() - date.getTime()) / (1000 * 60 * 60));

    if (diffInHours < 1) return isZh ? '刚刚' : 'Just now';
    if (diffInHours < 24) return isZh ? `${diffInHours}小时前` : `${diffInHours}h ago`;
    const diffInDays = Math.floor(diffInHours / 24);
    return isZh ? `${diffInDays}天前` : `${diffInDays}d ago`;
  };

  const getCategoryInfo = (categoryId: string): Category => {
    return categories.find(cat => cat.id === categoryId) || categories[0];
  };

  // KPI 数据
  const kpis = [
    {
      icon: <Users className="h-6 w-6 text-white" />,
      zh: '活跃用户',
      en: 'Active Users',
      value: String(stats?.onlineUsers || 0),
      delta: '+12%',
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      icon: <MessageSquare className="h-6 w-6 text-white" />,
      zh: '讨论话题',
      en: 'Topics',
      value: String(stats?.totalPosts || 0),
      delta: '+8%',
      accent: 'from-purple-500 to-fuchsia-500'
    },
    {
      icon: <Reply className="h-6 w-6 text-white" />,
      zh: '总回复数',
      en: 'Replies',
      value: String(stats?.totalReplies || 0),
      delta: '+15%',
      accent: 'from-emerald-500 to-teal-500'
    },
    {
      icon: <Globe className="h-6 w-6 text-white" />,
      zh: '今日新帖',
      en: 'Today New',
      value: String(stats?.postsToday || 24),
      delta: '+5%',
      accent: 'from-amber-500 to-orange-500'
    },
  ];

  // KPI 卡片组件
  const KpiCard = ({ kpi, index }: { kpi: any; index: number }) => (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.5, delay: index * 0.1 }}
    >
      <GlassCard className="p-5">
        {/* 渐变背景 */}
        <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${kpi.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />

        <div className="flex items-start justify-between">
          <div>
            <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-3`}>
              {kpi.icon}
            </div>
            <p className="text-gray-400 text-xs mb-1">{isZh ? kpi.zh : kpi.en}</p>
            <div className="flex items-baseline gap-2">
              <span className="text-2xl font-bold text-white">{kpi.value}</span>
              {kpi.delta && (
                <span className="text-xs text-emerald-400 flex items-center">
                  <TrendingUp className="w-3 h-3 mr-0.5" />
                  {kpi.delta}
                </span>
              )}
            </div>
          </div>

          {/* 迷你图表 */}
          <div className="flex items-end gap-0.5 h-10 w-16">
            {[40, 65, 45, 80, 55, 90, 70].map((h, i) => (
              <motion.div
                key={i}
                initial={{ height: 0 }}
                animate={{ height: `${h}%` }}
                transition={{ duration: 0.5, delay: 0.3 + i * 0.05 }}
                className={`flex-1 rounded-t bg-gradient-to-t ${kpi.accent} opacity-60 group-hover:opacity-100 transition-opacity`}
              />
            ))}
          </div>
        </div>
      </GlassCard>
    </motion.div>
  );

  return (
    <div className="min-h-screen bg-slate-950 w-full">
      {/* Header */}
      <FadeIn>
        <div className="relative overflow-hidden bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 border-b border-white/10">
          {/* 背景装饰 */}
          <div className="absolute inset-0">
            <div className="absolute top-0 left-1/4 w-96 h-96 bg-blue-500/10 rounded-full blur-3xl"></div>
            <div className="absolute bottom-0 right-1/4 w-80 h-80 bg-purple-500/10 rounded-full blur-3xl"></div>
          </div>

          <div className="relative z-10 px-6 py-8 w-full">
            <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
              <div className="flex items-center gap-4">
                <div className="p-3 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <MessageSquare className="w-8 h-8 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {isZh ? '社区论坛' : 'Community Forum'}
                  </h1>
                  <p className="text-sm text-gray-400 mt-1">
                    {isZh ? '与全球AI和区块链开发者交流经验，分享知识，共同成长' : 'Connect with global AI and blockchain developers, share knowledge, and grow together'}
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-3">
                <Button
                  variant="outline"
                  onClick={() => navigation.push('/console/projects')}
                  className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                >
                  <Globe className="w-4 h-4 mr-2" />
                  {isZh ? '浏览项目' : 'Browse Projects'}
                </Button>
                <Button
                  onClick={() => setShowCreateModal(true)}
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
                >
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '发布话题' : 'New Post'}
                </Button>
              </div>
            </div>

            {/* KPI Cards */}
            <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mt-8">
              {kpis.map((kpi, idx) => (
                <KpiCard key={idx} kpi={kpi} index={idx} />
              ))}
            </div>
          </div>
        </div>
      </FadeIn>

      <div className="flex h-full w-full">
        {/* Sidebar */}
        <div className="w-72 bg-slate-900/50 border-r border-white/10 p-5 flex-shrink-0">
          {/* Search */}
          <FadeIn delay={0.1}>
            <GlassCard className="mb-5" hover={false}>
              <div className="p-4">
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                  <Input
                    placeholder={isZh ? '搜索话题、标签...' : 'Search topics, tags...'}
                    value={searchQuery}
                    onChange={(e) => handleSearch(e.target.value)}
                    className="pl-10 h-10 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:bg-white/10 focus:border-white/20"
                  />
                </div>
              </div>
            </GlassCard>
          </FadeIn>

          {/* Categories */}
          <FadeIn delay={0.2}>
            <GlassCard className="mb-5" hover={false}>
              <div className="p-4">
                <h3 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
                  <div className="w-2 h-2 bg-blue-500 rounded-full"></div>
                  {isZh ? '话题分类' : 'Categories'}
                </h3>
                <div className="space-y-1">
                  <button
                    onClick={() => handleCategoryChange('all')}
                    className={`w-full text-left px-3 py-2.5 rounded-xl text-sm font-medium transition-all duration-200 ${
                      selectedCategory === 'all'
                        ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-blue-400 border border-blue-500/30'
                        : 'text-gray-400 hover:bg-white/5 hover:text-white'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className={`w-2 h-2 rounded-full ${selectedCategory === 'all' ? 'bg-blue-500' : 'bg-gray-600'}`}></div>
                        <span>{isZh ? '全部话题' : 'All Topics'}</span>
                      </div>
                      <Badge variant="secondary" className="text-xs bg-white/10 text-gray-400 border-0">{posts.length}</Badge>
                    </div>
                  </button>
                  {categories.map((category) => (
                    <button
                      key={category.id}
                      onClick={() => handleCategoryChange(category.id)}
                      className={`w-full text-left px-3 py-2.5 rounded-xl text-sm font-medium transition-all duration-200 ${
                        selectedCategory === category.id
                          ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-blue-400 border border-blue-500/30'
                          : 'text-gray-400 hover:bg-white/5 hover:text-white'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-3">
                          <span className="text-base">{category.icon}</span>
                          <span className="truncate">{isZh ? category.name : category.nameEn}</span>
                        </div>
                        <Badge variant="secondary" className="text-xs bg-white/10 text-gray-400 border-0">{category.postCount}</Badge>
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            </GlassCard>
          </FadeIn>

          {/* Sort Options */}
          <FadeIn delay={0.3}>
            <GlassCard hover={false}>
              <div className="p-4">
                <h3 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
                  <div className="w-2 h-2 bg-purple-500 rounded-full"></div>
                  {isZh ? '排序方式' : 'Sort By'}
                </h3>
                <div className="space-y-1">
                  {[
                    { value: 'latest', label: isZh ? '最新发布' : 'Latest', icon: '' },
                    { value: 'popular', label: isZh ? '最热门' : 'Popular', icon: '🔥' },
                    { value: 'replies', label: isZh ? '最多回复' : 'Most Replies', icon: '💬' },
                    { value: 'views', label: isZh ? '最多浏览' : 'Most Views', icon: '👁️' }
                  ].map((option) => (
                    <button
                      key={option.value}
                      onClick={() => handleSortChange(option.value)}
                      className={`w-full text-left px-3 py-2.5 rounded-xl text-sm font-medium transition-all duration-200 ${
                        sortBy === option.value
                          ? 'bg-gradient-to-r from-purple-500/20 to-pink-500/20 text-purple-400 border border-purple-500/30'
                          : 'text-gray-400 hover:bg-white/5 hover:text-white'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <span>{option.icon}</span>
                        <span>{option.label}</span>
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            </GlassCard>
          </FadeIn>
        </div>

        {/* Main Content */}
        <div className="flex-1 bg-slate-950/50 p-6 min-w-0">
          <div className="flex items-center justify-between mb-6">
            <Tabs value={activeTab} onValueChange={setActiveTab}>
              <TabsList className="grid w-full grid-cols-5 bg-slate-900/50 border border-white/10 rounded-xl p-1">
                <TabsTrigger
                  value="discussions"
                  className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-600 data-[state=active]:text-white transition-all duration-200"
                >
                  <MessageSquare className="w-4 h-4" />
                  <span className="font-medium text-sm">{isZh ? '讨论' : 'Discussions'}</span>
                </TabsTrigger>
                <TabsTrigger
                  value="projects"
                  className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-green-500 data-[state=active]:to-emerald-600 data-[state=active]:text-white transition-all duration-200"
                >
                  <Star className="w-4 h-4" />
                  <span className="font-medium text-sm">{isZh ? '项目专区' : 'Projects'}</span>
                </TabsTrigger>
                <TabsTrigger
                  value="questions"
                  className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-orange-500 data-[state=active]:to-red-600 data-[state=active]:text-white transition-all duration-200"
                >
                  <Reply className="w-4 h-4" />
                  <span className="font-medium text-sm">{isZh ? '问答' : 'Q&A'}</span>
                </TabsTrigger>
                <TabsTrigger
                  value="events"
                  className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-purple-500 data-[state=active]:to-pink-600 data-[state=active]:text-white transition-all duration-200"
                >
                  <Heart className="w-4 h-4" />
                  <span className="font-medium text-sm">{isZh ? '活动' : 'Events'}</span>
                </TabsTrigger>
                <TabsTrigger
                  value="knowledge"
                  className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-indigo-500 data-[state=active]:to-blue-600 data-[state=active]:text-white transition-all duration-200"
                >
                  <Bookmark className="w-4 h-4" />
                  <span className="font-medium text-sm">{isZh ? '知识库' : 'Knowledge'}</span>
                </TabsTrigger>
              </TabsList>
            </Tabs>

            {/* 发布话题按钮 */}
            <Button
              className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 ml-4 px-6 py-2 rounded-xl font-medium shadow-lg shadow-purple-500/25 transition-all duration-200 hover:scale-105 flex-shrink-0"
              onClick={() => setShowCreateModal(true)}
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '发布话题' : 'New Post'}
            </Button>
          </div>

          <Tabs value={activeTab} onValueChange={setActiveTab}>
            <TabsContent value="discussions" className="mt-0">
              <div className="space-y-4">
                {loading ? (
                  <div className="text-center py-12">
                    <div className="w-12 h-12 border-4 border-blue-500/20 border-t-blue-500 rounded-full animate-spin mx-auto mb-4"></div>
                    <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
                  </div>
                ) : displayPosts.length === 0 ? (
                  <GlassCard className="py-16" hover={false}>
                    <div className="text-center">
                      <div className="w-20 h-20 bg-gradient-to-br from-blue-500/20 to-purple-500/20 rounded-full flex items-center justify-center mx-auto mb-4">
                        <MessageSquare className="w-10 h-10 text-blue-400" />
                      </div>
                      <h3 className="text-xl font-bold text-white mb-2">
                        {isZh ? '暂无话题' : 'No topics yet'}
                      </h3>
                      <p className="text-gray-400 mb-6">
                        {isZh ? '成为第一个发布话题的人' : 'Be the first to start a discussion'}
                      </p>
                      <Button
                        onClick={() => setShowCreateModal(true)}
                        className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 px-6 py-2 rounded-xl font-medium shadow-lg transition-all duration-200 hover:scale-105"
                      >
                        <Plus className="w-4 h-4 mr-2" />
                        {isZh ? '发布话题' : 'Create Topic'}
                      </Button>
                    </div>
                  </GlassCard>
                ) : (
                  displayPosts.map((post, index) => {
                    const categoryInfo = getCategoryInfo(post.category);
                    return (
                      <motion.div
                        key={post.id}
                        initial={{ opacity: 0, y: 20 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.3, delay: index * 0.05 }}
                      >
                        <GlassCard
                          className="cursor-pointer"
                          onClick={() => handlePostClick(post)}
                        >
                          <div className="p-5">
                            <div className="flex items-start justify-between mb-4">
                              <div className="flex items-center gap-3">
                                <div className="relative">
                                  <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white font-bold shadow-lg">
                                    {post.author.name.charAt(0)}
                                  </div>
                                  {post.author.isVerified && (
                                    <div className="absolute -bottom-1 -right-1 w-4 h-4 bg-emerald-500 border-2 border-slate-900 rounded-full flex items-center justify-center">
                                      <CheckCircle className="w-2.5 h-2.5 text-white" />
                                    </div>
                                  )}
                                </div>
                                <div>
                                  <div className="flex items-center gap-2">
                                    <span className="font-semibold text-white text-sm">{post.author.name}</span>
                                    <Badge
                                      variant={post.author.role === 'admin' ? 'default' : 'secondary'}
                                      className={`text-xs border-0 ${
                                        post.author.role === 'admin'
                                          ? 'bg-red-500/20 text-red-400'
                                          : post.author.role === 'moderator'
                                            ? 'bg-blue-500/20 text-blue-400'
                                            : 'bg-white/10 text-gray-400'
                                      }`}
                                    >
                                      {post.author.role === 'admin' ? (isZh ? '管理员' : 'Admin') :
                                        post.author.role === 'moderator' ? (isZh ? '版主' : 'Moderator') :
                                          (isZh ? '用户' : 'User')}
                                    </Badge>
                                  </div>
                                  <p className="text-xs text-gray-500">{formatTimeAgo(post.createdAt)}</p>
                                </div>
                              </div>
                              <div className="flex items-center gap-2">
                                {post.isPinned && (
                                  <div className="flex items-center gap-1 px-2 py-1 bg-orange-500/20 text-orange-400 rounded-lg text-xs font-medium border border-orange-500/30">
                                    <Pin className="w-3 h-3" />
                                    {isZh ? '置顶' : 'Pinned'}
                                  </div>
                                )}
                                {post.isLocked && (
                                  <div className="flex items-center gap-1 px-2 py-1 bg-red-500/20 text-red-400 rounded-lg text-xs font-medium border border-red-500/30">
                                    <Lock className="w-3 h-3" />
                                    {isZh ? '锁定' : 'Locked'}
                                  </div>
                                )}
                                {post.isFeatured && (
                                  <div className="flex items-center gap-1 px-2 py-1 bg-yellow-500/20 text-yellow-400 rounded-lg text-xs font-medium border border-yellow-500/30">
                                    <Star className="w-3 h-3" />
                                    {isZh ? '精选' : 'Featured'}
                                  </div>
                                )}
                              </div>
                            </div>

                            <h3 className="text-lg font-bold text-white mb-2 group-hover:text-blue-400 transition-colors">
                              {post.title}
                            </h3>

                            <p className="text-gray-400 mb-4 line-clamp-2 text-sm leading-relaxed">{post.content}</p>

                            <div className="flex items-center justify-between">
                              <div className="flex items-center gap-4">
                                <Badge className={`bg-gradient-to-r ${categoryInfo?.color || 'from-blue-500 to-purple-500'} text-white text-xs font-medium px-2.5 py-1 rounded-lg border-0`}>
                                  {isZh ? categoryInfo?.name : categoryInfo?.nameEn}
                                </Badge>
                                <div className="flex items-center gap-4 text-xs text-gray-500">
                                  <div className="flex items-center gap-1.5">
                                    <Eye className="w-3.5 h-3.5 text-blue-400" />
                                    <span>{post.views}</span>
                                  </div>
                                  <div className="flex items-center gap-1.5">
                                    <Reply className="w-3.5 h-3.5 text-emerald-400" />
                                    <span>{post.replies}</span>
                                  </div>
                                  <div className="flex items-center gap-1.5">
                                    <Heart className="w-3.5 h-3.5 text-pink-400" />
                                    <span>{post.likes}</span>
                                  </div>
                                </div>
                              </div>
                              <div className="flex items-center gap-1">
                                {post.tags.slice(0, 3).map((tag: string) => (
                                  <Badge key={tag} variant="outline" className="text-xs font-medium bg-blue-500/10 text-blue-400 border-blue-500/30">
                                    #{tag}
                                  </Badge>
                                ))}
                                {post.tags.length > 3 && (
                                  <Badge variant="outline" className="text-xs font-medium bg-white/5 text-gray-400 border-white/10">
                                    +{post.tags.length - 3}
                                  </Badge>
                                )}
                              </div>
                            </div>

                            <div className="pt-3 mt-4 border-t border-white/10">
                              <div className="flex items-center justify-between text-xs text-gray-500">
                                <div className="flex items-center gap-2">
                                  <span>{isZh ? '最后回复' : 'Last reply'}:</span>
                                  <span className="text-gray-300">{post.lastReplyBy}</span>
                                  <span>•</span>
                                  <span>{formatTimeAgo(post.lastReplyAt)}</span>
                                </div>
                                <div className="flex items-center gap-1">
                                  <Button variant="ghost" size="sm" className="h-8 w-8 p-0 text-gray-400 hover:text-blue-400 hover:bg-blue-500/10 rounded-lg">
                                    <Bookmark className="w-4 h-4" />
                                  </Button>
                                  <Button variant="ghost" size="sm" className="h-8 w-8 p-0 text-gray-400 hover:text-emerald-400 hover:bg-emerald-500/10 rounded-lg">
                                    <Share2 className="w-4 h-4" />
                                  </Button>
                                </div>
                              </div>
                            </div>
                          </div>
                        </GlassCard>
                      </motion.div>
                    );
                  })
                )}
              </div>
            </TabsContent>

            <TabsContent value="projects" className="mt-0">
              <div className="space-y-6">
                {/* 项目讨论专区标题 */}
                <div className="flex items-center justify-between">
                  <div>
                    <h2 className="text-2xl font-bold text-white mb-1">
                      {isZh ? '项目讨论专区' : 'Project Discussion Forums'}
                    </h2>
                    <p className="text-sm text-gray-400">
                      {isZh ? '为每个AI项目创建独立的讨论空间' : 'Create dedicated discussion spaces for each AI project'}
                    </p>
                  </div>
                  <Button
                    className="bg-gradient-to-r from-emerald-500 to-teal-600 hover:from-emerald-600 hover:to-teal-700 px-5 py-2 rounded-xl font-medium shadow-lg shadow-emerald-500/25 transition-all duration-200 hover:scale-105"
                    onClick={handleCreateProjectForum}
                  >
                    <Plus className="w-4 h-4 mr-2" />
                    {isZh ? '创建项目论坛' : 'Create Project Forum'}
                  </Button>
                </div>

                {/* 项目论坛列表 */}
                <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                  {/* 项目论坛卡片 */}
                  {[
                    {
                      id: 'proj_demo_1',
                      name: 'AI智能助手',
                      desc: '基于R2R的智能问答系统',
                      icon: 'AI',
                      status: isZh ? '进行中' : 'Active',
                      statusColor: 'from-emerald-500 to-teal-500',
                      tags: ['R2R', 'OpenHands'],
                      topics: 12,
                      replies: 45,
                      views: 156,
                      latest: isZh ? '如何优化R2R检索性能？' : 'How to optimize R2R retrieval performance?',
                      time: '2小时前',
                      color: 'from-blue-500 to-purple-500'
                    },
                    {
                      id: 'proj_demo_2',
                      name: 'NFT生成平台',
                      desc: 'AI驱动的NFT创作工具',
                      icon: 'NFT',
                      status: isZh ? '测试中' : 'Testing',
                      statusColor: 'from-yellow-500 to-orange-500',
                      tags: ['AI', '区块链'],
                      topics: 8,
                      replies: 23,
                      views: 89,
                      latest: isZh ? 'NFT元数据标准化讨论' : 'NFT metadata standardization discussion',
                      time: '1天前',
                      color: 'from-purple-500 to-pink-500'
                    },
                    {
                      id: 'proj_demo_3',
                      name: 'DeFi协议',
                      desc: '智能合约自动化交易',
                      icon: 'DEFI',
                      status: isZh ? '开发中' : 'Developing',
                      statusColor: 'from-blue-500 to-cyan-500',
                      tags: ['DeFi', '智能合约'],
                      topics: 15,
                      replies: 67,
                      views: 234,
                      latest: isZh ? '流动性挖矿算法优化' : 'Liquidity mining algorithm optimization',
                      time: '3小时前',
                      color: 'from-orange-500 to-red-500'
                    }
                  ].map((project, index) => (
                    <motion.div
                      key={project.id}
                      initial={{ opacity: 0, y: 20 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ duration: 0.3, delay: index * 0.1 }}
                    >
                      <GlassCard
                        className="h-full cursor-pointer"
                        onClick={() => handleEnterProjectForum(project.id)}
                      >
                        <div className="p-5">
                          <div className="flex items-start justify-between mb-4">
                            <div className="flex items-center gap-3">
                              <div className="relative">
                                <div className={`w-12 h-12 bg-gradient-to-br ${project.color} rounded-xl flex items-center justify-center text-white font-bold text-sm shadow-lg`}>
                                  {project.icon}
                                </div>
                                <div className="absolute -top-1 -right-1 w-4 h-4 bg-emerald-500 border-2 border-slate-900 rounded-full flex items-center justify-center">
                                  <div className="w-1.5 h-1.5 bg-white rounded-full"></div>
                                </div>
                              </div>
                              <div>
                                <h3 className="text-base font-bold text-white mb-0.5">{project.name}</h3>
                                <p className="text-xs text-gray-400">{project.desc}</p>
                                <div className="flex items-center gap-1 mt-1.5">
                                  <Badge className={`bg-gradient-to-r ${project.statusColor} text-white text-xs px-2 py-0.5 rounded-md border-0`}>
                                    {project.status}
                                  </Badge>
                                  {project.tags.map((tag) => (
                                    <Badge key={tag} variant="outline" className="text-xs px-1.5 py-0.5 bg-white/5 text-gray-400 border-white/10">
                                      {tag}
                                    </Badge>
                                  ))}
                                </div>
                              </div>
                            </div>
                          </div>

                          <div className="grid grid-cols-3 gap-3 mb-4 p-3 bg-white/5 rounded-xl border border-white/10">
                            <div className="text-center">
                              <div className="text-lg font-bold text-blue-400">{project.topics}</div>
                              <div className="text-xs text-gray-500">{isZh ? '话题' : 'Topics'}</div>
                            </div>
                            <div className="text-center">
                              <div className="text-lg font-bold text-emerald-400">{project.replies}</div>
                              <div className="text-xs text-gray-500">{isZh ? '回复' : 'Replies'}</div>
                            </div>
                            <div className="text-center">
                              <div className="text-lg font-bold text-purple-400">{project.views}</div>
                              <div className="text-xs text-gray-500">{isZh ? '浏览' : 'Views'}</div>
                            </div>
                          </div>

                          <div className="flex items-center justify-between pt-3 border-t border-white/10">
                            <div className="text-xs text-gray-400">
                              <span className="text-gray-500">{isZh ? '最新:' : 'Latest:'}</span>
                              <span className="ml-1 text-gray-300 truncate max-w-[120px] inline-block align-bottom">{project.latest}</span>
                            </div>
                            <Button
                              variant="ghost"
                              size="sm"
                              className="text-blue-400 hover:text-blue-300 hover:bg-blue-500/10 px-3 py-1 rounded-lg text-xs font-medium transition-all duration-200"
                              onClick={(e) => {
                                e.stopPropagation();
                                handleEnterProjectForum(project.id);
                              }}
                            >
                              {isZh ? '进入' : 'Enter'} <ChevronRight className="w-3 h-3 ml-1" />
                            </Button>
                          </div>
                        </div>
                      </GlassCard>
                    </motion.div>
                  ))}

                  {/* 创建新项目论坛 */}
                  <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.3, delay: 0.3 }}
                  >
                    <GlassCard
                      className="h-full cursor-pointer border-dashed border-2 border-white/20 hover:border-emerald-500/50 hover:bg-emerald-500/5"
                      onClick={handleCreateProjectForum}
                    >
                      <div className="p-5 flex flex-col items-center justify-center h-full text-center">
                        <div className="w-14 h-14 bg-gradient-to-br from-emerald-500/20 to-teal-500/20 rounded-2xl flex items-center justify-center mb-4 group-hover:scale-110 transition-transform duration-300">
                          <Plus className="w-7 h-7 text-emerald-400" />
                        </div>
                        <h3 className="text-base font-bold text-white mb-2">
                          {isZh ? '创建项目论坛' : 'Create Project Forum'}
                        </h3>
                        <p className="text-xs text-gray-400 mb-4">
                          {isZh ? '为你的AI项目创建专属讨论空间' : 'Create a dedicated discussion space'}
                        </p>
                        <Button
                          className="bg-gradient-to-r from-emerald-500 to-teal-600 hover:from-emerald-600 hover:to-teal-700 px-5 py-2 rounded-xl text-xs font-medium shadow-lg transition-all duration-200"
                        >
                          <Plus className="w-3 h-3 mr-1" />
                          {isZh ? '立即创建' : 'Create Now'}
                        </Button>
                      </div>
                    </GlassCard>
                  </motion.div>
                </div>
              </div>
            </TabsContent>

            <TabsContent value="questions" className="mt-0">
              <QAPage />
            </TabsContent>

            <TabsContent value="events" className="mt-0">
              <EventsPage />
            </TabsContent>

            <TabsContent value="knowledge" className="mt-0">
              <KnowledgePage />
            </TabsContent>
          </Tabs>
        </div>
      </div>

      {/* Create Post Modal */}
      <CreatePostModal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        onSubmit={handleCreatePost}
        categories={categories}
        loading={loading}
      />

      {/* Post Detail Modal */}
      <PostDetailModal
        isOpen={showPostDetail}
        onClose={() => setShowPostDetail(false)}
        post={selectedPost}
        onLike={handleLike}
        onBookmark={handleBookmark}
        onReply={handleReply}
        loading={loading}
      />
    </div>
  );
}
