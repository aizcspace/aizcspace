# Marketing Automation 模块

## 模块概述

营销自动化服务，提供邮件营销、用户分群、自动化工作流等功能。支持基于用户行为的智能触发。

**核心特性**:
- 邮件营销自动化
- 用户分群管理
- 触发式营销
- 工作流编排
- 个性化内容

## 核心功能

### 1. 工作流引擎
定义和执行营销自动化工作流。

**技术实现**:
```go
type Workflow struct {
    ID      string
    Trigger Trigger
    Actions []Action
}

func (we *WorkflowEngine) Execute(ctx context.Context, workflow *Workflow, user *User) error {
    if workflow.Trigger.Match(user) {
        for _, action := range workflow.Actions {
            action.Execute(ctx, user)
        }
    }
    return nil
}
```

### 2. 用户分群
基于属性和行为对用户进行分群。

### 3. 邮件发送
批量发送个性化营销邮件。

## 技术架构

### 依赖模块
- backend/internal/marketing/analytics: 用户行为数据
- SendGrid: 邮件发送服务

### 被依赖模块
- frontend/src/features/console/marketing: 营销前端

### 数据流
```
触发条件 → 用户匹配 → 工作流执行 → 动作执行
```

## API 接口

### HTTP 接口
```
POST /api/v1/marketing/automation/workflows
GET  /api/v1/marketing/automation/workflows/:id
POST /api/v1/marketing/automation/segments
POST /api/v1/marketing/automation/campaigns
```

## 配置说明

```yaml
automation:
  email:
    provider: sendgrid
    api_key: ${SENDGRID_API_KEY}
  max_workflows: 100
```

## 部署要求

- 端口: 8102
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
