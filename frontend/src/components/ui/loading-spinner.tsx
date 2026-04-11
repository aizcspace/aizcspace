/**
 * LoadingSpinner.tsx - 统一加载动画组件
 * 第四轮迭代：提供统一的加载体验
 */

import React from 'react';
import { motion } from 'framer-motion';

interface LoadingSpinnerProps {
  size?: 'sm' | 'md' | 'lg' | 'xl';
  variant?: 'default' | 'gradient' | 'simple';
  text?: string;
  fullScreen?: boolean;
  className?: string;
}

const sizeMap = {
  sm: 'w-6 h-6',
  md: 'w-10 h-10',
  lg: 'w-16 h-16',
  xl: 'w-24 h-24',
};

export const LoadingSpinner: React.FC<LoadingSpinnerProps> = ({
  size = 'md',
  variant = 'gradient',
  text,
  fullScreen = false,
  className = '',
}) => {
  const spinner = (
    <motion.div
      initial={{ opacity: 0, scale: 0.8 }}
      animate={{ opacity: 1, scale: 1 }}
      transition={{ duration: 0.3 }}
      className={`flex flex-col items-center justify-center gap-4 ${className}`}
    >
      {variant === 'gradient' && (
        <div className={`relative ${sizeMap[size]}`}>
          {/* Outer ring */}
          <div className="absolute inset-0 rounded-full border-4 border-white/10" />
          {/* Spinning gradient */}
          <div
            className={`absolute inset-0 rounded-full border-4 border-t-blue-500 border-r-purple-500 border-b-pink-500 border-l-transparent animate-spin`}
            style={{ animationDuration: '1s' }}
          />
          {/* Inner glow */}
          <div className="absolute inset-2 rounded-full bg-gradient-to-br from-blue-500/20 via-purple-500/20 to-pink-500/20 animate-pulse" />
        </div>
      )}

      {variant === 'default' && (
        <div className={`relative ${sizeMap[size]}`}>
          <div
            className="absolute inset-0 rounded-full border-4 border-blue-500 border-t-transparent animate-spin"
            style={{ animationDuration: '0.8s' }}
          />
        </div>
      )}

      {variant === 'simple' && (
        <div
          className={`${sizeMap[size]} rounded-full border-2 border-white/20 border-t-white animate-spin`}
          style={{ animationDuration: '0.8s' }}
        />
      )}

      {text && (
        <motion.p
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
          className="text-gray-400 text-sm"
        >
          {text}
        </motion.p>
      )}
    </motion.div>
  );

  if (fullScreen) {
    return (
      <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50">
        {spinner}
      </div>
    );
  }

  return spinner;
};

// 页面加载状态
export const PageLoading: React.FC<{ text?: string }> = ({ text = '加载中...' }) => (
  <div className="min-h-[calc(100vh-2rem)] flex items-center justify-center">
    <LoadingSpinner size="lg" variant="gradient" text={text} />
  </div>
);

// 区域加载状态
export const SectionLoading: React.FC<{ text?: string; className?: string }> = ({
  text,
  className = '',
}) => (
  <div className={`flex items-center justify-center py-12 ${className}`}>
    <LoadingSpinner size="md" variant="gradient" text={text} />
  </div>
);

// 内联加载状态
export const InlineLoading: React.FC<{ size?: 'sm' | 'md' }> = ({ size = 'sm' }) => (
  <LoadingSpinner size={size} variant="simple" />
);

// 按钮加载状态
export const ButtonLoading: React.FC<{ text?: string }> = ({ text }) => (
  <span className="flex items-center gap-2">
    <LoadingSpinner size="sm" variant="simple" />
    {text}
  </span>
);

export default {
  LoadingSpinner,
  PageLoading,
  SectionLoading,
  InlineLoading,
  ButtonLoading,
};
