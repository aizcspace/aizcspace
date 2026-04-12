import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Plus,
  Trash2,
  RefreshCw,
  CheckCircle,
  XCircle,
  AlertCircle,
  Server,
  Key,
  TestTube,
  Loader2,
  ExternalLink,
  Shield,
  Clock,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useToast } from '@/hooks/use-toast';
import {
  fetchAccounts,
  createAccount,
  deleteAccount,
  testAccount,
  fetchAccountHealth,
  type MinerAccount,
  type CreateAccountRequest,
} from '../api/minerV2Api';
import { MinerLayout } from '../components/MinerLayout';
import { OAuthLoginButton } from '../components/OAuthLoginButton';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 提供商图标映射
const providerIcons: Record<string, string> = {
  claude: '🟣',
  openai: '🟢',
  gemini: '🔵',
  doubao: '🟡',
  other: '⚪',
};

// 提供商名称映射
const providerNames: Record<string, string> = {
  claude: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  doubao: '豆包',
  other: '其他',
};

// 状态样式映射
const statusStyles: Record<string, { bg: string; text: string; icon: React.ReactNode }> = {
  active: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', icon: <CheckCircle className="w-3 h-3" /> },
  pending: { bg: 'bg-yellow-500/20', text: 'text-yellow-400', icon: <Clock className="w-3 h-3" /> },
  error: { bg: 'bg-red-500/20', text: 'text-red-400', icon: <XCircle className="w-3 h-3" /> },
  disabled: { bg: 'bg-gray-500/20', text: 'text-gray-400', icon: <AlertCircle className="w-3 h-3" /> },
  rate_limited: { bg: 'bg-orange-500/20', text: 'text-orange-400', icon: <AlertCircle className="w-3 h-3" /> },
};

// 状态文本映射
const statusNames: Record<string, string> = {
  active: '正常',
  pending: '待验证',
  error: '错误',
  disabled: '已禁用',
  rate_limited: '限流中',
};

