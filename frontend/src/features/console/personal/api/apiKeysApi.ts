import { apiClient } from '@/services/api';

export const getApiKeys = async () => {
  const res = await apiClient.get('/v2/user/api-keys');
  return res.data;
};

export const createApiKey = async (data: { name: string; scope: string; expiresIn?: number }) => {
  const res = await apiClient.post('/v2/user/api-keys', data);
  return res.data;
};

export const deleteApiKey = async (id: string) => {
  await apiClient.delete(`/v2/user/api-keys/${id}`);
};
