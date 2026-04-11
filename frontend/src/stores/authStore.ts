import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import {
  AuthData,
  UserInfo,
  loadAuthData,
  saveAuthData,
  clearAuthData,
  isAuthDataValid,
  isAdmin,
  createUserFromAuthData,
  clearOrphanedCookies,
  emitAuthChange,
  AUTH_STORAGE_KEY,
  LOGOUT_FLAG_KEY,
} from '../utils/auth';

export interface User {
  id: string;
  email: string;
  name?: string;
  firstName?: string;
  lastName?: string;
  avatar?: string;
  role?: 'user' | 'admin';
  is_superuser?: boolean;
  roles?: string[];
  isAuthenticated: boolean;
  address?: string;
  walletAddress?: string;
  walletProvider?: 'metamask' | 'walletconnect' | 'coinbase' | 'vertex';
}

export interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (user: Partial<User>) => Promise<void>;
  logout: () => void;
  updateUser: (user: Partial<User>) => void;
  checkAuth: () => Promise<void>;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      isAuthenticated: false,
      isLoading: false,

      login: async (userData) => {
        set({ isLoading: true });
        try {
          const isAdminUser = userData.is_superuser || userData.role === 'admin';

          const user: User = {
            id: userData.id || Date.now().toString(),
            email: userData.email || '',
            name: userData.name || userData.firstName || 'User',
            firstName: userData.firstName,
            lastName: userData.lastName,
            avatar: userData.avatar,
            role: isAdminUser ? 'admin' : 'user',
            is_superuser: isAdminUser,
            isAuthenticated: true,
            address: userData.address,
            walletAddress: userData.walletAddress || userData.address,
            walletProvider: userData.walletProvider,
          };

          console.log('AuthStore login - 设置用户信息:', {
            id: user.id,
            email: user.email,
            role: user.role,
            is_superuser: user.is_superuser,
            isAuthenticated: user.isAuthenticated
          });

          set({ user, isAuthenticated: true, isLoading: false });
        } catch (error) {
          console.error('Login error:', error);
          set({ isLoading: false });
          throw error;
        }
      },

      logout: () => {
        set({ user: null, isAuthenticated: false });
        clearAuthData();
      },

      updateUser: (userData) => {
        const currentUser = get().user;
        if (currentUser) {
          set({ user: { ...currentUser, ...userData } });
        }
      },

      checkAuth: async () => {
        try {
          set({ isLoading: true });
          console.log('🔍 AuthStore checkAuth - 开始检查认证状态');

          // 1. 检查登出标记
          const logoutFlag = localStorage.getItem(LOGOUT_FLAG_KEY);
          if (logoutFlag === 'true') {
            console.log('🔍 用户已明确登出，跳过自动登录');
            set({ user: null, isAuthenticated: false, isLoading: false });
            return;
          }

          // 2. 清除孤立的 Cookie（Cookie 有但 localStorage 没有）
          clearOrphanedCookies();

          // 3. 从 localStorage 加载认证数据
          const authData = loadAuthData();
          console.log('🔍 检查 localStorage 中的认证数据:', authData ? '存在' : '不存在');

          if (!authData) {
            console.log('🔍 没有认证数据，用户未认证');
            set({ user: null, isAuthenticated: false, isLoading: false });
            return;
          }

          // 4. 验证认证数据是否有效
          if (!isAuthDataValid(authData)) {
            console.log('🔍 Token 已过期或无效，清理存储');
            localStorage.removeItem(AUTH_STORAGE_KEY);
            set({ user: null, isAuthenticated: false, isLoading: false });
            return;
          }

          // 5. 恢复用户状态
          const user = createUserFromAuthData(authData);

          console.log('🔍 从 localStorage 恢复用户信息:', {
            id: user.id,
            email: user.email,
            name: user.name,
            role: user.role,
            is_superuser: user.is_superuser,
            isAuthenticated: user.isAuthenticated,
            hasAddress: !!user.address,
            hasWalletProvider: !!user.walletProvider,
          });

          set({ user, isAuthenticated: true, isLoading: false });

          // 6. 触发认证状态变化事件
          emitAuthChange();

        } catch (error) {
          console.error('🔍 认证检查错误:', error);
          set({ user: null, isAuthenticated: false, isLoading: false });
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({ user: state.user, isAuthenticated: state.isAuthenticated }),
    }
  )
);
