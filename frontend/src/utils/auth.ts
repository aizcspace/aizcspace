/**
 * 统一认证工具模块
 * 解决认证状态存储格式不一致、跳转逻辑分散、权限检查重复等问题
 */

import { API_CONFIG } from '../services/api-simple';

// ========== 类型定义 ==========

export interface AuthData {
  baseUrl: string;
  accessToken: string;
  refreshToken: string | null;
  userId: string;
  userInfo: UserInfo | null;
  isAuthenticated: boolean;
  expiresAt: string;
  // 可选字段
  chainId?: number;
  walletProvider?: string;
  remember?: boolean;
}

export interface UserInfo {
  id?: string;
  email?: string;
  name?: string;
  firstName?: string;
  lastName?: string;
  username?: string;
  avatar?: string;
  address?: string;
  wallet_address?: string;
  walletAddress?: string;
  walletProvider?: string;
  wallet_provider?: string;
  is_superuser?: boolean;
  role?: string;
  roles?: string[];
}

// ========== 常量 ==========

export const AUTH_STORAGE_KEY = 'r2r_auth';
export const LOGOUT_FLAG_KEY = 'r2r_logout';
export const COOKIE_TOKEN_NAME = 'aihub_token';

// ========== 统一认证数据存储 ==========

/**
 * 创建统一的认证数据对象
 */
export function createAuthData(params: {
  accessToken: string;
  refreshToken?: string | null;
  userId: string;
  userInfo?: UserInfo | null;
  expiresIn?: number;
  chainId?: number;
  walletProvider?: string;
  remember?: boolean;
}): AuthData {
  const expiresIn = params.expiresIn || 3600;
  const expiresAt = new Date(Date.now() + expiresIn * 1000);

  return {
    baseUrl: API_CONFIG.BASE_URL,
    accessToken: params.accessToken,
    refreshToken: params.refreshToken || null,
    userId: params.userId,
    userInfo: params.userInfo || null,
    isAuthenticated: true,
    expiresAt: expiresAt.toISOString(),
    // 可选字段 - 只在有值时才包含
    ...(params.chainId !== undefined && { chainId: params.chainId }),
    ...(params.walletProvider && { walletProvider: params.walletProvider }),
    ...(params.remember !== undefined && { remember: params.remember }),
  };
}

/**
 * 保存认证数据到 localStorage
 */
export function saveAuthData(authData: AuthData): void {
  try {
    localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(authData));
    // 同步写入 gaas_access_token，确保 api/client.ts 的 getToken() 能读取
    localStorage.setItem('gaas_access_token', authData.accessToken);
    // 清除登出标记
    localStorage.removeItem(LOGOUT_FLAG_KEY);
    console.log('✅ 认证数据已保存');
  } catch (error) {
    console.error('❌ 保存认证数据失败:', error);
    throw error;
  }
}

/**
 * 从 localStorage 加载认证数据
 */
export function loadAuthData(): AuthData | null {
  try {
    const authData = localStorage.getItem(AUTH_STORAGE_KEY);
    if (!authData) return null;
    return JSON.parse(authData) as AuthData;
  } catch (error) {
    console.error('❌ 加载认证数据失败:', error);
    return null;
  }
}

/**
 * 清除所有认证数据（localStorage + Cookie）
 */
export function clearAuthData(): void {
  try {
    // 清除 localStorage
    localStorage.removeItem(AUTH_STORAGE_KEY);
    localStorage.setItem(LOGOUT_FLAG_KEY, 'true');

    // 清除 Cookie
    const cookiesToClear = ['token', 'access_token', 'refresh_token', COOKIE_TOKEN_NAME, 'r2r_auth'];
    const host = typeof window !== 'undefined' ? window.location.hostname : '';
    const parts = host.split('.');
    const domain = parts.length >= 2 ? `.${parts.slice(-2).join('.')}` : undefined;

    cookiesToClear.forEach(cookieName => {
      if (typeof document !== 'undefined') {
        document.cookie = `${cookieName}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;`;
        if (domain) {
          document.cookie = `${cookieName}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/; domain=${domain};`;
        }
      }
    });

    console.log('🧹 认证数据已清除');
  } catch (error) {
    console.warn('⚠️ 清除认证数据失败:', error);
  }
}

// ========== Token 验证 ==========

/**
 * 检查 Token 是否过期
 */
export function isTokenExpired(authData: AuthData): boolean {
  if (!authData.expiresAt) return false; // 没有过期时间，认为有效（兼容旧数据）
  return new Date(authData.expiresAt) <= new Date();
}

/**
 * 检查认证数据是否有效
 */
export function isAuthDataValid(authData: AuthData | null): boolean {
  if (!authData) return false;
  if (!authData.accessToken) return false;
  if (!authData.isAuthenticated) return false;
  return !isTokenExpired(authData);
}

// ========== 权限检查 ==========

/**
 * 统一的用户权限检查函数
 * 检查用户是否为管理员
 */
export function isAdmin(user: UserInfo | null | undefined): boolean {
  if (!user) return false;
  return !!(
    user.is_superuser ||
    user.role === 'admin' ||
    user.roles?.includes('admin') ||
    user.roles?.includes('superuser')
  );
}

/**
 * 从认证数据中获取用户角色
 */
export function getUserRole(authData: AuthData | null): 'admin' | 'user' {
  if (!authData?.userInfo) return 'user';
  return isAdmin(authData.userInfo) ? 'admin' : 'user';
}

// ========== Cookie 操作 ==========

/**
 * 设置认证 Cookie（用于同域共享）
 */
