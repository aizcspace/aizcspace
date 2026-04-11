# 二手交易市场后端服务

## 模块概述

二手交易市场的后端服务,处理商品发布、交易撮合、智能合约担保等核心逻辑。

**核心功能**:
- 商品管理 (发布、编辑、下架)
- 交易撮合
- 智能合约担保集成
- 订单管理
- 评价系统

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin / Echo
- **数据库**: PostgreSQL + Redis
- **区块链**: Aptos SDK
- **消息队列**: RabbitMQ / Kafka

## 目录结构

```
marketplace/
├── api/              # API 路由和处理器
├── models/           # 数据模型
├── services/         # 业务逻辑
├── repository/       # 数据访问层
├── blockchain/       # 区块链集成
└── utils/            # 工具函数
```

## API 端点

### 商品管理
- `POST /api/marketplace/items` - 发布商品
- `GET /api/marketplace/items` - 获取商品列表
- `GET /api/marketplace/items/:id` - 获取商品详情
- `PUT /api/marketplace/items/:id` - 更新商品
- `DELETE /api/marketplace/items/:id` - 下架商品

### 交易管理
- `POST /api/marketplace/orders` - 创建订单
- `GET /api/marketplace/orders` - 获取订单列表
- `PUT /api/marketplace/orders/:id/confirm` - 确认收货
- `PUT /api/marketplace/orders/:id/cancel` - 取消订单

## 智能合约集成

使用 Aptos 智能合约实现担保交易:
- 买家下单时锁定代币到合约
- 卖家发货后更新订单状态
- 买家确认收货后释放代币给卖家
- 超时或纠纷时触发仲裁机制

## 开发规范

- 遵循 Go 代码规范
- 使用依赖注入
- 完善的错误处理
- 单元测试覆盖率 > 80%
