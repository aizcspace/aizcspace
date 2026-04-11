/**
 * layout-standard.tsx - 页面布局标准组件
 * 第三轮迭代：统一所有页面布局
 */

import React from 'react';
import { motion } from 'framer-motion';

// 统一的页面容器 - 所有页面使用这个作为根容器
export const PageContainer = ({
  children,
  className = ''
}: {
  children: React.ReactNode;
  className?: string;
}) => (
  <div className={`min-h-screen space-y-6 p-6 ${className}`}>
    {children}
  </div>
);

// 统一的页面头部
export const PageHeader = ({
  children,
  className = ''
}: {
  children: React.ReactNode;
  className?: string;
}) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, ease: [0.25, 0.4, 0.25, 1] }}
    className={className}
  >
    {children}
  </motion.div>
);

// 统一的 GlassCard 组件 - 所有页面使用这个
export const GlassCard = ({
  children,
  className = '',
  hover = true
}: {
  children: React.ReactNode;
  className?: string;
  hover?: boolean;
}) => (
  <div
    className={`
      relative overflow-hidden rounded-2xl
      border border-white/10 bg-slate-900/50 backdrop-blur-xl
      ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''}
      ${className}
    `}
  >
    {/* Glow effect */}
    <div
      className="
        absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5
        opacity-0 group-hover:opacity-100 transition-opacity duration-500
      "
    />
    <div className="relative z-10">{children}</div>
  </div>
);

// 统一的 FadeIn 动画组件
export const FadeIn = ({
  children,
  delay = 0
}: {
  children: React.ReactNode;
  delay?: number;
}) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 统一的页面标题
export const PageTitle = ({
  icon: Icon,
  title,
  subtitle,
  children
}: {
  icon?: React.ElementType;
  title: string;
  subtitle?: string;
  children?: React.ReactNode;
}) => (
  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div className="flex items-center gap-3">
      {Icon && (
        <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
          <Icon className="w-6 h-6 text-white" />
        </div>
      )}
      <div>
        <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
          {title}
        </h1>
        {subtitle && (
          <p className="text-sm text-gray-500 mt-1">{subtitle}</p>
        )}
      </div>
    </div>
    {children && (
      <div className="flex gap-3">
        {children}
      </div>
    )}
  </div>
);

// 统一的 KPI 卡片
export const KpiCard = ({
  icon: Icon,
  label,
  value,
  delta,
  accent = 'from-blue-500 to-cyan-500',
  delay = 0
}: {
  icon: React.ElementType;
  label: string;
  value: string;
  delta?: string;
  accent?: string;
  delay?: number;
}) => (
  <FadeIn delay={delay}>
    <GlassCard className="p-6">
      <div className={`absolute top-0 right-0 w-40 h-40 bg-gradient-to-br ${accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-start justify-between">
        <div>
          <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${accent} flex items-center justify-center shadow-lg mb-4`}>
            <Icon className="h-6 w-6 text-white" />
          </div>
          <p className="text-gray-400 text-sm mb-1">{label}</p>
          <div className="flex items-baseline gap-3">
            <span className="text-3xl font-bold text-white">{value}</span>
            {delta && (
              <span className="text-xs text-emerald-400 flex items-center">
                <svg className="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
                </svg>
                {delta}
              </span>
            )}
          </div>
        </div>
      </div>
    </GlassCard>
  </FadeIn>
);

// 统一的网格布局
export const Grid = ({
  children,
  cols = 4,
  className = ''
}: {
  children: React.ReactNode;
  cols?: 1 | 2 | 3 | 4 | 6;
  className?: string;
}) => {
  const colsClass = {
    1: 'grid-cols-1',
    2: 'grid-cols-1 sm:grid-cols-2',
    3: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3',
    4: 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-4',
    6: 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6',
  };

  return (
    <div className={`grid ${colsClass[cols]} gap-5 ${className}`}>
      {children}
    </div>
  );
};

// 统一的分栏布局（主内容区）
export const TwoColumnLayout = ({
  left,
  right,
  leftSpan = 2,
  className = ''
}: {
  left: React.ReactNode;
  right: React.ReactNode;
  leftSpan?: 1 | 2 | 3;
  className?: string;
}) => (
  <div className={`grid grid-cols-1 lg:grid-cols-${leftSpan + 1} gap-6 ${className}`}>
    <div className={`lg:col-span-${leftSpan}`}>{left}</div>
    <div>{right}</div>
  </div>
);

// 统一的 Section 标题
export const SectionTitle = ({
  title,
  subtitle,
  action
}: {
  title: string;
  subtitle?: string;
  action?: React.ReactNode;
}) => (
  <div className="flex items-center justify-between mb-4">
    <div>
      <h3 className="text-lg font-semibold text-white">{title}</h3>
      {subtitle && <p className="text-sm text-gray-500">{subtitle}</p>}
    </div>
    {action && <div>{action}</div>}
  </div>
);

// 统一的状态徽章
export const StatusBadge = ({
  status,
  variant = 'default'
}: {
  status: string;
  variant?: 'default' | 'success' | 'warning' | 'error' | 'info';
}) => {
  const colors = {
    default: 'text-gray-400 bg-gray-500/10 border-gray-500/20',
    success: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20',
    warning: 'text-amber-400 bg-amber-500/10 border-amber-500/20',
    error: 'text-red-400 bg-red-500/10 border-red-500/20',
    info: 'text-blue-400 bg-blue-500/10 border-blue-500/20',
  };

  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${colors[variant]}`}>
      <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
      {status}
    </span>
  );
};

// 导出所有布局组件
export default {
  PageContainer,
  PageHeader,
  GlassCard,
  FadeIn,
  PageTitle,
  KpiCard,
  Grid,
  TwoColumnLayout,
  SectionTitle,
  StatusBadge,
};
