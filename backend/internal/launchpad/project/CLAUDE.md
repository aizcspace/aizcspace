# Launchpad Project - 发射项目模块

> 版本: v1.0 | 更新: 2026-03-28

## 项目管理

### 职责
- 项目申请
- 发行配置
- KYC联动

### 表结构

```sql
CREATE TABLE launchpad_projects (
    id              VARCHAR(64) PRIMARY KEY,
    owner_id        VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    token_address   VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'draft',
    kyc_status     VARCHAR(16) DEFAULT 'pending',
    created_at     TIMESTAMP DEFAULT NOW()
);
```

### 服务

```go
// ProjectService 项目服务
func (s *ProjectService) Create(ctx context.Context, req *CreateRequest) error {
    // 1. KYC检查
    // 2. 创建项目
    // 3. 初始化配置
    return nil
}
```
