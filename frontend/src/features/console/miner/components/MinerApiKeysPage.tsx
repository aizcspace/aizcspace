import { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { PageLoading } from '@/components/ui/FeedbackComponents';
import { Copy, Eye, EyeOff, RefreshCw, Key, AlertCircle } from 'lucide-react';
import { getUserToken, getUserInfo, type UserToken, type UserInfo } from '../api/cliproxyApiClient';
import { useCopyToClipboard } from '@/hooks/useCopyToClipboard';
import { maskApiKey } from '@/utils/format';

export default function MinerApiKeysPage() {
  const [copy, copied] = useCopyToClipboard();

  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [tokenData, setTokenData] = useState<UserToken | null>(null);
  const [userInfo, setUserInfo] = useState<UserInfo | null>(null);
  const [showFullKey, setShowFullKey] = useState(false);

  // 加载数据
  const loadData = async () => {
    try {
      setError(null);
      const [token, info] = await Promise.all([
        getUserToken(),
        getUserInfo()
      ]);
      setTokenData(token);
      setUserInfo(info);
    } catch (err) {
      console.error('Failed to load API key data:', err);
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  // 刷新数据
  const handleRefresh = () => {
    setRefreshing(true);
    loadData();
  };

  // 复制 API Key
  const handleCopyKey = () => {
    if (tokenData?.apiKey) {
      copy(tokenData.apiKey);
    }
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
          <h1 className="text-3xl font-bold">API 密钥管理</h1>
          <p className="text-gray-600 dark:text-gray-400 mt-1">
            管理您的 CLIProxy API 访问密钥
          </p>
        </div>
        <Button
          onClick={handleRefresh}
          disabled={refreshing}
          variant="outline"
        >
          <RefreshCw className={`h-4 w-4 mr-2 ${refreshing ? 'animate-spin' : ''}`} />
          刷新
        </Button>
      </div>

      {/* API Key 卡片 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Key className="h-5 w-5 text-blue-600 dark:text-blue-400" />
              <CardTitle>您的 API 密钥</CardTitle>
            </div>
            {tokenData?.success && (
              <Badge variant="default" className="bg-green-500">
                活跃
              </Badge>
            )}
          </div>
          <CardDescription>
            使用此密钥访问 CLIProxy API 服务
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* API Key 显示 */}
          <div className="space-y-2">
            <label className="text-sm font-medium">API Key</label>
            <div className="flex gap-2">
              <Input
                type="text"
                value={tokenData?.apiKey ? (showFullKey ? tokenData.apiKey : maskApiKey(tokenData.apiKey)) : ''}
                readOnly
                className="font-mono text-sm"
              />
              <Button
                variant="outline"
                size="icon"
                onClick={() => setShowFullKey(!showFullKey)}
                title={showFullKey ? '隐藏密钥' : '显示密钥'}
              >
                {showFullKey ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </Button>
              <Button
                variant="outline"
                size="icon"
                onClick={handleCopyKey}
                title="复制密钥"
              >
                <Copy className="h-4 w-4" />
              </Button>
            </div>
            {copied && (
              <p className="text-xs text-green-600 dark:text-green-400">
                ✓ 已复制到剪贴板
              </p>
            )}
          </div>

          {/* 用户信息 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 pt-4 border-t">
            <div>
              <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                用户 ID
              </label>
              <p className="text-sm font-mono mt-1">{tokenData?.userId || '-'}</p>
            </div>
            <div>
              <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                用户名
              </label>
              <p className="text-sm font-mono mt-1">{tokenData?.username || '-'}</p>
            </div>
          </div>

          {/* 使用提示 */}
          <div className="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-4">
            <h4 className="text-sm font-medium text-blue-900 dark:text-blue-100 mb-2">
              如何使用
            </h4>
            <div className="text-xs text-blue-800 dark:text-blue-200 space-y-1">
              <p>1. 复制上方的 API Key</p>
              <p>2. 在您的应用中设置环境变量或配置文件</p>
              <p>3. 使用 API Key 调用 CLIProxy API 服务</p>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 配额信息卡片 */}
      <Card>
        <CardHeader>
          <CardTitle>配额使用情况</CardTitle>
          <CardDescription>
            查看您的 API 配额和使用统计
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {/* 总配额 */}
            <div className="space-y-2">
              <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                总配额
              </label>
              <p className="text-2xl font-bold">
                {userInfo?.user?.quota?.toLocaleString() || '0'}
              </p>
              <p className="text-xs text-gray-500">tokens</p>
            </div>

            {/* 已使用 */}
            <div className="space-y-2">
              <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                已使用
              </label>
              <p className="text-2xl font-bold text-orange-600 dark:text-orange-400">
                {userInfo?.user?.usedQuota?.toLocaleString() || '0'}
              </p>
              <p className="text-xs text-gray-500">tokens</p>
            </div>

            {/* 剩余 */}
            <div className="space-y-2">
              <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                剩余配额
              </label>
              <p className="text-2xl font-bold text-green-600 dark:text-green-400">
                {((userInfo?.user?.quota || 0) - (userInfo?.user?.usedQuota || 0)).toLocaleString()}
              </p>
              <p className="text-xs text-gray-500">tokens</p>
            </div>
          </div>

          {/* 使用率进度条 */}
          <div className="mt-6 space-y-2">
            <div className="flex justify-between text-sm">
              <span className="text-gray-600 dark:text-gray-400">使用率</span>
              <span className="font-medium">
                {userInfo?.user?.quota
                  ? ((userInfo.user.usedQuota / userInfo.user.quota) * 100).toFixed(1)
                  : '0'}%
              </span>
            </div>
            <div className="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
              <div
                className="bg-blue-600 dark:bg-blue-400 h-2 rounded-full transition-all"
                style={{
                  width: `${userInfo?.user?.quota
                    ? Math.min((userInfo.user.usedQuota / userInfo.user.quota) * 100, 100)
                    : 0}%`
                }}
              />
            </div>
          </div>

          {/* 请求统计 */}
          <div className="mt-6 pt-6 border-t">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                  总请求次数
                </label>
                <p className="text-xl font-bold mt-1">
                  {userInfo?.user?.requestCount?.toLocaleString() || '0'}
                </p>
              </div>
              <div>
                <label className="text-sm font-medium text-gray-600 dark:text-gray-400">
                  账户状态
                </label>
                <div className="mt-1">
                  <Badge
                    variant={userInfo?.user?.status === 'active' ? 'default' : 'secondary'}
                    className={userInfo?.user?.status === 'active' ? 'bg-green-500' : ''}
                  >
                    {userInfo?.user?.status === 'active' ? '正常' : userInfo?.user?.status || '未知'}
                  </Badge>
                </div>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 安全提示 */}
      <Card className="border-yellow-200 dark:border-yellow-800 bg-yellow-50 dark:bg-yellow-900/10">
        <CardHeader>
          <div className="flex items-center gap-2 text-yellow-800 dark:text-yellow-200">
            <AlertCircle className="h-5 w-5" />
            <CardTitle>安全提示</CardTitle>
          </div>
        </CardHeader>
        <CardContent className="text-sm text-yellow-800 dark:text-yellow-200 space-y-2">
          <p>• 请妥善保管您的 API Key，不要分享给他人</p>
          <p>• 不要在公开的代码仓库中提交 API Key</p>
          <p>• 建议使用环境变量或密钥管理服务存储 API Key</p>
          <p>• 如果 API Key 泄露，请立即联系管理员重置</p>
        </CardContent>
      </Card>
    </div>
  );
}
