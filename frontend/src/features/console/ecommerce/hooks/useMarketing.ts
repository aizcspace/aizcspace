import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import type { Coupon, Promotion, MembershipLevel } from '../types';

// 模拟优惠券数据
const mockCoupons: Coupon[] = [
  {
    id: '1',
    code: 'WELCOME2026',
    name: '新用户欢迎券',
    description: '新用户首单立减20元',
    type: 'fixed_amount',
    value: 20,
    minOrderAmount: 50,
    usageLimit: 1000,
    usageCount: 456,
    usageLimitPerUser: 1,
    startDate: '2026-01-01T00:00:00Z',
    endDate: '2026-12-31T23:59:59Z',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '2',
    code: 'SPRING15',
    name: '春季特惠',
    description: '春季全场85折',
    type: 'percentage',
    value: 15,
    maxDiscountAmount: 100,
    usageLimit: 500,
    usageCount: 234,
    startDate: '2026-03-01T00:00:00Z',
    endDate: '2026-05-31T23:59:59Z',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-03-01T00:00:00Z',
  },
  {
    id: '3',
    code: 'FLASH50',
    name: '限时秒杀券',
    description: '指定商品5折优惠',
    type: 'percentage',
    value: 50,
    maxDiscountAmount: 500,
    usageLimit: 100,
    usageCount: 89,
    startDate: '2026-03-28T00:00:00Z',
    endDate: '2026-03-30T23:59:59Z',
    applicableProducts: 'specific',
    productIds: ['1', '3'],
    status: 'active',
    createdAt: '2026-03-28T00:00:00Z',
  },
  {
    id: '4',
    code: 'FREESHIP',
    name: '免运费券',
    description: '全场免运费',
    type: 'free_shipping',
    value: 0,
    usageLimit: 2000,
    usageCount: 1500,
    startDate: '2026-01-01T00:00:00Z',
    endDate: '2026-06-30T23:59:59Z',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-01-01T00:00:00Z',
  },
];

// 模拟促销活动数据
const mockPromotions: Promotion[] = [
  {
    id: '1',
    name: '春季大促',
    description: '全场商品满减活动',
    type: 'bulk_discount',
    rules: {
      discountType: 'fixed_amount',
      discountValue: 50,
      tiers: [
        { minAmount: 200, discount: 20 },
        { minAmount: 500, discount: 50 },
        { minAmount: 1000, discount: 120 },
      ],
    },
    startDate: '2026-03-01T00:00:00Z',
    endDate: '2026-03-31T23:59:59Z',
    status: 'active',
    createdAt: '2026-03-01T00:00:00Z',
  },
  {
    id: '2',
    name: '限时秒杀',
    description: '每日10点限量秒杀',
    type: 'flash_sale',
    rules: {
      discountType: 'percentage',
      discountValue: 50,
    },
    startDate: '2026-03-28T10:00:00Z',
    endDate: '2026-03-28T12:00:00Z',
    status: 'upcoming',
    createdAt: '2026-03-27T00:00:00Z',
  },
  {
    id: '3',
    name: '买一送一',
    description: '指定商品买一送一',
    type: 'bundle',
    rules: {
      discountType: 'percentage',
      discountValue: 50,
      buyQuantity: 1,
      getQuantity: 1,
    },
    startDate: '2026-04-01T00:00:00Z',
    endDate: '2026-04-07T23:59:59Z',
    status: 'upcoming',
    createdAt: '2026-03-25T00:00:00Z',
  },
];

// 模拟会员等级数据
const mockMembershipLevels: MembershipLevel[] = [
  {
    id: '1',
    name: '普通会员',
    level: 1,
    icon: '🥉',
    color: '#9ca3af',
    benefits: [
      { type: 'points_multiplier', name: '积分累积', description: '消费1元累积1积分', value: 1 },
    ],
    upgradeThreshold: 0,
    maintainThreshold: 0,
  },
  {
    id: '2',
    name: '银卡会员',
    level: 2,
    icon: '🥈',
    color: '#6b7280',
    benefits: [
      { type: 'discount', name: '专属折扣', description: '全场商品9.5折', value: 5 },
      { type: 'points_multiplier', name: '积分加速', description: '消费1元累积1.2积分', value: 1.2 },
      { type: 'free_shipping', name: '免运费', description: '订单满99元免运费', value: 99 },
    ],
    upgradeThreshold: 1000,
    maintainThreshold: 800,
  },
  {
    id: '3',
    name: '金卡会员',
    level: 3,
    icon: '🥇',
    color: '#fbbf24',
    benefits: [
      { type: 'discount', name: '专属折扣', description: '全场商品9折', value: 10 },
      { type: 'points_multiplier', name: '积分加速', description: '消费1元累积1.5积分', value: 1.5 },
      { type: 'free_shipping', name: '免运费', description: '全场免运费', value: 0 },
      { type: 'birthday_gift', name: '生日礼', description: '生日月双倍积分', value: 2 },
    ],
    upgradeThreshold: 5000,
    maintainThreshold: 4000,
  },
  {
    id: '4',
    name: '钻石会员',
    level: 4,
    icon: '💎',
    color: '#3b82f6',
    benefits: [
      { type: 'discount', name: '专属折扣', description: '全场商品8.5折', value: 15 },
      { type: 'points_multiplier', name: '积分加速', description: '消费1元累积2积分', value: 2 },
      { type: 'free_shipping', name: '免运费', description: '全场免运费', value: 0 },
      { type: 'birthday_gift', name: '生日礼', description: '生日月三倍积分+专属礼品', value: 3 },
      { type: 'priority_support', name: '优先客服', description: '7x24小时专属客服', value: '24/7' },
      { type: 'exclusive_access', name: '专属活动', description: '新品优先购买权', value: 'enabled' },
    ],
    upgradeThreshold: 20000,
    maintainThreshold: 15000,
  },
];

