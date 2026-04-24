/**
 * 电商工作台类型定义
 * Ecommerce Workbench Type Definitions
 */

// ============================================
// 商品管理类型
// ============================================

export interface Product {
  id: string;
  name: string;
  description: string;
  price: number;
  originalPrice?: number;
  stock: number;
  category: ProductCategory;
  images: string[];
  status: ProductStatus;
  specs: ProductSpec[];
  tags: string[];
  sales: number;
  rating: number;
  reviewCount: number;
  createdAt: string;
  updatedAt: string;
  sku: string;
  weight?: number;
  dimensions?: ProductDimensions;
}

export interface ProductSpec {
  id: string;
  name: string;
  values: SpecValue[];
}

export interface SpecValue {
  id: string;
  value: string;
  priceAdjustment?: number;
  stock: number;
  sku: string;
}

export interface ProductDimensions {
  length: number;
  width: number;
  height: number;
  unit: 'cm' | 'inch';
}

export type ProductStatus = 'active' | 'inactive' | 'draft' | 'out_of_stock';

export interface ProductCategory {
  id: string;
  name: string;
  parentId?: string;
  level: number;
  sortOrder: number;
  icon?: string;
  children?: ProductCategory[];
}

// ============================================
// 订单系统类型
// ============================================

export interface Order {
  id: string;
  orderNo: string;
  customer: Customer;
  items: OrderItem[];
  status: OrderStatus;
  paymentStatus: PaymentStatus;
  shippingStatus: ShippingStatus;
  refundStatus?: RefundStatus;
  amounts: OrderAmounts;
  shippingAddress: ShippingAddress;
  logistics?: LogisticsInfo;
  createdAt: string;
  updatedAt: string;
  paidAt?: string;
  shippedAt?: string;
  deliveredAt?: string;
  completedAt?: string;
  cancelledAt?: string;
  notes?: string;
  source: OrderSource;
}

export interface OrderItem {
  id: string;
  productId: string;
  productName: string;
  productImage: string;
  sku: string;
  specs: Record<string, string>;
  quantity: number;
  unitPrice: number;
  totalPrice: number;
}

export interface Customer {
  id: string;
  name: string;
  email?: string;
  phone?: string;
  avatar?: string;
  level: CustomerLevel;
  tags: string[];
}

export type CustomerLevel = 'normal' | 'vip' | 'svip' | 'vvip';

export interface OrderAmounts {
  subtotal: number;
  discount: number;
  shipping: number;
  tax: number;
  total: number;
}

export interface ShippingAddress {
  name: string;
  phone: string;
  country: string;
  province: string;
  city: string;
  district: string;
  address: string;
  zipCode?: string;
}

export interface LogisticsInfo {
  company: string;
  trackingNo: string;
  trackingUrl?: string;
  status: LogisticsStatus;
  history: LogisticsEvent[];
  estimatedDelivery?: string;
}

export interface LogisticsEvent {
  time: string;
  status: string;
  location?: string;
}

export type OrderStatus =
  | 'pending'
  | 'paid'
  | 'processing'
  | 'shipped'
  | 'delivered'
  | 'completed'
  | 'cancelled'
  | 'refunding';

export type PaymentStatus = 'pending' | 'paid' | 'failed' | 'refunded' | 'partial_refunded';

export type ShippingStatus = 'pending' | 'processing' | 'shipped' | 'delivered' | 'returned';

export type RefundStatus = 'pending' | 'approved' | 'rejected' | 'completed';

export type LogisticsStatus =
  | 'pending'
  | 'picked_up'
  | 'in_transit'
  | 'out_for_delivery'
  | 'delivered'
  | 'failed';

export type OrderSource = 'web' | 'mobile' | 'app' | 'mini_program' | 'offline';

// ============================================
// 店铺管理类型
// ============================================

export interface Store {
  id: string;
  name: string;
  logo: string;
  banner: string;
  description: string;
  theme: StoreTheme;
  settings: StoreSettings;
  pages: StorePage[];
  status: StoreStatus;
  createdAt: string;
  updatedAt: string;
}

export interface StoreTheme {
  id: string;
  name: string;
  description?: string;
  primaryColor: string;
  secondaryColor: string;
  backgroundColor: string;
  textColor: string;
  fontFamily: string;
  isDark: boolean;
}

export interface StoreSettings {
  currency: string;
  language: string;
  timezone: string;
  contactEmail: string;
  contactPhone?: string;
  socialLinks: SocialLinks;
  seo: SEOSettings;
}

export interface SocialLinks {
  facebook?: string;
  twitter?: string;
  instagram?: string;
  youtube?: string;
  telegram?: string;
  discord?: string;
}

export interface SEOSettings {
  title: string;
  description: string;
  keywords: string[];
  favicon?: string;
}

export interface StorePage {
  id: string;
  name: string;
  slug: string;
  type: PageType;
  sections: PageSection[];
  isDefault: boolean;
  isVisible: boolean;
  sortOrder: number;
}

export type PageType = 'home' | 'product' | 'category' | 'about' | 'contact' | 'custom';

