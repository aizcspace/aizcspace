# Billing - 计费系统

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 统一计费，10%平台抽成

## 📁 目录结构

```
billing/
├── api/                    # HTTP接口
│   ├── handler.go           # 处理
│   └── router.go           # 路由
│
├── service/                  # 业务层
│   ├── invoice.go         #账单
│   ├── settlement.go      #结算
│   ├── withdraw.go        #提现
│   └── refund.go          #退款
│
├── pricer/                   #计价器
│   ├── calculator.go      #计算
│   └── rate.go            #费率
│
└── types.go                  #类型
```

## 📡 API

```yaml
GET    /api/v1/billing/invoices       #账单
GET    /api/v1/billing/transactions #交易
POST   /api/v1/billing/withdraw     #提现
```

## 费率设计

| 类型 | 费率 |
|------|------|
| 资源交易 | 10% |
| AI服务 | 按量计费 |
| 工作台订阅 | 配置价 |

## 开发任务

- [x] 账单管理
- [x] 结算
- [x] 提现
- [ ] 退款处理
- [ ] 报表导出
