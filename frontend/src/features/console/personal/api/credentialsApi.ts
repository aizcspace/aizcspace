import { apiClient } from '@/services/api';

export const getCredentials = async () => {
  const res = await apiClient.get('/v2/user/credentials');
  return res.data;
};

export const addCredential = async (data: any) => {
  const res = await apiClient.post('/v2/user/credentials', data);
  return res.data;
};

export const deleteCredential = async (id: string) => {
  await apiClient.delete(`/v2/user/credentials/${id}`);
};
