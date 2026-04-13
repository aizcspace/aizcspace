import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Plus, Settings, Trash2, RefreshCw, Power, CheckCircle, AlertCircle, XCircle, DollarSign, Sliders, ArrowLeft, Zap, Activity, Eye, EyeOff, Copy, Rocket, Shield, BarChart3, Cpu, Sparkles } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { fetchAPIConfigs, deleteAPIConfig, toggleAPIConfig, MinerAPIConfig } from '../api/minerApi';
import { AddAPIConfigModal } from './AddAPIConfigModal';
import { ModelPricingPanel } from './ModelPricingPanel';
import { MinerEarningsDashboard } from './MinerEarningsDashboard';
import { MinerPricingStrategyPage } from './MinerPricingStrategyPage';
import { MinerQuotaManagementPage } from './MinerQuotaManagementPage';
import { MinerTimeSlotControlPage } from './MinerTimeSlotControlPage';
import MinerApiKeysPage from './MinerApiKeysPage';
import MinerAiProvidersPage from './MinerAiProvidersPage';
import MinerAuthFilesPage from './MinerAuthFilesPage';
import { MinerQuotaPage } from './MinerQuotaPage';
import MinerUsageStatsPage from './MinerUsageStatsPage';
import { useToast } from '@/hooks/use-toast';
import { motion } from 'framer-motion';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变统计卡片
const StatCard = ({ title, value, icon, accent, index }: {
  title: string;
  value: number;
  icon: React.ReactNode;
  accent: string;
  index: number;
}) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
  >
    <GlassCard className="p-6 h-full">
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-center justify-between mb-4">
        <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg`}>
          {icon}
        </div>
      </div>
      <p className="text-sm text-gray-400 mb-1">{title}</p>
      <p className="text-3xl font-bold text-white">{value}</p>
    </GlassCard>
  </motion.div>
);

export function MinerSettingsPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [showAddModal, setShowAddModal] = useState(false);
  const [selectedConfig, setSelectedConfig] = useState<MinerAPIConfig | null>(null);
  const [activeTab, setActiveTab] = useState<'configs' | 'apikeys' | 'providers' | 'authfiles' | 'pricing' | 'quota' | 'timeslot' | 'usage' | 'earnings'>('configs');
  const [showApiKey, setShowApiKey] = useState<Record<string, boolean>>({});

  // 获取所有API配置
  const { data: configs = [], isLoading, error } = useQuery({
    queryKey: ['miner-api-configs'],
    queryFn: fetchAPIConfigs,
  });

  // 删除配置
  const deleteMutation = useMutation({
    mutationFn: deleteAPIConfig,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-api-configs'] });
      if (selectedConfig) {
        setSelectedConfig(null);
      }
      toast({
        title: isZh ? '删除成功' : 'Deleted Successfully',
        description: isZh ? 'API配置已删除' : 'API config has been deleted',
      });
    },
    onError: () => {
      toast({
        title: isZh ? '删除失败' : 'Delete Failed',
        description: isZh ? '无法删除API配置' : 'Failed to delete API config',
        variant: 'destructive',
      });
    },
  });

  // 启用/禁用配置
  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      toggleAPIConfig(id, enabled),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['miner-api-configs'] });
      toast({
        title: isZh ? '更新成功' : 'Updated Successfully',
        description: variables.enabled
          ? isZh ? '配置已启用' : 'Config enabled'
          : isZh ? '配置已禁用' : 'Config disabled',
      });
    },
  });

  const handleDelete = (config: MinerAPIConfig) => {
    if (window.confirm(isZh ? `确定要删除 ${getProviderName(config.provider)} 配置吗?` : `Delete ${getProviderName(config.provider)} config?`)) {
      deleteMutation.mutate(config.id);
    }
  };

  const handleToggle = (config: MinerAPIConfig) => {
    toggleMutation.mutate({ id: config.id, enabled: !config.enabled });
  };

  const toggleApiKeyVisibility = (configId: string) => {
    setShowApiKey((prev) => ({ ...prev, [configId]: !prev[configId] }));
  };

  const copyToClipboard = (text: string, label: string) => {
    navigator.clipboard.writeText(text);
    toast({
      title: isZh ? '已复制' : 'Copied',
      description: `${label} ${isZh ? '已复制到剪贴板' : 'copied to clipboard'}`,
    });
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'active':
        return <span className="px-3 py-1 rounded-full text-xs font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30 flex items-center gap-1"><CheckCircle className="w-3 h-3" /> {isZh ? '活跃' : 'Active'}</span>;
      case 'error':
        return <span className="px-3 py-1 rounded-full text-xs font-medium bg-red-500/10 text-red-400 border border-red-500/30 flex items-center gap-1"><XCircle className="w-3 h-3" /> {isZh ? '错误' : 'Error'}</span>;
      case 'syncing':
        return <span className="px-3 py-1 rounded-full text-xs font-medium bg-blue-500/10 text-blue-400 border border-blue-500/30 flex items-center gap-1"><RefreshCw className="w-3 h-3 animate-spin" /> {isZh ? '同步中' : 'Syncing'}</span>;
      case 'validating':
        return <span className="px-3 py-1 rounded-full text-xs font-medium bg-amber-500/10 text-amber-400 border border-amber-500/30 flex items-center gap-1"><AlertCircle className="w-3 h-3" /> {isZh ? '验证中' : 'Validating'}</span>;
      default:
        return <span className="px-3 py-1 rounded-full text-xs font-medium bg-gray-500/10 text-gray-400 border border-gray-500/30">{status}</span>;
    }
  };

  const getProviderIcon = (provider: string) => {
    const icons: Record<string, string> = {
      openai: '🤖',
      anthropic: '🧠',
      google: '🔍',
      groq: '⚡',
      together: '🤝',
      cohere: '🎯',
    };
    return icons[provider] || '🔧';
  };

  const getProviderName = (provider: string) => {
    const names: Record<string, string> = {
      openai: 'OpenAI',
      anthropic: 'Anthropic',
      google: 'Google',
      groq: 'Groq',
      together: 'Together AI',
      cohere: 'Cohere',
    };
    return names[provider] || provider;
  };

  const stats = {
    total: configs.length,
    active: configs.filter((c) => c.status === 'active').length,
    totalModels: configs.reduce((sum, c) => sum + c.models_count, 0),
    enabled: configs.filter((c) => c.enabled).length,
  };

  if (error) return (
    <div className="w-full px-4 py-8">
      <GlassCard className="p-8 text-center">
        <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-red-500 to-rose-500 flex items-center justify-center">
          <AlertCircle className="w-8 h-8 text-white" />
        </div>
        <p className="text-red-400">{error instanceof Error ? error.message : String(error)}</p>
      </GlassCard>
    </div>
  );

  return (
    <div className="w-full min-h-screen bg-slate-950">
      <div className="w-full">
        {/* 页头 */}
        <motion.div
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
        >
          <GlassCard className="p-6 mb-6" hover={false}>
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div className="flex items-center gap-4">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => navigation.back()}
                  className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
                >
                  <ArrowLeft className="w-4 h-4 mr-2" />
                  {isZh ? '返回' : 'Back'}
                </Button>
                <div className="flex items-center gap-3">
                  <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                    <Rocket className="w-6 h-6 text-white" />
                  </div>
                  <div>
                    <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                      {isZh ? '矿工控制台' : 'Miner Console'}
                    </h1>
                    <p className="text-sm text-gray-400">
                      {isZh ? '上传API Key，扫描模型，设置价格，发布到路由系统获取收益' : 'Upload API Keys, scan models, set prices, publish to routing system for earnings'}
                    </p>
                  </div>
                </div>
              </div>
              {activeTab === 'configs' && (
                <Button
                  onClick={() => setShowAddModal(true)}
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
                >
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '添加API配置' : 'Add API Config'}
                </Button>
              )}
            </div>
          </GlassCard>
        </motion.div>

        {/* 统计卡片 */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
          <StatCard
            title={isZh ? '配置总数' : 'Total Configs'}
            value={stats.total}
            icon={<Settings className="w-6 h-6 text-white" />}
            accent="from-blue-500 to-cyan-500"
            index={0}
          />
          <StatCard
            title={isZh ? '活跃配置' : 'Active'}
            value={stats.active}
            icon={<Activity className="w-6 h-6 text-white" />}
            accent="from-emerald-500 to-teal-500"
            index={1}
          />
          <StatCard
            title={isZh ? '模型总数' : 'Total Models'}
            value={stats.totalModels}
            icon={<Zap className="w-6 h-6 text-white" />}
            accent="from-purple-500 to-pink-500"
            index={2}
          />
          <StatCard
            title={isZh ? '已启用' : 'Enabled'}
            value={stats.enabled}
            icon={<Shield className="w-6 h-6 text-white" />}
            accent="from-amber-500 to-orange-500"
            index={3}
          />
        </div>

        {/* Tab切换 - 玻璃态风格 */}
        <GlassCard className="p-2 mb-6" hover={false}>
          <div className="flex flex-wrap gap-1">
            {[
              { id: 'configs', label: isZh ? 'API配置' : 'API Configs', icon: Sliders, color: 'from-blue-500 to-indigo-500' },
              { id: 'pricing', label: isZh ? '定价策略' : 'Pricing', icon: DollarSign, color: 'from-emerald-500 to-teal-500' },
              { id: 'quota', label: isZh ? '配额管理' : 'Quota', icon: Zap, color: 'from-purple-500 to-pink-500' },
              { id: 'timeslot', label: isZh ? '时间段控制' : 'Time Slots', icon: Activity, color: 'from-indigo-500 to-purple-500' },
              { id: 'earnings', label: isZh ? '收益统计' : 'Earnings', icon: BarChart3, color: 'from-cyan-500 to-blue-500' },
            ].map((tab) => {
              const Icon = tab.icon;
              const isActive = activeTab === tab.id;
              return (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id as any)}
                  className={`flex items-center gap-2 px-4 py-2.5 rounded-xl transition-all whitespace-nowrap ${
                    isActive
                      ? `bg-gradient-to-r ${tab.color} text-white shadow-lg`
                      : 'text-gray-400 hover:text-white hover:bg-white/5'
                  }`}
                >
                  <Icon className="w-4 h-4" />
                  {tab.label}
                </button>
              );
            })}
          </div>
        </GlassCard>

        {/* Tab内容 */}
        {activeTab === 'apikeys' ? (
          <MinerApiKeysPage />
        ) : activeTab === 'providers' ? (
          <MinerAiProvidersPage />
        ) : activeTab === 'authfiles' ? (
          <MinerAuthFilesPage />
        ) : activeTab === 'earnings' ? (
          <MinerEarningsDashboard />
        ) : activeTab === 'pricing' ? (
          <MinerPricingStrategyPage />
        ) : activeTab === 'quota' ? (
          <MinerQuotaPage />
        ) : activeTab === 'timeslot' ? (
          <MinerTimeSlotControlPage />
        ) : activeTab === 'usage' ? (
          <MinerUsageStatsPage />
        ) : (
          /* 布局：左侧列表，右侧详情 */
          <div className="grid grid-cols-12 gap-6">
            {/* 左侧：API配置列表 */}
            <div className="col-span-12 lg:col-span-5">
              <GlassCard className="h-full">
                <div className="p-4 border-b border-white/10">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
                        <Settings className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h2 className="font-semibold text-white">{isZh ? 'API配置列表' : 'API Configs'}</h2>
                        <p className="text-xs text-gray-400">{isZh ? '管理您的AI模型API配置' : 'Manage your AI model API configurations'}</p>
                      </div>
                    </div>
                    <span className="px-3 py-1 rounded-full bg-white/10 text-gray-300 text-xs border border-white/10">
                      {configs.length} {isZh ? '个' : ''}
                    </span>
                  </div>
                </div>

                <div className="p-4">
                  {isLoading ? (
                    <div className="text-center py-8 text-gray-400">
                      <div className="w-12 h-12 mx-auto mb-4 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center animate-pulse">
                        <Cpu className="w-6 h-6 text-white" />
                      </div>
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : configs.length === 0 ? (
                    <div className="text-center py-12">
                      <div className="w-20 h-20 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500/20 to-indigo-500/20 flex items-center justify-center">
                        <Settings className="w-10 h-10 text-blue-400" />
                      </div>
                      <h3 className="text-lg font-semibold text-white mb-2">
                        {isZh ? '开始您的矿工之旅' : 'Start Your Miner Journey'}
                      </h3>
                      <p className="text-gray-400 mb-6">
                        {isZh ? '添加第一个API配置，开始赚取收益' : 'Add your first API config to start earning'}
                      </p>
                      <Button
                        onClick={() => setShowAddModal(true)}
                        className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white"
                      >
                        <Plus className="w-4 h-4 mr-2" />
                        {isZh ? '添加第一个配置' : 'Add First Config'}
                      </Button>
                    </div>
                  ) : (
                    <div className="space-y-3">
                      {configs.map((config) => (
                        <div
                          key={config.id}
                          onClick={() => setSelectedConfig(config)}
                          className={`p-4 rounded-xl border cursor-pointer transition-all ${
                            selectedConfig?.id === config.id
                              ? 'border-blue-500/50 bg-blue-500/10'
                              : 'border-white/10 hover:border-white/20 bg-white/5'
                          }`}
                        >
                          <div className="flex items-start justify-between mb-3">
                            <div className="flex items-center gap-3 flex-1">
                              <div className="text-2xl">{getProviderIcon(config.provider)}</div>
                              <div className="flex-1">
                                <h3 className="font-semibold text-white">
                                  {getProviderName(config.provider)}
                                </h3>
                                <div className="text-xs text-gray-400 mt-1">
                                  {config.models_count} {isZh ? '个模型' : 'models'}
                                </div>
                              </div>
                            </div>
                            {getStatusBadge(config.status)}
                          </div>

                          {/* API Key显示区域 */}
                          <div className="bg-slate-950/50 rounded-lg p-2 mb-3 border border-white/5">
                            <div className="flex items-center justify-between">
                              <code className="text-xs text-gray-500 truncate flex-1">
                                {showApiKey[config.id] ? (config.api_key || '••••••••••••••••') : '••••••••••••••••'}
                              </code>
                              <div className="flex items-center gap-1 ml-2">
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  onClick={(e) => {
                                    e.stopPropagation();
                                    toggleApiKeyVisibility(config.id);
                                  }}
                                  className="h-6 w-6 p-0 text-gray-400 hover:text-white hover:bg-white/10"
                                >
                                  {showApiKey[config.id] ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                                </Button>
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  onClick={(e) => {
                                    e.stopPropagation();
                                    copyToClipboard(config.api_key || '', 'API Key');
                                  }}
                                  className="h-6 w-6 p-0 text-gray-400 hover:text-white hover:bg-white/10"
                                >
                                  <Copy className="w-3 h-3" />
                                </Button>
                              </div>
                            </div>
                          </div>

                          {config.error_message && (
                            <div className="text-xs text-red-400 bg-red-500/10 p-2 rounded mb-3 border border-red-500/20">
                              {config.error_message}
                            </div>
                          )}

                          <div className="flex items-center gap-2 mt-3">
                            <Button
                              size="sm"
                              variant="ghost"
                              onClick={(e) => {
                                e.stopPropagation();
                                handleToggle(config);
                              }}
                              disabled={toggleMutation.isPending}
                              className={`text-xs ${config.enabled ? 'text-emerald-400 hover:text-emerald-300' : 'text-gray-400'}`}
                            >
                              <Power className={`w-3 h-3 mr-1`} />
                              {config.enabled ? (isZh ? '已启用' : 'Enabled') : (isZh ? '已禁用' : 'Disabled')}
                            </Button>
                            <Button
                              size="sm"
                              variant="ghost"
                              onClick={(e) => {
                                e.stopPropagation();
                                handleDelete(config);
                              }}
                              disabled={deleteMutation.isPending}
                              className="text-red-400 hover:text-red-300 text-xs"
                            >
                              <Trash2 className="w-3 h-3 mr-1" />
                              <span>{isZh ? '删除' : 'Delete'}</span>
                            </Button>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </GlassCard>
            </div>

            {/* 右侧：模型定价详情 */}
            <div className="col-span-12 lg:col-span-7">
              {selectedConfig ? (
                <ModelPricingPanel config={selectedConfig} />
              ) : (
                <GlassCard className="h-full flex items-center justify-center">
                  <div className="text-center py-20">
                    <div className="w-20 h-20 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-slate-500/20 to-gray-500/20 flex items-center justify-center">
                      <Settings className="w-10 h-10 text-gray-500" />
                    </div>
                    <p className="text-lg font-medium text-white mb-2">
                      {isZh ? '选择配置开始管理' : 'Select a Config to Manage'}
                    </p>
                    <p className="text-sm text-gray-400">
                      {isZh ? '选择左侧的API配置来管理模型定价' : 'Select an API config from the left to manage model pricing'}
                    </p>
                  </div>
                </GlassCard>
              )}
            </div>
          </div>
        )}

        {/* 添加API配置弹窗 */}
        {showAddModal && (
          <AddAPIConfigModal
            isOpen={showAddModal}
            onClose={() => setShowAddModal(false)}
          />
        )}
      </div>
    </div>
  );
}
