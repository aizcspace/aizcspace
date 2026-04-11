import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { billingApi, type WalletBalance, type Transaction, type Invoice, type PaymentMethod, type UsageStats } from '../services/api/billing';
import { toast } from 'sonner';

// 查询键
const BILLING_KEYS = {
  balance: ['billing', 'balance'] as const,
  transactions: (params?: Record<string, any>) => ['billing', 'transactions', params] as const,
  invoices: ['billing', 'invoices'] as const,
  paymentMethods: ['billing', 'paymentMethods'] as const,
  usageStats: (period?: string) => ['billing', 'usage', period] as const,
  subscriptions: ['billing', 'subscriptions'] as const,
};

// 获取钱包余额
export function useWalletBalance() {
  return useQuery({
    queryKey: BILLING_KEYS.balance,
    queryFn: () => billingApi.getBalance(),
    retry: 2,
    refetchInterval: 60000, // 1分钟刷新一次
  });
}

// 获取交易历史
export function useTransactions(params?: {
  type?: string;
  status?: string;
  startDate?: string;
  endDate?: string;
  page?: number;
  limit?: number;
}) {
  return useQuery({
    queryKey: BILLING_KEYS.transactions(params),
    queryFn: () => billingApi.getTransactions(params),
    retry: 2,
  });
}

// 获取发票列表
export function useInvoices() {
  return useQuery({
    queryKey: BILLING_KEYS.invoices,
    queryFn: () => billingApi.getInvoices(),
    retry: 2,
  });
}

// 获取支付方式
export function usePaymentMethods() {
  return useQuery({
    queryKey: BILLING_KEYS.paymentMethods,
    queryFn: () => billingApi.getPaymentMethods(),
    retry: 2,
  });
}

// 获取使用统计
export function useUsageStats(period?: string) {
  return useQuery({
    queryKey: BILLING_KEYS.usageStats(period),
    queryFn: () => billingApi.getUsageStats(period),
    retry: 2,
  });
}

// 获取订阅
export function useSubscriptions() {
  return useQuery({
    queryKey: BILLING_KEYS.subscriptions,
    queryFn: () => billingApi.getSubscriptions(),
    retry: 2,
  });
}

// 充值
export function useDeposit() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.deposit,
    onSuccess: () => {
      toast.success('充值成功');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.balance });
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.transactions() });
    },
    onError: (error: any) => {
      toast.error(`充值失败: ${error.message}`);
    },
  });
}

// 提现
export function useWithdraw() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.withdraw,
    onSuccess: () => {
      toast.success('提现申请已提交');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.balance });
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.transactions() });
    },
    onError: (error: any) => {
      toast.error(`提现失败: ${error.message}`);
    },
  });
}

// 支付发票
export function usePayInvoice() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ invoiceId, paymentMethodId }: { invoiceId: string; paymentMethodId?: string }) =>
      billingApi.payInvoice(invoiceId, paymentMethodId),
    onSuccess: () => {
      toast.success('支付成功');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.invoices });
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.balance });
    },
    onError: (error: any) => {
      toast.error(`支付失败: ${error.message}`);
    },
  });
}

// 添加支付方式
export function useAddPaymentMethod() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.addPaymentMethod,
    onSuccess: () => {
      toast.success('支付方式添加成功');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.paymentMethods });
    },
    onError: (error: any) => {
      toast.error(`添加失败: ${error.message}`);
    },
  });
}

// 删除支付方式
export function useRemovePaymentMethod() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.removePaymentMethod,
    onSuccess: () => {
      toast.success('支付方式已删除');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.paymentMethods });
    },
    onError: (error: any) => {
      toast.error(`删除失败: ${error.message}`);
    },
  });
}

// 设置默认支付方式
export function useSetDefaultPaymentMethod() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.setDefaultPaymentMethod,
    onSuccess: () => {
      toast.success('默认支付方式已更新');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.paymentMethods });
    },
    onError: (error: any) => {
      toast.error(`设置失败: ${error.message}`);
    },
  });
}

// 取消订阅
export function useCancelSubscription() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: billingApi.cancelSubscription,
    onSuccess: () => {
      toast.success('订阅已取消');
      queryClient.invalidateQueries({ queryKey: BILLING_KEYS.subscriptions });
    },
    onError: (error: any) => {
      toast.error(`取消失败: ${error.message}`);
    },
  });
}

// 费用估算
export function useEstimateCost() {
  return useMutation({
    mutationFn: billingApi.estimateCost,
    onError: (error: any) => {
      toast.error(`估算失败: ${error.message}`);
    },
  });
}
