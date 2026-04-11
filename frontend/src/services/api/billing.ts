import { apiClient } from './client';

export interface WalletBalance {
  AIT: string;
  AIZC: string;
  USD: string;
}

export interface Transaction {
  id: string;
  type: 'deposit' | 'withdraw' | 'payment' | 'reward' | 'refund';
  amount: string;
  token: 'AIT' | 'AIZC';
  status: 'pending' | 'completed' | 'failed';
  description: string;
  createdAt: string;
  txHash?: string;
}

export interface Invoice {
  id: string;
  period: string;
  amount: string;
  token: 'AIT' | 'AIZC';
  status: 'pending' | 'paid' | 'overdue';
  items: InvoiceItem[];
  createdAt: string;
  paidAt?: string;
}

export interface InvoiceItem {
  description: string;
  quantity: number;
  unitPrice: string;
  total: string;
}

export interface PaymentMethod {
  id: string;
  type: 'wallet' | 'card' | 'bank';
  name: string;
  last4?: string;
  isDefault: boolean;
}

export interface UsageStats {
  period: string;
  totalCost: string;
  breakdown: {
    aiModels: string;
    apiCalls: string;
    storage: string;
    compute: string;
  };
}

export const billingApi = {
  // 钱包余额
  getBalance: async (): Promise<WalletBalance> => {
    return apiClient.get('/api/v1/billing/balance');
  },

  // 交易历史
  getTransactions: async (params?: {
    type?: string;
    status?: string;
    startDate?: string;
    endDate?: string;
    page?: number;
    limit?: number;
  }): Promise<{ transactions: Transaction[]; total: number }> => {
    return apiClient.get('/api/v1/billing/transactions', params);
  },

  // 充值
  deposit: async (data: {
    amount: string;
    token: 'AIT' | 'AIZC';
    txHash: string;
  }): Promise<void> => {
    await apiClient.post('/api/v1/billing/deposit', data);
  },

  // 提现
  withdraw: async (data: {
    amount: string;
    token: 'AIT' | 'AIZC';
    address: string;
  }): Promise<{ txHash: string }> => {
    return apiClient.post('/api/v1/billing/withdraw', data);
  },

  // 发票
  getInvoices: async (): Promise<Invoice[]> => {
    return apiClient.get('/api/v1/billing/invoices');
  },

  getInvoiceDetail: async (invoiceId: string): Promise<Invoice> => {
    return apiClient.get(`/api/v1/billing/invoices/${invoiceId}`);
  },

  payInvoice: async (invoiceId: string, paymentMethodId?: string): Promise<void> => {
    await apiClient.post(`/api/v1/billing/invoices/${invoiceId}/pay`, { paymentMethodId });
  },

  // 支付方式
  getPaymentMethods: async (): Promise<PaymentMethod[]> => {
    return apiClient.get('/api/v1/billing/payment-methods');
  },

  addPaymentMethod: async (data: {
    type: string;
    token: string;
    isDefault?: boolean;
  }): Promise<PaymentMethod> => {
    return apiClient.post('/api/v1/billing/payment-methods', data);
  },

  removePaymentMethod: async (methodId: string): Promise<void> => {
    await apiClient.delete(`/api/v1/billing/payment-methods/${methodId}`);
  },

  setDefaultPaymentMethod: async (methodId: string): Promise<void> => {
    await apiClient.put(`/api/v1/billing/payment-methods/${methodId}/default`, {});
  },

  // 使用统计
  getUsageStats: async (period?: string): Promise<UsageStats> => {
    return apiClient.get('/api/v1/billing/usage', { period });
  },

  // 费用估算
  estimateCost: async (data: {
    resourceType: string;
    usage: Record<string, number>;
  }): Promise<{ estimatedCost: string; token: 'AIT' | 'AIZC' }> => {
    return apiClient.post('/api/v1/billing/estimate', data);
  },

  // 订阅
  getSubscriptions: async (): Promise<{
    id: string;
    plan: string;
    status: string;
    currentPeriodEnd: string;
    cancelAtPeriodEnd: boolean;
  }[]> => {
    return apiClient.get('/api/v1/billing/subscriptions');
  },

  cancelSubscription: async (subscriptionId: string): Promise<void> => {
    await apiClient.post(`/api/v1/billing/subscriptions/${subscriptionId}/cancel`, {});
  },
};
