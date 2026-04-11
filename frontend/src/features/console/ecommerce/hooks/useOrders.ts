import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import type { Order, OrderFilters, PaginationInfo } from '../types';

// 模拟订单数据
const mockOrders: Order[] = [
  {
    id: '1',
    orderNo: 'ORD-2026-0001',
    customer: {
      id: 'c1',
      name: '张三',
      email: 'zhangsan@example.com',
      phone: '13800138001',
      level: 'vip',
      tags: ['老客户', '高价值'],
    },
    items: [
      {
        id: 'item1',
        productId: '1',
        productName: 'AI智能助手订阅服务',
        productImage: 'https://picsum.photos/400/400?random=1',
        sku: 'AI-PRO',
        specs: { '套餐类型': '专业版' },
        quantity: 1,
        unitPrice: 49.99,
        totalPrice: 49.99,
      },
    ],
    status: 'completed',
    paymentStatus: 'paid',
    shippingStatus: 'delivered',
    amounts: {
      subtotal: 49.99,
      discount: 5.00,
      shipping: 0,
      tax: 0,
      total: 44.99,
    },
    shippingAddress: {
      name: '张三',
      phone: '13800138001',
      country: '中国',
      province: '北京',
      city: '北京',
      district: '朝阳区',
      address: '建国路88号',
    },
    logistics: {
      company: '顺丰速运',
      trackingNo: 'SF1234567890',
      status: 'delivered',
      history: [
        { time: '2026-03-28T10:00:00Z', status: '已签收', location: '北京' },
        { time: '2026-03-28T08:00:00Z', status: '派送中', location: '北京' },
        { time: '2026-03-27T20:00:00Z', status: '已到达', location: '北京转运中心' },
      ],
    },
    createdAt: '2026-03-25T10:00:00Z',
    updatedAt: '2026-03-28T10:00:00Z',
    paidAt: '2026-03-25T10:05:00Z',
    shippedAt: '2026-03-26T14:00:00Z',
    deliveredAt: '2026-03-28T10:00:00Z',
    completedAt: '2026-03-28T10:00:00Z',
    source: 'web',
  },
  {
    id: '2',
    orderNo: 'ORD-2026-0002',
    customer: {
      id: 'c2',
      name: '李四',
      email: 'lisi@example.com',
      level: 'normal',
      tags: ['新客户'],
    },
    items: [
      {
        id: 'item2',
        productId: '2',
        productName: '智能数据分析工具包',
        productImage: 'https://picsum.photos/400/400?random=2',
        sku: 'DATA-001',
        specs: {},
        quantity: 2,
        unitPrice: 199.99,
        totalPrice: 399.98,
      },
    ],
    status: 'shipped',
    paymentStatus: 'paid',
    shippingStatus: 'shipped',
    amounts: {
      subtotal: 399.98,
      discount: 20.00,
      shipping: 0,
      tax: 0,
      total: 379.98,
    },
    shippingAddress: {
      name: '李四',
      phone: '13900139002',
      country: '中国',
      province: '上海',
      city: '上海',
      district: '浦东新区',
      address: '陆家嘴环路1000号',
    },
    logistics: {
      company: '中通快递',
      trackingNo: 'ZT9876543210',
      status: 'in_transit',
      history: [
        { time: '2026-03-28T06:00:00Z', status: '运输中', location: '上海转运中心' },
        { time: '2026-03-27T18:00:00Z', status: '已发货', location: '发货仓库' },
      ],
    },
    createdAt: '2026-03-26T15:00:00Z',
    updatedAt: '2026-03-27T18:00:00Z',
    paidAt: '2026-03-26T15:10:00Z',
    shippedAt: '2026-03-27T18:00:00Z',
    source: 'mobile',
  },
  {
    id: '3',
    orderNo: 'ORD-2026-0003',
    customer: {
      id: 'c3',
      name: '王五',
      email: 'wangwu@example.com',
      level: 'svip',
      tags: ['VIP', '高频购买'],
    },
    items: [
      {
        id: 'item3',
        productId: '3',
        productName: '区块链开发课程',
        productImage: 'https://picsum.photos/400/400?random=3',
        sku: 'BC-ADV',
        specs: { '课程等级': '高级' },
        quantity: 1,
        unitPrice: 229.99,
        totalPrice: 229.99,
      },
      {
        id: 'item4',
        productId: '4',
        productName: '云服务器托管服务',
        productImage: 'https://picsum.photos/400/400?random=4',
        sku: 'CLOUD-4C8G',
        specs: { '配置': '4核8G' },
        quantity: 3,
        unitPrice: 79.99,
        totalPrice: 239.97,
      },
    ],
    status: 'processing',
    paymentStatus: 'paid',
    shippingStatus: 'pending',
    amounts: {
      subtotal: 469.96,
      discount: 50.00,
      shipping: 0,
      tax: 0,
      total: 419.96,
    },
    shippingAddress: {
      name: '王五',
      phone: '13700137003',
      country: '中国',
      province: '广东',
      city: '深圳',
      district: '南山区',
      address: '科技园南路88号',
    },
    createdAt: '2026-03-27T09:00:00Z',
    updatedAt: '2026-03-27T09:15:00Z',
    paidAt: '2026-03-27T09:15:00Z',
    source: 'app',
  },
  {
    id: '4',
    orderNo: 'ORD-2026-0004',
    customer: {
      id: 'c4',
      name: '赵六',
      email: 'zhaoliu@example.com',
      level: 'normal',
      tags: [],
    },
    items: [
      {
        id: 'item5',
        productId: '1',
        productName: 'AI智能助手订阅服务',
        productImage: 'https://picsum.photos/400/400?random=1',
        sku: 'AI-BASIC',
        specs: { '套餐类型': '基础版' },
        quantity: 1,
        unitPrice: 29.99,
        totalPrice: 29.99,
      },
    ],
    status: 'pending',
    paymentStatus: 'pending',
    shippingStatus: 'pending',
    amounts: {
      subtotal: 29.99,
      discount: 0,
      shipping: 0,
      tax: 0,
      total: 29.99,
    },
    shippingAddress: {
      name: '赵六',
      phone: '13600136004',
      country: '中国',
      province: '浙江',
      city: '杭州',
      district: '西湖区',
      address: '文三路478号',
    },
    createdAt: '2026-03-28T08:00:00Z',
    updatedAt: '2026-03-28T08:00:00Z',
    source: 'web',
  },
  {
    id: '5',
    orderNo: 'ORD-2026-0005',
    customer: {
      id: 'c5',
      name: '钱七',
      email: 'qianqi@example.com',
      level: 'vip',
      tags: ['老客户'],
    },
    items: [
      {
        id: 'item6',
        productId: '5',
        productName: '企业安全解决方案',
        productImage: 'https://picsum.photos/400/400?random=5',
        sku: 'SEC-001',
        specs: {},
        quantity: 1,
        unitPrice: 499.99,
        totalPrice: 499.99,
      },
    ],
    status: 'refunding',
    paymentStatus: 'partial_refunded',
    shippingStatus: 'delivered',
    refundStatus: 'pending',
    amounts: {
      subtotal: 499.99,
      discount: 0,
      shipping: 0,
      tax: 0,
      total: 499.99,
    },
    shippingAddress: {
      name: '钱七',
      phone: '13500135005',
      country: '中国',
      province: '江苏',
      city: '南京',
      district: '鼓楼区',
      address: '中山北路1号',
    },
    logistics: {
      company: '京东物流',
      trackingNo: 'JD555566667777',
      status: 'delivered',
      history: [
        { time: '2026-03-25T16:00:00Z', status: '已签收', location: '南京' },
      ],
    },
    createdAt: '2026-03-20T11:00:00Z',
    updatedAt: '2026-03-28T14:00:00Z',
    paidAt: '2026-03-20T11:05:00Z',
    shippedAt: '2026-03-21T10:00:00Z',
    deliveredAt: '2026-03-25T16:00:00Z',
    source: 'web',
  },
];

