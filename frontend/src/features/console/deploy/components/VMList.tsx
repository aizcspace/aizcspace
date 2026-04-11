import React, { useState, useCallback } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Plus,
  Server,
  Cpu,
  HardDrive,
  Network,
  Play,
  Square,
  RotateCw,
  Trash2,
  Settings,
  Eye,
  MoreHorizontal,
  ChevronRight,
  AlertCircle,
  CheckCircle2,
  Clock,
  Pause,
  Terminal,
  Copy,
  Power,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/hooks/useLanguage';
import type { HarvestVM, VMTemplate, VMStatus } from '../api/harvestApi';
import { VMListItemSkeleton } from './DeploySkeleton';

interface VMListProps {
  vms: HarvestVM[];
  templates: VMTemplate[];
  isLoading: boolean;
  onCreateVM: (template: VMTemplate) => void;
  onStartVM: (vm: HarvestVM) => Promise<void>;
  onStopVM: (vm: HarvestVM) => Promise<void>;
  onRestartVM: (vm: HarvestVM) => Promise<void>;
  onDeleteVM: (vm: HarvestVM) => Promise<void>;
  onViewDetail: (vm: HarvestVM) => void;
  onOpenConsole: (vm: HarvestVM) => void;
}

const statusConfig: Record<VMStatus, { color: string; bg: string; icon: React.ReactNode; label: string }> = {
  Running: {
    color: 'text-green-400',
    bg: 'bg-green-500/20 border-green-500/30',
    icon: <CheckCircle2 className="h-3.5 w-3.5" />,
    label: '运行中',
  },
  Stopped: {
    color: 'text-slate-400',
    bg: 'bg-slate-500/20 border-slate-500/30',
    icon: <Square className="h-3.5 w-3.5" />,
    label: '已停止',
  },
  Paused: {
    color: 'text-yellow-400',
    bg: 'bg-yellow-500/20 border-yellow-500/30',
    icon: <Pause className="h-3.5 w-3.5" />,
    label: '已暂停',
  },
  Unknown: {
    color: 'text-red-400',
    bg: 'bg-red-500/20 border-red-500/30',
    icon: <AlertCircle className="h-3.5 w-3.5" />,
    label: '未知',
  },
  Provisioning: {
    color: 'text-blue-400',
    bg: 'bg-blue-500/20 border-blue-500/30',
    icon: <Clock className="h-3.5 w-3.5 animate-pulse" />,
    label: '创建中',
  },
  Starting: {
    color: 'text-cyan-400',
    bg: 'bg-cyan-500/20 border-cyan-500/30',
    icon: <Play className="h-3.5 w-3.5" />,
    label: '启动中',
  },
  Stopping: {
    color: 'text-orange-400',
    bg: 'bg-orange-500/20 border-orange-500/30',
    icon: <Square className="h-3.5 w-3.5" />,
    label: '停止中',
  },
};

// 渐变按钮组件
const GradientButton: React.FC<{
  children: React.ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  className?: string;
  variant?: 'primary' | 'secondary' | 'danger';
}> = ({ children, onClick, disabled, className = '', variant = 'primary' }) => {
  const gradientClasses = {
    primary: 'from-blue-500 via-purple-500 to-pink-500 hover:from-blue-400 hover:via-purple-400 hover:to-pink-400',
    secondary: 'from-slate-600 via-slate-500 to-slate-400 hover:from-slate-500 hover:via-slate-400 hover:to-slate-300',
    danger: 'from-red-500 via-orange-500 to-yellow-500 hover:from-red-400 hover:via-orange-400 hover:to-yellow-400',
  };

  return (
    <motion.button
      whileHover={{ scale: disabled ? 1 : 1.02 }}
      whileTap={{ scale: disabled ? 1 : 0.98 }}
      onClick={onClick}
      disabled={disabled}
      className={`
        relative px-4 py-2 rounded-xl font-medium text-white
        bg-gradient-to-r ${gradientClasses[variant]}
        shadow-lg shadow-purple-500/25
        transition-all duration-300
        disabled:opacity-50 disabled:cursor-not-allowed
        ${className}
      `}
    >
      {children}
    </motion.button>
  );
};

