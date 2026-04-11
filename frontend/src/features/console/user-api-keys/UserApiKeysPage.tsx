import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import {
  Key,
  Plus,
  Copy,
  Trash2,
  Eye,
  EyeOff,
  Code,
  RefreshCw,
  AlertCircle,
  CheckCircle2,
} from 'lucide-react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

interface UserApiKey {
  id: string;
  api_key: string;
  api_key_hash: string;
  name: string;
  is_active: boolean;
  last_used_at: string | null;
  created_at: string;
  expires_at: string | null;
}

export function UserApiKeysPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const queryClient = useQueryClient();

  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [newKeyName, setNewKeyName] = useState('');
  const [createdKey, setCreatedKey] = useState<string | null>(null);
  const [showCreatedKey, setShowCreatedKey] = useState(false);
  const [deleteKeyId, setDeleteKeyId] = useState<string | null>(null);
  const [visibleKeys, setVisibleKeys] = useState<Set<string>>(new Set());

  // 获取API密钥列表
  const { data: apiKeys, isLoading } = useQuery<UserApiKey[]>({
    queryKey: ['user-api-keys'],
    queryFn: async () => {
      const res = await apiClient.get('/api/v1/users/api-keys');
      return res.data;
    },
  });

  // 生成新密钥
  const createKeyMutation = useMutation({
    mutationFn: async (name: string) => {
      const res = await apiClient.post('/api/v1/users/api-keys/generate', { name });
      return res.data;
    },
    onSuccess: (data) => {
      setCreatedKey(data.api_key);
      setShowCreatedKey(true);
      setNewKeyName('');
      queryClient.invalidateQueries({ queryKey: ['user-api-keys'] });
      toast({
        title: isZh ? '密钥创建成功' : 'API Key Created',
        description: isZh ? '请立即复制密钥，此密钥只显示一次' : 'Please copy the key immediately. It will only be shown once.',
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '创建失败' : 'Creation Failed',
        description: error.response?.data?.message || error.message,
        variant: 'destructive',
      });
    },
  });

  // 删除密钥
  const deleteKeyMutation = useMutation({
    mutationFn: async (keyId: string) => {
      await apiClient.delete(`/api/v1/users/api-keys/${keyId}`);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['user-api-keys'] });
      toast({
        title: isZh ? '删除成功' : 'Deleted Successfully',
        description: isZh ? 'API密钥已删除' : 'API key has been deleted',
      });
      setDeleteKeyId(null);
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '删除失败' : 'Deletion Failed',
        description: error.response?.data?.message || error.message,
        variant: 'destructive',
      });
    },
  });

  const handleCreateKey = () => {
    if (!newKeyName.trim()) {
      toast({
        title: isZh ? '请输入密钥名称' : 'Please Enter Key Name',
        variant: 'destructive',
      });
      return;
    }
    createKeyMutation.mutate(newKeyName);
  };

  const handleCopyKey = (key: string) => {
    navigator.clipboard.writeText(key);
    toast({
      title: isZh ? '已复制' : 'Copied',
      description: isZh ? '密钥已复制到剪贴板' : 'API key copied to clipboard',
    });
  };

  const toggleKeyVisibility = (keyId: string) => {
    setVisibleKeys((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(keyId)) {
        newSet.delete(keyId);
      } else {
        newSet.add(keyId);
      }
      return newSet;
    });
  };

  const formatDate = (dateString: string | null) => {
    if (!dateString) return isZh ? '从未使用' : 'Never used';
    const date = new Date(dateString);
    const now = new Date();
    const diff = now.getTime() - date.getTime();
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (minutes < 1) return isZh ? '刚刚' : 'Just now';
    if (minutes < 60) return isZh ? `${minutes}分钟前` : `${minutes} min ago`;
    if (hours < 24) return isZh ? `${hours}小时前` : `${hours} hours ago`;
    return isZh ? `${days}天前` : `${days} days ago`;
  };

  const maskApiKey = (key: string) => {
    return key.substring(0, 12) + '...';
  };

  return (
    <div className="p-6 space-y-6">
      {/* 头部 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">
            {isZh ? 'API密钥管理' : 'API Key Management'}
          </h1>
          <p className="text-gray-500 mt-1">
            {isZh ? '管理您的AI调用密钥' : 'Manage your AI API keys'}
          </p>
        </div>
        <Button onClick={() => setShowCreateDialog(true)} size="lg">
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '生成新密钥' : 'Generate New Key'}
        </Button>
      </div>

      {/* 警告提示 */}
      <Card className="border-orange-200 bg-orange-50">
        <CardContent className="p-4">
          <div className="flex items-start space-x-3">
            <AlertCircle className="w-5 h-5 text-orange-600 mt-0.5" />
            <div>
              <h3 className="font-semibold text-orange-900">
                {isZh ? '安全提示' : 'Security Notice'}
              </h3>
              <p className="text-sm text-orange-800 mt-1">
                {isZh
                  ? '请妥善保管您的API密钥。密钥只在创建时显示一次，删除后无法恢复。请勿在公开场合分享您的密钥。'
                  : 'Keep your API keys secure. Keys are only shown once upon creation and cannot be recovered after deletion. Never share your keys publicly.'}
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 密钥列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Key className="w-5 h-5 mr-2" />
            {isZh ? '您的API密钥' : 'Your API Keys'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-3">
              {[1, 2, 3].map((i) => (
                <div key={i} className="h-16 bg-gray-100 rounded-lg animate-pulse" />
              ))}
            </div>
          ) : apiKeys && apiKeys.length > 0 ? (
            <div className="space-y-3">
              {apiKeys.map((key) => (
                <div
                  key={key.id}
                  className="border rounded-lg p-4 hover:bg-gray-50 transition-colors"
                >
                  <div className="flex items-center justify-between">
                    <div className="flex-1">
                      <div className="flex items-center space-x-3">
                        <h3 className="font-semibold text-gray-900">{key.name}</h3>
                        {key.is_active ? (
                          <Badge className="bg-green-100 text-green-800">
                            {isZh ? '活跃' : 'Active'}
                          </Badge>
                        ) : (
                          <Badge variant="secondary">{isZh ? '已禁用' : 'Disabled'}</Badge>
                        )}
                      </div>
                      <div className="flex items-center space-x-4 mt-2">
                        <div className="flex items-center space-x-2">
                          <code className="text-sm bg-gray-100 px-2 py-1 rounded font-mono">
                            {visibleKeys.has(key.id) ? key.api_key : maskApiKey(key.api_key)}
                          </code>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => toggleKeyVisibility(key.id)}
                          >
                            {visibleKeys.has(key.id) ? (
                              <EyeOff className="w-4 h-4" />
                            ) : (
                              <Eye className="w-4 h-4" />
                            )}
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleCopyKey(key.api_key)}
                          >
                            <Copy className="w-4 h-4" />
                          </Button>
                        </div>
                        <div className="text-sm text-gray-500">
                          {isZh ? '最后使用: ' : 'Last used: '}
                          {formatDate(key.last_used_at)}
                        </div>
                        <div className="text-sm text-gray-500">
                          {isZh ? '创建于: ' : 'Created: '}
                          {new Date(key.created_at).toLocaleDateString()}
                        </div>
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => setDeleteKeyId(key.id)}
                      className="text-red-600 hover:text-red-700 hover:bg-red-50"
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="text-center py-12">
              <Key className="w-12 h-12 text-gray-400 mx-auto mb-4" />
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                {isZh ? '暂无API密钥' : 'No API Keys Yet'}
              </h3>
              <p className="text-gray-500 mb-4">
                {isZh ? '创建您的第一个密钥以开始使用AI API' : 'Create your first key to start using AI APIs'}
              </p>
              <Button onClick={() => setShowCreateDialog(true)}>
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '创建密钥' : 'Create Key'}
              </Button>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 使用示例 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Code className="w-5 h-5 mr-2" />
            {isZh ? '使用示例' : 'Usage Examples'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Tabs defaultValue="curl">
            <TabsList className="grid w-full grid-cols-3">
              <TabsTrigger value="curl">cURL</TabsTrigger>
              <TabsTrigger value="python">Python</TabsTrigger>
              <TabsTrigger value="nodejs">Node.js</TabsTrigger>
            </TabsList>

            <TabsContent value="curl" className="space-y-4">
              <div className="bg-gray-900 text-gray-100 p-4 rounded-lg font-mono text-sm overflow-x-auto">
                <pre>{`curl -X POST https://api.aizcspace.com/v1/chat/completions \\
  -H "Content-Type: application/json" \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -d '{
    "model": "gpt-4o",
    "messages": [
      {"role": "user", "content": "Hello!"}
    ],
    "payment_token": "AIT"
  }'`}</pre>
              </div>
            </TabsContent>

            <TabsContent value="python" className="space-y-4">
              <div className="bg-gray-900 text-gray-100 p-4 rounded-lg font-mono text-sm overflow-x-auto">
                <pre>{`import openai

openai.api_key = "YOUR_API_KEY"
openai.api_base = "https://api.aizcspace.com/v1"

response = openai.ChatCompletion.create(
    model="gpt-4o",
    messages=[
        {"role": "user", "content": "Hello!"}
    ]
)

print(response.choices[0].message.content)`}</pre>
              </div>
            </TabsContent>

            <TabsContent value="nodejs" className="space-y-4">
              <div className="bg-gray-900 text-gray-100 p-4 rounded-lg font-mono text-sm overflow-x-auto">
                <pre>{`const OpenAI = require('openai');

const openai = new OpenAI({
  apiKey: 'YOUR_API_KEY',
  baseURL: 'https://api.aizcspace.com/v1'
});

const response = await openai.chat.completions.create({
  model: 'gpt-4o',
  messages: [
    { role: 'user', content: 'Hello!' }
  ]
});

console.log(response.choices[0].message.content);`}</pre>
              </div>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>

      {/* 创建密钥对话框 */}
      <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{isZh ? '生成新密钥' : 'Generate New API Key'}</DialogTitle>
            <DialogDescription>
              {isZh
                ? '为您的密钥设置一个描述性名称，以便于识别其用途。'
                : 'Set a descriptive name for your key to identify its purpose.'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div>
              <label className="text-sm font-medium text-gray-700">
                {isZh ? '密钥名称' : 'Key Name'}
              </label>
              <Input
                placeholder={isZh ? '例如: Production Server' : 'e.g., Production Server'}
                value={newKeyName}
                onChange={(e) => setNewKeyName(e.target.value)}
                className="mt-1"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowCreateDialog(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleCreateKey} disabled={createKeyMutation.isPending}>
              {createKeyMutation.isPending && <RefreshCw className="w-4 h-4 mr-2 animate-spin" />}
              {isZh ? '生成' : 'Generate'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 显示创建的密钥 */}
      <Dialog open={showCreatedKey} onOpenChange={setShowCreatedKey}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle className="flex items-center text-green-600">
              <CheckCircle2 className="w-5 h-5 mr-2" />
              {isZh ? '密钥创建成功' : 'API Key Created Successfully'}
            </DialogTitle>
            <DialogDescription>
              {isZh
                ? '请立即复制您的密钥。出于安全考虑，此密钥只会显示一次。'
                : 'Please copy your key immediately. For security reasons, it will only be shown once.'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="bg-gray-100 p-4 rounded-lg">
              <code className="text-sm font-mono break-all">{createdKey}</code>
            </div>
            <Button onClick={() => createdKey && handleCopyKey(createdKey)} className="w-full">
              <Copy className="w-4 h-4 mr-2" />
              {isZh ? '复制密钥' : 'Copy Key'}
            </Button>
          </div>
          <DialogFooter>
            <Button onClick={() => setShowCreatedKey(false)}>
              {isZh ? '我已保存' : "I've Saved It"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <AlertDialog open={!!deleteKeyId} onOpenChange={() => setDeleteKeyId(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{isZh ? '确认删除' : 'Confirm Deletion'}</AlertDialogTitle>
            <AlertDialogDescription>
              {isZh
                ? '删除此密钥后，使用该密钥的所有应用将无法访问API。此操作不可撤销。'
                : 'After deleting this key, all applications using it will lose API access. This action cannot be undone.'}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{isZh ? '取消' : 'Cancel'}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => deleteKeyId && deleteKeyMutation.mutate(deleteKeyId)}
              className="bg-red-600 hover:bg-red-700"
            >
              {isZh ? '删除' : 'Delete'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}

export default UserApiKeysPage;
