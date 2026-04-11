/**
 * 购物车状态管理
 * Shopping Cart Store
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type { CartItem, ShippingAddress, PaymentMethod } from '../types/cart';

interface CartState {
  // 购物车数据
  items: CartItem[];
  shippingAddress: ShippingAddress | null;
  paymentMethod: PaymentMethod | null;
  couponCode: string | null;
  discount: number;

  // 计算属性
  subtotal: number;
  shippingCost: number;
  tax: number;
  total: number;
  itemCount: number;

  // 加载状态
  isLoading: boolean;
  error: string | null;

  // 动作 - 购物车
  addItem: (item: CartItem) => void;
  removeItem: (productId: string, sku?: string) => void;
  updateQuantity: (productId: string, quantity: number, sku?: string) => void;
  updateItemSpec: (productId: string, sku: string, newSku: string, newSpecs: Record<string, string>) => void;
  clearCart: () => void;

  // 动作 - 结算
  setShippingAddress: (address: ShippingAddress) => void;
  setPaymentMethod: (method: PaymentMethod) => void;
  setCouponCode: (code: string | null) => void;
  setDiscount: (discount: number) => void;

  // 动作 - 计算
  calculateTotals: () => void;

  // 动作 - 状态
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;

  // 动作 - 持久化
  saveForLater: (productId: string, sku?: string) => void;
  moveToCart: (productId: string, sku?: string) => void;
}

const calculateSubtotal = (items: CartItem[]): number => {
  return items
    .filter(item => !item.savedForLater)
    .reduce((sum, item) => sum + item.price * item.quantity, 0);
};

const calculateItemCount = (items: CartItem[]): number => {
  return items
    .filter(item => !item.savedForLater)
    .reduce((sum, item) => sum + item.quantity, 0);
};

const calculateShipping = (subtotal: number): number => {
  // 满299免运费
  return subtotal >= 299 ? 0 : 15;
};

const calculateTax = (subtotal: number): number => {
  // 税率 8%
  return Math.round(subtotal * 0.08 * 100) / 100;
};

export const useCartStore = create<CartState>()(
  devtools(
    persist(
      (set, get) => ({
        // 初始状态
        items: [],
        shippingAddress: null,
        paymentMethod: null,
        couponCode: null,
        discount: 0,
        subtotal: 0,
        shippingCost: 0,
        tax: 0,
        total: 0,
        itemCount: 0,
        isLoading: false,
        error: null,

        // 添加商品到购物车
        addItem: (newItem) => {
          set((state) => {
            const existingItemIndex = state.items.findIndex(
              (item) =>
                item.productId === newItem.productId &&
                item.sku === newItem.sku &&
                !item.savedForLater
            );

            let newItems;
            if (existingItemIndex >= 0) {
              // 更新现有商品数量
              newItems = [...state.items];
              newItems[existingItemIndex] = {
                ...newItems[existingItemIndex],
                quantity: newItems[existingItemIndex].quantity + newItem.quantity,
              };
            } else {
              // 添加新商品
              newItems = [...state.items, { ...newItem, addedAt: new Date().toISOString() }];
            }

            const subtotal = calculateSubtotal(newItems);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);
            const discount = state.discount;

            return {
              items: newItems,
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - discount,
              itemCount: calculateItemCount(newItems),
            };
          });
        },

        // 从购物车移除商品
        removeItem: (productId, sku) => {
          set((state) => {
            const newItems = state.items.filter(
              (item) =>
                !(item.productId === productId && (!sku || item.sku === sku))
            );

            const subtotal = calculateSubtotal(newItems);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);

            return {
              items: newItems,
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - state.discount,
              itemCount: calculateItemCount(newItems),
            };
          });
        },

        // 更新商品数量
        updateQuantity: (productId, quantity, sku) => {
          set((state) => {
            if (quantity <= 0) {
              const newItems = state.items.filter(
                (item) =>
                  !(item.productId === productId && (!sku || item.sku === sku))
              );
              const subtotal = calculateSubtotal(newItems);
              const shippingCost = calculateShipping(subtotal);
              const tax = calculateTax(subtotal);

              return {
                items: newItems,
                subtotal,
                shippingCost,
                tax,
                total: subtotal + shippingCost + tax - state.discount,
                itemCount: calculateItemCount(newItems),
              };
            }

            const newItems = state.items.map((item) =>
              item.productId === productId && (!sku || item.sku === sku)
                ? { ...item, quantity }
                : item
            );

            const subtotal = calculateSubtotal(newItems);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);

            return {
              items: newItems,
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - state.discount,
              itemCount: calculateItemCount(newItems),
            };
          });
        },

        // 更新商品规格
        updateItemSpec: (productId, sku, newSku, newSpecs) => {
          set((state) => {
            const newItems = state.items.map((item) =>
              item.productId === productId && item.sku === sku
                ? { ...item, sku: newSku, specs: newSpecs }
                : item
            );

            return { items: newItems };
          });
        },

        // 清空购物车
        clearCart: () => {
          set({
            items: [],
            subtotal: 0,
            shippingCost: 0,
            tax: 0,
            total: 0,
            itemCount: 0,
            discount: 0,
            couponCode: null,
          });
        },

        // 设置收货地址
        setShippingAddress: (address) => {
          set({ shippingAddress: address });
        },

        // 设置支付方式
        setPaymentMethod: (method) => {
          set({ paymentMethod: method });
        },

        // 设置优惠券
        setCouponCode: (code) => {
          set({ couponCode: code });
        },

        // 设置折扣金额
        setDiscount: (discount) => {
          set((state) => ({
            discount,
            total: state.subtotal + state.shippingCost + state.tax - discount,
          }));
        },

        // 计算总价
        calculateTotals: () => {
          set((state) => {
            const subtotal = calculateSubtotal(state.items);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);

            return {
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - state.discount,
              itemCount: calculateItemCount(state.items),
            };
          });
        },

        // 设置加载状态
        setLoading: (loading) => {
          set({ isLoading: loading });
        },

        // 设置错误信息
        setError: (error) => {
          set({ error });
        },

        // 保存到稍后购买
        saveForLater: (productId, sku) => {
          set((state) => {
            const newItems = state.items.map((item) =>
              item.productId === productId && (!sku || item.sku === sku)
                ? { ...item, savedForLater: true }
                : item
            );

            const subtotal = calculateSubtotal(newItems);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);

            return {
              items: newItems,
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - state.discount,
              itemCount: calculateItemCount(newItems),
            };
          });
        },

        // 移回购物车
        moveToCart: (productId, sku) => {
          set((state) => {
            const newItems = state.items.map((item) =>
              item.productId === productId && (!sku || item.sku === sku)
                ? { ...item, savedForLater: false }
                : item
            );

            const subtotal = calculateSubtotal(newItems);
            const shippingCost = calculateShipping(subtotal);
            const tax = calculateTax(subtotal);

            return {
              items: newItems,
              subtotal,
              shippingCost,
              tax,
              total: subtotal + shippingCost + tax - state.discount,
              itemCount: calculateItemCount(newItems),
            };
          });
        },
      }),
      {
        name: 'ecommerce-cart',
        partialize: (state) => ({
          items: state.items,
          shippingAddress: state.shippingAddress,
          paymentMethod: state.paymentMethod,
          couponCode: state.couponCode,
          discount: state.discount,
        }),
      }
    ),
    { name: 'CartStore' }
  )
);
