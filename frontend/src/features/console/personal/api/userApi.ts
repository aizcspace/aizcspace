import { apiClient } from '@/services/api-simple';

export interface UserProfile {
  username: string;
  email: string;
  displayName: string;
  avatarUrl: string;
  bio: string;
  walletPrimary: string;
  emailVerifiedAt: string | null;
  notify: {
    systemInapp: boolean;
    systemEmail: boolean;
    marketInapp: boolean;
    marketEmail: boolean;
    marketingEmail: boolean;
    loginAlert: boolean;
  };
  visibility: {
    profilePublic: boolean;
    usernamePublic: boolean;
  };
}

export interface UserSettings {
  profile: UserProfile;
  notify: UserProfile['notify'];
  visibility: UserProfile['visibility'];
}

// 获取用户个人信息（包含通知和隐私设置）
export async function getMe(): Promise<UserSettings> {
  const data = await apiClient.get<UserProfile>('/v2/user/profile');
  return {
    profile: data,
    notify: data.notify,
    visibility: data.visibility
  };
}

// 保存用户个人信息
export async function saveProfile(p: Partial<UserProfile>): Promise<{ ok: boolean }> {
  await apiClient.put('/v2/user/profile', p);
  return { ok: true };
}

// 发送邮箱验证邮件
export async function sendVerifyEmail(): Promise<{ ok: boolean }> {
  await apiClient.post('/v2/user/email/verify', {});
  return { ok: true };
}

// 保存通知设置
export async function saveNotify(n: UserProfile['notify']): Promise<{ ok: boolean }> {
  await apiClient.put('/v2/user/notifications', n);
  return { ok: true };
}

// 保存隐私设置
export async function saveVisibility(v: UserProfile['visibility']): Promise<{ ok: boolean }> {
  await apiClient.put('/v2/user/privacy', v);
  return { ok: true };
}

// 检查用户名唯一性
export async function checkUsernameUnique(username: string): Promise<{ unique: boolean }> {
  const data = await apiClient.get<any>('/v2/user/username/check', { username });
  return data;
}

// 检查邮箱唯一性
export async function checkEmailUnique(email: string): Promise<{ unique: boolean }> {
  const data = await apiClient.get<any>('/v2/user/email/check', { email });
  return data;
}

// 撤销所有其他会话
export async function revokeOtherSessions(): Promise<{ ok: boolean }> {
  await apiClient.post('/v2/user/sessions/revoke-all', {});
  return { ok: true };
}

