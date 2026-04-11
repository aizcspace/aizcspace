import { apiClient } from '@/services/api';

export const enable2FA = async () => {
  const res = await apiClient.post('/v2/user/2fa/enable');
  return res.data;
};

export const verify2FA = async (code: string) => {
  const res = await apiClient.post('/v2/user/2fa/verify', { code });
  return res.data;
};

export const disable2FA = async (code: string) => {
  const res = await apiClient.post('/v2/user/2fa/disable', { code });
  return res.data;
};

export const get2FAStatus = async () => {
  const res = await apiClient.get('/v2/user/2fa/status');
  return res.data;
};
