import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Building2,
  Search,
  Filter,
  Plus,
  MoreHorizontal,
  Edit,
  Trash2,
  Eye,
  Target,
  TrendingUp,
  Users,
  MapPin,
  DollarSign,
  Star,
  Clock,
  CheckCircle,
  Play,
  Pause,
  Square,
  BarChart3,
  RefreshCw,
} from 'lucide-react';

import { Badge } from '../../components/ui/badge';
import { Button } from '../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Input } from '../../components/ui/input';
import { Progress } from '../../components/ui/progress';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export function AdminProjectsPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [searchTerm, setSearchTerm] = useState('');
  const [pageError] = useState<string | null>(null);
  const [statusFilter, setStatusFilter] = useState('all');
  const [categoryFilter, setCategoryFilter] = useState('all');
  const [page, setPage] = useState(1);
  const pageSize = 20;

  // 获取组织/项目列表
  const { data: orgsData, isLoading, error, refetch } = useQuery({
    queryKey: ['admin-organizations', page, pageSize, statusFilter],
    queryFn: () => adminApi.organizations.list({
      status: statusFilter !== 'all' ? statusFilter : undefined,
      page,
      limit: pageSize,
    }),
  });

  // 更新项目状态
  useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) => 
      adminApi.organizations.updateStatus(id, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-organizations'] });
    },
  });

  const projects = orgsData?.organizations || orgsData?.projects || [];
  const total = orgsData?.total || 0;

  // 计算统计数据
  const stats = {
    total: total || projects.length,
    active: projects.filter((p: any) => p.status === 'active' || p.status === 'approved').length,
    totalFunding: projects.reduce((sum: number, p: any) => sum + (p.funding || 0), 0),
    avgProgress: projects.length > 0
      ? Math.round(projects.reduce((sum: number, p: any) => sum + (p.progress || 0), 0) / projects.length)
      : 0,
  };

  // 模拟项目数据（作为fallback - 当前未使用）
  // 模拟项目数据（作为fallback - 当前未使用）
  /*
  const _mockProjects = [
    {
      id: 1,
      name: 'AI智能客服系统',
      description: '基于大语言模型的智能客服解决方案',
      category: 'AI应用',
      status: 'active',
      progress: 75,
      funding: 2500000,
      team: 12,
      startDate: '2024-01-01',
      endDate: '2024-06-30',
      owner: '张三',
      location: '北京',
      color: 'from-blue-500 to-cyan-500',
      tags: ['AI', '客服', 'NLP'],
      investors: 8,
      rating: 4.8,
    },
    {
      id: 2,
      name: '区块链供应链管理',
      description: '利用区块链技术实现供应链透明化',
      category: '区块链',
      status: 'completed',
      progress: 100,
      funding: 5200000,
      team: 18,
      startDate: '2023-08-01',
      endDate: '2024-01-31',
      owner: '李四',
      location: '上海',
      color: 'from-green-500 to-emerald-500',
      tags: ['区块链', '供应链', '透明化'],
      investors: 15,
      rating: 4.9,
    },
    {
      id: 3,
      name: '智能医疗诊断平台',
      description: '结合医学影像和AI算法提供诊断辅助',
      category: '医疗AI',
      status: 'testing',
      progress: 60,
      funding: 8100000,
      team: 25,
      startDate: '2024-02-01',
      endDate: '2024-08-31',
      owner: '王五',
      location: '深圳',
      color: 'from-purple-500 to-pink-500',
      tags: ['医疗', 'AI', '诊断'],
      investors: 22,
      rating: 4.7,
    },
    {
      id: 4,
      name: '智能交通管理系统',
      description: '基于IoT和AI的城市交通优化方案',
      category: '智慧城市',
      status: 'pending',
      progress: 30,
      funding: 1800000,
      team: 8,
      startDate: '2024-03-01',
      endDate: '2024-12-31',
      owner: '赵六',
      location: '广州',
      color: 'from-orange-500 to-red-500',
      tags: ['交通', 'IoT', '智慧城市'],
      investors: 5,
      rating: 4.5,
    },
  ];
  */

  // 过滤项目
  const filteredProjects = projects.filter((project: any) => {
    const matchesSearch = !searchTerm || 
      (project.name && project.name.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (project.description && project.description.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (project.category && project.category.toLowerCase().includes(searchTerm.toLowerCase()));
    const matchesStatus = statusFilter === 'all' || project.status === statusFilter;
    const matchesCategory = categoryFilter === 'all' || !categoryFilter || 
      (project.category && project.category === categoryFilter);
    return matchesSearch && matchesStatus && matchesCategory;
  });

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center text-red-600">
          <p>{error instanceof Error ? error.message : String(error)}</p>
        </div>
      </div>
    );
  }

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'active':
        return (
          <Badge variant="secondary" className="bg-green-100 text-green-700">
            <Play className="w-3 h-3 mr-1" />
            {isZh ? '进行中' : 'Active'}
          </Badge>
        );
      case 'completed':
        return (
          <Badge variant="secondary" className="bg-blue-100 text-blue-700">
            <CheckCircle className="w-3 h-3 mr-1" />
            {isZh ? '已完成' : 'Completed'}
          </Badge>
        );
      case 'testing':
        return (
          <Badge variant="secondary" className="bg-yellow-100 text-yellow-700">
            <Clock className="w-3 h-3 mr-1" />
            {isZh ? '测试中' : 'Testing'}
          </Badge>
        );
      case 'pending':
        return (
          <Badge variant="secondary" className="bg-gray-100 text-gray-700">
            <Pause className="w-3 h-3 mr-1" />
            {isZh ? '待审核' : 'Pending'}
          </Badge>
        );
      case 'paused':
        return (
          <Badge variant="secondary" className="bg-red-100 text-red-700">
            <Square className="w-3 h-3 mr-1" />
            {isZh ? '已暂停' : 'Paused'}
          </Badge>
        );
      default:
        return null;
    }
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('zh-CN', {
      style: 'currency',
      currency: 'CNY',
      minimumFractionDigits: 0,
    }).format(amount);
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">
            {isZh ? '项目管理' : 'Project Management'}
          </h1>
          <p className="text-gray-600 mt-1">
            {isZh ? '管理系统项目和投资' : 'Manage system projects and investments'}
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={() => refetch()}>
            <RefreshCw className={`w-4 h-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
          <Button>
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '新建项目' : 'New Project'}
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
                <Building2 className="w-6 h-6 text-blue-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '总项目数' : 'Total Projects'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : stats.total}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <CheckCircle className="w-6 h-6 text-green-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '活跃项目' : 'Active Projects'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : stats.active}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
                <DollarSign className="w-6 h-6 text-purple-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '总融资额' : 'Total Funding'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : formatCurrency(stats.totalFunding)}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-orange-100 rounded-lg flex items-center justify-center">
                <TrendingUp className="w-6 h-6 text-orange-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '平均进度' : 'Avg Progress'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : `${stats.avgProgress}%`}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 搜索和筛选 */}
      <Card>
        <CardContent className="p-6">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="flex-1">
              <div className="relative">
                <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-400" />
                <Input
                  placeholder={isZh ? '搜索项目...' : 'Search projects...'}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="pl-10"
                />
              </div>
            </div>
            <div className="flex gap-2">
              <Select value={statusFilter} onValueChange={setStatusFilter}>
                <SelectTrigger className="w-32">
                  <SelectValue placeholder={isZh ? '状态' : 'Status'} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                  <SelectItem value="active">{isZh ? '进行中' : 'Active'}</SelectItem>
                  <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
                  <SelectItem value="testing">{isZh ? '测试中' : 'Testing'}</SelectItem>
                  <SelectItem value="pending">{isZh ? '待审核' : 'Pending'}</SelectItem>
                  <SelectItem value="paused">{isZh ? '已暂停' : 'Paused'}</SelectItem>
                </SelectContent>
              </Select>
              <Select value={categoryFilter} onValueChange={setCategoryFilter}>
                <SelectTrigger className="w-32">
                  <SelectValue placeholder={isZh ? '分类' : 'Category'} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                  <SelectItem value="AI应用">{isZh ? 'AI应用' : 'AI Application'}</SelectItem>
                  <SelectItem value="区块链">{isZh ? '区块链' : 'Blockchain'}</SelectItem>
                  <SelectItem value="医疗AI">{isZh ? '医疗AI' : 'Medical AI'}</SelectItem>
                  <SelectItem value="智慧城市">{isZh ? '智慧城市' : 'Smart City'}</SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline">
                <Filter className="w-4 h-4 mr-2" />
                {isZh ? '筛选' : 'Filter'}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 项目列表 */}
      {isLoading ? (
        <Card>
          <CardContent className="p-12 text-center">
            <RefreshCw className="w-8 h-8 animate-spin mx-auto mb-4 text-gray-400" />
            <p className="text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
          </CardContent>
        </Card>
      ) : error ? (
        <Card>
          <CardContent className="p-12 text-center">
            <p className="text-red-600">{isZh ? '加载失败，请重试' : 'Failed to load, please retry'}</p>
            <Button className="mt-4" onClick={() => refetch()}>
              {isZh ? '重试' : 'Retry'}
            </Button>
          </CardContent>
        </Card>
      ) : filteredProjects.length === 0 ? (
        <Card>
          <CardContent className="p-12 text-center">
            <p className="text-gray-500">{isZh ? '暂无项目数据' : 'No projects found'}</p>
          </CardContent>
        </Card>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-6">
          {filteredProjects.map((project: any) => (
          <Card key={project.id} className="hover:shadow-lg transition-shadow">
            <CardHeader className="pb-3">
              <div className="flex items-start justify-between">
                  <div className="flex items-center space-x-3">
                    <div className={`w-12 h-12 bg-gradient-to-r ${project.color || 'from-blue-500 to-cyan-500'} rounded-lg flex items-center justify-center`}>
                      <Target className="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <CardTitle className="text-lg">{project.name || project.title || '-'}</CardTitle>
                      <p className="text-sm text-gray-500">{project.category || project.type || '-'}</p>
                    </div>
                  </div>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button variant="ghost" className="h-8 w-8 p-0">
                      <MoreHorizontal className="h-4 w-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuLabel>{isZh ? '操作' : 'Actions'}</DropdownMenuLabel>
                    <DropdownMenuItem>
                      <Eye className="mr-2 h-4 w-4" />
                      {isZh ? '查看详情' : 'View Details'}
                    </DropdownMenuItem>
                    <DropdownMenuItem>
                      <Edit className="mr-2 h-4 w-4" />
                      {isZh ? '编辑' : 'Edit'}
                    </DropdownMenuItem>
                    <DropdownMenuItem>
                      <BarChart3 className="mr-2 h-4 w-4" />
                      {isZh ? '查看分析' : 'View Analytics'}
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem className="text-red-600">
                      <Trash2 className="mr-2 h-4 w-4" />
                      {isZh ? '删除项目' : 'Delete Project'}
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </CardHeader>
            <CardContent className="space-y-4">
              <p className="text-sm text-gray-600 line-clamp-2">{project.description || project.desc || '-'}</p>
              
              <div className="space-y-2">
                <div className="flex justify-between text-sm">
                  <span className="text-gray-600">{isZh ? '进度' : 'Progress'}</span>
                  <span className="font-medium">{project.progress || 0}%</span>
                </div>
                <Progress value={project.progress || 0} className="h-2" />
              </div>

              <div className="flex items-center justify-between text-sm">
                <div className="flex items-center text-gray-600">
                  <DollarSign className="w-4 h-4 mr-1" />
                  {formatCurrency(project.funding || 0)}
                </div>
                <div className="flex items-center text-gray-600">
                  <Users className="w-4 h-4 mr-1" />
                  {project.team || project.memberCount || 0} {isZh ? '人' : 'members'}
                </div>
              </div>

              <div className="flex items-center justify-between text-sm">
                <div className="flex items-center text-gray-600">
                  <MapPin className="w-4 h-4 mr-1" />
                  {project.location || project.region || '-'}
                </div>
                {project.rating && (
                  <div className="flex items-center text-gray-600">
                    <Star className="w-4 h-4 mr-1 text-yellow-500" />
                    {project.rating}
                  </div>
                )}
              </div>

              <div className="flex items-center justify-between">
                <div className="flex space-x-1">
                  {(project.tags || []).slice(0, 2).map((tag: string, index: number) => (
                    <Badge key={index} variant="outline" className="text-xs">
                      {tag}
                    </Badge>
                  ))}
                  {project.tags && project.tags.length > 2 && (
                    <Badge variant="outline" className="text-xs">
                      +{project.tags.length - 2}
                    </Badge>
                  )}
                </div>
                {getStatusBadge(project.status || 'pending')}
              </div>

              <div className="flex items-center justify-between text-xs text-gray-500">
                <span>{isZh ? '负责人' : 'Owner'}: {project.owner || project.ownerEmail || '-'}</span>
                <span>{isZh ? '截止' : 'Due'}: {project.endDate || project.deadline || '-'}</span>
              </div>
            </CardContent>
          </Card>
          ))}
        </div>
      )}
      
      {/* 分页 */}
      {!isLoading && filteredProjects.length > 0 && (
        <div className="flex items-center justify-end gap-2 mt-6 text-sm">
          <span className="text-gray-500">
            {isZh ? '共' : 'Total'} {total} {isZh ? '条' : 'items'} · {isZh ? '第' : 'Page'} {page}
          </span>
          <Button variant="outline" size="sm" onClick={() => setPage(Math.max(1, page - 1))} disabled={page === 1}>
            {isZh ? '上一页' : 'Prev'}
          </Button>
          <Button variant="outline" size="sm" onClick={() => setPage(page + 1)} disabled={filteredProjects.length < pageSize}>
            {isZh ? '下一页' : 'Next'}
          </Button>
        </div>
      )}
    </div>
  );
}
