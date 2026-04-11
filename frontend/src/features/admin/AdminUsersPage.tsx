import { useState } from 'react';
import {
  Users,
  Search,
  Filter,
  Plus,
  MoreHorizontal,
  Edit,
  Trash2,
  Eye,
  Shield,
  UserCheck,
  UserX,
  Mail,
  Building,
  Activity,
  CheckCircle,
  XCircle,
  RefreshCw,
} from 'lucide-react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { Badge } from '../../components/ui/badge';
import { Button } from '../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Input } from '../../components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '../../components/ui/table';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi, type AdminUser } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export function AdminUsersPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'inactive'>('all');
  const [roleFilter, setRoleFilter] = useState('all');
  const [page, setPage] = useState(1);
  const pageSize = 10;

  // 获取用户列表
  const { data: usersData, isLoading, error, refetch } = useQuery({
    queryKey: ['admin-users', page, pageSize, searchTerm, statusFilter, roleFilter],
    queryFn: async () => {
      const result = await adminApi.users.list({
        page,
        limit: pageSize,
        search: searchTerm || undefined,
        status: statusFilter !== 'all' ? statusFilter : undefined,
        role: roleFilter !== 'all' ? roleFilter : undefined,
      });
      return result;
    },
  });

  const users = usersData?.users || [];
  const total = usersData?.total || 0;
  const totalPages = Math.ceil(total / pageSize);

  // 启用/禁用用户
  const enableMutation = useMutation({
    mutationFn: (id: string) => adminApi.users.enable(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-users'] });
    },
  });

  const disableMutation = useMutation({
    mutationFn: (id: string) => adminApi.users.disable(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-users'] });
    },
  });

  // 删除用户
  const deleteMutation = useMutation({
    mutationFn: (id: string) => adminApi.users.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-users'] });
    },
  });

  // 计算统计数据
  const stats = {
    total: total,
    active: users.filter((u: AdminUser) => u.enabled).length,
    admins: users.filter((u: AdminUser) => u.roles?.includes('admin')).length,
    newToday: 0, // 需要后端支持
  };

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error.message || 'An error occurred'}</p>
      </div>
    </div>
  );

  const getStatusBadge = (enabled: boolean) => {
    if (enabled) {
      return (
        <Badge variant="secondary" className="bg-green-100 text-green-700">
          <CheckCircle className="w-3 h-3 mr-1" />
          {isZh ? '活跃' : 'Active'}
        </Badge>
      );
    } else {
      return (
        <Badge variant="secondary" className="bg-gray-100 text-gray-700">
          <XCircle className="w-3 h-3 mr-1" />
          {isZh ? '非活跃' : 'Inactive'}
        </Badge>
      );
    }
  };

  const getRoleBadge = (roles?: string[]) => {
    if (!roles || roles.length === 0) {
      return (
        <Badge variant="outline">
          <Users className="w-3 h-3 mr-1" />
          {isZh ? '用户' : 'User'}
        </Badge>
      );
    }
    if (roles.includes('admin')) {
      return (
        <Badge variant="destructive">
          <Shield className="w-3 h-3 mr-1" />
          {isZh ? '管理员' : 'Admin'}
        </Badge>
      );
    }
    if (roles.includes('moderator')) {
      return (
        <Badge variant="default">
          <UserCheck className="w-3 h-3 mr-1" />
          {isZh ? '版主' : 'Moderator'}
        </Badge>
      );
    }
    return (
      <Badge variant="outline">
        <Users className="w-3 h-3 mr-1" />
        {roles.join(', ')}
      </Badge>
    );
  };

  const handleEnable = async (id: string) => {
    if (confirm(isZh ? '确定要启用此用户吗？' : 'Are you sure you want to enable this user?')) {
      await enableMutation.mutateAsync(id);
    }
  };

  const handleDisable = async (id: string) => {
    if (confirm(isZh ? '确定要禁用此用户吗？' : 'Are you sure you want to disable this user?')) {
      await disableMutation.mutateAsync(id);
    }
  };

  const handleDelete = async (id: string) => {
    if (confirm(isZh ? '确定要删除此用户吗？此操作不可恢复！' : 'Are you sure you want to delete this user? This action cannot be undone!')) {
      await deleteMutation.mutateAsync(id);
    }
  };

  const formatDate = (timestamp?: number) => {
    if (!timestamp) return '-';
    return new Date(timestamp).toLocaleDateString();
  };

  const getUserDisplayName = (user: AdminUser) => {
    if (user.firstName || user.lastName) {
      return `${user.firstName || ''} ${user.lastName || ''}`.trim();
    }
    return user.username || user.email?.split('@')[0] || user.id;
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="sticky top-0 z-30 bg-white/80 supports-[backdrop-filter]:bg-white/60 backdrop-blur border-b flex items-center justify-between py-3">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">
            {isZh ? '用户管理' : 'User Management'}
          </h1>
          <p className="text-gray-600 mt-1">
            {isZh ? '管理系统用户和权限' : 'Manage system users and permissions'}
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={() => refetch()}>
            <RefreshCw className={`w-4 h-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
          <Button>
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '添加用户' : 'Add User'}
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
                <Users className="w-6 h-6 text-blue-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '总用户数' : 'Total Users'}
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
                  {isZh ? '活跃用户' : 'Active Users'}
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
                <Shield className="w-6 h-6 text-purple-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '管理员' : 'Admins'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : stats.admins}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <div className="flex items-center">
              <div className="w-12 h-12 bg-orange-100 rounded-lg flex items-center justify-center">
                <Activity className="w-6 h-6 text-orange-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">
                  {isZh ? '今日新增' : 'New Today'}
                </p>
                <p className="text-2xl font-bold text-gray-900">
                  {isLoading ? '...' : stats.newToday}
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
                  placeholder={isZh ? '搜索用户...' : 'Search users...'}
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="pl-10"
                />
              </div>
            </div>
            <div className="flex gap-2">
              <Select value={statusFilter} onValueChange={(value) => setStatusFilter(value as 'all' | 'active' | 'inactive')}>
                <SelectTrigger className="w-32">
                  <SelectValue placeholder={isZh ? '状态' : 'Status'} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                  <SelectItem value="active">{isZh ? '活跃' : 'Active'}</SelectItem>
                  <SelectItem value="inactive">{isZh ? '非活跃' : 'Inactive'}</SelectItem>
                  <SelectItem value="pending">{isZh ? '待审核' : 'Pending'}</SelectItem>
                </SelectContent>
              </Select>
              <Select value={roleFilter} onValueChange={setRoleFilter}>
                <SelectTrigger className="w-32">
                  <SelectValue placeholder={isZh ? '角色' : 'Role'} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                  <SelectItem value="admin">{isZh ? '管理员' : 'Admin'}</SelectItem>
                  <SelectItem value="moderator">{isZh ? '版主' : 'Moderator'}</SelectItem>
                  <SelectItem value="user">{isZh ? '用户' : 'User'}</SelectItem>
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

      {/* 用户列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Users className="w-5 h-5 mr-2" />
            {isZh ? '用户列表' : 'User List'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{isZh ? '用户' : 'User'}</TableHead>
                <TableHead>{isZh ? '角色' : 'Role'}</TableHead>
                <TableHead>{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead>{isZh ? '项目数' : 'Projects'}</TableHead>
                <TableHead>{isZh ? '最后活跃' : 'Last Active'}</TableHead>
                <TableHead className="text-right">{isZh ? '操作' : 'Actions'}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading ? (
                <TableRow>
                  <TableCell colSpan={6} className="text-center py-8">
                    <div className="flex items-center justify-center">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  </TableCell>
                </TableRow>
              ) : error ? (
                <TableRow>
                  <TableCell colSpan={6} className="text-center py-8 text-red-600">
                    {isZh ? '加载失败，请重试' : 'Failed to load, please retry'}
                  </TableCell>
                </TableRow>
              ) : users.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} className="text-center py-8 text-gray-500">
                    {isZh ? '暂无用户数据' : 'No users found'}
                  </TableCell>
                </TableRow>
              ) : (
                users.map((user: AdminUser) => (
                  <TableRow key={user.id}>
                    <TableCell>
                      <div className="flex items-center space-x-3">
                        <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white font-semibold">
                          {getUserDisplayName(user).charAt(0).toUpperCase()}
                        </div>
                        <div>
                          <div className="font-medium text-gray-900">{getUserDisplayName(user)}</div>
                          <div className="text-sm text-gray-500">{user.email}</div>
                          {user.username && (
                            <div className="text-xs text-gray-400">@{user.username}</div>
                          )}
                        </div>
                      </div>
                    </TableCell>
                    <TableCell>
                      {getRoleBadge(user.roles)}
                    </TableCell>
                    <TableCell>
                      {getStatusBadge(user.enabled)}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center">
                        <Building className="w-4 h-4 mr-1 text-gray-400" />
                        {user.projects || 0}
                      </div>
                    </TableCell>
                    <TableCell>
                      <div className="text-sm text-gray-900">
                        {user.createdTimestamp ? formatDate(user.createdTimestamp) : '-'}
                      </div>
                      {user.emailVerified !== undefined && (
                        <div className="text-xs text-gray-500">
                          {user.emailVerified ? (isZh ? '已验证' : 'Verified') : (isZh ? '未验证' : 'Unverified')}
                        </div>
                      )}
                    </TableCell>
                    <TableCell className="text-right">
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
                            <Mail className="mr-2 h-4 w-4" />
                            {isZh ? '发送邮件' : 'Send Email'}
                          </DropdownMenuItem>
                          <DropdownMenuSeparator />
                          {user.enabled ? (
                            <DropdownMenuItem 
                              className="text-red-600"
                              onClick={() => handleDisable(user.id)}
                              disabled={disableMutation.isPending}
                            >
                              <UserX className="mr-2 h-4 w-4" />
                              {isZh ? '禁用用户' : 'Disable User'}
                            </DropdownMenuItem>
                          ) : (
                            <DropdownMenuItem 
                              onClick={() => handleEnable(user.id)}
                              disabled={enableMutation.isPending}
                            >
                              <UserCheck className="mr-2 h-4 w-4" />
                              {isZh ? '启用用户' : 'Enable User'}
                            </DropdownMenuItem>
                          )}
                          <DropdownMenuItem 
                            className="text-red-600"
                            onClick={() => handleDelete(user.id)}
                            disabled={deleteMutation.isPending}
                          >
                            <Trash2 className="mr-2 h-4 w-4" />
                            {isZh ? '删除用户' : 'Delete User'}
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
          {/* Pagination */}
          <div className="flex items-center justify-end gap-2 mt-4 text-sm">
            <span className="text-gray-500">
              {isZh ? '共' : 'Total'} {total} {isZh ? '条' : 'items'} · {isZh ? '第' : 'Page'} {page} / {totalPages}
            </span>
            <Button 
              variant="outline" 
              size="sm" 
              onClick={() => setPage(Math.max(1, page - 1))} 
              disabled={page === 1 || isLoading}
            >
              {isZh ? '上一页' : 'Prev'}
            </Button>
            <Button 
              variant="outline" 
              size="sm" 
              onClick={() => setPage(Math.min(totalPages, page + 1))} 
              disabled={page >= totalPages || isLoading}
            >
              {isZh ? '下一页' : 'Next'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
