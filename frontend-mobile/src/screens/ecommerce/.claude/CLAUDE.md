# 移动端电商页面

## 模块概述

移动端电商功能页面，使用 AIZC/AIT 代币支付。

**核心页面**:
- 商品列表
- 商品详情
- 购物车
- 订单列表
- 支付页面（代币支付）

## 页面组件

### 1. 商品列表
```typescript
interface ProductListScreen {
    products: Product[];
    onProductPress: (id: string) => void;
    onAddToCart: (id: string) => void;
}
```

### 2. 支付页面
```typescript
interface PaymentScreen {
    order: Order;
    totalAmount: number;  // AIT
    onPayWithAIT: () => void;
    onPayWithAIZC: () => void;
}
```

## 路由

- `/ecommerce/products` - 商品列表
- `/ecommerce/cart` - 购物车
- `/ecommerce/orders` - 订单列表
- `/ecommerce/payment` - 支付页面

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
