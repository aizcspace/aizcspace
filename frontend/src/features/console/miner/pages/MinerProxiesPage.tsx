import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Globe,
  Plus,
  Trash2,
  RefreshCw,
  MapPin,
  Clock,
  Activity,
  Loader2,
  AlertCircle,
  Wifi,
  Shield,
  Signal,
  Server,
  CheckCircle,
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
  fetchProxies,
  createProxy,
  deleteProxy,
  type MinerProxy,
  type CreateProxyRequest,
} from '../api/minerV2Api';
import { MinerLayout } from '../components/MinerLayout';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 状态样式映射
const statusStyles: Record<string, { bg: string; text: string; label: string }> = {
  active: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', label: '正常' },
  expired: { bg: 'bg-gray-500/20', text: 'text-gray-400', label: '已过期' },
  revoked: { bg: 'bg-red-500/20', text: 'text-red-400', label: '已撤销' },
};

// 代理类型映射
const proxyTypeNames: Record<string, string> = {
  residential: '住宅IP',
  datacenter: '数据中心',
  mobile: '移动网络',
};

// 国家代码到名称映射
const countryNames: Record<string, string> = {
  US: '美国',
  CN: '中国',
  JP: '日本',
  SG: '新加坡',
  GB: '英国',
  DE: '德国',
  FR: '法国',
  KR: '韩国',
  AU: '澳大利亚',
  CA: '加拿大',
};

