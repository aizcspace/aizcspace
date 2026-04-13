import { type ClassValue, clsx } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

// 格式化百分比
export function formatPercent(value: string | number, decimals: number = 2): string {
  const num = typeof value === 'string' ? parseFloat(value) : value;
  if (isNaN(num)) return '0%';
  return `${(num * 100).toFixed(decimals)}%`;
}

// 格式化日期时间
export function formatDateTime(date: string | number | Date): string {
  const d = typeof date === 'string' ? new Date(date) : typeof date === 'number' ? new Date(date) : date;
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}

// 格式化大数字
export function formatNumber(value: string | number, decimals: number = 2): string {
  const num = typeof value === 'string' ? parseFloat(value) : value;
  if (isNaN(num)) return '0';
  
  if (num >= 1e18) {
    return (num / 1e18).toFixed(decimals) + 'E';
  } else if (num >= 1e15) {
    return (num / 1e15).toFixed(decimals) + 'P';
  } else if (num >= 1e12) {
    return (num / 1e12).toFixed(decimals) + 'T';
  } else if (num >= 1e9) {
    return (num / 1e9).toFixed(decimals) + 'B';
  } else if (num >= 1e6) {
    return (num / 1e6).toFixed(decimals) + 'M';
  } else if (num >= 1e3) {
    return (num / 1e3).toFixed(decimals) + 'K';
  }
  
  return num.toFixed(decimals);
}

// 格式化地址（显示前6后4）
export function formatAddress(address: string, start: number = 6, end: number = 4): string {
  if (!address || address.length < start + end) return address;
  return `${address.slice(0, start)}...${address.slice(-end)}`;
}

// 格式化POWER代币数量（考虑8位小数）
export function formatPowerAmount(amount: string | number, decimals: number = 2): string {
  const num = typeof amount === 'string' ? parseFloat(amount) : amount;
  if (isNaN(num)) return '0';
  
  // 如果数量很大，使用科学计数法
  const divisor = Math.pow(10, 8); // POWER代币有8位小数
  const displayAmount = num / divisor;
  
  if (displayAmount >= 1e9) {
    return (displayAmount / 1e9).toFixed(decimals) + 'B';
  } else if (displayAmount >= 1e6) {
    return (displayAmount / 1e6).toFixed(decimals) + 'M';
  } else if (displayAmount >= 1e3) {
    return (displayAmount / 1e3).toFixed(decimals) + 'K';
  }
  
  return displayAmount.toFixed(decimals);
}