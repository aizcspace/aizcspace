# Marketing CRM 模块

## 模块概述

客户关系管理服务，提供客户信息管理、销售线索跟踪、客户互动记录等功能。

**核心特性**:
- 客户信息管理
- 销售线索跟踪
- 互动历史记录
- 客户标签系统
- 销售漏斗管理

## 核心功能

### 1. 客户管理
管理客户的基本信息和属性。

**技术实现**:
```go
type Customer struct {
    ID         string
    Name       string
    Email      string
    Phone      string
    Tags       []string
    LeadScore  int
    LastContact time.Time
}

func (crm *CRMService) UpdateLeadScore(ctx context.Context, customerID string) error {
    customer := crm.repo.FindByID(ctx, customerID)
    customer.LeadScore = crm.calculateLeadScore(customer)
    return crm.repo.Update(ctx, customer)
}
```

### 2. 线索评分
基于客户行为自动计算线索评分。

### 3. 互动追踪
记录所有客户互动历史。

## 技术架构

### 依赖模块
- PostgreSQL: 客户数据存储
- backend/internal/marketing/analytics: 行为数据

### 被依赖模块
- backend/internal/marketing/automation: 营销自动化

### 数据流
```
客户数据 → 行为追踪 → 评分计算 → 销售跟进
```

## API 接口

### HTTP 接口
```
POST /api/v1/marketing/crm/customers
GET  /api/v1/marketing/crm/customers/:id
PUT  /api/v1/marketing/crm/customers/:id
GET  /api/v1/marketing/crm/customers/:id/interactions
```

## 配置说明

```yaml
crm:
  lead_score:
    email_open: 5
    link_click: 10
    form_submit: 20
```

## 部署要求

- 端口: 8104
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
