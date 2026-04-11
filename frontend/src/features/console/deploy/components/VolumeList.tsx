import React, { useState, useCallback } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  HardDrive,
  Plus,
  Trash2,
  MoreHorizontal,
  ChevronRight,
  AlertCircle,
  CheckCircle2,
  Clock,
  Database,
  Copy,
  Expand,
  Download,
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
import type { HarvestVolume } from '../api/harvestApi';
import { VolumeListItemSkeleton } from './DeploySkeleton';

interface VolumeListProps {
  volumes: HarvestVolume[];
  isLoading: boolean;
  onCreateVolume: () => void;
  onDeleteVolume: (volume: HarvestVolume) => Promise<void>;
  onExpandVolume: (volume: HarvestVolume, newSize: string) => Promise<void>;
  onExportVolume: (volume: HarvestVolume) => Promise<void>;
  onCloneVolume: (volume: HarvestVolume) => Promise<void>;
}

const phaseConfig: Record<string, { color: string; bg: string; icon: React.ReactNode; label: string }> = {
  Bound: {
    color: 'text-green-400',
    bg: 'bg-green-500/20 border-green-500/30',
    icon: <CheckCircle2 className="h-3.5 w-3.5" />,
    label: '已绑定',
  },
  Pending: {
    color: 'text-yellow-400',
    bg: 'bg-yellow-500/20 border-yellow-500/30',
    icon: <Clock className="h-3.5 w-3.5" />,
    label: '等待中',
  },
  Lost: {
    color: 'text-red-400',
    bg: 'bg-red-500/20 border-red-500/30',
    icon: <AlertCircle className="h-3.5 w-3.5" />,
    label: '已丢失',
  },
};

// 渐变按钮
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

// 使用进度条
const UsageBar: React.FC<{ used: number; total: number }> = ({ used, total }) => {
  const percentage = total > 0 ? Math.round((used / total) * 100) : 0;

  const getColor = (pct: number) => {
    if (pct >= 90) return 'bg-red-500';
    if (pct >= 70) return 'bg-orange-500';
    if (pct >= 50) return 'bg-yellow-500';
    return 'bg-green-500';
  };

  return (
    <div className="w-full">
      <div className="flex items-center justify-between text-xs text-slate-400 mb-1">
        <span>Used</span>
        <span>{percentage}%</span>
      </div>
      <div className="w-full h-2 bg-slate-700/50 rounded-full overflow-hidden">
        <motion.div
          initial={{ width: 0 }}
          animate={{ width: `${percentage}%` }}
          transition={{ duration: 0.5 }}
          className={`h-full ${getColor(percentage)} rounded-full`}
        />
      </div>
    </div>
  );
};

