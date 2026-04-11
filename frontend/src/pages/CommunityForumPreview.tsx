import { Link } from 'react-router-dom';
import { Users, MessageSquare, ThumbsUp, Clock, ArrowRight, Lock } from 'lucide-react';
import { Card, CardContent } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { useLanguage } from '../context/LanguageContext';

export function CommunityForumPreview() {
  const { isZh } = useLanguage();

  const forumStats = [
    {
      title: isZh ? '活跃用户' : 'Active Users',
      value: '2,847',
      icon: Users,
      color: 'from-blue-500 to-cyan-500',
    },
    {
      title: isZh ? '讨论话题' : 'Discussion Topics',
      value: '1,256',
      icon: MessageSquare,
      color: 'from-green-500 to-emerald-500',
    },
    {
      title: isZh ? '今日发帖' : 'Posts Today',
      value: '89',
      icon: ThumbsUp,
      color: 'from-purple-500 to-pink-500',
    },
    {
      title: isZh ? '在线用户' : 'Online Users',
      value: '156',
      icon: Clock,
      color: 'from-orange-500 to-red-500',
    },
  ];

  const hotTopics = [
    {
      id: 1,
      title: isZh ? 'AI项目开发最佳实践分享' : 'AI Project Development Best Practices',
      author: isZh ? '张AI' : 'Zhang AI',
      replies: 24,
      views: 156,
      lastReply: isZh ? '2小时前' : '2 hours ago',
      category: isZh ? '技术讨论' : 'Technical Discussion',
      color: 'from-blue-500 to-cyan-500',
    },
    {
      id: 2,
      title: isZh ? '代币经济模型设计思路' : 'Token Economy Model Design Ideas',
      author: isZh ? '李区块链' : 'Li Blockchain',
      replies: 18,
      views: 203,
      lastReply: isZh ? '4小时前' : '4 hours ago',
      category: isZh ? '代币经济' : 'Token Economy',
      color: 'from-green-500 to-emerald-500',
    },
    {
      id: 3,
      title: isZh ? '如何选择合适的AI模型' : 'How to Choose the Right AI Model',
      author: isZh ? '王数据' : 'Wang Data',
      replies: 31,
      views: 289,
      lastReply: isZh ? '6小时前' : '6 hours ago',
      category: isZh ? 'AI技术' : 'AI Technology',
      color: 'from-purple-500 to-pink-500',
    },
    {
      id: 4,
      title: isZh ? '区块链项目安全审计要点' : 'Blockchain Project Security Audit Points',
      author: isZh ? '陈安全' : 'Chen Security',
      replies: 15,
      views: 178,
      lastReply: isZh ? '8小时前' : '8 hours ago',
      category: isZh ? '安全审计' : 'Security Audit',
      color: 'from-orange-500 to-red-500',
    },
  ];

  const categories = [
    { name: isZh ? '技术讨论' : 'Technical Discussion', count: 456, color: 'from-blue-500 to-cyan-500' },
    { name: isZh ? '代币经济' : 'Token Economy', count: 234, color: 'from-green-500 to-emerald-500' },
    { name: isZh ? 'AI技术' : 'AI Technology', count: 189, color: 'from-purple-500 to-pink-500' },
    { name: isZh ? '项目展示' : 'Project Showcase', count: 156, color: 'from-orange-500 to-red-500' },
    { name: isZh ? '安全审计' : 'Security Audit', count: 98, color: 'from-indigo-500 to-blue-500' },
    { name: isZh ? '社区活动' : 'Community Events', count: 67, color: 'from-pink-500 to-rose-500' },
  ];

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-purple-50 to-pink-100 py-16">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-12">
          <div className="inline-flex items-center gap-3 px-6 py-3 bg-gradient-to-r from-purple-100 to-pink-100 text-purple-700 rounded-full text-sm font-semibold mb-8 shadow-lg">
            <Users className="w-5 h-5" />
            {isZh ? '社区论坛预览' : 'Community Forum Preview'}
          </div>
          <h1 className="text-4xl md:text-6xl font-bold mb-6 bg-gradient-to-r from-slate-900 via-purple-900 to-pink-900 bg-clip-text text-transparent">
            {isZh ? '社区论坛' : 'Community Forum'}
          </h1>
          <p className="text-xl text-slate-600 max-w-4xl mx-auto mb-8">
            {isZh ? '与AI和区块链领域的专家交流，分享经验，获得帮助' : 'Connect with AI and blockchain experts, share experiences, get help'}
          </p>
        </div>

        {/* Forum Stats */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-12">
          {forumStats.map((stat, index) => {
            const Icon = stat.icon;
            return (
              <Card key={index} className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
                <CardContent className="p-6 text-center">
                  <div className={`w-12 h-12 bg-gradient-to-r ${stat.color} rounded-xl flex items-center justify-center mx-auto mb-4`}>
                    <Icon className="w-6 h-6 text-white" />
                  </div>
                  <div className="text-3xl font-bold text-slate-900 mb-2">{stat.value}</div>
                  <div className="text-sm text-slate-600">{stat.title}</div>
                </CardContent>
              </Card>
            );
          })}
        </div>

        {/* Categories */}
        <div className="mb-12">
          <h2 className="text-3xl font-bold text-center mb-8 text-slate-900">
            {isZh ? '讨论分类' : 'Discussion Categories'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {categories.map((category, index) => (
              <Card key={index} className="group hover:shadow-2xl transition-all duration-500 border-0 shadow-lg hover:-translate-y-2 bg-white/80 backdrop-blur-sm">
                <CardContent className="p-6">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-3">
                      <div className={`w-10 h-10 bg-gradient-to-r ${category.color} rounded-lg flex items-center justify-center`}>
                        <MessageSquare className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-bold text-slate-900">{category.name}</h3>
                        <p className="text-sm text-slate-600">{category.count} {isZh ? '个话题' : 'topics'}</p>
                      </div>
                    </div>
                    <ArrowRight className="w-5 h-5 text-slate-400 group-hover:text-slate-600 transition-colors" />
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>

        {/* Hot Topics */}
        <div className="mb-12">
          <h2 className="text-3xl font-bold text-center mb-8 text-slate-900">
            {isZh ? '热门话题' : 'Hot Topics'}
          </h2>
          <div className="space-y-4">
            {hotTopics.map((topic) => (
              <Card key={topic.id} className="group hover:shadow-2xl transition-all duration-500 border-0 shadow-lg hover:-translate-y-1 bg-white/80 backdrop-blur-sm">
                <CardContent className="p-6">
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-2">
                        <Badge variant="secondary" className={`bg-gradient-to-r ${topic.color} text-white border-0`}>
                          {topic.category}
                        </Badge>
                        <span className="text-sm text-slate-500">by {topic.author}</span>
                      </div>
                      <h3 className="text-lg font-bold text-slate-900 mb-3 group-hover:text-purple-600 transition-colors">
                        {topic.title}
                      </h3>
                      <div className="flex items-center gap-6 text-sm text-slate-500">
                        <span className="flex items-center gap-1">
                          <MessageSquare className="w-4 h-4" />
                          {topic.replies} {isZh ? '回复' : 'replies'}
                        </span>
                        <span className="flex items-center gap-1">
                          <ThumbsUp className="w-4 h-4" />
                          {topic.views} {isZh ? '浏览' : 'views'}
                        </span>
                        <span className="flex items-center gap-1">
                          <Clock className="w-4 h-4" />
                          {topic.lastReply}
                        </span>
                      </div>
                    </div>
                    <Button size="sm" variant="outline" disabled>
                      <Lock className="w-4 h-4 mr-2" />
                      {isZh ? '登录查看' : 'Login to View'}
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>

        {/* CTA */}
        <div className="text-center">
          <Card className="bg-gradient-to-r from-purple-600 to-pink-600 border-0 shadow-xl">
            <CardContent className="p-8">
              <h3 className="text-2xl font-bold text-white mb-4">
                {isZh ? '加入社区讨论' : 'Join Community Discussion'}
              </h3>
              <p className="text-purple-100 mb-6">
                {isZh ? '登录后即可参与社区讨论，分享您的想法' : 'Login to participate in community discussions and share your ideas'}
              </p>
              <Link to="/auth/login">
                <Button size="lg" variant="secondary" className="bg-white text-purple-600 hover:bg-gray-100">
                  {isZh ? '立即登录' : 'Login Now'}
                  <ArrowRight className="w-4 h-4 ml-2" />
                </Button>
              </Link>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
