# 电商服务

## 模块概述

平台内电商服务，使用 AIZC/AIT 代币支付。

**核心特性**:
- 商品管理
- 订单处理
- 代币支付集成
- 物流跟踪
- 评价系统

## 核心功能

### 1. 商品管理
```go
type Product struct {
    ID          string
    Name        string
    Description string
    Price       uint64  // AIT
    Stock       int
    Images      []string
    SellerID    string
}
```

### 2. 订单处理
```go
type Order struct {
    ID          string
    UserID      string
    Products    []OrderItem
    TotalAmount uint64  // AIT
    Status      string  // pending, paid, shipped, completed
    TxHash      string  // Aptos 交易哈希
}
```

### 3. 代币支付
- 智能合约担保交易
- 买家付款 → 合约锁定代币
- 卖家发货 → 买家确认收货
- 合约释放代币给卖家

## API 接口

```
POST /api/v1/ecommerce/products
GET  /api/v1/ecommerce/products
POST /api/v1/ecommerce/orders
GET  /api/v1/ecommerce/orders/:id
```

## 数据库 Schema

```sql
CREATE TABLE products (
    id UUID PRIMARY KEY,
    name VARCHAR(255),
    price BIGINT,
    stock INT,
    seller_id UUID
);

CREATE TABLE orders (
    id UUID PRIMARY KEY,
    user_id UUID,
    total_amount BIGINT,
    status VARCHAR(50),
    tx_hash VARCHAR(66)
);
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
