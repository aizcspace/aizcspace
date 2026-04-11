import { useQuery } from '@tanstack/react-query';
import type {
  SalesReport,
  CustomerAnalytics,
  ConversionFunnel,
  RealtimeData,
  DailySalesData,
  TopProduct,
  TopCategory,
  CustomerSegment,
  FunnelStage,
  RecentOrder,
  TopLocation,
} from '../types';

// 模拟销售数据生成
const generateDailyData = (days: number): DailySalesData[] => {
  const data: DailySalesData[] = [];
  const today = new Date();

  for (let i = days - 1; i >= 0; i--) {
    const date = new Date(today);
    date.setDate(date.getDate() - i);

    data.push({
      date: date.toISOString().split('T')[0],
      sales: Math.floor(Math.random() * 5000) + 2000,
      orders: Math.floor(Math.random() * 50) + 20,
      visitors: Math.floor(Math.random() * 500) + 200,
    });
  }

  return data;
};

const mockTopProducts: TopProduct[] = [
  { productId: '1', productName: 'AI智能助手订阅服务', sales: 1234, quantity: 1234, revenue: 36963.66 },
  { productId: '3', productName: '区块链开发课程', sales: 890, quantity: 890, revenue: 133511.1 },
  { productId: '2', productName: '智能数据分析工具包', sales: 567, quantity: 1134, revenue: 226793.22 },
  { productId: '4', productName: '云服务器托管服务', sales: 345, quantity: 690, revenue: 55193.1 },
  { productId: '5', productName: '企业安全解决方案', sales: 123, quantity: 123, revenue: 61498.77 },
];

const mockTopCategories: TopCategory[] = [
  { categoryId: '3', categoryName: '教育课程', sales: 133511, percentage: 35 },
  { categoryId: '2', categoryName: '数据工具', sales: 226793, percentage: 30 },
  { categoryId: '1', categoryName: 'AI服务', sales: 36964, percentage: 20 },
  { categoryId: '4', categoryName: '云服务', sales: 55193, percentage: 10 },
  { categoryId: '5', categoryName: '安全服务', sales: 61499, percentage: 5 },
];

const mockCustomerSegments: CustomerSegment[] = [
  { name: '新客户', count: 1200, percentage: 40, avgOrderValue: 150 },
  { name: '活跃客户', count: 800, percentage: 27, avgOrderValue: 350 },
  { name: '沉睡客户', count: 600, percentage: 20, avgOrderValue: 200 },
  { name: 'VIP客户', count: 400, percentage: 13, avgOrderValue: 800 },
];

const mockFunnelStages: FunnelStage[] = [
  { name: '访问', visitors: 10000, conversions: 8500, dropOff: 1500, conversionRate: 85 },
  { name: '浏览商品', visitors: 8500, conversions: 4200, dropOff: 4300, conversionRate: 49.4 },
  { name: '加入购物车', visitors: 4200, conversions: 1800, dropOff: 2400, conversionRate: 42.9 },
  { name: '结账', visitors: 1800, conversions: 1200, dropOff: 600, conversionRate: 66.7 },
  { name: '支付完成', visitors: 1200, conversions: 1200, dropOff: 0, conversionRate: 100 },
];

const mockRecentOrders: RecentOrder[] = [
  { id: 'ORD-2026-0006', customer: '用户A', amount: 299.99, time: '2分钟前', status: 'completed' },
  { id: 'ORD-2026-0007', customer: '用户B', amount: 149.99, time: '5分钟前', status: 'paid' },
  { id: 'ORD-2026-0008', customer: '用户C', amount: 499.99, time: '8分钟前', status: 'processing' },
  { id: 'ORD-2026-0009', customer: '用户D', amount: 79.99, time: '12分钟前', status: 'completed' },
  { id: 'ORD-2026-0010', customer: '用户E', amount: 199.99, time: '15分钟前', status: 'pending' },
];

