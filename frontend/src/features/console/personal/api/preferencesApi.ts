import { apiClient } from '@/services/api';

export const getPreferences = async () => {
  const res = await apiClient.get('/v2/user/preferences');
  return res.data;
};

export const savePreferences = async (prefs: { theme?: string; language?: string; timezone?: string }) => {
  const res = await apiClient.put('/v2/user/preferences', prefs);
  return res.data;
};