export function setAuthCookie(token: string): void {
  try {
    if (!token || typeof document === 'undefined') return;

    const host = window.location.hostname;
    const parts = host.split('.');
    const domain = parts.length >= 2 ? `.${parts.slice(-2).join('.')}` : undefined;

    const cookieParts = [
      `${COOKIE_TOKEN_NAME}=${encodeURIComponent(token)}`,
      'Path=/',
      'SameSite=None',
      'Secure'
    ];
    if (domain) cookieParts.push(`Domain=${domain}`);

    document.cookie = cookieParts.join('; ');
    console.log('✅ Token 已保存到 Cookie');
  } catch (error) {
    console.warn('⚠️ 设置 Cookie 失败:', error);
  }
}

/**
 * 检查 Cookie 中是否有认证信息但 localStorage 中没有
 * 这种情况可能发生在 localStorage 被清除但 Cookie 还在
 */
export function hasOrphanedCookie(): boolean {
  try {
    if (typeof document === 'undefined') return false;
    const cookieMatch = document.cookie.match(new RegExp(`(?:^|; )${COOKIE_TOKEN_NAME}=([^;]+)`));
    if (!cookieMatch) return false;

    const authData = localStorage.getItem(AUTH_STORAGE_KEY);
    return !authData; // Cookie 有但 localStorage 没有
  } catch (error) {
    console.warn('⚠️ 检查 Cookie 失败:', error);
    return false;
  }
}

/**
 * 清除孤立的 Cookie（localStorage 中没有对应认证数据）
 */
export function clearOrphanedCookies(): void {
  if (!hasOrphanedCookie()) return;

  console.warn('⚠️ 检测到孤立的 Cookie，清除以避免使用过期 token');
  const cookiesToClear = ['token', 'access_token', 'refresh_token', COOKIE_TOKEN_NAME, 'r2r_auth'];
  const host = window.location.hostname;
  const parts = host.split('.');
  const domain = parts.length >= 2 ? `.${parts.slice(-2).join('.')}` : undefined;

  cookiesToClear.forEach(cookieName => {
    document.cookie = `${cookieName}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;`;
    if (domain) {
      document.cookie = `${cookieName}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/; domain=${domain};`;
    }
  });
}

// ========== 事件触发 ==========

/**
 * 触发认证状态变化事件
 */
export function emitAuthChange(): void {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('authChange'));
    console.log('📢 已触发认证状态变化事件');
  }
}

/**
 * 触发 Storage 事件（用于跨标签页同步）
 */
export function emitStorageChange(key: string, newValue: string | null): void {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new StorageEvent('storage', {
      key,
      newValue,
      oldValue: null,
      storageArea: localStorage
    }));
  }
}

// ========== 统一跳转逻辑 ==========

export interface RedirectOptions {
  replace?: boolean;
  delay?: number;
}

/**
 * 登录后的统一跳转函数
 */
export function redirectAfterLogin(user: UserInfo | null, options: RedirectOptions = {}): void {
  const { replace = false, delay = 1000 } = options;
  const isAdminUser = isAdmin(user);
  const targetUrl = isAdminUser ? '/admin' : '/console/dashboard';

  console.log(`🔄 准备跳转到: ${targetUrl} (${isAdminUser ? '管理员' : '普通用户'})`);

  const doRedirect = () => {
    if (replace) {
      window.location.replace(targetUrl);
    } else {
      window.location.href = targetUrl;
    }
  };

  if (delay > 0) {
    setTimeout(doRedirect, delay);
  } else {
    doRedirect();
  }
}

/**
 * 跳转到登录页
 */
export function redirectToLogin(options: RedirectOptions = {}): void {
  const { replace = false, delay = 0 } = options;
  const currentPath = window.location.pathname;

  // 如果已经在登录页，不重复跳转
  if (currentPath.includes('/auth/login') || currentPath.includes('/auth/admin')) {
    return;
  }

  const targetUrl = `/auth/login?returnTo=${encodeURIComponent(currentPath)}`;

  const doRedirect = () => {
    if (replace) {
      window.location.replace(targetUrl);
    } else {
      window.location.href = targetUrl;
    }
  };

  if (delay > 0) {
    setTimeout(doRedirect, delay);
  } else {
    doRedirect();
  }
}

// ========== 用户数据转换 ==========

/**
 * 从认证数据创建用户对象（用于 authStore）
 */
export function createUserFromAuthData(authData: AuthData): {
  id: string;
  email: string;
  name: string;
  firstName?: string;
  lastName?: string;
  avatar?: string;
  role: 'admin' | 'user';
  is_superuser: boolean;
  isAuthenticated: boolean;
  address?: string;
  walletAddress?: string;
  walletProvider?: 'metamask' | 'walletconnect' | 'coinbase' | 'vertex';
} {
  const userInfo = authData.userInfo || {};
  const admin = isAdmin(userInfo);

  return {
    id: authData.userId || userInfo.id || 'unknown',
    email: userInfo.email || '',
    name: userInfo.name || userInfo.firstName || userInfo.username || 'User',
    firstName: userInfo.firstName,
    lastName: userInfo.lastName,
    avatar: userInfo.avatar,
    role: admin ? 'admin' : 'user',
    is_superuser: admin,
    isAuthenticated: true,
    address: userInfo.address || userInfo.wallet_address || userInfo.walletAddress,
    walletAddress: userInfo.address || userInfo.wallet_address || userInfo.walletAddress,
    walletProvider: (authData.walletProvider || userInfo.walletProvider || userInfo.wallet_provider) as any,
  };
}
