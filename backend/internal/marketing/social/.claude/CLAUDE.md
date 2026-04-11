# Marketing Social 模块

## 模块概述

社交媒体管理服务，提供多平台内容发布、互动管理、数据分析等功能。支持 Twitter、Facebook、LinkedIn 等主流平台。

**核心特性**:
- 多平台内容发布
- 定时发布
- 互动管理
- 社交数据分析
- 舆情监控

## 核心功能

### 1. 多平台发布
统一管理多个社交媒体平台的内容发布。

**技术实现**:
```go
type SocialPost struct {
    Content   string
    Platforms []string
    ScheduledAt time.Time
}

func (sm *SocialManager) Publish(ctx context.Context, post *SocialPost) error {
    for _, platform := range post.Platforms {
        adapter := sm.getAdapter(platform)
        adapter.Post(ctx, post.Content)
    }
    return nil
}
```

### 2. 互动管理
管理评论、点赞、转发等社交互动。

### 3. 数据分析
分析社交媒体数据，提供洞察报告。

## 技术架构

### 依赖模块
- Twitter API, Facebook Graph API
- backend/internal/marketing/content: 内容管理

### 被依赖模块
- frontend/src/features/console/marketing: 营销前端

### 数据流
```
内容创建 → 平台适配 → 定时发布 → 互动收集 → 数据分析
```

## API 接口

### HTTP 接口
```
POST /api/v1/marketing/social/posts
GET  /api/v1/marketing/social/posts/:id
GET  /api/v1/marketing/social/analytics
GET  /api/v1/marketing/social/interactions
```

## 配置说明

```yaml
social:
  platforms:
    twitter:
      api_key: ${TWITTER_API_KEY}
    facebook:
      api_key: ${FACEBOOK_API_KEY}
```

## 部署要求

- 端口: 8105
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
