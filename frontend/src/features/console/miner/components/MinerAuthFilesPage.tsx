import { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Textarea } from '@/components/ui/textarea';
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
import { Upload, RefreshCw, Trash2, FileText, AlertCircle, CheckCircle } from 'lucide-react';
import { saveCredentials, type CredentialsPayload } from '../api/cliproxyApiClient';

interface AuthFile {
  id: string;
  provider: string;
  label: string;
  type: string;
  createdAt: string;
  status: 'active' | 'expired' | 'error';
  expiresAt?: string;
}

export default function MinerAuthFilesPage() {

  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [authFiles, setAuthFiles] = useState<AuthFile[]>([]);

  // 对话框状态
  const [isUploadDialogOpen, setIsUploadDialogOpen] = useState(false);

  // 表单状态
  const [formData, setFormData] = useState({
    provider: 'google',
    label: '',
    credentials: '',
  });

  // 模拟加载认证文件列表
  const loadAuthFiles = async () => {
    try {
      setError(null);
      // 这里应该调用实际的 API
      // 目前使用模拟数据
      setAuthFiles([
        {
          id: '1',
          provider: 'google',
          label: 'Google OAuth',
          type: 'oauth2',
          createdAt: new Date().toISOString(),
          status: 'active',
          expiresAt: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        },
      ]);
    } catch (err) {
      console.error('Failed to load auth files:', err);
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadAuthFiles();
  }, []);

  // 刷新列表
  const handleRefresh = () => {
    setRefreshing(true);
    loadAuthFiles();
  };

  // 上传认证文件
  const handleUploadCredentials = async () => {
    try {
      let credentials;
      try {
        credentials = JSON.parse(formData.credentials);
      } catch (e) {
        alert('凭证格式错误，请输入有效的 JSON');
        return;
      }

      const payload: CredentialsPayload = {
        provider: formData.provider,
        credentials,
      };

      await saveCredentials(payload);
      setIsUploadDialogOpen(false);
      resetForm();
      loadAuthFiles();
      alert('认证文件上传成功！');
    } catch (err) {
      console.error('Failed to upload credentials:', err);
      alert('上传失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 删除认证文件
  const handleDeleteAuthFile = async (id: string) => {
    if (!confirm('确定要删除此认证文件吗？')) return;

    try {
      // 这里应该调用实际的删除 API
      setAuthFiles(authFiles.filter(f => f.id !== id));
      alert('删除成功！');
    } catch (err) {
      console.error('Failed to delete auth file:', err);
      alert('删除失败: ' + (err instanceof Error ? err.message : '未知错误'));
    }
  };

  // 重置表单
  const resetForm = () => {
    setFormData({
      provider: 'google',
      label: '',
      credentials: '',
    });
  };

  // 获取提供商图标
  const getProviderIcon = (provider: string) => {
    const icons: Record<string, string> = {
      google: '🔵',
      github: '⚫',
      microsoft: '🟦',
      facebook: '🔷',
    };
    return icons[provider] || '🔐';
  };

  // 获取状态徽章
  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'active':
        return (
          <Badge variant="default" className="bg-green-500">
            <CheckCircle className="h-3 w-3 mr-1" />
            活跃
          </Badge>
        );
      case 'expired':
        return (
          <Badge variant="secondary">
            <AlertCircle className="h-3 w-3 mr-1" />
            已过期
          </Badge>
        );
      case 'error':
        return (
          <Badge variant="destructive">
            <AlertCircle className="h-3 w-3 mr-1" />
            错误
          </Badge>
        );
      default:
        return <Badge variant="outline">{status}</Badge>;
    }
  };

  // 格式化日期
  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    });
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
          <h1 className="text-3xl font-bold">认证文件管理</h1>
          <p className="text-gray-600 dark:text-gray-400 mt-1">
            管理 OAuth 认证凭证和服务账号文件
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
          <Button onClick={() => setIsUploadDialogOpen(true)}>
            <Upload className="h-4 w-4 mr-2" />
            上传凭证
          </Button>
        </div>
      </div>

      {/* 使用说明 */}
      <Card className="border-blue-200 dark:border-blue-800 bg-blue-50 dark:bg-blue-900/10">
        <CardHeader>
          <CardTitle className="text-blue-900 dark:text-blue-100">
            使用说明
          </CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-blue-800 dark:text-blue-200 space-y-2">
          <p>• 支持上传 OAuth 2.0 认证凭证（Google, GitHub, Microsoft 等）</p>
          <p>• 凭证格式为 JSON，包含 access_token, refresh_token 等字段</p>
          <p>• 系统会自动刷新即将过期的 token</p>
          <p>• 请确保凭证具有必要的 API 访问权限</p>
        </CardContent>
      </Card>

      {/* 认证文件列表 */}
      {authFiles.length === 0 ? (
        <Card>
          <CardContent className="py-12 text-center">
            <FileText className="h-12 w-12 mx-auto text-gray-400 mb-4" />
            <p className="text-gray-500 dark:text-gray-400 mb-4">
              还没有上传任何认证文件
            </p>
            <Button onClick={() => setIsUploadDialogOpen(true)}>
              <Upload className="h-4 w-4 mr-2" />
              上传第一个凭证
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {authFiles.map((file) => (
            <Card key={file.id}>
              <CardHeader>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="text-2xl">{getProviderIcon(file.provider)}</span>
                    <div>
                      <CardTitle className="text-lg">{file.label}</CardTitle>
                      <CardDescription className="capitalize">
                        {file.provider} • {file.type}
                      </CardDescription>
                    </div>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                {/* 状态 */}
                <div className="flex items-center gap-2">
                  {getStatusBadge(file.status)}
                </div>

                {/* 时间信息 */}
                <div className="space-y-2 text-sm">
                  <div>
                    <Label className="text-xs text-gray-600 dark:text-gray-400">
                      创建时间
                    </Label>
                    <p className="text-xs mt-1">{formatDate(file.createdAt)}</p>
                  </div>
                  {file.expiresAt && (
                    <div>
                      <Label className="text-xs text-gray-600 dark:text-gray-400">
                        过期时间
                      </Label>
                      <p className="text-xs mt-1">{formatDate(file.expiresAt)}</p>
                    </div>
                  )}
                </div>

                {/* 操作按钮 */}
                <div className="flex gap-2 pt-2 border-t">
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleDeleteAuthFile(file.id)}
                    className="flex-1 text-red-600 hover:text-red-700"
                  >
                    <Trash2 className="h-4 w-4 mr-1" />
                    删除
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* 上传凭证对话框 */}
      <Dialog open={isUploadDialogOpen} onOpenChange={setIsUploadDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>上传认证凭证</DialogTitle>
            <DialogDescription>
              上传 OAuth 2.0 认证凭证或服务账号文件
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>提供商</Label>
              <Select
                value={formData.provider}
                onValueChange={(value) => setFormData({ ...formData, provider: value })}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="google">Google</SelectItem>
                  <SelectItem value="github">GitHub</SelectItem>
                  <SelectItem value="microsoft">Microsoft</SelectItem>
                  <SelectItem value="facebook">Facebook</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>标签 (可选)</Label>
              <Input
                value={formData.label}
                onChange={(e) => setFormData({ ...formData, label: e.target.value })}
                placeholder="例如: 生产环境 Google OAuth"
              />
            </div>
            <div className="space-y-2">
              <Label>凭证 JSON</Label>
              <Textarea
                value={formData.credentials}
                onChange={(e) => setFormData({ ...formData, credentials: e.target.value })}
                placeholder={`{
  "access_token": "ya29...",
  "refresh_token": "1//...",
  "expires_at": 1234567890,
  "account_id": "user@example.com"
}`}
                rows={10}
                className="font-mono text-xs"
              />
              <p className="text-xs text-gray-500">
                请粘贴完整的 OAuth 凭证 JSON 对象
              </p>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsUploadDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={handleUploadCredentials}>
              上传
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