// 玻璃态卡片
const GlassCard: React.FC<{
  children: React.ReactNode;
  className?: string;
  hover?: boolean;
}> = ({ children, className = '', hover = true }) => (
  <motion.div
    whileHover={hover ? { scale: 1.01, y: -2 } : undefined}
    className={`
      bg-slate-900/50 backdrop-blur-xl
      border border-white/10
      rounded-2xl
      transition-all duration-300
      ${hover ? 'hover:border-white/20 hover:shadow-xl hover:shadow-purple-500/10' : ''}
      ${className}
    `}
  >
    {children}
  </motion.div>
);

// VM 列表项
const VMListItem: React.FC<{
  vm: HarvestVM;
  onStart: () => void;
  onStop: () => void;
  onRestart: () => void;
  onDelete: () => void;
  onView: () => void;
  onConsole: () => void;
  isZh: boolean;
}> = ({ vm, onStart, onStop, onRestart, onDelete, onView, onConsole, isZh }) => {
  const status = statusConfig[vm.status] || statusConfig.Unknown;
  const isRunning = vm.status === 'Running';
  const isStopped = vm.status === 'Stopped';
  const isProcessing = vm.status === 'Provisioning' || vm.status === 'Starting' || vm.status === 'Stopping';

  return (
    <GlassCard className="p-5">
      <div className="flex items-start justify-between gap-4">
        {/* 左侧信息 */}
        <div className="flex-1 min-w-0 space-y-3">
          {/* 名称和状态 */}
          <div className="flex items-center gap-3 flex-wrap">
            <h3 className="text-lg font-semibold text-white truncate">{vm.name}</h3>
            <Badge
              className={`${status.bg} ${status.color} border flex items-center gap-1.5 px-2.5 py-1`}
            >
              {status.icon}
              {isZh ? status.label : vm.status}
            </Badge>
            <span className="text-xs text-slate-400">{vm.namespace}</span>
          </div>

          {/* 资源信息 */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
            <div className="flex items-center gap-2 text-slate-300">
              <Cpu className="h-4 w-4 text-blue-400" />
              <span>{vm.resources.cpu} {isZh ? '核' : 'CPU'}</span>
            </div>
            <div className="flex items-center gap-2 text-slate-300">
              <HardDrive className="h-4 w-4 text-purple-400" />
              <span>{vm.resources.memory}</span>
            </div>
            <div className="flex items-center gap-2 text-slate-300">
              <Server className="h-4 w-4 text-cyan-400" />
              <span>{vm.resources.storage}</span>
            </div>
            <div className="flex items-center gap-2 text-slate-300">
              <Network className="h-4 w-4 text-pink-400" />
              <span className="truncate">{vm.ipAddress || (isZh ? '未分配' : 'Not assigned')}</span>
            </div>
          </div>

          {/* 底部信息 */}
          <div className="flex items-center gap-4 text-xs text-slate-400">
            <span>{isZh ? '节点' : 'Node'}: {vm.nodeName || '-'}</span>
            <span>{isZh ? '镜像' : 'Image'}: {vm.image || '-'}</span>
            <span>{new Date(vm.created).toLocaleDateString()}</span>
          </div>
        </div>

        {/* 右侧操作 */}
        <div className="flex items-center gap-2">
          {/* 快速操作 */}
          <motion.div className="flex items-center gap-1.5">
            <motion.button
              whileHover={{ scale: 1.1 }}
              whileTap={{ scale: 0.9 }}
              onClick={onView}
              className="p-2 rounded-lg bg-slate-800/50 border border-white/10 text-slate-300 hover:text-white hover:bg-slate-700/50 transition-colors"
              title={isZh ? '查看详情' : 'View Details'}
            >
              <Eye className="h-4 w-4" />
            </motion.button>

            <motion.button
              whileHover={{ scale: 1.1 }}
              whileTap={{ scale: 0.9 }}
              onClick={onConsole}
              className="p-2 rounded-lg bg-slate-800/50 border border-white/10 text-slate-300 hover:text-white hover:bg-slate-700/50 transition-colors"
              title={isZh ? '打开终端' : 'Open Console'}
            >
              <Terminal className="h-4 w-4" />
            </motion.button>

            {isRunning ? (
              <motion.button
                whileHover={{ scale: 1.1 }}
                whileTap={{ scale: 0.9 }}
                onClick={onStop}
                disabled={isProcessing}
                className="p-2 rounded-lg bg-orange-500/20 border border-orange-500/30 text-orange-400 hover:bg-orange-500/30 transition-colors disabled:opacity-50"
                title={isZh ? '停止' : 'Stop'}
              >
                <Square className="h-4 w-4" />
              </motion.button>
            ) : (
              <motion.button
                whileHover={{ scale: 1.1 }}
                whileTap={{ scale: 0.9 }}
                onClick={onStart}
                disabled={isProcessing || !isStopped}
                className="p-2 rounded-lg bg-green-500/20 border border-green-500/30 text-green-400 hover:bg-green-500/30 transition-colors disabled:opacity-50"
                title={isZh ? '启动' : 'Start'}
              >
                <Play className="h-4 w-4" />
              </motion.button>
            )}

            <motion.button
              whileHover={{ scale: 1.1 }}
              whileTap={{ scale: 0.9 }}
              onClick={onRestart}
              disabled={!isRunning}
              className="p-2 rounded-lg bg-blue-500/20 border border-blue-500/30 text-blue-400 hover:bg-blue-500/30 transition-colors disabled:opacity-50"
              title={isZh ? '重启' : 'Restart'}
            >
              <RotateCw className="h-4 w-4" />
            </motion.button>
          </motion.div>

          {/* 更多操作 */}
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <motion.button
                whileHover={{ scale: 1.1 }}
                whileTap={{ scale: 0.9 }}
                className="p-2 rounded-lg bg-slate-800/50 border border-white/10 text-slate-300 hover:text-white hover:bg-slate-700/50 transition-colors"
              >
                <MoreHorizontal className="h-4 w-4" />
              </motion.button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align="end"
              className="bg-slate-900/95 backdrop-blur-xl border-white/10"
            >
              <DropdownMenuItem
                onClick={onView}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Settings className="h-4 w-4 mr-2" />
                {isZh ? '配置' : 'Settings'}
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={onConsole}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Terminal className="h-4 w-4 mr-2" />
                {isZh ? '终端' : 'Console'}
              </DropdownMenuItem>
              <DropdownMenuSeparator className="bg-white/10" />
              <DropdownMenuItem
                onClick={() => {
                  navigator.clipboard.writeText(vm.id);
                }}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Copy className="h-4 w-4 mr-2" />
                {isZh ? '复制 ID' : 'Copy ID'}
              </DropdownMenuItem>
              <DropdownMenuSeparator className="bg-white/10" />
              <DropdownMenuItem
                onClick={onDelete}
                className="text-red-400 focus:bg-red-500/20 focus:text-red-300"
              >
                <Trash2 className="h-4 w-4 mr-2" />
                {isZh ? '删除' : 'Delete'}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </GlassCard>
  );
};

// 主组件
const VMList: React.FC<VMListProps> = ({
  vms,
  templates,
  isLoading,
  onCreateVM,
  onStartVM,
  onStopVM,
  onRestartVM,
  onDeleteVM,
  onViewDetail,
  onOpenConsole,
}) => {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [searchTerm, setSearchTerm] = useState('');
  const [filterStatus, setFilterStatus] = useState<string>('all');
  const [selectedTemplate, setSelectedTemplate] = useState<VMTemplate | null>(null);
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<HarvestVM | null>(null);

  // 过滤 VM
  const filteredVMs = vms.filter((vm) => {
    const matchesSearch = vm.name.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = filterStatus === 'all' || vm.status === filterStatus;
    return matchesSearch && matchesStatus;
  });

  // 处理操作
  const handleStart = useCallback(async (vm: HarvestVM) => {
    try {
      await onStartVM(vm);
      toast({
        title: isZh ? '启动成功' : 'Started',
        description: `${vm.name} ${isZh ? '已启动' : 'has been started'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '启动失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [onStartVM, toast, isZh]);

  const handleStop = useCallback(async (vm: HarvestVM) => {
    try {
      await onStopVM(vm);
      toast({
        title: isZh ? '停止成功' : 'Stopped',
        description: `${vm.name} ${isZh ? '已停止' : 'has been stopped'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '停止失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [onStopVM, toast, isZh]);

  const handleRestart = useCallback(async (vm: HarvestVM) => {
    try {
      await onRestartVM(vm);
      toast({
        title: isZh ? '重启成功' : 'Restarted',
        description: `${vm.name} ${isZh ? '正在重启' : 'is restarting'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '重启失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [onRestartVM, toast, isZh]);

  const handleDelete = useCallback(async (vm: HarvestVM) => {
    try {
      await onDeleteVM(vm);
      setDeleteTarget(null);
      toast({
        title: isZh ? '删除成功' : 'Deleted',
        description: `${vm.name} ${isZh ? '已删除' : 'has been deleted'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '删除失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [onDeleteVM, toast, isZh]);

  const TEXT = {
    title: { zh: '虚拟机管理', en: 'Virtual Machines' },
    subtitle: { zh: '管理 Harvester 虚拟机实例', en: 'Manage Harvester VM instances' },
    create: { zh: '创建虚拟机', en: 'Create VM' },
    search: { zh: '搜索虚拟机...', en: 'Search VMs...' },
    filterStatus: { zh: '状态筛选', en: 'Filter by Status' },
    all: { zh: '全部', en: 'All' },
    running: { zh: '运行中', en: 'Running' },
    stopped: { zh: '已停止', en: 'Stopped' },
    templates: { zh: '快速创建', en: 'Quick Create' },
    templateDesc: { zh: '使用预定义模板快速创建虚拟机', en: 'Quickly create VMs using predefined templates' },
    confirmDelete: { zh: '确认删除', en: 'Confirm Delete' },
    deleteWarning: { zh: '此操作将永久删除该虚拟机，是否继续？', en: 'This will permanently delete the VM. Continue?' },
    cancel: { zh: '取消', en: 'Cancel' },
    confirm: { zh: '确认', en: 'Confirm' },
  };

  return (
    <div className="space-y-6">
      {/* 头部 */}
      <GlassCard className="p-6">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <h2 className="text-xl font-bold text-white">{TEXT.title[isZh ? 'zh' : 'en']}</h2>
            <p className="text-sm text-slate-400">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
          </div>
          <GradientButton onClick={() => setShowCreateDialog(true)}>
            <Plus className="h-4 w-4 mr-2" />
            {TEXT.create[isZh ? 'zh' : 'en']}
          </GradientButton>
        </div>

        {/* 搜索和筛选 */}
        <div className="flex flex-col sm:flex-row gap-3 mt-6">
          <div className="flex-1">
            <Input
              placeholder={TEXT.search[isZh ? 'zh' : 'en']}
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="bg-slate-800/50 border-white/10 text-white placeholder:text-slate-500"
            />
          </div>
          <Select value={filterStatus} onValueChange={setFilterStatus}>
            <SelectTrigger className="w-40 bg-slate-800/50 border-white/10 text-white">
              <SelectValue placeholder={TEXT.filterStatus[isZh ? 'zh' : 'en']} />
            </SelectTrigger>
            <SelectContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
              <SelectItem value="all">{TEXT.all[isZh ? 'zh' : 'en']}</SelectItem>
              <SelectItem value="Running">{isZh ? '运行中' : 'Running'}</SelectItem>
              <SelectItem value="Stopped">{isZh ? '已停止' : 'Stopped'}</SelectItem>
              <SelectItem value="Provisioning">{isZh ? '创建中' : 'Provisioning'}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </GlassCard>

      {/* VM 列表 */}
      <div className="space-y-3">
        <AnimatePresence mode="wait">
          {isLoading ? (
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              className="space-y-3"
            >
              {Array.from({ length: 3 }).map((_, i) => (
                <VMListItemSkeleton key={i} />
              ))}
            </motion.div>
          ) : filteredVMs.length === 0 ? (
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              className="text-center py-16"
            >
              <Server className="h-16 w-16 mx-auto text-slate-600 mb-4" />
              <h3 className="text-lg font-medium text-slate-400">
                {isZh ? '暂无虚拟机' : 'No VMs'}
              </h3>
              <p className="text-sm text-slate-500 mt-2">
                {isZh ? '点击上方按钮创建虚拟机' : 'Click the button above to create a VM'}
              </p>
            </motion.div>
          ) : (
            filteredVMs.map((vm, index) => (
              <motion.div
                key={vm.id}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -20 }}
                transition={{ delay: index * 0.05 }}
              >
                <VMListItem
                  vm={vm}
                  onStart={() => handleStart(vm)}
                  onStop={() => handleStop(vm)}
                  onRestart={() => handleRestart(vm)}
                  onDelete={() => setDeleteTarget(vm)}
                  onView={() => onViewDetail(vm)}
                  onConsole={() => onOpenConsole(vm)}
                  isZh={isZh}
                />
              </motion.div>
            ))
          )}
        </AnimatePresence>
      </div>

      {/* 创建 VM 对话框 */}
      <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
        <DialogContent className="bg-slate-900/95 backdrop-blur-xl border-white/10 max-w-3xl">
          <DialogHeader>
            <DialogTitle className="text-white">{TEXT.templates[isZh ? 'zh' : 'en']}</DialogTitle>
            <DialogDescription className="text-slate-400">
              {TEXT.templateDesc[isZh ? 'zh' : 'en']}
            </DialogDescription>
          </DialogHeader>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 py-4">
            {templates.map((template) => (
              <motion.div
                key={template.id}
                whileHover={{ scale: 1.02 }}
                whileTap={{ scale: 0.98 }}
                onClick={() => {
                  setSelectedTemplate(template);
                  onCreateVM(template);
                  setShowCreateDialog(false);
                }}
                className={`
                  p-5 rounded-xl cursor-pointer
                  bg-slate-800/50 border border-white/10
                  hover:border-purple-500/50 hover:bg-slate-800/80
                  transition-all duration-300
                  ${selectedTemplate?.id === template.id ? 'border-purple-500 bg-purple-500/10' : ''}
                `}
              >
                <div className="flex items-start justify-between mb-3">
                  <h3 className="font-semibold text-white">{template.name}</h3>
                  {template.recommended && (
                    <Badge className="bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0">
                      {isZh ? '推荐' : 'Recommended'}
                    </Badge>
                  )}
                </div>
                <p className="text-sm text-slate-400 mb-4">{template.description}</p>
                <div className="space-y-2 text-xs text-slate-500">
                  <div className="flex justify-between">
                    <span>CPU</span>
                    <span className="text-slate-300">{template.resources.cpu} {isZh ? '核' : 'cores'}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>{isZh ? '内存' : 'Memory'}</span>
                    <span className="text-slate-300">{template.resources.memory}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>{isZh ? '存储' : 'Storage'}</span>
                    <span className="text-slate-300">{template.resources.storage}</span>
                  </div>
                </div>
                <div className="mt-4 pt-3 border-t border-white/10 flex items-center justify-between">
                  <span className="text-green-400 font-medium">
                    ${template.estimatedCost}/{isZh ? '小时' : 'hour'}
                  </span>
                  <ChevronRight className="h-4 w-4 text-slate-500" />
                </div>
              </motion.div>
            ))}
          </div>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={!!deleteTarget} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-2">
              <AlertCircle className="h-5 w-5 text-red-400" />
              {TEXT.confirmDelete[isZh ? 'zh' : 'en']}
            </DialogTitle>
            <DialogDescription className="text-slate-400">
              {TEXT.deleteWarning[isZh ? 'zh' : 'en']}
            </DialogDescription>
          </DialogHeader>
          {deleteTarget && (
            <div className="py-4">
              <GlassCard className="p-4" hover={false}>
                <div className="flex items-center gap-3">
                  <Server className="h-8 w-8 text-slate-400" />
                  <div>
                    <p className="font-medium text-white">{deleteTarget.name}</p>
                    <p className="text-sm text-slate-400">{deleteTarget.id}</p>
                  </div>
                </div>
              </GlassCard>
            </div>
          )}
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setDeleteTarget(null)}
              className="border-white/10 text-slate-300 hover:bg-slate-800/50"
            >
              {TEXT.cancel[isZh ? 'zh' : 'en']}
            </Button>
            <GradientButton
              variant="danger"
              onClick={() => deleteTarget && handleDelete(deleteTarget)}
            >
              <Trash2 className="h-4 w-4 mr-2" />
              {TEXT.confirm[isZh ? 'zh' : 'en']}
            </GradientButton>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default VMList;