export default function MinerProxiesPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
  const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
  const [selectedProxy, setSelectedProxy] = useState<MinerProxy | null>(null);

  // 表单状态
  const [formData, setFormData] = useState<CreateProxyRequest>({
    type: 'residential',
    duration_days: 30,
  });

  // 查询代理列表
  const { data: proxies = [], isLoading, refetch } = useQuery({
    queryKey: ['miner-proxies'],
    queryFn: fetchProxies,
  });

  // 创建代理
  const createMutation = useMutation({
    mutationFn: createProxy,
    onSuccess: () => {
      toast({ title: '申请成功', description: '代理IP已分配' });
      setIsCreateDialogOpen(false);
      resetForm();
      queryClient.invalidateQueries({ queryKey: ['miner-proxies'] });
    },
    onError: (err: Error) => {
      toast({ title: '申请失败', description: err.message, variant: 'destructive' });
    },
  });

  // 删除代理
  const deleteMutation = useMutation({
    mutationFn: deleteProxy,
    onSuccess: () => {
      toast({ title: '释放成功', description: '代理IP已释放' });
      setIsDeleteDialogOpen(false);
      setSelectedProxy(null);
      queryClient.invalidateQueries({ queryKey: ['miner-proxies'] });
    },
    onError: (err: Error) => {
      toast({ title: '释放失败', description: err.message, variant: 'destructive' });
    },
  });

  const resetForm = () => {
    setFormData({
      type: 'residential',
      duration_days: 30,
    });
  };

  const handleCreateProxy = () => {
    createMutation.mutate(formData);
  };

  const handleDeleteProxy = () => {
    if (selectedProxy) {
      deleteMutation.mutate(selectedProxy.id);
    }
  };

  // 统计
  const stats = {
    total: proxies.length,
    active: proxies.filter(p => p.status === 'active').length,
    residential: proxies.filter(p => p.type === 'residential').length,
    totalTraffic: proxies.reduce((sum, p) => sum + (p.usage_stats?.total_bytes || 0), 0),
  };

  // 格式化流量
  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  // 计算剩余天数
  const getRemainingDays = (expiresAt: string) => {
    const expiry = new Date(expiresAt);
    const now = new Date();
    const diff = expiry.getTime() - now.getTime();
    return Math.ceil(diff / (1000 * 60 * 60 * 24));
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
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-indigo-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
                <Globe className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  代理管理
                </h1>
                <p className="text-gray-400">
                  管理住宅IP代理，用于 CLIPROXY 服务
                </p>
              </div>
            </div>
            <Button
              onClick={() => setIsCreateDialogOpen(true)}
              className="bg-gradient-to-r from-indigo-500 to-purple-500"
            >
              <Plus className="w-4 h-4 mr-2" />
              申请代理
            </Button>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">总代理数</p>
              <p className="text-2xl font-bold text-white">{stats.total}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-indigo-500/20 flex items-center justify-center">
              <Server className="w-5 h-5 text-indigo-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">正常代理</p>
              <p className="text-2xl font-bold text-emerald-400">{stats.active}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center">
              <CheckCircle className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">住宅IP</p>
              <p className="text-2xl font-bold text-purple-400">{stats.residential}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-purple-500/20 flex items-center justify-center">
              <Wifi className="w-5 h-5 text-purple-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">总流量</p>
              <p className="text-2xl font-bold text-blue-400">{formatBytes(stats.totalTraffic)}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center">
              <Activity className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 代理列表 */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">代理列表</h2>
          <Button variant="outline" size="sm" onClick={() => refetch()}>
            <RefreshCw className="w-4 h-4 mr-2" />
            刷新
          </Button>
        </div>

        {isLoading ? (
          <div className="flex items-center justify-center h-64">
            <Loader2 className="w-8 h-8 animate-spin text-indigo-500" />
          </div>
        ) : proxies.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-64 text-center">
            <Globe className="w-12 h-12 text-gray-500 mb-4" />
            <p className="text-gray-400">暂无代理</p>
            <p className="text-sm text-gray-500 mt-1">点击上方按钮申请您的第一个代理</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow className="border-white/10">
                  <TableHead className="text-gray-400">IP地址</TableHead>
                  <TableHead className="text-gray-400">位置</TableHead>
                  <TableHead className="text-gray-400">类型</TableHead>
                  <TableHead className="text-gray-400">状态</TableHead>
                  <TableHead className="text-gray-400">到期时间</TableHead>
                  <TableHead className="text-gray-400">使用量</TableHead>
                  <TableHead className="text-gray-400 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {proxies.map((proxy) => {
                  const statusStyle = statusStyles[proxy.status];
                  const remainingDays = getRemainingDays(proxy.expires_at);
                  return (
                    <TableRow key={proxy.id} className="border-white/10">
                      <TableCell>
                        <div>
                          <p className="text-white font-mono">{proxy.ip_address}</p>
                          {proxy.public_ip && (
                            <p className="text-xs text-gray-500">公网: {proxy.public_ip}</p>
                          )}
                        </div>
                      </TableCell>
                      <TableCell>
                        {proxy.location ? (
                          <div className="flex items-center gap-1 text-gray-300">
                            <MapPin className="w-3 h-3" />
                            {countryNames[proxy.location.country] || proxy.location.country}
                            {proxy.location.city && ` · ${proxy.location.city}`}
                          </div>
                        ) : (
                          <span className="text-gray-500">未知</span>
                        )}
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline" className="capitalize">
                          {proxyTypeNames[proxy.type]}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <span className={`inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                          <Signal className="w-3 h-3" />
                          {statusStyle.label}
                        </span>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-1 text-gray-300">
                          <Clock className="w-3 h-3" />
                          {remainingDays > 0 ? (
                            <span className={remainingDays < 7 ? 'text-yellow-400' : ''}>
                              {remainingDays} 天后
                            </span>
                          ) : (
                            <span className="text-red-400">已过期</span>
                          )}
                        </div>
                        <p className="text-xs text-gray-500">
                          {new Date(proxy.expires_at).toLocaleDateString('zh-CN')}
                        </p>
                      </TableCell>
                      <TableCell>
                        {proxy.usage_stats ? (
                          <div className="text-sm text-gray-300">
                            <p>{formatBytes(proxy.usage_stats.total_bytes)}</p>
                            <p className="text-xs text-gray-500">
                              {proxy.usage_stats.total_requests.toLocaleString()} 请求
                            </p>
                          </div>
                        ) : (
                          <span className="text-gray-500">-</span>
                        )}
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => {
                            setSelectedProxy(proxy);
                            setIsDeleteDialogOpen(true);
                          }}
                          disabled={proxy.status !== 'active'}
                        >
                          <Trash2 className="w-4 h-4 text-red-400" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          </div>
        )}
      </GlassCard>

      {/* 代理说明 */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <GlassCard className="p-5">
          <div className="flex items-start gap-3">
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center flex-shrink-0">
              <Shield className="w-5 h-5 text-emerald-400" />
            </div>
            <div>
              <h3 className="text-white font-medium mb-1">住宅IP</h3>
              <p className="text-sm text-gray-400">
                来自真实家庭网络的IP地址，具有更高的匿名性和成功率，适合对IP质量要求高的场景。
              </p>
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-start gap-3">
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center flex-shrink-0">
              <Server className="w-5 h-5 text-blue-400" />
            </div>
            <div>
              <h3 className="text-white font-medium mb-1">数据中心</h3>
              <p className="text-sm text-gray-400">
                来自数据中心的IP地址，速度快、稳定性高，适合大规模数据处理和批量任务。
              </p>
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-start gap-3">
            <div className="w-10 h-10 rounded-xl bg-purple-500/20 flex items-center justify-center flex-shrink-0">
              <Wifi className="w-5 h-5 text-purple-400" />
            </div>
            <div>
              <h3 className="text-white font-medium mb-1">移动网络</h3>
              <p className="text-sm text-gray-400">
                来自移动运营商的IP地址，动态轮换，适合需要频繁更换IP的场景。
              </p>
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 申请代理对话框 */}
      <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white max-w-lg">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Plus className="w-5 h-5 text-indigo-400" />
              申请代理
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              申请住宅IP代理用于 CLIPROXY 服务
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>代理类型</Label>
              <Select
                value={formData.type}
                onValueChange={(v) => setFormData({ ...formData, type: v as any })}
              >
                <SelectTrigger className="bg-slate-800 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="residential">住宅IP (推荐)</SelectItem>
                  <SelectItem value="datacenter">数据中心</SelectItem>
                  <SelectItem value="mobile">移动网络</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label>地区偏好</Label>
              <Select
                value={formData.location_preference?.country || 'any'}
                onValueChange={(v) => setFormData({
                  ...formData,
                  location_preference: { country: v === 'any' ? undefined : v }
                })}
              >
                <SelectTrigger className="bg-slate-800 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="any">自动分配</SelectItem>
                  <SelectItem value="US">美国</SelectItem>
                  <SelectItem value="CN">中国</SelectItem>
                  <SelectItem value="JP">日本</SelectItem>
                  <SelectItem value="SG">新加坡</SelectItem>
                  <SelectItem value="GB">英国</SelectItem>
                  <SelectItem value="DE">德国</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label>使用时长</Label>
              <Select
                value={String(formData.duration_days)}
                onValueChange={(v) => setFormData({ ...formData, duration_days: parseInt(v) })}
              >
                <SelectTrigger className="bg-slate-800 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="7">7天</SelectItem>
                  <SelectItem value="30">30天</SelectItem>
                  <SelectItem value="90">90天</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="p-4 rounded-lg bg-slate-800/50 border border-white/10">
              <div className="flex items-center justify-between mb-2">
                <span className="text-gray-400">费用</span>
                <span className="text-white font-semibold">
                  {formData.duration_days === 7 ? '50' : formData.duration_days === 30 ? '150' : '400'} AIT
                </span>
              </div>
              <p className="text-xs text-gray-500">
                费用将从您的 AIT 余额中扣除
              </p>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCreateDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleCreateProxy}
              disabled={createMutation.isPending}
              className="bg-gradient-to-r from-indigo-500 to-purple-500"
            >
              {createMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <Plus className="w-4 h-4 mr-2" />
              )}
              申请
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 释放确认对话框 */}
      <Dialog open={isDeleteDialogOpen} onOpenChange={setIsDeleteDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-red-400">
              <Trash2 className="w-5 h-5" />
              确认释放
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              确定要释放代理 <strong>{selectedProxy?.ip_address}</strong> 吗？
              剩余时间将不予退款。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter className="mt-4">
            <Button variant="outline" onClick={() => setIsDeleteDialogOpen(false)}>
              取消
            </Button>
            <Button
              variant="destructive"
              onClick={handleDeleteProxy}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending && <Loader2 className="w-4 h-4 animate-spin mr-2" />}
              释放
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
    </MinerLayout>
  );
}
