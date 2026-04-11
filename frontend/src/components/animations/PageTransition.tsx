/**
 * PageTransition.tsx - 页面过渡动画组件
 * 第四轮迭代：统一的页面切换体验
 */

import React, { type ReactNode } from 'react';
import { motion, type Variants } from 'framer-motion';

interface PageTransitionProps {
  children: ReactNode;
  variant?: 'fade' | 'slide' | 'scale' | 'none';
  delay?: number;
  duration?: number;
  className?: string;
}

// 预定义的动画变体
const variants: Record<string, Variants> = {
  fade: {
    initial: { opacity: 0 },
    animate: { opacity: 1 },
    exit: { opacity: 0 },
  },
  slide: {
    initial: { opacity: 0, y: 20 },
    animate: { opacity: 1, y: 0 },
    exit: { opacity: 0, y: -20 },
  },
  scale: {
    initial: { opacity: 0, scale: 0.95 },
    animate: { opacity: 1, scale: 1 },
    exit: { opacity: 0, scale: 1.05 },
  },
};

export const PageTransition: React.FC<PageTransitionProps> = ({
  children,
  variant = 'fade',
  delay = 0,
  duration = 0.3,
  className = '',
}) => {
  const selectedVariant = variants[variant];

  return (
    <motion.div
      initial="initial"
      animate="animate"
      exit="exit"
      variants={selectedVariant}
      transition={{
        duration,
        delay,
        ease: [0.25, 0.4, 0.25, 1],
      }}
      className={className}
    >
      {children}
    </motion.div>
  );
};

// 页面容器 - 带过渡动画
export const AnimatedPage: React.FC<{
  children: ReactNode;
  className?: string;
}> = ({ children, className = '' }) => (
  <PageTransition variant="slide" className={className}>
    <div className="min-h-[calc(100vh-2rem)] space-y-6 p-6">
      {children}
    </div>
  </PageTransition>
);

// 交错动画容器
export const StaggerContainer: React.FC<{
  children: ReactNode;
  staggerDelay?: number;
  className?: string;
}> = ({ children, staggerDelay = 0.1, className = '' }) => (
  <motion.div
    initial="initial"
    animate="animate"
    variants={{
      initial: {},
      animate: {
        transition: {
          staggerChildren: staggerDelay,
        },
      },
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 交错动画子项
export const StaggerItem: React.FC<{
  children: ReactNode;
  className?: string;
}> = ({ children, className = '' }) => (
  <motion.div
    variants={{
      initial: { opacity: 0, y: 20 },
      animate: {
        opacity: 1,
        y: 0,
        transition: {
          duration: 0.5,
          ease: [0.25, 0.4, 0.25, 1],
        },
      },
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 淡入动画
export const FadeIn: React.FC<{
  children: ReactNode;
  delay?: number;
  duration?: number;
  className?: string;
  direction?: 'up' | 'down' | 'left' | 'right' | 'none';
}> = ({
  children,
  delay = 0,
  duration = 0.5,
  className = '',
  direction = 'up',
}) => {
  const directionOffset = {
    up: { y: 20 },
    down: { y: -20 },
    left: { x: 20 },
    right: { x: -20 },
    none: {},
  };

  return (
    <motion.div
      initial={{ opacity: 0, ...directionOffset[direction] }}
      animate={{ opacity: 1, x: 0, y: 0 }}
      transition={{
        duration,
        delay,
        ease: [0.25, 0.4, 0.25, 1],
      }}
      className={className}
    >
      {children}
    </motion.div>
  );
};

// 缩放动画
export const ScaleIn: React.FC<{
  children: ReactNode;
  delay?: number;
  duration?: number;
  className?: string;
}> = ({ children, delay = 0, duration = 0.5, className = '' }) => (
  <motion.div
    initial={{ opacity: 0, scale: 0.9 }}
    animate={{ opacity: 1, scale: 1 }}
    transition={{
      duration,
      delay,
      ease: [0.25, 0.4, 0.25, 1],
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 悬停动画
export const HoverScale: React.FC<{
  children: ReactNode;
  scale?: number;
  className?: string;
}> = ({ children, scale = 1.02, className = '' }) => (
  <motion.div
    whileHover={{ scale }}
    transition={{ duration: 0.2 }}
    className={className}
  >
    {children}
  </motion.div>
);

// 列表项进入动画
export const ListItem: React.FC<{
  children: ReactNode;
  index: number;
  className?: string;
}> = ({ children, index, className = '' }) => (
  <motion.div
    initial={{ opacity: 0, x: -20 }}
    animate={{ opacity: 1, x: 0 }}
    transition={{
      duration: 0.3,
      delay: index * 0.05,
      ease: [0.25, 0.4, 0.25, 1],
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 卡片进入动画
export const CardEnter: React.FC<{
  children: ReactNode;
  index?: number;
  className?: string;
}> = ({ children, index = 0, className = '' }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{
      duration: 0.5,
      delay: index * 0.1,
      ease: [0.25, 0.4, 0.25, 1],
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 脉冲动画（用于通知点等）
export const Pulse: React.FC<{
  children: ReactNode;
  className?: string;
}> = ({ children, className = '' }) => (
  <motion.div
    animate={{
      scale: [1, 1.2, 1],
      opacity: [1, 0.8, 1],
    }}
    transition={{
      duration: 2,
      repeat: Infinity,
      ease: 'easeInOut',
    }}
    className={className}
  >
    {children}
  </motion.div>
);

// 闪烁动画（用于骨架屏 shimmer）
export const Shimmer: React.FC<{
  children: ReactNode;
  className?: string;
}> = ({ children, className = '' }) => (
  <motion.div
    className={`relative overflow-hidden ${className}`}
  >
    <motion.div
      className="absolute inset-0 bg-gradient-to-r from-transparent via-white/10 to-transparent"
      animate={{
        x: ['-100%', '100%'],
      }}
      transition={{
        duration: 1.5,
        repeat: Infinity,
        ease: 'linear',
      }}
    />
    {children}
  </motion.div>
);

// 呼吸动画（用于加载状态）
export const Breathe: React.FC<{
  children: ReactNode;
  className?: string;
}> = ({ children, className = '' }) => (
  <motion.div
    animate={{
      opacity: [0.5, 1, 0.5],
      scale: [0.98, 1, 0.98],
    }}
    transition={{
      duration: 2,
      repeat: Infinity,
      ease: 'easeInOut',
    }}
    className={className}
  >
    {children}
  </motion.div>
);

export default {
  PageTransition,
  AnimatedPage,
  StaggerContainer,
  StaggerItem,
  FadeIn,
  ScaleIn,
  HoverScale,
  ListItem,
  CardEnter,
  Pulse,
  Shimmer,
  Breathe,
};
