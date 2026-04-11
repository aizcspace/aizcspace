import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import type { Product, ProductFilters, ApiResponse, PaginationInfo } from '../types';

const API_BASE = '/api/ecommerce';

// 模拟API调用 - 实际项目中替换为真实API
const mockProducts: Product[] = [
  {
    id: '1',
    name: 'AI智能助手订阅服务',
    description: '基于GPT-4的高级AI助手，支持多轮对话和任务自动化',
    price: 29.99,
    originalPrice: 39.99,
    stock: 999,
    category: { id: '1', name: 'AI服务', level: 1, sortOrder: 1 },
    images: ['https://picsum.photos/400/400?random=1'],
    status: 'active',
    specs: [
      {
        id: '1',
        name: '套餐类型',
        values: [
          { id: '1-1', value: '基础版', priceAdjustment: 0, stock: 100, sku: 'AI-BASIC' },
          { id: '1-2', value: '专业版', priceAdjustment: 20, stock: 100, sku: 'AI-PRO' },
          { id: '1-3', value: '企业版', priceAdjustment: 50, stock: 50, sku: 'AI-ENT' },
        ],
      },
    ],
    tags: ['AI', '订阅', '热门'],
    sales: 1234,
    rating: 4.8,
    reviewCount: 256,
    createdAt: '2026-01-15T10:00:00Z',
    updatedAt: '2026-03-28T08:30:00Z',
    sku: 'AI-001',
  },
  {
    id: '2',
    name: '智能数据分析工具包',
    description: '企业级数据分析解决方案，支持可视化报表和实时监控',
    price: 199.99,
    stock: 50,
    category: { id: '2', name: '数据工具', level: 1, sortOrder: 2 },
    images: ['https://picsum.photos/400/400?random=2'],
    status: 'active',
    specs: [],
    tags: ['数据', '企业', '分析'],
    sales: 567,
    rating: 4.6,
    reviewCount: 128,
    createdAt: '2026-02-01T14:00:00Z',
    updatedAt: '2026-03-25T16:00:00Z',
    sku: 'DATA-001',
  },
  {
    id: '3',
    name: '区块链开发课程',
    description: '从零开始学习区块链开发，包含智能合约和DApp实战',
    price: 149.99,
    originalPrice: 199.99,
    stock: 100,
    category: { id: '3', name: '教育课程', level: 1, sortOrder: 3 },
    images: ['https://picsum.photos/400/400?random=3'],
    status: 'active',
    specs: [
      {
        id: '2',
        name: '课程等级',
        values: [
          { id: '2-1', value: '初级', priceAdjustment: 0, stock: 50, sku: 'BC-BEGIN' },
          { id: '2-2', value: '中级', priceAdjustment: 30, stock: 30, sku: 'BC-INTER' },
          { id: '2-3', value: '高级', priceAdjustment: 80, stock: 20, sku: 'BC-ADV' },
        ],
      },
    ],
    tags: ['区块链', '课程', '认证'],
    sales: 890,
    rating: 4.9,
    reviewCount: 312,
    createdAt: '2026-01-20T09:00:00Z',
    updatedAt: '2026-03-27T11:00:00Z',
    sku: 'EDU-001',
  },
  {
    id: '4',
    name: '云服务器托管服务',
    description: '高性能云服务器托管，99.99%可用性保证',
    price: 49.99,
    stock: 200,
    category: { id: '4', name: '云服务', level: 1, sortOrder: 4 },
    images: ['https://picsum.photos/400/400?random=4'],
    status: 'active',
    specs: [
      {
        id: '3',
        name: '配置',
        values: [
          { id: '3-1', value: '2核4G', priceAdjustment: 0, stock: 100, sku: 'CLOUD-2C4G' },
          { id: '3-2', value: '4核8G', priceAdjustment: 30, stock: 80, sku: 'CLOUD-4C8G' },
          { id: '3-3', value: '8核16G', priceAdjustment: 80, stock: 20, sku: 'CLOUD-8C16G' },
        ],
      },
    ],
    tags: ['云服务器', '托管', '企业'],
    sales: 345,
    rating: 4.7,
    reviewCount: 89,
    createdAt: '2026-02-10T11:00:00Z',
    updatedAt: '2026-03-26T13:00:00Z',
    sku: 'CLOUD-001',
  },
  {
    id: '5',
    name: '企业安全解决方案',
    description: '全方位企业安全防护，包含防火墙、入侵检测和数据加密',
    price: 499.99,
    stock: 0,
    category: { id: '5', name: '安全服务', level: 1, sortOrder: 5 },
    images: ['https://picsum.photos/400/400?random=5'],
    status: 'out_of_stock',
    specs: [],
    tags: ['安全', '企业', '防护'],
    sales: 123,
    rating: 4.9,
    reviewCount: 45,
    createdAt: '2026-01-25T15:00:00Z',
    updatedAt: '2026-03-20T10:00:00Z',
    sku: 'SEC-001',
  },
];

