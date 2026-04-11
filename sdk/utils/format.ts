/**
 * GAAS Platform - SDK 工具函数
 * 格式化和验证工具
 */

import { Address, BigNumberish } from '../types';

/**
 * 验证 Aptos 地址格式
 */
export function isValidAddress(address: string): boolean {
  // Aptos 地址格式: 0x + 64位十六进制
  const addressRegex = /^0x[a-fA-F0-9]{1,64}$/;
  return addressRegex.test(address);
}

/**
 * 格式化地址 (缩短显示)
 */
export function formatAddress(address: Address, prefixLength: number = 6, suffixLength: number = 4): string {
  if (!isValidAddress(address)) {
    return address;
  }

  if (address.length <= prefixLength + suffixLength + 2) {
    return address;
  }

  return `${address.slice(0, prefixLength + 2)}...${address.slice(-suffixLength)}`;
}

/**
 * 格式化代币数量
 */
export function formatTokenAmount(
  amount: BigNumberish,
  decimals: number = 8,
  displayDecimals: number = 4
): string {
  const amountBigInt = BigInt(amount);
  const divisor = BigInt(10 ** decimals);
  const integerPart = amountBigInt / divisor;
  const fractionalPart = amountBigInt % divisor;

  if (fractionalPart === BigInt(0)) {
    return integerPart.toString();
  }

  const fractionalStr = fractionalPart.toString().padStart(decimals, '0');
  const trimmedFractional = fractionalStr.slice(0, displayDecimals).replace(/0+$/, '');

  if (trimmedFractional === '') {
    return integerPart.toString();
  }

  return `${integerPart}.${trimmedFractional}`;
}

/**
 * 解析代币数量
 */
export function parseTokenAmount(amount: string, decimals: number = 8): bigint {
  const [integerPart, fractionalPart = ''] = amount.split('.');
  const paddedFractional = fractionalPart.padEnd(decimals, '0').slice(0, decimals);
  const fullAmount = integerPart + paddedFractional;
  return BigInt(fullAmount);
}

/**
 * 格式化百分比
 */
export function formatPercentage(value: number, decimals: number = 2): string {
  return `${value.toFixed(decimals)}%`;
}

/**
 * 格式化价格
 */
export function formatPrice(price: BigNumberish, decimals: number = 8): string {
  return formatTokenAmount(price, decimals, 6);
}

/**
 * 格式化时间戳
 */
export function formatTimestamp(timestamp: number, format: 'date' | 'datetime' | 'relative' = 'datetime'): string {
  const date = new Date(timestamp * 1000);

  switch (format) {
    case 'date':
      return date.toLocaleDateString('zh-CN');
    case 'datetime':
      return date.toLocaleString('zh-CN');
    case 'relative':
      return formatRelativeTime(timestamp);
    default:
      return date.toISOString();
  }
}

/**
 * 格式化相对时间
 */
export function formatRelativeTime(timestamp: number): string {
  const now = Math.floor(Date.now() / 1000);
  const diff = now - timestamp;

  if (diff < 60) {
    return '刚刚';
  } else if (diff < 3600) {
    const minutes = Math.floor(diff / 60);
    return `${minutes}分钟前`;
  } else if (diff < 86400) {
    const hours = Math.floor(diff / 3600);
    return `${hours}小时前`;
  } else if (diff < 2592000) {
    const days = Math.floor(diff / 86400);
    return `${days}天前`;
  } else if (diff < 31536000) {
    const months = Math.floor(diff / 2592000);
    return `${months}个月前`;
  } else {
    const years = Math.floor(diff / 31536000);
    return `${years}年前`;
  }
}

/**
 * 格式化持续时间
 */
export function formatDuration(seconds: number): string {
  if (seconds === 0) {
    return '0秒';
  }

  const days = Math.floor(seconds / (24 * 60 * 60));
  const hours = Math.floor((seconds % (24 * 60 * 60)) / (60 * 60));
  const minutes = Math.floor((seconds % (60 * 60)) / 60);
  const secs = seconds % 60;

  const parts: string[] = [];
  if (days > 0) parts.push(`${days}天`);
  if (hours > 0) parts.push(`${hours}小时`);
  if (minutes > 0) parts.push(`${minutes}分钟`);
  if (secs > 0) parts.push(`${secs}秒`);

  return parts.join(' ');
}