// 模拟API函数
const fetchOrders = async (
  filters: OrderFilters,
  page: number = 1,
  pageSize: number = 10
): Promise<{ orders: Order[]; pagination: PaginationInfo }> => {
  await new Promise((resolve) => setTimeout(resolve, 500));

  let filteredOrders = [...mockOrders];

  if (filters.search) {
    const searchLower = filters.search.toLowerCase();
    filteredOrders = filteredOrders.filter(
      (o) =>
        o.orderNo.toLowerCase().includes(searchLower) ||
        o.customer.name.toLowerCase().includes(searchLower) ||
        o.customer.email?.toLowerCase().includes(searchLower)
    );
  }

  if (filters.status) {
    filteredOrders = filteredOrders.filter((o) => o.status === filters.status);
  }

  if (filters.paymentStatus) {
    filteredOrders = filteredOrders.filter((o) => o.paymentStatus === filters.paymentStatus);
  }

  if (filters.shippingStatus) {
    filteredOrders = filteredOrders.filter((o) => o.shippingStatus === filters.shippingStatus);
  }

  if (filters.dateFrom) {
    filteredOrders = filteredOrders.filter((o) => o.createdAt >= filters.dateFrom!);
  }

  if (filters.dateTo) {
    filteredOrders = filteredOrders.filter((o) => o.createdAt <= filters.dateTo!);
  }

  if (filters.minAmount !== undefined) {
    filteredOrders = filteredOrders.filter((o) => o.amounts.total >= filters.minAmount!);
  }

  if (filters.maxAmount !== undefined) {
    filteredOrders = filteredOrders.filter((o) => o.amounts.total <= filters.maxAmount!);
  }

  const total = filteredOrders.length;
  const totalPages = Math.ceil(total / pageSize);
  const startIndex = (page - 1) * pageSize;
  const paginatedOrders = filteredOrders.slice(startIndex, startIndex + pageSize);

  return {
    orders: paginatedOrders,
    pagination: {
      page,
      pageSize,
      total,
      totalPages,
    },
  };
};