export interface PageSection {
  id: string;
  type: SectionType;
  config: SectionConfig;
  sortOrder: number;
  isVisible?: boolean;
  name?: string;
  styles?: SectionStyles;
}

export type SectionType =
  | 'hero'
  | 'banner'
  | 'product_grid'
  | 'product_carousel'
  | 'category_grid'
  | 'text'
  | 'image'
  | 'video'
  | 'testimonials'
  | 'newsletter'
  | 'countdown'
  | 'social'
  | 'custom';

export interface SectionConfig {
  title?: string;
  subtitle?: string;
  content?: string;
  images?: string[];
  products?: string[];
  categories?: string[];
  backgroundColor?: string;
  textColor?: string;
  layout?: 'grid' | 'list' | 'carousel';
  columns?: number;
  rows?: number;
  autoplay?: boolean;
  autoplaySpeed?: number;
  showArrows?: boolean;
  showDots?: boolean;
  link?: string;
  buttonText?: string;
  alignment?: 'left' | 'center' | 'right';
  padding?: 'small' | 'medium' | 'large' | 'none';
  fullWidth?: boolean;
  heroHeight?: 'small' | 'medium' | 'large' | 'fullscreen';
  overlayOpacity?: number;
  showPrice?: boolean;
  showRating?: boolean;
  showAddToCart?: boolean;
  targetDate?: string;
  countdownMessage?: string;
}

export interface SectionStyles {
  marginTop?: number;
  marginBottom?: number;
  paddingTop?: number;
  paddingBottom?: number;
  backgroundImage?: string;
  backgroundSize?: 'cover' | 'contain' | 'auto';
  backgroundPosition?: string;
  borderRadius?: number;
  customCSS?: string;
}

export type LayoutSection = PageSection;

export interface DragItem {
  id: string;
  type: SectionType;
  name: string;
  icon: string;
}

export interface EditorState {
  selectedSectionId: string | null;
  isPreview: boolean;
}

export type StoreStatus = 'active' | 'inactive' | 'suspended';

// ============================================
// 营销工具类型
// ============================================

export interface Coupon {
  id: string;
  code: string;
  name: string;
  description?: string;
  type: CouponType;
  value: number;
  minOrderAmount?: number;
  maxDiscountAmount?: number;
  usageLimit: number;
  usageCount: number;
  usageLimitPerUser?: number;
  startDate: string;
  endDate: string;
  applicableProducts: 'all' | 'specific' | 'exclude';
  productIds?: string[];
  applicableCategories?: string[];
  status: CouponStatus;
  createdAt: string;
}

export type CouponType = 'percentage' | 'fixed_amount' | 'free_shipping' | 'buy_x_get_y';

export type CouponStatus = 'active' | 'inactive' | 'expired' | 'depleted';

export interface Promotion {
  id: string;
  name: string;
  description?: string;
  type: PromotionType;
  rules: PromotionRule;
  startDate: string;
  endDate: string;
  status: PromotionStatus;
  createdAt: string;
}

export type PromotionType = 'flash_sale' | 'bulk_discount' | 'bundle' | 'tiered_pricing';

export interface PromotionRule {
  discountType: 'percentage' | 'fixed_amount';
  discountValue: number;
  minQuantity?: number;
  maxQuantity?: number;
  buyQuantity?: number;
  getQuantity?: number;
  tiers?: PricingTier[];
}

export interface PricingTier {
  minAmount: number;
  discount: number;
}

export type PromotionStatus = 'upcoming' | 'active' | 'ended' | 'cancelled';

export interface MembershipLevel {
  id: string;
  name: string;
  level: number;
  icon: string;
  color: string;
  benefits: MembershipBenefit[];
  upgradeThreshold: number;
  maintainThreshold: number;
}

export interface MembershipBenefit {
  type: BenefitType;
  name: string;
  description: string;
  value: number | string;
}

export type BenefitType =
  | 'discount'
  | 'points_multiplier'
  | 'free_shipping'
  | 'exclusive_access'
  | 'birthday_gift'
  | 'priority_support';

// ============================================
// 数据分析类型
// ============================================

export interface SalesReport {
  period: string;
  totalSales: number;
  totalOrders: number;
  totalCustomers: number;
  averageOrderValue: number;
  conversionRate: number;
  comparison: ComparisonData;
  dailyData: DailySalesData[];
  topProducts: TopProduct[];
  topCategories: TopCategory[];
}

export interface ComparisonData {
  salesChange: number;
  ordersChange: number;
  customersChange: number;
  aovChange: number;
}

export interface DailySalesData {
  date: string;
  sales: number;
  orders: number;
  visitors: number;
}

export interface TopProduct {
  productId: string;
  productName: string;
  sales: number;
  quantity: number;
  revenue: number;
}

export interface TopCategory {
  categoryId: string;
  categoryName: string;
  sales: number;
  percentage: number;
}

export interface CustomerAnalytics {
  totalCustomers: number;
  newCustomers: number;
  returningCustomers: number;
  customerRetentionRate: number;
  customerLifetimeValue: number;
  segments: CustomerSegment[];
  demographics: CustomerDemographics;
}

