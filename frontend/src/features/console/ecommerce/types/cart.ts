/**
 * 购物车类型定义
 * Cart Type Definitions
 */

// 购物车项
export interface CartItem {
  id: string;
  productId: string;
  name: string;
  description?: string;
  price: number;
  originalPrice?: number;
  quantity: number;
  image: string;
  sku: string;
  specs: Record<string, string>;
  stock: number;
  category?: string;
  tags?: string[];
  addedAt: string;
  savedForLater?: boolean;
  selected?: boolean;
}

// 收货地址
export interface ShippingAddress {
  id: string;
  name: string;
  phone: string;
  country: string;
  province: string;
  city: string;
  district: string;
  address: string;
  zipCode?: string;
  isDefault: boolean;
  label?: 'home' | 'work' | 'other';
}

// 支付方式
export interface PaymentMethod {
  id: string;
  type: 'credit_card' | 'debit_card' | 'paypal' | 'crypto' | 'bank_transfer' | 'alipay' | 'wechat_pay' | 'aizc_token' | 'ait_token';
  name: string;
  icon: string;
  last4?: string;
  expiryMonth?: string;
  expiryYear?: string;
  brand?: string;
  isDefault: boolean;
  config?: Record<string, any>;
}

// 优惠券
export interface CartCoupon {
  id: string;
  code: string;
  name: string;
  description?: string;
  type: 'percentage' | 'fixed_amount' | 'free_shipping';
  value: number;
  minOrderAmount?: number;
  maxDiscountAmount?: number;
  valid: boolean;
  errorMessage?: string;
}

// 配送方式
export interface ShippingMethod {
  id: string;
  name: string;
  description?: string;
  cost: number;
  estimatedDays: string;
  trackingAvailable: boolean;
  provider: string;
}

// 购物车摘要
export interface CartSummary {
  subtotal: number;
  discount: number;
  shippingCost: number;
  tax: number;
  total: number;
  itemCount: number;
  currency: string;
}

// 结账表单数据
export interface CheckoutFormData {
  shippingAddress: ShippingAddress;
  billingAddress?: ShippingAddress;
  useSameAddress: boolean;
  paymentMethod: PaymentMethod;
  shippingMethod: ShippingMethod;
  couponCode?: string;
  notes?: string;
}

// 支付确认信息
export interface PaymentConfirmation {
  orderId: string;
  orderNo: string;
  paymentId: string;
  amount: number;
  currency: string;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  method: string;
  transactionId?: string;
  paidAt?: string;
  receiptUrl?: string;
}

// 代币支付信息
export interface TokenPaymentInfo {
  type: 'AIZC' | 'AIT';
  amount: number;
  tokenPrice: number; // 代币单价（美元）
  totalUsd: number;
  walletAddress: string;
  expiresAt: string;
  qrCode?: string;
}

// 购物车错误
export interface CartError {
  code: string;
  message: string;
  productId?: string;
  field?: string;
}

// 库存检查结果
export interface StockCheckResult {
  productId: string;
  sku: string;
  available: boolean;
  requested: number;
  availableStock: number;
  message?: string;
}
