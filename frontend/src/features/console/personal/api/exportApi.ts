import { apiClient } from '@/services/api';

export const exportUserData = async () => {
  const res = await apiClient.get('/v2/user/export', { responseType: 'blob' });
  return res.data;
};

export const exportWorkflows = async () => {
  const res = await apiClient.get('/v2/user/workflows/export', { responseType: 'blob' });
  return res.data;
};
