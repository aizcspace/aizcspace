import { apiClient } from '@/services/api';

export const getConnectedApps = async () => {
  const res = await apiClient.get('/v2/user/oauth/apps');
  return res.data;
};

export const revokeApp = async (appId: string) => {
  await apiClient.delete(`/v2/user/oauth/apps/${appId}`);
};
