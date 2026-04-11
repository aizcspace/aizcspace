# Talent Reporting - 报表模块

> 版本: v1.0 | 更新: 2026-03-28

## 报表统计

### 职责
- 招聘统计
- 收入报表
- 薪资报表

### 表结构

```sql
CREATE TABLE talent_reports (
    id              BIGSERIAL PRIMARY KEY,
    type            VARCHAR(32) NOT NULL,
    period          VARCHAR(16),
    data            JSONB,
    generated_at     TIMESTAMP DEFAULT NOW()
);
```

### 报表类型

| 类型 | 说明 |
|------|------|
| recruitments | 招聘统计 |
| payments | 收支报表 |
| salary | 薪资报表 |
