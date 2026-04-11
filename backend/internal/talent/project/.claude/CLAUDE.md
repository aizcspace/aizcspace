# Talent Project 模块

## 模块概述

人才项目管理服务，管理人才参与的项目生命周期，包括项目创建、任务分配、进度跟踪、验收评价等功能。

**核心特性**:
- 项目生命周期管理
- 任务分配与跟踪
- 里程碑管理
- 工时统计
- 项目评价系统

## 核心功能

### 1. 项目管理器
管理项目的创建、更新、关闭等操作。

**技术实现**:
```go
type ProjectManager struct {
    repo   *ProjectRepository
    talent *TalentRepository
}

func (pm *ProjectManager) CreateProject(ctx context.Context, project *Project) error {
    if err := pm.validateProject(project); err != nil {
        return err
    }
    return pm.repo.Create(ctx, project)
}

func (pm *ProjectManager) AssignTalent(ctx context.Context, projectID, talentID string) error {
    project := pm.repo.FindByID(ctx, projectID)
    talent := pm.talent.FindByID(ctx, talentID)
    return pm.repo.AddMember(ctx, project, talent)
}
```

### 2. 任务跟踪
跟踪项目任务的执行状态和完成情况。

### 3. 里程碑管理
设置项目里程碑，触发自动化支付和评价流程。

## 技术架构

### 依赖模块
- backend/internal/talent/repository: 人才数据
- backend/internal/talent/payment: 支付服务
- NATS: 事件通知

### 被依赖模块
- frontend/src/features/console/talent: 人才市场前端
- backend/internal/talent/monitoring: 项目监控

### 数据流
```
项目创建 → 人才分配 → 任务执行 → 里程碑验收 → 项目完成
```

## API 接口

### HTTP 接口
```
POST /api/v1/talent/projects
GET  /api/v1/talent/projects/:project_id
PUT  /api/v1/talent/projects/:project_id
POST /api/v1/talent/projects/:project_id/assign
POST /api/v1/talent/projects/:project_id/milestones
```

### 内部接口
```go
type ProjectService interface {
    CreateProject(ctx context.Context, project *Project) error
    GetProject(ctx context.Context, projectID string) (*Project, error)
    AssignTalent(ctx context.Context, projectID, talentID string) error
    UpdateProgress(ctx context.Context, projectID string, progress float64) error
    CompleteMilestone(ctx context.Context, milestoneID string) error
}
```

## 配置说明

```yaml
project:
  max_members: 10
  default_duration: 30d
  milestone_payment_delay: 24h
```

## 部署要求

- 端口: 8099
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 完整项目流程测试
- 性能测试: 支持 1000 并发项目

## 相关文档

- [Talent Payment 模块](../payment/.claude/CLAUDE.md)
- [Talent Repository 模块](../repository/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