// 模拟API函数
const fetchCoupons = async (): Promise<Coupon[]> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockCoupons;
};

const fetchPromotions = async (): Promise<Promotion[]> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockPromotions;
};

const fetchMembershipLevels = async (): Promise<MembershipLevel[]> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockMembershipLevels;
};

const createCoupon = async (coupon: Omit<Coupon, 'id' | 'createdAt'>): Promise<Coupon> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const newCoupon: Coupon = {
    ...coupon,
    id: Date.now().toString(),
    createdAt: new Date().toISOString(),
  };
  mockCoupons.push(newCoupon);
  return newCoupon;
};

const updateCoupon = async (id: string, data: Partial<Coupon>): Promise<Coupon> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockCoupons.findIndex((c) => c.id === id);
  if (index === -1) throw new Error('Coupon not found');
  mockCoupons[index] = { ...mockCoupons[index], ...data };
  return mockCoupons[index];
};

const deleteCoupon = async (id: string): Promise<void> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockCoupons.findIndex((c) => c.id === id);
  if (index !== -1) mockCoupons.splice(index, 1);
};

const createPromotion = async (promotion: Omit<Promotion, 'id' | 'createdAt'>): Promise<Promotion> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const newPromotion: Promotion = {
    ...promotion,
    id: Date.now().toString(),
    createdAt: new Date().toISOString(),
  };
  mockPromotions.push(newPromotion);
  return newPromotion;
};

const updatePromotion = async (id: string, data: Partial<Promotion>): Promise<Promotion> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockPromotions.findIndex((p) => p.id === id);
  if (index === -1) throw new Error('Promotion not found');
  mockPromotions[index] = { ...mockPromotions[index], ...data };
  return mockPromotions[index];
};

const deletePromotion = async (id: string): Promise<void> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockPromotions.findIndex((p) => p.id === id);
  if (index !== -1) mockPromotions.splice(index, 1);
};

// React Query Hooks
export const useCoupons = () => {
  return useQuery({
    queryKey: ['coupons'],
    queryFn: fetchCoupons,
    staleTime: 5 * 60 * 1000,
  });
};

export const usePromotions = () => {
  return useQuery({
    queryKey: ['promotions'],
    queryFn: fetchPromotions,
    staleTime: 5 * 60 * 1000,
  });
};

export const useMembershipLevels = () => {
  return useQuery({
    queryKey: ['membership-levels'],
    queryFn: fetchMembershipLevels,
    staleTime: Infinity,
  });
};

export const useCreateCoupon = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: createCoupon,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['coupons'] });
      toast({
        title: '优惠券创建成功',
        description: '新优惠券已添加到您的营销活动',
      });
    },
    onError: (error) => {
      toast({
        title: '创建失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdateCoupon = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Coupon> }) =>
      updateCoupon(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['coupons'] });
      toast({
        title: '优惠券更新成功',
        description: '优惠券信息已更新',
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

export const useDeleteCoupon = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: deleteCoupon,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['coupons'] });
      toast({
        title: '优惠券删除成功',
        description: '优惠券已从营销活动中移除',
      });
    },
    onError: (error) => {
      toast({
        title: '删除失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useCreatePromotion = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: createPromotion,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['promotions'] });
      toast({
        title: '促销活动创建成功',
        description: '新促销活动已启动',
      });
    },
    onError: (error) => {
      toast({
        title: '创建失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdatePromotion = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Promotion> }) =>
      updatePromotion(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['promotions'] });
      toast({
        title: '促销活动更新成功',
        description: '促销活动信息已更新',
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

export const useDeletePromotion = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: deletePromotion,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['promotions'] });
      toast({
        title: '促销活动删除成功',
        description: '促销活动已取消',
      });
    },
    onError: (error) => {
      toast({
        title: '删除失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};