const mockTopLocations: TopLocation[] = [
  { country: '中国', visitors: 5000, percentage: 50 },
  { country: '美国', visitors: 2000, percentage: 20 },
  { country: '日本', visitors: 1000, percentage: 10 },
  { country: '德国', visitors: 800, percentage: 8 },
  { country: '英国', visitors: 700, percentage: 7 },
  { country: '其他', visitors: 500, percentage: 5 },
];

// 模拟API函数
const fetchSalesReport = async (period: string = '30d'): Promise<SalesReport> => {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const days = period === '7d' ? 7 : period === '30d' ? 30 : 90;
  const dailyData = generateDailyData(days);

  const totalSales = dailyData.reduce((sum, d) => sum + d.sales, 0);
  const totalOrders = dailyData.reduce((sum, d) => sum + d.orders, 0);

  return {
    period,
    totalSales,
    totalOrders,
    totalCustomers: 3000,
    averageOrderValue: totalSales / totalOrders,
    conversionRate: 12.5,
    comparison: {
      salesChange: 15.3,
      ordersChange: 8.7,
      customersChange: 12.1,
      aovChange: 5.2,
    },
    dailyData,
    topProducts: mockTopProducts,
    topCategories: mockTopCategories,
  };
};

const fetchCustomerAnalytics = async (): Promise<CustomerAnalytics> => {
  await new Promise((resolve) => setTimeout(resolve, 500));

  return {
    totalCustomers: 3000,
    newCustomers: 450,
    returningCustomers: 2550,
    customerRetentionRate: 85,
    customerLifetimeValue: 1250,
    segments: mockCustomerSegments,
    demographics: {
      ageGroups: [
        { range: '18-24', count: 450, percentage: 15 },
        { range: '25-34', count: 1050, percentage: 35 },
        { range: '35-44', count: 900, percentage: 30 },
        { range: '45-54', count: 450, percentage: 15 },
        { range: '55+', count: 150, percentage: 5 },
      ],
      genders: [
        { gender: '男', count: 1800, percentage: 60 },
        { gender: '女', count: 1140, percentage: 38 },
        { gender: '其他', count: 60, percentage: 2 },
      ],
      locations: [
        { country: '中国', count: 1500, percentage: 50 },
        { country: '美国', count: 600, percentage: 20 },
        { country: '日本', count: 300, percentage: 10 },
        { country: '其他', count: 600, percentage: 20 },
      ],
    },
  };
};

const fetchConversionFunnel = async (): Promise<ConversionFunnel> => {
  await new Promise((resolve) => setTimeout(resolve, 400));

  return {
    stages: mockFunnelStages,
    totalVisitors: 10000,
    totalConversions: 1200,
    overallConversionRate: 12,
  };
};

const fetchRealtimeData = async (): Promise<RealtimeData> => {
  await new Promise((resolve) => setTimeout(resolve, 300));

  const today = new Date();
  const todayStr = today.toISOString().split('T')[0];
  const todayData = generateDailyData(1)[0];

  return {
    activeVisitors: Math.floor(Math.random() * 100) + 50,
    activeCarts: Math.floor(Math.random() * 30) + 10,
    todaySales: todayData.sales,
    todayOrders: todayData.orders,
    recentOrders: mockRecentOrders,
    topLocations: mockTopLocations,
  };
};

// React Query Hooks
export const useSalesReport = (period: string = '30d') => {
  return useQuery({
    queryKey: ['sales-report', period],
    queryFn: () => fetchSalesReport(period),
    staleTime: 5 * 60 * 1000,
  });
};

export const useCustomerAnalytics = () => {
  return useQuery({
    queryKey: ['customer-analytics'],
    queryFn: fetchCustomerAnalytics,
    staleTime: 10 * 60 * 1000,
  });
};

export const useConversionFunnel = () => {
  return useQuery({
    queryKey: ['conversion-funnel'],
    queryFn: fetchConversionFunnel,
    staleTime: 10 * 60 * 1000,
  });
};

export const useRealtimeData = (refetchInterval: number = 5000) => {
  return useQuery({
    queryKey: ['realtime-data'],
    queryFn: fetchRealtimeData,
    refetchInterval,
    staleTime: 0,
  });
};
