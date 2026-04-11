import { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import { PageLoading } from '@/components/ui/FeedbackComponents';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Plus, RefreshCw, Trash2, Edit, CheckCircle, XCircle, AlertCircle } from 'lucide-react';
import { aiRouterManagementApi } from '../api/aiRouterManagementApi';

interface Provider {
  id: string;
  provider: 'openai' | 'claude' | 'gemini' | 'azure';
  name: string;
  apiKey: string;
  baseUrl?: string;
  models?: string[];
  priority?: number;
  enabled: boolean;
  status?: 'active' | 'error' | 'testing';
}

export default function MinerAiProvidersPage() {

  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [providers, setProviders] = useState<Provider[]>([]);

  // 对话框状态
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);
  const [isEditDialogOpen, setIsEditDialogOpen] = useState(false);
  const [editingProvider, setEditingProvider] = useState<Provider | null>(null);

  // 表单状态
  const [formData, setFormData] = useState({
    provider: 'openai' as 'openai' | 'claude' | 'gemini' | 'azure',
    name: '',
    apiKey: '',
    baseUrl: '',
    models: '',
    priority: 1,
    enabled: true,
  });

  // 加载提供商列表
  const loadProviders = async () => {
    try {
      setError(null);
      const data = await aiRouterManagementApi.listProviders();
      setProviders(data as Provider[]);
    } catch (err) {
      console.error('Failed to load providers:', err);
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadProviders();
  }, []);

  // 刷新列表
  const handleRefresh = () => {
    setRefreshing(true);
    loadProviders();
  };

  // 添加提供商
  const handleAddProvider = async () => {
    try {
      await aiRouterManagementApi.addProvider({
        provider: formData.provider,
        name: formData.name,
        apiKey: formData.apiKey,
        baseUrl: formData.baseUrl || undefined,
        models: formData.models ? formData.models.split(',').map(m => m.trim()) : undefined,
        priority: formData.priority,
        enabled: formData.enabled,
      });
      setIsAddDialogOpen(false);
      resetForm();
      loadProviders();
    } catch (err) {
      console.error('Failed to add provider:', err);
      alert('添加失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 更新提供商
  const handleUpdateProvider = async () => {
    if (!editingProvider) return;

    try {
      await aiRouterManagementApi.updateProvider(editingProvider.id, {
        name: formData.name,
        apiKey: formData.apiKey,
        baseUrl: formData.baseUrl || undefined,
        models: formData.models ? formData.models.split(',').map(m => m.trim()) : undefined,
        priority: formData.priority,
        enabled: formData.enabled,
      });
      setIsEditDialogOpen(false);
      setEditingProvider(null);
      resetForm();
      loadProviders();
    } catch (err) {
      console.error('Failed to update provider:', err);
      alert('更新失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 删除提供商
  const handleDeleteProvider = async (id: string) => {
    if (!confirm('确定要删除此提供商吗？')) return;

    try {
      await aiRouterManagementApi.deleteProvider(id);
      loadProviders();
    } catch (err) {
      console.error('Failed to delete provider:', err);
      alert('删除失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 切换启用状态
  const handleToggleProvider = async (id: string, enabled: boolean) => {
    try {
      await aiRouterManagementApi.toggleProvider(id, enabled);
      loadProviders();
    } catch (err) {
      console.error('Failed to toggle provider:', err);
      alert('切换失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 测试提供商
  const handleTestProvider = async (id: string) => {
    try {
      await aiRouterManagementApi.testProvider(id);
      alert('测试成功！');
      loadProviders();
    } catch (err) {
      console.error('Failed to test provider:', err);
      alert('测试失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 打开编辑对话框
  const openEditDialog = (provider: Provider) => {
    setEditingProvider(provider);
    setFormData({
      provider: provider.provider,
      name: provider.name,
      apiKey: provider.apiKey,
      baseUrl: provider.baseUrl || '',
      models: provider.models?.join(', ') || '',
      priority: provider.priority || 1,
      enabled: provider.enabled,
    });
    setIsEditDialogOpen(true);
  };

  // 重置表单
  const resetForm = () => {
    setFormData({
      provider: 'openai',
      name: '',
      apiKey: '',
      baseUrl: '',
      models: '',
      priority: 1,
      enabled: true,
    });
  };

  // 获取提供商图标
  const getProviderIcon = (provider: string) => {
    const icons: Record<string, string> = {
      openai: '🤖',
      claude: '🧠',
      gemini: '✨',
      azure: '☁️',
    };
    return icons[provider] || '🔧';
  };

  if (loading) {
    return <PageLoading />;
  }

  if (error) {
    return (
      <div className="w-full px-4 py-6">
        <Card className="border-red-200 dark:border-red-800">
          <CardHeader>
            <div className="flex items-center gap-2 text-red-600 dark:text-red-400">
              <AlertCircle className="h-5 w-5" />
              <CardTitle>加载失败</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-gray-600 dark:text-gray-400 mb-4">{error}</p>
            <Button onClick={handleRefresh} variant="outline">
              <RefreshCw className="h-4 w-4 mr-2" />
              重试
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="w-full px-4 py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold">AI 提供商配置</h1>
          <p className="text-gray-600 dark:text-gray-400 mt-1">
            管理您的 AI 模型提供商和 API 配置
          </p>
        </div>
        <div className="flex gap-2">
          <Button
            onClick={handleRefresh}
            disabled={refreshing}
            variant="outline"
          >
            <RefreshCw className={`h-4 w-4 mr-2 ${refreshing ? 'animate-spin' : ''}`} />
            刷新
          </Button>
          <Button onClick={() => setIsAddDialogOpen(true)}>
            <Plus className="h-4 w-4 mr-2" />
            添加提供商
          </Button>
        </div>
      </div>

      {/* 提供商列表 */}
      {providers.length === 0 ? (
        <Card>
          <CardContent className="py-12 text-center">
            <p className="text-gray-500 dark:text-gray-400 mb-4">
              还没有配置任何 AI 提供商
            </p>
            <Button onClick={() => setIsAddDialogOpen(true)}>
              <Plus className="h-4 w-4 mr-2" />
              添加第一个提供商
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {providers.map((provider) => (
            <Card key={provider.id} className="relative">
              <CardHeader>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="text-2xl">{getProviderIcon(provider.provider)}</span>
                    <div>
                      <CardTitle className="text-lg">{provider.name}</CardTitle>
                      <CardDescription className="capitalize">
                        {provider.provider}
                      </CardDescription>
                    </div>
                  </div>
                  <Switch
                    checked={provider.enabled}
                    onCheckedChange={(checked) => handleToggleProvider(provider.id, checked)}
                  />
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                {/* 状态 */}
                <div className="flex items-center gap-2">
                  {provider.enabled ? (
                    <Badge variant="default" className="bg-green-500">
                      <CheckCircle className="h-3 w-3 mr-1" />
                      已启用
                    </Badge>
                  ) : (
                    <Badge variant="secondary">
                      <XCircle className="h-3 w-3 mr-1" />
                      已禁用
                    </Badge>
                  )}
                  {provider.priority && (
                    <Badge variant="outline">
                      优先级: {provider.priority}
                    </Badge>
                  )}
                </div>

                {/* 模型列表 */}
                {provider.models && provider.models.length > 0 && (
                  <div>
                    <Label className="text-xs text-gray-600 dark:text-gray-400">
                      支持的模型
                    </Label>
                    <div className="flex flex-wrap gap-1 mt-1">
                      {provider.models.slice(0, 3).map((model, idx) => (
                        <Badge key={idx} variant="outline" className="text-xs">
                          {model}
                        </Badge>
                      ))}
                      {provider.models.length > 3 && (
                        <Badge variant="outline" className="text-xs">
                          +{provider.models.length - 3}
                        </Badge>
                      )}
                    </div>
                  </div>
                )}

                {/* Base URL */}
                {provider.baseUrl && (
                  <div>
                    <Label className="text-xs text-gray-600 dark:text-gray-400">
                      Base URL
                    </Label>
                    <p className="text-xs font-mono mt-1 truncate">
                      {provider.baseUrl}
                    </p>
                  </div>
                )}

                {/* 操作按钮 */}
                <div className="flex gap-2 pt-2 border-t">
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleTestProvider(provider.id)}
                    className="flex-1"
                  >
                    测试
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => openEditDialog(provider)}
                  >
                    <Edit className="h-4 w-4" />
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleDeleteProvider(provider.id)}
                    className="text-red-600 hover:text-red-700"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* 添加提供商对话框 */}
      <Dialog open={isAddDialogOpen} onOpenChange={setIsAddDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>添加 AI 提供商</DialogTitle>
            <DialogDescription>
              配置新的 AI 模型提供商
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>提供商类型</Label>
                <Select
                  value={formData.provider}
                  onValueChange={(value: any) => setFormData({ ...formData, provider: value })}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="openai">OpenAI</SelectItem>
                    <SelectItem value="claude">Claude</SelectItem>
                    <SelectItem value="gemini">Gemini</SelectItem>
                    <SelectItem value="azure">Azure OpenAI</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label>名称</Label>
                <Input
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder="例如: OpenAI GPT-4"
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label>API Key</Label>
              <Input
                type="password"
                value={formData.apiKey}
                onChange={(e) => setFormData({ ...formData, apiKey: e.target.value })}
                placeholder="sk-..."
              />
            </div>
            <div className="space-y-2">
              <Label>Base URL (可选)</Label>
              <Input
                value={formData.baseUrl}
                onChange={(e) => setFormData({ ...formData, baseUrl: e.target.value })}
                placeholder="https://api.openai.com/v1"
              />
            </div>
            <div className="space-y-2">
              <Label>支持的模型 (可选，逗号分隔)</Label>
              <Input
                value={formData.models}
                onChange={(e) => setFormData({ ...formData, models: e.target.value })}
                placeholder="gpt-4, gpt-3.5-turbo"
              />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>优先级</Label>
                <Input
                  type="number"
                  value={formData.priority}
                  onChange={(e) => setFormData({ ...formData, priority: parseInt(e.target.value) })}
                  min={1}
                />
              </div>
              <div className="flex items-center space-x-2 pt-8">
                <Switch
                  checked={formData.enabled}
                  onCheckedChange={(checked) => setFormData({ ...formData, enabled: checked })}
                />
                <Label>启用</Label>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsAddDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={handleAddProvider}>
              添加
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 编辑提供商对话框 */}
      <Dialog open={isEditDialogOpen} onOpenChange={setIsEditDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>编辑 AI 提供商</DialogTitle>
            <DialogDescription>
              修改提供商配置
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>名称</Label>
              <Input
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label>API Key</Label>
              <Input
                type="password"
                value={formData.apiKey}
                onChange={(e) => setFormData({ ...formData, apiKey: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label>Base URL (可选)</Label>
              <Input
                value={formData.baseUrl}
                onChange={(e) => setFormData({ ...formData, baseUrl: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label>支持的模型 (可选，逗号分隔)</Label>
              <Input
                value={formData.models}
                onChange={(e) => setFormData({ ...formData, models: e.target.value })}
              />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>优先级</Label>
                <Input
                  type="number"
                  value={formData.priority}
                  onChange={(e) => setFormData({ ...formData, priority: parseInt(e.target.value) })}
                  min={1}
                />
              </div>
              <div className="flex items-center space-x-2 pt-8">
                <Switch
                  checked={formData.enabled}
                  onCheckedChange={(checked) => setFormData({ ...formData, enabled: checked })}
                />
                <Label>启用</Label>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsEditDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={handleUpdateProvider}>
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
