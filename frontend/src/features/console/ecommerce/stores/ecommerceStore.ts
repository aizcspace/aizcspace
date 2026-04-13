import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  EcommerceWorkbenchState,
  EcommerceView,
  ProductFilters,
  OrderFilters,
} from '../types';

interface EcommerceStore extends EcommerceWorkbenchState {
  // 动作 - 视图
  setCurrentView: (view: EcommerceView) => void;

  // 动作 - 选择
  setSelectedStoreId: (id: string | null) => void;
  setSelectedProductId: (id: string | null) => void;
  setSelectedOrderId: (id: string | null) => void;

  // 动作 - 过滤器
  setProductFilters: (filters: Partial<ProductFilters>) => void;
  resetProductFilters: () => void;
  setOrderFilters: (filters: Partial<OrderFilters>) => void;
  resetOrderFilters: () => void;
}

const initialProductFilters: ProductFilters = {
  sortBy: 'created',
  sortOrder: 'desc',
};

const initialOrderFilters: OrderFilters = {};

export const useEcommerceStore = create<EcommerceStore>()(
  devtools(
    persist(
      (set) => ({
        // 初始状态 - 仅保留客户端 UI 状态
        currentView: 'dashboard',
        selectedStoreId: null,
        selectedProductId: null,
        selectedOrderId: null,
        productFilters: initialProductFilters,
        orderFilters: initialOrderFilters,
        isLoading: false,
        error: null,

        // 视图
        setCurrentView: (view) => set({ currentView: view }),

        // 选择
        setSelectedStoreId: (id) => set({ selectedStoreId: id }),
        setSelectedProductId: (id) => set({ selectedProductId: id }),
        setSelectedOrderId: (id) => set({ selectedOrderId: id }),

        // 过滤器
        setProductFilters: (filters) =>
          set((state) => ({
            productFilters: { ...state.productFilters, ...filters },
          })),
        resetProductFilters: () => set({ productFilters: initialProductFilters }),
        setOrderFilters: (filters) =>
          set((state) => ({
            orderFilters: { ...state.orderFilters, ...filters },
          })),
        resetOrderFilters: () => set({ orderFilters: initialOrderFilters }),
      }),
      {
        name: 'ecommerce-store',
        partialize: (state) => ({
          currentView: state.currentView,
          selectedStoreId: state.selectedStoreId,
          productFilters: state.productFilters,
          orderFilters: state.orderFilters,
        }),
      }
    ),
    { name: 'EcommerceStore' }
  )
);
