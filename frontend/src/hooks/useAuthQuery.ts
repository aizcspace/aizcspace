// Auth Hooks with TanStack Query
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { authApi, apiClient } from '@/services/api';
import type {
  LoginRequest,
  LoginResponse,
  RefreshRequest,
  LogoutRequest,
  UserInfo,
} from '@/types/api';

// Query keys
export const authKeys = {
  all: ['auth'] as const,
  user: () => [...authKeys.all, 'user'] as const,
};

// Login hook
export function useLogin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: LoginRequest) => authApi.login(data),
    onSuccess: (data: LoginResponse) => {
      // Store tokens
      apiClient.setToken(data.access_token);
      if (data.refresh_token) {
        (apiClient as any).setRefreshToken(data.refresh_token);
      }

      // Update user cache
      queryClient.setQueryData(authKeys.user(), data.user);
    },
  });
}

// Refresh token hook
export function useRefreshToken() {
  return useMutation({
    mutationFn: (data: RefreshRequest) => authApi.refresh(data),
    onSuccess: (data) => {
      // Update stored tokens
      apiClient.setToken(data.access_token);
      if (data.refresh_token) {
        (apiClient as any).setRefreshToken(data.refresh_token);
      }
    },
  });
}

// Logout hook
export function useLogout() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: LogoutRequest) => authApi.logout(data),
    onSuccess: () => {
      // Clear tokens
      (apiClient as any).clearTokens();

      // Clear user cache
      queryClient.setQueryData(authKeys.user(), null);
      queryClient.clear();
    },
  });
}

// Get current user hook
export function useCurrentUser() {
  return useQuery({
    queryKey: authKeys.user(),
    queryFn: () => authApi.me(),
    retry: false,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

// Check if user is authenticated
export function useIsAuthenticated() {
  const { data: user, isLoading } = useCurrentUser();
  return {
    isAuthenticated: !!user,
    isLoading,
    user,
  };
}

// Initialize auth from storage
export function useInitAuth() {
  const token = (apiClient as any).getToken();
  if (token) {
    // Token already set in apiClient from localStorage
    return useCurrentUser();
  }
  return { data: null, isLoading: false, isError: false };
}
