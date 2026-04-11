# Marketing Content 模块

## 模块概述

营销内容管理服务，提供内容创建、发布、版本管理等功能。支持多语言和多渠道内容分发。

**核心特性**:
- 内容创建与编辑
- 多语言支持
- 版本控制
- 内容审核
- 多渠道发布

## 核心功能

### 1. 内容管理系统
管理营销内容的生命周期。

**技术实现**:
```go
type Content struct {
    ID       string
    Title    string
    Body     string
    Language string
    Status   string
    Version  int
}

func (cm *ContentManager) Publish(ctx context.Context, contentID string) error {
    content := cm.repo.FindByID(ctx, contentID)
    content.Status = "published"
    return cm.repo.Update(ctx, content)
}
```

### 2. 多语言支持
管理不同语言版本的内容。

### 3. 内容审核
内容发布前的审核流程。

## 技术架构

### 依赖模块
- MinIO: 媒体文件存储
- PostgreSQL: 内容元数据

### 被依赖模块
- backend/internal/marketing/social: 社交媒体发布

### 数据流
```
内容创建 → 审核 → 发布 → 多渠道分发
```

## API 接口

### HTTP 接口
```
POST /api/v1/marketing/content
GET  /api/v1/marketing/content/:id
PUT  /api/v1/marketing/content/:id
POST /api/v1/marketing/content/:id/publish
```

## 配置说明

```yaml
content:
  supported_languages:
    - en
    - zh
    - ja
  max_file_size: 10MB
```

## 部署要求

- 端口: 8103
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