// 卷列表项
const VolumeListItem: React.FC<{
  volume: HarvestVolume;
  onExpand: () => void;
  onDelete: () => void;
  onExport: () => void;
  onClone: () => void;
  isZh: boolean;
}> = ({ volume, onExpand, onDelete, onExport, onClone, isZh }) => {
  const phase = phaseConfig[volume.phase] || phaseConfig.Pending;

  // 解析大小
  const parseSize = (size: string) => {
    const match = size.match(/(\d+)(Gi|Mi|Ti)/);
    if (match) {
      return parseInt(match[1]);
    }
    return 0;
  };

  const sizeValue = parseSize(volume.size);
  const usedValue = volume.used ? parseSize(volume.used) : 0;

  return (
    <GlassCard className="p-5">
      <div className="flex items-center justify-between gap-4">
        {/* 左侧图标和信息 */}
        <div className="flex items-center gap-4 flex-1">
          <div className="p-3 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 border border-blue-500/20">
            <HardDrive className="h-6 w-6 text-blue-400" />
          </div>
          <div className="flex-1 min-w-0 space-y-1">
            <div className="flex items-center gap-3">
              <h3 className="font-semibold text-white truncate">{volume.name}</h3>
              <Badge
                className={`${phase.bg} ${phase.color} border flex items-center gap-1.5 px-2 py-0.5`}
              >
                {phase.icon}
                {isZh ? phase.label : volume.phase}
              </Badge>
            </div>
            <div className="flex items-center gap-4 text-xs text-slate-400">
              <span>{volume.namespace}</span>
              <span className="flex items-center gap-1">
                <Database className="h-3 w-3" />
                {volume.storageClass}
              </span>
              <span>{new Date(volume.created).toLocaleDateString()}</span>
            </div>
          </div>
        </div>

        {/* 中间使用量 */}
        <div className="w-32">
          <div className="text-sm font-medium text-white mb-1">{volume.size}</div>
          {volume.used && <UsageBar used={usedValue} total={sizeValue} />}
        </div>

        {/* 右侧操作 */}
        <div className="flex items-center gap-2">
          <motion.button
            whileHover={{ scale: 1.1 }}
            whileTap={{ scale: 0.9 }}
            onClick={onExpand}
            className="p-2 rounded-lg bg-slate-800/50 border border-white/10 text-slate-300 hover:text-white hover:bg-slate-700/50 transition-colors"
            title={isZh ? '扩容' : 'Expand'}
          >
            <Expand className="h-4 w-4" />
          </motion.button>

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
                onClick={() => navigator.clipboard.writeText(volume.id)}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Copy className="h-4 w-4 mr-2" />
                {isZh ? '复制 ID' : 'Copy ID'}
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={onClone}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Database className="h-4 w-4 mr-2" />
                {isZh ? '克隆' : 'Clone'}
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={onExport}
                className="text-slate-300 focus:bg-slate-800/50 focus:text-white"
              >
                <Download className="h-4 w-4 mr-2" />
                {isZh ? '导出' : 'Export'}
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
const VolumeList: React.FC<VolumeListProps> = ({
  volumes,
  isLoading,
  onCreateVolume,
  onDeleteVolume,
  onExpandVolume,
  onExportVolume,
  onCloneVolume,
}) => {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [searchTerm, setSearchTerm] = useState('');
  const [filterPhase, setFilterPhase] = useState<string>('all');
  const [deleteTarget, setDeleteTarget] = useState<HarvestVolume | null>(null);
  const [expandTarget, setExpandTarget] = useState<HarvestVolume | null>(null);
  const [newSize, setNewSize] = useState('');

  // 过滤卷
  const filteredVolumes = volumes.filter((vol) => {
    const matchesSearch = vol.name.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesPhase = filterPhase === 'all' || vol.phase === filterPhase;
    return matchesSearch && matchesPhase;
  });

  const handleDelete = useCallback(async (volume: HarvestVolume) => {
    try {
      await onDeleteVolume(volume);
      setDeleteTarget(null);
      toast({
        title: isZh ? '删除成功' : 'Deleted',
        description: `${volume.name} ${isZh ? '已删除' : 'has been deleted'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '删除失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [onDeleteVolume, toast, isZh]);

  const handleExpand = useCallback(async () => {
    if (!expandTarget || !newSize) return;
    try {
      await onExpandVolume(expandTarget, newSize);
      setExpandTarget(null);
      setNewSize('');
      toast({
        title: isZh ? '扩容成功' : 'Expanded',
        description: `${expandTarget.name} ${isZh ? '已扩容至' : 'expanded to'} ${newSize}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '扩容失败' : 'Failed',
        description: String(error),
        variant: 'destructive',
      });
    }
  }, [expandTarget, newSize, onExpandVolume, toast, isZh]);

  const TEXT = {
    title: { zh: '存储卷', en: 'Volumes' },
    subtitle: { zh: '管理持久化存储卷', en: 'Manage persistent volumes' },
    create: { zh: '创建卷', en: 'Create Volume' },
    search: { zh: '搜索卷...', en: 'Search volumes...' },
    filterPhase: { zh: '状态筛选', en: 'Filter by Phase' },
    all: { zh: '全部', en: 'All' },
    bound: { zh: '已绑定', en: 'Bound' },
    pending: { zh: '等待中', en: 'Pending' },
    expandTitle: { zh: '扩容卷', en: 'Expand Volume' },
    expandDesc: { zh: '输入新的卷大小（必须大于当前大小）', en: 'Enter new volume size (must be larger than current)' },
    newSize: { zh: '新大小', en: 'New Size' },
    cancel: { zh: '取消', en: 'Cancel' },
    confirm: { zh: '确认', en: 'Confirm' },
    deleteTitle: { zh: '确认删除', en: 'Confirm Delete' },
    deleteWarning: { zh: '此操作将永久删除该卷，是否继续？', en: 'This will permanently delete the volume. Continue?' },
  };

  return (
    <div className="space-y-6">
      {/* 头部 */}
      <GlassCard className="p-6">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <div className="p-3 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 border border-blue-500/20">
              <HardDrive className="h-6 w-6 text-blue-400" />
            </div>
            <div>
              <h2 className="text-xl font-bold text-white">{TEXT.title[isZh ? 'zh' : 'en']}</h2>
              <p className="text-sm text-slate-400">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
            </div>
          </div>
          <GradientButton onClick={onCreateVolume}>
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
          <Select value={filterPhase} onValueChange={setFilterPhase}>
            <SelectTrigger className="w-40 bg-slate-800/50 border-white/10 text-white">
              <SelectValue placeholder={TEXT.filterPhase[isZh ? 'zh' : 'en']} />
            </SelectTrigger>
            <SelectContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
              <SelectItem value="all">{TEXT.all[isZh ? 'zh' : 'en']}</SelectItem>
              <SelectItem value="Bound">{TEXT.bound[isZh ? 'zh' : 'en']}</SelectItem>
              <SelectItem value="Pending">{TEXT.pending[isZh ? 'zh' : 'en']}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </GlassCard>

      {/* 统计概览 */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <GlassCard className="p-4" hover={false}>
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-lg bg-blue-500/20">
              <Database className="h-5 w-5 text-blue-400" />
            </div>
            <div>
              <p className="text-sm text-slate-400">{isZh ? '总卷数' : 'Total'}</p>
              <p className="text-xl font-bold text-white">{volumes.length}</p>
            </div>
          </div>
        </GlassCard>
        <GlassCard className="p-4" hover={false}>
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-lg bg-green-500/20">
              <CheckCircle2 className="h-5 w-5 text-green-400" />
            </div>
            <div>
              <p className="text-sm text-slate-400">{isZh ? '已绑定' : 'Bound'}</p>
              <p className="text-xl font-bold text-white">
                {volumes.filter((v) => v.phase === 'Bound').length}
              </p>
            </div>
          </div>
        </GlassCard>
        <GlassCard className="p-4" hover={false}>
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-lg bg-yellow-500/20">
              <Clock className="h-5 w-5 text-yellow-400" />
            </div>
            <div>
              <p className="text-sm text-slate-400">{isZh ? '等待中' : 'Pending'}</p>
              <p className="text-xl font-bold text-white">
                {volumes.filter((v) => v.phase === 'Pending').length}
              </p>
            </div>
          </div>
        </GlassCard>
        <GlassCard className="p-4" hover={false}>
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-lg bg-purple-500/20">
              <HardDrive className="h-5 w-5 text-purple-400" />
            </div>
            <div>
              <p className="text-sm text-slate-400">{isZh ? '总容量' : 'Total Size'}</p>
              <p className="text-xl font-bold text-white">
                {volumes.reduce((acc, v) => {
                  const match = v.size.match(/(\d+)/);
                  return acc + (match ? parseInt(match[1]) : 0);
                }, 0)} Gi
              </p>
            </div>
          </div>
        </GlassCard>
      </div>

      {/* 卷列表 */}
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
                <VolumeListItemSkeleton key={i} />
              ))}
            </motion.div>
          ) : filteredVolumes.length === 0 ? (
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              className="text-center py-16"
            >
              <HardDrive className="h-16 w-16 mx-auto text-slate-600 mb-4" />
              <h3 className="text-lg font-medium text-slate-400">
                {isZh ? '暂无卷' : 'No Volumes'}
              </h3>
              <p className="text-sm text-slate-500 mt-2">
                {isZh ? '点击上方按钮创建卷' : 'Click the button above to create a volume'}
              </p>
            </motion.div>
          ) : (
            filteredVolumes.map((volume, index) => (
              <motion.div
                key={volume.id}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -20 }}
                transition={{ delay: index * 0.05 }}
              >
                <VolumeListItem
                  volume={volume}
                  onExpand={() => {
                    setExpandTarget(volume);
                    setNewSize(volume.size);
                  }}
                  onDelete={() => setDeleteTarget(volume)}
                  onExport={() => onExportVolume(volume)}
                  onClone={() => onCloneVolume(volume)}
                  isZh={isZh}
                />
              </motion.div>
            ))
          )}
        </AnimatePresence>
      </div>

      {/* 扩容对话框 */}
      <Dialog open={!!expandTarget} onOpenChange={() => { setExpandTarget(null); setNewSize(''); }}>
        <DialogContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-2">
              <Expand className="h-5 w-5 text-blue-400" />
              {TEXT.expandTitle[isZh ? 'zh' : 'en']}
            </DialogTitle>
            <DialogDescription className="text-slate-400">
              {TEXT.expandDesc[isZh ? 'zh' : 'en']}
            </DialogDescription>
          </DialogHeader>
          {expandTarget && (
            <div className="py-4 space-y-4">
              <GlassCard className="p-4" hover={false}>
                <div className="flex items-center gap-3">
                  <HardDrive className="h-8 w-8 text-slate-400" />
                  <div>
                    <p className="font-medium text-white">{expandTarget.name}</p>
                    <p className="text-sm text-slate-400">
                      {isZh ? '当前大小' : 'Current'}: {expandTarget.size}
                    </p>
                  </div>
                </div>
              </GlassCard>
              <div>
                <label className="text-sm text-slate-400 mb-2 block">
                  {TEXT.newSize[isZh ? 'zh' : 'en']}
                </label>
                <Input
                  value={newSize}
                  onChange={(e) => setNewSize(e.target.value)}
                  placeholder="e.g., 20Gi"
                  className="bg-slate-800/50 border-white/10 text-white"
                />
              </div>
            </div>
          )}
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => { setExpandTarget(null); setNewSize(''); }}
              className="border-white/10 text-slate-300 hover:bg-slate-800/50"
            >
              {TEXT.cancel[isZh ? 'zh' : 'en']}
            </Button>
            <GradientButton onClick={handleExpand}>
              {TEXT.confirm[isZh ? 'zh' : 'en']}
            </GradientButton>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={!!deleteTarget} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent className="bg-slate-900/95 backdrop-blur-xl border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-2">
              <AlertCircle className="h-5 w-5 text-red-400" />
              {TEXT.deleteTitle[isZh ? 'zh' : 'en']}
            </DialogTitle>
            <DialogDescription className="text-slate-400">
              {TEXT.deleteWarning[isZh ? 'zh' : 'en']}
            </DialogDescription>
          </DialogHeader>
          {deleteTarget && (
            <div className="py-4">
              <GlassCard className="p-4" hover={false}>
                <div className="flex items-center gap-3">
                  <HardDrive className="h-8 w-8 text-slate-400" />
                  <div>
                    <p className="font-medium text-white">{deleteTarget.name}</p>
                    <p className="text-sm text-slate-400">{deleteTarget.size}</p>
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

export default VolumeList;
