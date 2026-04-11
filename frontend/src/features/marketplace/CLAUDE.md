# Marketplace Module - 市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Marketplace 模块是综合市场平台：
- 🛍️ 商品展示
- 🛒 订单管理
- 📦 商品发布
- 💬 评价系统

## 目录结构

```
marketplace/
├── MarketplacePage.tsx          # 市场主页
├── ProductDetail.tsx              # 商品详情
├── CartPage.tsx                  # 购物车
├── OrderPage.tsx                # 订单页
├── components/
│   ├── ProductCard.tsx          # 商品卡片
│   ├── ProductGallery.tsx        # 图片画廊
│   ├── PriceTag.tsx             # 价格标签
│   └── ReviewList.tsx            # 评价列表
└── hooks/
    └── useMarketplace.ts
```

## 核心类型

```typescript
interface Product {
  id: string;
  name: string;
  description: string;
  images: string[];
  price: number;
  stock: number;
  seller: Seller;
  rating: number;
  reviewCount: number;
  category: string;
  tags: string[];
}

interface Order {
  id: string;
  items: OrderItem[];
  total: number;
  status: 'pending' | 'paid' | 'shipped' | 'completed';
  createdAt: number;
}
```

## API

```typescript
marketplaceApi.getProducts(params?: SearchParams): Promise<PaginatedResponse<Product>>
marketplaceApi.getProduct(id: string): Promise<Product>
marketplaceApi.createOrder(items: CartItem[]): Promise<Order>
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
