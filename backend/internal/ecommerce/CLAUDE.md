# Ecommerce Workbench - 电商工作台后端

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

GAAS Platform 电商工作台后端模块，提供完整的电商功能支持，包括商品管理、订单处理、支付集成、物流跟踪、商家管理和营销工具。

**核心特性**:
- 商品多SKU管理
- 完整订单状态机
- AIZC/AIT代币支付
- 库存预留机制
- 优惠券和秒杀活动
- 商家入驻与结算

## 技术栈

- **语言**: Go 1.24
- **ORM**: GORM
- **数据库**: PostgreSQL
- **架构**: 领域驱动设计 (DDD)

## 目录结构

```
ecommerce/
├── models/              # 数据模型层
│   ├── product.go       # 商品、SKU、分类模型
│   ├── order.go         # 订单、购物车模型
│   ├── payment.go       # 支付模型
│   ├── logistics.go     # 物流模型
│   ├── merchant.go      # 商家、结算模型
│   └── promotion.go     # 优惠券、秒杀模型
│
├── repository/          # 数据访问层
│   ├── product_repo.go  # 商品仓储
│   ├── order_repo.go    # 订单仓储
│   ├── payment_repo.go  # 支付仓储
│   ├── merchant_repo.go # 商家仓储
│   └── promotion_repo.go# 营销仓储
│
├── service/             # 业务逻辑层
│   ├── product_service.go   # 商品服务
│   ├── order_service.go     # 订单服务
│   ├── payment_service.go   # 支付服务
│   ├── merchant_service.go  # 商家服务
│   └── promotion_service.go # 营销服务
│
├── handler.go           # HTTP处理器
└── module.go            # 模块初始化
```

## 数据模型

### 商品管理

**Product** - 商品主体
- 支持多SKU (ProductSKU)
- 分类管理 (Category)
- 库存追踪
- 评分系统

**ProductSKU** - 商品SKU
- 属性JSON存储 (颜色、尺寸等)
- 库存预留机制 (ReservedStock)
- 可用库存计算 (AvailableStock = Stock - ReservedStock)

### 订单管理

**Order** - 订单
- 完整状态机: pending -> paid -> processing -> shipped -> delivered -> completed
- 支持退款流程
- 订单地址分离存储

**Cart** - 购物车
- 用户唯一购物车
- 商品数量更新
- 自动计算总价

### 支付系统

**Payment** - 支付记录
- 支持AIZC/AIT代币
- 自动计算手续费 (20%平台, 80%商家)
- 支付状态追踪
- 回调处理

### 商家管理

**Merchant** - 商家
- 入驻审核流程
- 资质文档管理
- 统计数据追踪

**Settlement** - 结算
- 定期结算机制
- 区块链转账记录

### 营销工具

**Coupon** - 优惠券
- 百分比折扣/固定金额
- 最低消费限制
- 使用次数限制
- 有效期管理

**FlashSale** - 秒杀活动
- 限时抢购
- 库存预扣
- 状态自动管理

## API 端点

### 公共接口

```
GET    /api/v1/ecommerce/products           # 商品列表
GET    /api/v1/ecommerce/products/:id       # 商品详情
GET    /api/v1/ecommerce/products/slug/:slug # 通过slug获取商品
GET    /api/v1/ecommerce/categories         # 分类列表
GET    /api/v1/ecommerce/search             # 商品搜索
GET    /api/v1/ecommerce/merchants          # 商家列表
GET    /api/v1/ecommerce/merchants/:id      # 商家详情
GET    /api/v1/ecommerce/flash-sales        # 秒杀活动列表
GET    /api/v1/ecommerce/coupons/validate   # 验证优惠券
```

### 需要认证

