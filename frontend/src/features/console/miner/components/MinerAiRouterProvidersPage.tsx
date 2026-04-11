import { useEffect, useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Separator } from '../../../../components/ui/separator';
import { Loader2, RefreshCw, Plus, Trash2, Power, PowerOff, TestTube, Server, Sparkles, Cpu } from 'lucide-react';
import { aiRouterManagementApi } from '../api/aiRouterManagementApi';
import { useLanguage } from '../../../../context/LanguageContext';
import { MinerAddProviderModal } from './MinerAddProviderModal';
import { motion } from 'framer-motion';

interface ProviderItem {
  id?: string;
  name: string;
  provider: string;
  models?: string[];
  enabled?: boolean;
  priority?: number;
  status?: string;
  [key: string]: any;
}

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function MinerAiRouterProvidersPage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [providers, setProviders] = useState<ProviderItem[]>([]);
  const [showAddModal, setShowAddModal] = useState(false);
  const [actionLoading, setActionLoading] = useState<string | null>(null);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const data: any = await aiRouterManagementApi.listProviders();
      if (Array.isArray(data)) {
        setProviders(data);
      } else if (Array.isArray((data as any)?.providers)) {
        setProviders((data as any).providers);
      } else {
        setProviders([]);
      }
    } catch (err: any) {
      setError(err?.message || 'Failed to load providers');
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id: string, name: string) => {
    if (!confirm(isZh ? `确定删除Provider "${name}"？` : `Delete provider "${name}"?`)) {
      return;
    }

    setActionLoading(id);
    try {
      await aiRouterManagementApi.deleteProvider(id);
      await load();
    } catch (err: any) {
      alert(err?.message || (isZh ? '删除失败' : 'Failed to delete'));
    } finally {
      setActionLoading(null);
    }
  };

  const handleToggle = async (id: string, currentEnabled: boolean) => {
    setActionLoading(id);
    try {
      await aiRouterManagementApi.toggleProvider(id, !currentEnabled);
      await load();
    } catch (err: any) {
      alert(err?.message || (isZh ? '操作失败' : 'Failed to toggle'));
    } finally {
      setActionLoading(null);
    }
  };

  const handleTest = async (id: string) => {
    setActionLoading(id);
    try {
      await aiRouterManagementApi.testProvider(id);
      alert(isZh ? 'Provider测试成功！' : 'Provider test successful!');
    } catch (err: any) {
      alert(err?.message || (isZh ? '测试失败' : 'Test failed'));
    } finally {
      setActionLoading(null);
    }
  };

  useEffect(() => {
    load();
  }, []);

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

  return (
    <div className="w-full space-y-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-purple-500 via-pink-500 to-rose-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                <Server className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? 'AI Provider 配置' : 'AI Provider Configuration'}
                </h1>
                <p className="text-sm text-gray-400">
                  {isZh ? '配置您的AI平台API Key，作为AI-ROUTER-SERVICE的上游渠道' : 'Configure your AI platform API keys as upstream channels'}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-3">
              <Button
                variant="outline"
                onClick={load}
                disabled={loading}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              >
                {loading ? <Loader2 className="w-4 h-4 mr-2 animate-spin" /> : <RefreshCw className="w-4 h-4 mr-2" />}
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              <Button
                onClick={() => setShowAddModal(true)}
                className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
              >
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '添加Provider' : 'Add Provider'}
              </Button>
            </div>
          </div>
        </GlassCard>
      </motion.div>

      {/* 错误提示 */}
      {error && (
        <motion.div
          initial={{ opacity: 0, scale: 0.95 }}
          animate={{ opacity: 1, scale: 1 }}
          className="p-4 rounded-xl bg-red-500/10 border border-red-500/30 text-red-400"
        >
          {error}
        </motion.div>
      )}

      {/* 加载状态 */}
      {loading && !providers.length && (
        <div className="flex items-center gap-2 text-gray-400 justify-center py-12">
          <Loader2 className="w-5 h-5 animate-spin" />
          {isZh ? '加载中...' : 'Loading...'}
        </div>
      )}

      {/* Provider 卡片网格 */}
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {providers.map((item, idx) => {
          const itemId = item.id || String(idx);
          const isActionLoading = actionLoading === itemId;

          return (
            <motion.div
              key={itemId}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.3, delay: idx * 0.05 }}
            >
              <GlassCard className="h-full p-5">
                {/* 头部 */}
                <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center text-2xl">
                      {getProviderIcon(item.provider)}
                    </div>
                    <div>
                      <Badge variant="secondary" className="bg-white/10 text-white border-0">
                        {item.provider || item.name}
                      </Badge>
                    </div>
                  </div>
                  <div className={`px-3 py-1 rounded-full text-xs font-medium border ${
                    item.enabled === false
                      ? 'bg-amber-500/10 text-amber-400 border-amber-500/30'
                      : 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                  }`}>
                    <span className="flex items-center gap-1">
                      <span className={`w-1.5 h-1.5 rounded-full ${item.enabled === false ? 'bg-amber-400' : 'bg-emerald-400 animate-pulse'}`} />
                      {item.enabled === false ? (isZh ? '已禁用' : 'Disabled') : (isZh ? '已启用' : 'Enabled')}
                    </span>
                  </div>
                </div>

                {/* 详情 */}
                <div className="space-y-2 text-sm mb-4">
                  {item.name && (
                    <div className="flex items-center justify-between">
                      <span className="text-gray-500">{isZh ? '名称：' : 'Name:'}</span>
                      <span className="text-gray-300">{item.name}</span>
                    </div>
                  )}
                  {item.priority !== undefined && (
                    <div className="flex items-center justify-between">
                      <span className="text-gray-500">{isZh ? '优先级：' : 'Priority:'}</span>
                      <span className="text-gray-300">{item.priority}</span>
                    </div>
                  )}
                </div>

                {/* 模型列表 */}
                {item.models && Array.isArray(item.models) && item.models.length > 0 && (
                  <div className="mb-4">
                    <p className="text-xs text-gray-500 mb-2">{isZh ? '支持模型：' : 'Models:'}</p>
                    <div className="flex flex-wrap gap-1">
                      {item.models.slice(0, 6).map((m: string) => (
                        <span key={m} className="px-2 py-1 rounded-lg bg-white/5 text-xs text-gray-400 border border-white/10">
                          {m}
                        </span>
                      ))}
                      {item.models.length > 6 && (
                        <span className="px-2 py-1 rounded-lg bg-white/5 text-xs text-gray-400 border border-white/10">
                          +{item.models.length - 6}
                        </span>
                      )}
                    </div>
                  </div>
                )}

                {/* 操作按钮 */}
                <div className="flex flex-wrap gap-2 pt-4 border-t border-white/10">
                  <Button
                    size="sm"
                    variant={item.enabled === false ? "default" : "outline"}
                    onClick={() => item.id && handleToggle(item.id, item.enabled !== false)}
                    disabled={isActionLoading || !item.id}
                    className={`flex-1 rounded-lg ${
                      item.enabled === false
                        ? 'bg-gradient-to-r from-emerald-500 to-teal-500 text-white border-0'
                        : 'border-amber-500/30 text-amber-400 hover:bg-amber-500/10'
                    }`}
                  >
                    {isActionLoading ? (
                      <Loader2 className="w-3 h-3 mr-1 animate-spin" />
                    ) : item.enabled === false ? (
                      <Power className="w-3 h-3 mr-1" />
                    ) : (
                      <PowerOff className="w-3 h-3 mr-1" />
                    )}
                    {item.enabled === false ? (isZh ? '启用' : 'Enable') : (isZh ? '禁用' : 'Disable')}
                  </Button>

                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => item.id && handleTest(item.id)}
                    disabled={isActionLoading || !item.id}
                    className="rounded-lg border-blue-500/30 text-blue-400 hover:bg-blue-500/10"
                  >
                    {isActionLoading ? (
                      <Loader2 className="w-3 h-3 mr-1 animate-spin" />
                    ) : (
                      <TestTube className="w-3 h-3 mr-1" />
                    )}
                    {isZh ? '测试' : 'Test'}
                  </Button>

                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => item.id && handleDelete(item.id, item.name)}
                    disabled={isActionLoading || !item.id}
                    className="rounded-lg border-red-500/30 text-red-400 hover:bg-red-500/10"
                  >
                    {isActionLoading ? (
                      <Loader2 className="w-3 h-3 mr-1 animate-spin" />
                    ) : (
                      <Trash2 className="w-3 h-3 mr-1" />
                    )}
                    {isZh ? '删除' : 'Delete'}
                  </Button>
                </div>
              </GlassCard>
            </motion.div>
          );
        })}
      </div>

      {/* 空状态 */}
      {!loading && !providers.length && !error && (
        <motion.div
          initial={{ opacity: 0, scale: 0.95 }}
          animate={{ opacity: 1, scale: 1 }}
        >
          <GlassCard className="p-12 text-center">
            <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
              <Server className="w-8 h-8 text-gray-400" />
            </div>
            <h3 className="text-lg font-semibold text-white mb-2">
              {isZh ? '还没有配置Provider' : 'No Providers Configured'}
            </h3>
            <p className="text-sm text-gray-400 mb-6">
              {isZh ? '添加您的AI平台API Key，开始为AI-ROUTER-SERVICE提供算力' : 'Add your AI platform API keys to start providing compute power'}
            </p>
            <Button
              onClick={() => setShowAddModal(true)}
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '添加第一个Provider' : 'Add Your First Provider'}
            </Button>
          </GlassCard>
        </motion.div>
      )}

      <MinerAddProviderModal
        isOpen={showAddModal}
        onClose={() => setShowAddModal(false)}
        onSuccess={() => load()}
      />
    </div>
  );
}
