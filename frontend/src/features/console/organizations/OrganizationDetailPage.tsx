import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import {
  ArrowLeft,
  Building2,
  Users,
  Briefcase,
  Settings,
  Globe,
  Calendar,
  Shield,
  Crown,
  UserPlus,
  Edit,
  Trash2
} from 'lucide-react';
import { useLanguage } from '../../../context/LanguageContext';
import { Button } from '../../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Badge } from '../../../components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { usePageEnhancement } from '../../../hooks/usePageEnhancement';
import { PageSkeleton } from '../../../components/ui/skeleton-extended';
import { apiClient } from '../../../services/api-simple';
import { useToast } from '@/hooks/use-toast';

interface Organization {
  id: string;
  name: string;
  description: string;
  logo?: string;
  website?: string;
  memberCount: number;
  projectCount: number;
  role: 'owner' | 'admin' | 'member';
  isVerified: boolean;
  createdAt: string;
}

export function OrganizationDetailPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { toast } = useToast();
  const { id } = useParams<{ id: string }>();
  const [error, setError] = useState<string | null>(null);

  const { data: organization, isLoading, refresh } = usePageEnhancement<Organization>({
    fetchData: async () => {
      try {
        const response = await apiClient.request({
          method: 'GET',
          url: `/api/v1/organizations/${id}`
        });
        return response.data;
      } catch (err) {
        console.error('获取组织详情失败:', err);
        setError(err instanceof Error ? err.message : '获取组织详情失败');
        throw err;
      }
    }
  });

  const handleDelete = async () => {
    if (!confirm(isZh ? '确定要删除这个组织吗？此操作不可撤销。' : 'Are you sure you want to delete this organization? This action cannot be undone.')) {
      return;
    }

    try {
      await apiClient.request({
        method: 'DELETE',
        url: `/api/v1/organizations/${id}`
      });

      toast({
        title: isZh ? '成功' : 'Success',
        description: isZh ? '组织已删除' : 'Organization deleted successfully'
      });

      navigation.replace('/console/organizations');
    } catch (err) {
      console.error('删除组织失败:', err);
      toast({
        title: isZh ? '错误' : 'Error',
        description: err instanceof Error ? err.message : (isZh ? '删除组织失败' : 'Failed to delete organization'),
        variant: 'destructive'
      });
    }
  };

  if (isLoading) {
    return <PageSkeleton />;
  }

  if (error || !organization) {
    return (
      <div className="min-h-screen bg-gray-50 p-6">
        <div className="max-w-7xl mx-auto">
          <div className="text-center text-red-600">
            <p>{error || (isZh ? '组织不存在' : 'Organization not found')}</p>
            <Button
              onClick={() => navigate('/console/organizations')}
              className="mt-4"
            >
              {isZh ? '返回组织列表' : 'Back to Organizations'}
            </Button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="space-y-6">
        {/* 返回按钮 */}
        <Button
          variant="ghost"
          onClick={() => navigate('/console/organizations')}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="w-4 h-4" />
          {isZh ? '返回组织列表' : 'Back to Organizations'}
        </Button>

        {/* 组织头部 */}
        <Card>
          <CardContent className="p-6">
            <div className="flex items-start justify-between">
              <div className="flex items-center gap-4">
                {organization.logo ? (
                  <img
                    src={organization.logo}
                    alt={organization.name}
                    className="w-20 h-20 rounded-lg object-cover"
                  />
                ) : (
                  <div className="w-20 h-20 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                    <Building2 className="w-10 h-10 text-white" />
                  </div>
                )}
                <div>
                  <div className="flex items-center gap-3">
                    <h1 className="text-3xl font-bold text-gray-900">{organization.name}</h1>
                    {organization.isVerified && (
                      <Badge variant="default">
                        {isZh ? '已认证' : 'Verified'}
                      </Badge>
                    )}
                    {organization.role === 'owner' && (
                      <Badge variant="secondary">
                        <Crown className="w-3 h-3 mr-1" />
                        {isZh ? '所有者' : 'Owner'}
                      </Badge>
                    )}
                    {organization.role === 'admin' && (
                      <Badge variant="secondary">
                        <Shield className="w-3 h-3 mr-1" />
                        {isZh ? '管理员' : 'Admin'}
                      </Badge>
                    )}
                  </div>
                  <p className="text-gray-600 mt-2">{organization.description || (isZh ? '暂无描述' : 'No description')}</p>
                  <div className="flex items-center gap-4 mt-3 text-sm text-gray-500">
                    {organization.website && (
                      <a
                        href={organization.website}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="flex items-center gap-1 hover:text-blue-600"
                      >
                        <Globe className="w-4 h-4" />
                        {organization.website}
                      </a>
                    )}
                    <div className="flex items-center gap-1">
                      <Calendar className="w-4 h-4" />
                      {isZh ? '创建于' : 'Created'} {new Date(organization.createdAt).toLocaleDateString()}
                    </div>
                  </div>
                </div>
              </div>
              <div className="flex gap-2">
                {(organization.role === 'owner' || organization.role === 'admin') && (
                  <>
                    <Button
                      variant="outline"
                      onClick={() => navigation.push(`/console/organizations/${id}/settings`)}
                    >
                      <Settings className="w-4 h-4 mr-2" />
                      {isZh ? '设置' : 'Settings'}
                    </Button>
                    {organization.role === 'owner' && (
                      <Button
                        variant="destructive"
                        onClick={handleDelete}
                      >
                        <Trash2 className="w-4 h-4 mr-2" />
                        {isZh ? '删除' : 'Delete'}
                      </Button>
                    )}
                  </>
                )}
              </div>
            </div>

            {/* 统计信息 */}
            <div className="grid grid-cols-3 gap-4 mt-6 pt-6 border-t">
              <div className="text-center">
                <div className="flex items-center justify-center gap-2 text-gray-600 mb-1">
                  <Users className="w-4 h-4" />
                  <span className="text-sm">{isZh ? '成员' : 'Members'}</span>
                </div>
                <div className="text-2xl font-bold text-gray-900">{organization.memberCount}</div>
              </div>
              <div className="text-center">
                <div className="flex items-center justify-center gap-2 text-gray-600 mb-1">
                  <Briefcase className="w-4 h-4" />
                  <span className="text-sm">{isZh ? '项目' : 'Projects'}</span>
                </div>
                <div className="text-2xl font-bold text-gray-900">{organization.projectCount}</div>
              </div>
              <div className="text-center">
                <div className="flex items-center justify-center gap-2 text-gray-600 mb-1">
                  <Shield className="w-4 h-4" />
                  <span className="text-sm">{isZh ? '角色' : 'Role'}</span>
                </div>
                <div className="text-2xl font-bold text-gray-900 capitalize">{organization.role}</div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 标签页 */}
        <Tabs defaultValue="overview" className="space-y-6">
          <TabsList>
            <TabsTrigger value="overview">{isZh ? '概览' : 'Overview'}</TabsTrigger>
            <TabsTrigger value="members">{isZh ? '成员' : 'Members'}</TabsTrigger>
            <TabsTrigger value="projects">{isZh ? '项目' : 'Projects'}</TabsTrigger>
          </TabsList>

          <TabsContent value="overview">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '组织概览' : 'Organization Overview'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div>
                    <h3 className="font-semibold text-gray-900 mb-2">{isZh ? '描述' : 'Description'}</h3>
                    <p className="text-gray-600">{organization.description || (isZh ? '暂无描述' : 'No description')}</p>
                  </div>
                  <div>
                    <h3 className="font-semibold text-gray-900 mb-2">{isZh ? '快速操作' : 'Quick Actions'}</h3>
                    <div className="flex gap-3">
                      <Button
                        variant="outline"
                        onClick={() => navigation.push(`/console/organizations/${id}/members`)}
                      >
                        <UserPlus className="w-4 h-4 mr-2" />
                        {isZh ? '管理成员' : 'Manage Members'}
                      </Button>
                      <Button
                        variant="outline"
                        onClick={() => navigation.push(`/console/projects?org=${id}`)}
                      >
                        <Briefcase className="w-4 h-4 mr-2" />
                        {isZh ? '查看项目' : 'View Projects'}
                      </Button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="members">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '成员管理' : 'Member Management'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="text-center py-8">
                  <Users className="w-16 h-16 mx-auto text-gray-400 mb-4" />
                  <p className="text-gray-600 mb-4">
                    {isZh ? '成员管理功能即将推出' : 'Member management coming soon'}
                  </p>
                  <Button onClick={() => navigate(`/console/organizations/${id}/members`)}>
                    {isZh ? '前往成员页面' : 'Go to Members Page'}
                  </Button>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="projects">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '项目列表' : 'Projects'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="text-center py-8">
                  <Briefcase className="w-16 h-16 mx-auto text-gray-400 mb-4" />
                  <p className="text-gray-600 mb-4">
                    {isZh ? '项目列表功能即将推出' : 'Projects list coming soon'}
                  </p>
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

export default OrganizationDetailPage;