export default function MinerAccountsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);
  const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
  const [selectedAccount, setSelectedAccount] = useState<MinerAccount | null>(null);
  const [testingAccountId, setTestingAccountId] = useState<string | null>(null);

  // 表单状态
  const [formData, setFormData] = useState<CreateAccountRequest>({
    provider: 'openai',
    account_type: 'pro',
    account_name: '',
    api_key: '',
    api_endpoint: '',
    max_concurrency: 10,
  });

  // 查询账号列表
  const { data: accounts = [], isLoading, isError, error, refetch } = useQuery({
    queryKey: ['miner-accounts'],
    queryFn: fetchAccounts,
  });

  // 创建账号
  const createMutation = useMutation({
    mutationFn: createAccount,
    onSuccess: () => {
      toast({
        title: '添加成功',
        description: 'AI账号已添加并进入验证流程',
      });
      setIsAddDialogOpen(false);
      resetForm();
      queryClient.invalidateQueries({ queryKey: ['miner-accounts'] });
    },
    onError: (err: Error) => {
      toast({
        title: '添加失败',
        description: err.message,
        variant: 'destructive',
      });
    },
  });

  // 删除账号
  const deleteMutation = useMutation({
    mutationFn: deleteAccount,
    onSuccess: () => {
      toast({
        title: '删除成功',
        description: '账号已删除',
      });
      setIsDeleteDialogOpen(false);
      setSelectedAccount(null);
      queryClient.invalidateQueries({ queryKey: ['miner-accounts'] });
    },
    onError: (err: Error) => {
      toast({
        title: '删除失败',
        description: err.message,
        variant: 'destructive',
      });
    },
  });

  // 测试账号
  const testMutation = useMutation({
    mutationFn: async (accountId: string) => {
      setTestingAccountId(accountId);
      return testAccount(accountId);
    },
    onSuccess: (result) => {
      toast({
        title: '测试完成',
        description: `延迟: ${result.latency_ms}ms, 成功率: ${(result.success_rate * 100).toFixed(1)}%`,
      });
      setTestingAccountId(null);
      queryClient.invalidateQueries({ queryKey: ['miner-accounts'] });
    },
    onError: (err: Error) => {
      toast({
        title: '测试失败',
        description: err.message,
        variant: 'destructive',
      });
      setTestingAccountId(null);
    },
  });

  const resetForm = () => {
    setFormData({
      provider: 'openai',
      account_type: 'pro',
      account_name: '',
      api_key: '',
      api_endpoint: '',
      max_concurrency: 10,
    });
  };

  const handleAddAccount = () => {
    createMutation.mutate(formData);
  };

  const handleDeleteAccount = () => {
    if (selectedAccount) {
      deleteMutation.mutate(selectedAccount.id);
    }
  };

  const handleTestAccount = (accountId: string) => {
    testMutation.mutate(accountId);
  };

  // 统计信息
  const stats = {
    total: accounts.length,
    active: accounts.filter(a => a.status === 'active').length,
    pending: accounts.filter(a => a.status === 'pending').length,
    error: accounts.filter(a => a.status === 'error' || a.status === 'rate_limited').length,
  };

  return (
    <MinerLayout>
      <div className="w-full space-y-6 p-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                <Key className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  账号管理
                </h1>
                <p className="text-gray-400">
                  管理您的 AI 服务提供商账号，支持 Claude、OpenAI、Gemini 等
                </p>
              </div>
            </div>
            <Button
              onClick={() => setIsAddDialogOpen(true)}
              className="bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white"
            >
              <Plus className="w-4 h-4 mr-2" />
              添加账号
            </Button>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <GlassCard className="p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">总账号数</p>
              <p className="text-2xl font-bold text-white">{stats.total}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center">
              <Server className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">正常运行</p>
              <p className="text-2xl font-bold text-emerald-400">{stats.active}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center">
              <CheckCircle className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">待验证</p>
              <p className="text-2xl font-bold text-yellow-400">{stats.pending}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-yellow-500/20 flex items-center justify-center">
              <Clock className="w-5 h-5 text-yellow-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">异常账号</p>
              <p className="text-2xl font-bold text-red-400">{stats.error}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-red-500/20 flex items-center justify-center">
              <AlertCircle className="w-5 h-5 text-red-400" />
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 账号列表 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">账号列表</h2>
          <Button variant="outline" size="sm" onClick={() => refetch()}>
            <RefreshCw className="w-4 h-4 mr-2" />
            刷新
          </Button>
        </div>

        {isLoading ? (
          <div className="flex items-center justify-center h-64">
            <Loader2 className="w-8 h-8 animate-spin text-purple-500" />
          </div>
        ) : isError ? (
          <div className="flex flex-col items-center justify-center h-64 text-center">
            <AlertCircle className="w-12 h-12 text-red-400 mb-4" />
            <p className="text-gray-400">{(error as Error)?.message || '加载失败'}</p>
            <Button variant="outline" className="mt-4" onClick={() => refetch()}>
              重试
            </Button>
          </div>
        ) : accounts.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-64 text-center">
            <Key className="w-12 h-12 text-gray-500 mb-4" />
            <p className="text-gray-400">暂无账号</p>
            <p className="text-sm text-gray-500 mt-1">点击上方按钮添加第一个账号</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow className="border-white/10">
                  <TableHead className="text-gray-400">提供商</TableHead>
                  <TableHead className="text-gray-400">账号名称</TableHead>
                  <TableHead className="text-gray-400">类型</TableHead>
                  <TableHead className="text-gray-400">状态</TableHead>
                  <TableHead className="text-gray-400">已验证</TableHead>
                  <TableHead className="text-gray-400">并发数</TableHead>
                  <TableHead className="text-gray-400">最后测试</TableHead>
                  <TableHead className="text-gray-400 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {accounts.map((account) => {
                  const statusStyle = statusStyles[account.status] || statusStyles.disabled;
                  return (
                    <TableRow key={account.id} className="border-white/10">
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <span className="text-lg">{providerIcons[account.provider]}</span>
                          <span className="text-white">{providerNames[account.provider]}</span>
                        </div>
                      </TableCell>
                      <TableCell className="text-white">{account.account_name}</TableCell>
                      <TableCell>
                        <Badge variant="outline" className="capitalize">
                          {account.account_type}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <span className={`inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                          {statusStyle.icon}
                          {statusNames[account.status]}
                        </span>
                      </TableCell>
                      <TableCell>
                        {account.is_verified ? (
                          <CheckCircle className="w-5 h-5 text-emerald-400" />
                        ) : (
                          <XCircle className="w-5 h-5 text-gray-500" />
                        )}
                      </TableCell>
                      <TableCell className="text-white">{account.max_concurrency}</TableCell>
                      <TableCell className="text-gray-400">
                        {account.last_test_at
                          ? new Date(account.last_test_at).toLocaleString('zh-CN')
                          : '从未'}
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex items-center justify-end gap-2">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleTestAccount(account.id)}
                            disabled={testingAccountId === account.id}
                          >
                            {testingAccountId === account.id ? (
                              <Loader2 className="w-4 h-4 animate-spin" />
                            ) : (
                              <TestTube className="w-4 h-4" />
                            )}
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => {
                              setSelectedAccount(account);
                              setIsDeleteDialogOpen(true);
                            }}
                          >
                            <Trash2 className="w-4 h-4 text-red-400" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          </div>
        )}
      </GlassCard>

      {/* 添加账号对话框 */}
      <Dialog open={isAddDialogOpen} onOpenChange={setIsAddDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white max-w-lg">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Plus className="w-5 h-5 text-purple-400" />
              添加 AI 账号
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              选择添加方式：OAuth 授权登录（推荐）或手动输入 API Key
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-6 py-4">
            {/* OAuth 登录方式 */}
            <div className="space-y-3">
              <Label className="text-sm font-medium text-gray-300">方式一：OAuth 授权登录</Label>
              <p className="text-xs text-gray-500">通过官方 OAuth 授权，更安全，支持自动刷新 Token</p>
              <OAuthLoginButton
                onSuccess={(account) => {
                  toast({
                    title: 'OAuth 账号添加成功',
                    description: `已通过 OAuth 添加 ${account.provider} 账号`,
                  });
                  setIsAddDialogOpen(false);
                  queryClient.invalidateQueries({ queryKey: ['miner-accounts'] });
                }}
                variant="outline"
                size="default"
              />
            </div>

            <div className="relative">
              <div className="absolute inset-0 flex items-center">
                <div className="w-full border-t border-white/10" />
              </div>
              <div className="relative flex justify-center text-xs uppercase">
                <span className="bg-slate-900 px-2 text-gray-500">或者</span>
              </div>
            </div>

            {/* 传统 API Key 方式 */}
            <div className="space-y-3">
              <Label className="text-sm font-medium text-gray-300">方式二：手动输入 API Key</Label>
              <p className="text-xs text-gray-500">直接输入您的 API Key，适合不支持 OAuth 的提供商</p>

              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label className="text-xs">提供商</Label>
                  <Select
                    value={formData.provider}
                    onValueChange={(v) => setFormData({ ...formData, provider: v as any })}
                  >
                    <SelectTrigger className="bg-slate-800 border-white/10">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-800 border-white/10">
                      <SelectItem value="openai">OpenAI</SelectItem>
                      <SelectItem value="claude">Claude</SelectItem>
                      <SelectItem value="gemini">Gemini</SelectItem>
                      <SelectItem value="doubao">豆包</SelectItem>
                      <SelectItem value="other">其他</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <div className="space-y-2">
                  <Label className="text-xs">账号类型</Label>
                  <Select
                    value={formData.account_type}
                    onValueChange={(v) => setFormData({ ...formData, account_type: v as any })}
                  >
                    <SelectTrigger className="bg-slate-800 border-white/10">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-800 border-white/10">
                      <SelectItem value="pro">Pro</SelectItem>
                      <SelectItem value="plus">Plus</SelectItem>
                      <SelectItem value="team">Team</SelectItem>
                      <SelectItem value="enterprise">Enterprise</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>

              <div className="space-y-2">
                <Label className="text-xs">账号名称</Label>
                <Input
                  placeholder="例如：我的 OpenAI 账号"
                  value={formData.account_name}
                  onChange={(e) => setFormData({ ...formData, account_name: e.target.value })}
                  className="bg-slate-800 border-white/10"
                />
              </div>

              <div className="space-y-2">
                <Label className="text-xs">API Key</Label>
                <Input
                  type="password"
                  placeholder="sk-... 或您的 API 密钥"
                  value={formData.api_key}
                  onChange={(e) => setFormData({ ...formData, api_key: e.target.value })}
                  className="bg-slate-800 border-white/10"
                />
                <p className="text-xs text-gray-500">您的 API Key 将被加密存储</p>
              </div>

              <div className="space-y-2">
                <Label className="text-xs">API 端点 (可选)</Label>
                <Input
                  placeholder="https://api.openai.com/v1"
                  value={formData.api_endpoint}
                  onChange={(e) => setFormData({ ...formData, api_endpoint: e.target.value })}
                  className="bg-slate-800 border-white/10"
                />
              </div>

              <div className="space-y-2">
                <Label className="text-xs">最大并发数</Label>
                <Input
                  type="number"
                  min={1}
                  max={100}
                  value={formData.max_concurrency}
                  onChange={(e) => setFormData({ ...formData, max_concurrency: parseInt(e.target.value) })}
                  className="bg-slate-800 border-white/10"
                />
              </div>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setIsAddDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleAddAccount}
              disabled={!formData.account_name || !formData.api_key || createMutation.isPending}
              className="bg-gradient-to-r from-blue-500 to-purple-500"
            >
              {createMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <Plus className="w-4 h-4 mr-2" />
              )}
              添加
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={isDeleteDialogOpen} onOpenChange={setIsDeleteDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-red-400">
              <Trash2 className="w-5 h-5" />
              确认删除
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              确定要删除账号 <strong>{selectedAccount?.account_name}</strong> 吗？此操作不可撤销。
            </DialogDescription>
          </DialogHeader>

          <DialogFooter className="mt-4">
            <Button variant="outline" onClick={() => setIsDeleteDialogOpen(false)}>
              取消
            </Button>
            <Button
              variant="destructive"
              onClick={handleDeleteAccount}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <Trash2 className="w-4 h-4 mr-2" />
              )}
              删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
    </MinerLayout>
  );
}
