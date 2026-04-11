# Token - 代币模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: AIZC/AIT代币，预言机价格

**核心业务**:
1. 代币转账
2. 预言机喂价
3. 跨链操作

## 📁 目录结构

```
token/
├── api/                    # HTTP接口
│   ├── handler.go           # 处理
│   └── router.go           # 路由
│
├── service/                  # 业务层
│   ├── transfer.go         # 转账
│   ├── mint.go            # 铸造
│   └── bridge.go          # 跨链
│
├── oracle/                  # 预言机
│   ├── feeder.go          # 喂价
│   └── price.go           # 价格
│
└── types.go                  # 类型
```

## API

```yaml
GET    /api/v1/tokens/balance/:token  # 余额
POST   /api/v1/tokens/transfer     # 转账
GET    /api/v1/tokens/prices          # 价格
```

## 代币规格

| 代币 | 抵押率 | 储备 |
|------|--------|------|
| AIZC | - | 治理 |
| AIT | 200% | 60%稳定+30%AIZC+10%主流 |
