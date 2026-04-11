# Launchpad Sale - 销售模块

> 版本: v1.0 | 更新: 2026-03-28

## 销售管理

### 职责
- 众筹配置
- 认购处理
- 流动性管理

### 表结构

```sql
CREATE TABLE launchpad_sales (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    start_time      TIMESTAMP NOT NULL,
    end_time        TIMESTAMP NOT NULL,
    min_raise       BIGINT DEFAULT 0,
    max_raise       BIGINT,
    status          VARCHAR(16) DEFAULT 'pending'
);
```

### 核心逻辑

```go
// 众筹计算
func CalculateSalePrice(sale *Sale, amount BIGINT) (cost BIGINT, err error) {
    // 按比例计算
}
```
