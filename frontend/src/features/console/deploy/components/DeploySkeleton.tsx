import React from 'react';
import { motion } from 'framer-motion';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

// 统计卡片骨架屏
export const StatCardSkeleton: React.FC = () => (
  <motion.div
    initial={{ opacity: 0 }}
    animate={{ opacity: 1 }}
    exit={{ opacity: 0 }}
    className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-2xl p-6"
  >
    <div className="flex items-center gap-4">
      <Skeleton className="h-12 w-12 rounded-xl bg-slate-700/50" />
      <div className="flex-1">
        <Skeleton className="h-4 w-24 mb-2 bg-slate-700/50" />
        <Skeleton className="h-8 w-16 bg-slate-700/50" />
      </div>
    </div>
    <div className="mt-4 flex items-center gap-2">
      <Skeleton className="h-4 w-20 bg-slate-700/50" />
    </div>
  </motion.div>
);

// VM 列表项骨架屏
export const VMListItemSkeleton: React.FC = () => (
  <div className="bg-slate-900/30 backdrop-blur-sm border border-white/5 rounded-xl p-4 animate-pulse">
    <div className="flex items-start justify-between">
      <div className="flex-1 space-y-3">
        <div className="flex items-center gap-3">
          <Skeleton className="h-5 w-32 bg-slate-700/50" />
          <Skeleton className="h-5 w-16 bg-slate-700/50" />
          <Skeleton className="h-5 w-20 bg-slate-700/50" />
        </div>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <Skeleton className="h-4 w-24 bg-slate-700/50" />
          <Skeleton className="h-4 w-24 bg-slate-700/50" />
          <Skeleton className="h-4 w-24 bg-slate-700/50" />
          <Skeleton className="h-4 w-24 bg-slate-700/50" />
        </div>
        <div className="w-32 bg-slate-700/50 rounded-full h-2">
          <Skeleton className="h-2 w-20 bg-slate-600/50" />
        </div>
      </div>
      <div className="flex items-center gap-2 ml-4">
        <Skeleton className="h-8 w-16 bg-slate-700/50" />
        <Skeleton className="h-8 w-16 bg-slate-700/50" />
        <Skeleton className="h-8 w-16 bg-slate-700/50" />
      </div>
    </div>
  </div>
);

// 卷列表项骨架屏
export const VolumeListItemSkeleton: React.FC = () => (
  <div className="bg-slate-900/30 backdrop-blur-sm border border-white/5 rounded-xl p-4 animate-pulse">
    <div className="flex items-center justify-between">
      <div className="flex items-center gap-4 flex-1">
        <Skeleton className="h-10 w-10 rounded-lg bg-slate-700/50" />
        <div className="flex-1 space-y-2">
          <Skeleton className="h-4 w-32 bg-slate-700/50" />
          <Skeleton className="h-3 w-24 bg-slate-700/50" />
        </div>
      </div>
      <div className="flex items-center gap-6">
        <Skeleton className="h-4 w-20 bg-slate-700/50" />
        <Skeleton className="h-4 w-20 bg-slate-700/50" />
        <Skeleton className="h-8 w-24 bg-slate-700/50" />
      </div>
    </div>
  </div>
);

// 节点卡片骨架屏
export const NodeCardSkeleton: React.FC = () => (
  <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
    <CardHeader className="pb-2">
      <div className="flex items-center justify-between">
        <Skeleton className="h-5 w-24 bg-slate-700/50" />
        <Skeleton className="h-5 w-16 bg-slate-700/50" />
      </div>
    </CardHeader>
    <CardContent className="space-y-4">
      <Skeleton className="h-8 w-full bg-slate-700/50" />
      <Skeleton className="h-2 w-full bg-slate-700/50" />
      <div className="grid grid-cols-3 gap-4">
        <Skeleton className="h-12 bg-slate-700/50" />
        <Skeleton className="h-12 bg-slate-700/50" />
        <Skeleton className="h-12 bg-slate-700/50" />
      </div>
    </CardContent>
  </Card>
);

