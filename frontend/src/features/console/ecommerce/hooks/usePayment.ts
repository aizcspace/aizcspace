import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import type { PaymentMethod, CryptoPayment, Invoice } from '../types';

// 模拟支付方式数据
const mockPaymentMethods: PaymentMethod[] = [
  {
    id: '1',
    type: 'credit_card',
    name: '信用卡支付',
    icon: 'CreditCard',
    description: '支持Visa、MasterCard、银联等主流信用卡',
    isEnabled: true,
    isDefault: true,
    config: {
      sandboxMode: false,
    },
    supportedCurrencies: ['CNY', 'USD', 'EUR'],
  },
  {
    id: '2',
    type: 'alipay',
    name: '支付宝',
    icon: 'Wallet',
    description: '中国领先的第三方支付平台',
    isEnabled: true,
    isDefault: false,
    config: {
      sandboxMode: false,
    },
    supportedCurrencies: ['CNY'],
  },
  {
    id: '3',
    type: 'wechat_pay',
    name: '微信支付',
    icon: 'MessageCircle',
    description: '微信生态内的便捷支付方式',
    isEnabled: true,
    isDefault: false,
    config: {
      sandboxMode: false,
    },
    supportedCurrencies: ['CNY'],
  },
  {
    id: '4',
    type: 'crypto',
    name: '加密货币',
    icon: 'Bitcoin',
    description: '支持BTC、ETH、USDT等主流加密货币',
    isEnabled: true,
    isDefault: false,
    config: {
      sandboxMode: false,
    },
    supportedCurrencies: ['BTC', 'ETH', 'USDT', 'USDC'],
  },
  {
    id: '5',
    type: 'paypal',
    name: 'PayPal',
    icon: 'Globe',
    description: '全球领先的在线支付平台',
    isEnabled: true,
    isDefault: false,
    config: {
      sandboxMode: false,
    },
    supportedCurrencies: ['USD', 'EUR', 'GBP'],
  },
];

// 模拟发票数据
const mockInvoices: Invoice[] = [
  {
    id: '1',
    invoiceNo: 'INV-2026-0001',
    orderId: 'ORD-2026-0001',
    customer: {
      id: 'c1',
      name: '张三',
      email: 'zhangsan@example.com',
      level: 'vip',
      tags: [],
    },
    items: [
      {
        name: 'AI智能助手订阅服务',
        description: '专业版订阅',
        quantity: 1,
        unitPrice: 49.99,
        totalPrice: 49.99,
        taxRate: 0,
        taxAmount: 0,
      },
    ],
    amounts: {
      subtotal: 49.99,
      discount: 5.00,
      shipping: 0,
      tax: 0,
      total: 44.99,
    },
    issueDate: '2026-03-25T10:00:00Z',
    dueDate: '2026-04-25T10:00:00Z',
    status: 'paid',
    type: 'standard',
    pdfUrl: '/invoices/INV-2026-0001.pdf',
  },
  {
    id: '2',
    invoiceNo: 'INV-2026-0002',
    orderId: 'ORD-2026-0002',
    customer: {
      id: 'c2',
      name: '李四',
      email: 'lisi@example.com',
      level: 'normal',
      tags: [],
    },
    items: [
      {
        name: '智能数据分析工具包',
        description: '企业版',
        quantity: 2,
        unitPrice: 199.99,
        totalPrice: 399.98,
        taxRate: 0,
        taxAmount: 0,
      },
    ],
    amounts: {
      subtotal: 399.98,
      discount: 20.00,
      shipping: 0,
      tax: 0,
      total: 379.98,
    },
    issueDate: '2026-03-26T15:00:00Z',
    dueDate: '2026-04-26T15:00:00Z',
    status: 'paid',
    type: 'standard',
    pdfUrl: '/invoices/INV-2026-0002.pdf',
  },
];

// 模拟API函数
const fetchPaymentMethods = async (): Promise<PaymentMethod[]> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockPaymentMethods;
};

const updatePaymentMethodStatus = async (
  id: string,
  isEnabled: boolean
): Promise<PaymentMethod> => {
  await new Promise((resolve) => setTimeout(resolve, 400));
  const index = mockPaymentMethods.findIndex((m) => m.id === id);
  if (index === -1) throw new Error('Payment method not found');
  mockPaymentMethods[index] = { ...mockPaymentMethods[index], isEnabled };
  return mockPaymentMethods[index];
};

const setDefaultPaymentMethod = async (id: string): Promise<void> => {
  await new Promise((resolve) => setTimeout(resolve, 400));
  mockPaymentMethods.forEach((m) => {
    m.isDefault = m.id === id;
  });
};

const createCryptoPayment = async (
  orderId: string,
  currency: string,
  amount: number
): Promise<CryptoPayment> => {
  await new Promise((resolve) => setTimeout(resolve, 600));

  const addresses: Record<string, string> = {
    BTC: '1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa',
    ETH: '0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb',
    USDT: '0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb',
    USDC: '0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb',
  };

  const expiryDate = new Date();
  expiryDate.setHours(expiryDate.getHours() + 2);

  return {
    id: `crypto-${Date.now()}`,
    orderId,
    currency,
    amount,
    address: addresses[currency] || addresses.BTC,
    qrCode: `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${addresses[currency]}`,
    expiresAt: expiryDate.toISOString(),
    status: 'pending',
  };
};

const fetchInvoices = async (): Promise<Invoice[]> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockInvoices;
};

const createInvoice = async (invoice: Omit<Invoice, 'id'>): Promise<Invoice> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const newInvoice: Invoice = {
    ...invoice,
    id: Date.now().toString(),
  };
  mockInvoices.push(newInvoice);
  return newInvoice;
};

// React Query Hooks
export const usePaymentMethods = () => {
  return useQuery({
    queryKey: ['payment-methods'],
    queryFn: fetchPaymentMethods,
    staleTime: 10 * 60 * 1000,
  });
};

export const useUpdatePaymentMethodStatus = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, isEnabled }: { id: string; isEnabled: boolean }) =>
      updatePaymentMethodStatus(id, isEnabled),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['payment-methods'] });
      toast({
        title: '支付方式更新成功',
        description: `支付方式已${variables.isEnabled ? '启用' : '禁用'}`,
      });
    },
    onError: (error) => {
      toast({
        title: '更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useSetDefaultPaymentMethod = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: setDefaultPaymentMethod,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['payment-methods'] });
      toast({
        title: '默认支付方式已设置',
        description: '默认支付方式已更新',
      });
    },
    onError: (error) => {
      toast({
        title: '设置失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useCreateCryptoPayment = () => {
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({
      orderId,
      currency,
      amount,
    }: {
      orderId: string;
      currency: string;
      amount: number;
    }) => createCryptoPayment(orderId, currency, amount),
    onSuccess: () => {
      toast({
        title: '加密货币支付已创建',
        description: '请使用钱包扫描二维码完成支付',
      });
    },
    onError: (error) => {
      toast({
        title: '创建支付失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useInvoices = () => {
  return useQuery({
    queryKey: ['invoices'],
    queryFn: fetchInvoices,
    staleTime: 5 * 60 * 1000,
  });
};

export const useCreateInvoice = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: createInvoice,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invoices'] });
      toast({
        title: '发票创建成功',
        description: '发票已生成并可下载',
      });
    },
    onError: (error) => {
      toast({
        title: '发票创建失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};
