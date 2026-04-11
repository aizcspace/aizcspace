import { useState } from 'react';
import { useLanguage } from '../../../context/LanguageContext';
import { Button } from '../../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '../../../components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '../../../services/api';
import { Key, Plus, Trash2, Copy, Eye, EyeOff, RefreshCw, Shield, Clock, Globe, Loader2 } from 'lucide-react';

// Glassmorphism styles
const glassCardClass = "bg-slate-900/50 backdrop-blur-xl border border-white/10 shadow-2xl";
const glassCardHeaderClass = "bg-gradient-to-r from-slate-800/80 to-slate-900/80 border-b border-white/10 backdrop-blur-sm";
const glassInputClass = "bg-slate-950/50 border-white/20 text-slate-100 placeholder:text-slate-500 focus:border-cyan-500/50 focus:ring-cyan-500/20";
const glassButtonOutlineClass = "border-white/20 text-slate-300 hover:bg-white/10 hover:text-white";
const glassBadgeClass = "bg-slate-800/80 border border-white/10 text-slate-300";

interface ApiKey {
  id: string;
  name: string;
  key: string;
  createdAt: string;
  lastUsed: string | null;
  permissions: string[];
  status: 'active' | 'inactive' | 'revoked';
}

interface UsageMetric {
  label: string;
  used: number;
  limit: number;
  unit: string;
  color: string;
}

interface UsageResponse {
  compute?: { used: number; limit: number; unit: string };
  storage?: { used: number; limit: number; unit: string };
  apiCalls?: { used: number; limit: number; unit: string };
  period?: string;
}

function mapApiKeyItem(item: any): ApiKey {
  return {
    id: item.id || item.key_id || '',
    name: item.name || item.key_name || '',
    key: item.key || item.key_value || '',
    createdAt: item.createdAt || item.created_at || new Date().toISOString(),
    lastUsed: item.lastUsed || item.last_used_at || null,
    permissions: item.permissions || item.scopes || [],
    status: item.status || 'active',
  };
}