export interface CustomerSegment {
  name: string;
  count: number;
  percentage: number;
  avgOrderValue: number;
}

export interface CustomerDemographics {
  ageGroups: AgeGroup[];
  genders: GenderDistribution[];
  locations: LocationDistribution[];
}

export interface AgeGroup {
  range: string;
  count: number;
  percentage: number;
}

export interface GenderDistribution {
  gender: string;
  count: number;
  percentage: number;
}

export interface LocationDistribution {
  country: string;
  count: number;
  percentage: number;
}

export interface ConversionFunnel {
  stages: FunnelStage[];
  totalVisitors: number;
  totalConversions: number;
  overallConversionRate: number;
}

export interface FunnelStage {
  name: string;
  visitors: number;
  conversions: number;
  dropOff: number;
  conversionRate: number;
}

export interface RealtimeData {
  activeVisitors: number;
  activeCarts: number;
  todaySales: number;
  todayOrders: number;
  recentOrders: RecentOrder[];
  topLocations: TopLocation[];
}

export interface RecentOrder {
  id: string;
  customer: string;
  amount: number;
  time: string;
  status: OrderStatus;
}

export interface TopLocation {
  country: string;
  visitors: number;
  percentage: number;
}

// ============================================
// 支付系统类型
// ============================================

export interface PaymentMethod {
  id: string;
  type: PaymentMethodType;
  name: string;
  icon: string;
  description?: string;
  isEnabled: boolean;
  isDefault: boolean;
  config: PaymentConfig;
  supportedCurrencies: string[];
}

export type PaymentMethodType =
  | 'credit_card'
  | 'debit_card'
  | 'paypal'
  | 'stripe'
  | 'crypto'
  | 'bank_transfer'
  | 'alipay'
  | 'wechat_pay';

export interface PaymentConfig {
  apiKey?: string;
  secretKey?: string;
  webhookUrl?: string;
  sandboxMode?: boolean;
  additionalConfig?: Record<string, any>;
}

export interface CryptoPayment {
  id: string;
  orderId: string;
  currency: string;
  amount: number;
  address: string;
  qrCode: string;
  expiresAt: string;
  status: CryptoPaymentStatus;
  txHash?: string;
  confirmations?: number;
}

export type CryptoPaymentStatus = 'pending' | 'confirming' | 'confirmed' | 'expired' | 'failed';

export interface Invoice {
  id: string;
  invoiceNo: string;
  orderId: string;
  customer: Customer;
  items: InvoiceItem[];
  amounts: OrderAmounts;
  issueDate: string;
  dueDate: string;
  status: InvoiceStatus;
  type: InvoiceType;
  pdfUrl?: string;
}

export interface InvoiceItem {
  name: string;
  description?: string;
  quantity: number;
  unitPrice: number;
  totalPrice: number;
  taxRate: number;
  taxAmount: number;
}

export type InvoiceStatus = 'draft' | 'sent' | 'paid' | 'overdue' | 'cancelled';

export type InvoiceType = 'standard' | 'proforma' | 'credit_note';

// ============================================
// 工作台状态类型
// ============================================

export interface EcommerceWorkbenchState {
  // 当前视图
  currentView: EcommerceView;
  // 选中的项目
  selectedStoreId: string | null;
  selectedProductId: string | null;
  selectedOrderId: string | null;
  // 过滤器
  productFilters: ProductFilters;
  orderFilters: OrderFilters;
  // 加载状态
  isLoading: boolean;
  // 错误信息
  error: string | null;
}

export type EcommerceView =
  | 'dashboard'
  | 'products'
  | 'orders'
  | 'store'
  | 'marketing'
  | 'analytics'
  | 'payment'
  | 'federated'
  | 'settings';

export interface ProductFilters {
  search?: string;
  category?: string;
  status?: ProductStatus;
  minPrice?: number;
  maxPrice?: number;
  sortBy?: 'name' | 'price' | 'sales' | 'created';
  sortOrder?: 'asc' | 'desc';
}

export interface OrderFilters {
  search?: string;
  status?: OrderStatus;
  paymentStatus?: PaymentStatus;
  shippingStatus?: ShippingStatus;
  dateFrom?: string;
  dateTo?: string;
  minAmount?: number;
  maxAmount?: number;
}

// ============================================
// API 响应类型
// ============================================

export interface ApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
  pagination?: PaginationInfo;
}

export interface PaginationInfo {
  page: number;
  pageSize: number;
  total: number;
  totalPages: number;
}

export interface ApiError {
  code: string;
  message: string;
  details?: Record<string, string[]>;
}

// Re-export cart types (excluding names that conflict with local definitions)
export type {
  CartItem,
  CartCoupon,
  ShippingMethod,
  CartSummary,
  CheckoutFormData,
  PaymentConfirmation,
  TokenPaymentInfo,
  CartError,
  StockCheckResult,
} from './cart';

// Re-export federated learning + C2M types
export * from './federated';
