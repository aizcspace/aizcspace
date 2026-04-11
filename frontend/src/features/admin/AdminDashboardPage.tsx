import { useState, useEffect } from 'react';
import {
  Users,
  DollarSign,
  TrendingUp,
  Activity,
  AlertTriangle,
  CheckCircle,
  Clock,
  RefreshCw,
  Database,
  Server,
  Shield,
  Target,
  ArrowUp,
  Plus,
} from 'lucide-react';
import { useQuery } from '@tanstack/react-query';

import { Alert, AlertDescription } from '../../components/ui/alert';
import { Badge } from '../../components/ui/badge';
import { Button } from '../../components/ui/button';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '../../components/ui/card';
import { Progress } from '../../components/ui/progress';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/tabs';
import { useLanguage } from '../../context/LanguageContext';
import { apiClient } from '../../services/api-simple';
import { adminApi } from '../../services/adminApi';
import { Link } from 'react-router-dom';
import { useToast } from '@/hooks/use-toast';

export function AdminDashboardPage() {
  const { isZh } = useLanguage();

  // 状态管理
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [timeRange, setTimeRange] = useState('7d');
  const [activeTab, setActiveTab] = useState('overview');
  // 待审核项目（真实数据）
  const [pendingProjects, setPendingProjects] = useState<any[]>([]);
  const [pendingLoading, setPendingLoading] = useState(false);
  const [approvingId, setApprovingId] = useState<string | null>(null);
  const [rejectingId, setRejectingId] = useState<string | null>(null);

  // 获取仪表板数据
  const { data: overviewData, isLoading: overviewLoading, refetch: refetchOverview } = useQuery({
    queryKey: ['admin-dashboard-overview'],
    queryFn: () => adminApi.dashboard.getOverview(),
  });

  const { data: recentActivityData, isLoading: activityLoading } = useQuery({
    queryKey: ['admin-dashboard-recent-activity'],
    queryFn: () => adminApi.dashboard.getRecentActivity(),
  });

  const { data: healthData } = useQuery({
    queryKey: ['admin-dashboard-health'],
    queryFn: () => adminApi.dashboard.getHealth(),
  });

  // 获取热门项目（暂时注释，API可能不存在）
  // const { data: topProjectsData, isLoading: topProjectsLoading } = useQuery({
  //   queryKey: ['admin-dashboard-top-projects'],
  //   queryFn: () => adminApi.dashboard.getTopProjects({ limit: 3 }),
  // });
  const topProjectsData: any = { projects: [] };
  const topProjectsLoading = false;

  // 从API数据中提取统计信息 (后端返回 snake_case, 映射到前端使用的字段)
  const stats = overviewData?.stats || {
    total_users: 0,
    new_users: 0,
    total_projects: 0,
    active_projects: 0,
    total_staking: 0,
  };

  // 系统健康状态 (后端返回简单状态，非指标)
  const healthStatus = healthData || {
    status: 'unknown',
    database: false,
    timestamp: 0,
  };

  // 最近活动 (后端返回 activities 数组，字段为 snake_case)
  const recentActivities = recentActivityData?.activities || [];
  const topProjects = topProjectsData?.projects || [];

  // 加载待审项目
  useEffect(() => {
    const loadPending = async () => {
      try {
        setPendingLoading(true);
        const res: any = await adminApi.projects.listPending({ page: 1, limit: 5 });
        setPendingProjects(res?.data?.items || []);
      } finally {
        setPendingLoading(false);
      }
    };
    loadPending();
  }, [timeRange]);

  const handleRefresh = async () => {
    setRefreshing(true);
    await Promise.all([
      refetchOverview(),
      adminApi.projects.listPending({ page: 1, limit: 5 }).then((res: any) => {
        setPendingProjects(res?.data?.items || []);
      }),
    ]);
    setRefreshing(false);
  };

  const isLoading = overviewLoading || activityLoading || topProjectsLoading;

  const reloadPending = async () => {
    try {
      setPendingLoading(true);
      const res: any = await adminApi.projects.listPending({ page: 1, limit: 5 });
      setPendingProjects(res?.data?.items || []);
    } finally { setPendingLoading(false); }
  };

  const approve = async (id: string, force = false) => {
    try {
      setApprovingId(id);
      if (force) await adminApi.projects.forceApprove(id); else await adminApi.projects.approve(id);
      await reloadPending();
    } finally { setApprovingId(null); }
  };

  const reject = async (id: string) => {
    const reason = prompt(isZh ? '请输入驳回原因（可留空）' : 'Reject reason (optional)') || '';
    try {
      setRejectingId(id);
      await adminApi.projects.reject(id, reason);
      await reloadPending();
    } finally { setRejectingId(null); }
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('zh-CN', {
      style: 'currency',
      currency: 'CNY',
      minimumFractionDigits: 0,
    }).format(amount);
  };

  if (isLoading && !overviewData) {
    if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
          <p className="text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">
            {isZh ? '管理员仪表板' : 'Admin Dashboard'}
          </h1>
          <p className="text-gray-600 mt-1">
            {isZh ? '系统概览和关键指标监控' : 'System overview and key metrics monitoring'}
          </p>
        </div>
        <div className="flex items-center space-x-3">
          <Select value={timeRange} onValueChange={setTimeRange}>
            <SelectTrigger className="w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="24h">{isZh ? '24小时' : '24h'}</SelectItem>
              <SelectItem value="7d">{isZh ? '7天' : '7d'}</SelectItem>
              <SelectItem value="30d">{isZh ? '30天' : '30d'}</SelectItem>
              <SelectItem value="90d">{isZh ? '90天' : '90d'}</SelectItem>
            </SelectContent>
          </Select>
          <Button
            variant="outline"
            size="sm"
            onClick={handleRefresh}
            disabled={refreshing}
          >
            <RefreshCw className={`w-4 h-4 mr-2 ${refreshing ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
        </div>
      </div>

      {/* 系统状态警告 */}
      <Alert className="border-orange-200 bg-orange-50">
        <AlertTriangle className="h-4 w-4 text-orange-600" />
        <AlertDescription className="text-orange-800">
          {isZh 
            ? '系统将在今晚 2:00-4:00 进行维护，预计影响时间 2 小时'
            : 'System maintenance scheduled tonight 2:00-4:00, expected downtime 2 hours'
          }
        </AlertDescription>
      </Alert>

      {/* 关键指标卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <Card>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '总用户数' : 'Total Users'}
                </p>
                <p className="text-2xl font-bold text-gray-900">{(stats.total_users || 0).toLocaleString()}</p>
                <p className="text-xs text-green-600 flex items-center mt-1">
                  <ArrowUp className="w-3 h-3 mr-1" />
                  +{(stats.new_users || 0)} {isZh ? '新增' : 'new'}
                </p>
              </div>
              <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
                <Users className="w-6 h-6 text-blue-600" />
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '活跃项目' : 'Active Projects'}
                </p>
                <p className="text-2xl font-bold text-gray-900">{stats.active_projects || 0}</p>
                <p className="text-xs text-green-600 flex items-center mt-1">
                  <ArrowUp className="w-3 h-3 mr-1" />
                  {stats.total_projects || 0} {isZh ? '总计' : 'total'}
                </p>
              </div>
              <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <Target className="w-6 h-6 text-green-600" />
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '总质押' : 'Total Staking'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {(stats.total_staking || 0).toLocaleString()}
                </p>
                <p className="text-xs text-green-600 flex items-center mt-1">
                  <ArrowUp className="w-3 h-3 mr-1" />
                  AIZC
                </p>
              </div>
              <div className="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
                <DollarSign className="w-6 h-6 text-purple-600" />
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '系统状态' : 'System Status'}
                </p>
                <p className="text-2xl font-bold text-gray-900">{healthStatus.status === 'healthy' ? (isZh ? '健康' : 'Healthy') : (isZh ? '异常' : 'Unhealthy')}</p>
                <p className="text-xs text-green-600 flex items-center mt-1">
                  <CheckCircle className="w-3 h-3 mr-1" />
                  DB: {healthStatus.database ? (isZh ? '正常' : 'OK') : (isZh ? '异常' : 'Down')}
                </p>
              </div>
              <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <Activity className="w-6 h-6 text-green-600" />
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 主要内容区域 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-6">
        <TabsList className="grid w-full grid-cols-4">
          <TabsTrigger value="overview">{isZh ? '概览' : 'Overview'}</TabsTrigger>
          <TabsTrigger value="projects">{isZh ? '项目' : 'Projects'}</TabsTrigger>
          <TabsTrigger value="users">{isZh ? '用户' : 'Users'}</TabsTrigger>
          <TabsTrigger value="system">{isZh ? '系统' : 'System'}</TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="space-y-6">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* 系统健康状态 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center">
                  <Server className="w-5 h-5 mr-2" />
                  {isZh ? '系统健康' : 'System Health'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <span className="text-sm">{isZh ? '整体状态' : 'Overall Status'}</span>
                  <Badge variant={healthStatus.status === 'healthy' ? 'default' : 'destructive'}>
                    {healthStatus.status === 'healthy' ? (isZh ? '健康' : 'Healthy') : (isZh ? '异常' : 'Unhealthy')}
                  </Badge>
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <span className="text-sm">{isZh ? '数据库' : 'Database'}</span>
                  <Badge variant={healthStatus.database ? 'default' : 'destructive'}>
                    {healthStatus.database ? (isZh ? '正常' : 'Normal') : (isZh ? '异常' : 'Down')}
                  </Badge>
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <span className="text-sm">{isZh ? '检查时间' : 'Last Check'}</span>
                  <span className="text-sm text-gray-600">
                    {healthStatus.timestamp ? new Date(healthStatus.timestamp * 1000).toLocaleString() : '-'}
                  </span>
                </div>
              </CardContent>
            </Card>

            {/* 最近活动 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center">
                  <Clock className="w-5 h-5 mr-2" />
                  {isZh ? '最近活动' : 'Recent Activities'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {recentActivities.length === 0 ? (
                    <div className="text-gray-500 text-sm">{isZh ? '暂无活动' : 'No recent activity'}</div>
                  ) : (
                    recentActivities.map((activity: any) => (
                      <div key={activity.id} className="flex items-start space-x-3">
                        <div className={`w-2 h-2 rounded-full mt-2 ${
                          activity.action?.includes('CREATE') ? 'bg-green-500' :
                          activity.action?.includes('DELETE') ? 'bg-red-500' :
                          activity.action?.includes('UPDATE') ? 'bg-yellow-500' :
                          'bg-blue-500'
                        }`} />
                        <div className="flex-1 min-w-0">
                          <p className="text-sm text-gray-900">
                            {activity.action || '-'} {activity.target ? `→ ${activity.target}` : ''}
                          </p>
                          <p className="text-xs text-gray-500">
                            {activity.admin_id || '-'} · {activity.created_at ? new Date(activity.created_at).toLocaleString() : '-'}
                          </p>
                          {activity.detail && (
                            <p className="text-xs text-gray-400 truncate">{String(activity.detail).substring(0, 50)}</p>
                          )}
                        </div>
                      </div>
                    ))
                  )}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 项目审核（真实数据，Top 5） */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span>{isZh ? '项目审核（待处理）' : 'Project Review (Pending)'}</span>
                <div className="flex items-center gap-2">
                  <Button variant="outline" size="sm" onClick={reloadPending} disabled={pendingLoading}>
                    <RefreshCw className={`w-4 h-4 mr-2 ${pendingLoading ? 'animate-spin' : ''}`} />
                    {isZh ? '刷新' : 'Refresh'}
                  </Button>
                  <Button asChild variant="outline" size="sm">
                    <Link to="/admin/tenants?view=reviews">{isZh ? '查看全部' : 'View all'}</Link>
                  </Button>
                </div>
              </CardTitle>
            </CardHeader>
            <CardContent>
              {pendingLoading ? (
                <div className="text-gray-500">{isZh ? '加载中…' : 'Loading…'}</div>
              ) : (
                <div className="space-y-3">
                  {pendingProjects.map((p: any) => (
                    <div key={p.id} className="flex items-center justify-between p-3 border rounded-lg">
                      <div className="min-w-0">
                        <div className="font-medium text-gray-900 truncate">{p.name} <span className="ml-2 text-xs text-gray-500">{p.visibility || 'private'}</span></div>
                        <div className="text-xs text-gray-500 truncate">{p.gitlab_repo_url || '-'}</div>
                        <div className="text-xs text-gray-500 truncate">{p.owner_email || '-'} · {p.created_at ? new Date(p.created_at).toLocaleString() : ''}</div>
                        <div className="mt-1"><StakingBadge ownerUserId={p.owner_user_id} /></div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Button size="sm" variant="outline" onClick={() => approve(p.id)} disabled={approvingId===p.id}>
                          {approvingId===p.id ? (isZh ? '通过中…' : 'Approving…') : (isZh ? '通过' : 'Approve')}
                        </Button>
                        <Button size="sm" variant="outline" onClick={() => approve(p.id, true)} disabled={approvingId===p.id}>
                          {isZh ? '强制通过' : 'Force'}
                        </Button>
                        <Button size="sm" variant="outline" onClick={() => reject(p.id)} disabled={rejectingId===p.id}>
                          {rejectingId===p.id ? (isZh ? '驳回中…' : 'Rejecting…') : (isZh ? '驳回' : 'Reject')}
                        </Button>
                      </div>
                    </div>
                  ))}
                  {pendingProjects.length === 0 && (
                    <div className="text-gray-500">{isZh ? '暂无待审项目' : 'No pending projects'}</div>
                  )}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="projects" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span className="flex items-center">
                  <Target className="w-5 h-5 mr-2" />
                  {isZh ? '热门项目' : 'Top Projects'}
                </span>
                <Button variant="outline" size="sm">
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '新建项目' : 'New Project'}
                </Button>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {topProjectsLoading ? (
                  <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                    <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                    {isZh ? '加载中...' : 'Loading...'}
                  </div>
                ) : topProjects.length === 0 ? (
                  <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                    {isZh ? '暂无热门项目' : 'No top projects'}
                  </div>
                ) : (
                  topProjects.map((project: any) => (
                    <div key={project.id || project.projectId} className="flex items-center justify-between p-4 border rounded-lg hover:bg-gray-50">
                      <div className="flex items-center space-x-4">
                        <div className={`w-12 h-12 bg-gradient-to-r ${project.color || 'from-blue-500 to-cyan-500'} rounded-lg flex items-center justify-center`}>
                          <Target className="w-6 h-6 text-white" />
                        </div>
                        <div>
                          <h3 className="font-medium text-gray-900">{project.name || project.title || '-'}</h3>
                          <p className="text-sm text-gray-500">
                            {isZh ? '团队' : 'Team'}: {project.team || project.memberCount || 0} {isZh ? '人' : 'members'} · 
                            {isZh ? '融资' : 'Funding'}: {formatCurrency(project.funding || project.fundingAmount || 0)}
                          </p>
                        </div>
                      </div>
                      <div className="flex items-center space-x-4">
                        <div className="text-right">
                          <div className="text-sm font-medium text-gray-900">{project.progress || 0}%</div>
                          <div className="w-20">
                            <Progress value={project.progress || 0} className="h-2" />
                          </div>
                        </div>
                        <Badge variant={project.status === 'active' ? 'default' : project.status === 'completed' ? 'secondary' : 'outline'}>
                          {project.status === 'active' ? (isZh ? '进行中' : 'Active') :
                           project.status === 'completed' ? (isZh ? '已完成' : 'Completed') :
                           isZh ? '测试中' : 'Testing'}
                        </Badge>
                      </div>
                    </div>
                  ))
                )}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="users" className="space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <Card>
              <CardContent className="p-6 text-center">
                <Users className="w-12 h-12 text-blue-600 mx-auto mb-4" />
                <div className="text-2xl font-bold text-gray-900">{stats.total_users || 0}</div>
                <div className="text-sm text-gray-600">{isZh ? '总用户数' : 'Total Users'}</div>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="p-6 text-center">
                <Activity className="w-12 h-12 text-green-600 mx-auto mb-4" />
                <div className="text-2xl font-bold text-gray-900">{stats.new_users || 0}</div>
                <div className="text-sm text-gray-600">{isZh ? '新增用户' : 'New Users'}</div>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="p-6 text-center">
                <TrendingUp className="w-12 h-12 text-purple-600 mx-auto mb-4" />
                <div className="text-2xl font-bold text-gray-900">+{(stats.new_users || 0)}</div>
                <div className="text-sm text-gray-600">{isZh ? '本期新增' : 'Period Growth'}</div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="system" className="space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center">
                  <Shield className="w-5 h-5 mr-2" />
                  {isZh ? '安全状态' : 'Security Status'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '防火墙状态' : 'Firewall Status'}</span>
                    <Badge variant="secondary" className="bg-green-100 text-green-700">
                      <CheckCircle className="w-3 h-3 mr-1" />
                      {isZh ? '正常' : 'Normal'}
                    </Badge>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? 'SSL证书' : 'SSL Certificate'}</span>
                    <Badge variant="secondary" className="bg-green-100 text-green-700">
                      <CheckCircle className="w-3 h-3 mr-1" />
                      {isZh ? '有效' : 'Valid'}
                    </Badge>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '入侵检测' : 'Intrusion Detection'}</span>
                    <Badge variant="secondary" className="bg-green-100 text-green-700">
                      <CheckCircle className="w-3 h-3 mr-1" />
                      {isZh ? '正常' : 'Normal'}
                    </Badge>
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="flex items-center">
                  <Database className="w-5 h-5 mr-2" />
                  {isZh ? '数据库状态' : 'Database Status'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '主数据库' : 'Primary DB'}</span>
                    <Badge variant={healthStatus.database ? 'secondary' : 'destructive'} className={healthStatus.database ? 'bg-green-100 text-green-700' : ''}>
                      <CheckCircle className="w-3 h-3 mr-1" />
                      {healthStatus.database ? (isZh ? '在线' : 'Online') : (isZh ? '异常' : 'Down')}
                    </Badge>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '检查时间' : 'Last Check'}</span>
                    <span className="text-sm font-medium">
                      {healthStatus.timestamp ? new Date(healthStatus.timestamp * 1000).toLocaleString() : '-'}
                    </span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '连接数' : 'Connections'}</span>
                    <span className="text-sm font-medium">156/1000</span>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}

function StakingBadge({ ownerUserId }: { ownerUserId?: string }){
  const { isZh } = useLanguage();
  const [text, setText] = useState<string>('--');
  useEffect(()=>{
    let cancelled = false;
    const run = async () => {
      if (!ownerUserId) return;
      try {
        const res: any = await adminApi.projects.getUserStaking(ownerUserId);
        const human = res?.data?.staking_amount_human ?? res?.data?.staking_amount;
        if (!cancelled) setText(human != null ? String(human) : '--');
      } catch { if (!cancelled) setText('--'); }
    };
    run();
    return () => { cancelled = true; };
  }, [ownerUserId]);
  return (
    <Badge variant="outline" className="text-[10px]">{isZh?'质押':'Stake'}: {text}</Badge>
  );
}