// 图表骨架屏
export const ChartSkeleton: React.FC = () => (
  <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
    <CardHeader>
      <Skeleton className="h-5 w-32 bg-slate-700/50" />
    </CardHeader>
    <CardContent>
      <Skeleton className="h-[200px] w-full bg-slate-700/50" />
    </CardContent>
  </Card>
);

// 表格骨架屏
export const TableSkeleton: React.FC<{ rows?: number; columns?: number }> = ({
  rows = 5,
  columns = 4
}) => (
  <div className="space-y-3">
    {/* 表头 */}
    <div className="flex gap-4 pb-3 border-b border-white/10">
      {Array.from({ length: columns }).map((_, i) => (
        <Skeleton key={`header-${i}`} className="h-4 flex-1 bg-slate-700/50" />
      ))}
    </div>
    {/* 行 */}
    {Array.from({ length: rows }).map((_, rowIdx) => (
      <div key={`row-${rowIdx}`} className="flex gap-4 py-3">
        {Array.from({ length: columns }).map((_, colIdx) => (
          <Skeleton key={`cell-${rowIdx}-${colIdx}`} className="h-4 flex-1 bg-slate-700/50" />
        ))}
      </div>
    ))}
  </div>
);

// 部署向导骨架屏
export const DeploymentWizardSkeleton: React.FC = () => (
  <div className="space-y-6">
    {/* 步骤指示器 */}
    <div className="flex items-center justify-center gap-4">
      {Array.from({ length: 4 }).map((_, i) => (
        <React.Fragment key={i}>
          <Skeleton className="h-10 w-10 rounded-full bg-slate-700/50" />
          {i < 3 && <Skeleton className="h-1 w-20 bg-slate-700/50" />}
        </React.Fragment>
      ))}
    </div>
    {/* 内容区域 */}
    <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
      <CardContent className="p-6 min-h-[400px]">
        <div className="space-y-4">
          <Skeleton className="h-6 w-48 bg-slate-700/50" />
          <div className="grid grid-cols-2 gap-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-32 bg-slate-700/50" />
            ))}
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
);

// 完整页面骨架屏
export const DeployPageSkeleton: React.FC = () => (
  <div className="space-y-6">
    {/* 统计概览骨架屏 */}
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      {Array.from({ length: 4 }).map((_, i) => (
        <StatCardSkeleton key={i} />
      ))}
    </div>
    {/* 列表骨架屏 */}
    <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
      <CardHeader>
        <div className="flex items-center justify-between">
          <Skeleton className="h-6 w-48 bg-slate-700/50" />
          <Skeleton className="h-10 w-32 bg-slate-700/50" />
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        {Array.from({ length: 5 }).map((_, i) => (
          <VMListItemSkeleton key={i} />
        ))}
      </CardContent>
    </Card>
  </div>
);

// 详情页面骨架屏
export const DetailPageSkeleton: React.FC = () => (
  <div className="space-y-6">
    {/* 头部 */}
    <div className="flex items-center justify-between">
      <div className="flex items-center gap-4">
        <Skeleton className="h-10 w-10 bg-slate-700/50" />
        <div>
          <Skeleton className="h-6 w-48 bg-slate-700/50 mb-2" />
          <Skeleton className="h-4 w-32 bg-slate-700/50" />
        </div>
      </div>
      <div className="flex items-center gap-2">
        <Skeleton className="h-10 w-24 bg-slate-700/50" />
        <Skeleton className="h-10 w-24 bg-slate-700/50" />
      </div>
    </div>
    {/* 内容 */}
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div className="lg:col-span-2 space-y-6">
        <ChartSkeleton />
        <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
          <CardContent className="p-6">
            <TableSkeleton rows={5} columns={4} />
          </CardContent>
        </Card>
      </div>
      <div className="space-y-6">
        <NodeCardSkeleton />
        <NodeCardSkeleton />
      </div>
    </div>
  </div>
);

export default {
  StatCardSkeleton,
  VMListItemSkeleton,
  VolumeListItemSkeleton,
  NodeCardSkeleton,
  ChartSkeleton,
  TableSkeleton,
  DeploymentWizardSkeleton,
  DeployPageSkeleton,
  DetailPageSkeleton,
};
