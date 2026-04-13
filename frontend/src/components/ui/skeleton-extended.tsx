/**
 * 扩展的骨架屏组件 - 第四轮迭代优化版
 * 统一加载状态样式，匹配玻璃态设计系统
 */

import React from 'react';
import { motion } from 'framer-motion';
import { Skeleton as BaseSkeleton } from './skeleton';
import { cn } from '@/lib/utils';

// 统一的 Skeleton 基础组件
interface SkeletonProps {
  className?: string;
  variant?: 'default' | 'card' | 'text' | 'avatar' | 'button' | 'circle';
  children?: React.ReactNode;
}

export function Skeleton({ className = '', variant = 'default', children }: SkeletonProps) {
  const baseStyles = 'bg-white/10 animate-pulse';

  const variantStyles = {
    default: 'h-4 rounded-lg',
    card: 'h-32 rounded-2xl',
    text: 'h-4 rounded',
    avatar: 'h-12 w-12 rounded-full',
    button: 'h-10 w-24 rounded-xl',
    circle: 'rounded-full',
  };

  return (
    <BaseSkeleton
      className={cn(baseStyles, variantStyles[variant], className)}
    />
  );
}

// 玻璃态卡片骨架屏
export function GlassCardSkeleton({ className, children }: { className?: string; children?: React.ReactNode }) {
  return (
    <div className={cn(
      'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 p-6',
      className
    )}>
      <div className="space-y-4">
        <Skeleton variant="text" className="h-6 w-3/5" />
        <Skeleton variant="text" className="w-full" />
        <Skeleton variant="text" className="w-4/5" />
        <div className="flex gap-2 mt-4">
          <Skeleton variant="button" />
          <Skeleton variant="button" />
        </div>
      </div>
      {children}
    </div>
  );
}

/**
 * KPI 卡片骨架屏
 */
export function KpiCardSkeleton({ count = 4 }: { count?: number }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      {Array.from({ length: count }).map((_, i) => (
        <motion.div
          key={i}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3, delay: i * 0.1 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 p-6"
        >
          <div className="space-y-4">
            <Skeleton variant="avatar" className="h-10 w-10" />
            <div className="space-y-2">
              <Skeleton variant="text" className="w-20" />
              <Skeleton variant="text" className="w-16 h-8" />
            </div>
          </div>
        </motion.div>
      ))}
    </div>
  );
}

/**
 * 页面头部骨架屏
 */
export function PageHeaderSkeleton() {
  return (
    <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div className="flex items-center gap-3">
        <Skeleton variant="avatar" className="h-12 w-12" />
        <div className="space-y-2">
          <Skeleton variant="text" className="w-48 h-8" />
          <Skeleton variant="text" className="w-64" />
        </div>
      </div>
      <Skeleton variant="button" />
    </div>
  );
}

/**
 * 卡片列表骨架屏
 */
export function CardListSkeleton({ count = 3, columns = 3 }: { count?: number; columns?: number }) {
  const gridCols: Record<number, string> = {
    1: 'grid-cols-1',
    2: 'grid-cols-1 md:grid-cols-2',
    3: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3',
    4: 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-4',
  };

  return (
    <div className={cn(`grid ${gridCols[columns] || gridCols[3]} gap-6`)}>
      {Array.from({ length: count }).map((_, i) => (
        <motion.div
          key={i}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3, delay: i * 0.1 }}
        >
          <GlassCardSkeleton />
        </motion.div>
      ))}
    </div>
  );
}

/**
 * 表格骨架屏
 */
export function TableSkeleton({ rows = 5, columns = 4 }: { rows?: number; columns?: number }) {
  return (
    <div className="space-y-3">
      {/* Header */}
      <div className="flex gap-4 p-4 rounded-xl bg-white/5 border border-white/10">
        {Array.from({ length: columns }).map((_, i) => (
          <Skeleton key={`header-${i}`} variant="text" className="flex-1 h-5" />
        ))}
      </div>

      {/* Rows */}
      {Array.from({ length: rows }).map((_, rowIndex) => (
        <motion.div
          key={rowIndex}
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ duration: 0.3, delay: rowIndex * 0.05 }}
          className="flex gap-4 p-4 rounded-xl bg-white/5 border border-white/10"
        >
          {Array.from({ length: columns }).map((_, colIndex) => (
            <Skeleton key={`cell-${rowIndex}-${colIndex}`} variant="text" className="flex-1" />
          ))}
        </motion.div>
      ))}
    </div>
  );
}

/**
 * 表单骨架屏
 */
