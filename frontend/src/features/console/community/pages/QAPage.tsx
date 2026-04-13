import { useQuery } from '@tanstack/react-query';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState, useEffect } from 'react';
import {
  Search,
  Plus,
  MessageCircle,
  CheckCircle,
  Clock,
  Eye,
  Reply,
  Heart,
  Bookmark,
  Share2,
  Award,
  Tag
} from 'lucide-react';
import { Card, CardContent } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { Tabs, TabsList, TabsTrigger } from '../../../../components/ui/tabs';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../../components/ui/select';
import { useLanguage } from '../../../../context/LanguageContext';
import * as qaApi from '../api/qaApi';

export function QAPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [sortBy, setSortBy] = useState('latest');
  const [priority, setPriority] = useState('all');

  const [categories] = useState([
    { id: 'technical', name: '技术问题', nameEn: 'Technical', icon: '🔧', color: 'from-blue-500 to-cyan-500', count: 45 },
    { id: 'ai', name: 'AI相关', nameEn: 'AI Related', icon: '🤖', color: 'from-purple-500 to-pink-500', count: 32 },
    { id: 'blockchain', name: '区块链', nameEn: 'Blockchain', icon: '⛓️', color: 'from-green-500 to-emerald-500', count: 28 },
    { id: 'deployment', name: '部署运维', nameEn: 'Deployment', icon: '🚀', color: 'from-orange-500 to-red-500', count: 19 },
    { id: 'integration', name: '集成开发', nameEn: 'Integration', icon: '🔗', color: 'from-indigo-500 to-blue-500', count: 15 },
    { id: 'general', name: '一般问题', nameEn: 'General', icon: '💬', color: 'from-gray-500 to-gray-600', count: 23 }
  ]);

  const { data, isLoading: loading, error } = useQuery({
    queryKey: ['questions', activeTab, sortBy, searchQuery, selectedCategory, priority],
    queryFn: () => qaApi.getQuestions({
      status: activeTab !== 'all' ? activeTab : undefined,
      category: selectedCategory !== 'all' ? selectedCategory : undefined,
      priority: priority !== 'all' ? priority : undefined,
      sortBy,
      search: searchQuery || undefined
    })
  });

  const questions = data?.questions || [];

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);
    
    if (diffInSeconds < 60) return isZh ? '刚刚' : 'Just now';
    if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}${isZh ? '分钟前' : 'm ago'}`;
    if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}${isZh ? '小时前' : 'h ago'}`;
    return `${Math.floor(diffInSeconds / 86400)}${isZh ? '天前' : 'd ago'}`;
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'open': return 'bg-green-100 text-green-800';
      case 'answered': return 'bg-blue-100 text-blue-800';
      case 'resolved': return 'bg-purple-100 text-purple-800';
      case 'closed': return 'bg-gray-100 text-gray-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'open': return isZh ? '待回答' : 'Open';
      case 'answered': return isZh ? '已回答' : 'Answered';
      case 'resolved': return isZh ? '已解决' : 'Resolved';
      case 'closed': return isZh ? '已关闭' : 'Closed';
      default: return status;
    }
  };

  const getPriorityColor = (priority: string) => {
    switch (priority) {
      case 'urgent': return 'bg-red-100 text-red-800';
      case 'high': return 'bg-orange-100 text-orange-800';
      case 'medium': return 'bg-yellow-100 text-yellow-800';
      case 'low': return 'bg-green-100 text-green-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  const getPriorityText = (priority: string) => {
    switch (priority) {
      case 'urgent': return isZh ? '紧急' : 'Urgent';
      case 'high': return isZh ? '高' : 'High';
      case 'medium': return isZh ? '中' : 'Medium';
      case 'low': return isZh ? '低' : 'Low';
      default: return priority;
    }
  };

  const getCategoryInfo = (categoryId: string) => {
    return categories.find(cat => cat.id === categoryId) || {
      id: categoryId,
      name: categoryId,
      nameEn: categoryId,
      icon: '💬',
      color: 'from-gray-500 to-gray-600',
      count: 0
    };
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
      <div className="w-full px-0 py-0">
        {/* 头部 */}
        <div className="bg-white border-b border-gray-200 px-6 py-4">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-2xl font-semibold text-gray-900 flex items-center gap-2">
                <MessageCircle className="w-6 h-6" />
                {isZh ? '技术问答' : 'Technical Q&A'}
              </h1>
              <p className="text-sm text-gray-600 mt-1">
                {isZh ? '提出问题，获得专家解答' : 'Ask questions and get expert answers'}
              </p>
            </div>
            <Button
              onClick={() => {}}
              className="bg-blue-600 hover:bg-blue-700"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '提出问题' : 'Ask Question'}
            </Button>
          </div>
        </div>

        <div className="flex h-full">
          {/* 侧边栏 */}
          <div className="w-64 bg-white border-r border-gray-200 p-4">
            {/* 搜索 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
                  <Input
                    placeholder={isZh ? '搜索问题...' : 'Search questions...'}
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-10"
                  />
                </div>
              </CardContent>
            </Card>

            {/* 分类 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '分类' : 'Categories'}</h3>
                <div className="space-y-1">
                  <button
                    onClick={() => setSelectedCategory('all')}
                    className={`w-full text-left px-2 py-1.5 rounded text-sm transition-colors ${
                      selectedCategory === 'all' 
                        ? 'bg-blue-100 text-blue-700' 
                        : 'hover:bg-gray-100'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span>{isZh ? '全部' : 'All'}</span>
                      <Badge variant="secondary" className="text-xs">{questions.length}</Badge>
                    </div>
                  </button>
                  {categories.map((category) => (
                    <button
                      key={category.id}
                      onClick={() => setSelectedCategory(category.id)}
                      className={`w-full text-left px-2 py-1.5 rounded text-sm transition-colors ${
                        selectedCategory === category.id 
                          ? 'bg-blue-100 text-blue-700' 
                          : 'hover:bg-gray-100'
                      }`}
                    >
                      <div className="flex items-center">
                        <span className="mr-2">{category.icon}</span>
                        <span className="truncate">{isZh ? category.name : category.nameEn}</span>
                      </div>
                      <Badge variant="secondary" className="text-xs">{category.count}</Badge>
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>

            {/* 优先级过滤 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '优先级' : 'Priority'}</h3>
                <Select value={priority} onValueChange={setPriority}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                    <SelectItem value="urgent">{isZh ? '紧急' : 'Urgent'}</SelectItem>
                    <SelectItem value="high">{isZh ? '高' : 'High'}</SelectItem>
                    <SelectItem value="medium">{isZh ? '中' : 'Medium'}</SelectItem>
                    <SelectItem value="low">{isZh ? '低' : 'Low'}</SelectItem>
                  </SelectContent>
                </Select>
              </CardContent>
            </Card>

            {/* 排序 */}
            <Card>
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '排序' : 'Sort By'}</h3>
                <div className="space-y-1">
                  {[
                    { value: 'latest', label: isZh ? '最新' : 'Latest' },
                    { value: 'popular', label: isZh ? '最热' : 'Popular' },
                    { value: 'answers', label: isZh ? '回答数' : 'Most Answers' },
                    { value: 'views', label: isZh ? '浏览量' : 'Most Views' },
                    { value: 'reputation', label: isZh ? '专家' : 'Experts' }
                  ].map((option) => (
                    <button
                      key={option.value}
                      onClick={() => setSortBy(option.value)}
                      className={`w-full text-left px-2 py-1.5 rounded text-sm transition-colors ${
                        sortBy === option.value 
                          ? 'bg-blue-100 text-blue-700' 
                          : 'hover:bg-gray-100'
                      }`}
                    >
                      {option.label}
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 主内容区 */}
          <div className="flex-1 bg-gray-50 p-6">
            {/* 标签页 */}
            <Tabs value={activeTab} onValueChange={setActiveTab} className="mb-6">
              <TabsList className="grid w-full grid-cols-4">
                <TabsTrigger value="all">
                  {isZh ? '全部' : 'All'} ({questions.length})
                </TabsTrigger>
                <TabsTrigger value="open">
                  {isZh ? '待回答' : 'Open'} ({questions.filter(q => q.status === 'open').length})
                </TabsTrigger>
                <TabsTrigger value="answered">
                  {isZh ? '已回答' : 'Answered'} ({questions.filter(q => q.status === 'answered').length})
                </TabsTrigger>
                <TabsTrigger value="resolved">
                  {isZh ? '已解决' : 'Resolved'} ({questions.filter(q => q.status === 'resolved').length})
                </TabsTrigger>
              </TabsList>
            </Tabs>

            {loading ? (
              <div className="text-center py-8">
                <div className="w-8 h-8 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin mx-auto mb-4"></div>
                <p className="text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
              </div>
            ) : questions.length === 0 ? (
              <div className="text-center py-8">
                <MessageCircle className="w-16 h-16 text-gray-400 mx-auto mb-4" />
                <h3 className="text-lg font-semibold text-gray-900 mb-2">
                  {isZh ? '暂无问题' : 'No questions yet'}
                </h3>
                <p className="text-gray-600 mb-4">
                  {isZh ? '成为第一个提出问题的人' : 'Be the first to ask a question'}
                </p>
                <Button onClick={() => {}}>
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '提出问题' : 'Ask Question'}
                </Button>
              </div>
            ) : (
              <div className="space-y-4">
                {questions.map((question) => {
                  const categoryInfo = getCategoryInfo(question.category);
                  return (
                    <Card key={question.id} className="hover:shadow-md transition-shadow">
                      <CardContent className="p-6">
                        <div className="flex items-start justify-between mb-4">
                          <div className="flex items-center space-x-3">
                            <div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-white font-semibold">
                              {question.author.name.charAt(0)}
                            </div>
                            <div>
                              <div className="flex items-center space-x-2">
                                <span className="font-medium text-gray-900">{question.author.name}</span>
                                {question.author.isVerified && (
                                  <CheckCircle className="w-4 h-4 text-blue-500" />
                                )}
                                <Badge variant={question.author.role === 'expert' ? 'default' : 'secondary'} className="text-xs">
                                  {question.author.role === 'expert' ? (isZh ? '专家' : 'Expert') : 
                                   question.author.role === 'admin' ? (isZh ? '管理员' : 'Admin') : 
                                   question.author.role === 'moderator' ? (isZh ? '版主' : 'Moderator') : 
                                   (isZh ? '用户' : 'User')}
                                </Badge>
                                <div className="flex items-center text-xs text-gray-500">
                                  <Award className="w-3 h-3 mr-1" />
                                  {question.author.reputation}
                                </div>
                              </div>
                              <p className="text-sm text-gray-500 flex items-center gap-2">
                                <Clock className="w-3 h-3" />
                                {formatTimeAgo(question.createdAt)}
                              </p>
                            </div>
                          </div>
                          <div className="flex items-center space-x-2">
                            <Badge className={getStatusColor(question.status)}>
                              {getStatusText(question.status)}
                            </Badge>
                            <Badge className={getPriorityColor(question.priority)}>
                              {getPriorityText(question.priority)}
                            </Badge>
                          </div>
                        </div>

                        <h2 className="text-xl font-semibold text-gray-900 mb-3 hover:text-blue-600 cursor-pointer">
                          {question.title}
                        </h2>

                        <p className="text-gray-600 mb-4 line-clamp-3">{question.content}</p>

                        <div className="flex items-center justify-between mb-4">
                          <div className="flex items-center space-x-4">
                            <Badge className={`bg-gradient-to-r ${categoryInfo.color} text-white`}>
                              {isZh ? categoryInfo.name : categoryInfo.nameEn}
                            </Badge>
                            <div className="flex items-center space-x-4 text-sm text-gray-500">
                              <div className="flex items-center">
                                <Eye className="w-4 h-4 mr-1" />
                                {question.views}
                              </div>
                              <div className="flex items-center">
                                <Reply className="w-4 h-4 mr-1" />
                                {question.answers}
                              </div>
                              <div className="flex items-center">
                                <Heart className="w-4 h-4 mr-1" />
                                {question.likes}
                              </div>
                            </div>
                          </div>
                          <div className="flex items-center space-x-2">
                            <Button variant="ghost" size="sm">
                              <Bookmark className="w-4 h-4 mr-1" />
                              {isZh ? '收藏' : 'Bookmark'}
                            </Button>
                            <Button variant="ghost" size="sm">
                              <Share2 className="w-4 h-4 mr-1" />
                              {isZh ? '分享' : 'Share'}
                            </Button>
                          </div>
                        </div>

                        <div className="flex items-center justify-between">
                          <div className="flex flex-wrap gap-2">
                            {question.tags.map((tag) => (
                              <Badge key={tag} variant="outline" className="text-xs">
                                <Tag className="w-3 h-3 mr-1" />
                                {tag}
                              </Badge>
                            ))}
                          </div>
                          <div className="text-sm text-gray-500">
                            {isZh ? '最后活动' : 'Last activity'}: {formatTimeAgo(question.lastActivity)}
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
      </div>
    </div>
  );
}
