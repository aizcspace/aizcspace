import { apiClient } from '@/services/api';

export const getBillingInfo = async () => {
  const res = await apiClient.get('/v2/user/billing');
  return res.data;
};

export const getUsageStats = async () => {
  const res = await apiClient.get('/v2/user/usage');
  return res.data;
};

export const getInvoices = async () => {
  const res = await apiClient.get('/v2/user/invoices');
  return res.data;
};

export const downloadInvoice = async (id: string) => {
  const res = await apiClient.get(`/v2/user/invoices/${id}/download`, { responseType: 'blob' });
  return res.data;
};