export function FormSkeleton({ fields = 4 }: { fields?: number }) {
  return (
    <div className="space-y-6">
      {Array.from({ length: fields }).map((_, i) => (
        <div key={i} className="space-y-2">
          <Skeleton variant="text" className="w-24" />
          <Skeleton variant="text" className="h-11 rounded-xl" />
        </div>
      ))}
      <Skeleton variant="button" className="h-12 w-full" />
    </div>
  );
}

/**
 * 完整页面骨架屏
 */
export function PageSkeleton({
  showHeader = true,
  showKpi = true,
  showContent = true,
  kpiCount = 4,
}: {
  showHeader?: boolean;
  showKpi?: boolean;
  showContent?: boolean;
  kpiCount?: number;
}) {
  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6 p-6">
      {showHeader && <PageHeaderSkeleton />}

      {showKpi && <KpiCardSkeleton count={kpiCount} />}

      {showContent && (
        <div className="space-y-6">
          <GlassCardSkeleton className="min-h-[300px]">
            <div className="space-y-4">
              <div className="flex items-center gap-3">
                <Skeleton variant="avatar" className="h-10 w-10" />
                <div className="space-y-1">
                  <Skeleton variant="text" className="w-32 h-6" />
                  <Skeleton variant="text" className="w-48" />
                </div>
              </div>
              <Skeleton variant="card" className="h-48" />
            </div>
          </GlassCardSkeleton>
        </div>
      )}
    </div>
  );
}

/**
 * 内容区域骨架屏
 */
export function ContentSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="space-y-4">
      {Array.from({ length: rows }).map((_, i) => (
        <motion.div
          key={i}
          initial={{ opacity: 0, x: -20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.3, delay: i * 0.1 }}
          className="p-4 rounded-xl bg-white/5 border border-white/10"
        >
          <div className="flex items-center gap-4">
            <Skeleton variant="avatar" />
            <div className="flex-1 space-y-2">
              <Skeleton variant="text" className="w-1/3" />
              <Skeleton variant="text" className="w-1/2" />
            </div>
          </div>
        </motion.div>
      ))}
    </div>
  );
}

/**
 * 原卡片骨架屏（向后兼容）
 */
export function CardSkeleton({ className }: { className?: string }) {
  return <GlassCardSkeleton className={className} />;
}

/**
 * 列表骨架屏
 */
export function ListSkeleton({ items = 5 }: { items?: number }) {
  return (
    <div className="space-y-3">
      {Array.from({ length: items }).map((_, i) => (
        <div key={i} className="flex items-center gap-4 p-4 rounded-xl bg-white/5 border border-white/10">
          <Skeleton variant="avatar" />
          <div className="flex-1 space-y-2">
            <Skeleton variant="text" className="w-3/5" />
            <Skeleton variant="text" className="w-2/5" />
          </div>
        </div>
      ))}
    </div>
  );
}

/**
 * 图表骨架屏
 */
export function ChartSkeleton({ height = 300 }: { height?: number }) {
  return (
    <div className="space-y-4">
      <Skeleton variant="text" className="h-6 w-2/5" />
      <div
        className="rounded-2xl bg-white/5 border border-white/10 animate-pulse"
        style={{ height: `${height}px` }}
      />
      <div className="flex justify-center gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="flex items-center gap-2">
            <Skeleton variant="circle" className="h-3 w-3" />
            <Skeleton variant="text" className="w-15" />
          </div>
        ))}
      </div>
    </div>
  );
}

/**
 * 交易页面骨架屏
 */
export function TradingSkeleton() {
  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      {/* 左侧：图表 */}
      <div className="lg:col-span-2 space-y-4">
        <ChartSkeleton height={400} />
        <TableSkeleton rows={10} columns={5} />
      </div>

      {/* 右侧：交易表单和订单簿 */}
      <div className="space-y-4">
        <GlassCardSkeleton>
          <Skeleton variant="text" className="h-6 w-1/2 mb-4" />
          <FormSkeleton fields={3} />
        </GlassCardSkeleton>

        <GlassCardSkeleton>
          <Skeleton variant="text" className="h-6 w-1/2 mb-4" />
          <TableSkeleton rows={8} columns={2} />
        </GlassCardSkeleton>
      </div>
    </div>
  );
}

export default {
  Skeleton,
  KpiCardSkeleton,
  PageHeaderSkeleton,
  CardListSkeleton,
  CardSkeleton,
  GlassCardSkeleton,
  TableSkeleton,
  FormSkeleton,
  PageSkeleton,
  ContentSkeleton,
  ListSkeleton,
  ChartSkeleton,
  TradingSkeleton,
};
