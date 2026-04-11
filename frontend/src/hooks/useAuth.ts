import { useAuthStore } from '../stores/authStore';
import { useEffect } from 'react';
import { apiClient } from '../services/api-simple';
import {
  createAuthData,
  saveAuthData,
  isAdmin,
  emitAuthChange,
  redirectAfterLogin,
} from '../utils/auth';

export const useAuth = () => {
  const { user, isAuthenticated, isLoading, login, logout, updateUser, checkAuth } = useAuthStore();

  useEffect(() => {
    // 组件挂载时检查认证状态
    // 延迟检查，确保 localStorage 数据已经更新
    const timer = setTimeout(() => {
      checkAuth();
    }, 100);

    return () => clearTimeout(timer);
  }, [checkAuth]);

  const signInWithPassword = async (email: string, password: string) => {
    console.log('🔑 useAuth signInWithPassword - 开始登录:', { email });

    try {
      console.log('🔑 调用 API Client login 方法');
      const resp = await apiClient.login(email, password);
      console.log('🔑 API Client login 返回结果:', resp);

      // 检查 access_token
      if (!resp || !resp.access_token) {
        console.error('🔑 登录响应无效:', resp);
        throw new Error('登录响应无效：缺少访问令牌');
      }

      // 如果用户信息不存在，创建一个基本的用户对象
      if (!resp.user) {
        console.warn('⚠️ 登录响应中没有用户信息，创建默认用户对象');
        resp.user = {
          id: email,
          email: email,
          name: email.split('@')[0],
          is_superuser: false,
          role: 'user',
          roles: []
        };
      }

      // 判断是否是管理员
      const isAdminUser = isAdmin(resp.user);

      // 设置用户的 is_superuser 和 role 字段
      resp.user.is_superuser = isAdminUser;
      resp.user.role = isAdminUser ? 'admin' : 'user';

      // 使用统一的认证数据格式存储
      const authData = createAuthData({
        accessToken: resp.access_token,
        refreshToken: resp.refresh_token,
        userId: resp.user?.id || email,
        userInfo: resp.user,
        expiresIn: resp.expires_in,
      });

      console.log('🔑 存储认证信息到 localStorage:', authData);
      saveAuthData(authData);

      // 更新认证状态
      const userData = {
        id: resp.user?.id || email,
        email,
        name: resp.user?.name,
        role: (isAdminUser ? 'admin' : 'user') as 'admin' | 'user',
        is_superuser: isAdminUser
      };

      console.log('🔑 更新认证状态:', userData);
      await login(userData);

      // 触发认证状态变化事件
      console.log('🔑 触发认证状态变化事件');
      emitAuthChange();

      // 使用统一的跳转逻辑
      redirectAfterLogin(resp.user, { delay: 1000 });

      console.log('🔑 登录完成');
    } catch (error) {
      console.error('🔑 登录失败:', error);
      throw error;
    }
  };

  const signInWithWallet = async (address: string, signFunc: (msg: string) => Promise<string>) => {
    try {
      console.log('🔑 开始钱包登录:', { address });

      // 1. 获取 nonce
      const nonceResp = await fetch('/api/v1/auth/wallet/nonce', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ address }),
      });

      if (!nonceResp.ok) {
        throw new Error('获取 nonce 失败');
      }

      const { nonce, message } = await nonceResp.json();

      // 2. 签名消息
      const signature = await signFunc(message);

      // 3. 发送登录请求
      const loginResp = await fetch('/api/v1/auth/wallet/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          address,
          message,
          signature,
        }),
      });

      if (!loginResp.ok) {
        const error = await loginResp.json();
        throw new Error(error.error || '钱包登录失败');
      }

      const data = await loginResp.json();

      // 4. 使用统一的认证数据格式存储
      const authData = createAuthData({
        accessToken: data.access_token,
        refreshToken: data.refresh_token,
        userId: data.user.id,
        userInfo: data.user,
        expiresIn: data.expires_in,
      });

      saveAuthData(authData);

      // 5. 更新状态
      await login({
        id: data.user.id,
        email: data.user.email,
        name: data.user.username,
        role: isAdmin(data.user) ? 'admin' : 'user',
        is_superuser: isAdmin(data.user),
      });

      emitAuthChange();

      return data;
    } catch (error) {
      console.error('🔑 钱包登录失败:', error);
      throw error;
    }
  };

  const signInWithGoogle = async () => {
    try {
      // 重定向到 Keycloak 的 Google 登录
      const keycloakUrl = `${import.meta.env.VITE_KEYCLOAK_URL}/realms/${import.meta.env.VITE_KEYCLOAK_REALM}/protocol/openid-connect/auth`;
      const params = new URLSearchParams({
        client_id: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
        response_type: 'code',
        redirect_uri: `${window.location.origin}/auth/callback`,
        scope: 'openid email profile',
        kc_idp_hint: 'google',
        state: JSON.stringify({ provider: 'google', returnTo: '/console/dashboard' })
      });

      window.location.href = `${keycloakUrl}?${params.toString()}`;
    } catch (error) {
      console.error('Google login failed:', error);
      throw error;
    }
  };

  const goToRegister = async () => {
    try {
      // 重定向到 Keycloak 的注册页面
      const keycloakUrl = `${import.meta.env.VITE_KEYCLOAK_URL}/realms/${import.meta.env.VITE_KEYCLOAK_REALM}/protocol/openid-connect/auth`;
      const params = new URLSearchParams({
        client_id: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
        response_type: 'code',
        redirect_uri: `${window.location.origin}/auth/callback`,
        scope: 'openid',
        kc_action: 'REGISTER',
        state: JSON.stringify({ returnTo: '/console/dashboard' })
      });

      window.location.href = `${keycloakUrl}?${params.toString()}`;
    } catch (error) {
      console.error('Register redirect failed:', error);
      throw error;
    }
  };

  const signOut = async () => {
    // 清理本地状态
    logout();
  };

  return {
    user,
    isAuthenticated,
    isLoading,
    login,
    logout: signOut,
    updateUser,
    signInWithPassword,
    signInWithWallet,
    signInWithGoogle,
    goToRegister,
  };
};
