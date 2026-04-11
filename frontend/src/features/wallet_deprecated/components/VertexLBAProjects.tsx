import React, { useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { 
  Clock,
  Star,
  ArrowUpRight,
  BarChart3,
  Shield,
  TrendingUp,
  Users,
  DollarSign,
  Zap
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { useVertexLBA } from '@/hooks/useVertex';

const VertexLBAProjects: React.FC = () => {
  const { isZh } = useLanguage();
  const { projects, loading, error, participate } = useVertexLBA(1, 20);
  const [participatingProjectId, setParticipatingProjectId] = useState<string | null>(null);

  const handleParticipate = async (projectId: string, amount: number) => {
    try {
      setParticipatingProjectId(projectId);
      await participate(projectId, amount);
      // Success will be handled by the participate function
    } catch (error) {
      console.error('Failed to participate:', error);
    } finally {
      setParticipatingProjectId(null);
    }
  };

  if (loading) {
    return (
      <div className="text-center py-12">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p className="mt-4 text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="text-center py-12">
        <div className="w-16 h-16 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <Shield className="w-8 h-8 text-red-600" />
        </div>
        <p className="text-red-600 font-semibold">{isZh ? '加载失败' : 'Failed to load'}</p>
        <p className="text-gray-600 mt-2">{error}</p>
      </div>
    );
  }

  if (projects.length === 0) {
    return (
      <div className="text-center py-12">
        <div className="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <BarChart3 className="w-8 h-8 text-gray-400" />
        </div>
        <p className="text-gray-600 font-semibold">{isZh ? '暂无项目' : 'No projects available'}</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Card>
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-sm font-medium text-gray-600">
                {isZh ? '活跃项目' : 'Active Projects'}
              </CardTitle>
              <Zap className="w-5 h-5 text-blue-600" />
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold text-gray-900">
              {projects.filter(p => p.status === 'live').length}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-sm font-medium text-gray-600">
                {isZh ? '已完成项目' : 'Completed Projects'}
              </CardTitle>
              <Star className="w-5 h-5 text-yellow-600" />
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold text-gray-900">
              {projects.filter(p => p.status === 'ended').length}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-sm font-medium text-gray-600">
                {isZh ? '总募资额' : 'Total Raised'}
              </CardTitle>
              <DollarSign className="w-5 h-5 text-green-600" />
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold text-gray-900">
              ${(projects.reduce((sum, p) => sum + p.currentRaise, 0) / 1000).toFixed(0)}K
            </p>
          </CardContent>
        </Card>
      </div>

      {/* 项目列表 */}
      <div className="space-y-4">
        {projects.map((project) => (
          <Card key={project.id} className="hover:shadow-lg transition-shadow">
            <CardContent className="p-6">
              <div className="flex items-start justify-between">
                <div className="flex items-start space-x-4 flex-1">
                  {/* 项目图标 */}
                  <div className="w-16 h-16 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-2xl flex items-center justify-center shadow-lg">
                    <span className="text-white font-black text-lg">
                      {project.symbol.slice(0, 3)}
                    </span>
                  </div>

                  {/* 项目信息 */}
                  <div className="flex-1">
                    <div className="flex items-center space-x-2 mb-2">
                      <h3 className="text-xl font-bold text-gray-900">
                        {project.name}
                      </h3>
                      {project.isVerified && (
                        <Badge variant="default" className="bg-blue-600">
                          <Shield className="w-3 h-3 mr-1" />
                          {isZh ? '已验证' : 'Verified'}
                        </Badge>
                      )}
                    </div>
                    <p className="text-gray-600 mb-4">{project.description}</p>

                    {/* 进度条 */}
                    <div className="mb-4">
                      <div className="flex items-center justify-between text-sm text-gray-600 mb-2">
                        <span className="font-semibold">
                          {((project.currentRaise / project.targetRaise) * 100).toFixed(1)}%
                        </span>
                        <span className="text-gray-500">
                          ${project.currentRaise.toLocaleString()} / ${project.targetRaise.toLocaleString()}
                        </span>
                      </div>
                      <div className="w-full bg-gray-200 rounded-full h-2">
                        <div 
                          className="bg-gradient-to-r from-blue-500 to-indigo-600 h-2 rounded-full transition-all"
                          style={{ width: `${(project.currentRaise / project.targetRaise) * 100}%` }}
                        />
                      </div>
                    </div>

                    {/* 统计信息 */}
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
                      <div className="flex items-center space-x-2">
                        <TrendingUp className="w-4 h-4 text-green-600" />
                        <div>
                          <p className="text-xs text-gray-500">{isZh ? '价格' : 'Price'}</p>
                          <p className="text-sm font-semibold">${project.price}</p>
                        </div>
                      </div>
                      <div className="flex items-center space-x-2">
                        <Users className="w-4 h-4 text-blue-600" />
                        <div>
                          <p className="text-xs text-gray-500">{isZh ? '参与者' : 'Participants'}</p>
                          <p className="text-sm font-semibold">{project.participants}</p>
                        </div>
                      </div>
                      <div className="flex items-center space-x-2">
                        <Clock className="w-4 h-4 text-orange-600" />
                        <div>
                          <p className="text-xs text-gray-500">{isZh ? '状态' : 'Status'}</p>
                          <p className="text-sm font-semibold">
                            {project.status === 'live' && (isZh ? '进行中' : 'Live')}
                            {project.status === 'upcoming' && (isZh ? '即将开始' : 'Upcoming')}
                            {project.status === 'ended' && (isZh ? '已结束' : 'Ended')}
                          </p>
                        </div>
                      </div>
                      <div className="flex items-center space-x-2">
                        <BarChart3 className="w-4 h-4 text-purple-600" />
                        <div>
                          <p className="text-xs text-gray-500">{isZh ? '类别' : 'Category'}</p>
                          <p className="text-sm font-semibold">{project.category}</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  {/* 操作按钮 */}
                  <div className="flex flex-col space-y-2 ml-4">
                    {project.status === 'live' && (
                      <Button 
                        onClick={() => handleParticipate(project.id, 100)}
                        disabled={participatingProjectId === project.id}
                        className="bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700"
                      >
                        {participatingProjectId === project.id ? (
                          <div className="flex items-center space-x-2">
                            <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin" />
                            <span>{isZh ? '参与中...' : 'Participating...'}</span>
                          </div>
                        ) : (
                          <>
                            <Star className="w-4 h-4 mr-2" />
                            {isZh ? '参与' : 'Participate'}
                          </>
                        )}
                      </Button>
                    )}
                    <Button 
                      variant="outline"
                      className="border-blue-600 text-blue-600 hover:bg-blue-50"
                    >
                      <ArrowUpRight className="w-4 h-4 mr-2" />
                      {isZh ? '查看详情' : 'View Details'}
                    </Button>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
};

export default VertexLBAProjects;




