# Harvester Templates 模块

## 模块概述

Harvester 虚拟机模板管理，提供预定义的虚拟机配置模板，简化虚拟机创建流程。

**核心特性**:
- 模板管理
- 镜像管理
- 配置预设
- 模板版本控制
- 模板市场

## 核心功能

### 1. 模板管理器
管理虚拟机配置模板。

**技术实现**:
```go
type TemplateManager struct {
    repo *TemplateRepository
}

func (tm *TemplateManager) CreateTemplate(ctx context.Context, template *VMTemplate) error {
    if err := tm.validateTemplate(template); err != nil {
        return err
    }
    return tm.repo.Create(ctx, template)
}

func (tm *TemplateManager) ApplyTemplate(ctx context.Context, templateID string) (*VMConfig, error) {
    template := tm.repo.FindByID(ctx, templateID)
    return tm.renderConfig(template), nil
}
```

### 2. 镜像管理
管理虚拟机操作系统镜像。

### 3. 配置渲染
根据模板生成虚拟机配置。

## 技术架构

### 依赖模块
- PostgreSQL: 模板存储
- MinIO: 镜像存储

### 被依赖模块
- backend/internal/harvester/service: Harvester 服务

### 数据流
```
模板定义 → 参数注入 → 配置渲染 → 虚拟机创建
```

## API 接口

### 内部接口
```go
type TemplateService interface {
    CreateTemplate(ctx context.Context, template *VMTemplate) error
    GetTemplate(ctx context.Context, templateID string) (*VMTemplate, error)
    ListTemplates(ctx context.Context) ([]*VMTemplate, error)
    ApplyTemplate(ctx context.Context, templateID string, params map[string]interface{}) (*VMConfig, error)
}
```

## 配置说明

```yaml
templates:
  default_templates:
    - name: ubuntu-22.04
      image: ubuntu-22.04-server
      cpu: 2
      memory: 4Gi
    - name: centos-8
      image: centos-8-server
      cpu: 2
      memory: 4Gi
```

## 模板示例

```yaml
name: web-server
description: Web 服务器模板
cpu: 4
memory: 8Gi
disk: 100Gi
image: ubuntu-22.04-server
packages:
  - nginx
  - nodejs
  - postgresql
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
