import { useState, useMemo, useEffect } from 'react';
import { useParams, useSearchParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useQuery, useMutation } from '@tanstack/react-query';
import { ArrowLeft, CheckCircle, Zap, AlertCircle, Users, Activity, BarChart3, Info, Server, Clock, TrendingUp, Award, Shield } from 'lucide-react';
import { Card, CardHeader, CardTitle, CardContent } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { useLanguage } from '../../../context/LanguageContext';
import { fetchModelDetail, fetchAIModels, saveModelPreference, getModelPreference } from './api/modelApi';
import { ModelDetail } from './types';
import { useToast } from '@/hooks/use-toast';

export function ModelDetailPage() {
  const { modelId } = useParams<{ modelId: string }>();
  const navigation = useNavigationAdapter();
  const [searchParams] = useSearchParams();
  const { isZh } = useLanguage();
  const [selectedProviderType, setSelectedProviderType] = useState<'all' | 'official' | 'community'>('all');
  const [isModelSelected, setIsModelSelected] = useState(false);
  const [activeTab, setActiveTab] = useState<'overview' | 'miners' | 'stats'>('overview');
  const { toast } = useToast();

  // 从 URL 参数设置初始标签页
  useEffect(() => {
    const tab = searchParams.get('tab');
    if (tab === 'miners' || tab === 'stats') {
      setActiveTab(tab);
    }
  }, [searchParams]);

  // 获取模型详情
  const { data: modelDetail, isLoading } = useQuery({
    queryKey: ['model-detail', modelId],
    queryFn: () => fetchModelDetail(modelId!),
    enabled: !!modelId,
    retry: 2,
  });

  // 从列表API获取模型信息（作为fallback）
  const { data: modelsList } = useQuery({
    queryKey: ['ai-models'],
    queryFn: () => fetchAIModels({ limit: 1000 }),
    staleTime: 5 * 60 * 1000,
  });

  // 合并数据：优先使用detail，fallback到list
  const model = useMemo(() => {
    if (modelDetail) return modelDetail;
    if (modelsList && modelId) {
      const found = modelsList.find(m => m.id === modelId);
      if (found) {
        // 将AIModel转换为ModelDetail格式
        return {
          id: found.id,
          name: found.name,
          provider: found.provider,
          category: found.category,
          capabilities: found.capabilities || [],
          description: found.description,
          descriptionEn: found.description,
          pricing: {
            official: {
              input: 0,
              output: 0,
              currency: 'USD',
              unit: '1M tokens',
              updatedAt: new Date().toISOString(),
              source: 'Bifrost',
            },
          },
          providers: found.miners?.map((m: { id: string; name: string; latency: number; uptime: number; stability: number; maxConcurrency: number }) => ({
            id: m.id,
            type: 'community' as const,
            name: m.name,
            pricing: {
              price: 0,
              currency: 'USD',
              unit: '1M tokens',
            },
            performance: {
              latency: m.latency,
              availability: m.uptime,
              successRate: m.stability,
            },
            reputation: {
              score: m.reputation,
              reviews: 0,
            },
          })) || [],
          stats: {
            calls24h: found.usage,
            avgLatency: parseInt(found.latency) || 100,
            successRate: 98,
          },
        } as ModelDetail;
      }
    }
    return null;
  }, [modelDetail, modelsList, modelId]);

  // 获取用户的模型偏好（检查是否已选择此模型）
  const { data: preference } = useQuery({
    queryKey: ['model-preference'],
    queryFn: () => getModelPreference({ preference_type: 'default' }),
  });

  useEffect(() => {
    if (preference && preference.model_id === modelId) {
      setIsModelSelected(true);
    }
  }, [preference, modelId]);

  // 保存模型偏好的mutation
  const savePreferenceMutation = useMutation({
    mutationFn: saveModelPreference,
    onSuccess: () => {
      setIsModelSelected(true);
      toast({
        title: isZh ? '模型已选择' : 'Model Selected',
        description: isZh ? '已保存您的模型偏好' : 'Your model preference has been saved',
      });
    },
    onError: () => {
      setIsModelSelected(false);
      toast({
        title: isZh ? '保存失败' : 'Save Failed',
        description: isZh ? '无法保存模型偏好，请稍后重试' : 'Failed to save model preference',
        variant: 'destructive',
      });
    },
  });

  // 等待两个查询都完成（detail 可能失败，但 list 可能有数据）
  if (isLoading && !modelsList) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-indigo-100 p-4">
        <div className="max-w-full mx-auto space-y-6">
          <div className="h-8 w-32 bg-slate-200 rounded animate-pulse" />
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-lg">
            <CardContent className="p-6 space-y-4">
              <div className="flex items-center gap-4">
                <div className="w-16 h-16 bg-slate-200 rounded-xl animate-pulse" />
                <div className="flex-1 space-y-2">
                  <div className="h-6 bg-slate-200 rounded animate-pulse w-1/3" />
                  <div className="h-4 bg-slate-200 rounded animate-pulse w-1/4" />
                </div>
              </div>
              <div className="h-20 bg-slate-200 rounded animate-pulse" />
            </CardContent>
          </Card>
        </div>
      </div>
    );
  }

  if (!model) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-indigo-100 p-4 flex items-center justify-center">
        <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-lg max-w-md">
          <CardContent className="py-16">
            <div className="text-center">
              <div className="w-20 h-20 bg-gradient-to-r from-red-200 to-red-300 rounded-full flex items-center justify-center mx-auto mb-6">
                <AlertCircle className="w-10 h-10 text-red-600" />
              </div>
              <h3 className="text-xl font-bold text-slate-900 mb-3">
                {isZh ? '模型未找到' : 'Model Not Found'}
              </h3>
              <p className="text-slate-600 mb-6">
                {isZh ? '无法加载模型详情，请返回列表重试' : 'Failed to load model details'}
              </p>
              <Button onClick={() => navigation.replace('/console/ai-model-market')}>
                <ArrowLeft className="w-4 h-4 mr-2" />
                {isZh ? '返回列表' : 'Back to List'}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>
    );
  }

  const filteredProviders = (model.providers || []).filter(p => {
    if (selectedProviderType === 'all') return true;
    return p.type === selectedProviderType;
  });

  // 矿工统计数据
  const minerStats = useMemo(() => {
    if (!model) return { total: 0, official: 0, community: 0, avgLatency: 0, avgAvailability: 0 };
    const providers = model.providers || [];
    const communityProviders = providers.filter(p => p.type === 'community');
    const officialProviders = providers.filter(p => p.type === 'official');

    return {
      total: providers.length,
      official: officialProviders.length,
      community: communityProviders.length,
      avgLatency: communityProviders.length > 0
        ? Math.round(communityProviders.reduce((sum, p) => sum + p.performance.latency, 0) / communityProviders.length)
        : 0,
      avgReputation: communityProviders.length > 0
        ? (communityProviders.reduce((sum, p) => sum + (p.reputation?.score || 0), 0) / communityProviders.length).toFixed(1)
        : '0',
      avgUptime: communityProviders.length > 0
        ? (communityProviders.reduce((sum, p) => sum + p.performance.availability, 0) / communityProviders.length).toFixed(1)
        : '0',
    };
  }, [model?.providers]);

  const formatStars = (score: number) => {
    const fullStars = Math.floor(score);
    return '⭐'.repeat(fullStars) + (score % 1 >= 0.5 ? '⭐' : '');
  };

  const formatPrice = (price: number, currency: string) => {
    return `${price.toFixed(3)} ${currency}`;
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-indigo-100 p-4">
      <div className="max-w-full mx-auto">
        {/* Header */}
        <div className="mb-6">
          <Button
            variant="outline"
            onClick={() => navigation.push('/console/ai-model-market')}
            className="mb-4"
          >
            <ArrowLeft className="w-4 h-4 mr-2" />
            {isZh ? '返回' : 'Back'}
          </Button>

          <div className="bg-white/80 backdrop-blur-sm rounded-xl p-6 shadow-lg">
            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center gap-4">
                <div className="w-16 h-16 bg-gradient-to-r from-green-500 to-emerald-500 rounded-xl flex items-center justify-center text-4xl">
                  🤖
                </div>
                <div>
                  <h1 className="text-3xl font-bold text-slate-900">{model.name}</h1>
                  <p className="text-lg text-slate-600">{model.provider}</p>
                </div>
              </div>
              <Button
                size="lg"
                className={`${
                  isModelSelected
                    ? 'bg-green-600 hover:bg-green-700 text-white'
                    : 'bg-blue-600 hover:bg-blue-700 text-white'
                }`}
                onClick={() => {
                  if (!isModelSelected) {
                    savePreferenceMutation.mutate({
                      model_id: model.id,
                      preference_type: 'default',
                    });
                  } else {
                    setIsModelSelected(false);
                  }
                }}
                disabled={savePreferenceMutation.isPending}
              >
                {savePreferenceMutation.isPending ? (
                  <>{isZh ? '保存中...' : 'Saving...'}</>
                ) : (
                  <>
                    <Zap className="w-5 h-5 mr-2" />
                    {isModelSelected ? (isZh ? '✓ 使用中' : '✓ In Use') : (isZh ? '使用此模型' : 'Use This Model')}
                  </>
                )}
              </Button>
            </div>
            <div className="flex flex-wrap gap-2">
              {(model.capabilities || []).map((cap) => (
                <Badge key={cap} variant="secondary" className="bg-blue-100 text-blue-700">
                  {cap}
                </Badge>
              ))}
            </div>
            <p className="mt-4 text-slate-700">
              {isZh ? model.description : model.descriptionEn}
            </p>
          </div>
        </div>

        {/* Tab Navigation */}
        <div className="mb-6">
          <div className="flex gap-2 bg-white/80 backdrop-blur-sm rounded-lg p-1 shadow-lg">
            {[
              { id: 'overview', label: isZh ? '概览' : 'Overview', icon: Info },
              { id: 'miners', label: isZh ? '矿工详情' : 'Miner Details', icon: Users },
              { id: 'stats', label: isZh ? '使用统计' : 'Statistics', icon: BarChart3 },
            ].map((tab) => {
              const Icon = tab.icon;
              return (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id as 'overview' | 'miners' | 'stats')}
                  className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition-colors flex-1 ${
                    activeTab === tab.id
                      ? 'bg-blue-500 text-white'
                      : 'text-slate-700 hover:bg-slate-100'
                  }`}
                >
                  <Icon className="w-4 h-4" />
                  {tab.label}
                </button>
              );
            })}
          </div>
        </div>

        {/* Overview Tab */}
        {activeTab === 'overview' && (
        <>
        {/* Official Pricing */}
        {model.pricing?.official && (
          <Card className="mb-6 border-0 shadow-lg bg-white/80 backdrop-blur-sm">
            <CardHeader>
              <CardTitle className="text-xl font-bold">
                {isZh ? '官方价格（实时）' : 'Official Pricing (Real-time)'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 gap-4 mb-4">
                <div>
                  <p className="text-sm text-slate-600">{isZh ? '输入' : 'Input'}</p>
                  <p className="text-2xl font-bold text-slate-900">
                    ${model.pricing.official.input.toFixed(3)} / {model.pricing.official.unit}
                  </p>
                </div>
                <div>
                  <p className="text-sm text-slate-600">{isZh ? '输出' : 'Output'}</p>
                  <p className="text-2xl font-bold text-slate-900">
                    ${model.pricing.official.output.toFixed(3)} / {model.pricing.official.unit}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-4 text-sm text-slate-500">
                <span>{isZh ? '数据来源' : 'Source'}: {model.pricing.official.source}</span>
                <span>
                  {isZh ? '更新时间' : 'Updated'}: {new Date(model.pricing.official.updatedAt).toLocaleString()}
                </span>
              </div>
            </CardContent>
          </Card>
        )}

        {/* Provider List */}
        {filteredProviders.length > 0 && (
        <Card className="mb-6 border-0 shadow-lg bg-white/80 backdrop-blur-sm">
          <CardHeader>
            <CardTitle className="text-xl font-bold">
              {isZh ? '提供商列表' : 'Provider List'}
            </CardTitle>
            <div className="flex gap-2 mt-4">
              {(['all', 'official', 'community'] as const).map((type) => (
                <button
                  key={type}
                  onClick={() => setSelectedProviderType(type)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                    selectedProviderType === type
                      ? 'bg-blue-500 text-white'
                      : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                  }`}
                >
                  {type === 'all' ? (isZh ? '全部' : 'All') :
                   type === 'official' ? (isZh ? '官方' : 'Official') :
                   (isZh ? '社区矿工' : 'Community Miners')}
                </button>
              ))}
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {filteredProviders.map((provider) => (
                <div
                  key={provider.id}
                  className="border border-slate-200 rounded-lg p-4 hover:shadow-md transition-shadow"
                >
                  <div className="flex items-start justify-between mb-3">
                    <div className="flex-1">
                      <div className="flex items-center gap-2">
                        <h3 className="font-semibold text-lg">
                          {provider.type === 'official' ? '✅' : '👥'} {provider.name}
                        </h3>
                        {provider.type === 'official' && (
                          <Badge className="bg-blue-100 text-blue-700">
                            {isZh ? '官方' : 'Official'}
                          </Badge>
                        )}
                      </div>
                      {provider.reputation && (
                        <div className="flex items-center gap-2 mt-1">
                          <span className="text-sm">{formatStars(provider.reputation.score)}</span>
                          <span className="text-xs text-slate-500">
                            ({provider.reputation.score}/5, {provider.reputation.reviews} {isZh ? '评价' : 'reviews'})
                          </span>
                        </div>
                      )}
                    </div>
                  </div>

                  <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                    <div>
                      <p className="text-slate-600">{isZh ? '价格' : 'Price'}</p>
                      <p className="font-semibold text-blue-600">
                        {formatPrice(provider.pricing.price, provider.pricing.currency)} / {provider.pricing.unit}
                      </p>
                      {provider.discount && (
                        <Badge variant="secondary" className="bg-red-100 text-red-700 text-xs mt-1">
                          {provider.discount} OFF
                        </Badge>
                      )}
                    </div>
                    <div>
                      <p className="text-slate-600">{isZh ? '延迟' : 'Latency'}</p>
                      <p className="font-semibold">{provider.performance.latency}ms</p>
                    </div>
                    <div>
                      <p className="text-slate-600">{isZh ? '可用性' : 'Availability'}</p>
                      <p className="font-semibold">{provider.performance.availability}%</p>
                    </div>
                    <div>
                      <p className="text-slate-600">{isZh ? '成功率' : 'Success Rate'}</p>
                      <p className="font-semibold text-green-600">{provider.performance.successRate}%</p>
                    </div>
                  </div>

                  {provider.staking && (
                    <div className="mt-3 pt-3 border-t border-slate-200">
                      <p className="text-xs text-slate-600">
                        {isZh ? '质押' : 'Staking'}: <span className="font-semibold">{provider.staking.amount.toLocaleString()} {provider.staking.token}</span>
                      </p>
                    </div>
                  )}
                </div>
              ))}
            </div>

            <div className="mt-6 p-4 bg-blue-50 rounded-lg border border-blue-200">
              <p className="text-sm text-blue-900 flex items-center gap-2">
                <CheckCircle className="w-4 h-4" />
                {isZh ? '💡 提示: 网关会自动路由到最优提供商，无需手动选择' : '💡 Tip: Gateway automatically routes to the optimal provider'}
              </p>
            </div>
          </CardContent>
        </Card>
        )}

        {/* Usage Statistics */}
        {model.stats && (
          <Card className="border-0 shadow-lg bg-white/80 backdrop-blur-sm">
            <CardHeader>
              <CardTitle className="text-xl font-bold">
                {isZh ? '使用统计' : 'Usage Statistics'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-3 gap-4">
                <div className="text-center">
                  <p className="text-sm text-slate-600">{isZh ? '24小时调用' : '24h Calls'}</p>
                  <p className="text-2xl font-bold text-slate-900">{model.stats.calls24h.toLocaleString()}</p>
                </div>
                <div className="text-center">
                  <p className="text-sm text-slate-600">{isZh ? '平均延迟' : 'Avg Latency'}</p>
                  <p className="text-2xl font-bold text-slate-900">{model.stats.avgLatency}ms</p>
                </div>
                <div className="text-center">
                  <p className="text-sm text-slate-600">{isZh ? '成功率' : 'Success Rate'}</p>
                  <p className="text-2xl font-bold text-green-600">{model.stats.successRate}%</p>
                </div>
              </div>
            </CardContent>
          </Card>
        )}
        </>
        )}

        {/* Miners Tab */}
        {activeTab === 'miners' && (
        <>
        {/* Miner Stats Overview */}
        <Card className="mb-6 border-0 shadow-lg bg-white/80 backdrop-blur-sm">
          <CardHeader>
            <CardTitle className="text-xl font-bold flex items-center gap-2">
              <Users className="w-5 h-5" />
              {isZh ? '矿工概览' : 'Miner Overview'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              <div className="bg-blue-50 rounded-lg p-4 text-center">
                <div className="flex items-center justify-center gap-2 mb-2">
                  <Server className="w-5 h-5 text-blue-600" />
                  <span className="text-sm text-slate-600">{isZh ? '总矿工数' : 'Total Miners'}</span>
                </div>
                <p className="text-2xl font-bold text-slate-900">{minerStats.total}</p>
              </div>
              <div className="bg-green-50 rounded-lg p-4 text-center">
                <div className="flex items-center justify-center gap-2 mb-2">
                  <Shield className="w-5 h-5 text-green-600" />
                  <span className="text-sm text-slate-600">{isZh ? '官方' : 'Official'}</span>
                </div>
                <p className="text-2xl font-bold text-slate-900">{minerStats.official}</p>
              </div>
              <div className="bg-purple-50 rounded-lg p-4 text-center">
                <div className="flex items-center justify-center gap-2 mb-2">
                  <Users className="w-5 h-5 text-purple-600" />
                  <span className="text-sm text-slate-600">{isZh ? '社区' : 'Community'}</span>
                </div>
                <p className="text-2xl font-bold text-slate-900">{minerStats.community}</p>
              </div>
              <div className="bg-orange-50 rounded-lg p-4 text-center">
                <div className="flex items-center justify-center gap-2 mb-2">
                  <Clock className="w-5 h-5 text-orange-600" />
                  <span className="text-sm text-slate-600">{isZh ? '平均延迟' : 'Avg Latency'}</span>
                </div>
                <p className="text-2xl font-bold text-slate-900">{minerStats.avgLatency}ms</p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Provider Type Filter */}
        <Card className="mb-6 border-0 shadow-lg bg-white/80 backdrop-blur-sm">
          <CardHeader>
            <CardTitle className="text-xl font-bold">
              {isZh ? '提供商列表' : 'Provider List'}
            </CardTitle>
            <div className="flex gap-2 mt-4">
              {(['all', 'official', 'community'] as const).map((type) => (
                <button
                  key={type}
                  onClick={() => setSelectedProviderType(type)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                    selectedProviderType === type
                      ? 'bg-blue-500 text-white'
                      : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                  }`}
                >
                  {type === 'all' ? (isZh ? '全部' : 'All') :
                   type === 'official' ? (isZh ? '官方' : 'Official') :
                   (isZh ? '社区矿工' : 'Community Miners')}
                </button>
              ))}
            </div>
          </CardHeader>
          <CardContent>
            {filteredProviders.length === 0 ? (
              <div className="text-center py-8 text-slate-500">
                {isZh ? '暂无提供商数据' : 'No provider data available'}
              </div>
            ) : (
              <div className="space-y-4">
                {filteredProviders.map((provider) => (
                  <div
                    key={provider.id}
                    className="border border-slate-200 rounded-lg p-4 hover:shadow-md transition-shadow"
                  >
                    <div className="flex items-start justify-between mb-3">
                      <div className="flex-1">
                        <div className="flex items-center gap-2">
                          <h3 className="font-semibold text-lg">
                            {provider.type === 'official' ? '✅' : '👥'} {provider.name}
                          </h3>
                          {provider.type === 'official' ? (
                            <Badge className="bg-blue-100 text-blue-700">
                              {isZh ? '官方' : 'Official'}
                            </Badge>
                          ) : (
                            <Badge className="bg-purple-100 text-purple-700">
                              {isZh ? '社区' : 'Community'}
                            </Badge>
                          )}
                        </div>
                        {provider.reputation && (
                          <div className="flex items-center gap-2 mt-1">
                            <span className="text-sm">{formatStars(provider.reputation.score)}</span>
                            <span className="text-xs text-slate-500">
                              ({provider.reputation.score}/5, {provider.reputation.reviews} {isZh ? '评价' : 'reviews'})
                            </span>
                          </div>
                        )}
                      </div>
                    </div>

                    <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                      <div>
                        <p className="text-slate-600">{isZh ? '价格' : 'Price'}</p>
                        <p className="font-semibold text-blue-600">
                          {formatPrice(provider.pricing.price, provider.pricing.currency)} / {provider.pricing.unit}
                        </p>
                        {provider.discount && (
                          <Badge variant="secondary" className="bg-red-100 text-red-700 text-xs mt-1">
                            {provider.discount} OFF
                          </Badge>
                        )}
                      </div>
                      <div>
                        <p className="text-slate-600">{isZh ? '延迟' : 'Latency'}</p>
                        <p className="font-semibold">{provider.performance.latency}ms</p>
                      </div>
                      <div>
                        <p className="text-slate-600">{isZh ? '可用性' : 'Availability'}</p>
                        <p className="font-semibold">{provider.performance.availability}%</p>
                      </div>
                      <div>
                        <p className="text-slate-600">{isZh ? '成功率' : 'Success Rate'}</p>
                        <p className="font-semibold text-green-600">{provider.performance.successRate}%</p>
                      </div>
                    </div>

                    {provider.staking && (
                      <div className="mt-3 pt-3 border-t border-slate-200">
                        <p className="text-xs text-slate-600">
                          {isZh ? '质押' : 'Staking'}: <span className="font-semibold">{provider.staking.amount.toLocaleString()} {provider.staking.token}</span>
                        </p>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}

            <div className="mt-6 p-4 bg-blue-50 rounded-lg border border-blue-200">
              <p className="text-sm text-blue-900 flex items-center gap-2">
                <CheckCircle className="w-4 h-4" />
                {isZh ? '💡 提示: 网关会自动路由到最优提供商，无需手动选择' : '💡 Tip: Gateway automatically routes to the optimal provider'}
              </p>
            </div>
          </CardContent>
        </Card>
        </>
        )}

        {/* Stats Tab */}
        {activeTab === 'stats' && (
        <>
        {/* Usage Statistics */}
        {model.stats && (
        <Card className="mb-6 border-0 shadow-lg bg-white/80 backdrop-blur-sm">
          <CardHeader>
            <CardTitle className="text-xl font-bold flex items-center gap-2">
              <Activity className="w-5 h-5" />
              {isZh ? '使用统计' : 'Usage Statistics'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-3 gap-4">
              <div className="bg-gradient-to-br from-blue-50 to-blue-100 rounded-lg p-6 text-center">
                <TrendingUp className="w-8 h-8 text-blue-600 mx-auto mb-2" />
                <p className="text-sm text-slate-600">{isZh ? '24小时调用' : '24h Calls'}</p>
                <p className="text-3xl font-bold text-slate-900">{model.stats.calls24h.toLocaleString()}</p>
              </div>
              <div className="bg-gradient-to-br from-green-50 to-green-100 rounded-lg p-6 text-center">
                <Clock className="w-8 h-8 text-green-600 mx-auto mb-2" />
                <p className="text-sm text-slate-600">{isZh ? '平均延迟' : 'Avg Latency'}</p>
                <p className="text-3xl font-bold text-slate-900">{model.stats.avgLatency}ms</p>
              </div>
              <div className="bg-gradient-to-br from-emerald-50 to-emerald-100 rounded-lg p-6 text-center">
                <Award className="w-8 h-8 text-emerald-600 mx-auto mb-2" />
                <p className="text-sm text-slate-600">{isZh ? '成功率' : 'Success Rate'}</p>
                <p className="text-3xl font-bold text-green-600">{model.stats.successRate}%</p>
              </div>
            </div>
          </CardContent>
        </Card>
        )}

        {/* Provider Performance Comparison */}
        <Card className="border-0 shadow-lg bg-white/80 backdrop-blur-sm">
          <CardHeader>
            <CardTitle className="text-xl font-bold">
              {isZh ? '提供商性能对比' : 'Provider Performance Comparison'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {filteredProviders.length === 0 ? (
              <div className="text-center py-8 text-slate-500">
                {isZh ? '暂无提供商数据' : 'No provider data available'}
              </div>
            ) : (
              <div className="space-y-4">
                {filteredProviders
                  .sort((a, b) => a.performance.latency - b.performance.latency)
                  .map((provider, index) => (
                  <div
                    key={provider.id}
                    className="flex items-center gap-4 p-4 bg-slate-50 rounded-lg"
                  >
                    <div className="w-8 h-8 rounded-full bg-blue-500 text-white flex items-center justify-center font-bold">
                      {index + 1}
                    </div>
                    <div className="flex-1">
                      <div className="flex items-center gap-2">
                        <span className="font-semibold">{provider.name}</span>
                        {provider.type === 'official' ? (
                          <Badge className="bg-blue-100 text-blue-700 text-xs">
                            {isZh ? '官方' : 'Official'}
                          </Badge>
                        ) : (
                          <Badge className="bg-purple-100 text-purple-700 text-xs">
                            {isZh ? '社区' : 'Community'}
                          </Badge>
                        )}
                      </div>
                      <div className="flex gap-4 text-sm text-slate-600 mt-1">
                        <span>{isZh ? '延迟' : 'Latency'}: {provider.performance.latency}ms</span>
                        <span>{isZh ? '可用性' : 'Availability'}: {provider.performance.availability}%</span>
                        <span>{isZh ? '成功率' : 'Success'}: {provider.performance.successRate}%</span>
                      </div>
                    </div>
                    <div className="text-right">
                      <div className="font-semibold text-blue-600">
                        {formatPrice(provider.pricing.price, provider.pricing.currency)}
                      </div>
                      <div className="text-xs text-slate-500">/{provider.pricing.unit}</div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
        </>
        )}
      </div>
    </div>
  );
}