// 模拟API函数
const fetchProducts = async (
  filters: ProductFilters,
  page: number = 1,
  pageSize: number = 10
): Promise<{ products: Product[]; pagination: PaginationInfo }> => {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 500));

  let filteredProducts = [...mockProducts];

  // 应用过滤器
  if (filters.search) {
    const searchLower = filters.search.toLowerCase();
    filteredProducts = filteredProducts.filter(
      (p) =>
        p.name.toLowerCase().includes(searchLower) ||
        p.description.toLowerCase().includes(searchLower)
    );
  }

  if (filters.category) {
    filteredProducts = filteredProducts.filter(
      (p) => p.category.id === filters.category
    );
  }

  if (filters.status) {
    filteredProducts = filteredProducts.filter((p) => p.status === filters.status);
  }

  if (filters.minPrice !== undefined) {
    filteredProducts = filteredProducts.filter((p) => p.price >= filters.minPrice!);
  }

  if (filters.maxPrice !== undefined) {
    filteredProducts = filteredProducts.filter((p) => p.price <= filters.maxPrice!);
  }

  // 排序
  if (filters.sortBy) {
    filteredProducts.sort((a, b) => {
      let comparison = 0;
      switch (filters.sortBy) {
        case 'name':
          comparison = a.name.localeCompare(b.name);
          break;
        case 'price':
          comparison = a.price - b.price;
          break;
        case 'sales':
          comparison = a.sales - b.sales;
          break;
        case 'created':
          comparison =
            new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime();
          break;
      }
      return filters.sortOrder === 'desc' ? -comparison : comparison;
    });
  }

  // 分页
  const total = filteredProducts.length;
  const totalPages = Math.ceil(total / pageSize);
  const startIndex = (page - 1) * pageSize;
  const paginatedProducts = filteredProducts.slice(startIndex, startIndex + pageSize);

  return {
    products: paginatedProducts,
    pagination: {
      page,
      pageSize,
      total,
      totalPages,
    },
  };
};

const fetchProductById = async (id: string): Promise<Product | null> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockProducts.find((p) => p.id === id) || null;
};

const createProduct = async (product: Omit<Product, 'id' | 'createdAt' | 'updatedAt'>): Promise<Product> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const newProduct: Product = {
    ...product,
    id: Date.now().toString(),
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  };
  mockProducts.push(newProduct);
  return newProduct;
};

const updateProduct = async (id: string, data: Partial<Product>): Promise<Product> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockProducts.findIndex((p) => p.id === id);
  if (index === -1) {
    throw new Error('Product not found');
  }
  mockProducts[index] = {
    ...mockProducts[index],
    ...data,
    updatedAt: new Date().toISOString(),
  };
  return mockProducts[index];
};

const deleteProduct = async (id: string): Promise<void> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const index = mockProducts.findIndex((p) => p.id === id);
  if (index !== -1) {
    mockProducts.splice(index, 1);
  }
};

// React Query Hooks
export const useProducts = (filters: ProductFilters, page: number = 1, pageSize: number = 10) => {
  return useQuery({
    queryKey: ['products', filters, page, pageSize],
    queryFn: () => fetchProducts(filters, page, pageSize),
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
};

export const useProduct = (id: string | null) => {
  return useQuery({
    queryKey: ['product', id],
    queryFn: () => fetchProductById(id!),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
};

export const useCreateProduct = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: createProduct,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['products'] });
      toast({
        title: '商品创建成功',
        description: '新商品已成功添加到您的店铺',
      });
    },
    onError: (error) => {
      toast({
        title: '商品创建失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdateProduct = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Product> }) =>
      updateProduct(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['products'] });
      queryClient.invalidateQueries({ queryKey: ['product', variables.id] });
      toast({
        title: '商品更新成功',
        description: '商品信息已更新',
      });
    },
    onError: (error) => {
      toast({
        title: '商品更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useDeleteProduct = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['products'] });
      toast({
        title: '商品删除成功',
        description: '商品已从您的店铺移除',
      });
    },
    onError: (error) => {
      toast({
        title: '商品删除失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};
