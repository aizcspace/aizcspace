# backend/sqlc - sqlc Reference Implementation

> 参考 [Multica](../../../references/multica/) 的 `sqlc` 代码生成模式，为 GAAS Backend 提供类型安全的数据库查询层补充。

## 定位

`backend/sqlc/` 不是替代 GORM，而是**与 GORM 互补**:
- **GORM** - 通用 CRUD、模型迁移、简单关联
- **sqlc** - 复杂查询、性能敏感路径、需要精确 SQL 控制的场景

## 适用场景

| 场景 | 推荐方案 | 原因 |
|------|----------|------|
| 通用实体 CRUD | GORM | 快速开发，自动迁移 |
| 复杂 JOIN / CTE / 窗口函数 | **sqlc** | 精确控制执行计划 |
| 任务队列、实时事件 | **sqlc** | 性能敏感，需要 `FOR UPDATE SKIP LOCKED` |
| 矿工中心账单、会话日志 | **sqlc** | 复杂聚合、分页、统计 |
| 需要版本化 SQL 的模块 | **sqlc** | SQL 即文档，可 review |

## 目录结构

```
sqlc/
├── sqlc.yaml              # sqlc 配置文件
├── schema/                # DDL schema 定义
│   └── aizc_tasks.sql     # AIZC 任务队列表结构
├── queries/               # SQL 查询文件
│   └── tasks.sql          # 任务队列查询
└── generated/             # 自动生成的代码 (不要手动修改)
    ├── db.go
    ├── models.go
    └── querier.go
```

## 快速开始

### 1. 安装 sqlc

```bash
# macOS
brew install sqlc

# Linux / 其他
 go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

### 2. 生成代码

```bash
cd /home/anzhe/gaas-platform/backend/sqlc
sqlc generate
```

生成的代码位于 `generated/` 目录，包含:
- `models.go` - 从 schema 生成的 Go struct
- `querier.go` - 查询接口定义
- `db.go` - 数据库连接封装和事务支持
- `tasks.sql.go` - 从 `queries/tasks.sql` 生成的具体查询方法

### 3. 在代码中使用

```go
package task

import (
    "context"
    "gaas-platform/backend/sqlc/generated"
)

func exampleUsage(pool *pgxpool.Pool) {
    queries := generated.New(pool)

    // 查询任务
    task, err := queries.GetTaskByID(ctx, "task_123")
    if err != nil {
        // handle error
    }

    // 乐观锁 ClaimTask
    claimed, err := queries.ClaimTask(ctx, "daemon_abc")
    if err != nil {
        // handle error
    }
}
```

## 查询示例说明

### `ClaimTask` - 任务认领（乐观锁）

```sql
UPDATE aizc_tasks
SET status = 'claimed', daemon_id = $1, claimed_at = NOW(), updated_at = NOW()
WHERE id = (
    SELECT id FROM aizc_tasks
    WHERE status = 'pending'
    ORDER BY created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;
```

这是 Multica 风格 Daemon 轮询的核心查询，使用 `FOR UPDATE SKIP LOCKED` 实现无锁竞争的任务分配。

### `ReassignSessionTasks` - 会话恢复

```sql
UPDATE aizc_tasks
SET daemon_id = $2, status = 'claimed', claimed_at = NOW(), updated_at = NOW()
WHERE (session_id = $1 OR prior_session_id = $1)
  AND status = 'pending';
```

Daemon 断线重连后，通过 `PriorSessionID` 恢复未完成的任务。

### `GetSessionLatestTask` + `ListRecentMessages`

组合使用可恢复会话上下文：获取最新任务 + 最近 N 条消息流。

## 与 GORM 共存策略

在同一个模块中混合使用是推荐做法：

```go
// 简单 CRUD 用 GORM
pod, err := podRepo.FindByUserID(ctx, userID)

// 复杂查询用 sqlc
claimed, err := sqlcQueries.ClaimTask(ctx, daemonID)
```

## 注意事项

1. **不要修改 `generated/` 下的文件** - 每次运行 `sqlc generate` 会覆盖
2. **Schema 变更需同步** - 修改 GORM model 时，检查是否需要同步 `schema/*.sql`
3. **查询参数命名** - 使用 `$1`, `$2` 等位置参数（sqlc 会自动生成带类型的参数 struct）
4. **类型映射** - `sqlc.yaml` 中配置了 `pgx/v5` 驱动，支持 `TIMESTAMPTZ` → `pgtype.Timestamptz`

## 扩展计划

- [ ] 矿工中心账单统计查询 (`sqlc/queries/miner_billing.sql`)
- [ ] 工作流执行历史查询 (`sqlc/queries/workflows.sql`)
- [ ] RAG 向量检索辅助查询 (`sqlc/queries/rag.sql`)
