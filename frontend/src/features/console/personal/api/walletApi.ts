import { apiClient } from '@/services/api';

export const getWallets = async () => {
  const res = await apiClient.get('/v2/user/wallets');
  return res.data;
};

export const addWallet = async (address: string, chain: string) => {
  const res = await apiClient.post('/v2/user/wallets', { address, chain });
  return res.data;
};

export const removeWallet = async (id: string) => {
  await apiClient.delete(`/v2/user/wallets/${id}`);
};

export const setPrimaryWallet = async (id: string) => {
  const res = await apiClient.put(`/v2/user/wallets/${id}/primary`);
  return res.data;
};
