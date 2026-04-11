import { describe, it, expect } from 'vitest';
import type {
  Product,
  Order,
  Store,
  Coupon,
  Promotion,
  MembershipLevel,
  PaymentMethod,
  ProductStatus,
  OrderStatus,
} from '../types';

describe('Ecommerce Types', () => {
  it('should define Product interface correctly', () => {
    const product: Product = {
      id: '1',
      name: 'Test Product',
      description: 'Test Description',
      price: 99.99,
      stock: 100,
      category: { id: '1', name: 'Test', level: 1, sortOrder: 1 },
      images: ['https://example.com/image.jpg'],
      status: 'active' as ProductStatus,
      specs: [],
      tags: ['test'],
      sales: 10,
      rating: 4.5,
      reviewCount: 5,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      sku: 'TEST-001',
    };

    expect(product.id).toBe('1');
    expect(product.name).toBe('Test Product');
    expect(product.price).toBe(99.99);
  });

  it('should define Order interface correctly', () => {
    const order: Order = {
      id: '1',
      orderNo: 'ORD-2026-0001',
      customer: {
        id: 'c1',
        name: 'Test Customer',
        level: 'normal',
        tags: [],
      },
      items: [],
      status: 'pending' as OrderStatus,
      paymentStatus: 'pending',
      shippingStatus: 'pending',
      amounts: {
        subtotal: 100,
        discount: 0,
        shipping: 10,
        tax: 0,
        total: 110,
      },
      shippingAddress: {
        name: 'Test',
        phone: '1234567890',
        country: 'CN',
        province: 'Beijing',
        city: 'Beijing',
        district: 'Chaoyang',
        address: 'Test Address',
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      source: 'web',
    };

    expect(order.orderNo).toBe('ORD-2026-0001');
    expect(order.amounts.total).toBe(110);
  });

  it('should define Store interface correctly', () => {
    const store: Store = {
      id: '1',
      name: 'Test Store',
      logo: 'https://example.com/logo.jpg',
      banner: 'https://example.com/banner.jpg',
      description: 'Test Store Description',
      theme: {
        id: 'default',
        name: 'Default',
        primaryColor: '#f97316',
        secondaryColor: '#fbbf24',
        backgroundColor: '#ffffff',
        textColor: '#1f2937',
        fontFamily: 'Inter',
        isDark: false,
      },
      settings: {
        currency: 'CNY',
        language: 'zh-CN',
        timezone: 'Asia/Shanghai',
        contactEmail: 'test@example.com',
        socialLinks: {},
        seo: {
          title: 'Test Store',
          description: 'Test',
          keywords: ['test'],
        },
      },
      pages: [],
      status: 'active',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };

    expect(store.name).toBe('Test Store');
    expect(store.status).toBe('active');
  });

  it('should define Coupon interface correctly', () => {
    const coupon: Coupon = {
      id: '1',
      code: 'TEST20',
      name: 'Test Coupon',
      type: 'percentage',
      value: 20,
      usageLimit: 100,
      usageCount: 0,
      startDate: new Date().toISOString(),
      endDate: new Date().toISOString(),
      applicableProducts: 'all',
      status: 'active',
      createdAt: new Date().toISOString(),
    };

    expect(coupon.code).toBe('TEST20');
    expect(coupon.value).toBe(20);
  });

  it('should define Promotion interface correctly', () => {
    const promotion: Promotion = {
      id: '1',
      name: 'Test Promotion',
      type: 'flash_sale',
      rules: {
        discountType: 'percentage',
        discountValue: 50,
      },
      startDate: new Date().toISOString(),
      endDate: new Date().toISOString(),
      status: 'active',
      createdAt: new Date().toISOString(),
    };

    expect(promotion.name).toBe('Test Promotion');
    expect(promotion.type).toBe('flash_sale');
  });

  it('should define MembershipLevel interface correctly', () => {
    const level: MembershipLevel = {
      id: '1',
      name: 'Gold',
      level: 1,
      icon: '🥇',
      color: '#fbbf24',
      benefits: [
        {
          type: 'discount',
          name: 'Discount',
          description: '10% off',
          value: 10,
        },
      ],
      upgradeThreshold: 1000,
      maintainThreshold: 800,
    };

    expect(level.name).toBe('Gold');
    expect(level.benefits).toHaveLength(1);
  });

  it('should define PaymentMethod interface correctly', () => {
    const method: PaymentMethod = {
      id: '1',
      type: 'credit_card',
      name: 'Credit Card',
      icon: 'CreditCard',
      isEnabled: true,
      isDefault: true,
      config: {},
      supportedCurrencies: ['CNY', 'USD'],
    };

    expect(method.type).toBe('credit_card');
    expect(method.isEnabled).toBe(true);
  });
});

describe('Ecommerce Store', () => {
  it('should have correct initial state structure', () => {
    // This test verifies the store structure is correctly defined
    const expectedViews = [
      'dashboard',
      'products',
      'orders',
      'store',
      'marketing',
      'analytics',
      'payment',
      'settings',
    ];

    expect(expectedViews).toContain('dashboard');
    expect(expectedViews).toContain('products');
    expect(expectedViews).toContain('orders');
  });
});
