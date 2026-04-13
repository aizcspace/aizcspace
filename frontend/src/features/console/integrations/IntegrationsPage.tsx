import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import {
  Plus,
  Search,
  Settings,
  TestTube,
  CheckCircle,
  Brain,
  Code,
  MessageCircle,
  Cloud,
  Link,
  BarChart3,
  Activity,
  Zap,
  RefreshCw,
  TrendingUp,
  Clock,
  Layers,
  FileText,
  Pause,
  Info,
  Trash2
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import WorkflowNodeLibrary from './components/WorkflowNodeLibrary';
import AddIntegrationModal from './components/AddIntegrationModal';
import IntegrationConfigModal from './components/IntegrationConfigModal';
import IntegrationDetailModal from './components/IntegrationDetailModal';
import { listIntegrations, testIntegration, createIntegration, updateIntegration, deleteIntegration, type Integration } from './api/integrationsApi';
import { useToast } from '@/hooks/use-toast';

const TEXT = {
  title: {
    zh: '集成中心',
    en: 'Integrations Center'
  },
  subtitle: {
    zh: '连接外部服务，构建自动化工作流',
    en: 'Connect external services and build automated workflows'
  },
  addIntegration: {
    zh: '添加集成',
    en: 'Add Integration'
  },
  integrations: {
    zh: '集成服务',
    en: 'Integrations'
  },
  workflow: {
    zh: '工作流节点',
    en: 'Workflow Nodes'
  },
  searchPlaceholder: {
    zh: '搜索集成服务...',
    en: 'Search integrations...'
  },
  allCategories: {
    zh: '全部分类',
    en: 'All Categories'
  },
  configure: {
    zh: '配置',
    en: 'Configure'
  },
  test: {
    zh: '测试',
    en: 'Test'
  },
  availableActions: {
    zh: '可用操作',
    en: 'Available Actions'
  },
  noIntegrations: {
    zh: '暂无集成服务',
    en: 'No integrations found'
  },
  noIntegrationsDesc: {
    zh: '开始添加您的第一个集成服务',
    en: 'Start by adding your first integration'
  },
  resetFilters: {
    zh: '重置筛选',
    en: 'Reset Filters'
  },
  delete: {
    zh: '删除',
    en: 'Delete'
  },
  deleteConfirm: {
    zh: '确认删除',
    en: 'Confirm Delete'
  },
  deleteMessage: {
    zh: '确定要删除此集成吗？此操作无法撤销。',
    en: 'Are you sure you want to delete this integration? This action cannot be undone.'
  }
};

// 集成类型到图标的映射
const integrationIcons: Record<string, any> = {
  slack: MessageCircle,
  github: Code,
  aws_s3: Cloud,
  webhook: Link,
  ai_assistant: Brain,
  database: BarChart3,
  default: Layers
};

// 集成类型到颜色的映射
const integrationColors: Record<string, string> = {
  slack: 'purple',
  github: 'gray',
  aws_s3: 'orange',
  webhook: 'blue',
  ai_assistant: 'green',
  database: 'indigo',
  default: 'gray'
};

const categories = [
  { id: 'all', name: { zh: '全部分类', en: 'All Categories' } },
  { id: 'communication', name: { zh: '通讯协作', en: 'Communication' } },
  { id: 'development', name: { zh: '开发工具', en: 'Development' } },
  { id: 'cloud', name: { zh: '云服务', en: 'Cloud Services' } },
  { id: 'automation', name: { zh: '自动化', en: 'Automation' } },
  { id: 'ai', name: { zh: '人工智能', en: 'AI Services' } },
  { id: 'data', name: { zh: '数据服务', en: 'Data Services' } }
];

export default function IntegrationsPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);
  const [configIntegration, setConfigIntegration] = useState<Integration | null>(null);
  const [detailIntegration, setDetailIntegration] = useState<Integration | null>(null);

  // 获取集成列表
  const { data: integrations = [], isLoading, error, refetch } = useQuery({
    queryKey: ['integrations'],
    queryFn: listIntegrations
  });

  // 计算动态KPI统计
  const kpiStats = {
    totalIntegrations: integrations.length,
    activeIntegrations: integrations.filter((i: Integration) => i.status === 'active' || i.status === 'configured').length,
    totalCalls: integrations.reduce((sum: number, i: Integration) => sum + (i.usage?.calls || 0), 0),
    activeRate: integrations.length > 0
      ? Math.round((integrations.filter((i: Integration) => i.status === 'active' || i.status === 'configured').length / integrations.length) * 100)
      : 0
  };

  // 创建集成
  const createMutation = useMutation({
    mutationFn: createIntegration,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['integrations'] });
      toast({
        title: isZh ? '创建成功' : 'Created Successfully',
        description: isZh ? '集成已成功创建' : 'Integration created successfully'
      });
      setIsAddModalOpen(false);
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '创建失败' : 'Creation Failed',
        description: error.message || (isZh ? '创建集成时出错' : 'Error creating integration'),
        variant: 'destructive'
      });
    }
  });

  // 更新集成配置
  const updateMutation = useMutation({
    mutationFn: ({ id, updates }: { id: string; updates: any }) => updateIntegration(id, updates),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['integrations'] });
      toast({
        title: isZh ? '更新成功' : 'Updated Successfully',
        description: isZh ? '集成配置已更新' : 'Integration configuration updated'
      });
      setConfigIntegration(null);
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '更新失败' : 'Update Failed',
        description: error.message || (isZh ? '更新集成配置时出错' : 'Error updating integration'),
        variant: 'destructive'
      });
    }
  });

  // 删除集成
  const deleteMutation = useMutation({
    mutationFn: deleteIntegration,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['integrations'] });
      toast({
        title: isZh ? '删除成功' : 'Deleted Successfully',
        description: isZh ? '集成已成功删除' : 'Integration deleted successfully'
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '删除失败' : 'Delete Failed',
        description: error.message || (isZh ? '删除集成时出错' : 'Error deleting integration'),
        variant: 'destructive'
      });
    }
  });

  // 测试集成
  const testMutation = useMutation({
    mutationFn: testIntegration,
    onSuccess: (data) => {
      toast({
        title: isZh ? '测试成功' : 'Test Successful',
        description: data.message || (isZh ? '集成连接测试通过' : 'Integration connection test passed')
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '测试失败' : 'Test Failed',
        description: error.message || (isZh ? '集成连接测试失败' : 'Integration connection test failed'),
        variant: 'destructive'
      });
    }
  });

  // 格式化最后使用时间
  const formatLastUsed = (lastUsed: string | null) => {
    if (!lastUsed) return isZh ? '从未使用' : 'Never used';
    const date = new Date(lastUsed);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) return isZh ? '刚刚' : 'Just now';
    if (diffMins < 60) return isZh ? `${diffMins}分钟前` : `${diffMins} mins ago`;
    if (diffHours < 24) return isZh ? `${diffHours}小时前` : `${diffHours} hrs ago`;
    return isZh ? `${diffDays}天前` : `${diffDays} days ago`;
  };

  // 获取集成图标
  const getIntegrationIcon = (type: string) => {
    return integrationIcons[type] || integrationIcons.default;
  };

  // 获取集成颜色
  const getIntegrationColor = (type: string) => {
    return integrationColors[type] || integrationColors.default;
  };

  const filteredIntegrations = integrations.filter((integration: Integration) => {
    const matchesSearch = integration.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         (integration.description || '').toLowerCase().includes(searchTerm.toLowerCase());
    const matchesCategory = selectedCategory === 'all' || integration.category === selectedCategory;
    return matchesSearch && matchesCategory;
  });

  const getStatusInfo = (status: string) => {
    switch (status) {
      case 'configured':
        return { 
          text: isZh ? '已配置' : 'Configured', 
          color: 'bg-green-100 text-green-800 border-green-200',
          icon: CheckCircle
        };
      case 'active':
        return { 
          text: isZh ? '运行中' : 'Active', 
          color: 'bg-blue-100 text-blue-800 border-blue-200',
          icon: Activity
        };
      case 'inactive':
        return { 
          text: isZh ? '未激活' : 'Inactive', 
          color: 'bg-gray-100 text-gray-800 border-gray-200',
          icon: Pause
        };
      default:
        return { 
          text: status, 
          color: 'bg-gray-100 text-gray-800 border-gray-200',
          icon: Info
        };
    }
  };

  if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error.message}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-50 p-0">
      <div className="w-full space-y-6 p-6">
        {/* 页面标题 */}
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">{TEXT.title[isZh ? 'zh' : 'en']}</h1>
            <p className="text-gray-600 mt-2">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
          </div>
          <Button
            onClick={() => setIsAddModalOpen(true)}
            className="bg-blue-600 hover:bg-blue-700 text-white shadow-lg hover:shadow-xl transition-all duration-300 h-12 px-6"
          >
            <Plus className="w-5 h-5 mr-2" />
            {TEXT.addIntegration[isZh ? 'zh' : 'en']}
          </Button>
        </div>

        {/* KPI 卡片 - 动态数据 */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
          <Card className="p-6 hover:shadow-lg transition-all duration-300 border-0 shadow-md">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">{isZh ? '总集成数' : 'Total Integrations'}</p>
                <p className="text-3xl font-bold text-gray-900">{kpiStats.totalIntegrations}</p>
                <div className="flex items-center mt-2">
                  <TrendingUp className="w-4 h-4 text-green-500 mr-1" />
                  <span className="text-sm text-gray-600">{isZh ? '已配置' : 'Configured'}</span>
                </div>
              </div>
              <div className="h-12 w-12 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center shadow-lg">
                <Link className="w-6 h-6" />
              </div>
            </div>
          </Card>

          <Card className="p-6 hover:shadow-lg transition-all duration-300 border-0 shadow-md">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">{isZh ? '活跃集成' : 'Active Integrations'}</p>
                <p className="text-3xl font-bold text-gray-900">{kpiStats.activeIntegrations}</p>
                <div className="flex items-center mt-2">
                  <CheckCircle className="w-4 h-4 text-green-500 mr-1" />
                  <span className="text-sm text-green-600">{kpiStats.activeRate}% {isZh ? '使用率' : 'Usage Rate'}</span>
                </div>
              </div>
              <div className="h-12 w-12 rounded-xl bg-gradient-to-br from-green-500 to-emerald-500 text-white flex items-center justify-center shadow-lg">
                <Activity className="w-6 h-6" />
              </div>
            </div>
          </Card>

          <Card className="p-6 hover:shadow-lg transition-all duration-300 border-0 shadow-md">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">{isZh ? '总调用次数' : 'Total Calls'}</p>
                <p className="text-3xl font-bold text-gray-900">
                  {kpiStats.totalCalls >= 1000
                    ? `${(kpiStats.totalCalls / 1000).toFixed(1)}K`
                    : kpiStats.totalCalls}
                </p>
                <div className="flex items-center mt-2">
                  <Zap className="w-4 h-4 text-blue-500 mr-1" />
                  <span className="text-sm text-blue-600">{isZh ? '累计调用' : 'Total Calls'}</span>
                </div>
              </div>
              <div className="h-12 w-12 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 text-white flex items-center justify-center shadow-lg">
                <BarChart3 className="w-6 h-6" />
              </div>
            </div>
          </Card>

          <Card className="p-6 hover:shadow-lg transition-all duration-300 border-0 shadow-md">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">{isZh ? '集成类型' : 'Integration Types'}</p>
                <p className="text-3xl font-bold text-gray-900">
                  {new Set(integrations.map((i: Integration) => i.type)).size}
                </p>
                <div className="flex items-center mt-2">
                  <Layers className="w-4 h-4 text-purple-500 mr-1" />
                  <span className="text-sm text-purple-600">{isZh ? '多样化' : 'Diverse'}</span>
                </div>
              </div>
              <div className="h-12 w-12 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 text-white flex items-center justify-center shadow-lg">
                <Layers className="w-6 h-6" />
              </div>
            </div>
          </Card>
        </div>

        {/* 标签页导航 */}
        <div className="bg-gradient-to-r from-gray-50 to-blue-50 border border-gray-200 rounded-xl p-3 shadow-sm">
          <Tabs defaultValue="integrations" className="w-full">
            <TabsList className="grid w-full grid-cols-2 h-12">
              <TabsTrigger value="integrations" className="flex items-center gap-2 h-10 rounded-xl transition-all duration-300 hover:scale-105">
                <Settings className="w-5 h-5" />
                {TEXT.integrations[isZh ? 'zh' : 'en']}
              </TabsTrigger>
              <TabsTrigger value="workflow" className="flex items-center gap-2 h-10 rounded-xl transition-all duration-300 hover:scale-105">
                <Layers className="w-5 h-5" />
                {TEXT.workflow[isZh ? 'zh' : 'en']}
              </TabsTrigger>
            </TabsList>

            <TabsContent value="integrations" className="mt-6">
              {/* 搜索和筛选 */}
              <div className="mb-6">
                <div className="flex items-center gap-4">
                  <div className="relative flex-1">
                    <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400" />
                    <Input
                      placeholder={TEXT.searchPlaceholder[isZh ? 'zh' : 'en']}
                      value={searchTerm}
                      onChange={(e) => setSearchTerm(e.target.value)}
                      className="pl-12 h-12 text-base border-gray-300 focus:border-blue-500 focus:ring-blue-500"
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <FileText className="w-5 h-5 text-gray-500" />
                    <select
                      value={selectedCategory}
                      onChange={(e) => setSelectedCategory(e.target.value)}
                      className="px-4 py-3 h-12 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500 text-base min-w-[150px]"
                    >
                      {categories.map(category => (
                        <option key={category.id} value={category.id}>
                          {category.name[isZh ? 'zh' : 'en']}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>
              </div>

              {/* 加载状态 */}
              {isLoading && (
                <div className="flex items-center justify-center py-12">
                  <RefreshCw className="w-8 h-8 text-gray-400 animate-spin" />
                  <span className="ml-3 text-gray-600">{isZh ? '加载中...' : 'Loading...'}</span>
                </div>
              )}

              {/* 错误状态 */}
              {error && (
                <div className="flex flex-col items-center justify-center py-12">
                  <p className="text-red-600 mb-4">{isZh ? '加载失败，请重试' : 'Failed to load integrations'}</p>
                  <Button onClick={() => refetch()} variant="outline">
                    <RefreshCw className="w-4 h-4 mr-2" />
                    {isZh ? '重试' : 'Retry'}
                  </Button>
                </div>
              )}

              {/* 集成列表 */}
              {!isLoading && !error && filteredIntegrations.length > 0 ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                  {filteredIntegrations.map((integration) => {
                    const statusInfo = getStatusInfo(integration.status);
                    const StatusIcon = statusInfo.icon;
                    const IntegrationIcon = getIntegrationIcon(integration.type);
                    const integrationColor = getIntegrationColor(integration.type);
                    
                    return (
                      <Card
                        key={integration.id}
                        className="hover:shadow-xl transition-all duration-300 border-0 shadow-md group cursor-pointer"
                        onClick={() => setDetailIntegration(integration)}
                      >
                        <CardHeader className="pb-4">
                          <div className="flex items-start justify-between">
                            <div className="flex items-center gap-3">
                              <div className={`p-3 rounded-xl bg-gradient-to-br from-${integrationColor}-500 to-${integrationColor}-600 text-white shadow-lg group-hover:shadow-xl transition-shadow`}>
                                <IntegrationIcon className="w-6 h-6" />
                              </div>
                              <div>
                                <CardTitle className="text-xl font-bold text-gray-900 mb-1">
                                  {integration.name}
                                </CardTitle>
                                <p className="text-sm text-gray-600 leading-relaxed">
                                  {integration.description || ''}
                                </p>
                              </div>
                            </div>
                            <Badge className={`${statusInfo.color} flex items-center gap-1`}>
                              <StatusIcon className="w-3 h-3" />
                              {statusInfo.text}
                            </Badge>
                          </div>
                        </CardHeader>
                        
                        <CardContent className="pt-0">
                          {/* 使用统计 */}
                          <div className="p-3 bg-gray-50 rounded-lg mb-4">
                            <div className="flex items-center justify-between text-sm">
                              <div className="flex items-center gap-2">
                                <BarChart3 className="w-4 h-4 text-gray-500" />
                                <span className="text-gray-600">{isZh ? '调用次数' : 'Calls'}</span>
                                <span className="font-semibold">{integration.usage.calls.toLocaleString()}</span>
                              </div>
                              <div className="flex items-center gap-2">
                                <Clock className="w-4 h-4 text-gray-500" />
                                <span className="text-gray-600">{isZh ? '最后使用' : 'Last used'}</span>
                                <span className="font-semibold">{formatLastUsed(integration.usage.lastUsed)}</span>
                              </div>
                            </div>
                          </div>

                          {/* 操作按钮 */}
                          <div className="space-y-2 mb-4" onClick={(e) => e.stopPropagation()}>
                            <div className="flex gap-2">
                              <Button
                                variant="outline"
                                className="flex-1 h-10 border-gray-300 text-gray-700 hover:bg-gray-50 hover:border-gray-400"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  setConfigIntegration(integration);
                                }}
                              >
                                <Settings className="w-4 h-4 mr-2" />
                                {TEXT.configure[isZh ? 'zh' : 'en']}
                              </Button>
                              <Button
                                variant="outline"
                                className="flex-1 h-10 border-gray-300 text-gray-700 hover:bg-gray-50 hover:border-gray-400"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  testMutation.mutate(integration.id);
                                }}
                                disabled={testMutation.isPending}
                              >
                                <TestTube className="w-4 h-4 mr-2" />
                                {testMutation.isPending ? (isZh ? '测试中...' : 'Testing...') : TEXT.test[isZh ? 'zh' : 'en']}
                              </Button>
                            </div>
                            <Button
                              variant="outline"
                              className="w-full h-10 border-red-300 text-red-600 hover:bg-red-50 hover:border-red-400"
                              onClick={(e) => {
                                e.stopPropagation();
                                if (confirm(TEXT.deleteMessage[isZh ? 'zh' : 'en'])) {
                                  deleteMutation.mutate(integration.id);
                                }
                              }}
                              disabled={deleteMutation.isPending}
                            >
                              <Trash2 className="w-4 h-4 mr-2" />
                              {TEXT.delete[isZh ? 'zh' : 'en']}
                            </Button>
                          </div>

                          {/* 集成类型 */}
                          <div>
                            <div className="flex items-center gap-2 mb-2">
                              <Zap className="w-4 h-4 text-blue-600" />
                              <span className="text-sm font-medium text-gray-700">{isZh ? '集成类型' : 'Integration Type'}</span>
                            </div>
                            <div className="flex flex-wrap gap-1">
                              <Badge variant="secondary" className="bg-blue-50 text-blue-700 border-blue-200">
                                {integration.type}
                              </Badge>
                              <Badge variant="secondary" className="bg-gray-50 text-gray-700 border-gray-200">
                                {integration.category}
                              </Badge>
                            </div>
                          </div>
                        </CardContent>
                      </Card>
                    );
                  })}
                </div>
              ) : (
                <div className="text-center py-16">
                  <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center">
                    <Settings className="w-10 h-10 text-gray-400" />
                  </div>
                  <h3 className="text-2xl font-bold text-gray-900 mb-3">{TEXT.noIntegrations[isZh ? 'zh' : 'en']}</h3>
                  <p className="text-gray-600 mb-8 leading-relaxed">{TEXT.noIntegrationsDesc[isZh ? 'zh' : 'en']}</p>
                  <div className="flex justify-center gap-4">
                    <Button
                      onClick={() => setIsAddModalOpen(true)}
                      className="bg-blue-600 hover:bg-blue-700 text-white shadow-lg"
                    >
                      <Plus className="w-4 h-4 mr-2" />
                      {TEXT.addIntegration[isZh ? 'zh' : 'en']}
                    </Button>
                    <Button 
                      variant="outline"
                      onClick={() => {
                        setSearchTerm('');
                        setSelectedCategory('all');
                      }}
                      className="border-gray-300 text-gray-700 hover:bg-gray-50"
                    >
                      <RefreshCw className="w-4 h-4 mr-2" />
                      {TEXT.resetFilters[isZh ? 'zh' : 'en']}
                    </Button>
                  </div>
                </div>
              )}
            </TabsContent>

            <TabsContent value="workflow" className="mt-6">
              <div className="bg-white border border-gray-200 rounded-xl shadow-sm overflow-hidden">
                <div className="p-4 bg-gradient-to-r from-blue-50 to-indigo-50 border-b border-blue-200">
                  <div className="flex items-center gap-3">
                    <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center">
                      <Layers className="w-5 h-5" />
                    </div>
                    <div>
                      <h3 className="text-lg font-semibold text-gray-900">{TEXT.workflow[isZh ? 'zh' : 'en']}</h3>
                      <p className="text-sm text-gray-600">{isZh ? '拖拽节点构建自动化工作流' : 'Drag and drop nodes to build automated workflows'}</p>
                    </div>
                  </div>
                </div>
                <div className="h-[600px]">
                  <WorkflowNodeLibrary 
                    onNodeSelect={(nodeType, integration) => console.log('Node selected:', nodeType, integration)}
                    onConfigureIntegration={(integration) => console.log('Configure integration:', integration)}
                    onTestIntegration={(integration) => console.log('Test integration:', integration)}
                  />
                </div>
              </div>
            </TabsContent>
          </Tabs>
        </div>

        {/* 添加集成模态框 */}
        <AddIntegrationModal
          isOpen={isAddModalOpen}
          onClose={() => setIsAddModalOpen(false)}
          onSubmit={(data) => createMutation.mutate(data)}
        />

        {/* 配置集成模态框 */}
        {configIntegration && (
          <IntegrationConfigModal
            integration={{
              ...configIntegration,
              icon: getIntegrationIcon(configIntegration.type),
              actions: ['send', 'receive', 'sync']
            }}
            isOpen={!!configIntegration}
            onClose={() => setConfigIntegration(null)}
            onSave={(config) => {
              updateMutation.mutate({
                id: configIntegration.id,
                updates: { config, status: 'configured' }
              });
            }}
          />
        )}

        {/* 集成详情模态框 */}
        {detailIntegration && (
          <IntegrationDetailModal
            integration={detailIntegration}
            isOpen={!!detailIntegration}
            onClose={() => setDetailIntegration(null)}
          />
        )}
      </div>
    </div>
  );
}