```
# 购物车
GET    /api/v1/ecommerce/cart
POST   /api/v1/ecommerce/cart/items
PUT    /api/v1/ecommerce/cart/items
DELETE /api/v1/ecommerce/cart/items/:productID
DELETE /api/v1/ecommerce/cart

# 订单
POST   /api/v1/ecommerce/orders
GET    /api/v1/ecommerce/orders
GET    /api/v1/ecommerce/orders/:id
POST   /api/v1/ecommerce/orders/:id/cancel

# 支付
POST   /api/v1/ecommerce/payments
GET    /api/v1/ecommerce/payments/:id
POST   /api/v1/ecommerce/payments/:id/callback

# 商家管理
POST   /api/v1/ecommerce/merchant/apply
GET    /api/v1/ecommerce/merchant/profile
PUT    /api/v1/ecommerce/merchant/profile

# 商家商品
POST   /api/v1/ecommerce/merchant/products
PUT    /api/v1/ecommerce/merchant/products/:id
DELETE /api/v1/ecommerce/merchant/products/:id

# 商家订单
GET    /api/v1/ecommerce/merchant/orders
PUT    /api/v1/ecommerce/merchant/orders/:id/status

# 商家营销
POST   /api/v1/ecommerce/merchant/coupons
GET    /api/v1/ecommerce/merchant/coupons
POST   /api/v1/ecommerce/merchant/flash-sales
```

## 订单状态机

```
Pending (待付款)
    ├── Cancelled (已取消)
    └── Paid (已付款)
        ├── Cancelled (已取消)
        ├── Refunding (退款中)
        │   └── Refunded (已退款)
        └── Processing (处理中)
            ├── Refunding (退款中)
            │   └── Refunded (已退款)
            └── Shipped (已发货)
                ├── Refunding (退款中)
                │   └── Refunded (已退款)
                └── Delivered (已送达)
                    ├── Refunding (退款中)
                    │   └── Refunded (已退款)
                    └── Completed (已完成)
                        └── Refunding (退款中)
                            └── Refunded (已退款)
```

## 库存管理

### 库存状态

```
Stock:          总库存
ReservedStock:  已预留库存 (未付款订单)
AvailableStock: 可用库存 = Stock - ReservedStock
```

### 库存操作流程

1. **下单时**: ReserveStock - 预留库存
2. **取消订单**: ReleaseStock - 释放预留
3. **支付成功**: ConfirmStock - 确认扣减

## 支付流程

### AIZC/AIT支付

1. 创建支付记录 (CreatePayment)
2. 检查用户余额
3. 提交区块链交易 (ProcessPayment)
4. 等待确认 (ConfirmPayment)
5. 转账给商家和平台

### 手续费分配

```
总支付金额: 1000 AIZC
平台手续费: 200 AIZC (20%)
商家收入:   800 AIZC (80%)
```

## 测试

运行测试:
```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/ecommerce/models/... -v
go test ./internal/ecommerce/... -cover
```

测试覆盖率:
- Models: 86.7%

## 数据库迁移

模块初始化时自动迁移以下表:

- ecommerce_products
- ecommerce_product_skus
- ecommerce_categories
- ecommerce_orders
- ecommerce_order_items
- ecommerce_order_addresses
- ecommerce_carts
- ecommerce_cart_items
- ecommerce_payments
- ecommerce_payment_records
- ecommerce_payment_callbacks
- ecommerce_shipments
- ecommerce_tracking_events
- ecommerce_logistics_carriers
- ecommerce_shipping_templates
- ecommerce_shipping_rules
- ecommerce_merchants
- ecommerce_settlements
- ecommerce_merchant_documents
- ecommerce_coupons
- ecommerce_coupon_usages
- ecommerce_flash_sales
- ecommerce_discount_activities

## 依赖模块

- **token**: AIZC/AIT代币余额查询和转账
- **marketplace**: 与现有市场模块集成

## 开发规范

1. **模型层**: 定义领域模型和业务规则
2. **仓储层**: 数据访问，支持GORM操作
3. **服务层**: 业务逻辑，组合仓储操作
4. **Handler**: HTTP接口，参数校验

## 相关文档

- [Marketplace模块](../marketplace/CLAUDE.md)
- [Token模块](../token/CLAUDE.md)
- [电商工作台实现计划](../../../docs/plans/2026-03-29-ecommerce-backend.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team
**版本**: v1.0.0
