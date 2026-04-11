/**
 * 店铺管理类型定义
 * Store Management Type Definitions
 */

// ============================================
// 店铺装修类型
// ============================================

export interface StoreTheme {
  id: string;
  name: string;
  description?: string;
  previewImage: string;
  primaryColor: string;
  secondaryColor: string;
  backgroundColor: string;
  textColor: string;
  accentColor: string;
  fontFamily: string;
  isDark: boolean;
  isCustom: boolean;
}

export interface StoreLayout {
  id: string;
  name: string;
  type: 'grid' | 'list' | 'masonry' | 'custom';
  sections: LayoutSection[];
  settings: LayoutSettings;
}

export interface LayoutSection {
  id: string;
  type: SectionType;
  name: string;
  config: SectionConfig;
  styles: SectionStyles;
  sortOrder: number;
  isVisible: boolean;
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
  | 'features'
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
  layout?: 'grid' | 'list' | 'carousel' | 'masonry';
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
  // Hero section specific
  heroHeight?: 'small' | 'medium' | 'large' | 'fullscreen';
  overlayOpacity?: number;
  // Product grid specific
  showPrice?: boolean;
  showRating?: boolean;
  showAddToCart?: boolean;
  // Countdown specific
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

export interface LayoutSettings {
  maxWidth?: 'small' | 'medium' | 'large' | 'full';
  containerPadding?: 'small' | 'medium' | 'large';
  gap?: 'small' | 'medium' | 'large';
  animation?: 'none' | 'fade' | 'slide' | 'scale';
}

// ============================================
// 页面管理类型
// ============================================

export interface StorePage {
  id: string;
  name: string;
  slug: string;
  type: PageType;
  title: string;
  metaDescription?: string;
  sections: PageSection[];
  isDefault: boolean;
  isVisible: boolean;
  sortOrder: number;
  createdAt: string;
  updatedAt: string;
}

export type PageType = 'home' | 'product' | 'category' | 'about' | 'contact' | 'custom' | 'blog' | 'faq';

export interface PageSection {
  id: string;
  type: SectionType;
  config: SectionConfig;
  styles: SectionStyles;
  sortOrder: number;
}

export interface PageTemplate {
  id: string;
  name: string;
  description?: string;
  type: PageType;
  previewImage?: string;
  sections: PageSection[];
  isSystem: boolean;
}

// ============================================
// 导航配置类型
// ============================================

export interface NavigationConfig {
  header: HeaderNavigation;
  footer: FooterNavigation;
  sidebar?: SidebarNavigation;
  breadcrumbs: BreadcrumbConfig;
}

export interface HeaderNavigation {
  id: string;
  items: NavItem[];
  layout: 'horizontal' | 'vertical' | 'mega';
  sticky: boolean;
  transparent: boolean;
  showSearch: boolean;
  showCart: boolean;
  showUser: boolean;
  logoPosition: 'left' | 'center';
}

export interface NavItem {
  id: string;
  label: string;
  type: 'link' | 'dropdown' | 'mega' | 'divider';
  url?: string;
  icon?: string;
  children?: NavItem[];
  target?: '_self' | '_blank';
  isVisible: boolean;
  sortOrder: number;
  badge?: string;
  highlight?: boolean;
}

export interface FooterNavigation {
  id: string;
  columns: FooterColumn[];
  bottomLinks: NavItem[];
  showNewsletter: boolean;
  showSocial: boolean;
  copyright?: string;
}

export interface FooterColumn {
  id: string;
  title: string;
  links: NavItem[];
}

export interface SidebarNavigation {
  id: string;
  items: NavItem[];
  showCategories: boolean;
  showFilters: boolean;
}

export interface BreadcrumbConfig {
  enabled: boolean;
  showHome: boolean;
  separator: 'slash' | 'arrow' | 'chevron' | 'dot';
  homeText?: string;
}

// ============================================
// 轮播图管理类型
// ============================================

export interface Banner {
  id: string;
  name: string;
  type: 'image' | 'video' | 'slider';
  slides: BannerSlide[];
  settings: BannerSettings;
  isActive: boolean;
  displayRules: DisplayRules;
  createdAt: string;
  updatedAt: string;
}

export interface BannerSlide {
  id: string;
  type: 'image' | 'video';
  mediaUrl: string;
  mobileMediaUrl?: string;
  title?: string;
  subtitle?: string;
  description?: string;
  buttonText?: string;
  buttonLink?: string;
  secondaryButtonText?: string;
  secondaryButtonLink?: string;
  overlayColor?: string;
  overlayOpacity?: number;
  textAlignment?: 'left' | 'center' | 'right';
  textColor?: string;
  sortOrder: number;
  isActive: boolean;
}

export interface BannerSettings {
  autoplay: boolean;
  autoplaySpeed: number;
  transition: 'slide' | 'fade' | 'cube' | 'coverflow';
  transitionSpeed: number;
  showArrows: boolean;
  showDots: boolean;
  dotsPosition: 'bottom' | 'top' | 'left' | 'right';
  loop: boolean;
  pauseOnHover: boolean;
  height: 'auto' | 'small' | 'medium' | 'large' | 'fullscreen';
  customHeight?: number;
  fullWidth: boolean;
  lazyLoad: boolean;
}

export interface DisplayRules {
  pages: string[];
  devices: ('desktop' | 'tablet' | 'mobile')[];
  startDate?: string;
  endDate?: string;
  schedule?: ScheduleRule[];
  userGroups?: string[];
  showOnScroll?: boolean;
  scrollTrigger?: number;
}

export interface ScheduleRule {
  dayOfWeek: number;
  startTime: string;
  endTime: string;
}

// ============================================
// SEO优化类型
// ============================================

export interface SEOSettings {
  global: GlobalSEO;
  pages: PageSEO[];
  structuredData: StructuredData[];
  sitemap: SitemapConfig;
  robots: RobotsConfig;
}

export interface GlobalSEO {
  siteTitle: string;
  siteDescription: string;
  siteKeywords: string[];
  titleSeparator: string;
  titleTemplate: string;
  favicon?: string;
  ogImage?: string;
  twitterCard?: 'summary' | 'summary_large_image';
  twitterSite?: string;
  twitterCreator?: string;
  facebookAppId?: string;
  googleAnalyticsId?: string;
  googleTagManagerId?: string;
  verificationCodes: VerificationCode[];
}

export interface VerificationCode {
  platform: 'google' | 'bing' | 'baidu' | 'yandex';
  code: string;
}

export interface PageSEO {
  pageId: string;
  pageType: PageType;
  title: string;
  description: string;
  keywords: string[];
  ogTitle?: string;
  ogDescription?: string;
  ogImage?: string;
  canonicalUrl?: string;
  noIndex: boolean;
  noFollow: boolean;
  customMeta?: CustomMetaTag[];
  customScript?: string;
}

export interface CustomMetaTag {
  name?: string;
  property?: string;
  content: string;
}

export interface StructuredData {
  id: string;
  type: 'organization' | 'website' | 'product' | 'breadcrumb' | 'faq' | 'review' | 'localBusiness';
  data: Record<string, any>;
  pages: string[];
  isActive: boolean;
}

export interface SitemapConfig {
  enabled: boolean;
  includeImages: boolean;
  changefreq: 'always' | 'hourly' | 'daily' | 'weekly' | 'monthly' | 'yearly' | 'never';
  priority: number;
  excludePaths: string[];
}

export interface RobotsConfig {
  content: string;
  allowSitemap: boolean;
}

// ============================================
// 店铺设置类型
// ============================================

export interface StoreSettings {
  general: GeneralSettings;
  contact: ContactSettings;
  shipping: ShippingSettings;
  payment: PaymentSettings;
  notification: NotificationSettings;
  legal: LegalSettings;
}

export interface GeneralSettings {
  storeName: string;
  storeDescription?: string;
  storeLogo?: string;
  storeFavicon?: string;
  defaultLanguage: string;
  supportedLanguages: string[];
  defaultCurrency: string;
  supportedCurrencies: string[];
  timezone: string;
  weightUnit: 'kg' | 'g' | 'lb' | 'oz';
  dimensionUnit: 'cm' | 'm' | 'inch' | 'ft';
  dateFormat: string;
  timeFormat: '12h' | '24h';
}

export interface ContactSettings {
  email: string;
  phone?: string;
  alternatePhone?: string;
  address?: Address;
  businessHours?: BusinessHours;
  socialLinks: SocialLinks;
  liveChat?: LiveChatConfig;
}

export interface Address {
  street: string;
  city: string;
  state: string;
  zipCode: string;
  country: string;
}

export interface BusinessHours {
  timezone: string;
  schedule: DaySchedule[];
  showOnWebsite: boolean;
}

export interface DaySchedule {
  day: string;
  isOpen: boolean;
  openTime?: string;
  closeTime?: string;
}

export interface SocialLinks {
  facebook?: string;
  twitter?: string;
  instagram?: string;
  youtube?: string;
  linkedin?: string;
  telegram?: string;
  discord?: string;
  weibo?: string;
  wechat?: string;
}

export interface LiveChatConfig {
  enabled: boolean;
  provider: 'tawk' | 'intercom' | 'crisp' | 'custom';
  widgetId?: string;
  customScript?: string;
}

export interface ShippingSettings {
  originAddress: Address;
  shippingMethods: ShippingMethod[];
  freeShippingThreshold?: number;
  defaultShippingMethod: string;
  calculateTax: boolean;
  taxBasedOn: 'shipping' | 'billing' | 'store';
  taxDisplay: 'excl' | 'incl';
}

export interface ShippingMethod {
  id: string;
  name: string;
  description?: string;
  type: 'flat' | 'free' | 'weight_based' | 'price_based' | 'realtime';
  cost: number;
  minOrderAmount?: number;
  maxOrderAmount?: number;
  minWeight?: number;
  maxWeight?: number;
  estimatedDelivery: string;
  isActive: boolean;
  sortOrder: number;
}

export interface PaymentSettings {
  currency: string;
  currencySymbol: string;
  currencyPosition: 'before' | 'after';
  decimalSeparator: '.' | ',';
  thousandSeparator: ',' | '.' | ' ';
  decimals: number;
  methods: PaymentMethodConfig[];
  taxSettings: TaxSettings;
  invoiceSettings: InvoiceSettings;
}

export interface PaymentMethodConfig {
  id: string;
  name: string;
  type: 'credit_card' | 'debit_card' | 'paypal' | 'stripe' | 'crypto' | 'bank_transfer' | 'cod' | 'custom';
  isEnabled: boolean;
  isDefault: boolean;
  config: Record<string, any>;
  icon?: string;
  description?: string;
  instructions?: string;
}

export interface TaxSettings {
  enabled: boolean;
  pricesIncludeTax: boolean;
  taxRates: TaxRate[];
}

export interface TaxRate {
  id: string;
  name: string;
  rate: number;
  country: string;
  state?: string;
  zipCodes?: string[];
  applyToShipping: boolean;
  isCompound: boolean;
}

export interface InvoiceSettings {
  enabled: boolean;
  prefix: string;
  suffix: string;
  padding: number;
  nextNumber: number;
  template: string;
  footerText?: string;
  logo?: string;
}

export interface NotificationSettings {
  orderConfirmation: boolean;
  orderShipped: boolean;
  orderDelivered: boolean;
  lowStock: boolean;
  newReview: boolean;
  newCustomer: boolean;
  abandonedCart: boolean;
  emailTemplates: EmailTemplate[];
  smsSettings?: SMSSettings;
}

export interface EmailTemplate {
  id: string;
  name: string;
  subject: string;
  body: string;
  variables: string[];
  isActive: boolean;
}

export interface SMSSettings {
  enabled: boolean;
  provider: string;
  apiKey?: string;
  senderId?: string;
}

export interface LegalSettings {
  termsOfService?: string;
  privacyPolicy?: string;
  refundPolicy?: string;
  shippingPolicy?: string;
  cookiePolicy?: string;
  gdprEnabled: boolean;
  cookieConsent: boolean;
}

// ============================================
// 拖拽编辑器类型
// ============================================

export interface DragItem {
  id: string;
  type: SectionType;
  name: string;
  icon: string;
  defaultConfig: SectionConfig;
  defaultStyles: SectionStyles;
}

export interface EditorState {
  selectedSectionId: string | null;
  hoveredSectionId: string | null;
  isDragging: boolean;
  dragItem: DragItem | null;
  previewMode: 'desktop' | 'tablet' | 'mobile';
  zoom: number;
  showGrid: boolean;
  showBorders: boolean;
  undoStack: LayoutSection[][];
  redoStack: LayoutSection[][];
}

// ============================================
// API 响应类型
// ============================================

export interface StoreApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
}

export interface UploadResponse {
  url: string;
  thumbnailUrl?: string;
  filename: string;
  size: number;
  mimeType: string;
}
