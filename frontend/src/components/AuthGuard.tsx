import React, { useEffect, useState } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';
import { useAuthStore } from '../stores/authStore';

interface AuthGuardProps {
  children: React.ReactNode;
  requireAdmin?: boolean;
  loginPath?: string;
}

export function AuthGuard({ children, requireAdmin = false }: AuthGuardProps) {
  const { isAuthenticated, user, isLoading } = useAuth();
  const location = useLocation();
  const [, setForceUpdate] = useState(0);

  // 详细调试信息
  console.log('🔍 AuthGuard render:', { 
    isAuthenticated, 
    user: user ? { id: user.id, email: user.email, role: user.role, is_superuser: user.is_superuser } : null, 
    isLoading, 
    requireAdmin, 
    pathname: location.pathname,
    timestamp: new Date().toISOString()
  });
  
  // 检查localStorage中的认证数据
  const authData = localStorage.getItem('r2r_auth');
  const authStorage = localStorage.getItem('auth-storage');
  console.log('🔍 localStorage data:', {
    r2r_auth: authData ? JSON.parse(authData) : null,
    auth_storage: authStorage ? JSON.parse(authStorage) : null
  });
  
  // 如果localStorage中有认证数据但useAuth状态未更新，强制更新
  const localAuthData = authData ? JSON.parse(authData) : null;
  const hasLocalAuth = localAuthData && localAuthData.isAuthenticated;
  const isLocalAdmin = localAuthData && localAuthData.isAdmin;
  
  console.log('🔍 本地认证检查:', {
    hasLocalAuth,
    isLocalAdmin,
    localAuthData: localAuthData ? {
      isAuthenticated: localAuthData.isAuthenticated,
      isAdmin: localAuthData.isAdmin,
      userInfo: localAuthData.userInfo
    } : null
  });

  // ✅ 监听localStorage变化和认证状态，强制重新渲染
  useEffect(() => {
    let debounceTimer: any = null;
    const handleStorageChange = (e?: StorageEvent) => {
      // 仅响应 r2r_auth 变更，且新旧值不同，防止递归
      if (e) {
        if (e.key !== 'r2r_auth') return;
        if (e.oldValue === e.newValue) return;
      }
      if (debounceTimer) clearTimeout(debounceTimer);
      debounceTimer = setTimeout(() => {
        console.log('Storage/authChange detected, re-check auth');
        const { checkAuth } = useAuthStore.getState();
        checkAuth();
        setForceUpdate(prev => prev + 1);
      }, 200);
    };

    window.addEventListener('storage', handleStorageChange as any);
    window.addEventListener('authChange', handleStorageChange as any);

    return () => {
      window.removeEventListener('storage', handleStorageChange as any);
      window.removeEventListener('authChange', handleStorageChange as any);
      if (debounceTimer) clearTimeout(debounceTimer);
    };
  }, [isAuthenticated]);


  useEffect(() => {
    // 检查认证状态
    if (!isLoading && !isAuthenticated) {
      console.log('User not authenticated, redirecting to login');
    }
  }, [isAuthenticated, isLoading]);

  // 显示加载状态（但若本地已有有效令牌，则短路放行渲染children，避免钱包登录后卡守卫）
  if (isLoading) {
    try {
      const raw = localStorage.getItem('r2r_auth');
      if (raw) {
        const parsed = JSON.parse(raw);
        const hasValidToken = parsed?.accessToken && (
          !parsed?.expiresAt || new Date(parsed.expiresAt) > new Date()
        );
        if (hasValidToken) {
          console.log('🔍 AuthGuard: 检测到本地有效令牌（加载中短路放行）');
          return <>{children}</>;
        }
      }
    } catch {}
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  // ✅ 如果全局认证状态为false，检查localStorage中的认证数据
  if (!isAuthenticated) {
    // ✅ 修复：检查localStorage中的认证数据（不仅限于管理员）
    if (hasLocalAuth && localAuthData.accessToken) {
      // 检查token是否有效（是否有过期时间且未过期，或者没有过期时间）
      const hasValidToken = !localAuthData.expiresAt || 
                            new Date(localAuthData.expiresAt) > new Date();
      
      if (hasValidToken) {
        console.log('🔍 检测到localStorage中的认证数据，尝试恢复认证状态', {
          hasAccessToken: !!localAuthData.accessToken,
          userId: localAuthData.userId,
          userInfo: localAuthData.userInfo,
          expiresAt: localAuthData.expiresAt
        });
        
        // ✅ 如果是管理员页面但用户不是管理员，不允许访问
        if (requireAdmin && !isLocalAdmin) {
          console.log('🔍 需要管理员权限但用户不是管理员，重定向到控制台');
          return <Navigate to="/console/dashboard" replace />;
        }
        
        // ✅ 强制触发认证状态检查（多次检查确保状态更新）
        const { checkAuth } = useAuthStore.getState();
        checkAuth(); // 立即检查（异步）
        
        // ✅ 使用 Promise 等待 checkAuth 完成，然后再次检查状态
        Promise.resolve(checkAuth()).then(() => {
          // 延迟一小段时间让状态更新完成
          setTimeout(() => {
            const currentState = useAuthStore.getState();
            if (currentState.isAuthenticated) {
              console.log('🔍 认证状态已恢复，强制重新渲染');
              setForceUpdate(prev => prev + 1);
            }
          }, 100);
        });
        
        // ✅ 额外设置定时检查，确保状态更新
        setTimeout(() => checkAuth(), 50);
        setTimeout(() => checkAuth(), 150);
        setTimeout(() => {
          const currentState = useAuthStore.getState();
          if (currentState.isAuthenticated) {
            console.log('🔍 认证状态已恢复（定时检查），强制重新渲染');
            setForceUpdate(prev => prev + 1);
          }
        }, 200);
        
        // ✅ 直接放行渲染 children，后台继续恢复状态，避免钱包登录后无限转圈
        console.log('🔍 本地令牌有效，直接放行渲染children（后台继续恢复认证状态）');
        return <>{children}</>;
      } else {
        console.log('🔍 localStorage中的token已过期，清理并重定向', {
          expiresAt: localAuthData.expiresAt,
          now: new Date().toISOString(),
          isExpired: localAuthData.expiresAt ? new Date(localAuthData.expiresAt) <= new Date() : false
        });
        localStorage.removeItem('r2r_auth');
      }
    }
    
    // ✅ 如果localStorage中有有效的管理员认证数据，允许访问（保持原有逻辑）
    if (requireAdmin && hasLocalAuth && isLocalAdmin) {
      console.log('🔍 检测到localStorage中的管理员认证数据，允许访问');
      if (localAuthData.userInfo) {
        console.log('🔍 管理员认证数据有效，渲染children');
        return <>{children}</>;
      }
    }
    
    const loginPath = requireAdmin ? '/auth/admin' : '/auth/login';
    console.log(`🔍 用户未认证，重定向到: ${loginPath}`, {
      isAuthenticated,
      hasLocalAuth,
      hasAccessToken: hasLocalAuth && !!localAuthData?.accessToken,
      requireAdmin,
      isLocalAdmin
    });
    return <Navigate to={loginPath} replace />;
  }

  // 需要管理员权限但用户不是管理员
  if (requireAdmin && !user?.is_superuser) {
    console.log('🔍 管理员权限检查失败:', {
      requireAdmin,
      user: user ? {
        id: user.id,
        email: user.email,
        role: user.role,
        is_superuser: user.is_superuser
      } : null,
      localAuthData: localAuthData ? {
        isAuthenticated: localAuthData.isAuthenticated,
        isAdmin: localAuthData.isAdmin,
        userInfo: localAuthData.userInfo
      } : null
    });
    console.log('User is not admin, redirecting to console dashboard');
    return <Navigate to="/console/dashboard" replace />;
  }

  // 管理员用户访问普通用户页面时，不自动重定向到管理员页面
  // 让用户自己选择访问哪个页面

  console.log('AuthGuard: 渲染children组件');
  return <>{children}</>;
}