/**
 * 格式化大数字 (K, M, B)
 */
export function formatLargeNumber(value: BigNumberish, decimals: number = 2): string {
  const num = Number(value);

  if (num >= 1e9) {
    return `${(num / 1e9).toFixed(decimals)}B`;
  } else if (num >= 1e6) {
    return `${(num / 1e6).toFixed(decimals)}M`;
  } else if (num >= 1e3) {
    return `${(num / 1e3).toFixed(decimals)}K`;
  } else {
    return num.toFixed(decimals);
  }
}

/**
 * 计算百分比变化
 */
export function calculatePercentageChange(oldValue: number, newValue: number): number {
  if (oldValue === 0) {
    return 0;
  }
  return ((newValue - oldValue) / oldValue) * 100;
}

/**
 * 验证金额
 */
export function isValidAmount(amount: string): boolean {
  const amountRegex = /^\d+(\.\d+)?$/;
  return amountRegex.test(amount) && parseFloat(amount) > 0;
}

/**
 * 比较两个地址是否相同
 */
export function isSameAddress(address1: Address, address2: Address): boolean {
  return address1.toLowerCase() === address2.toLowerCase();
}

/**
 * 生成交易浏览器链接
 */
export function getExplorerTxUrl(txHash: string, network: 'mainnet' | 'testnet' | 'devnet' = 'testnet'): string {
  const baseUrl = network === 'mainnet'
    ? 'https://explorer.aptoslabs.com'
    : `https://explorer.aptoslabs.com/?network=${network}`;
  return `${baseUrl}/txn/${txHash}`;
}

/**
 * 生成地址浏览器链接
 */
export function getExplorerAddressUrl(address: Address, network: 'mainnet' | 'testnet' | 'devnet' = 'testnet'): string {
  const baseUrl = network === 'mainnet'
    ? 'https://explorer.aptoslabs.com'
    : `https://explorer.aptoslabs.com/?network=${network}`;
  return `${baseUrl}/account/${address}`;
}

/**
 * 延迟函数
 */
export function delay(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms));
}

/**
 * 重试函数
 */
export async function retry<T>(
  fn: () => Promise<T>,
  maxRetries: number = 3,
  delayMs: number = 1000
): Promise<T> {
  let lastError: Error;

  for (let i = 0; i < maxRetries; i++) {
    try {
      return await fn();
    } catch (error) {
      lastError = error as Error;
      if (i < maxRetries - 1) {
        await delay(delayMs * (i + 1));
      }
    }
  }

  throw lastError!;
}

/**
 * 截断字符串
 */
export function truncate(str: string, maxLength: number, suffix: string = '...'): string {
  if (str.length <= maxLength) {
    return str;
  }
  return str.slice(0, maxLength - suffix.length) + suffix;
}

/**
 * 深度克隆对象
 */
export function deepClone<T>(obj: T): T {
  return JSON.parse(JSON.stringify(obj));
}

/**
 * 防抖函数
 */
export function debounce<T extends (...args: any[]) => any>(
  func: T,
  wait: number
): (...args: Parameters<T>) => void {
  let timeout: NodeJS.Timeout | null = null;

  return function executedFunction(...args: Parameters<T>) {
    const later = () => {
      timeout = null;
      func(...args);
    };

    if (timeout) {
      clearTimeout(timeout);
    }
    timeout = setTimeout(later, wait);
  };
}

/**
 * 节流函数
 */
export function throttle<T extends (...args: any[]) => any>(
  func: T,
  limit: number
): (...args: Parameters<T>) => void {
  let inThrottle: boolean;

  return function executedFunction(...args: Parameters<T>) {
    if (!inThrottle) {
      func(...args);
      inThrottle = true;
      setTimeout(() => (inThrottle = false), limit);
    }
  };
}
