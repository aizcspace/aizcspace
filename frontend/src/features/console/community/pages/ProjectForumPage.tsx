import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { 
  ArrowLeft, 
  Plus, 
  Search, 
  MessageSquare, 
  Pin, 
  Lock, 
  Star,
  Eye,
  Reply,
  Heart,
  Bookmark,
  Share2,
  CheckCircle
} from 'lucide-react';
import { Card, CardContent } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { useLanguage } from '../../../../context/LanguageContext';
import { CreatePostModal } from '../components/CreatePostModal';
import { PostDetailModal } from '../components/PostDetailModal';
import type { Post, Category } from '../api/communityApi';

interface ProjectForum {
  id: string;
  projectId: string;
  projectName: string;
  forumName: string;
  description: string;
  tags: string[];
  isPublic: boolean;
  memberCount: number;
  postCount: number;
  lastActivity: string;
  createdAt: string;
}

export function ProjectForumPage() {
  const { data, isLoading, error } = useQuery({
    queryKey: ['projectforum'],
    queryFn: () => apiClient.get('/v2/projectforum').then(res => res.data)
  });

  const { isZh } = useLanguage();
  const { projectId } = useParams<{ projectId: string }>();
  const navigation = useNavigationAdapter();
  
  const [activeTab, setActiveTab] = useState('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [sortBy, setSortBy] = useState('latest');
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showPostDetail, setShowPostDetail] = useState(false);
  const [selectedPost, setSelectedPost] = useState<Post | null>(null);
  const [loading, setLoading] = useState(false);
  
  // 模拟项目论坛数据
  const [projectForum] = useState<ProjectForum>({
    id: 'forum_1',
    projectId: projectId || '',
    projectName: 'AI智能助手',
    forumName: 'AI智能助手讨论区',
    description: '基于R2R的智能问答系统开发讨论',
    tags: ['AI', 'R2R', 'OpenHands'],
    isPublic: true,
    memberCount: 156,
    postCount: 23,
    lastActivity: '2小时前',
    createdAt: '2024-07-15T00:00:00Z'
  });

  // 模拟帖子数据
  const [posts, setPosts] = useState<Post[]>([]);
  const [categories] = useState<Category[]>([
    { id: 'general', name: '一般讨论', nameEn: 'General Discussion', icon: '💬', color: 'from-blue-500 to-cyan-500', postCount: 12 },
    { id: 'technical', name: '技术问题', nameEn: 'Technical Issues', icon: '🔧', color: 'from-green-500 to-emerald-500', postCount: 8 },
    { id: 'feature', name: '功能建议', nameEn: 'Feature Requests', icon: '💡', color: 'from-purple-500 to-pink-500', postCount: 3 }
  ]);

  useEffect(() => {
    loadPosts();
  }, [activeTab, sortBy, searchQuery]);

  const loadPosts = async () => {
    setLoading(true);
    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 500));
    
    const mockPosts: Post[] = [
      {
        id: 'post_1',
        title: 'R2R检索性能优化问题',
        content: '在使用R2R进行文档检索时，发现检索速度比较慢，特别是当文档数量较多时。请问有什么优化建议吗？',
        author: {
          id: 'user_1',
          name: '张AI',
          role: 'user',
          isVerified: true
        },
        category: 'technical',
        tags: ['R2R', '性能优化', '检索'],
        createdAt: '2024-07-20T10:00:00Z',
        updatedAt: '2024-07-20T10:00:00Z',
        views: 45,
        replies: 8,
        likes: 12,
        isPinned: true,
        isLocked: false,
        isFeatured: true,
        lastReplyAt: '2024-07-20T12:00:00Z',
        lastReplyBy: '李开发者'
      },
      {
        id: 'post_2',
        title: '建议增加多语言支持',
        content: '希望系统能够支持更多语言，特别是中文和英文的混合查询。',
        author: {
          id: 'user_2',
          name: '王数据',
          role: 'user',
          isVerified: false
        },
        category: 'feature',
        tags: ['多语言', '国际化', '功能建议'],
        createdAt: '2024-07-19T14:30:00Z',
        updatedAt: '2024-07-19T14:30:00Z',
        views: 23,
        replies: 3,
        likes: 5,
        isPinned: false,
        isLocked: false,
        isFeatured: false,
        lastReplyAt: '2024-07-19T16:00:00Z',
        lastReplyBy: '陈架构师'
      },
      {
        id: 'post_3',
        title: '部署环境配置问题',
        content: '在OpenHands环境中部署时遇到了一些配置问题，有谁遇到过类似的情况吗？',
        author: {
          id: 'user_3',
          name: '李运维',
          role: 'user',
          isVerified: true
        },
        category: 'technical',
        tags: ['部署', 'OpenHands', '配置'],
        createdAt: '2024-07-18T09:00:00Z',
        updatedAt: '2024-07-18T09:00:00Z',
        views: 67,
        replies: 12,
        likes: 8,
        isPinned: false,
        isLocked: false,
        isFeatured: false,
        lastReplyAt: '2024-07-18T11:00:00Z',
        lastReplyBy: '周工程师'
      }
    ];

    let filteredPosts = mockPosts;

    // 按分类过滤
    if (activeTab !== 'all') {
      filteredPosts = filteredPosts.filter(post => post.category === activeTab);
    }

    // 搜索过滤
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filteredPosts = filteredPosts.filter(post =>
        post.title.toLowerCase().includes(query) ||
        post.content.toLowerCase().includes(query) ||
        post.tags.some(tag => tag.toLowerCase().includes(query))
      );
    }

    // 排序
    filteredPosts.sort((a, b) => {
      switch (sortBy) {
        case 'latest':
          return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
        case 'popular':
          return b.likes - a.likes;
        case 'replies':
          return b.replies - a.replies;
        case 'views':
          return b.views - a.views;
        default:
          return 0;
      }
    });

    setPosts(filteredPosts);
    setLoading(false);
  };

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);
    
    if (diffInSeconds < 60) return isZh ? '刚刚' : 'Just now';
    if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}${isZh ? '分钟前' : 'm ago'}`;
    if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}${isZh ? '小时前' : 'h ago'}`;
    return `${Math.floor(diffInSeconds / 86400)}${isZh ? '天前' : 'd ago'}`;
  };

  const getCategoryInfo = (categoryId: string) => {
    return categories.find(cat => cat.id === categoryId) || {
      id: categoryId,
      name: categoryId,
      nameEn: categoryId,
      icon: '💬',
      color: 'from-gray-500 to-gray-600',
      postCount: 0
    };
  };

  const handlePostClick = (post: Post) => {
    setSelectedPost(post);
    setShowPostDetail(true);
  };

  const handleCreatePost = async (postData: { title: string; content: string; category: string; tags: string[] }) => {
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
    setPosts(prev => [newPost, ...prev]);
  };

  
  if (error) {  return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-500 text-lg mb-4">加载失败</p>
          <p className="text-gray-600">{error.message || '未知错误'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* 头部区域 */}
      <div className="bg-gradient-to-br from-blue-900 via-indigo-900 to-purple-800 text-white py-12 relative overflow-hidden">
        {/* 背景装饰 */}
        <div className="absolute inset-0">
          <div className="absolute top-0 left-1/4 w-96 h-96 bg-blue-500/20 rounded-full blur-3xl animate-pulse"></div>
          <div className="absolute top-1/2 right-1/4 w-80 h-80 bg-purple-500/20 rounded-full blur-3xl animate-pulse delay-1000"></div>
          <div className="absolute bottom-0 left-1/2 w-72 h-72 bg-indigo-500/20 rounded-full blur-3xl animate-pulse delay-2000"></div>
        </div>
        
        {/* 网格背景 */}
        <div className="absolute inset-0 bg-[url('data:image/svg+xml,%3Csvg%20width%3D%2260%22%20height%3D%2260%22%20viewBox%3D%220%200%2060%2060%22%20xmlns%3D%22http%3A//www.w3.org/2000/svg%22%3E%3Cg%20fill%3D%22none%22%20fill-rule%3D%22evenodd%22%3E%3Cg%20fill%3D%22%23ffffff%22%20fill-opacity%3D%220.03%22%3E%3Ccircle%20cx%3D%2230%22%20cy%3D%2230%22%20r%3D%221.5%22/%3E%3C/g%3E%3C/g%3E%3C/svg%3E')] opacity-40"></div>
        
        <div className="relative z-10">
          <div className="container mx-auto px-6">
            {/* 返回按钮 */}
            <div className="mb-8">
              <Button
                variant="ghost"
                size="sm"
                onClick={() => navigation.replace('/console/community')}
                className="flex items-center text-white hover:bg-white/10 px-4 py-2 rounded-xl transition-all duration-200"
              >
                <ArrowLeft className="w-4 h-4 mr-2" />
                {isZh ? '返回社区' : 'Back to Community'}
              </Button>
            </div>

            {/* 项目信息 */}
            <div className="flex items-start justify-between">
              <div className="flex items-center space-x-6">
                <div className="relative">
                  <div className="w-20 h-20 bg-gradient-to-br from-blue-500 to-purple-600 rounded-2xl flex items-center justify-center text-white font-bold text-2xl shadow-2xl">
                    AI
                  </div>
                  <div className="absolute -top-1 -right-1 w-6 h-6 bg-green-500 border-2 border-white rounded-full flex items-center justify-center">
                    <div className="w-2 h-2 bg-white rounded-full"></div>
                  </div>
                </div>
                <div>
                  <h1 className="text-4xl font-black bg-gradient-to-r from-white via-blue-100 to-purple-200 bg-clip-text text-transparent leading-tight mb-2">
                    {projectForum.forumName}
                  </h1>
                  <p className="text-xl text-blue-100 leading-relaxed mb-4">
                    {projectForum.description}
                  </p>
                  <div className="flex items-center gap-6 text-blue-200">
                    <div className="flex items-center gap-2">
                      <div className="w-3 h-3 bg-blue-400 rounded-full"></div>
                      <span className="font-medium">{projectForum.memberCount} {isZh ? '活跃成员' : 'Active Members'}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <div className="w-3 h-3 bg-purple-400 rounded-full"></div>
                      <span className="font-medium">{projectForum.postCount} {isZh ? '讨论话题' : 'Discussion Topics'}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <div className="w-3 h-3 bg-green-400 rounded-full"></div>
                      <span className="font-medium">{projectForum.lastActivity}</span>
                    </div>
                  </div>
                </div>
              </div>
              
              <div className="flex items-center space-x-4">
                <Button
                  onClick={() => setShowCreateModal(true)}
                  className="bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 px-8 py-3 rounded-xl font-bold shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
                >
                  <Plus className="w-5 h-5 mr-2" />
                  {isZh ? '发布话题' : 'New Topic'}
                </Button>
              </div>
            </div>

            {/* 项目标签 */}
            <div className="mt-6 flex items-center gap-3">
              {projectForum.tags.map((tag) => (
                <Badge 
                  key={tag} 
                  className="bg-white/20 text-white border-white/30 px-3 py-1 rounded-full font-medium backdrop-blur-sm"
                >
                  #{tag}
                </Badge>
              ))}
            </div>
          </div>
        </div>
      </div>

      <div className="w-full px-0 py-0">

        <div className="flex h-full">
          {/* 侧边栏 */}
          <div className="w-72 bg-white border-r border-gray-200 p-6 shadow-lg">
            {/* 搜索 */}
            <Card className="mb-6 border-0 shadow-lg">
              <CardContent className="p-5">
                <div className="relative group">
                  <div className="absolute inset-0 bg-gradient-to-r from-blue-500/10 to-purple-500/10 rounded-xl blur-sm group-hover:blur-md transition-all duration-300"></div>
                  <div className="relative">
                    <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 text-gray-500 w-5 h-5 z-10" />
                    <Input
                      placeholder={isZh ? '搜索话题...' : 'Search topics...'}
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      className="pl-12 h-12 text-lg rounded-xl border-0 shadow-lg bg-white/95 backdrop-blur-sm focus:bg-white focus:ring-2 focus:ring-blue-300/50 focus:scale-105 transition-all duration-300 font-medium"
                    />
                    <div className="absolute right-4 top-1/2 transform -translate-y-1/2">
                      <kbd className="px-2 py-1 bg-gray-100 text-gray-500 rounded-lg text-sm font-mono">⌘K</kbd>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* 分类 */}
            <Card className="mb-6 border-0 shadow-lg">
              <CardContent className="p-5">
                <h3 className="text-lg font-bold text-gray-900 mb-4 flex items-center gap-2">
                  <div className="w-2 h-2 bg-blue-500 rounded-full"></div>
                  {isZh ? '话题分类' : 'Categories'}
                </h3>
                <div className="space-y-2">
                  <button
                    onClick={() => setActiveTab('all')}
                    className={`w-full text-left px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                      activeTab === 'all' 
                        ? 'bg-gradient-to-r from-blue-100 to-purple-100 text-blue-700 shadow-md scale-105' 
                        : 'hover:bg-gray-50 hover:scale-105'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className={`w-3 h-3 rounded-full ${activeTab === 'all' ? 'bg-blue-500' : 'bg-gray-300'}`}></div>
                        <span className="font-semibold">{isZh ? '全部话题' : 'All Topics'}</span>
                      </div>
                      <Badge variant="secondary" className="text-xs font-bold bg-blue-100 text-blue-700">{posts.length}</Badge>
                    </div>
                  </button>
                  {categories.map((category) => (
                    <button
                      key={category.id}
                      onClick={() => setActiveTab(category.id)}
                      className={`w-full text-left px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                        activeTab === category.id 
                          ? 'bg-gradient-to-r from-blue-100 to-purple-100 text-blue-700 shadow-md scale-105' 
                          : 'hover:bg-gray-50 hover:scale-105'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-3">
                          <span className="text-lg">{category.icon}</span>
                          <span className="truncate font-semibold">{isZh ? category.name : category.nameEn}</span>
                        </div>
                        <Badge variant="secondary" className="text-xs font-bold bg-gray-100 text-gray-700">{category.postCount}</Badge>
                      </div>
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>

            {/* 排序 */}
            <Card className="border-0 shadow-lg">
              <CardContent className="p-5">
                <h3 className="text-lg font-bold text-gray-900 mb-4 flex items-center gap-2">
                  <div className="w-2 h-2 bg-green-500 rounded-full"></div>
                  {isZh ? '排序方式' : 'Sort By'}
                </h3>
                <div className="space-y-2">
                  {[
                    { value: 'latest', label: isZh ? '最新发布' : 'Latest', icon: '🕒' },
                    { value: 'popular', label: isZh ? '最热门' : 'Popular', icon: '🔥' },
                    { value: 'replies', label: isZh ? '最多回复' : 'Most Replies', icon: '💬' },
                    { value: 'views', label: isZh ? '最多浏览' : 'Most Views', icon: '👁️' }
                  ].map((option) => (
                    <button
                      key={option.value}
                      onClick={() => setSortBy(option.value)}
                      className={`w-full text-left px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                        sortBy === option.value 
                          ? 'bg-gradient-to-r from-green-100 to-blue-100 text-green-700 shadow-md scale-105' 
                          : 'hover:bg-gray-50 hover:scale-105'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <span className="text-lg">{option.icon}</span>
                        <span className="font-semibold">{option.label}</span>
                      </div>
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 主内容区 */}
          <div className="flex-1 bg-gray-50 p-6">
            {loading ? (
              <div className="text-center py-12">
                <div className="w-12 h-12 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin mx-auto mb-6"></div>
                <p className="text-gray-600 text-lg">{isZh ? '加载中...' : 'Loading...'}</p>
              </div>
            ) : posts.length === 0 ? (
              <div className="text-center py-16">
                <div className="w-24 h-24 bg-gradient-to-br from-blue-100 to-purple-100 rounded-full flex items-center justify-center mx-auto mb-6">
                  <MessageSquare className="w-12 h-12 text-blue-500" />
                </div>
                <h3 className="text-2xl font-bold text-gray-900 mb-3">
                  {isZh ? '暂无话题' : 'No topics yet'}
                </h3>
                <p className="text-gray-600 mb-8 text-lg">
                  {isZh ? '成为第一个发布话题的人' : 'Be the first to start a discussion'}
                </p>
                <Button 
                  onClick={() => setShowCreateModal(true)}
                  className="bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 px-8 py-3 rounded-xl font-bold shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
                >
                  <Plus className="w-5 h-5 mr-2" />
                  {isZh ? '发布话题' : 'Create Topic'}
                </Button>
              </div>
            ) : (
              <div className="space-y-6">
                {posts.map((post) => {
                  const categoryInfo = getCategoryInfo(post.category);
                  return (
                    <Card key={post.id} className="hover:shadow-xl transition-all duration-300 cursor-pointer border-0 shadow-lg bg-white hover:scale-[1.02] group" onClick={() => handlePostClick(post)}>
                      <CardContent className="p-6">
                        <div className="flex items-start justify-between mb-4">
                          <div className="flex items-center space-x-3">
                            <div className="relative">
                              <div className="w-12 h-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-white font-bold text-lg shadow-lg">
                                {post.author.name.charAt(0)}
                              </div>
                              {post.author.isVerified && (
                                <div className="absolute -bottom-1 -right-1 w-5 h-5 bg-green-500 border-2 border-white rounded-full flex items-center justify-center">
                                  <CheckCircle className="w-3 h-3 text-white" />
                                </div>
                              )}
                            </div>
                            <div>
                              <div className="flex items-center space-x-2 mb-1">
                                <span className="font-bold text-gray-900 text-base">{post.author.name}</span>
                                <Badge 
                                  variant={post.author.role === 'admin' ? 'default' : 'secondary'} 
                                  className={`text-xs font-bold ${
                                    post.author.role === 'admin' 
                                      ? 'bg-red-100 text-red-700' 
                                      : post.author.role === 'moderator' 
                                      ? 'bg-blue-100 text-blue-700'
                                      : 'bg-gray-100 text-gray-700'
                                  }`}
                                >
                                  {post.author.role === 'admin' ? (isZh ? '管理员' : 'Admin') : 
                                   post.author.role === 'moderator' ? (isZh ? '版主' : 'Moderator') : 
                                   (isZh ? '用户' : 'User')}
                                </Badge>
                              </div>
                              <p className="text-sm text-gray-500 font-medium">{formatTimeAgo(post.createdAt)}</p>
                            </div>
                          </div>
                          <div className="flex items-center space-x-2">
                            {post.isPinned && (
                              <div className="flex items-center gap-1 px-2 py-1 bg-orange-100 text-orange-700 rounded-full text-xs font-bold">
                                <Pin className="w-3 h-3" />
                                {isZh ? '置顶' : 'Pinned'}
                              </div>
                            )}
                            {post.isLocked && (
                              <div className="flex items-center gap-1 px-2 py-1 bg-red-100 text-red-700 rounded-full text-xs font-bold">
                                <Lock className="w-3 h-3" />
                                {isZh ? '锁定' : 'Locked'}
                              </div>
                            )}
                            {post.isFeatured && (
                              <div className="flex items-center gap-1 px-2 py-1 bg-yellow-100 text-yellow-700 rounded-full text-xs font-bold">
                                <Star className="w-3 h-3" />
                                {isZh ? '精选' : 'Featured'}
                              </div>
                            )}
                          </div>
                        </div>

                        <h3 className="text-xl font-bold text-gray-900 mb-3 hover:text-blue-600 cursor-pointer group-hover:text-blue-600 transition-colors">
                          {post.title}
                        </h3>

                        <p className="text-gray-600 mb-4 line-clamp-2 text-base leading-relaxed">{post.content}</p>

                        <div className="flex items-center justify-between mb-4">
                          <div className="flex items-center space-x-4">
                            <Badge className={`bg-gradient-to-r ${categoryInfo.color} text-white text-sm font-bold px-3 py-1 rounded-full shadow-md`}>
                              {isZh ? categoryInfo.name : categoryInfo.nameEn}
                            </Badge>
                            <div className="flex items-center space-x-6 text-sm text-gray-600">
                              <div className="flex items-center gap-2 bg-gray-50 px-3 py-1 rounded-full">
                                <Eye className="w-4 h-4 text-blue-500" />
                                <span className="font-semibold">{post.views}</span>
                              </div>
                              <div className="flex items-center gap-2 bg-gray-50 px-3 py-1 rounded-full">
                                <Reply className="w-4 h-4 text-green-500" />
                                <span className="font-semibold">{post.replies}</span>
                              </div>
                              <div className="flex items-center gap-2 bg-gray-50 px-3 py-1 rounded-full">
                                <Heart className="w-4 h-4 text-red-500" />
                                <span className="font-semibold">{post.likes}</span>
                              </div>
                            </div>
                          </div>
                          <div className="flex items-center space-x-2">
                            <Button variant="ghost" size="sm" className="h-10 w-10 p-0 hover:bg-blue-50 hover:text-blue-600 transition-colors">
                              <Bookmark className="w-4 h-4" />
                            </Button>
                            <Button variant="ghost" size="sm" className="h-10 w-10 p-0 hover:bg-green-50 hover:text-green-600 transition-colors">
                              <Share2 className="w-4 h-4" />
                            </Button>
                          </div>
                        </div>

                        <div className="pt-4 border-t border-gray-100">
                          <div className="flex items-center justify-between">
                            <div className="flex items-center space-x-3 text-sm text-gray-500">
                              <span className="font-medium">{isZh ? '最后回复' : 'Last reply'}:</span>
                              <span className="font-bold text-gray-700">{post.lastReplyBy}</span>
                              <span className="text-gray-400">•</span>
                              <span>{formatTimeAgo(post.lastReplyAt)}</span>
                            </div>
                            <div className="flex items-center space-x-2">
                              {post.tags.slice(0, 3).map((tag) => (
                                <Badge key={tag} variant="outline" className="text-xs font-medium bg-blue-50 text-blue-700 border-blue-200 hover:bg-blue-100 transition-colors">
                                  #{tag}
                                </Badge>
                              ))}
                              {post.tags.length > 3 && (
                                <Badge variant="outline" className="text-xs font-medium bg-gray-50 text-gray-600 border-gray-200">
                                  +{post.tags.length - 3}
                                </Badge>
                              )}
                            </div>
                          </div>
                        </div>
                      </CardContent>
                    </Card>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        {/* 创建话题模态框 */}
        <CreatePostModal
          isOpen={showCreateModal}
          onClose={() => setShowCreateModal(false)}
          onSubmit={handleCreatePost}
          categories={categories}
          loading={loading}
        />

        {/* 帖子详情模态框 */}
        <PostDetailModal
          isOpen={showPostDetail}
          onClose={() => setShowPostDetail(false)}
          post={selectedPost}
          onLike={(postId) => console.log('Like post:', postId)}
          onBookmark={(postId) => console.log('Bookmark post:', postId)}
          onReply={(postId, content) => console.log('Reply to post:', postId, content)}
        />
      </div>
    </div>
  );
}
