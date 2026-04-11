/// <reference types="vite/client" />

declare module "framer-motion" {
  import type { CSSProperties, ReactNode, MouseEventHandler } from "react";

  interface MotionProps {
    [key: string]: any;
    initial?: any;
    animate?: any;
    exit?: any;
    variants?: any;
    transition?: any;
    className?: string;
    style?: CSSProperties;
    children?: ReactNode;
    whileHover?: any;
    whileTap?: any;
    whileInView?: any;
    onClick?: MouseEventHandler;
    layoutId?: string;
    key?: string | number;
    type?: string;
    disabled?: boolean;
    ref?: any;
  }

  export const motion: {
    div: React.FC<MotionProps>;
    nav: React.FC<MotionProps>;
    button: React.FC<MotionProps>;
    span: React.FC<MotionProps>;
    img: React.FC<MotionProps>;
    a: React.FC<MotionProps>;
    [key: string]: React.FC<MotionProps>;
  };

  export const AnimatePresence: React.FC<{
    children: ReactNode;
    mode?: "sync" | "popLayout" | "wait";
  }>;

  export function useScroll(): { scrollY: any };
  export function useMotionValueEvent(value: any, event: string, callback: (latest: any) => void): void;

  export type Transition = any;
  export type Variants = any;
  export type TargetAndTransition = any;
}

// 让 import.meta.env 可用
declare global {
  interface ImportMeta {
    env: Record<string, string | boolean | undefined>;
  }
}

// 让 window.ethereum 可用
declare global {
  interface Window {
    ethereum?: any;
    phantom?: any;
    solana?: any;
  }
}

export {};
