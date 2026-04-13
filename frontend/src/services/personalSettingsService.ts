/**
 * 个人设置服务
 * 管理用户个人资料、密码、通知设置等
 */

import { apiClient } from './api-simple';

export interface UserProfile {
  id: string;
  email: string;
  username: string;
  displayName: string;
  firstName?: string;
  lastName?: string;
  avatar?: string;
  bio?: string;
  phone?: string;
  location?: string;
  website?: string;
  twoFactorEnabled: boolean;
  emailVerified: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface NotificationSettings {
  emailNotifications: boolean;
  pushNotifications: boolean;
  smsNotifications: boolean;
  weeklyDigest: boolean;
  securityAlerts: boolean;
  productUpdates: boolean;
  marketingEmails: boolean;
}

export const personalSettingsService = {
  getProfile: async (): Promise<UserProfile> => {
    return await apiClient.get<UserProfile>('/v2/user/profile');
  },

  updateProfile: async (updates: Partial<UserProfile>) => {
    return await apiClient.put('/v2/user/profile', updates);
  },

  uploadAvatar: async (file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    const token = localStorage.getItem('gaas_access_token');
    const response = await fetch('/api/v2/user/avatar', {
      method: 'POST',
      body: formData,
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
    if (!response.ok) throw new Error('Upload failed');
    return await response.json();
  },

  changePassword: async (currentPassword: string, newPassword: string) => {
    return await apiClient.post('/v2/user/change-password', {
      current_password: currentPassword,
      new_password: newPassword,
    });
  },

  getNotificationSettings: async () => {
    return await apiClient.get('/v2/user/notification-settings');
  },

  updateNotificationSettings: async (settings: NotificationSettings) => {
    return await apiClient.put('/v2/user/notification-settings', settings);
  },

  enableTwoFactor: async () => {
    return await apiClient.post('/v2/user/2fa/enable', {});
  },

  disableTwoFactor: async (code: string) => {
    return await apiClient.post('/v2/user/2fa/disable', { code });
  },

  getLoginHistory: async (params?: any) => {
    return await apiClient.get('/v2/user/login-history', params);
  },

  getActiveSessions: async () => {
    return await apiClient.get('/v2/user/sessions');
  },

  logoutOtherSessions: async () => {
    return await apiClient.post('/v2/user/sessions/logout-others', {});
  },

  logoutSession: async (sessionId: string) => {
    return await apiClient.post(`/v2/user/sessions/${sessionId}/logout`, {});
  },

  deleteAccount: async (password: string) => {
    return await apiClient.post('/v2/user/delete-account', { password });
  },

  exportData: async () => {
    return await apiClient.post('/v2/user/export-data', {});
  },
};
