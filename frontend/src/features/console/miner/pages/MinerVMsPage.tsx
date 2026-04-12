import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Server,
  Plus,
  Play,
  Square,
  Trash2,
  RefreshCw,
  Cpu,
  HardDrive,
  Activity,
  Clock,
  Loader2,
  AlertCircle,
  Terminal,
  Settings,
  ChevronRight,
  Gauge,
  MemoryStick,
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Progress } from '@/components/ui/progress';
import { useToast } from '@/hooks/use-toast';
import {
  fetchVMs,
  createVM,
  startVM,
  stopVM,
  deleteVM,
  scaleVM,
  fetchVMMetrics,
  type MinerVM,
  type CreateVMRequest,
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
const statusStyles: Record<string, { bg: string; text: string; label: string; icon: React.ReactNode }> = {
  running: {
    bg: 'bg-emerald-500/20',
    text: 'text-emerald-400',
    label: '运行中',
    icon: <Activity className="w-3 h-3 animate-pulse" />,
  },
  pending: {
    bg: 'bg-yellow-500/20',
    text: 'text-yellow-400',
    label: '部署中',
    icon: <Loader2 className="w-3 h-3 animate-spin" />,
  },
  stopped: {
    bg: 'bg-gray-500/20',
    text: 'text-gray-400',
    label: '已停止',
    icon: <Square className="w-3 h-3" />,
  },
  error: {
    bg: 'bg-red-500/20',
    text: 'text-red-400',
    label: '错误',
    icon: <AlertCircle className="w-3 h-3" />,
  },
  scaling: {
    bg: 'bg-blue-500/20',
    text: 'text-blue-400',
    label: '扩缩容中',
    icon: <RefreshCw className="w-3 h-3 animate-spin" />,
  },
};

// 模型类型映射
const modelTypeNames: Record<string, string> = {
  llm: '大语言模型',
  embedding: '嵌入模型',
  image: '图像生成',
  audio: '音频处理',
};

// 预置模型配置
const presetModels = [
  {
    name: 'Llama-2-7B',
    type: 'llm' as const,
    image: 'vllm/vllm-openai:latest',
    resources: { cpu: '4', memory: '16Gi', gpu: 1, gpu_type: 'nvidia-tesla-t4' },
  },
  {
    name: 'Llama-2-13B',
    type: 'llm' as const,
    image: 'vllm/vllm-openai:latest',
    resources: { cpu: '8', memory: '32Gi', gpu: 1, gpu_type: 'nvidia-tesla-v100' },
  },
  {
    name: 'Mistral-7B',
    type: 'llm' as const,
    image: 'vllm/vllm-openai:latest',
    resources: { cpu: '4', memory: '16Gi', gpu: 1, gpu_type: 'nvidia-tesla-t4' },
  },
  {
    name: 'text-embedding-ada-002',
    type: 'embedding' as const,
    image: 'gaas/embedding-api:latest',
    resources: { cpu: '2', memory: '4Gi', gpu: 0 },
  },
  {
    name: 'SDXL',
    type: 'image' as const,
    image: 'gaas/sdxl-api:latest',
    resources: { cpu: '4', memory: '16Gi', gpu: 1, gpu_type: 'nvidia-tesla-t4' },
  },
];

export default function MinerVMsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
  const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
  const [isMetricsDialogOpen, setIsMetricsDialogOpen] = useState(false);
  const [selectedVM, setSelectedVM] = useState<MinerVM | null>(null);
  const [selectedTab, setSelectedTab] = useState('running');

  // 表单状态
  const [formData, setFormData] = useState<CreateVMRequest>({
    name: '',
    model_name: '',
    model_type: 'llm',
    image: '',
    resources: { cpu: '4', memory: '16Gi', gpu: 0 },
    replicas: 1,
    port: 8000,
    environment: {},
  });

  // 查询VM列表
  const { data: vms = [], isLoading, refetch } = useQuery({
    queryKey: ['miner-vms'],
    queryFn: fetchVMs,
  });

  // 查询VM监控指标
  const { data: metrics = [], isLoading: metricsLoading } = useQuery({
    queryKey: ['miner-vm-metrics', selectedVM?.id],
    queryFn: () => fetchVMMetrics(selectedVM!.id, 24),
    enabled: !!selectedVM && isMetricsDialogOpen,
  });

  // 创建VM
  const createMutation = useMutation({
    mutationFn: createVM,
    onSuccess: () => {
      toast({ title: '创建成功', description: 'VM正在部署中，请稍后查看' });
      setIsCreateDialogOpen(false);
      resetForm();
      queryClient.invalidateQueries({ queryKey: ['miner-vms'] });
    },
    onError: (err: Error) => {
      toast({ title: '创建失败', description: err.message, variant: 'destructive' });
    },
  });

  // 启动VM
  const startMutation = useMutation({
    mutationFn: startVM,
    onSuccess: () => {
      toast({ title: '启动成功' });
      queryClient.invalidateQueries({ queryKey: ['miner-vms'] });
    },
    onError: (err: Error) => {
      toast({ title: '启动失败', description: err.message, variant: 'destructive' });
    },
  });

  // 停止VM
  const stopMutation = useMutation({
    mutationFn: stopVM,
    onSuccess: () => {
      toast({ title: '停止成功' });
      queryClient.invalidateQueries({ queryKey: ['miner-vms'] });
    },
    onError: (err: Error) => {
      toast({ title: '停止失败', description: err.message, variant: 'destructive' });
    },
  });

  // 删除VM
  const deleteMutation = useMutation({
    mutationFn: deleteVM,
    onSuccess: () => {
      toast({ title: '删除成功' });
      setIsDeleteDialogOpen(false);
      setSelectedVM(null);
      queryClient.invalidateQueries({ queryKey: ['miner-vms'] });
    },
    onError: (err: Error) => {
      toast({ title: '删除失败', description: err.message, variant: 'destructive' });
    },
  });

  const resetForm = () => {
    setFormData({
      name: '',
      model_name: '',
      model_type: 'llm',
      image: '',
      resources: { cpu: '4', memory: '16Gi', gpu: 0 },
      replicas: 1,
      port: 8000,
      environment: {},
    });
  };

  const handleCreateVM = () => {
    createMutation.mutate(formData);
  };

  const handleDeleteVM = () => {
    if (selectedVM) {
      deleteMutation.mutate(selectedVM.id);
    }
  };

  const handleSelectPreset = (preset: typeof presetModels[0]) => {
    setFormData({
      ...formData,
      model_name: preset.name,
      model_type: preset.type,
      image: preset.image,
      resources: preset.resources,
    });
  };

  // 过滤VM
  const filteredVMs = vms.filter(vm => {
    if (selectedTab === 'running') return vm.status === 'running';
    if (selectedTab === 'stopped') return vm.status === 'stopped';
    if (selectedTab === 'all') return true;
    return true;
  });

  // 统计
  const stats = {
    total: vms.length,
    running: vms.filter(v => v.status === 'running').length,
    stopped: vms.filter(v => v.status === 'stopped').length,
    totalGPUs: vms.filter(v => v.status === 'running').reduce((sum, v) => sum + (v.resources.gpu || 0), 0),
  };

  // 格式化运行时间
  const formatUptime = (seconds?: number) => {
    if (!seconds) return '-';
    const hours = Math.floor(seconds / 3600);
    const days = Math.floor(hours / 24);
    if (days > 0) return `${days}天 ${hours % 24}小时`;
    return `${hours}小时`;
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
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 via-cyan-500 to-teal-500 flex items-center justify-center shadow-lg shadow-cyan-500/25">
                <Server className="w-7 h-7 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  VM 管理
                </h1>
                <p className="text-gray-400">
                  管理您的 GPU 模型部署，支持 Llama、Mistral 等开源模型
                </p>
              </div>
            </div>
            <Button
              onClick={() => setIsCreateDialogOpen(true)}
              className="bg-gradient-to-r from-blue-500 to-cyan-500"
            >
              <Plus className="w-4 h-4 mr-2" />
              创建 VM
            </Button>
          </div>
        </GlassCard>
      </motion.div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">总VM数</p>
              <p className="text-2xl font-bold text-white">{stats.total}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-blue-500/20 flex items-center justify-center">
              <Server className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">运行中</p>
              <p className="text-2xl font-bold text-emerald-400">{stats.running}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-emerald-500/20 flex items-center justify-center">
              <Play className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">已停止</p>
              <p className="text-2xl font-bold text-gray-400">{stats.stopped}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-gray-500/20 flex items-center justify-center">
              <Square className="w-5 h-5 text-gray-400" />
            </div>
          </div>
        </GlassCard>

        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">GPU占用</p>
              <p className="text-2xl font-bold text-purple-400">{stats.totalGPUs}</p>
            </div>
            <div className="w-10 h-10 rounded-xl bg-purple-500/20 flex items-center justify-center">
              <Cpu className="w-5 h-5 text-purple-400" />
            </div>
          </div>
        </GlassCard>
      </div>

      {/* VM列表 */}
      <GlassCard className="p-6">
        <Tabs value={selectedTab} onValueChange={setSelectedTab}>
          <div className="flex items-center justify-between mb-4">
            <TabsList className="bg-slate-800/50">
              <TabsTrigger value="running">运行中</TabsTrigger>
              <TabsTrigger value="stopped">已停止</TabsTrigger>
              <TabsTrigger value="all">全部</TabsTrigger>
            </TabsList>
            <Button variant="outline" size="sm" onClick={() => refetch()}>
              <RefreshCw className="w-4 h-4 mr-2" />
              刷新
            </Button>
          </div>

          <TabsContent value={selectedTab}>
            {isLoading ? (
              <div className="flex items-center justify-center h-64">
                <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
              </div>
            ) : filteredVMs.length === 0 ? (
              <div className="flex flex-col items-center justify-center h-64 text-center">
                <Server className="w-12 h-12 text-gray-500 mb-4" />
                <p className="text-gray-400">
                  {selectedTab === 'running' ? '暂无运行中的VM' : '暂无VM'}
                </p>
                <p className="text-sm text-gray-500 mt-1">点击上方按钮创建您的第一个VM</p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow className="border-white/10">
                      <TableHead className="text-gray-400">名称</TableHead>
                      <TableHead className="text-gray-400">模型</TableHead>
                      <TableHead className="text-gray-400">状态</TableHead>
                      <TableHead className="text-gray-400">资源配置</TableHead>
                      <TableHead className="text-gray-400">副本数</TableHead>
                      <TableHead className="text-gray-400">运行时间</TableHead>
                      <TableHead className="text-gray-400 text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {filteredVMs.map((vm) => {
                      const statusStyle = statusStyles[vm.status] || statusStyles.stopped;
                      return (
                        <TableRow key={vm.id} className="border-white/10">
                          <TableCell>
                            <div>
                              <p className="text-white font-medium">{vm.name}</p>
                              <p className="text-xs text-gray-500">{vm.endpoint || '无端点'}</p>
                            </div>
                          </TableCell>
                          <TableCell>
                            <div>
                              <p className="text-white">{vm.model_name}</p>
                              <Badge variant="outline" className="text-xs">
                                {modelTypeNames[vm.model_type]}
                              </Badge>
                            </div>
                          </TableCell>
                          <TableCell>
                            <span className={`inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs ${statusStyle.bg} ${statusStyle.text}`}>
                              {statusStyle.icon}
                              {statusStyle.label}
                            </span>
                          </TableCell>
                          <TableCell>
                            <div className="text-sm text-gray-400 space-y-1">
                              <div className="flex items-center gap-1">
                                <Cpu className="w-3 h-3" />
                                {vm.resources.cpu}
                              </div>
                              <div className="flex items-center gap-1">
                                <MemoryStick className="w-3 h-3" />
                                {vm.resources.memory}
                              </div>
                              {vm.resources.gpu > 0 && (
                                <div className="flex items-center gap-1 text-purple-400">
                                  <Gauge className="w-3 h-3" />
                                  {vm.resources.gpu} GPU
                                </div>
                              )}
                            </div>
                          </TableCell>
                          <TableCell className="text-white">{vm.replicas}</TableCell>
                          <TableCell className="text-gray-400">
                            {formatUptime(vm.uptime_seconds)}
                          </TableCell>
                          <TableCell className="text-right">
                            <div className="flex items-center justify-end gap-2">
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                  setSelectedVM(vm);
                                  setIsMetricsDialogOpen(true);
                                }}
                              >
                                <Activity className="w-4 h-4" />
                              </Button>
                              {vm.status === 'running' ? (
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => stopMutation.mutate(vm.id)}
                                  disabled={stopMutation.isPending}
                                >
                                  <Square className="w-4 h-4 text-yellow-400" />
                                </Button>
                              ) : (
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => startMutation.mutate(vm.id)}
                                  disabled={startMutation.isPending}
                                >
                                  <Play className="w-4 h-4 text-emerald-400" />
                                </Button>
                              )}
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                  setSelectedVM(vm);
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
          </TabsContent>
        </Tabs>
      </GlassCard>

      {/* 创建VM对话框 */}
      <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 text-white max-w-2xl">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Plus className="w-5 h-5 text-blue-400" />
              创建 VM
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              部署 AI 模型到 GPU 集群
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-6 py-4">
            {/* 快速选择 */}
            <div>
              <Label className="mb-2">快速选择模型</Label>
              <div className="grid grid-cols-2 md:grid-cols-3 gap-2">
                {presetModels.map((preset) => (
                  <button
                    key={preset.name}
                    onClick={() => handleSelectPreset(preset)}
                    className={`p-3 rounded-lg border text-left transition-all ${
                      formData.model_name === preset.name
                        ? 'border-blue-500 bg-blue-500/20'
                        : 'border-white/10 bg-slate-800/50 hover:border-white/30'
                    }`}
                  >
                    <p className="text-sm font-medium text-white">{preset.name}</p>
                    <p className="text-xs text-gray-500">
                      {preset.resources.gpu > 0 ? `${preset.resources.gpu} GPU` : 'CPU only'}
                    </p>
                  </button>
                ))}
              </div>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>VM名称</Label>
                <Input
                  placeholder="my-llama-vm"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  className="bg-slate-800 border-white/10"
                />
              </div>

              <div className="space-y-2">
                <Label>模型类型</Label>
                <Select
                  value={formData.model_type}
                  onValueChange={(v) => setFormData({ ...formData, model_type: v as any })}
                >
                  <SelectTrigger className="bg-slate-800 border-white/10">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-white/10">
                    <SelectItem value="llm">大语言模型</SelectItem>
                    <SelectItem value="embedding">嵌入模型</SelectItem>
                    <SelectItem value="image">图像生成</SelectItem>
                    <SelectItem value="audio">音频处理</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-4">
              <div className="space-y-2">
                <Label>CPU</Label>
                <Select
                  value={formData.resources.cpu}
                  onValueChange={(v) => setFormData({ ...formData, resources: { ...formData.resources, cpu: v } })}
                >
                  <SelectTrigger className="bg-slate-800 border-white/10">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-white/10">
                    <SelectItem value="2">2 核</SelectItem>
                    <SelectItem value="4">4 核</SelectItem>
                    <SelectItem value="8">8 核</SelectItem>
                    <SelectItem value="16">16 核</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>内存</Label>
                <Select
                  value={formData.resources.memory}
                  onValueChange={(v) => setFormData({ ...formData, resources: { ...formData.resources, memory: v } })}
                >
                  <SelectTrigger className="bg-slate-800 border-white/10">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-white/10">
                    <SelectItem value="4Gi">4 GB</SelectItem>
                    <SelectItem value="8Gi">8 GB</SelectItem>
                    <SelectItem value="16Gi">16 GB</SelectItem>
                    <SelectItem value="32Gi">32 GB</SelectItem>
                    <SelectItem value="64Gi">64 GB</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>GPU</Label>
                <Input
                  type="number"
                  min={0}
                  max={8}
                  value={formData.resources.gpu}
                  onChange={(e) => setFormData({ ...formData, resources: { ...formData.resources, gpu: parseInt(e.target.value) || 0 } })}
                  className="bg-slate-800 border-white/10"
                />
              </div>
            </div>

            <div className="space-y-2">
              <Label>副本数</Label>
              <Input
                type="number"
                min={1}
                max={10}
                value={formData.replicas}
                onChange={(e) => setFormData({ ...formData, replicas: parseInt(e.target.value) || 1 })}
                className="bg-slate-800 border-white/10"
              />
              <p className="text-xs text-gray-500">建议根据负载设置副本数</p>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCreateDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleCreateVM}
              disabled={!formData.name || !formData.model_name || createMutation.isPending}
              className="bg-gradient-to-r from-blue-500 to-cyan-500"
            >
              {createMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : (
                <Plus className="w-4 h-4 mr-2" />
              )}
              创建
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
              确定要删除 VM <strong>{selectedVM?.name}</strong> 吗？此操作不可撤销。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter className="mt-4">
            <Button variant="outline" onClick={() => setIsDeleteDialogOpen(false)}>
              取消
            </Button>
            <Button
              variant="destructive"
              onClick={handleDeleteVM}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending && <Loader2 className="w-4 h-4 animate-spin mr-2" />}
              删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
    </MinerLayout>
  );
}
