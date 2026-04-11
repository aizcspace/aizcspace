import { apiClient } from '@/services/api';

export const getAccessibilitySettings = async () => {
  const res = await apiClient.get('/v2/user/accessibility');
  return res.data;
};

export const saveAccessibilitySettings = async (settings: any) => {
  const res = await apiClient.put('/v2/user/accessibility', settings);
  return res.data;
};
