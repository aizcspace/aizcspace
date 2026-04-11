import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  EcommerceWorkbenchState,
  EcommerceView,
  ProductFilters,
  OrderFilters,
  Product,
  Order,
  Store,
  Coupon,
  Promotion,
  MembershipLevel,
  SalesReport,
  CustomerAnalytics,
  ConversionFunnel,
  RealtimeData,
  PaymentMethod,
} from '../types';

interface EcommerceStore extends EcommerceWorkbenchState {
  // 数据
  stores: Store[];
  products: Product[];
  orders: Order[];
  coupons: Coupon[];
  promotions: Promotion[];
  membershipLevels: MembershipLevel[];
  salesReport: SalesReport | null;
  customerAnalytics: CustomerAnalytics | null;
  conversionFunnel: ConversionFunnel | null;
  realtimeData: RealtimeData | null;
  paymentMethods: PaymentMethod[];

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

  // 动作 - 数据
  setStores: (stores: Store[]) => void;
  addStore: (store: Store) => void;
  updateStore: (id: string, data: Partial<Store>) => void;
  removeStore: (id: string) => void;

  setProducts: (products: Product[]) => void;
  addProduct: (product: Product) => void;
  updateProduct: (id: string, data: Partial<Product>) => void;
  removeProduct: (id: string) => void;

  setOrders: (orders: Order[]) => void;
  addOrder: (order: Order) => void;
  updateOrder: (id: string, data: Partial<Order>) => void;

  setCoupons: (coupons: Coupon[]) => void;
  addCoupon: (coupon: Coupon) => void;
  updateCoupon: (id: string, data: Partial<Coupon>) => void;
  removeCoupon: (id: string) => void;

  setPromotions: (promotions: Promotion[]) => void;
  addPromotion: (promotion: Promotion) => void;
  updatePromotion: (id: string, data: Partial<Promotion>) => void;
  removePromotion: (id: string) => void;

  setPaymentMethods: (methods: PaymentMethod[]) => void;
  updatePaymentMethod: (id: string, data: Partial<PaymentMethod>) => void;

  // 动作 - 分析数据
  setSalesReport: (report: SalesReport) => void;
  setCustomerAnalytics: (analytics: CustomerAnalytics) => void;
  setConversionFunnel: (funnel: ConversionFunnel) => void;
  setRealtimeData: (data: RealtimeData) => void;

  // 动作 - 加载状态
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

const initialProductFilters: ProductFilters = {
  sortBy: 'created',
  sortOrder: 'desc',
};

const initialOrderFilters: OrderFilters = {};

export const useEcommerceStore = create<EcommerceStore>()(
  devtools(
    persist(
      (set, get) => ({
        // 初始状态
        currentView: 'dashboard',
        selectedStoreId: null,
        selectedProductId: null,
        selectedOrderId: null,
        productFilters: initialProductFilters,
        orderFilters: initialOrderFilters,
        isLoading: false,
        error: null,

        // 数据初始值
        stores: [],
        products: [],
        orders: [],
        coupons: [],
        promotions: [],
        membershipLevels: [],
        salesReport: null,
        customerAnalytics: null,
        conversionFunnel: null,
        realtimeData: null,
        paymentMethods: [],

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

        // 店铺
        setStores: (stores) => set({ stores }),
        addStore: (store) =>
          set((state) => ({ stores: [...state.stores, store] })),
        updateStore: (id, data) =>
          set((state) => ({
            stores: state.stores.map((s) =>
              s.id === id ? { ...s, ...data } : s
            ),
          })),
        removeStore: (id) =>
          set((state) => ({
            stores: state.stores.filter((s) => s.id !== id),
          })),

        // 商品
        setProducts: (products) => set({ products }),
        addProduct: (product) =>
          set((state) => ({ products: [...state.products, product] })),
        updateProduct: (id, data) =>
          set((state) => ({
            products: state.products.map((p) =>
              p.id === id ? { ...p, ...data } : p
            ),
          })),
        removeProduct: (id) =>
          set((state) => ({
            products: state.products.filter((p) => p.id !== id),
          })),

        // 订单
        setOrders: (orders) => set({ orders }),
        addOrder: (order) =>
          set((state) => ({ orders: [...state.orders, order] })),
        updateOrder: (id, data) =>
          set((state) => ({
            orders: state.orders.map((o) =>
              o.id === id ? { ...o, ...data } : o
            ),
          })),

        // 优惠券
        setCoupons: (coupons) => set({ coupons }),
        addCoupon: (coupon) =>
          set((state) => ({ coupons: [...state.coupons, coupon] })),
        updateCoupon: (id, data) =>
          set((state) => ({
            coupons: state.coupons.map((c) =>
              c.id === id ? { ...c, ...data } : c
            ),
          })),
        removeCoupon: (id) =>
          set((state) => ({
            coupons: state.coupons.filter((c) => c.id !== id),
          })),

        // 促销活动
        setPromotions: (promotions) => set({ promotions }),
        addPromotion: (promotion) =>
          set((state) => ({ promotions: [...state.promotions, promotion] })),
        updatePromotion: (id, data) =>
          set((state) => ({
            promotions: state.promotions.map((p) =>
              p.id === id ? { ...p, ...data } : p
            ),
          })),
        removePromotion: (id) =>
          set((state) => ({
            promotions: state.promotions.filter((p) => p.id !== id),
          })),

        // 支付方式
        setPaymentMethods: (methods) => set({ paymentMethods: methods }),
        updatePaymentMethod: (id, data) =>
          set((state) => ({
            paymentMethods: state.paymentMethods.map((m) =>
              m.id === id ? { ...m, ...data } : m
            ),
          })),

        // 分析数据
        setSalesReport: (report) => set({ salesReport: report }),
        setCustomerAnalytics: (analytics) =>
          set({ customerAnalytics: analytics }),
        setConversionFunnel: (funnel) => set({ conversionFunnel: funnel }),
        setRealtimeData: (data) => set({ realtimeData: data }),

        // 加载状态
        setLoading: (loading) => set({ isLoading: loading }),
        setError: (error) => set({ error }),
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
