# C2M Supply-Demand Matching - Backend Module

> 版本: v1.0 | 更新: 2026-04-23

## 模块概述

C2M (Consumer-to-Manufacturer) 供需撮合后端模块，与智能合约 `SupplyDemandMatching.move` 对齐，实现：

1. **需求信号管理** - Consumer AGENT 发布需求
2. **产能供给管理** - Factory AGENT 发布产能
3. **智能匹配与谈判** - 供需撮合与价格协商
4. **C2M订单与里程碑** - 带里程碑支付的担保交易

## 目录结构

```
backend/internal/c2m/
├── types/
│   └── types.go          # 数据模型 (与Move合约对齐)
├── repository/
│   └── repository.go     # 数据库访问层
├── service/
│   └── service.go        # 业务逻辑层
├── api/
│   └── handler.go        # HTTP API处理器
└── module.go             # 模块初始化
```

## 数据模型对齐

### Go Types <-> Move Contract

| Go Type | Move Type | 说明 |
|---------|-----------|------|
| `DemandSignal` | `DemandSignal` | 需求信号 |
| `CapacityOffer` | `CapacityOffer` | 产能供给 |
| `SupplyDemandMatch` | `SupplyDemandMatch` | 供需匹配 |
| `C2MOrder` | `C2MOrder` | C2M订单 |
| `ProductionMilestone` | `ProductionMilestone` | 生产里程碑 |

### 状态常量对齐

```go
// DemandStatus
DemandStatusPending     = 0  // PENDING
DemandStatusMatching    = 1  // MATCHING
DemandStatusNegotiating = 2  // NEGOTIATING
DemandStatusConfirmed   = 3  // CONFIRMED
DemandStatusProducing   = 4  // PRODUCING
DemandStatusCompleted   = 5  // COMPLETED
DemandStatusCancelled   = 6  // CANCELLED

// MatchStatus
MatchStatusProposed    = 0  // PROPOSED
MatchStatusNegotiating = 1  // NEGOTIATING
MatchStatusAccepted    = 2  // ACCEPTED
MatchStatusRejected    = 3  // REJECTED
MatchStatusExpired     = 4  // EXPIRED

// MilestoneStatus
MilestoneStatusPending    = 0  // PENDING
MilestoneStatusInProgress = 1  // IN_PROGRESS
MilestoneStatusCompleted  = 2  // COMPLETED
MilestoneStatusDisputed   = 3  // DISPUTED
```

## API 端点

### 需求管理
```
POST   /api/v1/c2m/demands              # 发布需求
GET    /api/v1/c2m/demands              # 查询需求列表
GET    /api/v1/c2m/demands/:id          # 获取需求详情
```

### 产能管理
```
POST   /api/v1/c2m/capacities           # 发布产能
GET    /api/v1/c2m/capacities           # 查询产能列表
GET    /api/v1/c2m/capacities/:id       # 获取产能详情
```

### 匹配管理
```
POST   /api/v1/c2m/matches              # 提出匹配意向
PUT    /api/v1/c2m/matches/:id/negotiate # 协商价格
POST   /api/v1/c2m/matches/:id/confirm   # 确认匹配并创建订单
```

### 订单管理
```
GET    /api/v1/c2m/orders/:id           # 获取订单详情
POST   /api/v1/c2m/orders/:id/fund      # 充值托管资金
POST   /api/v1/c2m/orders/:orderId/milestones/:milestoneId/complete  # 完成里程碑
POST   /api/v1/c2m/orders/:orderId/milestones/:milestoneIndex/release # 确认并释放支付
POST   /api/v1/c2m/orders/:id/complete   # 完成订单
```

## 使用示例

### 发布需求
```bash
curl -X POST http://localhost:8051/api/v1/c2m/demands \
  -H "Content-Type: application/json" \
  -d '{
    "consumer_agent_id": 1,
    "consumer_addr": "0x123...",
    "federated_task_id": 100,
    "category": "AI Hardware",
    "description": "Need 1000 AI inference chips",
    "estimated_amount": 100000,
    "deadline": "2026-06-01T00:00:00Z"
  }'
```

### 发布产能
```bash
curl -X POST http://localhost:8051/api/v1/c2m/capacities \
  -H "Content-Type: application/json" \
  -d '{
    "factory_agent_id": 2,
    "factory_addr": "0x456...",
    "category": "AI Hardware",
    "capabilities": ["chip manufacturing", "quality testing"],
    "min_order_amount": 500,
    "max_order_amount": 5000,
    "lead_time_days": 30
  }'
```

### 提出匹配
```bash
curl -X POST http://localhost:8051/api/v1/c2m/matches \
  -H "Content-Type: application/json" \
  -d '{
    "demand_id": "uuid-of-demand",
    "capacity_id": "uuid-of-capacity",
    "factory_agent_id": 2,
    "proposed_price": 95000,
    "proposed_delivery_date": "2026-05-15T00:00:00Z",
    "validity_days": 7
  }'
```

### 确认匹配并创建订单
```bash
curl -X POST http://localhost:8051/api/v1/c2m/matches/uuid/confirm \
  -H "Content-Type: application/json" \
  -d '{
    "milestones": [
      {"name": "Design", "description": "Design confirmation", "payment_percentage": 2000},
      {"name": "Production 50%", "description": "Half production", "payment_percentage": 3000},
      {"name": "Production 100%", "description": "Full production", "payment_percentage": 3000},
      {"name": "Delivery", "description": "Final delivery", "payment_percentage": 2000}
    ]
  }'
```

## 与智能合约集成

后端服务通过以下方式与Move合约集成：

1. **事件监听** - 监听合约事件（DemandCreated, MatchConfirmed等）
2. **链上调用** - 通过Aptos SDK调用合约函数（fund_order, complete_milestone等）
3. **状态同步** - 定期同步链上状态到后端数据库

### 合约地址
```
SupplyDemandMatching: @gaas::SupplyDemandMatching
C2MEscrow: @gaas::C2MEscrow
```

## 数据库表

- `demand_signals` - 需求信号表
- `capacity_offers` - 产能供给表
- `supply_demand_matches` - 匹配记录表
- `c2m_orders` - C2M订单表
- `production_milestones` - 生产里程碑表

## 相关文档

- [SupplyDemandMatching.move](../../contracts/sources/marketing/SupplyDemandMatching.move) - 智能合约
- [Marketing Module](../../contracts/sources/marketing/CLAUDE.md) - 营销工作台合约文档
- [Federated Learning](../federated/CLAUDE.md) - 联邦学习模块

---

**维护者**: GAAS Platform Team
**版本**: v1.0.0
