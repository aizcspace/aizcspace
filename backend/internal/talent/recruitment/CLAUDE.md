# Talent Recruitment - 人才招聘模块

> 版本: v1.0 | 更新: 2026-03-28

## 招聘流程

### 表结构

```sql
CREATE TABLE talent_recruitments (
    id              VARCHAR(64) PRIMARY KEY,
    project_id        VARCHAR(64),
    resume_id        VARCHAR(64),
    status          VARCHAR(16) DEFAULT 'pending',
    salary_amount    BIGINT,
    vesting_days    INT DEFAULT 30,
    created_at       TIMESTAMP DEFAULT NOW()
);
```

## 服务层

```go
type RecruitmentService struct {
    repo Repository
}

// 发起招聘
func (s *RecruitmentService) Hire(ctx context.Context, req *HireRequest) error
```
