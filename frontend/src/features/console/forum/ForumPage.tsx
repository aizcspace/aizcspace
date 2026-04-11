/**
 * 论坛主页 - 帖子列表
 * 使用全宽布局和玻璃态设计
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { motion } from 'framer-motion';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useToast } from '@/hooks/use-toast';
import {
  MessageSquare,
  ThumbsUp,
  Eye,
  TrendingUp,
  Clock,
  Search,
  Plus,
  Award,
  Coins,
  Pin,
  Star,
  Flame,
  Users,
  Reply,
  Share2,
  Bookmark,
  ChevronRight
} from 'lucide-react';

const API_BASE = '/api/v1/forum';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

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

// 模拟数据
const MOCK_CATEGORIES = [
  { category_id: 'cat_1', name: '技术讨论', slug: 'tech', icon: '💻', description: '技术交流讨论' },
  { category_id: 'cat_2', name: '问题求助', slug: 'help', icon: '❓', description: '遇到问题求助' },
  { category_id: 'cat_3', name: '经验分享', slug: 'share', icon: '📢', description: '分享开发经验' },
  { category_id: 'cat_4', name: '资源推荐', slug: 'resources', icon: '📚', description: '推荐优质资源' },
  { category_id: 'cat_5', name: '闲聊杂谈', slug: 'chat', icon: '💬', description: '轻松闲聊' },
];

const MOCK_POSTS = [
  {
    post_id: 'post_1',
    title: '如何使用React 19的新特性提升应用性能？',
    content: 'React 19带来了许多激动人心的新特性，包括自动批处理、并发渲染优化等。本文将详细介绍如何利用这些特性...',
    username: '前端达人',
    created_at: '2026-03-22T08:30:00Z',
    view_count: 1256,
    like_count: 89,
    comment_count: 32,
    reward_aizc: 0,
    is_pinned: true,
    is_featured: true,
    category_name: '技术讨论',
    tags: ['React', '性能优化', '前端'],
    author_role: 'moderator'
  },
  {
    post_id: 'post_2',
    title: 'Aptos Move合约开发入门指南',
    content: 'Move语言是Aptos区块链的智能合约语言，具有独特的资源模型。本指南将带你从零开始学习Move...',
    username: '区块链开发者',
    created_at: '2026-03-21T15:20:00Z',
    view_count: 892,
    like_count: 156,
    comment_count: 45,
    reward_aizc: 5.5,
    is_pinned: false,
    is_featured: true,
    category_name: '技术讨论',
    tags: ['Aptos', 'Move', '区块链'],
    author_role: 'admin'
  },
  {
    post_id: 'post_3',
    title: '求助：部署时遇到CORS错误如何解决？',
    content: '在将前端应用部署到生产环境后，调用API时出现CORS跨域错误。后端已经配置了CORS，但还是不行...',
    username: '新手程序员',
    created_at: '2026-03-22T06:15:00Z',
    view_count: 156,
    like_count: 8,
    comment_count: 12,
    reward_aizc: 0,
    is_pinned: false,
    is_featured: false,
    category_name: '问题求助',
    tags: ['部署', 'CORS', '求助'],
    author_role: 'user'
  },
  {
    post_id: 'post_4',
    title: '分享一个超实用的Vite插件合集',
    content: '整理了平时开发中常用的Vite插件，包括代码压缩、图片优化、类型检查等，希望对大家有帮助...',
    username: '工具达人',
    created_at: '2026-03-20T12:00:00Z',
    view_count: 2341,
    like_count: 267,
    comment_count: 58,
    reward_aizc: 12.8,
    is_pinned: false,
    is_featured: true,
    category_name: '经验分享',
    tags: ['Vite', '插件', '工具'],
    author_role: 'moderator'
  },
  {
    post_id: 'post_5',
    title: '推荐几个高质量的开源项目',
    content: '最近发现了一些非常优秀的开源项目，涵盖前端、后端、AI等多个领域，值得学习和参考...',
    username: '开源爱好者',
    created_at: '2026-03-19T18:30:00Z',
    view_count: 3456,
    like_count: 412,
    comment_count: 89,
    reward_aizc: 25.0,
    is_pinned: true,
    is_featured: true,
    category_name: '资源推荐',
    tags: ['开源', '推荐', 'GitHub'],
    author_role: 'admin'
  },
  {
    post_id: 'post_6',
    title: '聊聊AI对程序员工作的影响',
    content: '随着ChatGPT、Copilot等AI工具的普及，程序员的工作方式正在发生巨大变化。大家怎么看？',
    username: '思考者',
    created_at: '2026-03-21T20:45:00Z',
    view_count: 5678,
    like_count: 523,
    comment_count: 234,
    reward_aizc: 0,
    is_pinned: false,
    is_featured: false,
    category_name: '闲聊杂谈',
    tags: ['AI', '讨论', '职业发展'],
    author_role: 'user'
  }
];

const MOCK_HOT_POSTS = [
  { post_id: 'post_4', title: '分享一个超实用的Vite插件合集', view_count: 2341, like_count: 267 },
  { post_id: 'post_5', title: '推荐几个高质量的开源项目', view_count: 3456, like_count: 412 },
  { post_id: 'post_6', title: '聊聊AI对程序员工作的影响', view_count: 5678, like_count: 523 },
  { post_id: 'post_2', title: 'Aptos Move合约开发入门指南', view_count: 892, like_count: 156 },
  { post_id: 'post_1', title: '如何使用React 19的新特性提升应用性能？', view_count: 1256, like_count: 89 },
];

const MOCK_LEADERBOARD = [
  { user_id: 'user_1', username: '开源爱好者', rank: 1, reputation_score: 12580, total_rewards_received_aizc: '250.5' },
  { user_id: 'user_2', username: '前端达人', rank: 2, reputation_score: 9860, total_rewards_received_aizc: '180.2' },
  { user_id: 'user_3', username: '思考者', rank: 3, reputation_score: 8240, total_rewards_received_aizc: '125.8' },
  { user_id: 'user_4', username: '区块链开发者', rank: 4, reputation_score: 6890, total_rewards_received_aizc: '98.5' },
  { user_id: 'user_5', username: '工具达人', rank: 5, reputation_score: 5670, total_rewards_received_aizc: '75.0' },
];

const MOCK_STATS = {
  total_posts: 1289,
  total_comments: 5634,
  total_likes: 28950,
  total_rewards_aizc: '1256.80'
};

export function ForumPage() {
  const { toast } = useToast();
  const [searchQuery, setSearchQuery] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [sortBy, setSortBy] = useState('created');

  // 使用模拟数据
  const [categories] = useState(MOCK_CATEGORIES);
  const [posts, setPosts] = useState(MOCK_POSTS);
  const [hotPosts] = useState(MOCK_HOT_POSTS);
  const [leaderboard] = useState(MOCK_LEADERBOARD);
  const [stats] = useState(MOCK_STATS);
  const [isLoading, setIsLoading] = useState(false);

  // 搜索和筛选逻辑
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

  const handleCategoryChange = (category: string) => {
    setSelectedCategory(category);
    if (category === 'all') {
      setPosts(MOCK_POSTS);
    } else {
      const filtered = MOCK_POSTS.filter(post =>
        categories.find(c => c.slug === category)?.name === post.category_name
      );
      setPosts(filtered);
    }
  };

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInHours = Math.floor((now.getTime() - date.getTime()) / (1000 * 60 * 60));

    if (diffInHours < 1) return '刚刚';
    if (diffInHours < 24) return `${diffInHours}小时前`;
    const diffInDays = Math.floor(diffInHours / 24);
    return `${diffInDays}天前`;
  };

  // KPI 卡片组件
  const KpiCard = ({ title, value, icon, accent }: { title: string; value: string; icon: React.ReactNode; accent: string }) => (
    <GlassCard className="p-5">
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-start justify-between">
        <div>
          <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg mb-3`}>
            {icon}
          </div>
          <p className="text-gray-400 text-xs mb-1">{title}</p>
          <div className="text-2xl font-bold text-white">{value}</div>
        </div>
      </div>
    </GlassCard>
  );

  if (error) {
    return (
      <div className="w-full px-4 py-8">
        <div className="text-center text-red-400">
          <p>{error}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="w-full min-h-screen bg-slate-950">
      {/* Header Section */}
      <FadeIn>
        <div className="relative overflow-hidden bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 border-b border-white/10">
          <div className="absolute inset-0">
            <div className="absolute top-0 left-1/4 w-96 h-96 bg-blue-500/10 rounded-full blur-3xl"></div>
            <div className="absolute bottom-0 right-1/4 w-80 h-80 bg-purple-500/10 rounded-full blur-3xl"></div>
          </div>

          <div className="relative z-10 px-6 py-8">
            <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
              <div className="flex items-center gap-4">
                <div className="p-3 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <MessageSquare className="w-8 h-8 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    社区论坛
                  </h1>
                  <p className="text-sm text-gray-400 mt-1">
                    与全球开发者交流经验，分享知识，共同成长
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-3">
                <Button
                  variant="outline"
                  className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                >
                  <Users className="w-4 h-4 mr-2" />
                  我的关注
                </Button>
                <Button
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
                >
                  <Plus className="w-4 h-4 mr-2" />
                  发布帖子
                </Button>
              </div>
            </div>

            {/* KPI Cards */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mt-8">
              <KpiCard
                title="总帖子"
                value={String(stats.total_posts)}
                icon={<MessageSquare className="h-6 w-6 text-white" />}
                accent="from-blue-500 to-cyan-500"
              />
              <KpiCard
                title="总评论"
                value={String(stats.total_comments)}
                icon={<Reply className="h-6 w-6 text-white" />}
                accent="from-purple-500 to-fuchsia-500"
              />
              <KpiCard
                title="总点赞"
                value={String(stats.total_likes)}
                icon={<ThumbsUp className="h-6 w-6 text-white" />}
                accent="from-emerald-500 to-teal-500"
              />
              <KpiCard
                title="总打赏"
                value={`${stats.total_rewards_aizc} AIZC`}
                icon={<Coins className="h-6 w-6 text-white" />}
                accent="from-amber-500 to-orange-500"
              />
            </div>
          </div>
        </div>
      </FadeIn>

      <div className="flex w-full">
        {/* Main Content Area */}
        <div className="flex-1 p-6 min-w-0">
          {/* Search and Filter Section */}
          <FadeIn delay={0.1}>
            <GlassCard className="mb-6" hover={false}>
              <div className="p-5">
                <div className="flex flex-col lg:flex-row gap-4">
                  {/* Search Input */}
                  <div className="relative flex-1">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                    <Input
                      placeholder="搜索帖子..."
                      value={searchQuery}
                      onChange={(e) => handleSearch(e.target.value)}
                      className="pl-10 h-11 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:bg-white/10 focus:border-white/20"
                    />
                  </div>

                  {/* Category Buttons */}
                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant={selectedCategory === 'all' ? 'default' : 'outline'}
                      size="sm"
                      onClick={() => handleCategoryChange('all')}
                      className={`rounded-lg ${selectedCategory === 'all' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'border-white/10 hover:bg-white/5'}`}
                    >
                      全部
                    </Button>
                    {categories.map((cat) => (
                      <Button
                        key={cat.category_id}
                        variant={selectedCategory === cat.slug ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => handleCategoryChange(cat.slug)}
                        className={`rounded-lg ${selectedCategory === cat.slug ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'border-white/10 hover:bg-white/5'}`}
                      >
                        <span className="mr-1">{cat.icon}</span>
                        {cat.name}
                      </Button>
                    ))}
                  </div>
                </div>

                {/* Sort Tabs */}
                <div className="mt-4">
                  <Tabs value={sortBy} onValueChange={setSortBy}>
                    <TabsList className="bg-slate-900/50 border border-white/10 rounded-xl p-1">
                      <TabsTrigger
                        value="created"
                        className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-600 data-[state=active]:text-white"
                      >
                        <Clock className="h-4 w-4" />
                        最新
                      </TabsTrigger>
                      <TabsTrigger
                        value="hot"
                        className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-orange-500 data-[state=active]:to-red-600 data-[state=active]:text-white"
                      >
                        <Flame className="h-4 w-4" />
                        热门
                      </TabsTrigger>
                      <TabsTrigger
                        value="popular"
                        className="flex items-center gap-2 px-4 py-2 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-emerald-500 data-[state=active]:to-teal-600 data-[state=active]:text-white"
                      >
                        <Eye className="h-4 w-4" />
                        浏览最多
                      </TabsTrigger>
                    </TabsList>
                  </Tabs>
                </div>
              </div>
            </GlassCard>
          </FadeIn>

          {/* Posts List */}
          <div className="space-y-4">
            {isLoading ? (
              <div className="text-center py-12">
                <div className="w-12 h-12 border-4 border-blue-500/20 border-t-blue-500 rounded-full animate-spin mx-auto mb-4"></div>
                <p className="text-gray-400">加载中...</p>
              </div>
            ) : posts.length === 0 ? (
              <GlassCard className="py-16" hover={false}>
                <div className="text-center">
                  <div className="w-20 h-20 bg-gradient-to-br from-blue-500/20 to-purple-500/20 rounded-full flex items-center justify-center mx-auto mb-4">
                    <MessageSquare className="w-10 h-10 text-blue-400" />
                  </div>
                  <h3 className="text-xl font-bold text-white mb-2">暂无帖子</h3>
                  <p className="text-gray-400 mb-6">成为第一个发布帖子的人</p>
                  <Button className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 px-6 py-2 rounded-xl font-medium">
                    <Plus className="w-4 h-4 mr-2" />
                    发布帖子
                  </Button>
                </div>
              </GlassCard>
            ) : (
              posts.map((post, index) => (
                <motion.div
                  key={post.post_id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                >
                  <GlassCard className="cursor-pointer">
                    <div className="p-5">
                      <div className="flex items-start justify-between mb-3">
                        <div className="flex items-center gap-3">
                          <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white font-bold shadow-lg">
                            {post.username.charAt(0)}
                          </div>
                          <div>
                            <div className="flex items-center gap-2">
                              <span className="font-semibold text-white text-sm">{post.username}</span>
                              {post.author_role === 'admin' && (
                                <Badge className="bg-red-500/20 text-red-400 text-xs border-0">管理员</Badge>
                              )}
                              {post.author_role === 'moderator' && (
                                <Badge className="bg-blue-500/20 text-blue-400 text-xs border-0">版主</Badge>
                              )}
                            </div>
                            <p className="text-xs text-gray-500">{formatTimeAgo(post.created_at)}</p>
                          </div>
                        </div>
                        <div className="flex items-center gap-2">
                          {post.is_pinned && (
                            <div className="flex items-center gap-1 px-2 py-1 bg-orange-500/20 text-orange-400 rounded-lg text-xs font-medium border border-orange-500/30">
                              <Pin className="w-3 h-3" />
                              置顶
                            </div>
                          )}
                          {post.is_featured && (
                            <div className="flex items-center gap-1 px-2 py-1 bg-yellow-500/20 text-yellow-400 rounded-lg text-xs font-medium border border-yellow-500/30">
                              <Star className="w-3 h-3" />
                              精华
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
                          <Badge variant="outline" className="text-xs font-medium bg-white/5 text-blue-400 border-blue-500/30">
                            {post.category_name}
                          </Badge>
                          <div className="flex items-center gap-4 text-xs text-gray-500">
                            <div className="flex items-center gap-1.5">
                              <Eye className="w-3.5 h-3.5 text-blue-400" />
                              <span>{post.view_count}</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                              <Reply className="w-3.5 h-3.5 text-emerald-400" />
                              <span>{post.comment_count}</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                              <ThumbsUp className="w-3.5 h-3.5 text-purple-400" />
                              <span>{post.like_count}</span>
                            </div>
                          </div>
                        </div>
                        <div className="flex items-center gap-1">
                          {post.tags.slice(0, 3).map((tag: string) => (
                            <Badge key={tag} variant="outline" className="text-xs font-medium bg-white/5 text-gray-400 border-white/10">
                              #{tag}
                            </Badge>
                          ))}
                        </div>
                      </div>

                      {post.reward_aizc > 0 && (
                        <div className="mt-3 pt-3 border-t border-white/10">
                          <div className="flex items-center gap-1 text-yellow-400 text-sm">
                            <Coins className="w-4 h-4" />
                            <span>{parseFloat(String(post.reward_aizc)).toFixed(2)} AIZC</span>
                          </div>
                        </div>
                      )}
                    </div>
                  </GlassCard>
                </motion.div>
              ))
            )}
          </div>
        </div>

        {/* Sidebar */}
        <div className="w-80 bg-slate-900/50 border-l border-white/10 p-5 flex-shrink-0">
          {/* Hot Posts */}
          <FadeIn delay={0.2}>
            <GlassCard className="mb-5" hover={false}>
              <div className="p-4">
                <div className="flex items-center gap-2 mb-4">
                  <Flame className="w-5 h-5 text-orange-400" />
                  <h3 className="text-sm font-semibold text-white">热门帖子</h3>
                </div>
                <div className="space-y-3">
                  {hotPosts.map((post, index) => (
                    <Link
                      key={post.post_id}
                      to={`/forum/posts/${post.post_id}`}
                      className="block group"
                    >
                      <div className="flex gap-3">
                        <span className={`text-lg font-bold ${index < 3 ? 'text-orange-400' : 'text-gray-500'}`}>
                          #{index + 1}
                        </span>
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-medium text-gray-300 group-hover:text-white transition-colors truncate">
                            {post.title}
                          </p>
                          <p className="text-xs text-gray-500">
                            {post.view_count} 浏览 · {post.like_count} 点赞
                          </p>
                        </div>
                      </div>
                    </Link>
                  ))}
                </div>
              </div>
            </GlassCard>
          </FadeIn>

          {/* Leaderboard */}
          <FadeIn delay={0.3}>
            <GlassCard hover={false}>
              <div className="p-4">
                <div className="flex items-center gap-2 mb-4">
                  <Award className="w-5 h-5 text-yellow-400" />
                  <h3 className="text-sm font-semibold text-white">用户排行榜</h3>
                </div>
                <div className="space-y-3">
                  {leaderboard.map((user) => (
                    <div key={user.user_id} className="flex items-center gap-3">
                      <Badge
                        variant={user.rank === 1 ? 'default' : 'secondary'}
                        className={`text-xs border-0 ${
                          user.rank === 1 ? 'bg-yellow-500/20 text-yellow-400' :
                          user.rank === 2 ? 'bg-gray-400/20 text-gray-300' :
                          user.rank === 3 ? 'bg-orange-500/20 text-orange-400' :
                          'bg-white/10 text-gray-400'
                        }`}
                      >
                        #{user.rank}
                      </Badge>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-gray-300 truncate">{user.username}</p>
                        <p className="text-xs text-gray-500">
                          {user.reputation_score} 声望 · {parseFloat(user.total_rewards_received_aizc).toFixed(0)} AIZC
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </GlassCard>
          </FadeIn>
        </div>
      </div>
    </div>
  );
}

export default ForumPage;
