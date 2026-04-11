# Launchpad Project 模块

## 模块概述

Launchpad 项目管理服务，管理代币发行项目的生命周期。包括项目创建、审核、发行、分发等功能。

**核心特性**:
- 项目生命周期管理
- 项目审核流程
- 白名单管理
- 代币分发
- 项目数据统计

## 核心功能

### 1. 项目管理器
管理 Launchpad 项目。

**技术实现**:
```go
type ProjectManager struct {
    repo *ProjectRepository
}

func (pm *ProjectManager) CreateProject(ctx context.Context, project *LaunchpadProject) error {
    if err := pm.validateProject(project); err != nil {
        return err
    }
    project.Status = "pending_review"
    return pm.repo.Create(ctx, project)
}
```

### 2. 审核流程
项目审核和批准流程。

### 3. 白名单管理
管理项目参与白名单。

## 技术架构

### 依赖模块
- backend/internal/launchpad/sale: 代币销售
- contracts/sources/launchpad: Launchpad 合约

### 被依赖模块
- frontend/src/features/console/launchpad: Launchpad 前端

### 数据流
```
项目创建 → 审核 → 批准 → 代币销售 → 分发
```

## API 接口

### HTTP 接口
```
POST /api/v1/launchpad/projects
GET  /api/v1/launchpad/projects/:id
PUT  /api/v1/launchpad/projects/:id
POST /api/v1/launchpad/projects/:id/approve
```

## 配置说明

```yaml
project:
  min_raise_amount: 10000
  max_raise_amount: 1000000
  review_period: 7d
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