const fetchOrderById = async (id: string): Promise<Order | null> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockOrders.find((o) => o.id === id) || null;
};

const updateOrderStatus = async (
  id: string,
  status: string,
  notes?: string
): Promise<Order> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockOrders.findIndex((o) => o.id === id);
  if (index === -1) {
    throw new Error('Order not found');
  }
  mockOrders[index] = {
    ...mockOrders[index],
    status: status as Order['status'],
    updatedAt: new Date().toISOString(),
    notes: notes || mockOrders[index].notes,
  };
  return mockOrders[index];
};

const processRefund = async (
  id: string,
  amount: number,
  reason: string
): Promise<Order> => {
  await new Promise((resolve) => setTimeout(resolve, 800));
  const index = mockOrders.findIndex((o) => o.id === id);
  if (index === -1) {
    throw new Error('Order not found');
  }
  mockOrders[index] = {
    ...mockOrders[index],
    status: 'refunding',
    refundStatus: 'pending',
    updatedAt: new Date().toISOString(),
    notes: `退款申请: ${reason}, 金额: ${amount}`,
  };
  return mockOrders[index];
};

// React Query Hooks
export const useOrders = (filters: OrderFilters, page: number = 1, pageSize: number = 10) => {
  return useQuery({
    queryKey: ['orders', filters, page, pageSize],
    queryFn: () => fetchOrders(filters, page, pageSize),
    staleTime: 5 * 60 * 1000,
  });
};

export const useOrder = (id: string | null) => {
  return useQuery({
    queryKey: ['order', id],
    queryFn: () => fetchOrderById(id!),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
};

export const useUpdateOrderStatus = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, status, notes }: { id: string; status: string; notes?: string }) =>
      updateOrderStatus(id, status, notes),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['orders'] });
      queryClient.invalidateQueries({ queryKey: ['order', variables.id] });
      toast({
        title: '订单状态更新成功',
        description: `订单状态已更新为: ${variables.status}`,
      });
    },
    onError: (error) => {
      toast({
        title: '订单状态更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useProcessRefund = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, amount, reason }: { id: string; amount: number; reason: string }) =>
      processRefund(id, amount, reason),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['orders'] });
      toast({
        title: '退款申请已提交',
        description: '退款正在处理中',
      });
    },
    onError: (error) => {
      toast({
        title: '退款申请失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};