export function ApiKeysPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [showKeyDialog, setShowKeyDialog] = useState(false);
  const [visibleKeys, setVisibleKeys] = useState<Set<string>>(new Set());
  const [newKeyName, setNewKeyName] = useState('');
  const [newKeyPermissions, setNewKeyPermissions] = useState<string[]>(['read']);
  const [newlyCreatedKey, setNewlyCreatedKey] = useState<string>('');
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const { data: apiKeysData, isLoading: keysLoading } = useQuery({
    queryKey: ['api-keys'],
    queryFn: async () => {
      const res = await apiClient.get<any>('/v2/user/api-keys');
      return res.data;
    },
  });

  const { data: usageData, isLoading: usageLoading } = useQuery({
    queryKey: ['usage'],
    queryFn: async () => {
      const res = await apiClient.get<UsageResponse>('/v2/user/usage');
      return res.data;
    },
  });

  const apiKeys: ApiKey[] = (apiKeysData?.items || []).map(mapApiKeyItem);

  const createMutation = useMutation({
    mutationFn: async (payload: { name: string; permissions: string[] }) => {
      const res = await apiClient.post<any>('/v2/user/api-keys', payload);
      return res.data;
    },
    onSuccess: (data) => {
      setNewlyCreatedKey(data?.key || '');
      setShowCreateDialog(false);
      setShowKeyDialog(true);
      setNewKeyName('');
      setNewKeyPermissions(['read']);
      queryClient.invalidateQueries({ queryKey: ['api-keys'] });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: async (keyId: string) => {
      await apiClient.delete(`/v2/user/api-keys/${keyId}`);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['api-keys'] });
    },
  });

  const toggleKeyVisibility = (keyId: string) => {
    const newVisible = new Set(visibleKeys);
    if (newVisible.has(keyId)) {
      newVisible.delete(keyId);
    } else {
      newVisible.add(keyId);
    }
    setVisibleKeys(newVisible);
  };

  const copyKey = async (key: string, id: string) => {
    await navigator.clipboard.writeText(key);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 2000);
  };

  const createNewKey = () => {
    createMutation.mutate({ name: newKeyName, permissions: newKeyPermissions });
  };

  const revokeKey = (keyId: string) => {
    if (confirm(isZh ? '确定要吊销此 API 密钥吗？此操作不可撤销。' : 'Are you sure you want to revoke this API key? This action cannot be undone.')) {
      deleteMutation.mutate(keyId);
    }
  };

  const deleteKey = (keyId: string) => {
    if (confirm(isZh ? '确定要删除此 API 密钥吗？此操作不可撤销。' : 'Are you sure you want to delete this API key? This action cannot be undone.')) {
      deleteMutation.mutate(keyId);
    }
  };

  const usageMetrics: UsageMetric[] = usageData
    ? [
        {
          label: isZh ? '计算时长' : 'Compute',
          used: usageData.compute?.used || 0,
          limit: usageData.compute?.limit || 1,
          unit: usageData.compute?.unit || 'hours',
          color: 'from-cyan-500 to-violet-500',
        },
        {
          label: isZh ? '存储空间' : 'Storage',
          used: usageData.storage?.used || 0,
          limit: usageData.storage?.limit || 1,
          unit: usageData.storage?.unit || 'bytes',
          color: 'from-emerald-500 to-cyan-500',
        },
        {
          label: isZh ? 'API 调用' : 'API Calls',
          used: usageData.apiCalls?.used || 0,
          limit: usageData.apiCalls?.limit || 1,
          unit: usageData.apiCalls?.unit || 'calls',
          color: 'from-amber-500 to-rose-500',
        },
      ]
    : [];

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString(isZh ? 'zh-CN' : 'en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const maskKey = (key: string) => {
    return `${key.slice(0, 12)}...${key.slice(-4)}`;
  };

  const getStatusBadge = (status: ApiKey['status']) => {
    const styles = {
      active: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30',
      inactive: 'bg-amber-500/20 text-amber-400 border-amber-500/30',
      revoked: 'bg-rose-500/20 text-rose-400 border-rose-500/30',
    };
    const labels = {
      active: isZh ? '活跃' : 'Active',
      inactive: isZh ? '停用' : 'Inactive',
      revoked: isZh ? '已吊销' : 'Revoked',
    };
    return (
      <Badge className={`${styles[status]} border`}>
        {labels[status]}
      </Badge>
    );
  };

  return (
    <div className="min-h-screen bg-slate-950 p-4 md:p-6">
      {/* Header */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-slate-100 mb-2">
          {isZh ? 'API 密钥管理' : 'API Key Management'}
        </h1>
        <p className="text-slate-400">
          {isZh ? '管理您的 API 密钥，查看使用统计和控制访问权限' : 'Manage your API keys, view usage statistics and control access permissions'}
        </p>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <Card className={glassCardClass}>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">{isZh ? '总密钥数' : 'Total Keys'}</p>
                <p className="text-3xl font-bold text-slate-100">{apiKeys.length}</p>
              </div>
              <Key className="w-8 h-8 text-cyan-400" />
            </div>
          </CardContent>
        </Card>
        <Card className={glassCardClass}>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">{isZh ? '活跃密钥' : 'Active Keys'}</p>
                <p className="text-3xl font-bold text-emerald-400">{apiKeys.filter(k => k.status === 'active').length}</p>
              </div>
              <Shield className="w-8 h-8 text-emerald-400" />
            </div>
          </CardContent>
        </Card>
        <Card className={glassCardClass}>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">{isZh ? '今日请求' : 'Today\'s Requests'}</p>
                <p className="text-3xl font-bold text-violet-400">
                  {usageLoading ? '-' : (usageData?.apiCalls?.used?.toLocaleString() || '0')}
                </p>
              </div>
              <RefreshCw className="w-8 h-8 text-violet-400" />
            </div>
          </CardContent>
        </Card>
        <Card className={glassCardClass}>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">{isZh ? '最后使用' : 'Last Used'}</p>
                <p className="text-lg font-bold text-slate-100">
                  {(() => {
                    const dates = apiKeys.map(k => k.lastUsed).filter(Boolean) as string[];
                    if (dates.length === 0) return isZh ? '从未' : 'Never';
                    const latest = new Date(Math.max(...dates.map(d => new Date(d).getTime())));
                    return latest.toLocaleDateString(isZh ? 'zh-CN' : 'en-US', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
                  })()}
                </p>
              </div>
              <Clock className="w-8 h-8 text-amber-400" />
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Main Content */}
      <Tabs defaultValue="keys" className="space-y-6">
        <TabsList className="bg-slate-900/50 border border-white/10">
          <TabsTrigger value="keys" className="data-[state=active]:bg-cyan-600 data-[state=active]:text-white">
            {isZh ? 'API 密钥' : 'API Keys'}
          </TabsTrigger>
          <TabsTrigger value="usage" className="data-[state=active]:bg-cyan-600 data-[state=active]:text-white">
            {isZh ? '使用统计' : 'Usage Statistics'}
          </TabsTrigger>
          <TabsTrigger value="docs" className="data-[state=active]:bg-cyan-600 data-[state=active]:text-white">
            {isZh ? 'API 文档' : 'API Documentation'}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="keys" className="space-y-6">
          <div className="flex justify-between items-center">
            <h2 className="text-xl font-semibold text-slate-100">{isZh ? '我的 API 密钥' : 'My API Keys'}</h2>
            <Button
              onClick={() => setShowCreateDialog(true)}
              className="bg-cyan-600 hover:bg-cyan-500 text-white"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建新密钥' : 'Create New Key'}
            </Button>
          </div>

          <div className="space-y-4">
            {keysLoading ? (
              <div className="flex items-center justify-center py-12">
                <Loader2 className="w-8 h-8 text-cyan-400 animate-spin" />
              </div>
            ) : apiKeys.length === 0 ? (
              <div className="text-center py-12 text-slate-400">
                {isZh ? '暂无 API 密钥' : 'No API keys yet'}
              </div>
            ) : (
              apiKeys.map((apiKey) => (
                <Card key={apiKey.id} className={glassCardClass}>
                  <CardContent className="p-6">
                    <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
                      <div className="flex-1">
                        <div className="flex items-center gap-3 mb-2">
                          <h3 className="text-lg font-semibold text-slate-100">{apiKey.name}</h3>
                          {getStatusBadge(apiKey.status)}
                        </div>
                        <div className="flex items-center gap-2 font-mono text-sm text-slate-400">
                          <Key className="w-4 h-4" />
                          {visibleKeys.has(apiKey.id) ? apiKey.key : maskKey(apiKey.key)}
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => toggleKeyVisibility(apiKey.id)}
                            className="h-6 w-6 p-0 text-slate-400 hover:text-slate-200"
                          >
                            {visibleKeys.has(apiKey.id) ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                          </Button>
                        </div>
                        <div className="flex flex-wrap gap-4 mt-3 text-sm text-slate-400">
                          <span className="flex items-center gap-1">
                            <Clock className="w-3 h-3" />
                            {isZh ? '创建于' : 'Created'}: {formatDate(apiKey.createdAt)}
                          </span>
                          <span className="flex items-center gap-1">
                            <RefreshCw className="w-3 h-3" />
                            {isZh ? '最后使用' : 'Last used'}: {apiKey.lastUsed ? formatDate(apiKey.lastUsed) : (isZh ? '从未' : 'Never')}
                          </span>
                          <span className="flex items-center gap-1">
                            <Shield className="w-3 h-3" />
                            {isZh ? '权限' : 'Permissions'}: {apiKey.permissions.join(', ')}
                          </span>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => copyKey(apiKey.key, apiKey.id)}
                          className={glassButtonOutlineClass}
                        >
                          {copiedId === apiKey.id ? (
                            <>{isZh ? '已复制' : 'Copied'}</>
                          ) : (
                            <><Copy className="w-4 h-4 mr-1" />{isZh ? '复制' : 'Copy'}</>
                          )}
                        </Button>
                        {apiKey.status !== 'revoked' && (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => revokeKey(apiKey.id)}
                            disabled={deleteMutation.isPending}
                            className="border-rose-500/30 text-rose-400 hover:bg-rose-500/20"
                          >
                            {isZh ? '吊销' : 'Revoke'}
                          </Button>
                        )}
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => deleteKey(apiKey.id)}
                          disabled={deleteMutation.isPending}
                          className="border-rose-500/30 text-rose-400 hover:bg-rose-500/20"
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))
            )}
          </div>
        </TabsContent>

        <TabsContent value="usage" className="space-y-6">
          <Card className={glassCardClass}>
            <CardHeader className={glassCardHeaderClass}>
              <CardTitle className="text-slate-100 flex items-center gap-2">
                <Globe className="w-5 h-5 text-cyan-400" />
                {isZh ? '资源使用统计' : 'Resource Usage Statistics'}
                {usageData?.period && (
                  <span className="text-sm font-normal text-slate-400 ml-2">
                    ({usageData.period})
                  </span>
                )}
              </CardTitle>
            </CardHeader>
            <CardContent className="p-6">
              {usageLoading ? (
                <div className="flex items-center justify-center py-12">
                  <Loader2 className="w-8 h-8 text-cyan-400 animate-spin" />
                </div>
              ) : (
                <>
                  <div className="space-y-6">
                    {usageMetrics.map((metric) => {
                      const pct = metric.limit > 0 ? Math.min((metric.used / metric.limit) * 100, 100) : 0;
                      return (
                        <div key={metric.label}>
                          <div className="flex justify-between text-sm mb-2">
                            <span className="text-slate-300">{metric.label}</span>
                            <span className="text-slate-200">
                              {metric.used.toLocaleString()} / {metric.limit.toLocaleString()} {metric.unit}
                            </span>
                          </div>
                          <div className="flex items-center gap-4">
                            <div className="flex-1 h-8 bg-slate-950/50 rounded-full overflow-hidden border border-white/10">
                              <div
                                className={`h-full bg-gradient-to-r ${metric.color} rounded-full transition-all`}
                                style={{ width: `${pct}%` }}
                              />
                            </div>
                            <div className="w-16 text-right text-sm text-slate-200">
                              {pct.toFixed(0)}%
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                  <div className="mt-6 pt-6 border-t border-white/10 text-sm text-slate-400">
                    {isZh ? '数据来自 /v2/user/usage' : 'Data from /v2/user/usage'}
                  </div>
                </>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="docs" className="space-y-6">
          <Card className={glassCardClass}>
            <CardHeader className={glassCardHeaderClass}>
              <CardTitle className="text-slate-100">{isZh ? 'API 文档' : 'API Documentation'}</CardTitle>
            </CardHeader>
            <CardContent className="p-6 space-y-6">
              <div>
                <h3 className="text-lg font-semibold text-slate-100 mb-2">{isZh ? '基础 URL' : 'Base URL'}</h3>
                <code className="block p-3 bg-slate-950/50 rounded-lg border border-white/10 text-cyan-400 font-mono">
                  https://api.gaas-platform.com/v1
                </code>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-slate-100 mb-2">{isZh ? '认证' : 'Authentication'}</h3>
                <p className="text-slate-400 mb-2">{isZh ? '在请求头中包含您的 API 密钥:' : 'Include your API key in the request header:'}</p>
                <code className="block p-3 bg-slate-950/50 rounded-lg border border-white/10 text-slate-300 font-mono">
                  Authorization: Bearer {'<your-api-key>'}
                </code>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-slate-100 mb-2">{isZh ? '示例请求' : 'Example Request'}</h3>
                <pre className="p-3 bg-slate-950/50 rounded-lg border border-white/10 text-slate-300 font-mono text-sm overflow-x-auto">
{`curl -X GET \\
  https://api.gaas-platform.com/v1/user/profile \\
  -H 'Authorization: Bearer ak_live_...'`}
                </pre>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Create Key Dialog */}
      <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-slate-100">{isZh ? '创建新的 API 密钥' : 'Create New API Key'}</DialogTitle>
            <DialogDescription className="text-slate-400">
              {isZh ? '为您的应用程序生成一个新的 API 密钥' : 'Generate a new API key for your application'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div>
              <label className="text-sm text-slate-400 mb-2 block">{isZh ? '密钥名称' : 'Key Name'}</label>
              <Input
                value={newKeyName}
                onChange={(e) => setNewKeyName(e.target.value)}
                placeholder={isZh ? '例如：生产环境密钥' : 'e.g., Production Key'}
                className={glassInputClass}
              />
            </div>
            <div>
              <label className="text-sm text-slate-400 mb-2 block">{isZh ? '权限' : 'Permissions'}</label>
              <Select
                value={newKeyPermissions.join(',')}
                onValueChange={(value) => setNewKeyPermissions(value.split(','))}
              >
                <SelectTrigger className={glassInputClass}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-900 border-white/10">
                  <SelectItem value="read">{isZh ? '只读 (Read)' : 'Read Only'}</SelectItem>
                  <SelectItem value="read,write">{isZh ? '读写 (Read & Write)' : 'Read & Write'}</SelectItem>
                  <SelectItem value="read,write,execute">{isZh ? '完全访问 (Full Access)' : 'Full Access'}</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="flex justify-end gap-3">
            <Button variant="outline" onClick={() => setShowCreateDialog(false)} className={glassButtonOutlineClass}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={createNewKey}
              disabled={!newKeyName || createMutation.isPending}
              className="bg-cyan-600 hover:bg-cyan-500 text-white"
            >
              {createMutation.isPending ? (
                <><Loader2 className="w-4 h-4 mr-2 animate-spin" />{isZh ? '创建中...' : 'Creating...'}</>
              ) : (
                isZh ? '创建密钥' : 'Create Key'
              )}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Show New Key Dialog */}
      <Dialog open={showKeyDialog} onOpenChange={setShowKeyDialog}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-slate-100">{isZh ? '您的 API 密钥' : 'Your API Key'}</DialogTitle>
            <DialogDescription className="text-slate-400">
              {isZh ? '请立即复制此密钥。出于安全考虑，它将只显示一次。' : 'Please copy this key immediately. For security reasons, it will only be shown once.'}
            </DialogDescription>
          </DialogHeader>
          <div className="py-4">
            <div className="p-4 bg-amber-500/10 border border-amber-500/30 rounded-lg">
              <code className="block text-amber-300 font-mono break-all">{newlyCreatedKey}</code>
            </div>
          </div>
          <div className="flex justify-end gap-3">
            <Button
              variant="outline"
              onClick={() => copyKey(newlyCreatedKey, 'new')}
              className={glassButtonOutlineClass}
            >
              <Copy className="w-4 h-4 mr-2" />
              {copiedId === 'new' ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制密钥' : 'Copy Key')}
            </Button>
            <Button onClick={() => setShowKeyDialog(false)} className="bg-cyan-600 hover:bg-cyan-500 text-white">
              {isZh ? '完成' : 'Done'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default ApiKeysPage;
