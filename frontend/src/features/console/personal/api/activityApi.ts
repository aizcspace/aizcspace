import { apiClient } from '@/services/api';

export const getActivityLog = async (limit = 50) => {
  const res = await apiClient.get('/v2/user/activity', { params: { limit } });
  return res.data;
};

export const exportActivityLog = async () => {
  const res = await apiClient.get('/v2/user/activity/export', { responseType: 'blob' });
  return res.data;
};
