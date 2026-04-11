# Oracle - 预言机模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: AI官方价格预言机，每日定时更新

**核心业务**:
1. 官方AI价格抓取
2. 链上价格更新
3. 历史价格存储

## 📁 目录结构

```
oracle/
├── api/                    # HTTP接口
│   ├── handler.go           # 处理
│   └── router.go           # 路由
│
├── fetcher/                 # 价格抓取
│   ├── fetcher.go         # 抓取器
│   ├── openai.go          # OpenAI
│   ├── anthropic.go        # Anthropic
│   └── gemini.go           # Gemini
│
├── chain/                  # 链上交互
│   ├── client.go          # 链客户端
│   └── signer.go          # 签名
│
├── scheduler/               # 定时任务
│   ├── scheduler.go       # 调度器
│   └── cron.go            # Cron配置
│
├── store/                  # 存储
│   ├── price_repo.go      # 价格存储
│   └── cache.go           # 缓存
│
└── types.go                # 类型
```

## 🔄 业务流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    预言机流程                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  [定时任务] → 抓取官方定价 → 解析价格 → 更新链上 → 记录历史       │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📡 API接口

```yaml
# 价格查询
GET    /api/v1/oracle/prices            # 所有价格
GET    /api/v1/oracle/prices/:provider  # 指定提供商
GET    /api/v1/oracle/prices/:model     # 指定模型
GET    /api/v1/oracle/providers         # 所有提供商

# 管理
POST   /api/v1/admin/oracle/fetch       # 手动抓取
GET    /api/v1/admin/oracle/history     # 价格历史
```

## 🗄️ 数据库设计

```sql
CREATE TABLE oracle_prices (
    id              BIGSERIAL PRIMARY KEY,
    provider       VARCHAR(32) NOT NULL,
    model          VARCHAR(64) NOT NULL,
    input_price   DECIMAL(10, 6) NOT NULL, -- 每1M tokens价格
    output_price  DECIMAL(10, 6) NOT NULL,
    source_url     TEXT,
    fetched_at    TIMESTAMP DEFAULT NOW(),
    UNIQUE (provider, model)
);

CREATE TABLE oracle_history (
    id              BIGSERIAL PRIMARY KEY,
    provider       VARCHAR(32) NOT NULL,
    model          VARCHAR(64) NOT NULL,
    input_price   DECIMAL(10, 6) NOT NULL,
    output_price  DECIMAL(10, 6) NOT NULL,
    created_at     TIMESTAMP DEFAULT NOW(),
    INDEX idx_provider_model (provider, model),
    INDEX idx_created_at (created_at)
);
```

## ✅ 开发任务

- [x] 价格抓取器
- [x] OpenAI抓取
- [x] Anthropic抓取
- [x] 定时调度
- [x] 链上交互
- [x] Gemini抓取
- [x] 历史价格展示

## 🔗 相关文档

- [miner/v2](../miner/v2/CLAUDE.md) - 矿工中心
