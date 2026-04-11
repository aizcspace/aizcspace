# Marketplace - 资源市场

> 版本: v2.1 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 5大市场资源交易

**市场类型**:
- AI模型 (ai-model)
- API市场 (api)
- MCP市场 (mcp)
- Skill市场 (skill)
- 人才市场 (talent)
- CLI工具 (cli)
- 工作流模板 (recipe)

**计费方式**:
- 免费 (free)
- 一次性买断 (one_time)
- 订阅制 (subscription)
- 按量计费 (usage)

## 📁 目录结构

```
marketplace/
├── api/                    # HTTP接口
│   ├── handler.go           # 核心处理
│   ├── aimodel_handler.go   # AI模型处理
│   ├── marketdata_handler.go # 市场数据处理
│   └── routes.go           # 路由注册
│
├── models/                  # 数据模型
│   ├── resource.go         # 资源模型
│   ├── review.go           # 评价模型
│   ├── transaction.go      # 交易模型
│   ├── version.go          # 版本模型
│   └── security.go         # 安全报告模型
│
├── repository/              # 数据访问层
│   └── *.go                # GORM仓储实现
│
├── services/                # 业务服务层
│   ├── resource.go         # 资源管理
│   ├── review.go           # 评价管理
│   ├── search.go           # 搜索服务
│   ├── version.go          # 版本管理
│   ├── security.go         # 安全扫描
│   ├── payment.go          # 支付服务
│   └── transaction.go      # 交易服务
│
├── resource/                # 资源子模块
│   ├── model.go            # 资源模型定义
│   └── repository.go       # 仓储实现
│
├── blockchain/              # 区块链集成
│   └── aptos.go            # Aptos区块链
│
├── marketdata/              # 市场数据服务
│   └── service.go          # 行情数据
│
├── module.go                # 模块初始化
├── types.go                # 类型定义
└── CLAUDE.md               # 本文档
```

## 📡 API

### 公共路由
```yaml
# 资源
GET    /api/v1/marketplace/resources              # 列表
GET    /api/v1/marketplace/resources/:id          # 详情
GET    /api/v1/marketplace/resources/:id/reviews   # 评价列表
GET    /api/v1/marketplace/resources/:id/versions  # 版本列表

# 搜索发现
GET    /api/v1/marketplace/search                # 搜索
GET    /api/v1/marketplace/recommend             # 推荐
GET    /api/v1/marketplace/trending              # 热门
GET    /api/v1/marketplace/new-arrivals          # 最新
GET    /api/v1/marketplace/featured              # 精选
GET    /api/v1/marketplace/categories            # 分类
GET    /api/v1/marketplace/tags                  # 标签

# AI模型
GET    /api/v1/marketplace/ai-models             # AI模型列表
GET    /api/v1/marketplace/ai-models/:id         # AI模型详情
GET    /api/v1/marketplace/ai-models/stats        # 统计数据
GET    /api/v1/marketplace/ai-models/providers    # 提供商列表
GET    /api/v1/marketplace/ai-models/capabilities # 能力列表
GET    /api/v1/marketplace/ai-models/search       # 模型搜索

# 市场数据
GET    /api/v1/marketplace/marketdata/price/:symbol      # 价格
GET    /api/v1/marketplace/marketdata/klines/:symbol      # K线
GET    /api/v1/marketplace/marketdata/orderbook/:symbol    # 订单簿
GET    /api/v1/marketplace/marketdata/24hstats/:symbol     # 24小时统计
GET    /api/v1/marketplace/marketdata/indicators/:symbol  # 技术指标
GET    /api/v1/marketplace/marketdata/full/:symbol         # 完整市场数据
POST   /api/v1/marketplace/marketdata/prices               # 批量价格
```

### 需要认证的路由
```yaml
# 资源管理
POST   /api/v1/marketplace/resources              # 创建
PUT    /api/v1/marketplace/resources/:id           # 更新
DELETE /api/v1/marketplace/resources/:id            # 删除

# 购买
POST   /api/v1/marketplace/resources/:id/purchase   # 购买

# 评价
POST   /api/v1/marketplace/resources/:id/reviews   # 提交评价
POST   /api/v1/marketplace/reviews/:reviewId/vote  # 投票

# 版本
POST   /api/v1/marketplace/resources/:id/versions  # 创建版本

# 安全
POST   /api/v1/marketplace/resources/:id/scan       # 安全扫描
GET    /api/v1/marketplace/resources/:id/security-report  # 安全报告
POST   /api/v1/marketplace/security-reports/:reportId/approve  # 批准
POST   /api/v1/marketplace/security-reports/:reportId/reject    # 拒绝
```

## 数据库模型

### marketplace_resources
| 字段 | 类型 | 说明 |
|------|------|------|
| id | uuid | 主键 |
| type | varchar | 资源类型 |
| name | varchar | 名称 |
| slug | varchar | URL友好标识 |
| description | text | 描述 |
| short_desc | varchar(200) | 短描述 |
| author_id | varchar | 作者ID |
| price_model | varchar | 定价模型 |
| price | bigint | 一次性价格(AIZC) |
| monthly_price | bigint | 月付价格 |
| yearly_price | bigint | 年付价格 |
| usage_price | bigint | 按量价格 |
| status | varchar | 状态 |
| content | jsonb | 类型特定内容 |
| metadata | jsonb | 额外元数据 |
| tags | text[] | 标签数组 |
| categories | text[] | 分类数组 |
| downloads | bigint | 下载数 |
| views | bigint | 浏览数 |
| rating | float | 评分 |
| review_count | int | 评价数 |
| security_score | int | 安全评分 |
| ... | | |

### marketplace_reviews
| 字段 | 类型 | 说明 |
|------|------|------|
| id | uuid | 主键 |
| user_id | varchar | 用户ID |
| resource_id | varchar | 资源ID |
| tx_id | varchar | 交易ID |
| rating | int | 评分1-5 |
| title | varchar | 评价标题 |
| comment | text | 评价内容 |
| pros | json | 优点 |
| cons | json | 缺点 |
| status | varchar | 状态 |
| ... | | |

## 开发任务

- [x] 资源发布
- [x] 订阅管理 (购买)
- [x] 计费结算
- [x] 评价系统
- [x] 内容审核 (安全扫描)
- [x] 搜索优化
- [x] AI模型支持
- [x] 市场数据API

## 相关

- [billing](../billing/CLAUDE.md)
- [wallet](../wallet/CLAUDE.md)
